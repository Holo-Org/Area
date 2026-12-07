#!/usr/bin/env bash
# PROTOTYPE, throwaway. Sets up a scratch PostgreSQL 18 cluster, builds the Go
# binary, runs every scenario and writes evidence/*.txt. Needs Nix and macOS.
#
#   ./run.sh                      everything (about 40 minutes)
#   REPS=1 WINDOW=8 ./run.sh      a quick smoke run
#
# Everything it creates (cluster, build cache, logs) goes under $WORK. It never
# deletes anything: pass a WORK that does not exist yet, or let it make one.
set -euo pipefail
export LC_ALL=C

if [ -z "${PROCSPLIT_IN_NIX:-}" ]; then
  exec env PROCSPLIT_IN_NIX=1 nix shell nixpkgs#go nixpkgs#postgresql_18 -c "$0" "$@"
fi

HERE=$(cd "$(dirname "$0")" && pwd)
# The Unix socket path must stay under 104 bytes on macOS, so keep WORK short.
WORK=${WORK:-$(mktemp -d "${TMPDIR:-/tmp}/area-split.XXXXXX")}
EVID=${EVID:-$HERE/evidence}
REPS=${REPS:-5}              # repetitions of each window scenario
WINDOW=${WINDOW:-30}         # measured seconds of API load per run
WARMUP=${WARMUP:-3}          # unmeasured seconds before that
RATE=${RATE:-50}             # API requests per second
SUFFIX=${SUFFIX:-}           # evidence/environment$SUFFIX.txt, for a second run into the same folder
HOOKS=16                     # hooks in the window scenarios (64 in the *-conc64 ones)
PERHOOK=1000000              # 16 x 1,000,000: far more than the window can drain
RESTART_REPS=${RESTART_REPS:-3}
PORT=47311                   # the default of -addr and -url in the Go code
BIN=$WORK/procsplit
SOCK=$WORK/sock
LSOF=/usr/sbin/lsof
if $LSOF -nP -iTCP:$PORT -sTCP:LISTEN >/dev/null 2>&1; then echo "port $PORT is already taken" >&2; exit 1; fi

mkdir -p "$WORK/logs" "$SOCK" "$EVID"
export GOPATH=$WORK/gopath GOCACHE=$WORK/gocache GOFLAGS=-modcacherw
export PROCSPLIT_DSN="host=$SOCK user=procsplit dbname=split"
PIDS=()

now_ms() { local t=$EPOCHREALTIME; echo $(( ${t/./} / 1000 )); }  # LC_ALL=C: the decimal point is a dot
cursor_sum() { "$BIN" verify -quick | sed 's/.*cursor_sum=//'; }
sql() { psql -h "$SOCK" -U procsplit split -qAtc "$1"; }
cpu_s() { ps -o time= -p "$1" 2>/dev/null | awk '{n=split($1,a,":"); s=0; for(i=1;i<=n;i++) s=s*60+a[i]; print s}'; }

cleanup() {
  for p in "${PIDS[@]:-}"; do [ -n "$p" ] && kill -9 "$p" 2>/dev/null || true; done
  pg_ctl -D "$WORK/pgdata" -m fast stop >/dev/null 2>&1 || true
}
trap cleanup EXIT

