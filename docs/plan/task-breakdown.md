# Task breakdown

- Status: Revised after the Plan defence, which added the decisions of the
  [wayfinder map](https://github.com/Holo-Org/Area/issues/6) without moving the dates. It is turned into
  `Agile` issues (task T10), and revised at every Monday planning and at the MVP.
- Date: 2026-12-06

## Calendar

| Date | Fixed event |
| --- | --- |
| Tue 1 Dec 2026, 11:00 | **Defence: Plan** |
| Mon 7 → Sun 13 Dec | P4 works remotely |
| Mon 14 Dec, 14:00 | **Defence: MVP** |
| Sun 20 Dec → Sun 3 Jan | Holidays: at most 10 hours per person |
| Sun 17 Jan 2027, 23:42 | End of the project |
| Mon 18 Jan, 9:30 | **Defence: Final** |

## Assumptions

- Everyone works Monday to Wednesday, 9:00 to 17:00 (P2 until 18:00 on Wednesdays). Extra hours exist (P3
  a few a week, P4 some Saturdays and evenings) but are **not planned in**: they are the buffer. The week
  of the MVP is the exception: what does not fit by Wednesday 9 is scheduled into Thursday 10 and Friday
  11, and marked as overflow.
- Monday and Tuesday are in person; meetings land on those days when possible.
- Half a day is 4 hours. Each person plans one day at a time.
- Anyone takes any task, except **pinned tasks**: the work behind the architectural decision each member
  defends, and every change to the Nix files, which only P4 makes. Each member's share is read afterwards
  on the project's Timeline, not planned
  ([How do we count each member's share of the work?](https://github.com/Holo-Org/Area/issues/25)).
- At every Monday planning, the board shows at least as many available tasks as members working that week,
  each on its own chain, so that nobody waits on someone else.
- The server is Go with gqlgen
  ([Which backend framework do we build the server with?](https://github.com/Holo-Org/Area/issues/7)).
- The MVP workflow uses services that need no long OAuth review. Which ones is decided by
  [the services ticket](https://github.com/Holo-Org/Area/issues/12).
- Durations are estimates, not measurements. Compare them with what actually happened at each Monday
  planning.

## Reading the tables

- **Predecessors** are the tasks that must be **finished** before a task starts, or the wayfinder ticket
  whose **decision** it waits on (linked by name).
- Rows marked ⏳ are fixed events or waits. Nobody works on them, but time passes.
- **Bold rows** are on the critical path.
- **Chain** groups tasks that follow one another, so that one member can carry them in turn.
- **Who** names a member only for a pinned task, or the people a meeting needs. Any other task goes to
  whoever is free.
- **Target** is the day the task should be done by. *Overflow* marks a target past Wednesday 9, in the
  buffer hours.

## Phase 0: the Plan defence (Tue 1 Dec, morning), done

| Task | Duration | Predecessors | Who | When |
| --- | --- | --- | --- | --- |
| **T01 · Read the plan documents; each owner corrects their own part** | **1h** | **—** | **All** | **Tue 1, 9:00** |
| **T02 · Score the backend matrix and choose the framework** ([backend framework](https://github.com/Holo-Org/Area/issues/7)) | **45min** | **T01** | **All** | **Tue 1, 10:00** |
| T04 · Write the decision into `selection-backend.md` and set ADR-0001's status | 15min | T02 | P3 | Tue 1, 10:45 |
| **T05 · ⏳ Defence: Plan** | **11:00** | **T01, T04** | All | Tue 1, 11:00 |

## Phase 1: to the MVP (Mon 7 Dec → Mon 14 Dec, 14:00)

Nothing of the product is built yet: the week of the Plan defence went to the map's decisions. The targets
below come from scheduling what remains from Monday 7, 9:00. The scheduler ran on four members and the
pinned tasks, with Monday's meetings first. Each time a member was free, it gave them the startable task
with the longest chain behind it.

| Task | Duration | Predecessors | Chain | Who | Target |
| --- | --- | --- | --- | --- | --- |
| T12 · Port the hooks store to PostgreSQL, rerun experiment C ([PostgreSQL prototype](https://github.com/Holo-Org/Area/issues/8)) | 2h | T03 | Decisions and planning | P1 | Done |
| T17 · Grilling: [APK network strategy](https://github.com/Holo-Org/Area/issues/17) | 1h | — | Decisions and planning | P2, P4 | Done |
| T06 · Choose the services and the MVP workflow ([services](https://github.com/Holo-Org/Area/issues/12)) | 1h30 | T05, [OAuth services research](https://github.com/Holo-Org/Area/issues/11) | Decisions and planning | All | Mon 7 |
| T15 · Grilling: [hybrid detection?](https://github.com/Holo-Org/Area/issues/13) and [Keep PostgreSQL?](https://github.com/Holo-Org/Area/issues/9) | 30min | T12 | Decisions and planning | P1, P4 | Done |
| T21 · Grilling: [data-access layer](https://github.com/Holo-Org/Area/issues/10) and [missing values, empty branches](https://github.com/Holo-Org/Area/issues/14) | 1h | T02, T15 | Decisions and planning | P1, P4 | Mon 7 |
| T03 · Commit the evidence still outside the repository: the hooks prototype (P1), the web matrix scores (P2) | 30min | — | Decisions and planning | P1, P2 | Mon 7 |
| **T08 · Server skeleton: GraphQL endpoint and GraphiQL, with [#75](https://github.com/Holo-Org/Area/issues/75)'s limits and the bounds of [ADR-0001](../adr/0001-graphql-instead-of-openapi.md#consequences)** | **2h** | **T02** | **API and builder** | **P3** | **Mon 7** |
| T09 · Web skeleton: Vue, router, `vue-i18n` with English and French | 2h | T05 | Clients | anyone | Mon 7 |
| T07 · Flake skeleton: a dev shell with every toolchain | 2h | T02 | Nix | P4 | Mon 7 |
| T33 · Builder form ([builder prototype](https://github.com/Holo-Org/Area/issues/15)) | 2h | T06 | API and builder | anyone | Mon 7 |
| **T11 · Commit `schema.graphql` and the schema-versus-code test; report `graphql-inspector diff` against `main` on each pull request, blocking nothing** | **2h** | **T08** | **API and builder** | **P3** | **Mon 7** |
| T29 · Web: layout, navigation, accessible form components | 4h | T09 | Clients | anyone | Mon 7 |
| T22 · PostgreSQL in the flake, migrations | 3h | T07, T21 | Nix | P4 | Mon 7 |
| **T19 · Data model v1: users, identities, subscriptions, workflows, nodes, executions, hook state** | **3h** | **T11, T15** | **Engine** | **anyone** | **Tue 8** |
| T10 · Create the `Agile` issues from this breakdown; set the WIP limits on the board | 4h | T05 | Decisions and planning | anyone | Tue 8 |
| T18 · Web: generated GraphQL client and its `apiFetch` adapter; done when a query with a Bearer token reaches a plain-HTTP server from the emulator | 2h | T09, T11, T17 | API and builder | anyone | Tue 8 |
| T13 · Server package in the flake, `nix run` starts it | 4h | T07, T08 | Nix | P4 | Tue 8 |
| T23 · Local accounts: register, confirm, log in | 3h | T19, T21 | Engine | anyone | Tue 8 |
| **T24 · Workflow model and save-time validation (structure, key paths)** | **4h** | **T19, T21** | **Engine** | **anyone** | **Tue 8** |
| T14 · Capacitor wrap of the web app, server-address setting with its cleartext warning | 4h | T09 | Clients | P2 | Tue 8 |
| **T34 · Web: workflow queries, mutations and store** | **2h** | **T18, T24** | **API and builder** | **anyone** | **Tue 8** |
| T30 · Web: register and log-in screens | 4h | T18, T23, T29 | Clients | anyone | Tue 8 |
| T31 · Connector: the two MVP reaction services | 4h | T06, T19 | Connectors | anyone | Tue 8 |
| **T32 · Engine: walk the nodes, branch on the condition, substitute key paths** | **4h** | **T24** | **Engine** | **anyone** | **Wed 9** |
| T37 · Execution records and their query | 2h | T32 | Engine | anyone | Wed 9 |
| T25 · Connector: the MVP trigger service | 4h | T06, T19 | Connectors | anyone | Wed 9 |
| T26 · Android APK built by Nix ([APK prototype](https://github.com/Holo-Org/Area/issues/16)) | 4h | T07, T14 | Nix | P4 | Wed 9 |
| **T39 · Builder v1: a trigger and reactions from the catalogue** | **4h** | **T33, T34** | **API and builder** | **anyone** | **Wed 9** |
| T36 · Service discovery: the catalogue query | 2h | T25, T31 | Connectors | anyone | Wed 9 |
| T44 · Web: workflow list, enable and disable, run history | 4h | T30, T37 | Clients | anyone | Wed 9 |
| T20 · CI: the flake's checks (lint, tests, build, schema test) on every pull request | 4h | T07, T11 | Nix | P4 | Wed 9 |
| **T38 · Hook runner: persisted polling cursor with a floor and an overlap, and the occurrence key** | **4h** | **T32, T25** | **Engine** | **P1** | **Wed 9** |
| **T43 · Builder v2: the condition, several reactions, key-path mapping** | **4h** | **T39, T24, T36** | **API and builder** | **anyone** | **Thu 10 (overflow)** |
| **T42 · End-to-end test through the API: Action, condition, two reactions** | **2h** | **T38, T31** | **Engine** | **anyone** | **Thu 10 (overflow)** |
| T35 · Technical documentation v1, part 1: persistence model, accounts | 4h | T19, T23 | Documentation and features | anyone | Thu 10 (overflow) |
| T45 · SYS-BACKUP: scheduled timestamped dumps, one-command restore | 4h | T22 | Nix | P4 | Thu 10 (overflow) |
| T49 · Updated plan and a written analysis of what changed | 2h | T42 | Documentation and features | anyone | Thu 10 (overflow) |
| T27 · SYS-SECRETS: `.env.example`, secret scanning in CI; the documentation states the rule for a leaked secret, which T76 moves into `HOWTOCONTRIBUTE.md` | 2h | T20 | Documentation and features | anyone | Thu 10 (overflow) |
| T47 · Mobile: log in, list and toggle workflows in the APK | 4h | T26, T30, T44 | Clients | P2 | Thu 10 (overflow) |
| T40 · ENG-ADR: ADR-0003 on the workflow engine, with P1 | 2h | T32 | Documentation and features | anyone | Thu 10 (overflow) |
| T48 · README: build and run with Nix, endpoints and artefacts, and a link to [the public API](../public-api.md) | 2h | T13, T22, T26 | Nix | anyone | Thu 10 (overflow) |
| T16 · Settle the [divergences from the subject](https://github.com/Holo-Org/Area/issues/20). The [SYS-RELEASE variant](https://github.com/Holo-Org/Area/issues/19) is decided | 30min | — | Decisions and planning | anyone | Done |
| T28 · SYS-HEALTH: `/health` per dependency, answers within 1 s | 2h | T13, T22 | Documentation and features | anyone | Thu 10 (overflow) |
| T41 · Technical documentation v1, part 2: workflow model, failure semantics | 2h | T24, T32 | Documentation and features | anyone | Thu 10 (overflow) |
| **T46 · The MVP workflow, end to end, built in the web builder** | **2h** | **T42, T43** | **API and builder** | **P1, P3** | **Fri 11 (overflow)** |
| **T50 · Rehearsal and a fallback recording of the demo** | **2h** | **T46**, T27, T28, T35, T40, T41, T45, T47, T48, T49 | — | **All** | **Mon 14, 9:00** |
| **T51 · ⏳ Defence: MVP** | **14:00** | **T50** | — | All | Mon 14, 14:00 |

The schedule ends on Friday 11 at mid-morning, after 33 working hours. 14 tasks, 37.5 person-hours, land
in the overflow.

The MVP must show progress on at least 5 of the 15 declared feature points. T40 (ENG-ADR, 1), T27
(SYS-SECRETS, 1), T28 (SYS-HEALTH, 1) and T45 (SYS-BACKUP, 2) give exactly 5.

## Critical path

Counted in working hours, from Monday 7 to the MVP:

**T08 → T11 → T19 → T24 → T32 → T38 → T42 → T46 → T50 → T51**, about 25 working hours.

A second chain is just as long: **T24 → T34 → T39 → T43 → T46**. The builder reaches T46 at the same time
as the engine's end-to-end test. Either one slipping moves the MVP demo.

Two things stand out:

- **The critical path alone does not fit in Monday to Wednesday**, which hold 24 working hours. More people
  would not help: T46 lands in the overflow whoever works on it.
- **Four of the five MVP feature points wait on P4's Nix work.** T45 is Nix work itself, T27 waits on the
  CI (T20), and T28 on the server package (T13) and the database (T22). Only T40 does not. In the Nix
  chain, the tasks these features wait on go first.

## Questions

Answered at the Plan defence, against the plan of 30 November.

### Which task can slip by two days without moving the MVP?

**T10 · Create the `Agile` issues.** Nothing in the MVP waits on it, so it can move from Wednesday 2 to
Monday 7 without changing any other date. The board is simply less useful for those days. T16 (the
SYS-RELEASE grilling and the divergences from the subject) also has days of slack, since no MVP task
needs its answer.

### Which task moves everything the moment it slips by one hour?

**T02 · Choose the backend framework.** It sits between 10:00 and 10:45 on the morning of the Plan
defence. One hour late means walking into the defence without a decision, and the three skeleton tasks
that start that afternoon (T07, T08, T13) cannot start. The next working time is Wednesday, so an hour
lost on Tuesday morning costs half a day on the critical path.

### Where do two tasks fight over the same person on the same day?

**Tuesday 8, afternoon: P1.** P1 builds the hook runner (T38), on the critical path, while P2 writes the
engine ADR (T40) and the failure semantics (T41), which both need P1's explanations. Either P1's critical
task slows down, or P2's documents are written without the person who knows the engine. A way out:
P1 explains the engine to P2 in 30 minutes at the end of Tuesday morning, while both are in person.

## Phase 2: to the Final (Mon 14 Dec afternoon → Mon 18 Jan)

Coarser on purpose: at most two days per task. Split into half days at the MVP revision, when the
feature selection is frozen.

Every feature worth 2 points or more gets a feature partner, named in
[Which declared features serve our use cases, and what changes at the MVP revision?](https://github.com/Holo-Org/Area/issues/24).
On SYS-RELEASE and SYS-K8S, the partner takes the parts outside the Nix files. Without that, P4's planned
work fills or exceeds the time P4 has in this phase.

| Task | Duration | Predecessors | Chain | Who | Target |
| --- | --- | --- | --- | --- | --- |
| T52 · MVP retrospective; revise the plan and the feature selection (last chance) | 2h | T51 | Delivery | All | Tue 15 Dec |
| T53 · Chart the next wayfinder map: the decisions the Final depends on | 2h | T52 | Delivery | anyone | Tue 15 Dec |
| T54 · Register the OAuth applications of the chosen services | 4h | T06 | Integrations | anyone | Tue 15 Dec |
| T55 · ⏳ OAuth application reviews, where a service requires one | unknown until the research answers | T54 | Integrations | — | from Tue 15 Dec |
| T56 · Log in with an external identity provider (OIDC) | 1d | T23 | Integrations | anyone | Wed 16 Dec |
| T57 · Subscribe to an OAuth2 service; store the delegated tokens | 1d | T22, T54 | Integrations | anyone | Wed 16 Dec |
| T62 · Mobile parity: every listing, toggle and history screen | 2d | T47 | Clients | anyone | Wed 16 Dec |
| T71 · SYS-HEALTH complete: identity providers, hook runner | 4h | T28, T56 | Features | anyone | Wed 16 Dec |
| T72 · SYS-SECRETS complete: history scan, fresh-clone test | 4h | T27 | Features | anyone | Wed 16 Dec |
| T68 · SYS-RELEASE, Nix variant, with the host's two conditions in [case 6](../cases/06-build-and-deployment.md#verdict); the release workflow tags by the [public API](../public-api.md)'s rules, attaches the APK to a GitHub Release, and opens `release/0.N` | 2d | T16, T20 | Nix | P4 | Mon 4 Jan |
| T63 · French translation of the whole main flow, both clients | 1d | T62 | Clients | anyone | Mon 4 Jan |
| T58 · Connectors for services 3 and 4 | 2d | T57, T55 | Integrations | anyone | Tue 5 Jan |
| T59 · Connector for service 5 | 1d | T57, T55 | Integrations | anyone | Mon 4 Jan |
| T60 · Webhooks as a signal for the hooks to poll sooner (a Could) | 1d | T38 | Integrations | P1 | Wed 6 Jan |
| T64 · WCAG AA audit of both clients: fixes and report | 2d | T62 | Clients | anyone | Wed 6 Jan |
| T67 · SEC-GDPR: data inventory, export, deletion, retention | 2d | T22 | Features | anyone | Wed 6 Jan |
| T69 · SYS-K8S, Nix variant, with the worker's two conditions in [case 7](../cases/07-process-split.md#verdict) | 2d | T13, T16 | Nix | P4 | Wed 6 Jan |
| T61 · A meaningful workflow with at least four reactions | 4h | T58 | Integrations | anyone | Mon 11 Jan |
| T65 · ENG-TEMPLATES: export and import on the server, versioned format | 2d | T24 | Features | anyone | Tue 12 Jan |
| T66 · ENG-TEMPLATES: export and import in the web client | 1d | T65 | Features | anyone | Wed 13 Jan |
| T70 · SYS-BACKUP complete: restore demo, tokens in backups | 4h | T45 | Features | anyone | Mon 11 Jan |
| T73 · ENG-ADR complete: three records, statuses, replacements linked | 4h | T40 | Features | anyone | Mon 11 Jan |
| T74 · Docker Compose paths: build from source, run released images; a nightly check, not required, builds both | 1d | T13, T68 | Nix | anyone | Tue 12 Jan |
| T75 · Tests on the important success and failure paths | 1d each | T58, T62, T65 | Delivery | All | Wed 13 Jan |
| T76 · `HOWTOCONTRIBUTE.md`: adding a service, an Action, a REAction, a node; and the rule for a leaked secret: one pasted anywhere but the secret store is rotated first, then deleted, and an organisation-level key goes to P4 the same day | 4h | T58 | Integrations | anyone | Wed 13 Jan |
| T77 · Technical documentation, final | 1d | T61, T65, T67 | Delivery | anyone | Wed 13 Jan |
| T78 · README, final | 4h | T68, T74 | Nix | anyone | Wed 13 Jan |
| T79 · Final planning artefacts: what actually happened | 4h | T75 | Delivery | anyone | Wed 13 Jan |
| T80 · Post-mortem | 4h | T75 | Delivery | All | Wed 13 Jan |
| T81 · Presentation, live demo, fallback recording | 1d | T75, T77 | Delivery | All | Sun 17 Jan |
| T82 · ⏳ End of the project | Sun 17 Jan, 23:42 | everything | — | — | — |
| T83 · ⏳ Defence: Final | Mon 18 Jan, 9:30 | T81, T82 | — | All | — |

Phase 2 holds about 9 to 10 working days per person, counting the 10 holiday hours, and the tasks above
fill most of them. Wednesday 13 January is the most crowded day of the plan. It is the first candidate for
cutting scope at the MVP revision.
