#!/usr/bin/env bash
# usage: probe.sh <port> <server log> <evidence file>
# Sends the three cases (and one collateral probe) to POST /graphql and appends,
# for each, the raw status line, content-type and body, then what the server
# logged while handling it (ANSI colour stripped, trimmed to $LOG_LINES lines).
set -u
PORT=$1; LOG=$2; OUT=$3; LOG_LINES=${LOG_LINES:-24}

post() { curl -s -m 20 -i -X POST "http://127.0.0.1:$PORT/graphql" \
  -H 'content-type: application/json' -H 'accept: application/json' -d "$1"; }

probe() { # name, request body
  local before after resp
  before=$(wc -c < "$LOG")
  resp=$(post "$2" | tr -d '\r')
  sleep 0.5
  {
    echo "## case: $1"
    echo "> POST /graphql  $2"
    echo "< $(printf '%s\n' "$resp" | head -n 1)"
    echo "< $(printf '%s\n' "$resp" | grep -i -m1 '^content-type:')"
    echo "< body: $(printf '%s\n' "$resp" | awk 'f{print} /^$/{f=1}')"
    echo "## server log while handling it"
    tail -c +"$((before + 1))" "$LOG" | sed -E 's/\x1b\[[0-9;]*m//g' > "$LOG.delta"
    local n; n=$(( $(wc -l < "$LOG.delta") ))
    if [ "$n" -eq 0 ]; then echo "(nothing)"; else head -n "$LOG_LINES" "$LOG.delta"; fi
    [ "$n" -gt "$LOG_LINES" ] && echo "(... $((n - LOG_LINES)) more lines of $n)"
    echo
  } >> "$OUT"
}

for id in leak crash missing; do
  probe "$id" "{\"query\":\"{ workflow(id: \\\"$id\\\") { id name } }\"}"
done
probe "invalid (collateral: a client mistake, not one of the three)" \
  '{"query":"{ workflow(id: \"x\") { nope } }"}'
