#!/usr/bin/env bash
# A commit holding a secret, against jj-vet's push and ci stages.
#
#   nix shell github:renman-ymd/jj-vet nixpkgs#jujutsu nixpkgs#gitleaks nixpkgs#nushell \
#     -c bash docs/cases/evidence/jj-vet-secret.sh
#
# Builds a throwaway jj repository and a bare Git remote under a temporary
# directory, with a policy whose one check is gitleaks. The second commit adds
# a random token in GitHub's format. It then runs the push stage, pushes with a
# plain `jj git push` (which runs no stage), and runs the ci stage over what was
# pushed. Nothing leaves the machine; configuration goes to the temporary
# directory, not to the user's own.
set -uo pipefail
HERE=$(mktemp -d)
W="$HERE/repo"
REMOTE="$HERE/remote.git"
mkdir -p "$W" "$HERE/config"
export XDG_CONFIG_HOME="$HERE/config"
export JJ_CONFIG="$HERE/jjconfig.toml"
cat > "$JJ_CONFIG" <<'EOF'
[user]
name = "Case Test"
email = "case-test@example.invalid"
[ui]
color = "never"
paginate = "never"
EOF
git init --bare -q "$REMOTE"
cd "$W"
jj git init . >/dev/null 2>&1
jj git remote add origin "$REMOTE"
cat > jj-vet.toml <<'EOF'
[jj-vet]
version = 1

[checks.gitleaks]
command = ["gitleaks", "dir", ".", "--no-banner", "--redact"]
stages = ["push", "ci"]
EOF
echo "# test" > README.md
jj commit -m "add the policy" >/dev/null 2>&1
printf 'GITHUB_TOKEN=ghp_%s\n' "$(LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom | head -c 36)" > settings.env
jj commit -m "add settings" >/dev/null 2>&1
jj bookmark create test -r @- >/dev/null 2>&1

echo "== versions: $(jj --version), gitleaks $(gitleaks version), nushell $(nu --version)"
echo "== 1. push stage over unpushed work"
jj-vet vet --stage push; echo "exit $?"
echo "== 2. plain jj git push"
jj git push --bookmark test 2>&1; echo "exit $?"
echo "remote now holds:"; git --git-dir="$REMOTE" log --oneline test
echo "== 3. ci stage over the pushed commits"
jj-vet vet --stage ci -r test; echo "exit $?"
rm -rf "$HERE"
