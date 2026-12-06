# PROTOTYPE pull service: one run, started by area-pull.timer.
#
# Reads the desired release (a stand-in for the GitHub Release: a key=value
# file next to the binary cache), fetches its closure from the cache, switches
# to it, runs the post-deployment check, and switches back by itself when the
# check fails.
#
# Prototype knobs, files in $state that the VM test writes:
#   rollback-mode  "generation" (default): nixos-rebuild switch --rollback
#                  "store-path": nixos-rebuild switch --store-path <previous>
#   skip-realise   present: do not run nix-store --realise before switching

state=/var/lib/area-pull
profile=/nix/var/nix/profiles/system
mkdir -p "$state"
touch "$state/failed"

pointer=$(curl -fsS "$AREA_POINTER_URL")
field() { printf '%s\n' "$pointer" | sed -n "s/^$1=//p"; }
tag=$(field tag)
commit=$(field commit)
store_path=$(field store_path)
if [ -z "$tag" ] || [ -z "$commit" ] || [ -z "$store_path" ]; then
  echo "pointer is incomplete: $pointer"
  exit 1
fi

current=$(readlink -f /run/current-system)
if [ "$current" = "$store_path" ]; then
  exit 0
fi
if grep -qxF "$store_path" "$state/failed"; then
  # A release that failed its check is not retried: without this, the next
  # run would deploy it again and the host would flap.
  exit 0
fi

result() { echo "RESULT tag=$tag outcome=$1"; }

graphql() {
  curl -fsS --max-time 5 -H 'Content-Type: application/json' \
    --data "{\"query\":\"$1\"}" http://127.0.0.1:8080/graphql
}

check() {
  local out reported deadline=$((SECONDS + 30))
  until out=$(graphql '{ version { tag commit storePath } }'); do
    if ((SECONDS >= deadline)); then
      echo "CHECK version field unreachable"
      return 1
    fi
    sleep 1
  done
  echo "CHECK version: $out"
  reported=$(jq -r '.data.version.commit // empty' <<<"$out")
  if [ "$reported" != "$commit" ]; then
    echo "CHECK commit mismatch: expected $commit, reported ${reported:-nothing}"
    return 1
  fi
  if ! out=$(graphql '{ workflowCount }'); then
    echo "CHECK database query: no answer"
    return 1
  fi
  echo "CHECK database query: $out"
  if ! jq -e '(.errors | not) and (.data.workflowCount | type == "number")' \
    <<<"$out" >/dev/null; then
    echo "CHECK database query failed"
    return 1
  fi
}

roll_back() {
  local mode
  mode=$(cat "$state/rollback-mode" 2>/dev/null || echo generation)
  echo "$store_path" >>"$state/failed"
  # Only roll back if the profile really moved to the new release; otherwise
  # --rollback would step back past the release the host was running.
  if [ "$(readlink -f "$profile")" != "$store_path" ]; then
    echo "profile did not move to $store_path; nothing to roll back"
    result not-switched
    exit 1
  fi
  echo "rolling back ($mode), previous system was $previous"
  local ok=0
  case $mode in
  # Without --no-reexec, --rollback first re-executes nixos-rebuild built
  # from <nixpkgs/nixos>, which a host without channels does not have.
  generation) nixos-rebuild switch --rollback --no-reexec || ok=$? ;;
  store-path) nixos-rebuild switch --store-path "$previous" || ok=$? ;;
  esac
  if [ "$ok" -ne 0 ]; then
    echo "rollback command failed with $ok"
    result rollback-failed
    exit 1
  fi
  echo "now on $(readlink -f /run/current-system)"
  result rolled-back
  exit 1
}

echo "deploying $tag ($commit): $store_path"
previous=$current
if [ ! -e "$state/skip-realise" ] && ! nix-store --realise "$store_path"; then
  # Not marked as failed: the cache may only be unreachable for now.
  result fetch-failed
  exit 1
fi
if ! nixos-rebuild switch --store-path "$store_path"; then
  echo "switch failed"
  roll_back
fi
if ! check; then
  roll_back
fi
result deployed
