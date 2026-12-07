#!/usr/bin/env bash
# PROTOTYPE, wipe me. Needs `postgres`, `initdb`, `pg_ctl` and `psql` on PATH
# (the top-level run.sh gets them from `nix shell nixpkgs#postgresql_18`).
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
evidence=${EVIDENCE:-$here/../evidence}
work=${WORK:-$(mktemp -d)}/pg
os_user=$(id -un)
mkdir -p "$evidence" "$work/sock"

sock=$work/sock
# The socket file name is .s.PGSQL.5432 (13 characters); the kernel's limit
# on a Unix socket path is 103 on macOS.
if [ $(( ${#sock} + 14 )) -gt 100 ]; then
  echo "socket path too long: $sock (set WORK to a shorter directory)" >&2
  exit 1
fi

log() { printf '\n==== %s\n' "$*"; }
# psql as ROLE on DB, through the socket, echoing the script as it goes.
as() { local role=$1 db=$2 file=$3; log "psql -U $role -d $db -f $(basename "$file")"
       (cd "$here" && psql -X -a -h "$sock" -U "$role" -d "$db" -f "$file" 2>&1) || true; }

{
  log "versions"
  postgres --version
  psql --version
  echo "host: $(uname -sm)"

  rm -rf "$work/data"
  initdb -D "$work/data" -U "$os_user" -A peer --locale=C -E UTF8 >/dev/null

  # Only Unix sockets, only peer. The map lines say which OS user may act as
  # which role: this is NixOS's services.postgresql.identMap.
  cat > "$work/data/pg_hba.conf" <<EOF
# TYPE DATABASE USER       METHOD
local  all      $os_user    peer
local  all      area_owner  peer map=owner
local  all      area_app    peer map=app
local  all      fresh       peer map=fresh
local  all      area_other  peer
EOF
  cat > "$work/data/pg_ident.conf" <<EOF
# MAPNAME SYSTEM-USERNAME PG-USERNAME
owner     $os_user        area_owner
app       $os_user        area_app
fresh     $os_user        fresh
EOF

  pg_ctl -D "$work/data" -l "$work/server.log" -w \
    -o "-c listen_addresses='' -c unix_socket_directories='$sock' -c log_connections=off" start >/dev/null
  trap 'pg_ctl -D "$work/data" -m fast stop >/dev/null' EXIT

  log "the server listens on no TCP address"
  psql -X -h "$sock" -U "$os_user" -d postgres \
    -c "SELECT current_setting('listen_addresses') AS listen_addresses, current_setting('unix_socket_directories') AS unix_socket_directories, current_setting('server_version') AS server_version"
  pid=$(head -1 "$work/data/postmaster.pid")
  echo "-- lsof on the postmaster (pid $pid), internet sockets (nothing below = none):"
  lsof -nP -a -p "$pid" -i 2>&1 || echo "(none; lsof exit status $?)"
  echo "-- the same, Unix sockets (control: lsof does see sockets):"
  lsof -nP -a -p "$pid" -U 2>&1 | sed 's#/private/tmp/[^ ]*/sock#<sock>#' || true
  echo "-- TCP attempt:"
  psql -X -h 127.0.0.1 -U area_app -d area -c 'SELECT 1' 2>&1 || true

  log "peer authentication"
  as "$os_user" postgres 00-bootstrap.sql
  echo "-- area_other has a pg_hba line with 'peer' and no map, so the OS user must be area_other:"
  psql -X -h "$sock" -U area_other -d area -c 'SELECT 1' 2>&1 || true
  echo "-- a role with no pg_hba line at all:"
  psql -X -h "$sock" -U postgres -d area -c 'SELECT 1' 2>&1 || true
  echo "-- area_app, mapped:"
  psql -X -At -h "$sock" -U area_app -d area -c 'SELECT current_user'

  as area_owner area  10-migration-001.sql
  as area_app   area  20-app-dml.sql
  as area_owner area  15-migration-001b.sql
  as area_app   area  21-app-dml-workflows.sql

  as area_app   area  30-app-ddl.sql

  # PostgreSQL's defaults first (PUBLIC may create temporary objects)...
  as area_app   area  40-temp.sql
  as fresh      area  50-fresh-public.sql
  # ...then the same after the owner revoked TEMPORARY from PUBLIC.
  as area_owner area  41-harden-temp.sql
  as area_app   area  40-temp.sql

  as area_owner area  60-migration-002.sql
  as area_app   area  61-app-after-002.sql
} 2>&1 | tee "$evidence/postgres.txt"
