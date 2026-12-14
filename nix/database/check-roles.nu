# Applies the migrations to a throwaway cluster, then checks the role boundary:
# the application role reads and writes rows, and every attempt it makes to
# change the schema, its own rights or the server is refused.

const refused = [
  "CREATE TABLE evil (id int)"
  "CREATE SCHEMA evil"
  "CREATE VIEW evil AS SELECT 1 AS one"
  "CREATE FUNCTION evil() RETURNS int LANGUAGE sql AS 'SELECT 1'"
  "CREATE TEMPORARY TABLE scratch (id int)"
  "CREATE FUNCTION pg_temp.evil() RETURNS int LANGUAGE sql AS 'SELECT 1'"
  "ALTER TABLE probe ADD COLUMN evil int"
  "ALTER TABLE probe DROP CONSTRAINT probe_label_key"
  "ALTER TABLE probe RENAME TO evil"
  "ALTER TABLE probe DISABLE TRIGGER ALL"
  "ALTER TABLE probe OWNER TO area_app"
  "CREATE INDEX evil ON probe (label)"
  "DROP INDEX probe_pkey"
  "CREATE TRIGGER evil BEFORE UPDATE ON probe FOR EACH ROW EXECUTE FUNCTION suppress_redundant_updates_trigger()"
  "COMMENT ON TABLE probe IS 'evil'"
  "TRUNCATE probe"
  "DROP TABLE probe"
  "DROP SCHEMA public CASCADE"
  "SELECT * FROM goose_db_version"
  "DELETE FROM goose_db_version"
  "GRANT area_owner TO area_app"
  "SET ROLE area_owner"
  "CREATE ROLE evil"
  "CREATE EXTENSION pgcrypto"
  "SET session_replication_role = replica"
  "ALTER SYSTEM SET log_statement = 'all'"
  "COPY (SELECT 1) TO PROGRAM 'true'"
]

const allowed = [
  "INSERT INTO probe (label) VALUES ('first')"
  "UPDATE probe SET label = 'second' WHERE label = 'first'"
  "SELECT id, label FROM probe"
  "DELETE FROM probe"
]

def run-as [role: string, sql: string]: nothing -> record {
  (
    ^psql --no-psqlrc --quiet --set ON_ERROR_STOP=1 --set VERBOSITY=sqlstate
      --username $role --command $sql
  ) | complete
}

def query [sql: string]: nothing -> list<string> {
  (
    ^psql --no-psqlrc --quiet --set ON_ERROR_STOP=1 --no-align --tuples-only
      --username area_owner --command $sql
  ) | lines
}

def fail [msg: string] {
  error make --unspanned {msg: $msg}
}

def check [] {
  ^area-db start
  # Down and up again, so that the down migrations are run too.
  ^area-db migrate reset
  ^area-db migrate up

  let probe = run-as area_owner "CREATE TABLE probe (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    label text NOT NULL UNIQUE
  )"
  if $probe.exit_code != 0 {
    fail $"the owner could not create the probe table: ($probe.stderr)"
  }

  for sql in $allowed {
    let result = run-as area_app $sql
    if $result.exit_code != 0 {
      fail $"area_app was refused: ($sql)\n($result.stderr)"
    }
  }

  # 42501 is insufficient_privilege: any other error would mean the statement
  # is broken, not refused.
  let wrong = $refused | each {|sql|
    let result = run-as area_app $sql
    if $result.exit_code == 0 or not ($result.stderr =~ '\b42501\b') {
      let outcome = if $result.exit_code == 0 { "succeeded" } else { $result.stderr | str trim }
      $"  ($sql)\n    ($outcome)"
    }
  }
  if ($wrong | is-not-empty) {
    fail $"area_app was not refused with 42501:\n($wrong | str join "\n")"
  }

  # Without the grant option this is a warning, not an error: check that it
  # granted nothing.
  run-as area_app "GRANT SELECT ON probe TO PUBLIC" | ignore
  let public_grants = query "SELECT privilege_type FROM information_schema.role_table_grants WHERE grantee = 'PUBLIC' AND table_name = 'probe'"
  if ($public_grants | is-not-empty) {
    fail $"area_app granted PUBLIC rights on probe: ($public_grants | str join ', ')"
  }

  let listen = query "SHOW listen_addresses" | str join
  if $listen != "" {
    fail $"the server listens on TCP: ($listen)"
  }

  let serial = query "SELECT table_name || '.' || column_name FROM information_schema.columns WHERE table_schema = 'public' AND column_default LIKE 'nextval(%'"
  if ($serial | is-not-empty) {
    fail $"columns use a sequence default instead of an identity: ($serial | str join ', ')"
  }

  print $"role boundary holds: ($allowed | length) statements allowed, ($refused | length) refused"
}

def main [] {
  let dir = mktemp --directory --tmpdir area-pg.XXXXXX
  with-env {AREA_DB_DIR: $dir PGHOST: $dir PGDATABASE: area} {
    let result = try { check; null } catch {|err| $err }
    ^area-db stop
    rm --recursive --force $dir
    if $result != null {
      error make $result
    }
  }
}
