"""Moteur de hooks du prototype.

Trois façons de détecter un événement, derrière la même interface start()/stop() :

- PollingHook      : interroge l'API du service à intervalle fixe, avec un curseur
                     (dernier identifiant vu), persisté ou non ;
- WebhookReceiver  : reçoit les POST du service sur une URL locale ;
- HybridHook       : webhook pour la réactivité + polling lent pour rattraper ce
                     que les webhooks ont manqué.

Quelle que soit la source, chaque événement passe par Store.ingest(), le point
d'entrée unique du moteur. C'est là que se fait la déduplication : une clé
unique (hook_id, event_id) en base garantit qu'un même événement ne démarre
qu'un seul workflow, même s'il arrive deux fois, par deux canaux, ou après un
redémarrage. L'avancée du curseur est écrite dans la même transaction que
l'enregistrement de l'événement, pour qu'un arrêt brutal ne puisse pas laisser
l'un sans l'autre.
"""

import json
import sqlite3
import threading
import time
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

SCHEMA = """
CREATE TABLE IF NOT EXISTS hook_state (
    hook_id TEXT PRIMARY KEY,
    cursor  INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS processed_events (
    hook_id        TEXT NOT NULL,
    event_id       TEXT NOT NULL,
    first_seen_via TEXT NOT NULL,
    seen_at        REAL NOT NULL,
    PRIMARY KEY (hook_id, event_id)
);
CREATE TABLE IF NOT EXISTS executions (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    hook_id          TEXT NOT NULL,
    event_id         TEXT NOT NULL,
    via              TEXT NOT NULL,
    event_created_at REAL NOT NULL,
    started_at       REAL NOT NULL
);
"""


class Store:
    """Persistance SQLite. `dedup=False` sert uniquement à montrer le cas naïf."""

    def __init__(self, path, dedup=True):
        self.conn = sqlite3.connect(path, check_same_thread=False, isolation_level=None)
        self.conn.executescript(SCHEMA)
        self.dedup = dedup
        self.lock = threading.Lock()

    def ingest(self, hook_id, event, via, new_cursor=None):
        """Enregistre un événement détecté. Renvoie True si un workflow démarre."""
        with self.lock:
            c = self.conn
            c.execute("BEGIN IMMEDIATE")
            try:
                start_workflow = True
                if self.dedup:
                    cursor = c.execute(
                        "INSERT OR IGNORE INTO processed_events VALUES (?, ?, ?, ?)",
                        (hook_id, str(event["id"]), via, time.time()),
                    )
                    start_workflow = cursor.rowcount == 1
                if start_workflow:
                    c.execute(
                        "INSERT INTO executions (hook_id, event_id, via, event_created_at, started_at)"
                        " VALUES (?, ?, ?, ?, ?)",
                        (hook_id, str(event["id"]), via, event["created_at"], time.time()),
                    )
                if new_cursor is not None:
                    c.execute(
                        "INSERT INTO hook_state VALUES (?, ?)"
                        " ON CONFLICT(hook_id) DO UPDATE SET cursor = excluded.cursor",
                        (hook_id, new_cursor),
                    )
                c.execute("COMMIT")
            except Exception:
                c.execute("ROLLBACK")
                raise
            return start_workflow

    def set_cursor(self, hook_id, value):
        with self.lock:
            self.conn.execute(
                "INSERT INTO hook_state VALUES (?, ?)"
                " ON CONFLICT(hook_id) DO UPDATE SET cursor = excluded.cursor",
                (hook_id, value),
            )

    def get_cursor(self, hook_id):
        row = self.conn.execute(
            "SELECT cursor FROM hook_state WHERE hook_id = ?", (hook_id,)
        ).fetchone()
        return row[0] if row else None

    def executions(self):
        return self.conn.execute(
            "SELECT event_id, via, event_created_at, started_at FROM executions ORDER BY id"
        ).fetchall()

    def close(self):
        self.conn.close()


