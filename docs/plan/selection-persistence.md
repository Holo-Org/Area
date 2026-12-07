# Technology selection: persistence

- Status: Decided by [Do we keep PostgreSQL as the database?](https://github.com/Holo-Org/Area/issues/9),
  on the evidence of [Does PostgreSQL hold when the hooks prototype's store runs on it?](https://github.com/Holo-Org/Area/issues/8)
  and of the two-writer prototype below. Argued against its alternatives in its case,
  [Do we keep PostgreSQL 18 as the database?](https://github.com/Holo-Org/Area/issues/54), on
  [the cases' criteria](criteria.md).
- Date: 2026-11-30, decided 2026-12-06
- Owners: P1 (engine data), P4 (database operations, backups)

## Decision

**PostgreSQL 18** as the single database, pinned on both paths (`pkgs.postgresql_18` on NixOS, `postgres:18`
with Docker Compose). The data-access layer is decided separately:
[Which data-access layer do we use: an ORM or a query builder?](https://github.com/Holo-Org/Area/issues/10).

## What "persistence" covers here

Everything the product must still know after a restart:

| Data | Why it is sensitive or tricky |
| --- | --- |
| Users, local credentials, linked external identities (OIDC) | Personal data (SEC-GDPR); password hashes |
| Service subscriptions and their delegated OAuth tokens | Third-party secrets the hooks use with no user present |
| Workflows, nodes, the mapping between node outputs and inputs | Validated when saved; must not encode four reactions as a maximum |
| Hook state: a cursor per hook, and the keys of occurrences already seen | Must be written atomically, or occurrences are lost or replayed |
| Runs | Shown on both clients; retention must be enforced (SEC-GDPR) |
| Backups | Timestamped, restorable with one command (SYS-BACKUP) |

## The requirement that decides it

P1's hooks prototype measured what makes the detection of occurrences reliable (see
[architectural questions](architectural-questions.md)). Two mechanisms carry it, and both are database
features:

1. **A unique key `(hook, occurrence)`**: an occurrence delivered twice, by two channels, or after a
   restart starts one workflow only. In experiment B, a naive engine started 38 workflows for 30
   occurrences; with the key, 30.
2. **The cursor written in the same transaction as the occurrence**: in experiment C, only a persisted
   cursor processed all 9 occurrences exactly once across a restart. A cursor kept in memory either
   replayed 3 or skipped 4.

So the store must be **relational and transactional, with unique constraints**.

## Candidates

| | PostgreSQL | SQLite | A document store (MongoDB) |
| --- | --- | --- | --- |
| Unique constraints and multi-row transactions | Yes | Yes | Unique indexes; transactions only on a replica set, one node being enough |
| The server and the hook worker writing at the same time | Yes | One writer at a time | Yes |
| Backups and restore | `pg_dump` / `pg_restore` | Copy one file | `mongodump` |
| Can also carry a job queue later (ENG-ASYNC) | Yes: River, transactional enqueue, no extra service | River's SQLite driver, documented as experimental | Possible |
| Access control | Roles and `GRANT`, row-level security | File permissions only: no users, no `GRANT`; an authorizer callback, set by the process it restricts | Roles; the built-in `readWrite` can still drop collections and indexes |
| Encryption at rest | Not built in; pgcrypto or the application | Not built in; SEE (paid), SQLCipher (cgo), or modernc's opt-in XTS file layer, without WAL | Not compared |
| In nixpkgs, as a NixOS service | Yes | Library only | Yes, marked unfree: its licence is the SSPL |

**SQLite** passes every correctness test that PostgreSQL passes, and is as fast at the load the personas
bring. It is set aside for what happens when the server and the separate hook worker write at the same
time, which the two-writer prototype measured:

- while the worker catches up a backlog (after a restart, a rollback, or a renewed grant), the API's
  writes wait 1.4 s at p99 and some are refused; on PostgreSQL, 0.6 ms and none;
- one write transaction held open for 3 s freezes every other write for 3 s, or refuses it once the busy
  timeout is shorter; on PostgreSQL, writes elsewhere take 3 ms;
- it has no roles: an authorizer can refuse schema changes, but the process it restricts sets it, and can
  remove it or open another connection
  ([`prototype/app-role`](https://github.com/Holo-Org/Area/tree/prototype/app-role/Bootstrap/spikes/persistence/app-role)).

SQLite would be the right choice for a single process. **A document store** is set aside because users,
subscriptions, workflows, nodes and runs reference each other. MongoDB has the unique indexes and the
transactions the deduplication needs, but transactions only run on a replica set, and its `readWrite`
role can drop the unique index: in the same prototype, a duplicate went in once it was dropped.

## Security

- **Access.** On NixOS, PostgreSQL listens on no TCP address (`listen_addresses = ''`): the server and the
  worker connect through the Unix socket with `peer` authentication, so no password exists. With Docker
  Compose, `scram-sha-256` with the password from the environment (SYS-SECRETS), on an internal network,
  with the port not published.
- **Roles.** An owner role runs the migrations; the server and the worker share one application role with
  data rights only, so a compromised application cannot change the schema. On PostgreSQL 18.7 that role
  was refused every schema change, but three grants need care
  ([`prototype/app-role`](https://github.com/Holo-Org/Area/tree/prototype/app-role/Bootstrap/spikes/persistence/app-role)):
  `PUBLIC` keeps `TEMPORARY` on the database until the owner revokes it, a `serial` column needs a grant on
  its sequence (an identity column does not), and tables created by later migrations need
  `ALTER DEFAULT PRIVILEGES`.
- **Encryption at rest.** PostgreSQL does not provide it. How the delegated OAuth tokens are protected is
  decided in [How are delegated credentials stored, refreshed and revoked?](https://github.com/Holo-Org/Area/issues/29);
  disk encryption belongs to whoever runs the host.
- **Backups.** A systemd timer writes timestamped `pg_dump -Fc` files, keeps the last N, and restores with
  one `pg_restore`; a dump is also taken before each migration at deployment. The dumps contain the
  tokens, so they are readable by the `postgres` user only, and are encrypted if the tokens are. NixOS's
  own `services.postgresqlBackup` is not used: it keeps only the current and previous dump. Restore only
  our own dumps: `pg_restore` before 18.7 could execute code from a crafted archive (CVE-2026-116314).
- **Version.** As of 7 December 2026, 18.7 fixes every advisory on the project's security page, including
  the 52 fixed on 12 November 2026, and none there is fixed only in 19.0 (released 19 November 2026). 18 is
  supported until 14 November 2030.
- **One worker instance.** The cursor is last-writer-wins, so two workers polling the same hook could move
  it backwards. The MVP runs one.

## Evidence

- [Does PostgreSQL hold when the hooks prototype's store runs on it?](https://github.com/Holo-Org/Area/issues/8):
  experiment C, an 8-way race and two kinds of crash on PostgreSQL
  ([`prototype/pg-hooks-store`](https://github.com/Holo-Org/Area/tree/prototype/pg-hooks-store/hooks-poc)).
- The two-writer prototype: SQLite and PostgreSQL with the server and the worker as two processes, a race
  between 8 processes, a long transaction, a hot backup and a crash
  ([`prototype/sqlite-writers`](https://github.com/Holo-Org/Area/tree/prototype/sqlite-writers/hooks-poc),
  `RESULTS_WRITERS.md`).
- Both ran Python against the databases, not the Go store; the Go store passes the same four scenarios
  before it is merged.