# ---------------------------------------------------------------- environment
env_report() {
  {
    echo "date:        $(date -u +%Y-%m-%dT%H:%M:%SZ)"
    echo "machine:     $(sysctl -n hw.model), $(sysctl -n machdep.cpu.brand_string)"
    echo "cores:       hw.ncpu=$(sysctl -n hw.ncpu) (performance $(sysctl -n hw.perflevel0.logicalcpu), efficiency $(sysctl -n hw.perflevel1.logicalcpu))"
    echo "memory:      $(( $(sysctl -n hw.memsize) / 1073741824 )) GiB"
    echo "os:          $(sw_vers -productName) $(sw_vers -productVersion) ($(sw_vers -buildVersion)), $(uname -m)"
    echo "go:          $(go version)"
    echo "postgres:    $(postgres --version)"
    echo "pgx:         $(cd "$HERE" && go list -m github.com/jackc/pgx/v5)"
    echo "nix:         $(nix --version | head -1)"
    echo "nixpkgs:     $(nix registry list | grep ' flake:nixpkgs ' | head -1 | sed 's/  */ /g')  (no revision: a path input, see go and postgres store paths)"
    echo "store paths: $(go env GOROOT), $(readlink -f "$(command -v postgres)" | sed 's|/bin/postgres$||')"
    echo "lsof:        $($LSOF -v 2>&1 | sed -n 's/.*revision: *//p' | head -1)"
    echo "load:        $RATE req/s open loop, $WARMUP s unmeasured + $WINDOW s measured (repetitions: REPS=$REPS)"
    echo "backlog:     $HOOKS hooks x $PERHOOK occurrences (window runs); 8 x 2500 = 20000 (restart runs)"
  } | tee "$EVID/environment$SUFFIX.txt"
}

# ---------------------------------------------------------------- PostgreSQL
start_pg() {
  [ -e "$WORK/pgdata" ] && { echo "$WORK/pgdata exists; use a fresh WORK" >&2; exit 1; }
  initdb -D "$WORK/pgdata" -U procsplit --auth=trust >/dev/null
  pg_ctl -D "$WORK/pgdata" -o "-c listen_addresses= -c unix_socket_directories=$SOCK" \
    -l "$WORK/pg.log" -w start >/dev/null
  createdb -h "$SOCK" -U procsplit split
  {
    echo "PostgreSQL settings (defaults of initdb; only listen_addresses and the socket directory are set):"
    sql "select name || ' = ' || current_setting(name) from pg_settings where name in ('fsync','synchronous_commit','wal_sync_method','shared_buffers','max_wal_size','max_connections','listen_addresses','unix_socket_directories') order by 1"
  } | tee -a "$EVID/environment$SUFFIX.txt"
}

reset_db() { # reset_db hooks
  "$BIN" setup -reset -hooks "$1" >/dev/null
  sql "CHECKPOINT" >/dev/null
}

# ---------------------------------------------------------------- processes
# spawn NAME [ENV or wrapper command...] -- ARGS...   starts the binary, sets $PID
PID=0
spawn() {
  local name=$1; shift
  local wrap=()
  while [ "$1" != "--" ]; do wrap+=("$1"); shift; done
  shift
  "${wrap[@]}" "$BIN" "$@" >>"$WORK/logs/$name.log" 2>&1 &
  PID=$!
  PIDS+=("$PID")
}

wait_api() {
  for _ in $(seq 100); do
    curl -s -o /dev/null -XPOST "http://127.0.0.1:$PORT/run?workflow=1" && return 0
    sleep 0.1
  done
  echo "API did not come up" >&2; return 1
}

stop_pids() { # stop_pids PID...  (TERM, then KILL after 10 s)
  for p in "$@"; do kill -TERM "$p" 2>/dev/null || true; done
  for _ in $(seq 100); do
    local alive=0
    for p in "$@"; do kill -0 "$p" 2>/dev/null && alive=1; done
    [ $alive = 0 ] && return 0
    sleep 0.1
  done
  for p in "$@"; do kill -9 "$p" 2>/dev/null || true; done
}

# ---------------------------------------------------------------- window scenarios
# Scenario table: mode, wrapper for the worker, worker concurrency, backlog.
#   mode: api (API alone) | all | split (API process and worker process)
scenario_def() { # sets MODE WRAP CONC PER
  HOOKS=16; PER=$PERHOOK; CONC=16; WRAP=(env); MODE=split
  case $1 in
    idle-api)            MODE=api; PER=0 ;;
    idle-all)            MODE=all; PER=0 ;;
    all-backlog)         MODE=all ;;
    split-backlog)       MODE=split ;;
    split-nice19)        WRAP=(nice -n 19) ;;
    split-gomaxprocs2)   WRAP=(env GOMAXPROCS=2) ;;
    split-nice19-gomaxprocs2) WRAP=(nice -n 19 env GOMAXPROCS=2) ;;
    split-taskpolicy-b)  WRAP=(taskpolicy -b) ;;
    all-conc2)           MODE=all; CONC=2 ;;
    # overload: 64 hooks in flight on 10 cores (not in the default list)
    all-conc64)          MODE=all; HOOKS=64; CONC=64 ;;
    split-conc64)        HOOKS=64; CONC=64 ;;
    split-nice19-conc64) HOOKS=64; CONC=64; WRAP=(nice -n 19) ;;
    *) echo "unknown scenario $1" >&2; exit 1 ;;
  esac
}

