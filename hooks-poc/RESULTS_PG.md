# Résultats du prototype : le Store de hooks sur PostgreSQL

Généré par `experiment_pg.py` le 2026-12-06 à 10:04.
- Serveur : `PostgreSQL 18.7 on aarch64-apple-darwin25.6.0, compiled by clang version 21.1.8, 64-bit`
- Pilote : psycopg 3.3.6, libpq 180007
- Python : 3.14.10
- Réglages PostgreSQL : ceux par défaut (`fsync`, `synchronous_commit` à `on`, isolation `READ COMMITTED`).

## C. Redémarrage du moteur : 5 exécutions

Mêmes 9 événements que sur SQLite : 3 avant l'arrêt, **4 pendant que le moteur est arrêté**, 2 après.
Chaque cellule « une fois » liste le résultat de chaque exécution, dans l'ordre.

| Stratégie | Traités une fois (par exécution) | Manqués (union) | Traités deux fois (union) | Webhooks perdus | Rattrapage max |
| --- | --- | --- | --- | --- | --- |
| Polling, curseur persisté en base + clé unique | 9/9, 9/9, 9/9, 9/9, 9/9 | aucun | aucun | 0, 0, 0, 0, 0 | 14 ms |
| Polling, curseur en mémoire qui repart de 0 | 6/9, 6/9, 6/9, 6/9, 6/9 | aucun | n°1, n°2, n°3 | 0, 0, 0, 0, 0 | 12 ms |
| Polling, curseur en mémoire qui repart de « maintenant » | 5/9, 5/9, 5/9, 5/9, 5/9 | n°4, n°5, n°6, n°7 | aucun | 0, 0, 0, 0, 0 | — |
| Webhook seul + clé unique | 5/9, 5/9, 5/9, 5/9, 5/9 | n°4, n°5, n°6, n°7 | aucun | 4, 4, 4, 4, 4 | — |
| Hybride (webhook + rattrapage 1 s) + clé unique | 9/9, 9/9, 9/9, 9/9, 9/9 | aucun | aucun | 4, 4, 4, 4, 4 | 16 ms |

## RACE. Un événement livré par 8 connexions en même temps

1000 événements, chacun présenté simultanément par 8 threads (une barrière les lâche ensemble), soit 8000 appels à `ingest()`.
Attendu : chaque événement démarre exactement un workflow.

| Exécution | Événements | Appels | Exactement un workflow | Doublés | Manqués | Durée |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 1000 | 8000 | 1000 | 0 | 0 | 1.0 s |
| 2 | 1000 | 8000 | 1000 | 0 | 0 | 1.0 s |
| 3 | 1000 | 8000 | 1000 | 0 | 0 | 1.0 s |
| 4 | 1000 | 8000 | 1000 | 0 | 0 | 1.0 s |
| 5 | 1000 | 8000 | 1000 | 0 | 0 | 1.0 s |

## CRASH (a). Moteur tué par SIGKILL pendant l'ingestion

Le moteur tourne dans un processus à part, tué après un délai aléatoire ; PostgreSQL continue. 20000 événements existent déjà chez le service ; le moteur les ingère un par transaction.
Après l'arrêt, on lit l'état **avant** de relancer le moteur : le curseur doit valoir le dernier événement enregistré, sans trou ni doublon. Puis le moteur reprend jusqu'au bout.

| Exécution | Arrêt en plein milieu | Enregistrés à l'arrêt | Curseur | Cohérent | Doublons à l'arrêt | Après reprise : une fois | Manqués | Doublés |
| ---: | --- | ---: | ---: | --- | ---: | ---: | ---: | ---: |
| 1 | oui | 12965 | 12965 | oui | 0 | 20000/20000 | 0 | 0 |
| 2 | oui | 16182 | 16182 | oui | 0 | 20000/20000 | 0 | 0 |
| 3 | non | 20000 | 20000 | oui | 0 | 20000/20000 | 0 | 0 |
| 4 | oui | 11795 | 11795 | oui | 0 | 20000/20000 | 0 | 0 |
| 5 | oui | 14046 | 14046 | oui | 0 | 20000/20000 | 0 | 0 |

## CRASH (b). PostgreSQL arrêté sans nettoyage pendant l'ingestion

`pg_ctl -m immediate` : le serveur est abattu sans checkpoint ; on le relance, il rejoue son journal. 20000 événements existent déjà chez le service ; le moteur les ingère un par transaction.
Après l'arrêt, on lit l'état **avant** de relancer le moteur : le curseur doit valoir le dernier événement enregistré, sans trou ni doublon. Puis le moteur reprend jusqu'au bout.

| Exécution | Arrêt en plein milieu | Enregistrés à l'arrêt | Curseur | Cohérent | Doublons à l'arrêt | Après reprise : une fois | Manqués | Doublés |
| ---: | --- | ---: | ---: | --- | ---: | ---: | ---: | ---: |
| 1 | oui | 13908 | 13908 | oui | 0 | 20000/20000 | 0 | 0 |
| 2 | oui | 18000 | 18000 | oui | 0 | 20000/20000 | 0 | 0 |
| 3 | oui | 18538 | 18538 | oui | 0 | 20000/20000 | 0 | 0 |
| 4 | oui | 5636 | 5636 | oui | 0 | 20000/20000 | 0 | 0 |
| 5 | oui | 2300 | 2300 | oui | 0 | 20000/20000 | 0 | 0 |
