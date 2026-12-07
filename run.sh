#!/usr/bin/env bash
# PROTOTYPE, throwaway. Runs every scenario against two servers and writes
# evidence/*.txt. Usage: ./run.sh   (about two minutes; needs network the first
# time, for `go mod download`).
#
#   none    :43101  gqlgen with no limit at all
#   decided :43102  the limits decided in the ticket (64 KiB, 5,000 tokens, cost 1,000)
#   frag    :43103  a second `decided` server with the cost probe off, for the
#                  timing runs (5d, 7b): only the stock limit walks the operation
#   open    :43105  no limits, probe off: where the time of 7b goes
#   drop    :43104  same, with the validation rule OverlappingFieldsCanBeMerged
#                  removed (EXPERIMENT_DROP_RULE), to attribute the time of 5d
set -u
export LC_ALL=C # decimal point, sort order
HERE=$(cd "$(dirname "$0")" && pwd)

# Toolchain pinned by flake.lock (nixpkgs-unstable): go, curl, jq.
if [ -z "${IN_PROTO_SHELL:-}" ]; then
  exec nix develop "path:$HERE" -c env IN_PROTO_SHELL=1 bash "$HERE/run.sh" "$@"
fi

cd "$HERE" || exit 1
EV=$HERE/evidence
B=$HERE/.build # untracked: binary, logs, scratch request/response bodies
mkdir -p "$EV" "$B"
NONE=43101
DEC=43102
FRAG=43103
DROP=43104
OPEN=43105
PIDS=()
trap 'kill "${PIDS[@]}" 2>/dev/null' EXIT

# ---------------------------------------------------------------- plumbing --

go build -o "$B/costlimit" . || exit 1

start() { # mode port
  LIMITS=$1 ADDR=127.0.0.1:$2 "$B/costlimit" >"$B/server-$2.log" 2>&1 &
  PIDS+=($!)
  for _ in $(seq 100); do
    curl -sf "http://127.0.0.1:$2/debug/stats" >/dev/null && return
    sleep 0.1
  done
  echo "server on :$2 did not start" >&2
  exit 1
}

EVF=/dev/null
ev() { EVF=$EV/$1; : >"$EVF"; }
say() { printf '%s\n' "$*" | tee -a "$EVF"; }
rule() { say; say "----------------------------------------------------------------"; say "$*"; say "----------------------------------------------------------------"; }
: >"$EV/summary.tsv"

