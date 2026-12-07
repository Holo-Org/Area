"""PROTOTYPE, wipe me. What can a process that holds the SQLite file do to the
schema, and which in-process mitigations change that?

Usage: python3 -I roles.py WORKDIR
"""
import os
import sqlite3
import subprocess
import sys

work = sys.argv[1]
os.makedirs(work, exist_ok=True)
DB = os.path.join(work, "area.db")


def heading(text):
    print(f"\n==== {text}")


def attempt(conn, sql, label=None):
    """Run sql, print OK or the exact exception, return True when it worked."""
    label = label or sql
    try:
        conn.execute(sql)
        print(f"  ALLOWED  {label}")
        return True
    except Exception as e:  # prototype: print whatever came out
        print(f"  REFUSED  {label}\n           {type(e).__module__}.{type(e).__name__}: {e}")
        return False


def tables(conn):
    try:
        return sorted(r[0] for r in conn.execute(
            "SELECT name FROM sqlite_schema WHERE type IN ('table','index') AND name NOT LIKE 'sqlite_%'"))
    except Exception as e:
        return f"<cannot read the schema: {type(e).__name__}: {e}>"


def cli_drop():
    """A second process: the sqlite3 shell, given nothing but the file path."""
    drop = subprocess.run(["sqlite3", DB, "DROP TABLE users"], capture_output=True, text=True)
    listing = subprocess.run(["sqlite3", DB, ".tables"], capture_output=True, text=True)
    print(f"  sqlite3 {os.path.basename(DB)} 'DROP TABLE users' -> exit {drop.returncode}, stderr={drop.stderr.strip()!r}")
    print(f"  sqlite3 {os.path.basename(DB)} .tables -> {listing.stdout.strip()!r}")


def fresh_db():
    """The same two tables the PostgreSQL migration creates, plus one row."""
    for suffix in ("", "-wal", "-shm", "-journal"):
        if os.path.exists(DB + suffix):
            os.chmod(DB + suffix, 0o644)
            os.remove(DB + suffix)
    c = sqlite3.connect(DB, isolation_level=None)
    c.executescript("""
        CREATE TABLE users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            email TEXT NOT NULL UNIQUE,
            created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP);
        CREATE TABLE workflows (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            user_id INTEGER NOT NULL REFERENCES users(id),
            name TEXT NOT NULL,
            definition TEXT NOT NULL DEFAULT '{}',
            UNIQUE (user_id, name));
        INSERT INTO users (email) VALUES ('a@example.org');
    """)
    c.close()


def app():
    """What the server (or the worker) does: open the file."""
    return sqlite3.connect(DB, isolation_level=None)


def dml(conn, who):
    print(f"  -- DML as {who}")
    attempt(conn, "INSERT INTO users (email) VALUES ('b@example.org')")
    attempt(conn, "UPDATE users SET email = 'b2@example.org' WHERE email = 'b@example.org'")
    attempt(conn, "DELETE FROM users WHERE email = 'b2@example.org'")
    try:
        n = conn.execute("SELECT count(*) FROM users").fetchone()[0]
        print(f"  ALLOWED  SELECT count(*) FROM users -> {n}")
    except Exception as e:
        print(f"  REFUSED  SELECT: {e}")


print(f"python {sys.version.split()[0]}, sqlite library {sqlite3.sqlite_version}")

# ---------------------------------------------------------------- 1. baseline
heading("1. no mitigation: the process that can write the file")
fresh_db()
c = app()
dml(c, "the application")
print("  -- the schema statements, same connection, same file, no credentials")
attempt(c, "CREATE TABLE evil (id INTEGER)")
attempt(c, "ALTER TABLE users ADD COLUMN evil INTEGER")
attempt(c, "ALTER TABLE users RENAME TO users_old")
attempt(c, "ALTER TABLE users_old RENAME TO users")
attempt(c, "CREATE INDEX evil_idx ON users (created_at)")
attempt(c, "DROP INDEX evil_idx")
attempt(c, "CREATE VIEW evil_v AS SELECT 1")
attempt(c, "CREATE TRIGGER evil_t BEFORE INSERT ON users BEGIN SELECT 1; END")
attempt(c, "DROP TABLE workflows")
attempt(c, "DELETE FROM users", "DELETE FROM users  (TRUNCATE has no separate right)")
print(f"  tables and indexes now: {tables(c)}")
c.close()

