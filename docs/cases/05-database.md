# Do we keep PostgreSQL 18 as the database?

| | |
| --- | --- |
| Ticket | [Do we keep PostgreSQL 18 as the database?](https://github.com/Holo-Org/Area/issues/54) |
| Lead | P1 |
| Ready by | Defence: MVP, Mon 14 Dec 2026 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/54#issuecomment-7498352476) |
| Verdict | **Keep**, on one condition |
| Evidence taken | 7 December 2026 |
| Criteria | [5. Database](../plan/criteria.md#5-database) |

## The need

The database holds the accounts and their linked identities, the Connections and their encrypted delegated
tokens, the workflows and their nodes, the runs, and the hooks' state: a cursor per hook and the keys of the
occurrences already seen. Two mechanisms make the detection of occurrences reliable, and both are database
features: a unique key `(hook, occurrence)`, and the cursor written in the same transaction as the occurrence
([Do we adopt the hooks prototype's hybrid detection model?](https://github.com/Holo-Org/Area/issues/13)). The
API and the hook worker are two processes writing at the same time (case 7).

[Do we keep PostgreSQL as the database?](https://github.com/Holo-Org/Area/issues/9) chose PostgreSQL 18,
recorded in `selection-persistence.md`, which already argues SQLite and MongoDB and has a security section.
This case argues them again against the cases' criteria.
[Which data-access layer do we use?](https://github.com/Holo-Org/Area/issues/10) has since chosen sqlc on
pgx v5 (5.13.0 or later, extended protocol only), with goose migrations run by an owner role.

## The alternatives

| Alternative | Gate | Argued |
| --- | --- | --- |
| PostgreSQL 18 | 18.7 (PostgreSQL licence, 12 November 2026), supported until 14 November 2030 | Yes |
| SQLite | 3.55.0 (public domain, 7 December 2026); Go drivers `mattn/go-sqlite3` v1.14.53 (cgo) and `modernc.org/sqlite` v1.64.0 | Yes |
| MongoDB | 8.3.17 Community (SSPL-1.0). Passes the licence item for this use: the SSPL's §13 applies when "offering the functionality of MongoDB … to third parties as a service", and MongoDB's FAQ states "no copyleft condition for other SaaS applications that use MongoDB as a database"; nixpkgs marks it unfree, so the flake must allow it | Yes |

PostgreSQL 19.0 came out on 19 November 2026. As of 7 December, no advisory on PostgreSQL's security page is
fixed only in 19; whether 19 carries a security change 18 lacks was not established.

## The criteria and the evidence

### An occurrence starts its workflow at most once, with the hook's cursor written in the same transaction (decisive)

- **PostgreSQL**: passed. [`prototype/pg-hooks-store`](https://github.com/Holo-Org/Area/tree/prototype/pg-hooks-store/hooks-poc)
  ran the hooks store on it: experiment C (a restart with occurrences in between), an 8-way race and two kinds
  of crash ([#8](https://github.com/Holo-Org/Area/issues/8)). [`prototype/process-split`](https://github.com/Holo-Org/Area/tree/prototype/process-split/Bootstrap/spikes/backend/process-split)
  then killed each process during a catch-up of 20,000 occurrences: every run ended with each occurrence
  once and each cursor matching its rows (case 7).
- **SQLite**: passed the same scenarios in [`prototype/sqlite-writers`](https://github.com/Holo-Org/Area/tree/prototype/sqlite-writers/hooks-poc):
  300 occurrences presented by 8 processes at once, each started exactly one workflow.
- **MongoDB**: has unique indexes and multi-document transactions, but transactions need a replica set: run on
  8.3.17, a standalone server refused them, and a one-node replica set (`rs.initiate()`) ran them. The hooks
  store was not run on it.

PostgreSQL and SQLite meet the criterion, measured; MongoDB can, with a replica set, unmeasured.

### The server and the hook worker write at the same time (decisive)

Threshold: while the worker catches up a backlog, the server's writes stay under 100 ms at p99 and none is
refused. Measured in `prototype/sqlite-writers` (Python, one connection per process), the API writing every
20 ms while the worker ingests as fast as it can:

| | Worker throughput | Server's writes, p50 / p99 | Refused |
| --- | --- | --- | --- |
| PostgreSQL 18.7 | 8,175 a second | 0.3 / 0.6 ms | 0 |
| SQLite 3.54.0, WAL, `busy_timeout` 5 s | 27,036 a second | 66.4 / **1,419.3 ms** | **3** |

With one write transaction held for 3 s by the worker, SQLite froze every other write for 3 s; on PostgreSQL,
writes to other rows took 3 ms. SQLite has one writer at a time in WAL mode ("there can only be one writer at
a time"); `BEGIN CONCURRENT` exists only on a branch, and still serialises commits. MongoDB was not measured.

PostgreSQL meets the threshold; SQLite fails it by a factor of 14 and refuses writes.

### Backups taken on a schedule and restored with one command (supporting)

PostgreSQL: a `systemd` timer runs `pg_dump -Fc`, and `pg_restore` restores (`selection-persistence.md`).
SQLite: the online backup API or `VACUUM INTO` copies one file; the two-writer prototype took a hot backup.
MongoDB: `mongodump` and `mongorestore`. All three meet it.

### Carries a job queue later without a new service (supporting)

PostgreSQL: River (MPL-2.0, v0.51.2, 0.x), with the job enqueued in the same transaction as the data. SQLite:
River's SQLite driver, documented as experimental. MongoDB: not looked for. PostgreSQL does best.

### Security cost (decisive)

Advisory record, 7 December 2023 to 7 December 2026, from the vendors' pages, NVD, the GitHub Advisory
Database and OSV:

| | Server | Go driver |
| --- | --- | --- |
| PostgreSQL | 110 (72 high, 28 medium, 10 low, none critical); every one fixed in the minor release that announced it. Many are in `pg_dump`, `psql` and other client tools, on the backup path | pgx: 9, two critical (memory safety, fixed 5.9.0). Two in the simple protocol have no fix on v4; #10 already requires v5 at 5.13.0 or later, extended protocol only |
| SQLite | 22 (2 critical, 9 high), one without a fix in the `.recover` shell command. SQLite's own page: most need attacker-supplied SQL or an attacker-made database file | `mattn/go-sqlite3`: 1 high, covering ten bundled SQLite CVEs, fixed 1.14.53. `modernc.org/sqlite`: none in GitHub's database or OSV; its GitLab repository was not checked |
| MongoDB | 178 (5 critical, 109 high), 14 with no usable fixed version listed; authentication and authorisation bypasses recur | 7 (3 high), three with no fix on the v1 driver; GitHub's package query finds only one of the seven |

PostgreSQL's count is large, and fixed as it is published. MongoDB's is larger, more severe, and less
completely fixed.

Scenario: the application's role cannot change the schema.

**Reproduced** in [`prototype/app-role`](https://github.com/Holo-Org/Area/tree/prototype/app-role/Bootstrap/spikes/persistence/app-role),
PostgreSQL 18.7, SQLite through Python and both Go drivers, MongoDB 8.3.17. Rerun with `./run.sh` in that
directory, about 40 seconds.

| Operation | PostgreSQL, application role | SQLite, the process that holds the file | MongoDB `readWrite` | MongoDB, custom role per collection |
| --- | --- | --- | --- | --- |
| Read and write rows | Allowed | Allowed | Allowed | Allowed |
| Create a table or collection | Refused | Allowed | Allowed | Refused |
| Create or drop an index | Refused | Allowed | **Allowed: it dropped the unique index, and a duplicate went in** | Refused |
| Drop a table or collection | Refused | Allowed | Allowed | Refused |

PostgreSQL's role boundary held, with three grants to set right: `PUBLIC` keeps `TEMPORARY` on the database
until the owner revokes it, a `serial` column needs a grant on its sequence (an identity column does not), and
tables from later migrations need `ALTER DEFAULT PRIVILEGES`. SQLite has no roles; `query_only`, the defensive
mode and the authorizer are set in the connection the attacker controls, which can unset them or open another.
MongoDB holds only with a custom role, written per collection.

### Learning cost (decisive)

The hooks store already runs on PostgreSQL and on SQLite, in SQL; the data-access layer (#10) and its
prototype ([`prototype/go-data-access`](https://github.com/Holo-Org/Area/tree/prototype/go-data-access)) are
built on PostgreSQL. MongoDB would add a query model, a replica set to run, and custom roles. PostgreSQL and
SQLite cost the least.

## Verdict

**Keep**, on one condition, in T22 (PostgreSQL in the flake, migrations):

1. **The first migration sets the role boundary the prototype found**: revoke `TEMPORARY` on the database from
   `PUBLIC`, use identity columns, set `ALTER DEFAULT PRIVILEGES` for the application role, and keep the
   prototype's refused statements as a test run against the application role.

PostgreSQL does better than SQLite on two decisive criteria (two writers, the role boundary) and than MongoDB
on three (the advisory record, the role boundary by default, learning), and no worse on any.

## Negative consequences accepted

- **A database server to run and upgrade**, where SQLite would be a file: a minor release to take whenever the
  project publishes one, and a dump to restore with the same major version.
- **Many advisories in the client tools** on the backup path, so dumps are restored only from the project's own
  backups (`pg_restore` before 18.7 could run code from a crafted archive, CVE-2026-116314).
- **No encryption at rest** in PostgreSQL itself; the tokens are encrypted by the server (#29), the disk by
  whoever runs the host.

## The product under SQLite

One database file next to the server, opened in WAL mode by the API and the worker. Writes are serialised: a
backlog on the worker makes the API's writes wait more than a second at p99, so the worker commits in small
transactions and the API retries `SQLITE_BUSY`, or the two become one process, against case 7. No role
boundary: the schema is protected only by file permissions and by the process's own discipline. Backups use
the online backup API. Nix ships it as a library, with no service to configure.

## Review trigger

- PostgreSQL publishes an advisory that 18 will not fix.
- The worker becomes several instances: the cursor's update must then be a compare-and-set, as in the
  process-split prototype, not last-writer-wins.

## Sources

- Tickets [#8](https://github.com/Holo-Org/Area/issues/8), [#9](https://github.com/Holo-Org/Area/issues/9),
  [#10](https://github.com/Holo-Org/Area/issues/10), [#13](https://github.com/Holo-Org/Area/issues/13),
  [#29](https://github.com/Holo-Org/Area/issues/29); [selection-persistence.md](../plan/selection-persistence.md).
- PostgreSQL: versioning policy, security page, the release announcement of 12 November 2026, CVE-2026-116314.
- SQLite: <https://www.sqlite.org/wal.html>, <https://www.sqlite.org/cves.html>, `BEGIN CONCURRENT` branch
  documentation, `SQLITE_DBCONFIG_DEFENSIVE`, the authorizer.
- MongoDB: transactions ("MongoDB standalone deployments do not support transactions"), built-in roles, the
  SSPL and its FAQ, the security alerts page.
- River, <https://riverqueue.com/docs>, and its SQLite driver page.
- Advisory record: [`evidence/advisories/clients-database/`](evidence/advisories/clients-database/),
  `advisories.md` and the script that rebuilds it, from the PostgreSQL, SQLite (with NVD) and MongoDB vendor
  pages, and the GitHub Advisory Database and OSV for pgx, `mattn/go-sqlite3`, `modernc.org/sqlite` and the
  MongoDB Go driver; window 7 December 2023 to 7 December 2026.
- Prototypes: [`prototype/pg-hooks-store`](https://github.com/Holo-Org/Area/tree/prototype/pg-hooks-store/hooks-poc),
  [`prototype/sqlite-writers`](https://github.com/Holo-Org/Area/tree/prototype/sqlite-writers/hooks-poc)
  (`RESULTS_WRITERS.md`), [`prototype/app-role`](https://github.com/Holo-Org/Area/tree/prototype/app-role/Bootstrap/spikes/persistence/app-role),
  [`prototype/process-split`](https://github.com/Holo-Org/Area/tree/prototype/process-split/Bootstrap/spikes/backend/process-split).