run_window() { # run_window scenario rep
  local sc=$1 rep=$2 api_pid=0 wk_pid=0 c0 c1 t0 t1 cpu_a0 cpu_a1 cpu_w0 cpu_w1
  scenario_def "$sc"
  # 1-minute load average before this run starts: the machine is shared, so this
  # shows how busy it already was with work that is not ours
  local load_before; load_before=$(sysctl -n vm.loadavg | awk '{print $2}')
  reset_db "$HOOKS"
  local args=(-hooks "$HOOKS" -per-hook "$PER" -rounds "$ROUNDS" -worker-concurrency "$CONC")
  local tag="$sc.$rep"
  case $MODE in
    api)   spawn "$tag.api" env -- api "${args[@]}"; api_pid=$PID ;;
    all)   spawn "$tag.all" env -- all "${args[@]}"; api_pid=$PID; wk_pid=$PID ;;
    split) spawn "$tag.api" env -- api "${args[@]}"; api_pid=$PID
           spawn "$tag.worker" "${WRAP[@]}" -- worker "${args[@]}"; wk_pid=$PID ;;
  esac
  wait_api
  if [ "$PER" -gt 0 ]; then # let the worker reach full speed
    for _ in $(seq 100); do [ "$(cursor_sum)" -gt 2000 ] && break; sleep 0.1; done
    sleep 1
  fi
  local nice_of_worker="-"
  [ $wk_pid != 0 ] && nice_of_worker=$(ps -o nice= -p "$wk_pid" | tr -d ' ')

  local topf=$WORK/logs/$tag.top
  ( sleep $((WARMUP + 4)); top -l 2 -s 12 -n 0 | grep 'CPU usage' | tail -1 >"$topf" ) 2>/dev/null &
  local top_pid=$!
  c0=$(cursor_sum); t0=$(now_ms)
  cpu_a0=$(cpu_s "$api_pid"); [ $wk_pid != 0 ] && cpu_w0=$(cpu_s "$wk_pid") || cpu_w0=0
  local res
  res=$("$BIN" load -rate "$RATE" -duration "${WINDOW}s" -warmup "${WARMUP}s" -label "$sc" | grep '^RESULT')
  c1=$(cursor_sum); t1=$(now_ms)
  cpu_a1=$(cpu_s "$api_pid"); [ $wk_pid != 0 ] && cpu_w1=$(cpu_s "$wk_pid") || cpu_w1=0
  wait "$top_pid" 2>/dev/null || true
  local sysidle; sysidle=$(sed -n 's/.* \([0-9.]*\)% idle.*/\1/p' "$topf" 2>/dev/null || true)
  local secs; secs=$(awk -v a="$t0" -v b="$t1" 'BEGIN{printf "%.1f", (b-a)/1000}')
  local per_s; per_s=$(awk -v a="$c0" -v b="$c1" -v s="$secs" 'BEGIN{printf "%.0f", (b-a)/s}')
  local remaining; remaining=$(( HOOKS * PER - c1 ))

  # one line per run; summary() reads these
  echo "RUN scenario=$sc rep=$rep ${res#RESULT } occ_per_s=$per_s window_s=$secs backlog_left=$remaining cpu_api_or_all_s=$(awk -v a="$cpu_a0" -v b="$cpu_a1" 'BEGIN{printf "%.1f", b-a}') cpu_worker_s=$(awk -v a="${cpu_w0:-0}" -v b="${cpu_w1:-0}" 'BEGIN{printf "%.1f", b-a}') worker_nice=$nice_of_worker system_idle_pct=${sysidle:-NA} loadavg_before=$load_before" \
    | tee -a "$EVID/window-$sc.txt"
  [ "$PER" -gt 0 ] && [ "$remaining" -le 0 ] && echo "WARNING: backlog drained inside the window" | tee -a "$EVID/window-$sc.txt"

  local all_pids=("$api_pid"); [ $wk_pid != 0 ] && [ $wk_pid != "$api_pid" ] && all_pids+=("$wk_pid")
  stop_pids "${all_pids[@]}"
}

