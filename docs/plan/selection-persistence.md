# Technology selection: persistence

- Status: **Proposed**. It is confirmed or revised by two tickets of the
  [wayfinder map](https://github.com/Holo-Org/Area/issues/6):
  [Does PostgreSQL hold when the hooks prototype's store runs on it?](https://github.com/Holo-Org/Area/issues/8)
  and then [Do we keep PostgreSQL as the database?](https://github.com/Holo-Org/Area/issues/9).
- Date: 2026-11-30
- Owners: P1 (engine data), P4 (database operations, backups)

## Proposal

**PostgreSQL** as the single database. The data-access layer (ORM or query builder) follows the backend
framework, so it is chosen with it.

## What "persistence" covers here

Everything the product must still know after a restart:

| Data | Why it is sensitive or tricky |
| --- | --- |
| Users, local credentials, linked external identities (OIDC) | Personal data (SEC-GDPR); password hashes |
| Service subscriptions and their delegated OAuth tokens | Third-party secrets the hooks use with no user present |
| Workflows, nodes, the mapping between node outputs and inputs | Validated when saved; must not encode four reactions as a maximum |
| Hook state: a cursor per hook, and the keys of events already seen | Must be written atomically, or events are lost or replayed |
| Execution records | Shown on both clients; retention must be enforced (SEC-GDPR) |
| Backups | Timestamped, restorable with one command (SYS-BACKUP) |

## The requirement that decides it

P1's hooks prototype measured what makes event detection reliable (see
[architectural questions](architectural-questions.md)). Two mechanisms carry it, and both are database
features:

1. **A unique key `(hook, event)`**: an event delivered twice, by two channels, or after a restart starts
   one workflow only. In experiment B, a naive engine started 38 workflows for 30 events; with the key,
   30.
2. **The cursor written in the same transaction as the event**: in experiment C, only a persisted cursor
   processed all 9 events exactly once across a restart. A cursor kept in memory either replayed 3 or
   skipped 4.

So the store must be **relational and transactional, with unique constraints**.

## Candidates

| | PostgreSQL | SQLite | A document store (MongoDB) |
| --- | --- | --- | --- |
| Unique constraints and multi-row transactions | Yes | Yes | Weaker fit: the data is a graph of related records |
| The server and the hook worker writing at the same time | Yes | One writer at a time | Yes |
| Backups and restore | `pg_dump` / `pg_restore` | Copy one file | `mongodump` |
| Can also carry a job queue later (ENG-ASYNC) | Yes, with a Postgres-backed queue, no extra service | No | Possible |
| In nixpkgs, as a NixOS service | Yes | Library only | Yes |

**SQLite** is what the prototype used, and it proved the mechanisms. It is set aside because the server
and the separate hook worker write concurrently, and SQLite serialises writers. **A document store** is set
aside because users, subscriptions, workflows, nodes and executions reference each other, and the
deduplication relies on constraints and transactions.

## Security

- Third-party tokens are the most sensitive data. Encrypting them at rest is SEC-CRYPTO, a candidate for
  the MVP revision of the feature selection. Until then, the database is reachable only from the server and
  the worker.
- The database credentials reach the services through the environment, never through committed files
  (SYS-SECRETS).

## Evidence still owed

- Port the prototype's `Store` to PostgreSQL and rerun experiment C against it (the prototype ticket
  above).
- Commit the prototype itself, so the evidence above is reproducible from the repository (task T03 in
  the [task breakdown](task-breakdown.md)).
