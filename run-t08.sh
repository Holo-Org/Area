#!/usr/bin/env bash
# PROTOTYPE, throwaway. The bounds proposed for T08 (LIMITS=t08): the decided
# limits, plus a token limit of 2,000 and graph/bounds.go, which refuses an
# operation selecting more than 2,000 fields once its fragments are expanded or
# asking for more than one __schema/__type. Replays the three attacks that got
# past the decided limits, and the legitimate reads. Writes
# evidence/09-t08-bounds.txt and evidence/summary-t08.tsv. About a minute.
#
#   decided :43112  the decided limits, cost probe off (reference times)
#   t08     :43116  the proposed bounds, cost probe off (timing runs)
#   t08p    :43117  the same with the cost probe, for the legitimate reads' cost
set -u
export LC_ALL=C
HERE=$(cd "$(dirname "$0")" && pwd)
if [ -z "${IN_PROTO_SHELL:-}" ]; then
  exec nix develop "path:$HERE" -c env IN_PROTO_SHELL=1 bash "$HERE/run-t08.sh" "$@"
fi
cd "$HERE" || exit 1
EV=$HERE/evidence
B=$HERE/.build
mkdir -p "$EV" "$B"
DEC=43112
T08=43116
T08P=43117
PIDS=()
trap 'kill "${PIDS[@]}" 2>/dev/null' EXIT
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
: >"$EV/summary-t08.tsv"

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

# show LABEL MODE QUERYTEXT  (prints the block, appends to summary-t08.tsv)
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
  printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$1" "$2" "$R_STATUS" "$R_CODE" "$R_COST" "$R_CALLS" "$R_FIELDS" "$R_BYTES" "$R_TIME" "$R_OK" >>"$EV/summary-t08.tsv"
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


rep() { echo "{ me { $(printf 'id %.0s' $(seq "$1"))} }"; }
frag_bomb() { # levels
  local n=$1 s="{ workflow(id: \"w1\") { ...F0 } }" i
  for ((i = 0; i < n; i++)); do s+=" fragment F$i on Workflow { ...F$((i + 1)) ...F$((i + 1)) }"; done
  s+=" fragment F$n on Workflow { id }"
  echo "$s"
}
schema_aliases() {
  local n=$1 s='' i
  for ((i = 1; i <= n; i++)); do s+="a$i: __schema { types { fields { type { fields { name } } } } } "; done
  echo "{ $s}"
}

PROBE=off start decided $DEC
PROBE=off start t08 $T08
start t08 $T08P
ev 09-t08-bounds.txt

rule "9a. FRAGMENT BOMB (7b): refused before the cost is computed?"
for n in 24 28 40; do
  MAXTIME=120 run $T08 t08 "S9a fragment bomb, $n levels (2^$n spreads)" "$(frag_bomb "$n")"
done
MAXTIME=120 run $DEC decided "S9a fragment bomb, 24 levels, decided limits (reference)" "$(frag_bomb 24)"

rule "9b. THE SAME FIELD REPEATED (5d): what is left under a 2,000-token limit"
for n in 1000 1995 1996 4995; do
  run $T08 t08 "S9b id x $n" "$(rep "$n")"
done
run $DEC decided "S9b id x 4995, decided limits (reference)" "$(rep 4995)"
say
say "10 concurrent requests of id x 1995 on :$T08 ($(sysctl -n hw.ncpu 2>/dev/null || nproc) cores):"
body "$(rep 1995)"
t0=$EPOCHREALTIME
cpids=()
for i in $(seq 10); do
  curl -s -o /dev/null -w '%{http_code} %{time_total}\n' -X POST -H 'Content-Type: application/json' --data-binary @"$B/body.json" "http://127.0.0.1:$T08/graphql" >"$B/par-$i.txt" &
  cpids+=($!)
done
wait "${cpids[@]}"
t1=$EPOCHREALTIME
say "each (HTTP status, seconds): $(cat "$B"/par-*.txt | tr '\n' ';')"
say "wall time for the 10: $(echo "$t1 - $t0" | bc) s"

rule "9c. INTROSPECTION (6): one root field per operation"
for n in 1 2 250; do
  run $T08 t08 "S9c $n aliases of __schema{types{fields{type{fields{name}}}}}" "$(schema_aliases "$n")"
done
run $T08 t08 'S9c __schema and __type in one operation' '{ __schema { queryType { name } } __type(name: "Workflow") { name } }'
run $T08 t08 'S9c __schema twice through a fragment bomb at the root' '{ ...R0 } fragment R0 on Query { ...R1 ...R1 } fragment R1 on Query { __schema { queryType { name } } }'
run $DEC decided "S9c 250 aliases of __schema, decided limits (reference)" "$(schema_aliases 250)"

rule "9d. LEGITIMATE READS under the proposed bounds (cost probe on)"
intro=$(cat queries/introspection.graphql)
run $T08P t08 "S9d full introspection query (what GraphiQL sends)" "$intro"
say "its tokens: about $(tr -c 'A-Za-z0-9_' ' ' <queries/introspection.graphql | wc -w) names, plus punctuation; accepted means under 2,000"
builder='query Builder($id: ID!) { workflow(id: $id) { id name enabled nodes { id kind } runs(first: 10) { id status } services { id name } } }'
run $T08P t08 "S9d builder read" "$builder" '{"id":"w1"}'
run $T08P t08 "S9d list page" '{ me { workflows(first: 20) { name enabled } } }'
run $T08P t08 "S9d list page + nodes + services" '{ me { workflows(first: 20) { id name enabled nodes { id kind } services { id name } } } }'
run $T08P t08 "S9d fragment chain, 2 levels (7a), still costed" "{ workflow(id: \"w1\") { ...F1 } } fragment F1 on Workflow { runs(first: 100) { id workflow { ...F2 } } } fragment F2 on Workflow { runs(first: 100) { id } }"

say
column -t -s "$(printf '\t')" "$EV/summary-t08.tsv" | tee -a "$EVF" >/dev/null
echo "done. Evidence in $EV/09-t08-bounds.txt"
