# Project management: method and tools

- Status: Decided
- Date: 2026-11-30

## Method: Kanban with work-in-progress limits

The team works three days a week: Monday to Wednesday, 9:00 to 17:00. Monday and Tuesday are in person,
and the rest can be remote. Fixed-length sprints fit this rhythm badly, and the work arrives in uneven
pieces: decisions, spikes, features, documents. So we pull work through a board, with limits that force us
to finish before we start.

| Limit | Value | Why |
| --- | --- | --- |
| Issues *In Progress* | **2 per person** | One main task, plus one to switch to when the first is blocked or waiting |
| Pull requests *In Review* | **3 for the team** | Reviews happen before anyone opens a fourth |

**Exception to the limits:** a critical or high Dependabot alert that has a fix is started the day it is
known, by whoever is free, outside the limit of 2 issues per person. Its pull request is reviewed the day it
opens, outside the limit of 3 in review. Every other alert waits for the Monday planning
([amendment to #71](https://github.com/Holo-Org/Area/issues/71#issuecomment-7496948543)).

**Service level expectation:** 85% of issues close within 2 working days of reaching *In Progress*. This is
a best guess for half-day tasks; once the board has history, it becomes the 85th percentile of cycle time.

**Rhythm:**

- **Monday, in person:** planning. Pull the next tasks from the board, check the target dates against the
  next defence, cut scope when a date is at risk.
- **Tuesday, in person:** a short review of what moved and what is blocked.
- **Every day:** each person plans **one day at a time**, which is why tasks are sized to half a day.

**When a decision is missing,** nobody guesses. It becomes a ticket on the
[wayfinder map](https://github.com/Holo-Org/Area/issues/6), and the task that needs it is marked as blocked
by that ticket, so it shows as stalled instead of quietly built on an assumption.

## Tools

Everything is tracked on GitHub, with the conventions shared across the organisation in
[`Holo-Org/.github`](https://github.com/Holo-Org/.github), which CI checks on every pull request.

| Need | Tool |
| --- | --- |
| Reports (bugs, questions, gaps) | GitHub issues typed `Bug`, `Improvement`, `Build`, `Documentation`, `Question` |
| Planned work | `Agile` issues: Epic, Story, Feature, Task, with priority, effort and a target date |
| Deadlines | Milestones `Defence: …`, whose dates cannot move |
| Open decisions | `Question` issues with the `Wayfinder` field: map, research, grilling, prototype, task |
| Blocking | Native issue dependencies, nothing else |
| The board | One GitHub project, with a status computed from the issue, never moved by hand |
| Merging | A `/merge` comment squash-merges a pull request that closes exactly one issue |
| Conventions | Branch, commit and pull request formats, linted in CI |
| Build, run, deploy | Nix ([ADR-0002](../adr/0002-nix-instead-of-docker-compose.md)), with a Docker Compose path |
| Team chat | Discord. A secret pasted anywhere but the secret store is rotated first, then deleted; an organisation-level key goes to P4 the same day |
| Version control | Git, hosted on GitHub; Jujutsu works on top of it for whoever prefers it |
| Checks | jj-vet: one `jj-vet.toml` declares every check, run before each push and in CI, one required status per check |
| Versioning | Semantic Versioning over the [public API](../public-api.md), bumped by one `release:` label per pull request. 0.y.z until the Final, then 1.0.0; a `release/0.N` branch per minor version; a GitHub Release with the APK for every tag |
| Coding agents | Allowed, each on a member's own subscription and under that member's responsibility. An agent may open a pull request for an `acting: agent` ticket; it never merges, answers a decision ticket or holds a secret |

The planning model, the fields and the statuses are described in the organisation's
[planning guide](https://github.com/Holo-Org/.github/blob/main/docs/planning.md).
