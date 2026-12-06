"""SQLite ou PostgreSQL quand deux processus écrivent la même base.

PROTOTYPE JETABLE : il sert à répondre au ticket « Do we keep PostgreSQL as the
database? ». L'expérience C a déjà montré que les deux bases tiennent la clé
unique et le curseur transactionnel (RESULTS.md, RESULTS_PG.md). Ce qui les
sépare est le modèle de processus d'ADR-0002 : le serveur et le worker de hooks
sont deux processus qui écrivent en même temps. On mesure donc ce cas-là.

    nix-shell --run 'python3 experiment_writers.py'     # environ 6 min

SQLite est réglé comme on le ferait en production : mode WAL, `synchronous=FULL`,
`busy_timeout` de 5 s, une connexion par processus, `BEGIN IMMEDIATE` pour toute
transaction qui écrit. Aucun verrou Python : SQLite arbitre seul entre processus.
PostgreSQL : réglages par défaut, une connexion par processus, READ COMMITTED.

RACE    : 8 processus présentent chacun le même événement en même temps.
MIX     : un worker ingère des événements pendant qu'un processus « API » sert
          des lectures et crée des workflows (5 nœuds, une transaction).
          Deux débits : celui des personas, et sans limite.
LONG    : le worker garde une transaction d'écriture ouverte 3 s (une étape
          lente faite par erreur dans la transaction) ; l'API écrit ailleurs.
BACKUP  : une sauvegarde à chaud pendant l'ingestion, puis restauration et
          vérification de la cohérence curseur / événements dans la copie.
CRASH   : le worker SQLite est tué par SIGKILL en pleine ingestion (le même
          contrôle a été fait sur PostgreSQL, voir RESULTS_PG.md).
"""

import multiprocessing as mp
import os
import random
import shutil
import signal
import sqlite3
import statistics
import subprocess
import sys
import tempfile
import time
from collections import Counter
from datetime import datetime

import psycopg

from experiment import HOOK, free_port

BUSY_MS = 5000
RACE_PROCS = 8
RACE_EVENTS = 300
RACE_RUNS = 3
MIX_SECONDS = 20
PERSONA_RATE = 5          # événements par seconde : très au-dessus des personas
API_PERIOD = 0.02         # une requête API toutes les 20 ms
LONG_HOLD = 3.0
BACKUP_EVENTS = 200000
CRASH_EVENTS = 200000
CRASH_RUNS = 5

SCHEMA = [
    """CREATE TABLE IF NOT EXISTS hook_state (
        hook_id TEXT PRIMARY KEY, cursor BIGINT NOT NULL)""",
    """CREATE TABLE IF NOT EXISTS processed_events (
        hook_id TEXT NOT NULL, event_id TEXT NOT NULL, first_seen_via TEXT NOT NULL,
        seen_at DOUBLE PRECISION NOT NULL, PRIMARY KEY (hook_id, event_id))""",
    """CREATE TABLE IF NOT EXISTS executions (
        id {serial}, hook_id TEXT NOT NULL, event_id TEXT NOT NULL, via TEXT NOT NULL,
        started_at DOUBLE PRECISION NOT NULL)""",
    """CREATE TABLE IF NOT EXISTS workflows (
        id {serial}, owner TEXT NOT NULL, name TEXT NOT NULL,
        created_at DOUBLE PRECISION NOT NULL)""",
    """CREATE TABLE IF NOT EXISTS nodes (
        workflow_id BIGINT NOT NULL REFERENCES workflows(id), idx INTEGER NOT NULL,
        kind TEXT NOT NULL, config TEXT NOT NULL, PRIMARY KEY (workflow_id, idx))""",
]


# --------------------------------------------------------------------------
# Deux stores, même interface ; chacun n'a qu'une connexion (un par processus)
# --------------------------------------------------------------------------

class Busy(Exception):
    """La base a refusé l'écriture (SQLite : `database is locked` après busy_timeout)."""


