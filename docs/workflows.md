# Workflows and runs

How a workflow is modelled, what starts it, and what happens when something goes wrong. The words are those of the
[glossary](../CONTEXT.md). [ADR-0003](adr/0003-workflow-engine-of-our-own.md) says why it works this way, and
[Persistence and accounts](persistence-and-accounts.md) where it is stored.

## The model

A workflow has one trigger, then reactions performed in order. It may end with one condition, which sends the run
down one of two branches, each with its own reactions. The branches do not join again.

The trigger is an Action of the catalogue and each reaction is a REAction, with the settings its owner chose. The
catalogue lists what each one takes as parameters and what it publishes as keys. The clients build their forms from
it, and the server checks a workflow against it.

Nodes are named along their path: `trigger`, then `node_2` for the first reaction, `node_3` for the next. The
condition has no number, so both branches continue from the reactions before it, and the same name can appear once
in each.

This is a workflow with a condition, as the names read:

```text
trigger    GitHub: review requested on a pull request
condition  requested_reviewer equals "ada"
  if true
    node_2   Todoist: create a task
    node_3   Discord: post a channel message
  otherwise
    (nothing)
```

A workflow holds at most 20 nodes, a condition 1 to 10 comparisons, and a name 100 characters.

## Key paths

A setting can use a value published earlier in the run, by its node and its key: `{{ trigger.pr_title }}`. The server
replaces every key path once. A value that itself contains `{{ … }}` is inserted as it is.

A key path only reaches nodes before it on the same path, so one branch cannot read the other. A destination, such as
the channel of a message, accepts none: the owner chooses it.

A service does not always publish every key. A review requested from a team, for example, has no
`requested_reviewer`. The catalogue marks such a key as possibly missing, which is not the same as empty text. When the
value is missing:

- `{{ trigger.requested_reviewer }}` stops the run at the reaction that uses it;
- `{{ trigger.requested_reviewer? }}` stands for empty text inside a longer one. Alone in a setting, it leaves the
  parameter out. It is accepted on optional parameters only.

## Conditions

A condition holds when all of its comparisons do, or any of them, as its owner chose. Each comparison has one key path
on its left and, for most, a value the owner typed on its right.

Text can be compared with "equals", "contains", "starts with" and "ends with", and with the negation of each. Case is
ignored. "Is present" and "is absent" test whether the value was published.

A missing value never stops a run at a condition. "Is absent" and the negations hold on it, and the other comparisons do
not. So "requested reviewer does not equal ada" is true for a review requested from a team.

## Saving and enabling

Saving checks the structure, the key paths and the limits, and reports every broken rule at once with the setting it is
about. It then asks each service about the settings of its nodes, and refuses one that cannot work, such as a repository
AREA does not watch. A service that does not answer refuses nothing. A draft may be saved with required settings still
empty.

A new workflow is disabled. Enabling one also needs every required setting to be filled in. From then on, its hook
sees what happens after that moment and nothing older. Disabling deletes the hook, so what happened in between is
never caught up on.

## From an occurrence to a run

The hook worker reads each service every 60 seconds, or less often when the service asks. For each new occurrence, one
transaction records the occurrence, the run it starts and the new cursor. The cursor of a poll reaches back a little,
to catch what a service shows late, and an occurrence already known starts nothing.

The worker then executes the runs, four workflows at a time. The runs of one workflow follow each other in the order of
their occurrences.

## How a run ends

- Succeeded: every reaction on its path was performed. A branch without reactions ends this way too.
- Failed: a service did not do what a reaction asked within 30 seconds, or refused it. The reactions after it are not
  performed, and those before it are not undone.
- Stopped: a reaction needs a value that was not published. Running it again would stop the same way.

The history shows the state of each reaction: done, failed, stopped, not reached, or skipped because the condition chose
the other branch. A failure names the reaction, with the setting the service refused when it says so. The full error goes
to the server's log and not to the owner, since it can hold details of the instance. The condition's comparisons are kept
with their results, without the values that were compared.

No run is retried after it failed or stopped.

## When something is interrupted

- The worker dies between two reactions. The run goes on from the next one when the worker is back.
- The worker dies while a service is answering. The reaction is performed again with the same idempotency key, by which
  Todoist and Discord recognise the repeat. Discord remembers it for a few minutes only, so a longer interruption can
  post the message twice.
- The service of a trigger does not answer. The hook waits longer after each failure, up to 15 minutes, and its cursor
  does not move. What happened in the meantime is read later.
- The workflow is saved while a run is unfinished. The run ends as failed, because its occurrence was meant for the
  workflow as it was.
- The workflow is disabled while a run is unfinished. The run goes on to its end.
- The workflow is deleted. Its runs go with it.