class PollingHook:
    """
    persist_cursor=True  : le curseur est relu en base au démarrage (comportement visé).
    persist_cursor=False : le curseur ne vit qu'en mémoire ; au redémarrage il repart
                           de `start_from` ("zero" ou "now"). Sert à montrer les pièges.
    """

    def __init__(self, store, hook_id, service_url, interval,
                 persist_cursor=True, start_from="now", label="polling"):
        self.store = store
        self.hook_id = hook_id
        self.service_url = service_url
        self.interval = interval
        self.persist_cursor = persist_cursor
        self.start_from = start_from
        self.label = label
        self.cursor = 0
        self._stop = threading.Event()
        self._thread = None

    def _fetch(self, after, limit=100):
        url = f"{self.service_url}/events?after={after}&limit={limit}"
        with urllib.request.urlopen(url, timeout=2) as response:
            return json.load(response)["events"]

    def _initial_cursor(self):
        if self.start_from == "zero":
            return 0
        # "now" : on ne déclenche pas sur l'historique existant à la création du hook.
        events = self._fetch(0, limit=10_000)
        return events[-1]["id"] if events else 0

    def start(self):
        stored = self.store.get_cursor(self.hook_id) if self.persist_cursor else None
        self.cursor = stored if stored is not None else self._initial_cursor()
        if self.persist_cursor and stored is None:
            # Écrit tout de suite : sinon un redémarrage avant le premier événement
            # recalculerait « maintenant » et sauterait ce qui s'est passé entre-temps.
            self.store.set_cursor(self.hook_id, self.cursor)
        self._stop.clear()
        self._thread = threading.Thread(target=self._run, daemon=True)
        self._thread.start()

    def _run(self):
        while not self._stop.is_set():
            self.poll_once()
            self._stop.wait(self.interval)

    def poll_once(self):
        try:
            events = self._fetch(self.cursor)
        except Exception:
            return  # service injoignable : on réessaiera au prochain tour
        for event in events:
            self.store.ingest(
                self.hook_id, event, self.label,
                new_cursor=event["id"] if self.persist_cursor else None,
            )
            self.cursor = event["id"]

    def stop(self):
        self._stop.set()
        if self._thread:
            self._thread.join()


class WebhookReceiver:
    """Serveur HTTP local qui reçoit les webhooks. Le port est fixe pour que l'URL
    enregistrée chez le service reste valable après un redémarrage."""

    def __init__(self, store, hook_id, port):
        self.store = store
        self.hook_id = hook_id
        self.port = port
        self.server = None

    @property
    def url(self):
        return f"http://127.0.0.1:{self.port}/hooks/{self.hook_id}"

    def start(self):
        receiver = self

        class Handler(BaseHTTPRequestHandler):
            def do_POST(self):
                length = int(self.headers.get("Content-Length", 0))
                event = json.loads(self.rfile.read(length))
                receiver.store.ingest(receiver.hook_id, event, "webhook")
                self.send_response(200)
                self.send_header("Content-Length", "0")
                self.end_headers()

            def log_message(self, *args):
                pass

        self.server = ThreadingHTTPServer(("127.0.0.1", self.port), Handler)
        threading.Thread(target=self.server.serve_forever, daemon=True).start()

    def stop(self):
        if self.server:
            self.server.shutdown()
            self.server.server_close()
            self.server = None


class HybridHook:
    """Webhook pour la latence, polling lent (« rattrapage ») pour la fiabilité.
    Les deux canaux passent par la même déduplication."""

    def __init__(self, store, hook_id, service_url, port, reconcile_interval):
        self.webhook = WebhookReceiver(store, hook_id, port)
        self.poller = PollingHook(store, hook_id, service_url, reconcile_interval,
                                  label="rattrapage")

    @property
    def url(self):
        return self.webhook.url

    def start(self):
        self.webhook.start()
        self.poller.start()

    def stop(self):
        self.poller.stop()
        self.webhook.stop()