class Lite:
    kind = "sqlite"
    ph = "?"

    def __init__(self, target, busy_ms=BUSY_MS):
        self.c = sqlite3.connect(target, isolation_level=None, timeout=busy_ms / 1000)
        self.c.execute("PRAGMA journal_mode=WAL")
        self.c.execute("PRAGMA synchronous=FULL")
        self.c.execute("PRAGMA foreign_keys=ON")

    def setup(self):
        for ddl in SCHEMA:
            self.c.execute(ddl.format(serial="INTEGER PRIMARY KEY AUTOINCREMENT"))

    def begin_write(self):
        self.c.execute("BEGIN IMMEDIATE")

    def x(self, sql, args=()):
        return self.c.execute(sql.replace("%s", "?"), args)

    def commit(self):
        self.c.execute("COMMIT")

    def rollback(self):
        try:
            self.c.execute("ROLLBACK")
        except sqlite3.Error:
            pass

    def insert_ignore(self):
        return "INSERT OR IGNORE INTO processed_events VALUES (%s, %s, %s, %s)"

    def is_busy(self, e):
        return isinstance(e, sqlite3.OperationalError) and "locked" in str(e)

    def close(self):
        self.c.close()


class Pg:
    kind = "postgresql"

    def __init__(self, target, busy_ms=None):
        self.c = psycopg.connect(target, autocommit=True)

    def setup(self):
        for ddl in SCHEMA:
            self.c.execute(ddl.format(serial="BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY"))

    def begin_write(self):
        self.c.execute("BEGIN")

    def x(self, sql, args=()):
        return self.c.execute(sql, args)

    def commit(self):
        self.c.execute("COMMIT")

    def rollback(self):
        try:
            self.c.execute("ROLLBACK")
        except psycopg.Error:
            pass

    def insert_ignore(self):
        return ("INSERT INTO processed_events VALUES (%s, %s, %s, %s)"
                " ON CONFLICT (hook_id, event_id) DO NOTHING")

    def is_busy(self, e):
        return False

    def close(self):
        self.c.close()


def open_store(kind, target, busy_ms=BUSY_MS):
    return Lite(target, busy_ms) if kind == "sqlite" else Pg(target)


def ingest(s, event_id, via, cursor=None):
    """Même transaction que engine.Store.ingest. Renvoie True si un workflow démarre."""
    s.begin_write()
    try:
        started = s.x(s.insert_ignore(), (HOOK, str(event_id), via, time.time())).rowcount == 1
        if started:
            s.x("INSERT INTO executions (hook_id, event_id, via, started_at) VALUES (%s, %s, %s, %s)",
                (HOOK, str(event_id), via, time.time()))
        if cursor is not None:
            s.x("INSERT INTO hook_state VALUES (%s, %s)"
                " ON CONFLICT (hook_id) DO UPDATE SET cursor = excluded.cursor", (HOOK, cursor))
        s.commit()
        return started
    except Exception:
        s.rollback()
        raise


def create_workflow(s, owner):
    s.begin_write()
    try:
        cur = s.x("INSERT INTO workflows (owner, name, created_at) VALUES (%s, %s, %s) RETURNING id",
                  (owner, "review requested", time.time()))
        wid = cur.fetchone()[0]
        for i, kind in enumerate(["trigger", "condition", "reaction", "reaction", "reaction"]):
            s.x("INSERT INTO nodes VALUES (%s, %s, %s, %s)", (wid, i, kind, '{"k": "v"}'))
        s.commit()
    except Exception:
        s.rollback()
        raise


def list_executions(s):
    return s.x("SELECT event_id, started_at FROM executions ORDER BY id DESC LIMIT 50").fetchall()


def consistency(s):
    execs = [int(r[0]) for r in s.x("SELECT event_id FROM executions ORDER BY id").fetchall()]
    row = s.x("SELECT cursor FROM hook_state WHERE hook_id = %s", (HOOK,)).fetchone()
    cursor = row[0] if row else 0
    counts = Counter(execs)
    return {
        "recorded": len(execs),
        "cursor": cursor,
        "consistent": cursor == (max(execs) if execs else 0)
                      and sorted(execs) == list(range(1, len(execs) + 1)),
        "duplicates": sum(1 for n in counts.values() if n > 1),
    }


# --------------------------------------------------------------------------
# Les bases : un fichier SQLite par scénario, un PostgreSQL éphémère partagé
# --------------------------------------------------------------------------

