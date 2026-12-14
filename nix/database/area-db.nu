# A local PostgreSQL 18 for development and tests, with the migrations applied.
#
# The server listens on a Unix socket only, and every role logs in with `peer`
# authentication. The OS user running this is mapped to `postgres`, to
# `area_owner`, which owns the database and runs the migrations, and to
# `area_app`, which has data rights only.
#
# Each workspace has its own cluster under the system's temporary directory,
# kept between runs; `--reset` wipes it. AREA_DB_DIR overrides where it is.

const owner = "area_owner"
const app = "area_app"
const database = "area"
const socket_path_max = 103

def workspace-root []: nothing -> path {
  let parts = $env.PWD | path split
  let roots = 0..<($parts | length)
  | each {|depth| $parts | drop $depth | path join }
  | where {|dir| $dir | path join flake.nix | path exists }
  if ($roots | is-empty) {
    error make --unspanned {
      msg: "no flake.nix above the current directory: run area-db inside the repository"
    }
  }
  $roots | first
}

# Not $TMPDIR: `nix develop` points it at a directory of its own that it
# deletes on exit, so the dev shell and `nix run` would not find the same
# cluster.
def temp-root []: nothing -> path {
  if $nu.os-info.name == "macos" {
    ^/usr/bin/getconf DARWIN_USER_TEMP_DIR | str trim
  } else {
    "/tmp"
  }
}

def cluster-dir []: nothing -> path {
  let dir = if ($env.AREA_DB_DIR? | is-not-empty) {
    $env.AREA_DB_DIR | path expand
  } else {
    let key = workspace-root | hash sha256 | str substring 0..11
    temp-root | path join $"area-postgres-($key)"
  }
  let socket = $dir | path join .s.PGSQL.5432
  if ($socket | str length --utf-8-bytes) > $socket_path_max {
    error make --unspanned {
      msg: $"socket path over ($socket_path_max) bytes: ($socket)"
      help: "set AREA_DB_DIR to a shorter directory"
    }
  }
  $dir
}

def data-dir [dir: path]: nothing -> path {
  $dir | path join data
}

def is-running [dir: path]: nothing -> bool {
  (^pg_ctl status --pgdata (data-dir $dir) | complete).exit_code == 0
}

# Creates the cluster, its roles and the database, unless they exist.
def init [dir: path] {
  if ($dir | path join ready | path exists) {
    return
  }
  stop-server $dir
  rm --recursive --force $dir
  mkdir $dir
  print $"Creating a PostgreSQL cluster in ($dir)"
  try {
    bootstrap $dir
  } catch {|err|
    stop-server $dir
    rm --recursive --force $dir
    error make $err
  }
  touch ($dir | path join ready)
}

def bootstrap [dir: path] {
  let data = data-dir $dir
  ^initdb --pgdata $data --username postgres --auth peer --no-locale --encoding UTF8 --no-instructions | ignore

  [
    "listen_addresses = ''"
    $"unix_socket_directories = '($dir)'"
  ] | str join "\n" | $"($in)\n" | save --append ($data | path join postgresql.conf)
  "local all all peer map=area\n" | save --force ($data | path join pg_hba.conf)
  let user = whoami
  [postgres $owner $app]
  | each {|role| $"area ($user) ($role)" }
  | str join "\n"
  | $"($in)\n"
  | save --force ($data | path join pg_ident.conf)

  start-server $dir
  (
    ^psql --no-psqlrc --quiet --set ON_ERROR_STOP=1 --host $dir --username postgres --dbname postgres
      --command $"CREATE ROLE ($owner) LOGIN"
      --command $"CREATE ROLE ($app) LOGIN"
      --command $"CREATE DATABASE ($database) OWNER ($owner)"
  )
}

def start-server [dir: path] {
  if not (is-running $dir) {
    ^pg_ctl start --pgdata (data-dir $dir) --log ($dir | path join server.log) --wait --silent
  }
}

def stop-server [dir: path] {
  if (is-running $dir) {
    ^pg_ctl stop --pgdata (data-dir $dir) --mode fast --wait --silent
  }
}

def goose [dir: path, ...args: string] {
  let migrations = workspace-root | path join server db migrations
  (
    ^goose -dir $migrations -env none -no-color
      postgres $"host=($dir) user=($owner) dbname=($database)"
      ...$args
  )
}

def up [--reset]: nothing -> path {
  let dir = cluster-dir
  if $reset {
    stop-server $dir
    rm --recursive --force $dir
  }
  init $dir
  start-server $dir
  try {
    goose $dir up
  } catch {|err|
    stop-server $dir
    error make $err
  }
  $dir
}

def show-connection [dir: path] {
  print $"PostgreSQL is ready on ($dir). In the dev shell, `psql` connects as ($app)."
  print $"Elsewhere: psql --host ($dir) --username ($app) ($database)"
}

# Starts the workspace's PostgreSQL 18, applies the migrations, and keeps the
# server in the foreground until Ctrl-C.
def main [
  --reset # Delete the cluster and start from an empty one
] {
  let dir = up --reset=$reset
  # Migrating needed the server in the background; exec brings it back in the
  # foreground, where Ctrl-C reaches it.
  stop-server $dir
  show-connection $dir
  exec postgres -D (data-dir $dir)
}

# Starts the workspace's PostgreSQL 18 in the background and applies the
# migrations.
def "main start" [
  --reset # Delete the cluster and start from an empty one
] {
  let dir = up --reset=$reset
  show-connection $dir
  print "Stop it with `area-db stop`."
}

# Stops the workspace's PostgreSQL running in the background.
def "main stop" [] {
  stop-server (cluster-dir)
}

# Runs goose as the owner role on the running cluster; `up` without arguments.
def --wrapped "main migrate" [...args: string] {
  let dir = cluster-dir
  if not (is-running $dir) {
    error make --unspanned {
      msg: "the workspace's PostgreSQL is not running"
      help: "start it with `area-db start`"
    }
  }
  let args = if ($args | is-empty) { [up] } else { $args }
  goose $dir ...$args
}

# Prints the libpq environment of the application role, one NAME=value a line.
def "main env" [] {
  let dir = cluster-dir
  {PGHOST: $dir PGDATABASE: $database PGUSER: $app}
  | items {|name, value| $"($name)=($value)" }
  | str join "\n"
}
