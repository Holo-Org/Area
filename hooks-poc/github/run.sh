#!/usr/bin/env bash
# PROTOTYPE, throwaway. Runs every probe against GitHub with an ephemeral
# PostgreSQL, and writes RESULTS_GITHUB.md. Run it inside `nix-shell`.
#
# It requests reviews from the gh user on pull requests that someone else
# authored (see playground-seed.yml): that user gets one notification each.
set -euo pipefail
cd "$(dirname "$0")"

export REPO=${REPO:-Holo-Org/playground}
export PRS=${PRS:-1,2,3,4,5,6}
export REVIEWER=${REVIEWER:-$(gh api user --jq .login)}
GITHUB_TOKEN=$(gh auth token)
export GITHUB_TOKEN

pg=$(mktemp -d -t hooks-github-pg.XXXXXX)   # PROTOTYPE, wipe me
trap 'pg_ctl -D "$pg/data" -m immediate stop >/dev/null 2>&1 || true; rm -rf "$pg"' EXIT
initdb -D "$pg/data" -U hooks --auth=trust >/dev/null
pg_ctl -D "$pg/data" -o "-k $pg -c listen_addresses=''" -l "$pg/log" -w start >/dev/null
export DATABASE_URL="host=$pg user=hooks dbname=postgres"

go build -o "$pg/probe" .
"$pg/probe" "${1:-all}" > RESULTS_GITHUB.md.tmp
mv RESULTS_GITHUB.md.tmp RESULTS_GITHUB.md
echo "Results written to RESULTS_GITHUB.md"
