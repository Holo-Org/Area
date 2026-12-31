# ADR-0003: A workflow engine of our own, on the runs table

- Status: Accepted
- Date: 2026-12-31
- Related: [ADR-0002](0002-nix-instead-of-docker-compose.md), and the decisions this record brings together:
  [the hooks' detection model](https://github.com/Holo-Org/Area/issues/13),
  [missing values and empty branches](https://github.com/Holo-Org/Area/issues/14),
  [the comparisons of a condition](https://github.com/Holo-Org/Area/issues/49) and
  [one codebase run as two processes](https://github.com/Holo-Org/Area/issues/57)
- How it works today: [Workflows and runs](../workflows.md)

## Why this decision has a record

The engine is the part of AREA that acts in other people's services with nobody watching. A mistake in it posts
twice, posts a blank, or posts nothing. Its rules also reach every other part: they decide what the builder may
offer, what a connector must promise, and what the history can say. Changing them later would change the
meaning of workflows people have already saved.

## Context

A workflow is a trigger, a list of reactions and at most one condition with two branches. One occurrence in a
service must start it once, including when the server is killed between two reactions. It runs for a few seconds,
with nobody to ask when a value is missing or a service refuses.

The database is PostgreSQL 18, and one hook worker already writes each occurrence in a transaction with the
cursor that moves past it. Whatever runs the workflow has to start from that transaction, or an occurrence could be
recorded without its run.

Titles, names and texts in a run come from outsiders. An issue title may contain `{{ trigger.token }}`, or
anything else that looks like syntax.

## Decision

AREA has its own engine, a Go package that the hook worker calls. It has two parts.

**The queue is the `runs` table.** The transaction that records an occurrence also inserts its run, unfinished.
The worker takes the unfinished runs, a few workflows at a time, and the runs of one workflow in the order of
their occurrences. After each reaction it saves what the reaction published. A restarted worker continues from
there, and gives each connector the same idempotency key as before.

**The engine walks a list, and the owner's settings are data.** It performs the reactions in order, decides the
condition once, and follows one branch. Its rules are these:

- A key path is replaced once, in a single pass. A value that contains `{{ … }}` is text.
- A missing value stops the run at the reaction that needs it. The owner can mark a reference as optional, with
  `{{ trigger.location? }}`, on a parameter that is itself optional.
- A run ends succeeded, failed or stopped. It fails when a service does not do what a reaction asked, and nothing
  after that reaction is performed.
- A condition holds 1 to 10 comparisons, joined by "all" or "any". The left side is one key path and the right side
  is a literal. Text is compared without regard to case.
- In a condition, a missing value does not stop the run: "is absent" and the "does not…" comparisons hold on it, and
  nothing else does.
- One branch may be empty, and a run that takes it succeeds. Two empty branches are refused when the workflow is
  saved.
- A run records the result of each comparison without the values compared.

## Alternatives considered

Each is rejected for this project, at its size and date.

### What runs a workflow

- **Temporal.** It resumes a workflow after a crash and retries for us. It is also a separate server with its own
  database schema ([Temporal Service](https://docs.temporal.io/temporal-service)), to package, back up and
  watch beside ours. Its workflows are written as code, and ours are rows that a user edits, so we would still
  write the interpreter that walks them.
- **DBOS Transact for Go.** A library that checkpoints each step in PostgreSQL, with no extra server
  ([its repository](https://github.com/dbos-inc/dbos-transact-golang)). It is the closest to what we built. It
  keeps its own tables, so what a run did would be written twice, there and in the history we show. What it would
  save us is one save per reaction and one query for the unfinished runs. It is the first to reconsider if runs
  come to need timers, long waits or several workers.
- **River.** A job queue on PostgreSQL that inserts a job in our own transaction
  ([its repository](https://github.com/riverqueue/river)), which is the property we need. A job would then point
  at a run that holds the same state, and the order within one workflow would be ours to keep. It becomes the
  better choice once failed reactions are retried on a schedule.
- **Running the workflow inside the poll.** No queue at all. A slow service would then delay the polling of every
  other hook, and a crash would lose the reactions not performed yet.

### What a workflow can express

- **A graph of nodes.** It allows branches that join and conditions that nest. No use case needs either, and a
  list can be edited with a keyboard and read by a screen reader without a canvas.
- **An expression language in the settings.** It would allow default values and computed text. Someone would have to
  sandbox it, and explain it in the builder.
- **A boolean tree in the condition.** It needs a nested editor, and no use case needs it.

### What happens on a missing value

- **Empty text everywhere.** The simplest rule, and it acts wrongly in silence: a message that reads "Due: ".
- **Skipping the reaction and going on.** The next reaction that uses its result has a missing value in turn, so one
  gap spreads through the run.
- **Stopping the run in a condition too.** A workflow could then never test whether a value is present and compare
  it in the same condition.
- **Refusing strict references to values that may be missing.** An owner could then never ask for "do nothing
  without this value".

### What happens after a failure

- **Going on with the next reactions.** A message could then link to an issue that was never created.

## Consequences

- The engine is ours to maintain, tests included. The parts that such code gets wrong have their own tests: a
  worker killed between two reactions, a workflow saved during a run, two workers started at once.
- Nothing is retried. A run that failed because a service was down for a minute stays failed. This is what users
  will notice first.
- "Once" depends on the service at one point: when the worker dies after a service has acted and before we save
  that it did, the reaction is performed again with the same key. Todoist and Discord both use that key to drop
  the repeat, Discord only for a few minutes. A connector for a service with no such key can act twice.
- One worker runs at a time. A lock in the database enforces it, and a second one exits. Running several would need
  another way to keep the order within a workflow.
- A condition cannot be followed by common reactions. The owner repeats them in both branches.
- Saving a workflow while one of its runs is unfinished ends that run as failed, since its occurrence was meant
  for the workflow as it was.
