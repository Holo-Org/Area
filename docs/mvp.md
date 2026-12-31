# Milestone 2: MVP

What the subject asks us to deliver four weeks after the start, and where each piece is. The MVP is
defended on Tuesday 15 December 2026, at 9:00. A row that links to an issue is work the issue still tracks;
the others are written on `main`.

## What the subject asks us to deliver

| The subject asks for | Where it is |
| --- | --- |
| A reproducibly deployable product | [A deployable and operable product](https://github.com/Holo-Org/Area/issues/92), with [Every toolchain and every check from the flake](https://github.com/Holo-Org/Area/issues/99) and [The whole product boots from a clean checkout](https://github.com/Holo-Org/Area/issues/106). The choice of Nix is in [ADR-0002](adr/0002-nix-instead-of-docker-compose.md) and [case 6](cases/06-build-and-deployment.md) |
| A workflow running end to end, with a trigger, at least two reactions and one condition | [The MVP workflow, end to end](https://github.com/Holo-Org/Area/issues/91): [the catalogue](https://github.com/Holo-Org/Area/issues/102), [saving and enabling workflows](https://github.com/Holo-Org/Area/issues/103), [running them](https://github.com/Holo-Org/Area/issues/104) and [building one in the web client](https://github.com/Holo-Org/Area/issues/105) |
| A first technical documentation of the core architecture | [Persistence and accounts](persistence-and-accounts.md) and [Workflows and runs](workflows.md), with [ADR-0001](adr/0001-graphql-instead-of-openapi.md) on the contract, [ADR-0002](adr/0002-nix-instead-of-docker-compose.md) on Nix, [ADR-0003](adr/0003-workflow-engine-of-our-own.md) on the workflow engine, the [glossary](../CONTEXT.md) and the [public API](public-api.md) |
| An updated plan and a written analysis of meaningful changes | The plan is [Phase 1 and Phase 2 of the task breakdown](plan/task-breakdown.md), and [What changed since the Plan](plan/changes-since-the-plan.md) is the analysis. The decisions, with their evidence and cost, are in [the cases](cases/README.md), [what writing them found wrong elsewhere](cases/cross-check.md) and [the decision index](decisions.md) |
| Observable progress on at least one third of the selected catalogue points | The selection is [15 points](plan/features.md), so five. [The feature leads and partners](https://github.com/Holo-Org/Area/issues/24) answer for them |
| Optionally, an updated selection of additional requirements | [Features](plan/features.md): it can be revised once, at the MVP, then it is frozen |

## What the subject expects

| The subject expects | Where it is |
| --- | --- |
| Tests cover important behaviours | [What does the test strategy cover, and which checks gate a contribution?](https://github.com/Holo-Org/Area/issues/26) settled it. The three kinds of test (unit, store and functional) are defined in the [glossary](../CONTEXT.md) |
| Automations run the linter, the tests and the build on every contribution, and a failure is visible on it | [Every toolchain and every check from the flake](https://github.com/Holo-Org/Area/issues/99), and [case 16](cases/16-checks.md) |
| The OpenAPI description is served and covers the MVP's endpoints | The contract is the committed GraphQL schema, not OpenAPI, decided in [#20](https://github.com/Holo-Org/Area/issues/20). See [ADR-0001](adr/0001-graphql-instead-of-openapi.md) and [A committed GraphQL contract between server and clients](https://github.com/Holo-Org/Area/issues/96) |
| Every member explains their own contribution | [Architectural questions](plan/architectural-questions.md), one per member, and the repository history |
| Plan changes are explained by the evidence that caused them and their cost | [The cases](cases/README.md): each says what it keeps, on which conditions, and what switching would cost |
| Meaningful progress on several additional features | [Features](plan/features.md) |

The documentation the subject asks for at every milestone is partly written: [the README](../README.md)
starts from what exists, and [HOWTOCONTRIBUTE.md](../HOWTOCONTRIBUTE.md) says where this repository departs
from the organisation's rules. The commands to build and run the product come with
[README: build and run with Nix](https://github.com/Holo-Org/Area/issues/156).
