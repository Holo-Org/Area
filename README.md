# PROTOTYPE: the application's role cannot change the schema

Throwaway code for the security scenario of the wayfinder ticket
[Do we keep PostgreSQL as the database?](https://github.com/Holo-Org/Area/issues/9):
*the application's role cannot change the schema*. It is not the migration
runner and not the server. The verdict is in the ticket's resolution
comment; this file only says what is here and how to run it again.

The design under test: an owner role runs the migrations; the server and the
worker share one application role with data rights only; on NixOS, PostgreSQL
listens on no TCP address and the processes connect through the Unix socket
with `peer` authentication. The same attempts are made against the three
candidates, as the application role (or, for SQLite, as the process that
holds the file).

- `postgres/`: PostgreSQL 18. `run.sh` starts a throwaway cluster
  (`listen_addresses = ''`, a Unix socket in the work directory, `peer`
  with a `pg_ident.conf` map) and runs the numbered SQL files with `psql`:
  `00` roles and databases, `10` migration 001 as `area_owner`, `20`/`21`
  what the application does, `30` every schema statement it should not
  manage to run, `40`/`41` the `TEMPORARY` privilege before and after the
  owner revokes it, `50` a fresh role on schema `public`, `60`/`61` a second
  migration and default privileges. psql runs with `VERBOSITY verbose`, so
  each error shows its SQLSTATE.
- `sqlite/roles.py`: Python's `sqlite3`. The baseline (no mitigation),
  `PRAGMA query_only`, `SQLITE_DBCONFIG_DEFENSIVE` (`Connection.setconfig`,
  Python 3.12+) and `Connection.set_authorizer`, each with the way round it.
- `sqlite/go-drivers.sh` and `sqlite/go-authorizer/`: the same authorizer
  and defensive mode in the two Go drivers, with the file and line where
  each is (or is not) exposed, and a small program that runs them.
- `mongodb/`: `mongod` with `--auth`, the first user through the localhost
  exception, then `area_owner` (`dbOwner`) and three application users:
  built-in `readWrite`, a custom role with `find`/`insert`/`update`/`remove`
  on the whole database, and the same actions on the two collections only.
  `20-migration.js` resets the database before each user.
- `evidence/`: the output of the last run, complete, one file per part.
  `postgres.txt` echoes every statement before its result. Passwords of the
  MongoDB users are made up by the script at each run and never written.

## What it shows

| Operation | PostgreSQL 18 `area_app` | SQLite, no mitigation | MongoDB `readWrite` | MongoDB custom, db-wide | MongoDB custom, per collection |
| --- | --- | --- | --- | --- | --- |
| select, insert, update, delete | allowed (sequence grant needed for `bigserial`) | allowed | allowed | allowed | allowed |
| create a table or collection | refused | allowed | allowed | **allowed** (`insert` is enough) | refused |
| create or drop an index | refused | allowed | allowed | refused | refused |
| alter the table (`collMod`) | refused | allowed | refused | refused | refused |
| drop a table or collection | refused | allowed | allowed | refused | refused |
| truncate | refused | `DELETE FROM` is DML | n/a | n/a | n/a |
| grant | warning, nothing granted | no `GRANT` in the language | refused | refused | refused |

The exact error of every cell is in `evidence/`. Three results worth reading
before anything else:

- On PostgreSQL the temporary-object privilege is held by every role by
  default, so `area_app` can create temporary tables and functions until the
  owner revokes `TEMPORARY` on the database from `PUBLIC` (`41`).
- On SQLite the mitigations are all inside the connection the attacker
  controls: `query_only` and the authorizer can be switched off from the
  same connection, and a new connection or a second process has neither.
- On MongoDB the built-in `readWrite` role drops collections and drops the
  unique index that deduplication would rely on.

## Limits

- One macOS machine (aarch64-darwin). `peer` ran through macOS's
  `getpeereid`, not Linux's `SO_PEERCRED`, which NixOS uses: not run.
- One OS user is mapped to both `area_owner` and `area_app`, so this checks
  the role boundary and not the operating-system one. On NixOS the server's
  OS user must not be mapped to the owner role.
- MongoDB is `mongodb-ce` 8.3.17, which nixpkgs marks unfree (SSPL-1.0);
  the team has not chosen a MongoDB version.
- `nixpkgs` is whatever the machine's registry resolved (nixpkgs 27.05
  label, no revision recorded in the path), and there is no `flake.lock`.
  The tool versions are at the top of each evidence file.
- Go: both drivers were run at their latest versions at the time
  (`mattn/go-sqlite3` v1.14.53, `modernc.org/sqlite` v1.64.0), with the
  `database/sql` pool limited to one connection.

## Run

Needs Nix. Everything is ephemeral: the tools come from `nix shell`, the data
from a temporary directory.

```sh
./run.sh                 # postgres, sqlite, sqlite-go, mongodb; about 40 s
./run.sh postgres        # or one of: sqlite sqlite-go mongodb
WORK=/tmp/area-roles ./run.sh   # keep the work directory; keep the path short
```

The PostgreSQL socket path (`$WORK/pg/sock/.s.PGSQL.5432`) must stay under
103 characters on macOS; `postgres/run.sh` refuses a longer one. The Go part
needs the network the first time, and a C compiler for `mattn/go-sqlite3`.
MongoDB needs `NIXPKGS_ALLOW_UNFREE=1` and `--impure`, which `run.sh` sets.
In `evidence/`, the work directory is shortened to `$WORK` and the login that
ran it to `user`.
