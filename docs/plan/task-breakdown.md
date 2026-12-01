# Task breakdown

- Status: Plan milestone. It is turned into `Agile` issues after the defence (task T10), and revised at
  every Monday planning and at the MVP.
- Date: 2026-11-30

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
  a few a week, P4 some Saturdays and evenings) but are **not planned in**: they are the buffer.
- Monday and Tuesday are in person; meetings land on those days when possible.
- Half a day is 4 hours. Each person plans one day at a time.
- The backend framework is chosen on Tue 1 Dec, before the defence. The tasks below do not depend on which
  one wins.
- The MVP workflow uses services that need no long OAuth review. Which ones is decided by
  [the services ticket](https://github.com/Holo-Org/Area/issues/12).
- Durations are estimates, not measurements. Compare them with what actually happened at each Monday
  planning.

## Reading the tables

- **Predecessors** are the tasks that must be **finished** before a task starts, or the wayfinder ticket
  whose **decision** it waits on (linked by name).
- Rows marked ⏳ are fixed events or waits. Nobody works on them, but time passes.
- **Bold rows** are on the critical path.

## Phase 0: the Plan defence (Tue 1 Dec, morning)

| Task | Duration | Predecessors | Who | When |
| --- | --- | --- | --- | --- |
| **T01 · Read the plan documents; each owner corrects their own part** | **1h** | **—** | **All** | **Tue 1, 9:00** |
| **T02 · Score the backend matrix and choose the framework** ([backend framework](https://github.com/Holo-Org/Area/issues/7)) | **45min** | **T01** | **All** | **Tue 1, 10:00** |
| T04 · Write the decision into `selection-backend.md` and set ADR-0001's status | 15min | T02 | P3 | Tue 1, 10:45 |
| **T05 · ⏳ Defence: Plan** | **11:00** | **T01, T04** | All | Tue 1, 11:00 |

## Phase 1: to the MVP (Tue 1 Dec afternoon → Mon 14 Dec, 14:00)

| Task | Duration | Predecessors | Who | When |
| --- | --- | --- | --- | --- |
| T03 · Commit the evidence still outside the repository: the hooks prototype (P1), the web matrix scores (P2) | 30min | — | P1, P2 | Tue 1, 13:00 |
| T06 · Choose the services and the MVP workflow ([services](https://github.com/Holo-Org/Area/issues/12)) | 1h30 | T05, [OAuth services research](https://github.com/Holo-Org/Area/issues/11) | All | Tue 1, 13:30 |
| T07 · Flake skeleton: a dev shell with every toolchain | 2h | T02 | P4 | Tue 1 PM |
| **T08 · Server skeleton: GraphQL endpoint and GraphiQL** | **2h** | **T02** | **P1** | **Tue 1 PM** |
| T09 · Web skeleton: Vue, router, `vue-i18n` with English and French | 2h | T05 | P2 | Tue 1 PM |
| T10 · Create the `Agile` issues from this breakdown; set the WIP limits on the board | 4h | T05 | P4 | Wed 2 AM |
| **T11 · Commit `schema.graphql` and the schema-versus-code test** | **2h** | **T08** | **P1** | **Wed 2 AM** |
| T12 · Port the hooks store to PostgreSQL, rerun experiment C ([PostgreSQL prototype](https://github.com/Holo-Org/Area/issues/8)) | 2h | T03 | P1 | Wed 2 AM |
| T13 · Server package in the flake, `nix run` starts it | 4h | T07, T08 | P3 | Wed 2 AM |
| T14 · Capacitor wrap of the web app, server-address setting with its cleartext warning | 4h | T09 | P2 | Wed 2 AM |
| T15 · Grilling: [keep PostgreSQL?](https://github.com/Holo-Org/Area/issues/9) and [hybrid detection?](https://github.com/Holo-Org/Area/issues/13) | 1h | T12 | P1, P4 | Wed 2 PM |
| T16 · Grilling: [SYS-RELEASE variant](https://github.com/Holo-Org/Area/issues/19), then send the [request to the teaching staff](https://github.com/Holo-Org/Area/issues/20) | 1h30 | — | P4 | Wed 2 PM |
| T17 · Grilling: [APK network strategy](https://github.com/Holo-Org/Area/issues/17) | 1h | — | P2, P4 | Wed 2 PM |
| T18 · Web: generated GraphQL client and its `apiFetch` adapter; done when a query with a Bearer token reaches a plain-HTTP server from the emulator | 2h | T09, T11, T17 | P2 | Wed 2 PM |
| **T19 · Data model v1: users, identities, subscriptions, workflows, nodes, executions, hook state** | **3h** | **T11, T15** | **P1** | **Wed 2 PM** |
| T20 · CI: the flake's checks (lint, tests, build, schema test) on every pull request | 4h | T07, T11 | P3 | Wed 2 PM |
| T21 · Grilling: [data-access layer](https://github.com/Holo-Org/Area/issues/10) and [missing values, empty branches](https://github.com/Holo-Org/Area/issues/14) | 1h | T02, T15 | P1, P4 | Mon 7, 9:00 |
| T22 · PostgreSQL in the flake, migrations | 3h | T07, T21 | P4 | Mon 7 AM |
| T23 · Local accounts: register, confirm, log in | 3h | T19, T21 | P1 | Mon 7 AM |
| T26 · Android APK built by Nix ([APK prototype](https://github.com/Holo-Org/Area/issues/16)) | 4h | T07, T14 | P3 | Mon 7 AM |
| T29 · Web: layout, navigation, accessible form components | 4h | T09 | P2 | Mon 7 AM |
| **T24 · Workflow model and save-time validation (structure, key paths)** | **4h** | **T19, T21** | **P1** | **Mon 7 PM** |
| T25 · Connector: the MVP trigger service | 4h | T06, T19 | P4 | Mon 7 PM |
| T27 · SYS-SECRETS: `.env.example`, secret scanning in CI | 2h | T20 | P3 | Mon 7 PM |
| T28 · SYS-HEALTH: `/health` per dependency, answers within 1 s | 2h | T13, T22 | P3 | Mon 7 PM |
| T30 · Web: register and log-in screens | 4h | T18, T23, T29 | P2 | Mon 7 PM |
| T31 · Connector: the two MVP reaction services | 4h | T06, T19 | P4 | Tue 8 AM |
| **T32 · Engine: walk the nodes, branch on the condition, substitute key paths** | **4h** | **T24** | **P1** | **Tue 8 AM** |
| T33 · Builder form ([builder prototype](https://github.com/Holo-Org/Area/issues/15)) | 2h | T06 | P3 | Tue 8 AM |
| **T34 · Web: workflow queries, mutations and store** | **2h** | **T18, T24** | **P3** | **Tue 8 AM** |
| T35 · Technical documentation v1, part 1: persistence model, accounts | 4h | T19, T23 | P2 | Tue 8 AM |
| T36 · Service discovery: the catalogue query | 2h | T25, T31 | P4 | Tue 8 PM |
| T37 · Execution records and their query | 2h | T32 | P4 | Tue 8 PM |
| **T38 · Hook runner: persisted polling cursor and deduplication key** | **4h** | **T32, T25** | **P1** | **Tue 8 PM** |
| **T39 · Builder v1: a trigger and reactions from the catalogue** | **4h** | **T33, T34** | **P3** | **Tue 8 PM** |
| T40 · ENG-ADR: ADR-0003 on the workflow engine, with P1 | 2h | T32 | P2 | Tue 8 PM |
| T41 · Technical documentation v1, part 2: workflow model, failure semantics | 2h | T24, T32 | P2 | Tue 8 PM |
| **T42 · End-to-end test through the API: trigger, condition, two reactions** | **2h** | **T38, T31** | **P1** | **Wed 9 AM** |
| **T43 · Builder v2: the condition, several reactions, key-path mapping** | **4h** | **T39, T24, T36** | **P3** | **Wed 9 AM** |
| T44 · Web: workflow list, enable and disable, run history | 4h | T30, T37 | P2 | Wed 9 AM |
| T45 · SYS-BACKUP: scheduled timestamped dumps, one-command restore | 4h | T22 | P4 | Wed 9 AM |
| **T46 · The MVP workflow, end to end, built in the web builder** | **2h** | **T42, T43** | **P1, P3** | **Wed 9 PM** |
| T47 · Mobile: log in, list and toggle workflows in the APK | 4h | T26, T30, T44 | P2 | Wed 9 PM |
| T48 · README: build and run with Nix, endpoints and artefacts | 2h | T13, T22, T26 | P4 | Wed 9 PM |
| T49 · Updated plan and a written analysis of what changed | 2h | T42 | P4 | Wed 9 PM |
| **T50 · Rehearsal and a fallback recording of the demo** | **2h** | **T46**, T27, T28, T35, T40, T41, T45, T47, T48, T49 | **All** | **Mon 14, 9:00** |
| **T51 · ⏳ Defence: MVP** | **14:00** | **T50** | All | Mon 14, 14:00 |

The MVP must show progress on at least 5 of the 15 declared feature points. T40 (ENG-ADR, 1), T27
(SYS-SECRETS, 1), T28 (SYS-HEALTH, 1) and T45 (SYS-BACKUP, 2) give exactly 5.

## Critical path

Counted in working hours, from the first task to the MVP:

**T01 → T02 → T08 → T11 → T19 → T24 → T32 → T38 → T42 → T46 → T50 → T51**, about 27 working hours.

A second chain is just as long: **T24 → T34 → T39 → T43 → T46**. The builder reaches T46 at the same time
as the engine's end-to-end test. Either one slipping moves the MVP demo.

Two things stand out:

- **P1 carries the engine chain alone** from Wednesday 2 to Wednesday 9. It is the longest chain, and it is
  one person.
- **Wednesday 9 has no slack.** T46 needs both chains finished that morning, and the only time left after
  it is Monday 14's morning, before a 14:00 defence.

## Questions

### Which task can slip by two days without moving the MVP?

**T10 · Create the `Agile` issues.** Nothing in the MVP waits on it, so it can move from Wednesday 2 to
Monday 7 without changing any other date. The board is simply less useful for those days. T16 (the
SYS-RELEASE grilling and the request to the teaching staff) also has days of slack, since no MVP task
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

| Task | Duration | Predecessors | Who | When |
| --- | --- | --- | --- | --- |
| T52 · MVP retrospective; revise the plan and the feature selection (last chance) | 2h | T51 | All | Tue 15 Dec |
| T53 · Chart the next wayfinder map: the decisions the Final depends on | 2h | T52 | P4 | Tue 15 Dec |
| T54 · Register the OAuth applications of the chosen services | 4h | T06 | P4 | Tue 15 Dec |
| T55 · ⏳ OAuth application reviews, where a service requires one | unknown until the research answers | T54 | — | from Tue 15 Dec |
| T56 · Log in with an external identity provider (OIDC) | 1d | T23 | P4 | Wed 16 Dec |
| T57 · Subscribe to an OAuth2 service; store the delegated tokens | 1d | T22, T54 | P1 | Tue 15 → Wed 16 Dec |
| T62 · Mobile parity: every listing, toggle and history screen | 2d | T47 | P2 | Tue 15 → Wed 16 Dec |
| T71 · SYS-HEALTH complete: identity providers, hook runner | 4h | T28, T56 | P3 | Tue 15 Dec |
| T72 · SYS-SECRETS complete: history scan, fresh-clone test | 4h | T27 | P3 | Wed 16 Dec |
| T68 · SYS-RELEASE, Nix variant | 2d | T16, T20 | P4 | Holidays → Mon 4 Jan |
| T63 · French translation of the whole main flow, both clients | 1d | T62 | P2 | Holidays → Mon 4 Jan |
| T58 · Connectors for services 3 and 4 | 2d | T57, T55 | P1 | Mon 4 → Tue 5 Jan |
| T59 · Connector for service 5 | 1d | T57, T55 | P3 | Mon 4 Jan |
| T60 · Webhooks as an accelerator for the hooks | 1d | T38 | P1 | Wed 6 Jan |
| T64 · WCAG AA audit of both clients: fixes and report | 2d | T62 | P3 | Tue 5 → Wed 6 Jan |
| T67 · SEC-GDPR: data inventory, export, deletion, retention | 2d | T22 | P2 | Tue 5 → Wed 6 Jan |
| T69 · SYS-K8S, Nix variant | 2d | T13, T16 | P4 | Tue 5 → Wed 6 Jan |
| T61 · A meaningful workflow with at least four reactions | 4h | T58 | P1 | Mon 11 Jan |
| T65 · ENG-TEMPLATES: export and import on the server, versioned format | 2d | T24 | P1 | Mon 11 → Tue 12 Jan |
| T66 · ENG-TEMPLATES: export and import in the web client | 1d | T65 | P3 | Wed 13 Jan |
| T70 · SYS-BACKUP complete: restore demo, tokens in backups | 4h | T45 | P4 | Mon 11 Jan |
| T73 · ENG-ADR complete: three records, statuses, replacements linked | 4h | T40 | P2 | Mon 11 Jan |
| T74 · Docker Compose paths: build from source, run released images | 1d | T13, T68 | P3 | Tue 12 Jan |
| T75 · Tests on the important success and failure paths | 1d each | T58, T62, T65 | All | Mon 11 → Wed 13 Jan |
| T76 · `HOWTOCONTRIBUTE.md`: adding a service, an Action, a REAction, a node | 4h | T58 | P1 | Wed 13 Jan |
| T77 · Technical documentation, final | 1d | T61, T65, T67 | P2 | Tue 12 → Wed 13 Jan |
| T78 · README, final | 4h | T68, T74 | P4 | Wed 13 Jan |
| T79 · Final planning artefacts: what actually happened | 4h | T75 | P4 | Wed 13 Jan |
| T80 · Post-mortem | 4h | T75 | All | Wed 13 Jan |
| T81 · Presentation, live demo, fallback recording | 1d | T75, T77 | All | Wed 13 Jan → weekend |
| T82 · ⏳ End of the project | Sun 17 Jan, 23:42 | everything | — | — |
| T83 · ⏳ Defence: Final | Mon 18 Jan, 9:30 | T81, T82 | All | — |

Phase 2 holds about 9 to 10 working days per person, counting the 10 holiday hours, and the tasks above
fill most of them. Wednesday 13 January is the most crowded day of the plan. It is the first candidate for
cutting scope at the MVP revision.
