"""Expérience C sur PostgreSQL, plus deux contrôles que SQLite ne permettait pas.

PROTOTYPE JETABLE : il sert à répondre à la question du ticket « Does PostgreSQL
hold when the hooks prototype's store runs on it? ».

    nix-shell --run 'python3 experiment_pg.py'     # voir shell.nix ; environ 4 min

Le script démarre lui-même un PostgreSQL éphémère (initdb dans un dossier
temporaire, écoute sur 127.0.0.1 seulement, authentification « trust »), le
détruit à la fin, et écrit RESULTS_PG.md.

C      : l'expérience C de P1, inchangée (9 événements, 4 pendant l'arrêt du
         moteur), jouée RUNS_C fois sur PostgreSQL.
RACE   : la même livraison d'un événement par 8 connexions en même temps. SQLite
         sérialisait les écritures ; PostgreSQL non, c'est donc la clé unique qui
         doit arbitrer.
CRASH  : deux arrêts brutaux pendant que le moteur ingère 20000 événements,
         puis reprise : (a) le processus du moteur est tué par SIGKILL, (b) le
         serveur PostgreSQL lui-même est arrêté sans nettoyage (`pg_ctl -m immediate`).
         On vérifie que le curseur et les événements enregistrés concordent, puis
         que chaque événement est traité exactement une fois après la reprise.
"""

import os
import random
import shutil
import signal
import subprocess
import sys
import tempfile
import threading
import time
from collections import Counter
from datetime import datetime

import psycopg

from engine import PollingHook
from engine_pg import PgStore
from experiment import HOOK, STRATEGIES_C, build, fmt_ids, free_port
from fake_service import FakeService

RUNS_C = 5
RACE_EVENTS = 1000
RACE_THREADS = 8
RACE_RUNS = 5
CRASH_EVENTS = 20000
CRASH_RUNS = 5


# --------------------------------------------------------------------------
# PostgreSQL éphémère
# --------------------------------------------------------------------------

class Cluster:
    def __init__(self):
        self.dir = tempfile.mkdtemp(prefix="hooks-poc-pg-")
        self.port = free_port()
        self.n = 0
        subprocess.run(["initdb", "-D", self.dir, "-A", "trust", "-U", "proto"],
                       check=True, capture_output=True)

    def start(self):
        subprocess.run(
            ["pg_ctl", "-D", self.dir, "-w", "-l", os.path.join(self.dir, "log.txt"),
             "-o", f"-c listen_addresses=127.0.0.1 -c port={self.port} -c unix_socket_directories=",
             "start"],
            check=True, capture_output=True)

    def stop(self, mode="fast"):
        subprocess.run(["pg_ctl", "-D", self.dir, "-m", mode, "-w", "stop"],
                       check=True, capture_output=True)

    def dsn(self, db="postgres"):
        return f"host=127.0.0.1 port={self.port} user=proto dbname={db}"

    def new_db(self):
        self.n += 1
        name = f"proto_{self.n}"
        with psycopg.connect(self.dsn(), autocommit=True) as conn:
            conn.execute(f"CREATE DATABASE {name}")
        return self.dsn(name)

    def version(self):
        with psycopg.connect(self.dsn(), autocommit=True) as conn:
            return conn.execute("SELECT version()").fetchone()[0]

    def destroy(self):
        try:
            self.stop("immediate")
        except Exception:
            pass
        shutil.rmtree(self.dir, ignore_errors=True)


# --------------------------------------------------------------------------
# C. Redémarrage du moteur (copie de experiment.scenario_c, store PostgreSQL)
# --------------------------------------------------------------------------

