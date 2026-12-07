#!/usr/bin/env bash
# PROTOTYPE, wipe me. Sets up and runs the three comparisons, one after the
# other, and writes evidence/{postgres,sqlite,sqlite-go,mongodb}.txt.
#
#   ./run.sh              all of them
#   ./run.sh postgres     one of: postgres sqlite sqlite-go mongodb
#
# Everything is ephemeral: the tools come from `nix shell`, the data from a
# temporary directory (WORK=..., default `mktemp -d`; keep it short, the
# PostgreSQL socket path has a 103-character limit on macOS).
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
export WORK=${WORK:-$(mktemp -d)}
export EVIDENCE=${EVIDENCE:-$here/evidence}
mkdir -p "$EVIDENCE"

want=${1:-all}
runs() { [ "$want" = all ] || [ "$want" = "$1" ]; }

if runs postgres; then
  nix shell nixpkgs#postgresql_18 -c bash "$here/postgres/run.sh" >/dev/null
fi

if runs sqlite; then
  nix shell nixpkgs#sqlite nixpkgs#python3 -c bash "$here/sqlite/run.sh" >/dev/null
fi

if runs sqlite-go; then
  # Needs the network the first time (Go modules) and a C compiler (cgo).
  nix shell nixpkgs#go -c bash "$here/sqlite/go-drivers.sh" 2>&1 \
    | grep -v '^fetching path input' | tee "$EVIDENCE/sqlite-go.txt" >/dev/null
fi

if runs mongodb; then
  # mongodb-ce is unfree (SSPL): --impure and NIXPKGS_ALLOW_UNFREE are needed.
  NIXPKGS_ALLOW_UNFREE=1 nix shell --impure nixpkgs#mongodb-ce nixpkgs#mongosh \
    -c bash "$here/mongodb/run.sh" >/dev/null
fi

echo "evidence written to $EVIDENCE:"
ls -1 "$EVIDENCE"