summary() {
  {
    echo "Window scenarios: API latency in ms at $RATE req/s ($WINDOW s measured after $WARMUP s warm-up), one row per run."
    echo "Latency counts from the intended send time (open loop). svc_p99 counts from the actual send."
    echo "occ/s = occurrences committed per second by the worker during the whole run, warm-up included."
    printf '%-26s %3s %6s %5s %7s %7s %7s %7s %8s %7s %6s %7s %5s %6s %6s\n' scenario rep n fail p50 p95 p99 max svc_p99 occ/s cpuAPI cpuWork nice idle% load1
    for f in "$EVID"/window-*.txt; do
      grep '^RUN' "$f" | sed 's/^RUN //' | awk '{
        for (i=1;i<=NF;i++){ split($i,kv,"="); v[kv[1]]=kv[2] }
        printf "%-26s %3s %6s %5s %7s %7s %7s %7s %8s %7s %6s %7s %5s %6s %6s\n", v["scenario"], v["rep"], v["n"], v["failed"], v["p50_ms"], v["p95_ms"], v["p99_ms"], v["max_ms"], v["svc_p99_ms"], v["occ_per_s"], v["cpu_api_or_all_s"], v["cpu_worker_s"], v["worker_nice"], v["system_idle_pct"], v["loadavg_before"]
      }'
    done | sort -k1,1 -k2,2n
    echo
    echo "Median over the repetitions (p99 and max are the median of each run's value; worst = largest max)."
    printf '%-26s %7s %7s %7s %7s %7s %9s %8s\n' scenario p50 p95 p99 max worst_max svc_p99 occ/s
    for f in "$EVID"/window-*.txt; do
      grep '^RUN' "$f" | sed 's/^RUN //' | awk '
        function med(a, n,   i, j, t) { for (i=2;i<=n;i++){ t=a[i]; for (j=i-1;j>=1 && a[j]>t;j--) a[j+1]=a[j]; a[j+1]=t } return (n%2) ? a[(n+1)/2] : (a[n/2]+a[n/2+1])/2 }
        { for (i=1;i<=NF;i++){ split($i,kv,"="); v[kv[1]]=kv[2] }
          sc=v["scenario"]; n++; P50[n]=v["p50_ms"]; P95[n]=v["p95_ms"]; P99[n]=v["p99_ms"]; MX[n]=v["max_ms"]; S99[n]=v["svc_p99_ms"]; OC[n]=v["occ_per_s"]; if (v["max_ms"]>worst) worst=v["max_ms"] }
        END { printf "%-26s %7.2f %7.2f %7.2f %7.2f %7.2f %9.2f %8.0f\n", sc, med(P50,n), med(P95,n), med(P99,n), med(MX,n), worst, med(S99,n), med(OC,n) }'
    done | sort
  } >"$EVID/summary.txt"
  cat "$EVID/summary.txt"
}

