#!/usr/bin/env bash
# Reruns the whole advisory record and writes advisories.csv, advisories.md and stats.json
# next to this script. Responses are cached under raw/. Use --refresh to fetch everything again.
#
#   ./advisories.sh             reuse raw/ where it exists, fetch what is missing
#   ./advisories.sh --refresh   ignore raw/ and fetch everything again (about 15 minutes)
#   ADV_ONLY=next,fastify ./advisories.sh   only the named groups (debugging; outputs are then partial)
#
# Needs: bash, python3 (3.11 or later, standard library only), gh (authenticated), network.
# Missing tools can be had without installing them:  nix shell nixpkgs#python3 nixpkgs#gh -c ./advisories.sh
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

for t in python3 gh; do
  command -v "$t" >/dev/null || { echo "missing tool: $t (try: nix shell nixpkgs#$t -c $0)" >&2; exit 1; }
done
gh auth status >/dev/null 2>&1 || { echo "gh is not authenticated (gh auth login)" >&2; exit 1; }
python3 -c 'import sys; sys.exit(sys.version_info < (3, 11))' || { echo "python3 >= 3.11 needed" >&2; exit 1; }

if [[ "${1:-}" == "--refresh" ]]; then
  export ADV_REFRESH=1
fi

export PYTHONDONTWRITEBYTECODE=1
cd "$here"
python3 collect.py
echo "wrote: $here/advisories.csv  $here/advisories.md  $here/stats.json" >&2
