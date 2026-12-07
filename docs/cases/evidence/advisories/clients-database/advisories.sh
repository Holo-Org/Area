#!/usr/bin/env bash
# Reruns the whole advisory record and writes advisories.csv and advisories.md (plus advisories_all_time.csv,
# tables.md, notable_candidates.md, summary.json) next to this script. Everything fetched lands in raw/.
#
# Needs: bash, gh (authenticated), python3 (standard library only), network access.
# Usage:   ./advisories.sh            full refetch (about 15 to 25 minutes; NVD allows 5 requests per 30 s)
#          KEEP_RAW=1 ./advisories.sh reuse what is already in raw/ and only rebuild
# Window:  WINDOW_START / WINDOW_END (default 2023-12-07 .. 2026-12-07, inclusive, on the publication date, UTC)
set -euo pipefail

OUT=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
RAW=$OUT/raw
export OUT
RUN_DATE=$(date -u +%Y-%m-%dT%H:%MZ)
export RUN_DATE
export WINDOW_START=${WINDOW_START:-2023-12-07}
export WINDOW_END=${WINDOW_END:-2026-12-07}
export KEEP_RAW=${KEEP_RAW:-0}
PY=(python3 -I "$OUT/analyse.py")

[[ $KEEP_RAW == 1 ]] || rm -rf "$RAW"
mkdir -p "$RAW"/{ghsa,ghsa_window,repo_advisories}

safe() { printf '%s' "$1" | sed 's/[^A-Za-z0-9._-]/_/g'; }

echo "== 1. direct dependencies from the npm and pub registries" >&2
"${PY[@]}" deps

echo "== 2. GitHub Advisory Database (REST /advisories, reviewed advisories, all time)" >&2
# Fetched without a date filter; the window is applied in analyse.py so that boundaries are explicit.
# Docs: https://docs.github.com/en/rest/security-advisories/global-advisories
tail -n +2 "$RAW/packages_all.tsv" | cut -f3,4 | sort -u | while IFS=$'\t' read -r eco pkg; do
  [[ $eco == other ]] && continue
  f=$RAW/ghsa/${eco}__$(safe "$pkg").json
  [[ $KEEP_RAW == 1 && -s $f ]] && continue
  gh api -X GET /advisories -f ecosystem="$eco" -f affects="$pkg" -f per_page=100 --paginate --slurp > "$f"
done

echo "== 3. same query with the server-side published filter, for the packages we were asked about" >&2
tail -n +2 "$RAW/packages_all.tsv" | awk -F'\t' '$5=="requested"||$5=="derived"{print $3"\t"$4}' | sort -u | while IFS=$'\t' read -r eco pkg; do
  [[ $eco == other ]] && continue
  f=$RAW/ghsa_window/${eco}__$(safe "$pkg").json
  [[ $KEEP_RAW == 1 && -s $f ]] && continue
  gh api -X GET /advisories -f ecosystem="$eco" -f affects="$pkg" -f published="$WINDOW_START..$WINDOW_END" \
    -f per_page=100 --paginate --slurp > "$f"
done

echo "== 4. repository security advisories (Flutter SDK, Dart SDK)" >&2
#    Also the repositories behind each package (repos.tsv): advisories that carry no package mapping are
#    invisible to the package queries above, but a repository listing finds them.
#    Docs: https://docs.github.com/en/rest/security-advisories/repository-advisories (published ones only, for us)
{ printf 'flutter/flutter\ndart-lang/sdk\n'; tail -n +2 "$OUT/repos.tsv" | cut -f1; } | while read -r repo; do
  f=$RAW/repo_advisories/${repo//\//__}.json
  [[ $KEEP_RAW == 1 && -s $f ]] && continue
  gh api "/repos/$repo/security-advisories" --paginate --slurp > "$f"
done

echo "== 5. OSV (POST /v1/query per package)" >&2
"${PY[@]}" osv

echo "== 6. vendor pages, NVD (rate limited) and MongoDB Jira" >&2
"${PY[@]}" vendor

echo "== 7. build CSVs and tables" >&2
"${PY[@]}" build

echo "== 8. assemble advisories.md (intro, generated tables, hand-written notes and sources)" >&2
# docs/*.md are written by hand from the run of 2026-12-07; tables.md is regenerated every run.
cat "$OUT/docs/intro.md" "$OUT/tables.md" "$OUT/docs/notable.md" "$OUT/docs/sources.md" > "$OUT/advisories.md"
echo "done: $OUT/advisories.csv and $OUT/advisories.md" >&2
