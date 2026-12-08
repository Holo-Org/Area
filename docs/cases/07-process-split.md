# Do we keep one codebase, run as an API process and a hook-worker process?

| | |
| --- | --- |
| Ticket | [Do we keep one codebase, run as an API process and a hook-worker process?](https://github.com/Holo-Org/Area/issues/57) |
| Lead | P4 |
| Ready by | Defence: MVP, Mon 14 Dec 2026 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/57#issuecomment-7498355203) |
| Verdict | **Keep**, on two conditions |
| Evidence taken | 7 December 2026 |
| Criteria | [7. Process split](../plan/criteria.md#7-process-split) |

## The need

Hooks detect events with no client open: each polls its service with a persisted cursor, and an occurrence
key `(hook, occurrence)` keeps an event from starting a workflow twice
([Do we adopt the hooks prototype's hybrid detection model?](https://github.com/Holo-Org/Area/issues/13)).
They run outside the request cycle. The API answers both clients and serves the web client from its origin.
The SYS-K8S feature, Nix variant, runs the server as several instances that keep answering when one is
killed (`features.md`).

The decision: one codebase and one build, run as two kinds of process, the API and the hook worker, each a
`systemd` service declared in the NixOS module ([ADR-0002](../adr/0002-nix-instead-of-docker-compose.md)).

## The alternatives

| Alternative | Gate | Argued |
| --- | --- | --- |
| One codebase, two processes: API and worker | Passes | Yes |
| One process: the API runs the hooks as goroutines | Passes | Yes |
| Separate services, each with its own codebase and deployment | Passes | Yes |

## The criteria and the evidence

The evidence is [`prototype/process-split`](https://github.com/Holo-Org/Area/tree/prototype/process-split/Bootstrap/spikes/backend/process-split),
run on 7 December 2026: one Go binary (Go 1.27.4, pgx 5.13.0) with three modes, `all` (one process), `api` and
`worker`, over PostgreSQL 18.7 with default settings and `fsync` on. The API's request reads a 3 kB workflow
and inserts a row in one transaction, at 50 requests a second, open loop, 1,500 measured requests a run. The
worker spends 1 ms of CPU per occurrence, then inserts it under its key and advances the hook's cursor in one
transaction. Rerun with `./run.sh` in that directory, about 45 minutes; it needs Nix and macOS.

It ran on one Mac (Apple M5, 10 cores) that other work was also using, so every figure carries that noise; the
runs were interleaved so the noise falls on each mode alike. There was no Linux run and no 2-vCPU host, and the
"provider" is a function, with no HTTP wait.

### Hooks keep running with no client open, and through a restart of the API (decisive)

20,000 occurrences to catch up, a `SIGKILL` at +4 s, a restart at +8 s, three runs of each:

| What was killed | The hooks while it was down | The API while it was down | Caught up at |
| --- | --- | --- | --- |
| The API, two processes | Kept going, about 1,750 occurrences a second, as before | Down for 3 to 4 s | +12 s |
| The worker, two processes | Stopped, then resumed from its cursor | Answered every request | +16 s |
| The one process | Stopped, then resumed from its cursor | Down for 3 to 4 s | +16 s |

Every run ended with 20,000 rows, all distinct, no key violation, and each hook's rows exactly 1 to its cursor.
The kills were not aimed inside a transaction.

So none of the three loses an event; a restart of the API pauses the hooks only when they share its process.
Separate services behave like two processes. Two processes, and separate services, do better.

### A backlog on the worker does not slow the API down (decisive)

Threshold, set here from the need and for the team to confirm: during a catch-up, the API's 99th percentile
stays under 50 ms and no request takes over 1 s. A tenth of a second is the limit for a response to feel
immediate, one second the limit for the user's flow of thought (Nielsen), and a screen may chain two requests.

API latency in ms, medians of five runs (three at 64 hooks):

| Mode | Hooks in flight | p50 | p99 | Worst request | Worker throughput |
| --- | --- | --- | --- | --- | --- |
| Idle, nothing to catch up | 0 | 1.84 | 2.84 | 24.8 | 0 |
| One process | 16 | 3.06 | 7.52 | 26.4 | 5,648/s |
| Two processes | 16 | 1.75 | 5.21 | 26.3 | 5,963/s |
| Two processes, worker at `nice -n 19` | 16 | 1.74 | 4.94 | 22.9 | 5,594/s |
| Two processes, worker at `GOMAXPROCS=2` | 16 | 1.73 | 2.05 | 19.3 | 1,840/s |
| One process | 64 | 10.75 | 30.09 | 74.7 | 6,480/s |
| Two processes | 64 | 0.85 | 10.23 | 31.3 | 6,259/s |

Every mode passes the threshold at this scale, the worst being one process at 64 hooks: a p99 of 30 ms,
ten times idle. At 16 hooks the p99 ranges of one and two processes overlap, so their gap is suggestive; at
64 they do not, and the split is clearly better. A priority (`nice`) changed nothing measurable; a cap
(`GOMAXPROCS=2`) brought the API back to idle and cut the worker's throughput by two thirds.

On Linux, the cap or the weight is set per unit: `CPUQuota=` or `CPUWeight=` (systemd, cgroup v2), read and not
run. Separate services would isolate at least as well, on separate hosts better.

### One store and one schema, shared by both (supporting)

Two processes and one process share one PostgreSQL database and one schema by construction. Separate services
either share the database, which keeps the coupling and adds deployments, or each owns its data and the hook
service asks the API for workflows and Connections over a second internal contract. Two processes and one
process do better.

### Number of units to build, deploy and watch (supporting)

| | Builds | `systemd` units | Contracts between them |
| --- | --- | --- | --- |
| Two processes | 1 | 2, plus one per extra API instance | None: the database |
| One process | 1 | 1 per instance | None |
| Separate services | 1 per service | 1 per service and instance | One per pair that talks |

One process does best; two processes add one unit.

### Security cost (decisive)

Scenario: a request from the network reaches the API but never the worker, which listens on no address.

**Reproduced** in the same prototype, with `lsof` on each process (`evidence/listening.txt`): the API's only
network socket is its listening address; the worker has no listening socket and no network socket at all,
only Unix-socket connections to PostgreSQL. In one process, the hooks run inside the process that parses every
request from the network.

What the split does not do, from reading the decisions: keep the delegated credentials away from the API.
[How are delegated credentials stored, refreshed and revoked?](https://github.com/Holo-Org/Area/issues/29)
gives their key to every server instance and to the worker, and refreshes under a lock both share; the API
encrypts tokens at connection and revokes them at disconnection, and
[#30](https://github.com/Holo-Org/Area/issues/30) has the API list a parameter's options through a query and
check the chosen value when the workflow is saved, offering only what the Owner could do themselves, which
reads the service on the Owner's behalf. So the split removes the worker's inbound surface, not the API's access to the
tokens. The criteria file already says so.

The prototype holds no credentials, and the worker's outbound calls to providers were not exercised.
"Listens on no address" is true because the worker's code opens no listener; nothing in its deployment
enforces it yet.

Separate services do the same as two processes, with one more network contract to secure.

### Learning cost (decisive)

Small for every alternative. Two processes is one binary with two entry points and one more `systemd` unit;
one process is the simplest; separate services add a contract between them, its client and its
authentication, and a deployment each.

## Verdict

**Keep**, on two conditions, in the NixOS module, by T69 (SYS-K8S, Wed 6 Jan):

1. **Enforce that the worker listens on no address**: `SocketBindDeny=any` on its unit, which stops it binding
   any IPv4 or IPv6 socket, and a NixOS test that checks it.
2. **Measure on the target host**, Linux with its real core count, during a catch-up, with and without a
   `CPUQuota=` or `CPUWeight=` on the worker, against the threshold above.

Two processes do better than one on both decisive criteria that differ: a restart of the API leaves the hooks
running, and under a heavy backlog the API's p99 is a third of what it is in one process. Separate services
do no better on any decisive
criterion and cost a contract and a deployment per service.

P4, who leads #57, accepted both conditions as written on 7 December 2026. They are part of T69 in the
[task breakdown](../plan/task-breakdown.md).

## Negative consequences accepted

- **Two units to deploy and watch** instead of one.
- **The worker and the API still share the machine and the database**: a backlog slows the API a little in
  every mode, unless the worker is capped, and a cap slows the catch-up.
- **The API holds the credentials' key** like the worker; the split is not a secrets boundary.

## The product under one process

One `systemd` unit per instance, each running the API and the hooks. Under SYS-K8S, with several instances,
every instance would poll every hook unless they share the hooks out, for instance with a lease per hook in
the database; without it, the occurrence key still keeps an event from starting two workflows, at the cost of
several times the calls to each provider. A restart of an instance pauses its hooks; a heavy catch-up slows its
requests, which a `GOMAXPROCS` cap on the whole process cannot separate from the API's own work.

## Review trigger

- The measurement on the target host fails the threshold with the worker capped.
- The worker needs an inbound address, for instance to receive webhooks directly.
- The team grows, or a part of the server must be released on its own schedule.

## Sources

- Tickets [#13](https://github.com/Holo-Org/Area/issues/13), [#29](https://github.com/Holo-Org/Area/issues/29),
  [#30](https://github.com/Holo-Org/Area/issues/30); [ADR-0002](../adr/0002-nix-instead-of-docker-compose.md);
  [features.md](../plan/features.md), SYS-K8S.
- [`prototype/process-split`](https://github.com/Holo-Org/Area/tree/prototype/process-split/Bootstrap/spikes/backend/process-split),
  its `evidence/` directory; [`prototype/sqlite-writers`](https://github.com/Holo-Org/Area/tree/prototype/sqlite-writers),
  for two writer processes on one database.
- systemd, `systemd.resource-control` (`CPUQuota=`, `CPUWeight=`, `SocketBindDeny=`), version 262.
- Jakob Nielsen, "Response Times: The 3 Important Limits", Nielsen Norman Group,
  <https://www.nngroup.com/articles/response-times-3-important-limits/>.