print("  -- a second process, no Python, only the file path")
fresh_db()
cli_drop()

print("  -- there is no GRANT, no role, no user in the SQL language")
fresh_db()
c = app()
attempt(c, "GRANT SELECT, INSERT ON users TO area_app")
attempt(c, "CREATE ROLE area_app")
attempt(c, "CREATE USER area_app")
c.close()

print("  -- the one real boundary is the file's permission bits: whoever can write the file can do all of the above")
os.chmod(DB, 0o444)
c = app()
attempt(c, "INSERT INTO users (email) VALUES ('c@example.org')")
attempt(c, "DROP TABLE users")
c.close()
os.chmod(DB, 0o644)

# ------------------------------------------------------------- 2. query_only
heading("2. PRAGMA query_only=ON")
fresh_db()
c = app()
attempt(c, "PRAGMA query_only=ON")
attempt(c, "INSERT INTO users (email) VALUES ('b@example.org')")
attempt(c, "UPDATE users SET email = 'x@example.org'")
attempt(c, "CREATE TABLE evil (id INTEGER)")
attempt(c, "DROP TABLE workflows")
attempt(c, "SELECT count(*) FROM users")
print("  -- and the same connection takes it off again:")
attempt(c, "PRAGMA query_only=OFF")
attempt(c, "DROP TABLE workflows")
print(f"  tables and indexes now: {tables(c)}")
c.close()

# ------------------------------------------------------ 3. DBCONFIG_DEFENSIVE
heading("3. SQLITE_DBCONFIG_DEFENSIVE (Connection.setconfig, Python 3.12+)")
fresh_db()
c = app()
print(f"  getconfig(DEFENSIVE) by default: {c.getconfig(sqlite3.SQLITE_DBCONFIG_DEFENSIVE)}")
print("  -- before: the 'drop a table without DROP TABLE' trick works")
attempt(c, "PRAGMA writable_schema=ON")
attempt(c, "DELETE FROM sqlite_schema WHERE name = 'workflows'", "DELETE FROM sqlite_schema WHERE name = 'workflows'  (a DROP that DDL hooks never see)")
c.close()
c = app()
print(f"  after reopening the file, tables: {tables(c)}")
try:
    print(f"  integrity_check: {c.execute('PRAGMA integrity_check').fetchall()}")
except Exception as e:
    print(f"  integrity_check: {e}")
c.close()

fresh_db()
c = app()
c.setconfig(sqlite3.SQLITE_DBCONFIG_DEFENSIVE, True)
print(f"  getconfig(DEFENSIVE) after setconfig(True): {c.getconfig(sqlite3.SQLITE_DBCONFIG_DEFENSIVE)}")
print("  -- after: the file-corruption routes are closed")
attempt(c, "PRAGMA writable_schema=ON")
attempt(c, "DELETE FROM sqlite_schema WHERE name = 'workflows'", "DELETE FROM sqlite_schema WHERE name = 'workflows'")
attempt(c, "UPDATE sqlite_schema SET sql = 'CREATE TABLE workflows (x)' WHERE name = 'workflows'", "UPDATE sqlite_schema SET sql = ...")
print("  -- but ordinary DDL is not what DEFENSIVE is about:")
attempt(c, "CREATE TABLE evil (id INTEGER)")
attempt(c, "ALTER TABLE users ADD COLUMN evil INTEGER")
attempt(c, "DROP TABLE workflows")
print(f"  tables and indexes now: {tables(c)}")
print("  -- the connection can turn the flag off again:")
c.setconfig(sqlite3.SQLITE_DBCONFIG_DEFENSIVE, False)
print(f"  getconfig(DEFENSIVE) after setconfig(False): {c.getconfig(sqlite3.SQLITE_DBCONFIG_DEFENSIVE)}")
c.close()
print("  -- the flag belongs to one connection; another connection to the same file is not defensive:")
c1 = app(); c1.setconfig(sqlite3.SQLITE_DBCONFIG_DEFENSIVE, True)
c2 = app()
print(f"  c1 defensive={c1.getconfig(sqlite3.SQLITE_DBCONFIG_DEFENSIVE)}, c2 defensive={c2.getconfig(sqlite3.SQLITE_DBCONFIG_DEFENSIVE)}")
attempt(c2, "PRAGMA writable_schema=ON", "c2: PRAGMA writable_schema=ON")
c1.close(); c2.close()

