#!/usr/bin/env bash
# PROTOTYPE, wipe me. Needs `sqlite3` and `python3` on PATH (from
# `nix shell nixpkgs#sqlite nixpkgs#python3`). The Go part is go-drivers.sh.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
evidence=${EVIDENCE:-$here/../evidence}
work=${WORK:-$(mktemp -d)}/sqlite
mkdir -p "$evidence" "$work"

{
  echo "==== versions"
  sqlite3 --version
  python3 --version
  echo "host: $(uname -sm)"
  # -I: isolated mode, so a stray sqlite3.py next to the script cannot shadow the module.
  python3 -I "$here/roles.py" "$work"
} 2>&1 | tee "$evidence/sqlite.txt"
