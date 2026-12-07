#!/usr/bin/env bash
# PROTOTYPE: the host refuses a release closure that the cache's key did not
# sign, and never builds anything itself. See README.md.
#
# Plays CI (builds, signs, publishes to a file:// binary cache) and then plays
# the host (separate store, require-sigs, trusted-public-keys, max-jobs = 0),
# and writes what happened to evidence/*.txt. Nothing outside $WORK is written:
# the system store, /etc/nix and the system daemon are never used.
#
# Usage: ./run.sh            (WORK defaults to a fresh mktemp directory)
#        WORK=/some/dir ./run.sh
set -u -o pipefail

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
WORK=${WORK:-$(mktemp -d "${TMPDIR:-/tmp}/area-signed.XXXXXX")}
WORK=$(cd "$WORK" 2>/dev/null && pwd || { mkdir -p "$WORK" && cd "$WORK" && pwd; })
EVI=$HERE/evidence
mkdir -p "$EVI" "$WORK"
# Remove only what this script made, so that WORK may be a directory we share.
rm -rf "$WORK"/{keys,conf,conf-untrusted,conf-trusted,cache,cache-forged,ci,hosts,store-hostb,hostb,builds,daemon-*,nixstore,mk.nix}
mkdir -p "$WORK"/{keys,conf,builds,hosts}

# Every store path lives under $S, not /nix/store: with a non-default store
# directory, a plain "local" store builds on Darwin (a chroot store cannot).
S=$WORK/nixstore
FAILS=0

# Hermetic Nix configuration: neither /etc/nix/nix.conf nor the user's files.
export NIX_CONF_DIR=$WORK/conf NIX_USER_CONF_FILES=$WORK/conf/user.conf
export NIX_CONFIG= NIX_PATH=
unset NIX_REMOTE NIX_STORE_DIR NIX_STATE_DIR
: > "$WORK/conf/user.conf"
cat > "$WORK/conf/nix.conf" <<EOF
experimental-features = nix-command
build-dir = $WORK/builds
EOF

# --- evidence plumbing -----------------------------------------------------
# Paths under $WORK are printed as <work>, and two harmless warnings about GC
# roots and the channel search path are dropped; everything else is verbatim.
tidy() { sed -e "s#$WORK#<work>#g" -e "s#${TMPDIR:-/tmp}#<tmp>#g" | grep -v -e "you did not specify '--add-root'" -e "Nix search path entry" || true; }
LOG=/dev/null
section() { LOG=$EVI/$1.txt; { echo "# PROTOTYPE evidence: $2"; echo "# $(date -u +%Y-%m-%dT%H:%M:%SZ), $(nix --version | head -n 1), $(uname -sm), macOS $(sw_vers -productVersion 2>/dev/null || echo n/a)"; echo "# <work> = scratch directory of the run; store directory = <work>/nixstore"; echo; } > "$LOG"; }
say() { printf '\n## %s\n' "$*" | tee -a "$LOG" >/dev/null; }
# check NAME EXPECTED_RC 'REGEX' -- command...
# Runs the command, records it, its output and its exit code, and checks both.
check() {
  local name=$1 want=$2 pat=$3; shift 4
  local out rc status=ok
  out=$("$@" 2>&1); rc=$?
  { printf '\n### %s\n$ %s\n' "$name" "$(printf '%s ' "$@" | tidy)"
    printf '%s\n' "$out" | tidy
    printf '[exit %s]\n' "$rc"; } >> "$LOG"
  [ "$rc" = "$want" ] || status="FAIL(exit $rc, wanted $want)"
  printf '%s\n' "$out" | grep -q -E -- "$pat" || status="FAIL(no match for /$pat/)"
  [ "$status" = ok ] || FAILS=$((FAILS + 1))
  printf '[%s] %s\n' "$status" "$name" | tee -a "$LOG" "$EVI/summary.txt" >/dev/null
  printf '[%s] %s\n' "$status" "$name"
}

: > "$EVI/summary.txt"
rm -f "$EVI"/0*.txt

# --- 0. keys, derivations ---------------------------------------------------
section 00-ci "CI: keys, three release closures, a signed binary cache"
nix key generate-secret --key-name area-test-A-1 > "$WORK/keys/A.sec"
nix key convert-secret-to-public < "$WORK/keys/A.sec" > "$WORK/keys/A.pub"
nix key generate-secret --key-name area-test-B-1 > "$WORK/keys/B.sec"
nix key convert-secret-to-public < "$WORK/keys/B.sec" > "$WORK/keys/B.pub"
PUB_A=$(cat "$WORK/keys/A.pub"); PUB_B=$(cat "$WORK/keys/B.pub")
{ say "keys (public halves; the secret halves stay in <work>/keys)"; echo "A: $PUB_A"; echo "B: $PUB_B"; } >> "$LOG"

