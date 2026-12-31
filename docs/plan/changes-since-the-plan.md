# What changed since the Plan

- Date: 2026-12-31
- Compares the [first task breakdown](https://github.com/Holo-Org/Area/blob/c3f7b5f962aa/docs/plan/task-breakdown.md),
  of 30 November 2026, with what the tracker shows. The [current one](task-breakdown.md) is what remains to do.

The MVP kept its scope and missed its date. On the morning of its defence, Tuesday 15 December, 22 of the 42 building
and documentation tasks of Phase 1 were done. The other 20 came after it, among them the engine that runs a workflow
and the end-to-end demonstration.

## The first code came eight days late

The Plan started the server, the web client and the flake on the afternoon of 1 December. The first pull request with
code of the product, [Area#161](https://github.com/Holo-Org/Area/pull/161), was opened on 9 December.

The week between went to decisions. The Plan had placed six of them in it, in four sessions of about an hour. The
tracker closed 56 questions in that week, and the ones on the stack, the methods and the tools were also argued in
[cases](../cases/README.md).

What it cost: the first task of the critical path (T08) moved from 1 to 9 December. The breakdown of 8 December
compressed what was left into 39 working hours, weekend included, with 7 to spare.

What it gave: every decision has its reasons written down, and [one page](../decisions.md) that leads to them.

## Work waited for review

11 pull requests were opened between 8 and 13 December. Seven of them got their first review on 14 December, after
two to five days. Nothing was merged from 11 to 13 December, and 39 of the 51 pull requests merged since the Plan defence
were merged on the 14th.

One of the seven was on the critical path: the schema and its mismatch test (T11,
[Area#162](https://github.com/Holo-Org/Area/pull/162)), opened on 9 December and merged on the 14th at 10:46. The data
model (T19), which waited on it, was opened 13 minutes later. The plan gave that task 2 hours.

What it cost: more than four days on the critical path, which is more than the 7 hours of margin. The engine (T32), the
run records (T37) and the end-to-end test (T42) come after the data model on that path, and missed the defence.

The work-in-progress limits, which would have shown the pile of pull requests waiting, were the part of T10 that was
never finished.

## The Plan had missed some work

Five tasks were added on 8 December, when the breakdown became issues:

- T90, the contract of the catalogue, which the server, the connectors and the builder all needed before they could be
  written apart;
- T91 and T92, saving and enabling workflows on the server. The Plan had the model and the web screens, and nothing
  between them;
- T93, serving the web client from the server's origin;
- T94, the NixOS module and its virtual machine.

T91 and T92 sat between two tasks of the critical path without being on it.

## Two tasks were done against a stand-in

The builder's second version (T43) and the workflow list (T44) were finished on 14 December on data kept in the browser,
with simulated runs, because the server could not run a workflow yet. That let the web client move without the server.

What it cost: joining the two was work of its own, in T34, T39 and T46. It also found a fault the stand-in had hidden:
the list asked for 100 whole workflows at once, which the server's cost limit refuses.

## Who does what

The Plan named one member for each task. Since 6 December, anyone takes any task, except those behind the decision each
member defends and those in the Nix files
([How do we count each member's share of the work?](https://github.com/Holo-Org/Area/issues/25)). The first plan had put
the whole engine chain on one person. Three members wrote it.

## Scope

- Webhooks (T60) went from something the Final must have to something it could have. The prototype showed that polling
  loses nothing, and that a webhook can only make it faster
  ([Do we adopt the hooks prototype's hybrid detection model?](https://github.com/Holo-Org/Area/issues/13)).
- The MVP's workflow uses GitHub, Discord and Todoist, with personal tokens where delegated ones will be. What this
  exposes is in [Persistence and accounts](../persistence-and-accounts.md#the-tokens-of-the-services).
- The [additional features](features.md) are the same 15 points. The MVP was to show progress on four of them, worth 5
  points (T27, T28, T40 and T45). All four tasks were finished after its defence.

## What this says about Phase 2

- Phase 2 gave nine tasks a target of 15 or 16 December. None is on the board yet. The first of them, T52, is the one
  that sets new targets.
- Its durations are still guesses. The tracker records when a task was closed, not the hours it took, so Phase 1 gives
  nothing to correct them with.
- A plan that counts working hours should also count the wait for a review. In the sprint, that wait was longer than
  most tasks.