class Bases:
    def __init__(self):
        self.dir = tempfile.mkdtemp(prefix="hooks-poc-writers-")
        self.pgdata = os.path.join(self.dir, "pg")
        self.port = free_port()
        self.n = 0
        subprocess.run(["initdb", "-D", self.pgdata, "-A", "trust", "-U", "proto"],
                       check=True, capture_output=True)
        subprocess.run(
            ["pg_ctl", "-D", self.pgdata, "-w", "-l", os.path.join(self.dir, "pg.log"),
             "-o", f"-c listen_addresses=127.0.0.1 -c port={self.port} -c unix_socket_directories=",
             "start"], check=True, capture_output=True)

    def dsn(self, db="postgres"):
        return f"host=127.0.0.1 port={self.port} user=proto dbname={db}"

    def new(self, kind):
        self.n += 1
        if kind == "sqlite":
            target = os.path.join(self.dir, f"base_{self.n}.db")
        else:
            with psycopg.connect(self.dsn(), autocommit=True) as c:
                c.execute(f"CREATE DATABASE proto_{self.n}")
            target = self.dsn(f"proto_{self.n}")
        s = open_store(kind, target)
        s.setup()
        s.close()
        return target

    def pg_version(self):
        with psycopg.connect(self.dsn(), autocommit=True) as c:
            return c.execute("SHOW server_version").fetchone()[0]

    def destroy(self):
        subprocess.run(["pg_ctl", "-D", self.pgdata, "-m", "immediate", "-w", "stop"],
                       capture_output=True)
        shutil.rmtree(self.dir, ignore_errors=True)


def pct(values, p):
    if not values:
        return float("nan")
    values = sorted(values)
    return values[min(len(values) - 1, int(round(p / 100 * (len(values) - 1))))]


# --------------------------------------------------------------------------
# RACE
# --------------------------------------------------------------------------

def race_child(kind, target, k, barrier, out):
    s = open_store(kind, target)
    started, busy = [], 0
    for event_id in range(1, RACE_EVENTS + 1):
        barrier.wait()
        try:
            if ingest(s, event_id, f"canal-{k}"):
                started.append(event_id)
        except Exception as e:
            if s.is_busy(e):
                busy += 1
            else:
                raise
    s.close()
    out.put((started, busy))


def scenario_race(bases, kind):
    target = bases.new(kind)
    barrier, out = mp.Barrier(RACE_PROCS), mp.Queue()
    procs = [mp.Process(target=race_child, args=(kind, target, k, barrier, out))
             for k in range(RACE_PROCS)]
    t0 = time.time()
    for p in procs:
        p.start()
    results = [out.get() for _ in procs]
    for p in procs:
        p.join()
    elapsed = time.time() - t0
    started = Counter(e for r, _ in results for e in r)
    s = open_store(kind, target)
    execs = Counter(int(r[0]) for r in s.x("SELECT event_id FROM executions").fetchall())
    s.close()
    ids = range(1, RACE_EVENTS + 1)
    return {
        "once": sum(1 for i in ids if execs[i] == 1 and started[i] == 1),
        "doubled": sum(1 for i in ids if execs[i] > 1),
        "missed": sum(1 for i in ids if execs[i] == 0),
        "busy": sum(b for _, b in results),
        "elapsed": elapsed,
    }


# --------------------------------------------------------------------------
# MIX et LONG : un worker et une API en parallèle
# --------------------------------------------------------------------------

def worker_child(kind, target, seconds, rate, hold, out):
    """rate=None : sans limite. hold>0 : une seule transaction tenue `hold` secondes."""
    s = open_store(kind, target)
    lat, busy, n = [], 0, 0
    if hold:
        time.sleep(0.5)
        s.begin_write()
        s.x("INSERT INTO hook_state VALUES (%s, %s)"
            " ON CONFLICT (hook_id) DO UPDATE SET cursor = excluded.cursor", (HOOK, -1))
        time.sleep(hold)
        s.commit()
        s.close()
        out.put(("worker", {"held": hold}))
        return
    end = time.time() + seconds
    while time.time() < end:
        n += 1
        t0 = time.perf_counter()
        try:
            ingest(s, n, "polling", cursor=n)
            lat.append(time.perf_counter() - t0)
        except Exception as e:
            if s.is_busy(e):
                busy += 1
            else:
                raise
        if rate:
            time.sleep(max(0.0, 1 / rate - (time.perf_counter() - t0)))
    s.close()
    out.put(("worker", {"events": len(lat), "busy": busy, "lat": lat}))