# ---------------------------------------------------------------- listening check
listening_check() {
  local out=$EVID/listening.txt
  : >"$out"
  reset_db "$HOOKS"
  local args=(-hooks "$HOOKS" -per-hook "$PERHOOK" -rounds "$ROUNDS" -worker-concurrency 16)
  spawn net.api env -- api "${args[@]}"; local api=$PID
  spawn net.worker env -- worker "${args[@]}"; local wk=$PID
  wait_api
  sleep 2
  {
    echo "== two-process mode, worker catching up (cursor sum $(cursor_sum))"
    for who in "api:$api" "worker:$wk"; do
      local name=${who%%:*} pid=${who##*:}
      echo
      echo "-- $name pid=$pid: $(ps -o args= -p "$pid" | sed "s|$WORK/||" | cut -c1-90)"
      echo "\$ lsof -nP -iTCP -sTCP:LISTEN -a -p $pid"
      $LSOF -nP -iTCP -sTCP:LISTEN -a -p "$pid" || echo "(no output, lsof exit status $?: nothing listening on TCP)"
      echo "\$ lsof -nP -i -a -p $pid          # every Internet socket, listening or not, TCP or UDP"
      $LSOF -nP -i -a -p "$pid" || echo "(no output, lsof exit status $?: no Internet socket at all)"
      echo "\$ lsof -nP -U -a -p $pid          # Unix-domain sockets"
      $LSOF -nP -U -a -p "$pid" || echo "(none)"
    done
  } >>"$out" 2>&1
  stop_pids "$api" "$wk"

  reset_db "$HOOKS"
  spawn net.all env -- all "${args[@]}"; local al=$PID
  wait_api; sleep 2
  {
    echo
    echo "== mode all, backlog running"
    echo "-- all pid=$al"
    echo "\$ lsof -nP -iTCP -sTCP:LISTEN -a -p $al"
    $LSOF -nP -iTCP -sTCP:LISTEN -a -p "$al" || echo "(nothing)"
  } >>"$out" 2>&1
  stop_pids "$al"
  cat "$out"
}

# ---------------------------------------------------------------- restart scenarios
# restart_run KIND REP  where KIND is api-kill (two processes, API killed),
# worker-kill (two processes, worker killed) or all-kill (one process killed).
RHOOKS=8; RPER=2500; RCONC=2; RTOTAL=$((RHOOKS * RPER)); KILL_AT=4; BACK_AT=8; RDUR=30
restart_run() {
  local kind=$1 rep=$2 tag=restart-$1.$2 f=$EVID/restart-$1.txt
  local args=(-hooks "$RHOOKS" -per-hook "$RPER" -rounds "$ROUNDS" -worker-concurrency "$RCONC")
  local ev=$WORK/logs/$tag.events watch=$WORK/logs/$tag.watch load=$WORK/logs/$tag.load
  : >"$ev"
  reset_db "$RHOOKS"
  local api=0 wk=0 al=0
  case $kind in
    api-kill|worker-kill) spawn "$tag.api" env -- api "${args[@]}"; api=$PID
                          spawn "$tag.worker" env -- worker "${args[@]}"; wk=$PID ;;
    all-kill)             spawn "$tag.all" env -- all "${args[@]}"; al=$PID ;;
  esac
  wait_api
  "$BIN" watch -every 250ms -duration "$((RDUR + 2))s" >"$watch" &
  local watch_pid=$!
  "$BIN" load -timeline -warmup 0s -duration "${RDUR}s" -rate "$RATE" -label "$tag" >"$load" &
  local load_pid=$!
  sleep "$KILL_AT"
  case $kind in
    api-kill)    echo "EVENT epoch_ms=$(now_ms) kill -9 API pid=$api" >>"$ev"; kill -9 "$api" ;;
    worker-kill) echo "EVENT epoch_ms=$(now_ms) kill -9 worker pid=$wk" >>"$ev"; kill -9 "$wk" ;;
    all-kill)    echo "EVENT epoch_ms=$(now_ms) kill -9 all pid=$al" >>"$ev"; kill -9 "$al" ;;
  esac
  local at_kill; at_kill=$(cursor_sum)
  sleep $((BACK_AT - KILL_AT))
  case $kind in
    api-kill)    spawn "$tag.api2" env -- api "${args[@]}"; api=$PID ;;
    worker-kill) spawn "$tag.worker2" env -- worker "${args[@]}"; wk=$PID ;;
    all-kill)    spawn "$tag.all2" env -- all "${args[@]}"; al=$PID ;;
  esac
  echo "EVENT epoch_ms=$(now_ms) restarted (cursor sum at kill+: $at_kill)" >>"$ev"
  for _ in $(seq 600); do [ "$(cursor_sum)" -ge "$RTOTAL" ] && break; sleep 0.1; done
  echo "EVENT epoch_ms=$(now_ms) cursor sum reached $(cursor_sum)" >>"$ev"
  wait "$load_pid" "$watch_pid" 2>/dev/null || true
  local live=(); for p in $api $wk $al; do [ "$p" != 0 ] && live+=("$p"); done
  stop_pids "${live[@]}"

  local viol; viol=$(cat "$WORK"/logs/"$tag"*.log | grep -c 'UNIQUE VIOLATION' || true)
  {
    echo "### $tag: $RTOTAL occurrences ($RHOOKS hooks x $RPER), worker concurrency $RCONC, API load $RATE req/s"
    echo "kill -9 at +${KILL_AT}s, restart at +${BACK_AT}s after the load started; the cursor sum at the kill was $at_kill"
    echo
    printf '%4s  %9s  %6s %6s  %s\n' t_s cursor_sum ok failed event
    local l0; l0=$(sed -n 's/.*epoch_ms=//p' "$load" | head -1)
    awk -v l0="$l0" -v dur="$RDUR" '
      FILENAME ~ /watch$/ { split($2,a,"="); split($3,b,"="); we[++nw]=a[2]; wc[nw]=b[2]; next }
      FILENAME ~ /events$/ { split($2,a,"="); ee[++ne]=a[2]; en[ne]=$0; sub(/^EVENT epoch_ms=[0-9]+ /,"",en[ne]); next }
      /^TIMELINE/ { split($3,t,"="); split($4,o,"="); split($5,f,"="); ok[t[2]]=o[2]; fl[t[2]]=f[2] }
      END {
        for (s=0; s<dur; s++) {
          c=0; for (i=1;i<=nw;i++) if (we[i] <= l0 + (s+1)*1000) c=wc[i]
          ev=""; for (i=1;i<=ne;i++) if (ee[i] >= l0+s*1000 && ee[i] < l0+(s+1)*1000) ev=ev "<- " en[i] " "
          printf "%4d  %9d  %6d %6d  %s\n", s, c, ok[s], fl[s], ev
        }
      }' "$watch" "$ev" "$load"
    echo
    "$BIN" verify -hooks "$RHOOKS" -per-hook "$RPER" || true
    echo "unique-key violations seen by the worker(s) in their logs: $viol"
    echo "rows in occurrences: $(sql 'select count(*) from occurrences'); rows in executions (API writes): $(sql 'select count(*) from executions')"
    echo
  } | tee -a "$f"
}

