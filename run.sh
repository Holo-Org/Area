#!/usr/bin/env bash
# PROTOTYPE, throwaway. Runs every check and writes evidence/*.txt.
# Needs Nix (Node comes from nixpkgs#nodejs_22) and network access for `npm ci`.
set -euo pipefail
cd "$(dirname "$0")"
export EVIDENCE_DIR="$PWD/evidence"
export NO_COLOR=1
mkdir -p evidence
node_run() { nix shell nixpkgs#nodejs_22 -c "$@"; }

{
  echo "date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "node: $(node_run node --version)   npm: $(node_run npm --version)"
  echo "node store path: $(node_run bash -c 'readlink -f "$(command -v node)"')"
  echo
} > evidence/versions.txt

node_run npm ci --no-audit --no-fund >/dev/null
node_run npm ls --depth=0 >> evidence/versions.txt
{
  echo
  echo "resolved (from node_modules):"
  for p in vue solid-js svelte vite vitest jsdom eslint eslint-plugin-vue eslint-plugin-svelte eslint-plugin-solid; do
    echo "  $p $(node_run node -p "require('./node_modules/$p/package.json').version")"
  done
} >> evidence/versions.txt

# 1. client render + token (jsdom), 2. server render + compile warnings (node)
node_run npx vitest run --config vitest.client.config.ts 2>&1 | tee evidence/vitest-client.txt
node_run npx vitest run --config vitest.ssr.config.ts 2>&1 | tee evidence/vitest-ssr.txt

# 3. lint. ESLint exits 1 when it reports errors, which is the expected outcome here.
{
  echo "eslint $(node_run npx eslint --version) on src/ (the three components) and lint-extra/ (static javascript: URLs)"
  echo
  node_run npx eslint --format json src lint-extra 2>/dev/null | node_run node lint-summary.mjs || true
} > evidence/lint.txt
{
  echo
  echo "Rules this spike is about:"
  grep -E 'no-v-html|no-at-html-tags|no-innerhtml|no-script-url|valid-compile|jsx-no-script-url' evidence/lint.txt || true
} >> evidence/lint.txt
cat evidence/lint.txt

echo
echo "Done. Evidence in $EVIDENCE_DIR:"; ls evidence
echo "The real-browser check (evidence/browser.txt) is manual: see README.md."
