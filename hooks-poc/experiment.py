"""Lance les trois expériences et écrit RESULTS.md.

    python3 experiment.py            # environ 1 min 30, aucune dépendance externe

A. Latence et coût      : même suite de 20 événements, quatre stratégies.
B. Doublons de webhook  : 30 % des webhooks livrés deux fois, avec et sans déduplication.
C. Redémarrage          : moteur arrêté pendant que 4 événements se produisent.

Le temps est compressé (intervalles de polling de l'ordre de la seconde) pour
que tout tourne vite ; seuls les rapports entre stratégies comptent.
"""

import os
import random
import socket
import statistics
import tempfile
import time
from collections import Counter
from datetime import datetime

from engine import HybridHook, PollingHook, Store, WebhookReceiver
from fake_service import FakeService

HOOK = "nouveau_mail"


def free_port():
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def new_db():
    fd, path = tempfile.mkstemp(suffix=".sqlite3")
    os.close(fd)
    return path


def build(kind, store, service, port, interval=None, persist=True, start_from="now"):
    if kind == "polling":
        return PollingHook(store, HOOK, service.url, interval,
                           persist_cursor=persist, start_from=start_from)
    if kind == "webhook":
        return WebhookReceiver(store, HOOK, port)
    if kind == "hybrid":
        return HybridHook(store, HOOK, service.url, port, interval)
    raise ValueError(kind)


def percentile(values, p):
    values = sorted(values)
    k = max(0, min(len(values) - 1, round(p / 100 * (len(values) - 1))))
    return values[k]


# --------------------------------------------------------------------------
# A. Latence et coût
# --------------------------------------------------------------------------

STRATEGIES_A = [
    ("Polling toutes les 0,5 s", dict(kind="polling", interval=0.5)),
    ("Polling toutes les 2 s", dict(kind="polling", interval=2.0)),
    ("Webhook seul", dict(kind="webhook")),
    ("Hybride (webhook + rattrapage 5 s)", dict(kind="hybrid", interval=5.0)),
]
DURATION_A = 15.0
EVENTS_A = 20


def scenario_a():
    rows = []
    for name, cfg in STRATEGIES_A:
        service = FakeService()
        store = Store(new_db())
        hook = build(store=store, service=service, port=free_port(), **cfg)
        hook.start()
        if cfg["kind"] in ("webhook", "hybrid"):
            service.subscribe(hook.url)
        calls_at_start = service.api_calls

        rng = random.Random(7)  # même suite d'événements pour toutes les stratégies
        t0 = time.time()
        for i in range(EVENTS_A):
            time.sleep(rng.uniform(0.1, 0.5))
            service.emit({"sujet": f"mail {i + 1}"})
        time.sleep(DURATION_A - (time.time() - t0))
        hook.stop()
        service.stop()

        execs = store.executions()
        latencies_ms = [(started - created) * 1000 for _, _, created, started in execs]
        calls = service.api_calls - calls_at_start
        rows.append({
            "name": name,
            "detected": len({e[0] for e in execs}),
            "mean": statistics.mean(latencies_ms),
            "p95": percentile(latencies_ms, 95),
            "max": max(latencies_ms),
            "calls": calls,
            "calls_per_min": calls / DURATION_A * 60,
            "by_via": Counter(e[1] for e in execs),
        })
        store.close()
        print(f"  A · {name}: moyenne {rows[-1]['mean']:.0f} ms, {calls} appels d'API")
    return rows


# --------------------------------------------------------------------------
# B. Doublons de webhook
# --------------------------------------------------------------------------

EVENTS_B = 30
DUP_RATE_B = 0.3


def scenario_b():
    rows = []
    for name, dedup in [("Sans déduplication", False), ("Avec clé unique (hook, événement)", True)]:
        service = FakeService(dup_rate=DUP_RATE_B, seed=3)
        store = Store(new_db(), dedup=dedup)
        hook = WebhookReceiver(store, HOOK, free_port())
        hook.start()
        service.subscribe(hook.url)
        for i in range(EVENTS_B):
            service.emit({"sujet": f"mail {i + 1}"})
            time.sleep(0.02)
        service.flush()
        time.sleep(0.3)
        hook.stop()
        service.stop()
        execs = store.executions()
        per_event = Counter(e[0] for e in execs)
        rows.append({
            "name": name,
            "events": EVENTS_B,
            "deliveries": service.webhooks_delivered,
            "executions": len(execs),
            "doubled": sum(1 for n in per_event.values() if n > 1),
        })
        store.close()
        print(f"  B · {name}: {len(execs)} workflows pour {EVENTS_B} événements")
    return rows


# --------------------------------------------------------------------------
# C. Redémarrage du moteur
# --------------------------------------------------------------------------

STRATEGIES_C = [
    ("Polling, curseur persisté en base + clé unique",
     dict(kind="polling", interval=0.5), True),
    ("Polling, curseur en mémoire qui repart de 0",
     dict(kind="polling", interval=0.5, persist=False, start_from="zero"), False),
    ("Polling, curseur en mémoire qui repart de « maintenant »",
     dict(kind="polling", interval=0.5, persist=False, start_from="now"), False),
    ("Webhook seul + clé unique",
     dict(kind="webhook"), True),
    ("Hybride (webhook + rattrapage 1 s) + clé unique",
     dict(kind="hybrid", interval=1.0), True),
]


