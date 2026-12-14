# Builds one of the flake's checks from the commit jj-vet is checking.
#
# Not `nix build .`: the copy jj-vet checks out has no `.git` of its own. Nix
# would read it as a plain directory, or, in GitHub Actions, where the copy sits
# inside the checkout's `.git`, refuse it as untracked in the outer repository.
# Through jj's git store, Nix reads the commit's tracked files and nothing else.

def main [check: string] {
  let system = ^nix eval --raw --impure --expr builtins.currentSystem
  let flake = $"git+file://(^jj git root)?rev=($env.JJ_COMMIT_ID)&allRefs=1"
  ^nix build --no-link --print-build-logs $"($flake)#checks.($system).($check)"
}