# Four distinct input-addressed derivations that need nothing but /bin/sh.
# Input-addressed on purpose: content-addressed paths need no signature.
cat > "$WORK/mk.nix" <<'EOF'
let
  mk = name: builtins.derivation {
    inherit name;
    system = builtins.currentSystem;
    builder = "/bin/sh";
    args = [ "-c" "echo release ${name} > $out" ];
  };
in {
  a = mk "area-release-a";             # CI signs it with key A
  unsigned = mk "area-release-unsigned"; # CI publishes it without a signature
  b = mk "area-release-b";             # CI signs it with key B
  unbuilt = mk "area-release-unbuilt"; # never published: the host would have to build it
}
EOF

CI="local?store=$S&state=$WORK/ci/state&log=$WORK/ci/log"
inst() { nix-instantiate --store "$1" "$WORK/mk.nix" -A "$2" 2>/dev/null; }
for n in a unsigned b; do
  D=$(inst "$CI" $n)
  check "CI builds $n" 0 "area-release-$n" -- nix-store --store "$CI" --realise "$D"
done
P_A=$(ls -d "$S"/*-area-release-a); P_U=$(ls -d "$S"/*-area-release-unsigned); P_B=$(ls -d "$S"/*-area-release-b)

CACHE="file://$WORK/cache?store=$S"
check "CI copies a to the cache, signed with key A" 0 "copying path" -- \
  nix copy --from "$CI" --to "$CACHE&secret-key=$WORK/keys/A.sec" "$P_A"
check "CI copies unsigned to the cache, no key" 0 "copying path" -- \
  nix copy --from "$CI" --to "$CACHE" "$P_U"
check "CI copies b to the cache, signed with key B" 0 "copying path" -- \
  nix copy --from "$CI" --to "$CACHE&secret-key=$WORK/keys/B.sec" "$P_B"
{ say "what the cache holds: the signature lines of each narinfo"
  for p in "$P_A" "$P_U" "$P_B"; do
    h=$(basename "$p" | cut -d- -f1)
    echo "$(basename "$p"):"; grep -E '^(StorePath|Sig):' "$WORK/cache/$h.narinfo" | sed "s#$WORK#<work>#g" | sed 's/^/  /'
    grep -q '^Sig:' "$WORK/cache/$h.narinfo" || echo "  (no Sig line)"
  done; } >> "$LOG"

# A copy of the cache in which A's signature is transplanted onto the unsigned path.
cp -R "$WORK/cache" "$WORK/cache-forged"
grep '^Sig:' "$WORK/cache/$(basename "$P_A" | cut -d- -f1).narinfo" >> "$WORK/cache-forged/$(basename "$P_U" | cut -d- -f1).narinfo"

# --- the host ---------------------------------------------------------------
# A fresh chroot store per case, so that one case cannot hand a path to the next.
# Same logical store directory as CI ($S), physical files under hosts/<case>/.
n=0
newhost() { n=$((n + 1)); H="local?root=$WORK/hosts/$n&store=$S"; }
# hostopts STORE KEYS [REQUIRE_SIGS] [MAX_JOBS] [CACHE]: the host's settings, explicit.
hostopts() {
  HO=(--store "$1" --option require-sigs "${3:-true}" --option trusted-public-keys "$2"
      --option substituters "${5-$CACHE}" --option max-jobs "${4:-0}")
}

section 01-refusals "the host: fetch what the team key signed, refuse the rest, never build"
{ say "host settings under test"; echo "require-sigs = true; trusted-public-keys = <key A>; substituters = <the cache>; max-jobs = 0"; } >> "$LOG"

newhost; hostopts "$H" "$PUB_A"
check "R0 a (signed by A) is fetched" 0 'copying path .*area-release-a.* from' -- nix-store "${HO[@]}" --realise "$P_A"
check "R0b the host's own store now holds it, with the content CI built" 0 "release area-release-a" -- cat "$WORK/hosts/$n/nix/store/$(basename "$P_A")"
newhost; hostopts "$H" "$PUB_A"
check "R1 unsigned is refused" 1 "not signed by any of the keys in 'trusted-public-keys'" -- nix-store "${HO[@]}" --realise "$P_U"
check "R1b the refused path is not in the host's store" 0 "absent" -- sh -c 'test ! -e "$1" && echo absent' _ "$WORK/hosts/$n/nix/store/$(basename "$P_U")"
newhost; hostopts "$H" "$PUB_A"
D_U=$(inst "$H" unsigned)
check "R1c unsigned, derivation known to the host: refused, and still no build fallback" 1 "unable to start any build" -- nix-store "${HO[@]}" --realise "$D_U"
newhost; hostopts "$H" "$PUB_A"
check "R2 b (signed by B, not trusted) is refused" 1 "not signed by any of the keys in 'trusted-public-keys'" -- nix-store "${HO[@]}" --realise "$P_B"
newhost; hostopts "$H" "$PUB_A" true 0 "file://$WORK/cache-forged?store=$S"
check "R3 unsigned with A's signature copied onto it is refused" 1 "not signed by any of the keys in 'trusted-public-keys'" -- nix-store "${HO[@]}" --realise "$P_U"
newhost; hostopts "$H" "$PUB_A"
check "R4 nix copy of unsigned is refused" 1 "lacks a signature by a trusted key" -- \
  nix copy --from "$CACHE" --to "$H" --option trusted-public-keys "$PUB_A" "$P_U"
newhost; hostopts "$H" "$PUB_A"
D_UNBUILT=$(inst "$H" unbuilt)
check "R5 a derivation that is not in the cache is not built (max-jobs = 0)" 1 "unable to start any build" -- \
  nix-store "${HO[@]}" --realise "$D_UNBUILT"
newhost; hostopts "$H" "$PUB_A"
D_A=$(inst "$H" a)
check "R6 realising a's derivation fetches the output, nothing is built" 0 'copying path .*area-release-a.* from' -- nix-store "${HO[@]}" --realise "$D_A"

section 02-controls "one setting at a time: each refusal flips when, and only when, its setting does"
# R1 (unsigned refused) <-> require-sigs
newhost; hostopts "$H" "$PUB_A" false
check "C1 unsigned, require-sigs = false: fetched" 0 'copying path .*area-release-unsigned.* from' -- nix-store "${HO[@]}" --realise "$P_U"
# R2 (b refused) <-> trusted-public-keys
newhost; hostopts "$H" "$PUB_A $PUB_B"
check "C2 b, trusted keys = A and B: fetched" 0 'copying path .*area-release-b.* from' -- nix-store "${HO[@]}" --realise "$P_B"
newhost; hostopts "$H" "$PUB_B"
check "C3 a, trusted keys = B only: refused (the trust is in the key, not in the cache)" 1 "not signed by any of the keys in 'trusted-public-keys'" -- nix-store "${HO[@]}" --realise "$P_A"
newhost; hostopts "$H" ""
check "C4 a, no trusted keys at all: refused" 1 "not signed by any of the keys in 'trusted-public-keys'" -- nix-store "${HO[@]}" --realise "$P_A"
# R0 (a fetched) <-> substituters
newhost; hostopts "$H" "$PUB_A" true 0 ""
check "C5 a, no substituter: not fetched (the fetch really comes from the cache)" 1 "don't know how to build|failed" -- nix-store "${HO[@]}" --realise "$P_A"
# R4 (nix copy refused) <-> --no-check-sigs
newhost
check "C6 nix copy of unsigned with --no-check-sigs: accepted" 0 "copying path" -- \
  nix copy --no-check-sigs --from "$CACHE" --to "$H" "$P_U"
# R5 (not built) <-> max-jobs, in the same chroot store, then in a store that can build
newhost; hostopts "$H" "$PUB_A" true 1
D_UNBUILT=$(inst "$H" unbuilt)
check "C7 unbuilt, max-jobs = 1, chroot store: the build is attempted (the platform then refuses it)" 1 "building using a diverted store is not supported on this platform" -- \
  nix-store "${HO[@]}" --realise "$D_UNBUILT"
HB="local?store=$WORK/store-hostb&state=$WORK/hostb/state&log=$WORK/hostb/log"
D_B=$(inst "$HB" unbuilt)
hostopts "$HB" "$PUB_A" true 0 ""
check "C8 unbuilt, max-jobs = 0, store that can build: refused" 1 "unable to start any build" -- nix-store "${HO[@]}" --realise "$D_B"
hostopts "$HB" "$PUB_A" true 1 ""
check "C9 unbuilt, max-jobs = 1, same store: built" 0 "building '.*area-release-unbuilt" -- nix-store "${HO[@]}" --realise "$D_B"

# --- trusted users ------------------------------------------------------------
section 03-trusted-users "does being a trusted user change any of it? Two daemons on a host store"
ME=$(id -un)
mkdir -p "$WORK/conf-untrusted" "$WORK/conf-trusted"
for kind in untrusted trusted; do
  cat > "$WORK/conf-$kind/nix.conf" <<EOF
experimental-features = nix-command daemon-trust-override
build-dir = $WORK/builds
require-sigs = true
trusted-public-keys = $PUB_A
substituters = $CACHE
max-jobs = 0
EOF
  : > "$WORK/conf-$kind/user.conf"
done
echo "trusted-users = $ME" >> "$WORK/conf-trusted/nix.conf"
DPIDS=()
trap 'kill "${DPIDS[@]}" 2>/dev/null' EXIT
start_daemon() { # kind flag
  mkdir -p "$WORK/daemon-$1/state"
  NIX_CONF_DIR=$WORK/conf-$1 NIX_USER_CONF_FILES=$WORK/conf-$1/user.conf \
  NIX_REMOTE="local?root=$WORK/daemon-$1/root&store=$S" NIX_STATE_DIR=$WORK/daemon-$1/state \
    nix daemon "$2" > "$WORK/daemon-$1/log" 2>&1 &
  DPIDS+=($!)
  for _ in $(seq 50); do [ -S "$WORK/daemon-$1/state/daemon-socket/socket" ] && return; sleep 0.2; done
  echo "daemon $1 did not start"; cat "$WORK/daemon-$1/log"; exit 2
}
{ say "setup"
  echo "Both daemons serve a chroot store with the host's settings (require-sigs, key A only, the cache,"
  echo "max-jobs = 0), read from their nix.conf. The 'trusted' daemon lists the calling user in trusted-users"
  echo "and uses its default trust (as the user's real machine does); the 'untrusted' daemon is started with"
  echo "--force-untrusted. Their own logs, at the end of this file, say which is which." ; } >> "$LOG"
start_daemon untrusted --force-untrusted
start_daemon trusted --default-trust
SU="unix://$WORK/daemon-untrusted/state/daemon-socket/socket?store=$S"
ST="unix://$WORK/daemon-trusted/state/daemon-socket/socket?store=$S"

check "T1 untrusted connection: a (signed by A) is fetched" 0 'copying path .*area-release-a.* from' -- nix-store --store "$SU" --realise "$P_A"
check "T2 untrusted: unsigned is refused" 1 "not signed by any of the keys" -- nix-store --store "$SU" --realise "$P_U"
check "T3 untrusted: client asks for require-sigs = false, is ignored, unsigned still refused" 1 "Ignoring the client-specified setting 'require-sigs'" -- \
  nix-store --store "$SU" --option require-sigs false --realise "$P_U"
check "T4 untrusted: nix copy --no-check-sigs of unsigned is refused" 1 "lacks a signature by a trusted key" -- \
  nix copy --no-check-sigs --from "$CACHE" --to "$SU" "$P_U"
check "T5 trusted: unsigned is refused by the daemon's settings" 1 "not signed by any of the keys" -- nix-store --store "$ST" --realise "$P_U"
check "T6 trusted: the client adds key B to trusted-public-keys, b is fetched" 0 'copying path .*area-release-b.* from' -- \
  nix-store --store "$ST" --option trusted-public-keys "$PUB_A $PUB_B" --realise "$P_B"
check "T6b trusted: the client asks for require-sigs = false, nothing changes for a substitution (cause not investigated)" 1 "not signed by any of the keys" -- \
  nix-store --store "$ST" --option require-sigs false --realise "$P_U"
check "T7 trusted: nix copy --no-check-sigs of unsigned is accepted" 0 "copying path" -- \
  nix copy --no-check-sigs --from "$CACHE" --to "$ST" "$P_U"
{ say "what each daemon logged about its client"
  for kind in untrusted trusted; do echo "$kind daemon:"; sed -e "s#$WORK#<work>#g" -e "s/is user $ME /is user <user> /" -e 's/pid [0-9]*/pid N/' "$WORK/daemon-$kind/log" | sort -u | sed 's/^/  /'; done; } >> "$LOG"

echo
if [ "$FAILS" = 0 ]; then echo "all checks as expected"; else echo "$FAILS check(s) did not behave as expected"; fi
echo "evidence in $EVI, scratch in $WORK (delete it when done)"
[ "$FAILS" = 0 ]
