# Cross-check: what the cases found wrong elsewhere

- Date: 2026-12-07
- Scope: the documents and tickets the eighteen cases rest on

Writing the cases meant reading every record they cite against the decisions made since. This file lists
each inconsistency found, and where it was fixed. A fix is one commit on the bookmark that holds the
document. What a member must decide, and what sits in a ticket nobody here may edit, stays open below.

The conditions each case sets on its own decision are in that case's verdict, not here.

## Fixed

| # | Where | What was wrong | Fix |
| --- | --- | --- | --- |
| 1 | `docs/plan/criteria.md`, process split | Its security scenario said only the worker holds the delegated credentials; [#29](https://github.com/Holo-Org/Area/issues/29) gives their key to every server instance and to the worker | `docs/documentation/stack-criteria`: "drop the process split's claim to isolate the credentials" |
| 2 | `docs/plan/criteria.md`, web client | Its decisive criterion assumed a canvas, while the builder's form is still open in [#15](https://github.com/Holo-Org/Area/issues/15) | Same bookmark: "judge the web client on the builder's form, not on a canvas" |
| 3 | `docs/plan/selection-backend.md` | Still read "framework to be decided" (T04), and said gqlgen turns a schema mismatch into a compile error; regeneration writes stubs that compile ([#26](https://github.com/Holo-Org/Area/issues/26)) | Same bookmark: "record the backend framework decision in its selection" |
| 4 | `docs/plan/architectural-questions.md` | P2, P3 and P4 listed as open tickets that have closed; the hooks prototype was "to be committed" | Same bookmark: "bring the architectural questions up to their decisions" |
| 5 | ADR-0001 | Status Proposed after [#20](https://github.com/Holo-Org/Area/issues/20); links to the deleted `CRITERIA.md`; the framework "follows the weighted matrix"; a mismatch test and a routes list other than [#26](https://github.com/Holo-Org/Area/issues/26)'s; "executions" for runs | Same bookmark: "accept ADR-0001 and align it with the decisions since" |
| 6 | ADR-0002 | Status Proposed; `CRITERIA.md` links; said CI starts the Compose path, which [#26](https://github.com/Holo-Org/Area/issues/26)'s gate does not | Same bookmark: "accept ADR-0002 and align it with the decisions since" |
| 7 | `docs/plan/selection-frontend.md` | Dead `CRITERIA.md` link; the mobile record cited on a branch since merged; its CORS answer superseded by [#17](https://github.com/Holo-Org/Area/issues/17); spike times given as if they measured members | Same bookmark: "point the front-end selection at its cases and live records" |
| 8 | `Bootstrap/docs/backend/GraphQL.research.md` | Apollo Kotlin for Android, GraphiQL "in development", gqlgen "compile errors" | Same bookmark: a box at the top lists the three; the dated text stays |
| 9 | `docs/decisions.md` | "still reads framework to be decided until T04"; "every stack case scores", with a dead `CRITERIA.md` link | `docs/documentation/decision-index` ([#73](https://github.com/Holo-Org/Area/pull/73)): "link the decided backend selection and criteria from the index" |
| 10 | `prototype/release-rollback` | "Not covered: a refused unsigned path" | New `prototype/signed-closures`, stacked on it |
| 11 | ADR-0002, deployment | Said the host has local builds disabled and trusts the team's cache, without saying that `preferLocalBuild` derivations still build locally ([#19](https://github.com/Holo-Org/Area/issues/19)), that NixOS adds `cache.nixos.org` and its key unless the module forces both lists, or that a trusted user of the Nix daemon can add keys and copy unsigned paths in (case 6) | `docs/documentation/stack-criteria`: "say what the host needs to trust only the team cache" |
| 12 | ADR-0002, the Compose alternative | Weighed pinning only: Compose checks no image signature, and Docker Content Trust's Notary service shuts down on 8 December 2026 (case 6) | Same bookmark: "record that Docker Compose checks no image signature" |
| 13 | `docs/plan/selection-frontend.md` | The Solid spike describes Solid 1; Solid 2.0 came out on 17 November 2026, and part of its ecosystem now needs it (case 2) | Same bookmark: "date the Solid spike before Solid 2.0" |
| 14 | `docs/plan/criteria.md`, the verdict | The rule said a decision falls when an alternative is better on a decisive criterion and switching fits, without saying what happens when that alternative is worse on another, or what "fits" means. Cases 1, 16 and 18 hit this | `docs/documentation/stack-criteria`: "bound what switching may cost and say who settles a split" |
| 15 | `docs/plan/criteria.md`, case 1's scenario | "A query nested too deep is rejected by the cost limit": `prototype/graphql-cost` shows the limit refuses nested lists and answers a chain of 998 single objects that only the parser's own nesting limit stops | Same bookmark: "test the contract case on nested lists, not on depth" |
| 16 | `docs/plan/criteria.md`, case 4's first criterion | "A mismatch … fails the build": under [#26](https://github.com/Holo-Org/Area/issues/26) it fails the regeneration check on every pull request, since gqlgen's stubs compile | Same bookmark: "enforce the contract by a required check, not by the build" |
| 17 | [#75](https://github.com/Holo-Org/Area/issues/75) and ADR-0001 | The decided limits let through a 1 KB query that holds the server for 14 to 26 seconds, a 15 KB one that takes a second and 287 MiB, and introspection, which both keep on in production and which costs 0 (case 1) | Same bookmark: "bound fragments and introspection before the cost is computed", measured in `prototype/graphql-cost`, scenario 9 |
| 24 | `Holo-Org/.github`, `docs/labels.md` | Says the release workflow "takes the largest" label where several apply; the lint refuses two. No release label has been used and no release workflow exists (case 15) | [Holo-Org/.github#45](https://github.com/Holo-Org/.github/pull/45) |
| 25 | `method-and-tools.md`, merging | "A pull request that closes exactly one issue": nothing checks it (case 17) | [Holo-Org/.github#43](https://github.com/Holo-Org/.github/pull/43): the lint and `/merge` refuse a second issue |
| 22 | [#71](https://github.com/Holo-Org/Area/issues/71) and `method-and-tools.md` | Security alerts wait for the Monday planning, and the WIP limits state no exception, so a security fix cannot start the day it is known without breaking a rule (case 9) | #71 amended; `docs/documentation/stack-criteria`: "let a fixable critical alert start outside the WIP limit", by P1 |
| 23 | `docs/plan/method-and-tools.md`, its tool table | No row for team chat (case 14), version control (case 13), the checks (case 16) or versioning (case 15) | Same bookmark: "add rows for chat, version control, checks, versioning and agents" |
| 26 | ADR-0002, the Compose path | No check starts it until T74 (Tue 12 Jan), so it can break unnoticed before then | `docs/documentation/stack-criteria`: "check the Compose path nightly from T74, and accept the gap before" |

## Open, for a member to decide

| # | Where | What is wrong | Who |
| --- | --- | --- | --- |
| 18 | [#51](https://github.com/Holo-Org/Area/issues/51), the note from #50 | Says tRPC leaves "no schema file" and gRPC needs a proxy or Connect; tRPC now generates OpenAPI (in alpha), and Connect needs no proxy. Case 1 corrects both | P3 |
| 19 | [#29](https://github.com/Holo-Org/Area/issues/29), its open point | "Whether `x/oauth2` hands back a rotated refresh token was not checked in its source": it does, and nothing in the plan saves it (case 4) | T57's owner |
| 20 | [#18](https://github.com/Holo-Org/Area/issues/18), closed | "None documents support for [Capacitor 9] yet": the chosen plugin released 9.0.0 on 1 December (case 3) | P2 |
| 21 | [#16](https://github.com/Holo-Org/Area/issues/16), closed | Gives 8.3.5 to 8.4.2 as the range of the critical GHSA-rvm3-566m-v7fv; the advisory also lists 8.0.0 to 8.3.4 with no patched version, and 8.5.0. The 8.6.3 in use is outside every range (case 3) | P2 |
| 27 | T03 | Half done: the hooks prototype is committed, the web matrix's scored sheets are not. The web case argues without them | P2 |
| 28 | The Bootstrap's kanban exercise | It asked for `planning/board-before.md`, `board-after.md` and `board-project.md`, justifying the WIP limits; none was committed (case 9) | P1 |

Items 18 to 21 sit in tickets: a correcting comment there is the fix, posted by their lead. Each item is a
task in Phase 0 of the [task breakdown](../plan/task-breakdown.md#phase-0-what-is-left-outside-the-implementation).