def scenario_c(cluster):
    rows = []
    for name, cfg, dedup in STRATEGIES_C:
        service = FakeService()
        dsn = cluster.new_db()
        port = free_port()

        # Phase 1 : le moteur tourne, 3 événements.
        store = PgStore(dsn, dedup=dedup)
        hook = build(store=store, service=service, port=port, **cfg)
        hook.start()
        if cfg["kind"] in ("webhook", "hybrid"):
            service.subscribe(hook.url)
        for i in range(1, 4):
            service.emit({"sujet": f"mail {i}"})
            time.sleep(0.1)
        time.sleep(1.5)

        # Phase 2 : arrêt du moteur, 4 événements pendant l'arrêt.
        hook.stop()
        store.close()
        for i in range(4, 8):
            service.emit({"sujet": f"mail {i}"})
        service.flush()
        lost_webhooks = service.webhooks_failed

        # Phase 3 : redémarrage sur la même base, puis 2 nouveaux événements.
        restart_at = time.time()
        store = PgStore(dsn, dedup=dedup)
        hook = build(store=store, service=service, port=port, **cfg)
        hook.start()
        time.sleep(2.5)
        for i in range(8, 10):
            service.emit({"sujet": f"mail {i}"})
            time.sleep(0.1)
        time.sleep(1.5)
        hook.stop()
        service.stop()

        execs = store.executions()
        per_event = Counter(int(e[0]) for e in execs)
        all_ids = range(1, 10)
        catch_up = [s - restart_at for eid, _, _, s in execs if 4 <= int(eid) <= 7 and s >= restart_at]
        rows.append({
            "name": name,
            "ok": sum(1 for i in all_ids if per_event[i] == 1),
            "missed": [i for i in all_ids if per_event[i] == 0],
            "doubled": [i for i in all_ids if per_event[i] > 1],
            "lost_webhooks": lost_webhooks,
            "catch_up": max(catch_up) if len(catch_up) == 4 else None,
        })
        store.close()
    return rows


# --------------------------------------------------------------------------
# RACE. Un même événement livré par 8 connexions en même temps
# --------------------------------------------------------------------------

def scenario_race(cluster):
    dsn = cluster.new_db()
    store = PgStore(dsn, dedup=True)
    barrier = threading.Barrier(RACE_THREADS)
    started = Counter()  # event_id -> nombre de True renvoyés par ingest
    lock = threading.Lock()

    def worker(k):
        for event_id in range(1, RACE_EVENTS + 1):
            barrier.wait()
            event = {"id": event_id, "created_at": time.time()}
            if store.ingest(HOOK, event, f"canal-{k}"):
                with lock:
                    started[event_id] += 1

    threads = [threading.Thread(target=worker, args=(k,)) for k in range(RACE_THREADS)]
    t0 = time.time()
    for t in threads:
        t.start()
    for t in threads:
        t.join()
    elapsed = time.time() - t0
    execs = Counter(int(e[0]) for e in store.executions())
    store.close()
    ids = range(1, RACE_EVENTS + 1)
    return {
        "attempts": RACE_EVENTS * RACE_THREADS,
        "events": RACE_EVENTS,
        "once": sum(1 for i in ids if execs[i] == 1 and started[i] == 1),
        "doubled": sum(1 for i in ids if execs[i] > 1),
        "missed": sum(1 for i in ids if execs[i] == 0),
        "elapsed": elapsed,
    }


# --------------------------------------------------------------------------
# CRASH. Arrêt brutal pendant l'ingestion, puis reprise
# --------------------------------------------------------------------------

def engine_child(dsn, service_url):
    """Processus du moteur : interroge sans pause jusqu'à être tué (ou à avoir tout vu)."""
    store = PgStore(dsn)
    hook = PollingHook(store, HOOK, service_url, 0, persist_cursor=True, start_from="zero")
    hook.cursor = store.get_cursor(HOOK) or 0
    while True:
        before = hook.cursor
        hook.poll_once()
        if hook.cursor == before:
            return  # plus rien à lire


def check(store, total):
    """Renvoie l'état après un arrêt : le curseur et les événements concordent-ils ?"""
    execs = [int(e[0]) for e in store.executions()]
    cursor = store.get_cursor(HOOK)
    counts = Counter(execs)
    return {
        "cursor": cursor,
        "executions": len(execs),
        "consistent": cursor == (max(execs) if execs else 0)
                      and sorted(execs) == list(range(1, len(execs) + 1)),
        "duplicates": sum(1 for n in counts.values() if n > 1),
    }


