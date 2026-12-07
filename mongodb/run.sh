#!/usr/bin/env bash
# PROTOTYPE, wipe me. Needs `mongod` and `mongosh` on PATH (the top-level
# run.sh gets them from `nix shell --impure nixpkgs#mongodb-ce nixpkgs#mongosh`).
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
evidence=${EVIDENCE:-$here/../evidence}
work=${WORK:-$(mktemp -d)}/mongo
port=${MONGO_PORT:-27118}
mkdir -p "$evidence" "$work/db" "$work/home"
rm -rf "$work/db" && mkdir -p "$work/db"

# mongosh keeps its history, config and logs under $HOME: keep them here.
export HOME=$work/home
# Test-only passwords, made up for this run.
pw() { LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom | head -c 16 || true; }
export ADMIN_PW=$(pw) OWNER_PW=$(pw) APP_PW=$(pw)

log() { printf '\n==== %s\n' "$*"; }
sh_() { mongosh --quiet "mongodb://127.0.0.1:$port/admin" --norc "$@" 2>&1; }
as() { local user=$1 pw=$2 db=$3 file=$4; log "mongosh -u $user (authenticationDatabase $db) --file $file"
       sh_ -u "$user" -p "$pw" --authenticationDatabase "$db" --file "$here/$file" || true; }

{
  log "versions"
  mongod --version | grep -E 'db version|gitVersion'
  echo "mongosh $(mongosh --version)"
  echo "host: $(uname -sm)"

  # Access control on from the first start. No Unix socket (the default one
  # would go to /tmp), loopback only.
  mongod --dbpath "$work/db" --port "$port" --bind_ip 127.0.0.1 --nounixsocket --auth \
         --logpath "$work/mongod.log" --logappend >/dev/null 2>&1 &
  mpid=$!
  trap 'kill "$mpid" 2>/dev/null; wait "$mpid" 2>/dev/null || true' EXIT
  for _ in $(seq 1 60); do
    sh_ --eval 'db.runCommand({ ping: 1 }).ok' 2>/dev/null | grep -q '^1$' && break
    sleep 0.5
  done

  log "access control is on: an unauthenticated client can do nothing"
  sh_ --eval 'try { printjson(db.getSiblingDB("area").getCollectionNames()) } catch (e) { print(e.codeName + ": " + e.message) }'

  log "first user, through the localhost exception"
  sh_ --file "$here/00-users.js"
  log "...and the exception is spent: a second unauthenticated createUser"
  sh_ --eval 'try { db.getSiblingDB("admin").createUser({user:"x",pwd:"x",roles:[]}) } catch (e) { print(e.codeName + ": " + e.message) }'

  as admin "$ADMIN_PW" admin 10-roles.js
  as area_owner "$OWNER_PW" area 20-migration.js

  for variant in rw dml scoped; do
    log "VARIANT area_app_$variant"
    echo "-- reset: the migration runs again as area_owner"
    sh_ -u area_owner -p "$OWNER_PW" --authenticationDatabase area --file "$here/20-migration.js" || true
    as "area_app_$variant" "$APP_PW" area 30-app.js
    log "state left behind (read by area_owner)"
    sh_ -u area_owner -p "$OWNER_PW" --authenticationDatabase area --file "$here/40-state.js" || true
  done
} 2>&1 | tee "$evidence/mongodb.txt"