def api_child(kind, target, seconds, busy_ms, out):
    s = open_store(kind, target, busy_ms)
    reads, writes, busy = [], [], 0
    rng = random.Random(7)
    end = time.time() + seconds
    while time.time() < end:
        t0 = time.perf_counter()
        try:
            if rng.random() < 0.8:
                list_executions(s)
                reads.append(time.perf_counter() - t0)
            else:
                create_workflow(s, "p1")
                writes.append(time.perf_counter() - t0)
        except Exception as e:
            if s.is_busy(e):
                busy += 1
            else:
                raise
        time.sleep(max(0.0, API_PERIOD - (time.perf_counter() - t0)))
    s.close()
    out.put(("api", {"reads": reads, "writes": writes, "busy": busy}))


def run_pair(kind, target, seconds, rate=None, hold=0.0, busy_ms=BUSY_MS):
    out = mp.Queue()
    procs = [mp.Process(target=worker_child, args=(kind, target, seconds, rate, hold, out)),
             mp.Process(target=api_child, args=(kind, target, seconds, busy_ms, out))]
    for p in procs:
        p.start()
    res = dict(out.get() for _ in procs)
    for p in procs:
        p.join()
    return res


def scenario_mix(bases, kind, rate):
    target = bases.new(kind)
    r = run_pair(kind, target, MIX_SECONDS, rate=rate)
    w, a = r["worker"], r["api"]
    return {
        "events_per_s": w["events"] / MIX_SECONDS,
        "worker_p99": pct(w["lat"], 99), "worker_max": max(w["lat"], default=0),
        "worker_busy": w["busy"],
        "read_p50": pct(a["reads"], 50), "read_p99": pct(a["reads"], 99),
        "write_p50": pct(a["writes"], 50), "write_p99": pct(a["writes"], 99),
        "write_max": max(a["writes"], default=0),
        "api_busy": a["busy"], "api_ops": len(a["reads"]) + len(a["writes"]),
    }


def scenario_long(bases, kind, busy_ms):
    target = bases.new(kind)
    r = run_pair(kind, target, LONG_HOLD + 2.0, hold=LONG_HOLD, busy_ms=busy_ms)
    a = r["api"]
    return {
        "busy_ms": busy_ms if kind == "sqlite" else None,
        "read_max": max(a["reads"], default=0),
        "write_max": max(a["writes"], default=0),
        "writes": len(a["writes"]),
        "api_busy": a["busy"],
    }


# --------------------------------------------------------------------------
# BACKUP à chaud
# --------------------------------------------------------------------------

def ingest_child(kind, target, total, out=None):
    s = open_store(kind, target)
    row = s.x("SELECT cursor FROM hook_state WHERE hook_id = %s", (HOOK,)).fetchone()
    start = (row[0] if row else 0) + 1
    lat = []
    for n in range(start, total + 1):
        t0 = time.perf_counter()
        ingest(s, n, "polling", cursor=n)
        lat.append(time.perf_counter() - t0)
    s.close()
    if out is not None:
        out.put(lat)


def scenario_backup(bases, kind):
    target = bases.new(kind)
    out = mp.Queue()
    child = mp.Process(target=ingest_child, args=(kind, target, BACKUP_EVENTS, out))
    child.start()
    time.sleep(1.5)
    t0 = time.time()
    if kind == "sqlite":
        copy = target + ".backup"
        src = sqlite3.connect(target)
        dst = sqlite3.connect(copy)
        src.backup(dst)
        src.close()
        dst.close()
        restored = copy
    else:
        dump = os.path.join(bases.dir, f"dump_{bases.n}.pgdump")
        dbname = target.split("dbname=")[1]
        subprocess.run(["pg_dump", "-Fc", "-h", "127.0.0.1", "-p", str(bases.port), "-U", "proto",
                        "-f", dump, dbname], check=True)
        with psycopg.connect(bases.dsn(), autocommit=True) as c:
            c.execute(f"CREATE DATABASE {dbname}_restored")
        subprocess.run(["pg_restore", "-h", "127.0.0.1", "-p", str(bases.port), "-U", "proto",
                        "-d", f"{dbname}_restored", dump], check=True)
        restored = bases.dsn(f"{dbname}_restored")
    took = time.time() - t0
    lat = out.get()
    child.join()
    s = open_store(kind, restored)
    state = consistency(s)
    s.close()
    state.update({"took": took, "worker_max": max(lat), "worker_p99": pct(lat, 99),
                  "mid_stream": 0 < state["recorded"] < BACKUP_EVENTS})
    return state