def resume_and_verify(cluster, dsn, service, total):
    store = PgStore(dsn)
    hook = PollingHook(store, HOOK, service.url, 0, persist_cursor=True, start_from="zero")
    hook.cursor = store.get_cursor(HOOK) or 0
    while hook.cursor < total:
        hook.poll_once()
    per_event = Counter(int(e[0]) for e in store.executions())
    store.close()
    ids = range(1, total + 1)
    return {
        "once": sum(1 for i in ids if per_event[i] == 1),
        "missed": sum(1 for i in ids if per_event[i] == 0),
        "doubled": sum(1 for i in ids if per_event[i] > 1),
    }


def scenario_crash(cluster, kind, seed):
    """kind = 'engine' (SIGKILL du moteur) ou 'server' (PostgreSQL arrêté sans nettoyage)."""
    rows = []
    rng = random.Random(seed)
    for run in range(CRASH_RUNS):
        service = FakeService()
        for i in range(CRASH_EVENTS):
            service.emit({"sujet": f"mail {i + 1}"})
        dsn = cluster.new_db()
        setup = PgStore(dsn)
        setup.set_cursor(HOOK, 0)
        setup.close()

        delay = rng.uniform(0.3, 4.0)
        if kind == "engine":
            child = subprocess.Popen([sys.executable, __file__, "--engine", dsn, service.url])
            time.sleep(delay)
            child.send_signal(signal.SIGKILL)
            child.wait()
        else:
            store = PgStore(dsn)
            hook = PollingHook(store, HOOK, service.url, 0, persist_cursor=True, start_from="zero")
            hook.cursor = 0
            killer = threading.Timer(delay, cluster.stop, args=("immediate",))
            killer.start()
            try:
                while hook.cursor < CRASH_EVENTS:
                    hook.poll_once()
            except psycopg.Error:
                pass
            killer.join()
            store.close()
            cluster.start()

        probe = PgStore(dsn)
        state = check(probe, CRASH_EVENTS)
        probe.close()
        state.update(resume_and_verify(cluster, dsn, service, CRASH_EVENTS))
        service.stop()
        state["interrupted"] = 0 < state["executions"] < CRASH_EVENTS
        rows.append(state)
    return rows


# --------------------------------------------------------------------------
# Rapport
# --------------------------------------------------------------------------

