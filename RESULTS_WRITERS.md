# Résultats du prototype : SQLite et PostgreSQL avec deux processus qui écrivent

Généré par `experiment_writers.py` le 2026-12-06 à 15:17.
- SQLite 3.54.0 (module `sqlite3` de Python), WAL, `synchronous=FULL`, `busy_timeout` 5000 ms sauf mention, `BEGIN IMMEDIATE` pour écrire.
- PostgreSQL 18.7, psycopg 3.3.6, réglages par défaut.
- Python 3.14.10, une connexion par processus, aucun verrou Python.

## RACE. Un événement présenté par 8 processus en même temps

300 événements ; une barrière lâche les 8 processus ensemble sur chacun.
« Refus » : écritures rejetées par la base (SQLite : `database is locked`).

| Base | Exécution | Exactement un workflow | Doublés | Manqués | Refus | Durée |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| sqlite | 1 | 300/300 | 0 | 0 | 0 | 10.2 s |
| sqlite | 2 | 300/300 | 0 | 0 | 0 | 11.2 s |
| sqlite | 3 | 300/300 | 0 | 0 | 0 | 12.1 s |
| postgresql | 1 | 300/300 | 0 | 0 | 0 | 0.3 s |
| postgresql | 2 | 300/300 | 0 | 0 | 0 | 0.3 s |
| postgresql | 3 | 300/300 | 0 | 0 | 0 | 0.3 s |

## MIX. Le worker ingère pendant que l'API lit et écrit, 20 s

API : une requête toutes les 20 ms, 80 % de lectures (50 dernières exécutions), 20 % de créations de workflow (1 + 5 lignes, une transaction).
Débit du worker : 5 événements/s (bien au-delà des personas), puis sans limite.

| Base | Débit visé | Événements/s | Worker p99 | Worker max | Lecture p50 / p99 | Écriture p50 / p99 | Écriture max | Refus |
| --- | --- | ---: | ---: | ---: | --- | --- | ---: | ---: |
| sqlite | 5/s | 5 | 1.7 ms | 1.7 ms | 0.1 ms / 0.2 ms | 0.6 ms / 1.2 ms | 1.6 ms | 0 |
| sqlite | sans limite | 27036 | 0.1 ms | 35.8 ms | 0.0 ms / 0.0 ms | 66.4 ms / 1419.3 ms | 1419.3 ms | 3 |
| postgresql | 5/s | 5 | 2.5 ms | 2.5 ms | 0.4 ms / 0.8 ms | 2.1 ms / 3.1 ms | 4.4 ms | 0 |
| postgresql | sans limite | 8175 | 0.2 ms | 5.2 ms | 0.1 ms / 0.2 ms | 0.3 ms / 0.6 ms | 1.0 ms | 0 |

## LONG. Le worker tient une transaction d'écriture 3 s

Pendant ce temps, l'API continue de lire et de créer des workflows (lignes sans rapport).

| Base | busy_timeout | Lecture max | Écriture max | Écritures réussies | Refus |
| --- | --- | ---: | ---: | ---: | ---: |
| sqlite | 5000 ms | 0.2 ms | 3052.9 ms | 12 | 0 |
| sqlite | 1000 ms | 0.1 ms | 356.2 ms | 16 | 2 |
| postgresql | — | 0.6 ms | 3.2 ms | 42 | 0 |

## BACKUP. Sauvegarde à chaud pendant l'ingestion de 200000 événements

SQLite : API de sauvegarde en ligne (`Connection.backup`, ce que fait `.backup`). PostgreSQL : `pg_dump -Fc` puis `pg_restore` dans une base neuve.
On vérifie la copie restaurée : curseur = dernier événement, sans trou ni doublon.

| Base | Prise en plein milieu | Événements dans la copie | Curseur | Cohérente | Doublons | Durée sauvegarde + restauration | Worker p99 / max pendant ce temps |
| --- | --- | ---: | ---: | --- | ---: | ---: | --- |
| sqlite | oui | 36780 | 36780 | oui | 0 | 0.01 s | 0.1 ms / 29.4 ms |
| postgresql | oui | 11288 | 11288 | oui | 0 | 0.11 s | 0.1 ms / 6.2 ms |

## CRASH. Worker SQLite tué par SIGKILL pendant l'ingestion de 200000 événements

| Exécution | Arrêt en plein milieu | Enregistrés | Curseur | Cohérent | Doublons | Après reprise : une fois | Manqués | Doublés |
| ---: | --- | ---: | ---: | --- | ---: | ---: | ---: | ---: |
| 1 | oui | 22543 | 22543 | oui | 0 | 200000/200000 | 0 | 0 |
| 2 | oui | 56705 | 56705 | oui | 0 | 200000/200000 | 0 | 0 |
| 3 | oui | 54207 | 54207 | oui | 0 | 200000/200000 | 0 | 0 |
| 4 | oui | 43861 | 43861 | oui | 0 | 200000/200000 | 0 | 0 |
| 5 | oui | 25883 | 25883 | oui | 0 | 200000/200000 | 0 | 0 |