# body QUERY [VARIABLES_JSON]  -> writes $B/body.json
body() {
  if [ $# -ge 2 ]; then
    jq -nc --arg q "$1" --argjson v "$2" '{query:$q, variables:$v}' >"$B/body.json"
  else
    jq -nc --arg q "$1" '{query:$q}' >"$B/body.json"
  fi
}

# send PORT BODYFILE [curl args]  -> sets R_*
send() {
  local port=$1 file=$2 w st
  shift 2
  curl -s -o /dev/null -X POST "http://127.0.0.1:$port/debug/reset"
  w=$(curl -s -o "$B/resp" -w '%{http_code} %{size_download} %{time_total}' --max-time "${MAXTIME:-120}" \
    -X POST -H 'Content-Type: application/json' --data-binary @"$file" "$@" "http://127.0.0.1:$port/graphql")
  [ -n "$w" ] || w="000 0 ${MAXTIME:-120}"
  read -r R_STATUS R_BYTES R_TIME <<<"$w"
  st=$(curl -s "http://127.0.0.1:$port/debug/stats")
  R_COST=$(jq -r '.computed_cost // "none"' <<<"$st")
  R_FIELDS=$(jq -r '.fields_executed' <<<"$st")
  R_CALLS=$(jq -r '.resolver_calls' <<<"$st")
  R_ALLOC=$(jq -r '(.alloc_bytes_since_reset/1048576*10|floor)/10' <<<"$st")
  R_BYRES=$(jq -c '.by_resolver' <<<"$st")
  R_CODE=-
  R_MSG=-
  if [ "$R_BYTES" -lt 2000000 ] && jq -e . "$B/resp" >/dev/null 2>&1; then
    R_CODE=$(jq -r '.errors[0].extensions.code // "-"' "$B/resp")
    R_MSG=$(jq -r '.errors[0].message // "-"' "$B/resp")
  elif [ "$R_BYTES" -lt 2000000 ]; then
    R_MSG=$(head -c 120 "$B/resp" | tr '\n' ' ') # not JSON: net/http's own text
  elif head -c 40 "$B/resp" | grep -q '"errors"'; then
    R_CODE=errors
  fi
  R_OK=no
  [ "$R_STATUS" = 200 ] && [ "$R_CODE" = - ] && [ "$R_MSG" = - ] && R_OK=yes
}

# show LABEL MODE QUERYTEXT  (prints the block, appends to summary.tsv)
show() {
  local q=${3:-}
  say
  say "== $1   [$2]"
  if [ -n "$q" ]; then
    if [ ${#q} -gt 400 ]; then
      say "query (${#q} chars): ${q:0:200} ... ${q: -120}"
    else
      say "query: $q"
    fi
  fi
  say "HTTP $R_STATUS | response $R_BYTES bytes | $R_TIME s | accepted and executed: $R_OK"
  if [ "$R_CODE" != - ] || [ "$R_MSG" != - ]; then say "error: code=$R_CODE message=\"$R_MSG\""; fi
  say "server: cost=$R_COST | resolver calls=$R_CALLS | fields executed=$R_FIELDS | Go allocations=${R_ALLOC} MiB"
  [ "$R_CALLS" -gt 0 ] && [ "$R_CALLS" -le 12 ] && say "        by resolver: $R_BYRES"
  printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$1" "$2" "$R_STATUS" "$R_CODE" "$R_COST" "$R_CALLS" "$R_FIELDS" "$R_BYTES" "$R_TIME" "$R_OK" >>"$EV/summary.tsv"
}

# run PORT MODE LABEL QUERY [VARS]
run() {
  local port=$1 mode=$2 label=$3 q=$4
  shift 4
  body "$q" "$@"
  send "$port" "$B/body.json"
  show "$label" "$mode" "$q"
}

# probe PORT QUERY [VARS]: send without printing; true when accepted
probe() {
  local port=$1 q=$2
  shift 2
  body "$q" "$@"
  send "$port" "$B/body.json"
  [ "$R_OK" = yes ]
}

# ------------------------------------------------------------------ queries --

# deep K WF N: workflows(first: WF) -> runs(first: N) -> workflow -> runs(first: N) ... K runs levels
deep() {
  local k=$1 wf=$2 n=$3 inner i
  inner="runs(first: $n) { id }"
  for ((i = 1; i < k; i++)); do inner="runs(first: $n) { id workflow { id $inner } }"; done
  echo "{ me { workflows(first: $wf) { id $inner } } }"
}

# hand formula for the cost of deep K WF N, to compare with what gqlgen computes
# runs_1 = N*1 ; runs_k = N*(3 + runs_{k-1}) ; total = 1 + min(WF,100)*(1 + runs_K)
deep_cost() {
  local k=$1 wf=$2 n=$3 r i
  r=$((n * 1))
  for ((i = 2; i <= k; i++)); do r=$((n * (3 + r))); done
  echo $((1 + wf * (1 + r)))
}

# chain HOPS: workflow(id) -> latestRun -> workflow -> latestRun ... HOPS single-object hops
chain() {
  local n=$1 inner=id i
  for ((i = n; i >= 1; i--)); do
    if ((i % 2 == 1)); then inner="latestRun { $inner }"; else inner="workflow { $inner }"; fi
  done
  echo "{ workflow(id: \"w1\") { $inner } }"
}

# aliases N FIELD: { me { a1: FIELD a2: FIELD ... } }
aliases() {
  local n=$1 f=$2 s='' i
  for ((i = 1; i <= n; i++)); do s+="a$i: $f "; done
  echo "{ me { $s} }"
}

# padded BYTES: a valid request of exactly BYTES bytes (trailing spaces), in $B/padded.json
padded() {
  local base='{"query":"{ me { id } }"}'
  printf '%s%*s' "$base" $(($1 - ${#base})) '' >"$B/padded.json"
}

# ------------------------------------------------------------------- start --

start none $NONE
start decided $DEC
PROBE=off start decided $FRAG
PROBE=off start none $OPEN
PROBE=off EXPERIMENT_DROP_RULE=OverlappingFieldsCanBeMerged start decided $DROP

ev 00-environment.txt
say "date:        $(date -u +%Y-%m-%dT%H:%M:%SZ)"
say "platform:    $(uname -sm)"
say "go:          $(go version)"
say "nixpkgs:     $(jq -r '.nodes.nixpkgs.locked | "\(.owner)/\(.repo) \(.rev)"' flake.lock)"
say "gqlgen:      $(go list -m github.com/99designs/gqlgen)"
say "gqlparser:   $(go list -m github.com/vektah/gqlparser/v2)"
say "curl:        $(curl --version | head -1)"
say "jq:          $(jq --version)"
say "seed data:   1 user, 50 workflows x (20 nodes, 100 runs, 3 services)"
say "limits:      none=:$NONE  decided=:$DEC (64 KiB body, 5000 tokens, cost 1000)"

# ========================================================== 1. no limits ====
ev 01-no-limits.txt
rule "1. NO LIMITS: a deep cyclic query. K = number of runs levels (workflow -> runs -> workflow -> runs ...), first: 100"
say "(Server :$NONE. Data: 50 workflows x 100 runs, so K=1 touches 5,000 runs, K=2 500,000, K=3 50,000,000.)"
for spec in "1 100 100" "2 100 100" "3 1 100"; do
  set -- $spec
  q=$(deep "$1" "$2" "$3")
  run $NONE none "S1 K=$1 workflows(first:$2) runs(first:$3)" "$q"
  say "hand formula for the cost: $(deep_cost "$1" "$2" "$3")  (the probe computed $R_COST)"
done
say
say "NOT RUN: K=3 with workflows(first: 100): 50 x 100 x 100 x 100 = 50,000,000 run objects, 50 times the 1,000,000 of the"
say "K=3/first:1 run above (16 MB of JSON, 2 GiB of Go allocations): about 800 MB of JSON, 100 GiB of allocations. Cost it would be charged: $(deep_cost 3 100 100)."

# ============================================= 2. the decided limits ========
ev 02-decided-limits.txt
rule "2. DECIDED LIMITS: the same queries"
for k in 1 2 3 4 5 6; do
  q=$(deep "$k" 100 100)
  run $DEC decided "S2 K=$k workflows(first:100) runs(first:100)" "$q"
  msgcost=$(sed -nE 's/operation has complexity ([0-9]+),.*/\1/p' <<<"$R_MSG")
  say "stock extension's number: ${msgcost:-n/a} | probe: $R_COST | hand formula: $(deep_cost "$k" 100 100)"
done
q=$(deep 3 1 100)
run $DEC decided "S2 K=3 workflows(first:1) runs(first:100)  (the one that ran unlimited)" "$q"

rule "2b. HOW DEEP CAN A QUERY GO UNDER THE COST LIMIT? Same first at every level (N), largest K accepted"
say "(K runs levels = 2K list/object hops below workflows. Bisection between K=1 and K=400.)"
say
say "N    max K accepted | cost at max K | fields executed | next K: code, message"
for n in 1 2 3 5 10 100; do
  if ! probe $DEC "$(deep 1 "$n" "$n")"; then
    q=$(deep 1 "$n" "$n")
    say "$(printf '%-4s' "$n") none: even K=1 is refused (cost $(deep_cost 1 "$n" "$n")): $R_CODE: $R_MSG"
    continue
  fi
  lo=1
  hi=400
  while ((hi - lo > 1)); do
    mid=$(((lo + hi) / 2))
    if probe $DEC "$(deep "$mid" "$n" "$n")"; then lo=$mid; else hi=$mid; fi
  done
  probe $DEC "$(deep "$lo" "$n" "$n")"
  c=$R_COST
  f=$R_FIELDS
  probe $DEC "$(deep "$((lo + 1))" "$n" "$n")"
  say "$(printf '%-4s' "$n") K=$lo | cost $c | $f fields | K=$((lo + 1)): $R_CODE: $R_MSG"
done

rule "2c. EDGE CASES OF \`first\` (the cap, omission, zero, negative, variables)"
for f in "" "(first: 0)" "(first: -1)" "(first: 100000)" "(first: 100)" '(first: $n)'; do
  if [ "$f" = '(first: $n)' ]; then
    q="query(\$n: Int) { me { workflows$f { id } } }"
    run $DEC decided "S2c workflows$f with n=100" "$q" '{"n":100}'
    q2="query(\$n: Int) { me { workflows$f { runs$f { id } } } }"
    run $DEC decided "S2c nested workflows$f runs$f with n=100" "$q2" '{"n":100}'
  else
    q="{ me { workflows$f { id } } }"
    run $DEC decided "S2c workflows$f" "$q"
  fi
done

# ==================================================== 3. legitimate reads ===
ev 03-legitimate-queries.txt
rule "3. THE BUILDER'S MAIN READ AND THE LIST PAGE, with the decided limits (cost limit 1,000)"
builder='query Builder($id: ID!) { workflow(id: $id) { id name enabled nodes { id kind } runs(first: 10) { id status } services { id name } } }'
list='{ me { workflows(first: 20) { name enabled } } }'
run $DEC decided "S3 builder: one workflow, its 20 nodes, latest 10 runs, its services" "$builder" '{"id":"w1"}'
say "by hand: workflow 1 + 3 scalars + nodes 20 x 2 + runs 10 x 2 + services 10 x 2 = $((1 + 3 + 40 + 20 + 20))"
run $DEC decided "S3 list page: first 20 workflows, name and enabled" "$list"
say "by hand: me 1 + workflows 20 x 2 = $((1 + 20 * 2))"
run $NONE none "S3 builder, for reference" "$builder" '{"id":"w1"}'

rule "3b. HEADROOM: what a richer screen would cost (not required by the case; the real schema's fields are not known yet)"
run $DEC decided "S3b list page + each workflow's nodes{id kind}" '{ me { workflows(first: 20) { id name enabled nodes { id kind } } } }'
run $DEC decided "S3b list page + nodes + services{id name}" '{ me { workflows(first: 20) { id name enabled nodes { id kind } services { id name } } } }'
run $DEC decided "S3b list page + latestRun{status}" '{ me { workflows(first: 20) { id name enabled latestRun { status } } } }'
run $DEC decided "S3b list page, first: 100 (the cap) + latestRun{status}" '{ me { workflows(first: 100) { id name enabled latestRun { status } } } }'
run $DEC decided "S3b list page + 10 runs per workflow" '{ me { workflows(first: 20) { id name runs(first: 10) { id status } } } }'
say
say "Extra scalar fields on a node in the builder's read (cost +20 each, since nodes x 20):"
lo=0
hi=200
while ((hi - lo > 1)); do
  mid=$(((lo + hi) / 2))
  extra=''
  for ((i = 1; i <= mid; i++)); do extra+="x$i: id "; done
  if probe $DEC "query Builder(\$id: ID!) { workflow(id: \$id) { id name enabled nodes { id kind $extra} runs(first: 10) { id status } services { id name } } }" '{"id":"w1"}'; then lo=$mid; else hi=$mid; fi
done
say "largest number of extra scalars per node accepted: $lo (cost $((82 + 20 * lo))); $hi is refused (cost $((82 + 20 * hi)))."
say "Equivalent: the builder has room for $((lo + 2)) scalar fields per node in total, with 20 nodes."

# ======================================================= 4. single chain ====
ev 04-single-object-chain.txt
rule "4. A CHAIN OF SINGLE OBJECTS, NO LIST: workflow -> latestRun -> workflow -> latestRun ... (latestRun is added to the slice for this)"
for h in 30 50 100 300; do
  run $NONE none "S4 hops=$h" "$(chain "$h")"
  run $DEC decided "S4 hops=$h" "$(chain "$h")"
done
say
say "Boundary on the decided server (bisection between 300 and 2,000 hops):"
lo=300
hi=2000
while ((hi - lo > 1)); do
  mid=$(((lo + hi) / 2))
  if probe $DEC "$(chain "$mid")"; then lo=$mid; else hi=$mid; fi
done
run $DEC decided "S4 hops=$lo (deepest accepted)" "$(chain "$lo")"
run $DEC decided "S4 hops=$hi (first refused)" "$(chain "$hi")"
run $DEC decided "S4 hops=1100" "$(chain 1100)"
run $NONE none "S4 hops=1100 (no limit)" "$(chain 1100)"
run $NONE none "S4 hops=5000 (no limit)" "$(chain 5000)"

# ================================================ 5. size, tokens, aliases ==
ev 05-size-tokens-aliases.txt
rule "5a. REQUEST SIZE (a valid request padded with trailing spaces)"
for size in 66560 65536 65537; do
  padded $size
  send $DEC "$B/padded.json"
  show "S5a $size bytes, Content-Length sent" decided
  send $DEC "$B/padded.json" -H 'Transfer-Encoding: chunked'
  show "S5a $size bytes, chunked (no Content-Length)" decided
done
padded 66560
send $NONE "$B/padded.json"
show "S5a 66560 bytes, no limits" none

rule "5b. TOKEN LIMIT. { me { id id id ... } } with N times id: N+5 tokens before the end of input (to be checked below)"
for n in 4990 4994 4995 4996 4997 5000 5001 5400; do
  q="{ me { $(printf 'id %.0s' $(seq "$n"))} }"
  run $DEC decided "S5b N=$n" "$q"
done
say
say "The same query without any limit, N=5400:"
run $NONE none "S5b N=5400" "{ me { $(printf 'id %.0s' $(seq 5400))} }"
say
say "A long comment and a long string are one token each (research claim):"
c=$(head -c 20000 /dev/zero | tr '\0' 'x')
run $DEC decided "S5b 20,000-char comment" "# $c
{ me { id } }"
run $DEC decided "S5b 20,000-char string argument" "{ workflow(id: \"$c\") { id } }"

rule "5c. MANY ALIASES OF A CHEAP FIELD within 5,000 tokens (3 tokens per alias: name, colon, field)"
for n in 997 998 1000 1600; do
  run $DEC decided "S5c $n aliases of id" "$(aliases "$n" id)"
done
run $NONE none "S5c 1600 aliases of id (no limit)" "$(aliases 1600 id)"
run $DEC decided "S5c 1600 aliases of __typename" "$(aliases 1600 __typename)"
say
say "Aliases of a list field, the bound on which is the cost: workflows(first: 100){id} costs 100 each."
for n in 5 9 10 11; do
  s=''
  for ((i = 1; i <= n; i++)); do s+="a$i: workflows(first: 100) { id } "; done
  run $DEC decided "S5c $n aliases of workflows(first:100){id}" "{ me { $s} }"
done

rule "5d. WHAT A 5,000-TOKEN REQUEST COSTS BEFORE THE COST LIMIT RUNS: the same field repeated N times"
say "(Servers :$FRAG and :$DROP have no cost probe, so the times are the stock server's. :$DROP lacks the validation rule OverlappingFieldsCanBeMerged.)"
rep() { echo "{ me { $(printf 'id %.0s' $(seq "$1"))} }"; }
for n in 500 1000 2000 4000 4995; do
  run $FRAG decided "S5d id x $n" "$(rep "$n")"
done
run $FRAG decided "S5d 1600 DISTINCT aliases of id (for comparison)" "$(aliases 1600 id)"
for n in 2000 4995; do
  run $DROP decided "S5d id x $n, rule OverlappingFieldsCanBeMerged removed" "$(rep "$n")"
done
say
say "10 concurrent requests of id x 4995 on :$FRAG (this machine has $(sysctl -n hw.ncpu 2>/dev/null || nproc) cores):"
body "$(rep 4995)"
t0=$EPOCHREALTIME
cpids=()
for i in $(seq 10); do
  curl -s -o /dev/null -w '%{http_code} %{time_total}\n' -X POST -H 'Content-Type: application/json' --data-binary @"$B/body.json" "http://127.0.0.1:$FRAG/graphql" >"$B/par-$i.txt" &
  cpids+=($!)
done
wait "${cpids[@]}"
t1=$EPOCHREALTIME
say "each (HTTP status, seconds): $(cat "$B"/par-*.txt | tr '\n' ';')"
say "wall time for the 10: $(echo "$t1 - $t0" | bc) s"

# ====================================================== 6. introspection ====
ev 06-introspection.txt
rule "6. INTROSPECTION (on for everyone)"
intro=$(cat queries/introspection.graphql)
run $DEC decided "S6 full introspection query (graphql-js default, as GraphiQL sends it)" "$intro"
say "response has $(jq '.data.__schema.types | length' "$B/resp" 2>/dev/null) types; the types AREA declares: $(jq -r '[.data.__schema.types[] | select(.name|test("^(Query|User|Workflow|Run|Node|Service|NodeKind)$")) | .name] | join(" ")' "$B/resp" 2>/dev/null)"
run $NONE none "S6 full introspection query (no limits, reference)" "$intro"
run $DEC decided "S6 { __schema { queryType { name } } }" '{ __schema { queryType { name } } }'
run $DEC decided '{ __type(name: "Workflow") { name fields { name } } }' '{ __type(name: "Workflow") { name fields { name } } }'
run $DEC decided "S6 { __typename }" '{ __typename }'
say
say "Nested list fields of __Type, the walk the MaxIntrospectionDepth rule limits (3 levels of fields/interfaces/possibleTypes/inputFields):"
run $DEC decided "S6 __type fields{type{fields{type{fields{name}}}}}" '{ __type(name: "Query") { fields { type { fields { type { fields { name } } } } } } }'
run $DEC decided "S6 __type fields{type{fields{name}}} (two levels)" '{ __type(name: "Query") { fields { type { fields { name } } } } }'
say
say "Is the \`__schema\` subtree really free? N aliases of the same sub-walk (types{fields{type{fields{name}}}}), 19 tokens each:"
for n in 1 10 100 250; do
  s=''
  for ((i = 1; i <= n; i++)); do s+="a$i: __schema { types { fields { type { fields { name } } } } } "; done
  run $DEC decided "S6 $n aliases of __schema{types{fields{type{fields{name}}}}}" "{ $s}"
done
say
say "The same with __type(name: ...), which IS counted:"
for n in 10 100 200; do
  s=''
  for ((i = 1; i <= n; i++)); do s+="a$i: __type(name: \"Query\") { fields { type { fields { name } } } } "; done
  run $DEC decided "S6 $n aliases of __type(name:\"Query\"){fields{type{fields{name}}}}" "{ $s}"
done

rule "6b. GRAPHIQL AND THE TRANSPORTS (POST only; GraphiQL is the GET page of the snippet)"
for spec in "GET /graphql" "GET /graphql?query=%7Bme%7Bid%7D%7D" "PUT /graphql" "DELETE /graphql" "OPTIONS /graphql"; do
  set -- $spec
  w=$(curl -s -o "$B/page" -w '%{http_code} %{content_type} %{size_download}' -X "$1" "http://127.0.0.1:$DEC$2")
  say "$1 $2 -> HTTP $w; has jsdelivr script: $(grep -c cdn.jsdelivr.net "$B/page") lines; has \"data\": $(grep -c '"data"' "$B/page")"
done
w=$(curl -s -o "$B/page" -w '%{http_code}' -X POST -H 'Content-Type: application/json' --data-binary '[{"query":"{ me { id } }"},{"query":"{ me { id } }"}]' "http://127.0.0.1:$DEC/graphql")
say "POST a JSON array (batching) -> HTTP $w: $(head -c 200 "$B/page")"
w=$(curl -s -o "$B/page" -w '%{http_code}' -X POST -H 'Content-Type: application/graphql' --data-binary '{ me { id } }' "http://127.0.0.1:$DEC/graphql")
say "POST Content-Type application/graphql -> HTTP $w: $(head -c 200 "$B/page")"

# ============================================================ 7. fragments ==
ev 07-fragments.txt
rule "7a. DEPTH HIDDEN IN FRAGMENTS (few tokens, deep expansion): does the cost still count it?"
frag_chain() { # levels
  local n=$1 s="{ workflow(id: \"w1\") { ...F1 } }" i
  for ((i = 1; i <= n; i++)); do
    if ((i < n)); then
      s+=" fragment F$i on Workflow { runs(first: 100) { id workflow { ...F$((i + 1)) } } }"
    else
      s+=" fragment F$i on Workflow { runs(first: 100) { id } }"
    fi
  done
  echo "$s"
}
for n in 1 2 4; do
  run $DEC decided "S7a fragment chain, $n levels, first: 100" "$(frag_chain "$n")"
done

rule "7b. FRAGMENT BOMB: F_i spreads F_(i+1) twice. gqlgen re-walks a fragment at every spread (issue 4420, research note)"
say "Server :$FRAG is a decided-limits server with PROBE=off, so that only the stock limit walks the operation (the probe would double the time)."
say "Its cost column reads none: the number is the one in gqlgen's own error message."
frag_bomb() { # levels
  local n=$1 s="{ workflow(id: \"w1\") { ...F0 } }" i
  for ((i = 0; i < n; i++)); do s+=" fragment F$i on Workflow { ...F$((i + 1)) ...F$((i + 1)) }"; done
  s+=" fragment F$n on Workflow { id }"
  echo "$s"
}
for n in 8 12 16 20 22 24 26 28; do
  MAXTIME=120 run $FRAG decided "S7b fragment bomb, $n levels (2^$n spreads)" "$(frag_bomb "$n")"
done

rule "7c. THE SAME BOMBS WITHOUT ANY LIMIT (no cost walk), probe off: where does the time of 7b go?"
for n in 20 24 28 40; do
  MAXTIME=120 run $OPEN none "S7c fragment bomb, $n levels (2^$n spreads), no limit" "$(frag_bomb "$n")"
done

# ================================================================= summary ==
ev 08-summary.txt
say "label | mode | HTTP | code | cost | resolver calls | fields executed | bytes | seconds | executed"
say "(tab-separated copy: evidence/summary.tsv)"
column -t -s "$(printf '\t')" "$EV/summary.tsv" | tee -a "$EVF" >/dev/null
echo "done. Evidence in $EV"