def write_report(cluster, c_runs, race_runs, crash_engine, crash_server, path="RESULTS_PG.md"):
    import psycopg as pg
    lines = [
        "# Résultats du prototype : le Store de hooks sur PostgreSQL",
        "",
        f"Généré par `experiment_pg.py` le {datetime.now():%Y-%m-%d à %H:%M}.",
        f"- Serveur : `{cluster.version()}`",
        f"- Pilote : psycopg {pg.__version__}, libpq {pg.pq.version()}",
        f"- Python : {sys.version.split()[0]}",
        "- Réglages PostgreSQL : ceux par défaut (`fsync`, `synchronous_commit` à `on`, isolation `READ COMMITTED`).",
        "",
        f"## C. Redémarrage du moteur : {RUNS_C} exécutions",
        "",
        "Mêmes 9 événements que sur SQLite : 3 avant l'arrêt, **4 pendant que le moteur est arrêté**, 2 après.",
        "Chaque cellule « une fois » liste le résultat de chaque exécution, dans l'ordre.",
        "",
        "| Stratégie | Traités une fois (par exécution) | Manqués (union) | Traités deux fois (union) | Webhooks perdus | Rattrapage max |",
        "| --- | --- | --- | --- | --- | --- |",
    ]
    for k, (name, _, _) in enumerate(STRATEGIES_C):
        rs = [run[k] for run in c_runs]
        missed = sorted({i for r in rs for i in r["missed"]})
        doubled = sorted({i for r in rs for i in r["doubled"]})
        catch = [r["catch_up"] for r in rs if r["catch_up"] is not None]
        lines.append(
            f"| {name} | {', '.join(str(r['ok']) + '/9' for r in rs)} | {fmt_ids(missed)}"
            f" | {fmt_ids(doubled)} | {', '.join(str(r['lost_webhooks']) for r in rs)}"
            f" | {(f'{max(catch) * 1000:.0f} ms' if catch else '—')} |"
        )
    lines += [
        "",
        f"## RACE. Un événement livré par {RACE_THREADS} connexions en même temps",
        "",
        f"{RACE_EVENTS} événements, chacun présenté simultanément par {RACE_THREADS} threads"
        f" (une barrière les lâche ensemble), soit {RACE_EVENTS * RACE_THREADS} appels à `ingest()`.",
        "Attendu : chaque événement démarre exactement un workflow.",
        "",
        "| Exécution | Événements | Appels | Exactement un workflow | Doublés | Manqués | Durée |",
        "| ---: | ---: | ---: | ---: | ---: | ---: | ---: |",
    ]
    for n, r in enumerate(race_runs, 1):
        lines.append(f"| {n} | {r['events']} | {r['attempts']} | {r['once']} | {r['doubled']}"
                     f" | {r['missed']} | {r['elapsed']:.1f} s |")

    for title, rows, what in [
        ("CRASH (a). Moteur tué par SIGKILL pendant l'ingestion", crash_engine,
         "Le moteur tourne dans un processus à part, tué après un délai aléatoire ; PostgreSQL continue."),
        ("CRASH (b). PostgreSQL arrêté sans nettoyage pendant l'ingestion", crash_server,
         "`pg_ctl -m immediate` : le serveur est abattu sans checkpoint ; on le relance, il rejoue son journal."),
    ]:
        lines += [
            "",
            f"## {title}",
            "",
            f"{what} {CRASH_EVENTS} événements existent déjà chez le service ; le moteur les ingère un par transaction.",
            "Après l'arrêt, on lit l'état **avant** de relancer le moteur : le curseur doit valoir le dernier événement"
            " enregistré, sans trou ni doublon. Puis le moteur reprend jusqu'au bout.",
            "",
            "| Exécution | Arrêt en plein milieu | Enregistrés à l'arrêt | Curseur | Cohérent | Doublons à l'arrêt"
            " | Après reprise : une fois | Manqués | Doublés |",
            "| ---: | --- | ---: | ---: | --- | ---: | ---: | ---: | ---: |",
        ]
        for n, r in enumerate(rows, 1):
            lines.append(
                f"| {n} | {'oui' if r['interrupted'] else 'non'} | {r['executions']} | {r['cursor']}"
                f" | {'oui' if r['consistent'] else 'NON'} | {r['duplicates']} | {r['once']}/{CRASH_EVENTS}"
                f" | {r['missed']} | {r['doubled']} |"
            )
    lines.append("")
    with open(path, "w", encoding="utf-8") as f:
        f.write("\n".join(lines))


def main():
    cluster = Cluster()
    cluster.start()
    try:
        print(cluster.version())
        c_runs = []
        for n in range(RUNS_C):
            print(f"C, exécution {n + 1}/{RUNS_C}")
            c_runs.append(scenario_c(cluster))
            for r in c_runs[-1]:
                print(f"  {r['name']}: {r['ok']}/9, manqués {r['missed'] or '—'}, doublés {r['doubled'] or '—'}")
        print("RACE")
        race_runs = [scenario_race(cluster) for _ in range(RACE_RUNS)]
        for r in race_runs:
            print(f"  {r}")
        print("CRASH (a) moteur tué")
        crash_engine = scenario_crash(cluster, "engine", seed=11)
        for r in crash_engine:
            print(f"  {r}")
        print("CRASH (b) serveur abattu")
        crash_server = scenario_crash(cluster, "server", seed=12)
        for r in crash_server:
            print(f"  {r}")
        write_report(cluster, c_runs, race_runs, crash_engine, crash_server)
        print("Résultats écrits dans RESULTS_PG.md")
    finally:
        cluster.destroy()


if __name__ == "__main__":
    if len(sys.argv) == 4 and sys.argv[1] == "--engine":
        engine_child(sys.argv[2], sys.argv[3])
    else:
        main()
