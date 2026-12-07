# PROTOTYPE: the process split, measured

Throwaway code for the case
[Do we keep one codebase, run as an API process and a hook-worker process?](https://github.com/Holo-Org/Area/issues/57).
It is not the server. The earlier prototype
(`prototype/sqlite-writers`, `RESULTS_WRITERS.md` on that branch) measured the
database contention of two writers; this one measures the split itself: what a
backlog on the worker does to the API's latency when the worker is a goroutine
set of the same process and when it is a process of its own, what a restart of
either does to the other, and what each process listens on. The verdict is in the
case, `docs/cases/07-process-split.md`; this file only says what is here
and how to run it again.

- `main.go`: the single binary `procsplit` and its modes. `all` runs the API and
  the hook runner as goroutines of one process; `api` and `worker` run one half
  each. `setup`, `load`, `watch`, `verify` and `calibrate` are the tools the
  scenarios use.
- `api.go`: `POST /run?workflow=N`, the typical request: in one transaction, read
  a workflow row (about 3 kB of JSON) and insert one small row. It is the only
  code that listens (`127.0.0.1:47311`).
- `worker.go`: catches up a backlog. A hook is one cursor row. For each
  occurrence it does about 1 ms of CPU (parse an 800-byte JSON payload, then
  SHA-256 it `-rounds` times, calibrated at the start of the run), then, in one
  transaction, inserts `(hook, occurrence)` under its primary key and advances
  the hook's cursor with a compare-and-set. A restart reads the cursors and
  resumes. The third-party service is a pure function of `(hook, n)`: no
  network, no provider call, no database read on that side. The worker has
  `-worker-concurrency` hooks in flight at once.
- `load.go`: an open-loop generator. Request `i` is due at `i / rate` whatever
  happened to the earlier ones, and its latency counts from that due time, so a
  stalled server cannot hide the requests it made wait. It also reports the
  latency from the actual send (`svc_*`), which leaves out the generator's own
  scheduling delay.
- `admin.go`: the schema, `setup`, `watch` (the sum of the cursors every 250 ms),
  `verify` (rows against cursors, gaps, duplicates) and `calibrate`.
- `run.sh`: sets up a scratch PostgreSQL 18 cluster (Unix socket only, no TCP,
  default settings), builds the binary, runs every scenario and writes
  `evidence/`. It needs Nix and macOS. It deletes nothing.
- `evidence/`: the raw output of the run that the case cites.
  - `environment.txt`: machine, versions, PostgreSQL settings, calibration.
  - `summary.txt`: every window run and the medians.
  - `window-<scenario>.txt`: one line per run (latency, worker throughput, CPU
    time of each process, load of the machine).
  - `listening.txt`: the `lsof` output for the API, the worker and `all`.
  - `restart-<kind>.txt`: per second, the sum of the cursors, the API requests
    that succeeded and failed, the kill and the restart, then the verification.

## The scenarios

| Scenario | What runs | Worker |
| --- | --- | --- |
| `idle-api` | the API process alone | none |
| `idle-all` | mode `all`, nothing to catch up | idle |
| `all-backlog` | mode `all`, 16 hooks catching up | 16 goroutines in the API's process |
| `split-backlog` | `api` and `worker` processes | 16 hooks in flight |
| `split-nice19` | as above | `nice -n 19` |
| `split-gomaxprocs2` | as above | `GOMAXPROCS=2` |
| `split-nice19-gomaxprocs2` | as above | both |
| `split-taskpolicy-b` | as above | `taskpolicy -b` (macOS background QoS) |
| `all-conc2` | mode `all`, 16 hooks | 2 hooks in flight at once |
| `all-conc64` | mode `all`, 64 hooks | 64 goroutines: an overload on 10 cores |
| `split-conc64` | `api` and `worker` processes, 64 hooks | 64 hooks in flight |
| `split-nice19-conc64` | as above | `nice -n 19` |

The three `conc64` scenarios are not in the default list. They were run after
the main run, with 3 repetitions, into the same `evidence/` (hence
`environment-stress.txt`, whose calibration, 3363 rounds, differs by 3% from the
main run's 3480):

```sh
ONLY=windows REPS=3 SUFFIX=-stress SCENARIOS="all-conc64 split-conc64 split-nice19-conc64" ./run.sh
```

The backlog of a window run is 16 hooks of 1,000,000 occurrences, which the
worker cannot drain inside the 33 seconds: 20,000 would be gone in about three
seconds at full speed, before a measurement of a 99th percentile means anything.
The restart runs use 20,000 (8 hooks of 2,500) with 2 hooks in flight, so that
the catch-up lasts about 12 seconds. They kill with `SIGKILL` at +4 s and start
again at +8 s, in three ways: the API, the worker, and the single `all` process.
`run.sh` interleaves the window scenarios (all of them once, then again) so that
drift of the machine falls on each alike.

## Run

```sh
./run.sh                       # everything, about 45 minutes with 5 repetitions
REPS=1 WINDOW=8 ./run.sh       # a quick smoke run
ONLY=restart ./run.sh          # one part: listening, restart or windows
```

`WORK` (default: a fresh `mktemp -d`) holds the cluster, the build cache and the
logs. Keep its path short: a Unix socket path is limited to 104 bytes on macOS.
`run.sh` stops when the port 47311 is already used.

On Linux, the equivalent of `nice -n 19` between two services is
`CPUWeight=` on the worker's unit (systemd, cgroup v2, default 100, range 1 to
10000, relative share), or `CPUQuota=` for a hard cap. `run.sh` does not run on
Linux (`taskpolicy`, `sysctl hw.*`, `lsof` paths), and that was not measured.

## What the figures do not say

- One machine, and not an idle one: other sessions were running work on it
  (see the `load1` and `idle%` columns of `summary.txt`: the load average
  before a run went from 2 to 21, and the idle scenarios ran with 77 to 93%
  idle). The runs are interleaved, so that this falls on each scenario alike,
  but it is noise in every figure.
- `evidence/environment.txt` has a garbled `nixpkgs:` line (a `sed` bug in the
  `run.sh` that produced it, fixed since); `environment-stress.txt` has it right.
  The registry's nixpkgs is a local path input, so there is no revision to
  record: the store paths of Go and PostgreSQL are the pin.
- 10 cores. On a 2 vCPU host the same worker would contend harder; not measured.
- The "provider" is a function. No real HTTP wait, no `429`, no refresh of
  tokens.
- No credentials exist in this program. What the process split does for the
  secrets comes from reading tickets #29 and #30, not from this code.
- PostgreSQL runs with initdb defaults, `fsync` on, on the Mac's local disk.
- The load generator runs at normal priority on the same machine.