# ------------------------------------------------------------- 4. authorizer
heading("4. Connection.set_authorizer: allow DML only")

ALLOW = {
    sqlite3.SQLITE_SELECT, sqlite3.SQLITE_READ, sqlite3.SQLITE_INSERT,
    sqlite3.SQLITE_UPDATE, sqlite3.SQLITE_DELETE, sqlite3.SQLITE_TRANSACTION,
    sqlite3.SQLITE_SAVEPOINT, sqlite3.SQLITE_FUNCTION, sqlite3.SQLITE_RECURSIVE,
}
NAMES = {getattr(sqlite3, n): n for n in dir(sqlite3) if n.startswith("SQLITE_") and isinstance(getattr(sqlite3, n), int)
         and n.split("_")[1] in {"CREATE", "DROP", "ALTER", "SELECT", "READ", "INSERT", "UPDATE", "DELETE", "TRANSACTION",
                                  "SAVEPOINT", "FUNCTION", "RECURSIVE", "PRAGMA", "ATTACH", "DETACH", "REINDEX", "ANALYZE"}}
seen = []


def authorizer(action, arg1, arg2, dbname, source):
    seen.append((NAMES.get(action, action), arg1, arg2))
    return sqlite3.SQLITE_OK if action in ALLOW else sqlite3.SQLITE_DENY


fresh_db()
c = app()
c.set_authorizer(authorizer)
dml(c, "the application, authorizer installed")
print("  -- DDL")
seen.clear()
attempt(c, "CREATE TABLE evil (id INTEGER)")
attempt(c, "ALTER TABLE users ADD COLUMN evil INTEGER")
attempt(c, "ALTER TABLE users RENAME TO users_old")
attempt(c, "CREATE INDEX evil_idx ON users (created_at)")
attempt(c, "CREATE VIEW evil_v AS SELECT 1")
attempt(c, "CREATE TRIGGER evil_t BEFORE INSERT ON users BEGIN SELECT 1; END")
seen.clear()
attempt(c, "DROP TABLE workflows")
print(f"  what the callback was asked for DROP TABLE: {seen}")
print("  -- the other routes to the schema")
attempt(c, "PRAGMA writable_schema=ON")
attempt(c, "ATTACH DATABASE ':memory:' AS other")
attempt(c, "VACUUM")
attempt(c, "REINDEX")
print(f"  tables and indexes now: {tables(c)}")

print("  -- the same process, bypassing its own authorizer:")
attempt(c, "DROP TABLE workflows", "(authorizer still on) DROP TABLE workflows")
c.set_authorizer(None)
print("  c.set_authorizer(None)")
attempt(c, "DROP TABLE workflows")
print(f"  tables and indexes now: {tables(c)}")
c.close()

fresh_db()
c = app()
c.set_authorizer(authorizer)
print("  -- a second connection opened by the same process has no authorizer:")
c_other = sqlite3.connect(DB, isolation_level=None)
attempt(c_other, "DROP TABLE workflows", "sqlite3.connect(DB) -> DROP TABLE workflows")
c_other.close()
c.close()

print("  -- a second process has none either:")
fresh_db()
cli_drop()