# --------------------------------------------------------------------------
# CRASH du worker SQLite
# --------------------------------------------------------------------------

def scenario_crash_sqlite(bases, seed):
    rows, rng = [], random.Random(seed)
    for _ in range(CRASH_RUNS):
        target = bases.new("sqlite")
        child = mp.Process(target=ingest_child, args=("sqlite", target, CRASH_EVENTS))
        child.start()
        time.sleep(rng.uniform(0.5, 3.0))
        os.kill(child.pid, signal.SIGKILL)
        child.join()
        s = open_store("sqlite", target)
        state = consistency(s)
        s.close()
        state["interrupted"] = 0 < state["recorded"] < CRASH_EVENTS
        ingest_child("sqlite", target, CRASH_EVENTS)
        s = open_store("sqlite", target)
        per = Counter(int(r[0]) for r in s.x("SELECT event_id FROM executions").fetchall())
        s.close()
        ids = range(1, CRASH_EVENTS + 1)
        state.update({"once": sum(1 for i in ids if per[i] == 1),
                      "missed": sum(1 for i in ids if per[i] == 0),
                      "doubled": sum(1 for i in ids if per[i] > 1)})
        rows.append(state)
    return rows


# --------------------------------------------------------------------------
# Rapport
# --------------------------------------------------------------------------

def ms(v):
    return f"{v * 1000:.1f} ms"