# ---------------------------------------------------------------- main
env_report
echo "== build"
(cd "$HERE" && go vet ./... && go build -o "$BIN" .)
start_pg
ROUNDS=$("$BIN" calibrate | tee -a "$EVID/environment$SUFFIX.txt" | sed 's/.* rounds=\([0-9]*\) .*/\1/')
echo "rounds=$ROUNDS" | tee -a "$EVID/environment$SUFFIX.txt"
"$BIN" setup -reset -hooks "$HOOKS"

if [ "${ONLY:-all}" = all ] || [ "$ONLY" = listening ]; then
  echo "== listening check"
  listening_check
fi

if [ "${ONLY:-all}" = all ] || [ "$ONLY" = restart ]; then
  for kind in api-kill worker-kill all-kill; do : >"$EVID/restart-$kind.txt"; done
  for rep in $(seq "$RESTART_REPS"); do
    for kind in api-kill worker-kill all-kill; do
      echo "== restart $kind run $rep"
      restart_run "$kind" "$rep"
    done
  done
fi

if [ "${ONLY:-all}" = all ] || [ "$ONLY" = windows ]; then
  SCENARIOS=${SCENARIOS:-"idle-api idle-all all-backlog split-backlog split-nice19 split-gomaxprocs2 split-nice19-gomaxprocs2 split-taskpolicy-b all-conc2"}
  for sc in $SCENARIOS; do : >"$EVID/window-$sc.txt"; done
  # interleave the scenarios so that drift in the machine hits all of them alike
  for rep in $(seq "$REPS"); do
    for sc in $SCENARIOS; do
      echo "== $sc run $rep"
      run_window "$sc" "$rep"
    done
  done
  summary
fi
echo "done; evidence in $EVID"