def scenario_c():
    rows = []
    for name, cfg, dedup in STRATEGIES_C:
        service = FakeService()
        db = new_db()
        port = free_port()

        # Phase 1 : le moteur tourne, 3 événements.
        store = Store(db, dedup=dedup)
        hook = build(store=store, service=service, port=port, **cfg)
        hook.start()
        if cfg["kind"] in ("webhook", "hybrid"):
            service.subscribe(hook.url)
        for i in range(1, 4):
            service.emit({"sujet": f"mail {i}"})
            time.sleep(0.1)
        time.sleep(1.5)

        # Phase 2 : arrêt du moteur (processus tué), 4 événements pendant l'arrêt.
        hook.stop()
        store.close()
        for i in range(4, 8):
            service.emit({"sujet": f"mail {i}"})
        service.flush()
        lost_webhooks = service.webhooks_failed

        # Phase 3 : redémarrage sur la même base, puis 2 nouveaux événements.
        restart_at = time.time()
        store = Store(db, dedup=dedup)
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
        missed = [i for i in all_ids if per_event[i] == 0]
        doubled = [i for i in all_ids if per_event[i] > 1]
        catch_up = [s - restart_at for eid, _, _, s in execs if 4 <= int(eid) <= 7 and s >= restart_at]
        rows.append({
            "name": name,
            "ok": sum(1 for i in all_ids if per_event[i] == 1),
            "missed": missed,
            "doubled": doubled,
            "lost_webhooks": lost_webhooks,
            "catch_up": max(catch_up) if len(catch_up) == 4 else None,
        })
        store.close()
        print(f"  C · {name}: manqués {missed or '—'}, doublés {doubled or '—'}")
    return rows


# --------------------------------------------------------------------------
# Rapport
# --------------------------------------------------------------------------

def fmt_ids(ids):
    return ", ".join(f"n°{i}" for i in ids) if ids else "aucun"


def write_report(a, b, c, path="RESULTS.md"):
    lines = [
        "# Résultats du prototype : détection des événements",
        "",
        f"Généré par `experiment.py` le {datetime.now():%Y-%m-%d à %H:%M}. "
        "Service simulé en local, temps compressé : seuls les rapports entre stratégies comptent.",
        "",
        "## A. Latence et coût",
        "",
        f"La même suite de {EVENTS_A} événements, espacés de 0,1 à 0,5 s, sur une fenêtre de {DURATION_A:.0f} s.",
        "La latence va de la création de l'événement chez le service au démarrage du workflow.",
        "",
        "| Stratégie | Détectés | Latence moyenne | p95 | Max | Appels d'API | Appels / min |",
        "| --- | ---: | ---: | ---: | ---: | ---: | ---: |",
    ]
    for r in a:
        lines.append(
            f"| {r['name']} | {r['detected']}/{EVENTS_A} | {r['mean']:.0f} ms | {r['p95']:.0f} ms"
            f" | {r['max']:.0f} ms | {r['calls']} | {r['calls_per_min']:.0f} |"
        )
    lines += [
        "",
        "Les appels du polling ont lieu même quand il ne se passe rien : ils se répètent pour chaque hook "
        "actif de chaque utilisateur, et sont décomptés du quota d'API du service.",
        "",
        "## B. Webhooks livrés en double",
        "",
        f"{EVENTS_B} événements, {DUP_RATE_B:.0%} des webhooks livrés deux fois.",
        "",
        "| Moteur | Événements | Webhooks reçus | Workflows démarrés | Événements traités deux fois |",
        "| --- | ---: | ---: | ---: | ---: |",
    ]
    for r in b:
        lines.append(
            f"| {r['name']} | {r['events']} | {r['deliveries']} | {r['executions']} | {r['doubled']} |"
        )
    lines += [
        "",
        "## C. Redémarrage du moteur",
        "",
        "9 événements au total : 3 avant l'arrêt, **4 pendant que le moteur est arrêté**, 2 après le redémarrage. "
        "Attendu : chaque événement démarre exactement un workflow.",
        "",
        "| Stratégie | Traités une fois | Manqués | Traités deux fois | Webhooks perdus | Rattrapage après redémarrage |",
        "| --- | ---: | --- | --- | ---: | ---: |",
    ]
    for r in c:
        catch = f"{r['catch_up']:.1f} s".replace(".", ",") if r["catch_up"] is not None else "—"
        lines.append(
            f"| {r['name']} | {r['ok']}/9 | {fmt_ids(r['missed'])} | {fmt_ids(r['doubled'])}"
            f" | {r['lost_webhooks']} | {catch} |"
        )
    lines.append("")
    with open(path, "w", encoding="utf-8") as f:
        f.write("\n".join(lines))


def main():
    print("Expérience A : latence et coût")
    a = scenario_a()
    print("Expérience B : doublons")
    b = scenario_b()
    print("Expérience C : redémarrage")
    c = scenario_c()
    write_report(a, b, c)
    print("Résultats écrits dans RESULTS.md")


if __name__ == "__main__":
    main()
