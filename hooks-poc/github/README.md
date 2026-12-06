# Prototype: the hooks model against real GitHub

**Throwaway.** It answers one question for
[Do we adopt the hooks prototype's hybrid detection model?](https://github.com/Holo-Org/Area/issues/13),
and none of it is the hook runner (T38).

The Python prototype one folder up ran against a simulated service whose cursor was perfect: dense integer
ids, given in commit order, read oldest first, with an exact `id > after` filter, no throttling and no
expiry. Its guarantees that come from the database (the unique key, the cursor in the same transaction) hold
on PostgreSQL. Its claim that polling with a persisted cursor never misses anything had only been shown
against that ideal service. This prototype checks the claim on GitHub, with the MVP's own Action.

## Run

```sh
nix-shell --run ./run.sh            # about 15 min; writes RESULTS_GITHUB.md
nix-shell --run './run.sh controls' # the store's race and crash controls only, no GitHub
```

It uses the token of `gh auth token`, passed in the environment and never written. It starts an ephemeral
PostgreSQL 18 in a temporary directory and removes it afterwards.

It requests reviews from the `gh` user on the pull requests of `Holo-Org/playground` that
`playground-seed.yml` opened. They are authored by `github-actions[bot]`, so that the person running the
probes can be requested: GitHub refuses a review request from a pull request's own author. That person gets
one notification for each request.

## What it contains

| File | Role |
| --- | --- |
| `store.go` | The Store in Go: a unique `(hook, occurrence)` key, and the cursor and the execution written in the occurrence's transaction. |
| `hook.go` | The `Action` interface each connector implements, and `PollOnce`, one turn of a hook. The cursor is an opaque string only the Action reads. |
| `github.go` | A bare REST client and the "review requested" Action: the repository's issue events, newest first, with the first page's ETag in the cursor. |
| `probes.go` | The four probes against GitHub. |
| `controls.go` | The race and crash controls of the Python PostgreSQL rerun, ported to the Go store. |
| `playground-seed.yml` | The workflow that opened the pull requests on `Holo-Org/playground`. |

## The probes

1. **Which endpoint, and what an occurrence is.** `GET /repos/{owner}/{repo}/issues/events` carries a
   `review_requested` event with `requested_reviewer` and `review_requester`. The repository Events API
   does not: its `PullRequestEvent` has no review request action. The probe also checks what a second
   request of the same review makes.
2. **Visibility and order.** Bursts of concurrent requests while an observer reads the first page every
   second. Two hooks run side by side: one with a strict cursor (`id` above the last one read, what the
   simulated service allowed) and one that rereads a two-minute overlap before its cursor and lets the
   occurrence key absorb what it has already seen.
3. **Experiment C on GitHub.** The overlapping hook runs as its own process and is killed with SIGKILL;
   review requests happen while it is down, one of them a second request of the same review.
4. **Quota.** An idle hook polling every 5 s with the ETag.

The results are in `RESULTS_GITHUB.md`.

## What the results show

- **The model holds on GitHub.** Experiment C processed the 7 review requests exactly once across a
  SIGKILL, including the second request of the same review made while the hook was down. The Go store
  passed the race (8 connections, 1,000 occurrences) and the crash controls (5 kills out of 5 in the middle
  of 50,000 occurrences, the cursor always equal to what was recorded).
- **The occurrence is one `review_requested` event, keyed by its id.** Removing a request and requesting it
  again makes a new event, so a new occurrence. Requesting it again while it is still pending makes none.
- **An idle hook costs nothing.** 22 polls with the ETag, 22 answers of 304, and the quota did not move
  because of them. GitHub sends no `X-Poll-Interval` on this endpoint, so the interval is ours to choose.
- **The first run found a flaw that the simulated service could not show.** The overlap reread the two
  minutes before the hook's creation, and a new hook started 23 workflows on review requests from before
  it existed: its occurrence keys were still empty. The cursor now carries a floor, the newest event when
  the hook was created, and nothing at or below it is read. The second run, in `RESULTS_GITHUB.md`, started
  none.

## What it does not show

- **No late event was observed.** Events appeared on the first page about 2 s after `created_at`, and
  always in id order, over 35 events in a quiet repository. The strict cursor missed nothing, so the overlap
  was not needed here. That is not evidence that GitHub never shows an event late under load; the overlap
  costs one occurrence-key lookup per reread event, and protects against it.
- **How long the issue events are kept is not documented.** If a hook stays stopped past that, what it
  missed cannot be read again: the expired-cursor rule applies.
- **A hook reads at most 10 pages of 100 events per poll.** More than 1,000 issue events in the repository
  between two polls would lose the oldest ones.
- **One repository, one token.** A real Owner's token is shared with their other applications, and a busy
  repository costs a 200 on most polls.
