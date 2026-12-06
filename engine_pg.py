"""Port du `Store` de engine.py vers PostgreSQL (psycopg 3).

PROTOTYPE JETABLE : il sert à répondre à une question (le ticket « Does PostgreSQL
hold when the hooks prototype's store runs on it? »), pas à être gardé.

Même interface que `engine.Store`, donc `PollingHook`, `WebhookReceiver` et
`HybridHook` fonctionnent sans changement. Trois différences, voulues :

- le verrou Python global autour de `ingest()` disparaît. SQLite sérialise les
  écritures ; ici, c'est PostgreSQL qui arbitre entre les connexions, et le
  webhook et le polling peuvent donc réellement écrire en même temps ;
- une petite réserve de connexions remplace la connexion unique (une connexion
  psycopg n'est pas faite pour être partagée entre threads) ;
- `INSERT OR IGNORE` devient `INSERT ... ON CONFLICT DO NOTHING`, et `BEGIN
  IMMEDIATE` devient une transaction ordinaire, au niveau d'isolation par défaut
  (READ COMMITTED).
"""

import queue
import threading
import time

import psycopg

SCHEMA = """
CREATE TABLE IF NOT EXISTS hook_state (
    hook_id TEXT PRIMARY KEY,
    cursor  BIGINT NOT NULL
);
CREATE TABLE IF NOT EXISTS processed_events (
    hook_id        TEXT NOT NULL,
    event_id       TEXT NOT NULL,
    first_seen_via TEXT NOT NULL,
    seen_at        DOUBLE PRECISION NOT NULL,
    PRIMARY KEY (hook_id, event_id)
);
CREATE TABLE IF NOT EXISTS executions (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    hook_id          TEXT NOT NULL,
    event_id         TEXT NOT NULL,
    via              TEXT NOT NULL,
    event_created_at DOUBLE PRECISION NOT NULL,
    started_at       DOUBLE PRECISION NOT NULL
);
"""


class PgStore:
    """Persistance PostgreSQL. `dedup=False` sert uniquement à montrer le cas naïf."""

    def __init__(self, dsn, dedup=True, pool_size=10):
        self.dsn = dsn
        self.dedup = dedup
        self._max = pool_size
        self._idle = queue.LifoQueue()
        self._all = []
        self._lock = threading.Lock()
        with self._borrow() as conn:
            conn.execute(SCHEMA)

    # --- réserve de connexions (autocommit : les transactions sont explicites) ---

    def _acquire(self):
        try:
            return self._idle.get_nowait()
        except queue.Empty:
            pass
        with self._lock:
            if len(self._all) < self._max:
                conn = psycopg.connect(self.dsn, autocommit=True)
                self._all.append(conn)
                return conn
        return self._idle.get()

    def _borrow(self):
        store = self

        class Borrowed:
            def __enter__(self):
                self.conn = store._acquire()
                return self.conn

            def __exit__(self, exc_type, exc, tb):
                if exc_type is not None and self.conn.broken:
                    # connexion morte (PostgreSQL arrêté) : on la retire de la réserve
                    with store._lock:
                        store._all.remove(self.conn)
                    self.conn.close()
                else:
                    store._idle.put(self.conn)
                return False

        return Borrowed()

    # --- même interface que engine.Store ---

    def ingest(self, hook_id, event, via, new_cursor=None):
        """Enregistre un événement détecté. Renvoie True si un workflow démarre."""
        with self._borrow() as conn:
            with conn.transaction():
                start_workflow = True
                if self.dedup:
                    cur = conn.execute(
                        "INSERT INTO processed_events (hook_id, event_id, first_seen_via, seen_at)"
                        " VALUES (%s, %s, %s, %s) ON CONFLICT (hook_id, event_id) DO NOTHING",
                        (hook_id, str(event["id"]), via, time.time()),
                    )
                    start_workflow = cur.rowcount == 1
                if start_workflow:
                    conn.execute(
                        "INSERT INTO executions (hook_id, event_id, via, event_created_at, started_at)"
                        " VALUES (%s, %s, %s, %s, %s)",
                        (hook_id, str(event["id"]), via, event["created_at"], time.time()),
                    )
                if new_cursor is not None:
                    conn.execute(
                        "INSERT INTO hook_state (hook_id, cursor) VALUES (%s, %s)"
                        " ON CONFLICT (hook_id) DO UPDATE SET cursor = EXCLUDED.cursor",
                        (hook_id, new_cursor),
                    )
            return start_workflow

    def set_cursor(self, hook_id, value):
        with self._borrow() as conn:
            conn.execute(
                "INSERT INTO hook_state (hook_id, cursor) VALUES (%s, %s)"
                " ON CONFLICT (hook_id) DO UPDATE SET cursor = EXCLUDED.cursor",
                (hook_id, value),
            )

    def get_cursor(self, hook_id):
        with self._borrow() as conn:
            row = conn.execute(
                "SELECT cursor FROM hook_state WHERE hook_id = %s", (hook_id,)
            ).fetchone()
        return row[0] if row else None

    def executions(self):
        with self._borrow() as conn:
            return conn.execute(
                "SELECT event_id, via, event_created_at, started_at FROM executions ORDER BY id"
            ).fetchall()

    def close(self):
        with self._lock:
            for conn in self._all:
                conn.close()
            self._all.clear()