def write_report(bases, race, mix, long_, backup, crash, path="RESULTS_WRITERS.md"):
    L = [
        "# Résultats du prototype : SQLite et PostgreSQL avec deux processus qui écrivent",
        "",
        f"Généré par `experiment_writers.py` le {datetime.now():%Y-%m-%d à %H:%M}.",
        f"- SQLite {sqlite3.sqlite_version} (module `sqlite3` de Python), WAL, `synchronous=FULL`,"
        f" `busy_timeout` {BUSY_MS} ms sauf mention, `BEGIN IMMEDIATE` pour écrire.",
        f"- PostgreSQL {bases.pg_version()}, psycopg {psycopg.__version__}, réglages par défaut.",
        f"- Python {sys.version.split()[0]}, une connexion par processus, aucun verrou Python.",
        "",
        f"## RACE. Un événement présenté par {RACE_PROCS} processus en même temps",
        "",
        f"{RACE_EVENTS} événements ; une barrière lâche les {RACE_PROCS} processus ensemble sur chacun.",
        "« Refus » : écritures rejetées par la base (SQLite : `database is locked`).",
        "",
        "| Base | Exécution | Exactement un workflow | Doublés | Manqués | Refus | Durée |",
        "| --- | ---: | ---: | ---: | ---: | ---: | ---: |",
    ]
    for kind, runs in race.items():
        for n, r in enumerate(runs, 1):
            L.append(f"| {kind} | {n} | {r['once']}/{RACE_EVENTS} | {r['doubled']} | {r['missed']}"
                     f" | {r['busy']} | {r['elapsed']:.1f} s |")
    L += [
        "",
        f"## MIX. Le worker ingère pendant que l'API lit et écrit, {MIX_SECONDS} s",
        "",
        f"API : une requête toutes les {API_PERIOD * 1000:.0f} ms, 80 % de lectures (50 dernières"
        " exécutions), 20 % de créations de workflow (1 + 5 lignes, une transaction).",
        f"Débit du worker : {PERSONA_RATE} événements/s (bien au-delà des personas), puis sans limite.",
        "",
        "| Base | Débit visé | Événements/s | Worker p99 | Worker max | Lecture p50 / p99"
        " | Écriture p50 / p99 | Écriture max | Refus |",
        "| --- | --- | ---: | ---: | ---: | --- | --- | ---: | ---: |",
    ]
    for (kind, label), r in mix.items():
        L.append(f"| {kind} | {label} | {r['events_per_s']:.0f} | {ms(r['worker_p99'])}"
                 f" | {ms(r['worker_max'])} | {ms(r['read_p50'])} / {ms(r['read_p99'])}"
                 f" | {ms(r['write_p50'])} / {ms(r['write_p99'])} | {ms(r['write_max'])}"
                 f" | {r['worker_busy'] + r['api_busy']} |")
    L += [
        "",
        f"## LONG. Le worker tient une transaction d'écriture {LONG_HOLD:.0f} s",
        "",
        "Pendant ce temps, l'API continue de lire et de créer des workflows (lignes sans rapport).",
        "",
        "| Base | busy_timeout | Lecture max | Écriture max | Écritures réussies | Refus |",
        "| --- | --- | ---: | ---: | ---: | ---: |",
    ]
    for (kind, _), r in long_.items():
        bt = f"{r['busy_ms']} ms" if r["busy_ms"] else "—"
        L.append(f"| {kind} | {bt} | {ms(r['read_max'])} | {ms(r['write_max'])}"
                 f" | {r['writes']} | {r['api_busy']} |")
    L += [
        "",
        f"## BACKUP. Sauvegarde à chaud pendant l'ingestion de {BACKUP_EVENTS} événements",
        "",
        "SQLite : API de sauvegarde en ligne (`Connection.backup`, ce que fait `.backup`)."
        " PostgreSQL : `pg_dump -Fc` puis `pg_restore` dans une base neuve.",
        "On vérifie la copie restaurée : curseur = dernier événement, sans trou ni doublon.",
        "",
        "| Base | Prise en plein milieu | Événements dans la copie | Curseur | Cohérente"
        " | Doublons | Durée sauvegarde + restauration | Worker p99 / max pendant ce temps |",
        "| --- | --- | ---: | ---: | --- | ---: | ---: | --- |",
    ]
    for kind, r in backup.items():
        L.append(f"| {kind} | {'oui' if r['mid_stream'] else 'non'} | {r['recorded']} | {r['cursor']}"
                 f" | {'oui' if r['consistent'] else 'NON'} | {r['duplicates']} | {r['took']:.2f} s"
                 f" | {ms(r['worker_p99'])} / {ms(r['worker_max'])} |")
    L += [
        "",
        f"## CRASH. Worker SQLite tué par SIGKILL pendant l'ingestion de {CRASH_EVENTS} événements",
        "",
        "| Exécution | Arrêt en plein milieu | Enregistrés | Curseur | Cohérent | Doublons"
        " | Après reprise : une fois | Manqués | Doublés |",
        "| ---: | --- | ---: | ---: | --- | ---: | ---: | ---: | ---: |",
    ]
    for n, r in enumerate(crash, 1):
        L.append(f"| {n} | {'oui' if r['interrupted'] else 'non'} | {r['recorded']} | {r['cursor']}"
                 f" | {'oui' if r['consistent'] else 'NON'} | {r['duplicates']}"
                 f" | {r['once']}/{CRASH_EVENTS} | {r['missed']} | {r['doubled']} |")
    L.append("")
    with open(path, "w", encoding="utf-8") as f:
        f.write("\n".join(L))


def main():
    bases = Bases()
    try:
        kinds = ["sqlite", "postgresql"]
        race = {k: [scenario_race(bases, k) for _ in range(RACE_RUNS)] for k in kinds}
        print("RACE", race)
        mix = {}
        for k in kinds:
            for label, rate in [(f"{PERSONA_RATE}/s", PERSONA_RATE), ("sans limite", None)]:
                mix[(k, label)] = scenario_mix(bases, k, rate)
                print("MIX", k, label, {a: b for a, b in mix[(k, label)].items()})
        long_ = {("sqlite", 5000): scenario_long(bases, "sqlite", 5000),
                 ("sqlite", 1000): scenario_long(bases, "sqlite", 1000),
                 ("postgresql", None): scenario_long(bases, "postgresql", None)}
        print("LONG", long_)
        backup = {k: scenario_backup(bases, k) for k in kinds}
        print("BACKUP", backup)
        crash = scenario_crash_sqlite(bases, seed=21)
        print("CRASH", crash)
        write_report(bases, race, mix, long_, backup, crash)
        print("Résultats écrits dans RESULTS_WRITERS.md")
    finally:
        bases.destroy()


if __name__ == "__main__":
    main()
