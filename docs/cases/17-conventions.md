# Do we keep the organisation's conventions and their CI lint?

| | |
| --- | --- |
| Ticket | [Do we keep the organisation's conventions and their CI lint?](https://github.com/Holo-Org/Area/issues/68) |
| Lead | P4 |
| Ready by | Defence: Final, Mon 18 Jan 2027 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/68#issuecomment-7498364467) |
| Verdict | **Keep**, on three conditions |
| Evidence taken | 7 December 2026, 19:07 UTC |
| Criteria | [17. Conventions](../plan/criteria.md#17-conventions) |

## The need

The subject expects that "on every contribution, automations run the linter, the tests and the build, and a
failure is visible on that contribution", and that "the repository history supports" each member's
explanation of their own work. The team also wants every change to trace back to the issue that asked for it,
and the history to say why a change was made.

The decision lives in `Holo-Org/.github` and applies to every repository of the organisation:

- a pull request title `<area>: <subject>`, a `## Summary` that becomes the commit body, a `## Related
  issue` with `Closes #n` or `Part of #n`, exactly one `component:` label, at most one `release:` label;
- the `lint` check, a reusable workflow that refuses a pull request breaking any of these;
- the `/merge` comment: a bot that checks the pull request once more and squash-merges it, composing the
  commit from the title, the Summary and the issue;
- on Area, the `review` ruleset: squash only, one approval from the team, the last push approved by someone
  else, threads resolved, and `lint / lint` required; and the `restrict updates` ruleset, which lets only the
  merge bot update `main`.

## The alternatives

| Alternative | Gate: free | Gate: maintained | Argued |
| --- | --- | --- | --- |
| The organisation's conventions, lint and `/merge` | Yes | The organisation's own code, last changed 30 November 2026 | Yes |
| Conventional Commits with commitlint | Yes, MIT | commitlint 21.3.0, current on 7 December 2026 | Yes |
| GitHub's merge button with light rules | Yes | GitHub | Yes |
| No conventions | Yes | n/a | Yes |

A merge queue (GitHub's, which a public repository in an organisation may use; Mergify; bors-ng, archived
in April 2024) serialises merges on a busy branch. This team allows itself three pull requests in review at
once, and the most ever open was two. Not argued.

## The criteria and the evidence

The project's data come from [`evidence/lint-outcomes.py`](evidence/lint-outcomes.py), which reads every
run of the `lint` and `/merge` workflows on Area. Its output on 7 December 2026 at 19:07 UTC:

| Pull request | State | Lint runs | Failed | Red to green |
| --- | --- | --- | --- | --- |
| #1 | merged | 0 | 0 | |
| #3 | merged | 5 | 0 | |
| #5 | merged | 3 | 0 | |
| #33 | merged | 8 | 3 | 9 min |
| #36 | merged | 5 | 0 | |
| #37 | closed | 13 | 4 | 1 min |
| #40 | open | 20 | 4 | 3 min |
| #45 | closed | 0 | 0 | |
| #47 | closed | 3 | 0 | |
| #48, Dependabot | closed | 5 | 2 | never green |
| #73 | open | 4 | 0 | |

The lint runs again on every edit and label change, so the number of runs measures activity more than
attempts.

### Every merged change leads to one issue and one reviewed pull request (decisive)

| | One issue | One reviewed pull request |
| --- | --- | --- |
| Organisation's | The lint requires `Closes #n` or `Part of #n` naming an issue that exists and whose components include the pull request's. It does **not** enforce "exactly one": a body with two `Closes` lines passes, and the bot keeps the first | Squash only, so one commit per pull request; one approval, and not from the last pusher |
| Conventional Commits | Not part of the format; a `references` rule can require one | The same rulesets would apply |
| Merge button, light rules | By habit | The same rulesets would apply |
| None | No | Only if the rulesets stay |

The "exactly one" gap was found by running the lint's own `issue_ref` function from `lint-pr/lib.sh` at
`ad1b3f5`.

On Area, every merged pull request had a review except #1, merged on 24 November, two days before the
rulesets existed.

Only the organisation's conventions tie a merged change to an issue mechanically. The approval comes from the
rulesets, which every alternative but the last would keep.

### What following them costs per pull request (decisive)

- Four of the eleven pull requests failed the lint at least once. The three written by members went green 1,
  3 and 9 minutes after the first failure.
- The Dependabot pull request could never pass: its Summary was empty, it named no issue and carried no
  `component:` label. [Do we keep Dependabot security updates on this repository?](https://github.com/Holo-Org/Area/issues/71)
  closed it and turned those pull requests off.
- `/merge` was used for two of the five merges, each done within half a minute of the comment. It refused
  once, on [docs: add a glossary with the project terms](https://github.com/Holo-Org/Area/pull/37), passing
  on GitHub's own refusal: "New changes require approval from someone other than renman-ymd because they were
  the last pusher." The two others were merged by hand before `restrict updates` existed (2 December).

Lighter alternatives cost less per pull request, but the measured cost here is minutes. Conventional Commits
would add commitlint's rules (a fixed list of types, no sentence case, at most 100 characters) to a title the
lint already checks.

### The same conventions in every repository of the organisation (supporting)

Area's five workflows are stubs that call `Holo-Org/.github/.github/workflows/<name>.yml@main`. Every
repository runs the same lint, and a fix reaches all of them at once. The same property cuts the other way:
`@main` is a branch, not a commit, so a change merged in `Holo-Org/.github` changes Area's checks and its
merge bot without a pull request to Area. The organisation's own `AGENTS.md` says it: "anything merged here
reaches the whole organisation immediately".

Conventional Commits is a convention many organisations share; the light merge button and no conventions
have nothing to share.

### Readable by agents and scripts (supporting)

The `<area>:` prefix, the Summary as commit body and the normalised `Closes` trailer give every commit the
same shape. `AGENTS.md` and the shared skills tell agents the format. What no release tool reads is the
area: release-please and semantic-release look for `feat` and `fix` (case 15). Conventional Commits is what
those tools read.

### Security cost (decisive)

The lint and the bot are the organisation's own code, with no advisory record. The third-party actions they
use are pinned by commit. What they reach: the merge bot is a GitHub App whose key is an organisation secret,
passed to the merge workflow with `secrets: inherit`; it may push to `main`, which no member may do directly.

Scenario: a pull request with a red or pending check, or without an approval, cannot be merged.

- The `review` ruleset requires one approval, the last push approved by someone else, and `lint / lint`
  green. The merge bot bypasses only `restrict updates`, so these still apply to it. Observed once:
  [#37](https://github.com/Holo-Org/Area/pull/37) was refused because its last pusher had not been approved
  by someone else.
- `/merge` itself refuses when any check run of the latest commit failed or has not finished, required or
  not (`actions/merge/merge.sh`). A merge button would only wait for the required check, which is `lint`
  alone until the tests and build checks exist (T20, planned for 9 December).
- Nothing can be rerun here without a test repository; the refusal on #37 and the bot's source are the
  evidence. The rulesets can be read with `gh api repos/Holo-Org/Area/rulesets`.

Every alternative that keeps the rulesets keeps the approval. Only `/merge` also refuses a red check that is
not required. That edge disappears once T20 makes the tests and build required.

### Learning cost (decisive)

From the table: lint failures came from the pull requests of two members, and each was fixed within
minutes. The third member to open a pull request never failed the lint; the fourth has opened none. `/merge` was adopted as soon as `restrict updates` made it the only way
to merge. Coding agents learn the format from `AGENTS.md`. Conventional Commits would be a second grammar,
incompatible with the lint on scopes and `!`; the merge button needs nothing.

## Verdict

**Keep**, on three conditions, to be raised in `Holo-Org/.github` since they are the organisation's:

1. **Make the lint refuse a pull request that closes more than one issue**, or drop "closes exactly one
   issue" from the contributing guide.
2. **Make the tests and the build required checks** once T20 adds them, so the rulesets alone refuse a red
   build.
3. **Call the organisation's workflows at a reviewed commit** rather than `@main`, so a change to them
   reaches Area through a pull request to Area.

No alternative does better on a decisive criterion. The light merge button is cheaper by a few minutes per
pull request and loses the issue link, the composed commit and the check of non-required runs.

Where the conditions stand, as P4, who leads #68, decided on 7 December 2026:

1. Done: since [Holo-Org/.github#43](https://github.com/Holo-Org/.github/pull/43), the lint and `/merge`
   refuse a description that names a second issue, anywhere in it.
2. Unchanged: once T20 adds the tests and the build, they join the `review` ruleset's required checks.
3. Set aside: the shared workflows call their own actions at `@main`, so calling a workflow by commit would
   fix its YAML but not the code it runs. Pinning both would take a release step that points the internal
   calls at the coming tag, and would leave `main` broken between the merge and the tag. Area keeps calling
   `@main`; what protects it instead is that only P4 can push to `Holo-Org/.github`, whose `main` refuses
   deletion and force-pushes, and whose `v*` tags cannot move.

## Negative consequences accepted

- **Lint failures cost minutes** on about a third of pull requests so far.
- **A pull request from a tool cannot pass** unless the tool writes the template: the Dependabot one never
  did.
- **Area's checks change when the organisation's repository changes**, until condition 3 is met.

## The product under GitHub's merge button with light rules

The rulesets stay: squash only, one approval, the last push approved by another member, required checks.
The squash default is set to the pull request's title and description. Titles and bodies follow whatever each
author writes, so `jj file annotate` leads to a commit whose body may be the template's comments rather than
a summary. Nothing refuses a pull request that names no issue; the board's automation, which reads `Closes`,
misses those. Merging a pull request whose non-required check is red is possible. `restrict updates` goes, or
the merge button stops working for members.

## Review trigger

- A merged pull request that closed two issues, or none.
- A change in `Holo-Org/.github` that breaks Area's checks.
- A month in which more than half of pull requests fail the lint.

## Sources

- Subject: `area-project.txt`, MVP expectations.
- `Holo-Org/.github` at `ad1b3f5`: `actions/lint-pr/lint-pr.sh` and `lib.sh`, `actions/merge/merge.sh`,
  `docs/merging.md`, `docs/rulesets.md`, `AGENTS.md`.
- Area's rulesets, read through `gh api repos/Holo-Org/Area/rulesets` on 7 December 2026.
- commitlint, <https://commitlint.js.org/>, `@commitlint/config-conventional`.
- GitHub merge queue, <https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/configuring-pull-request-merges/managing-a-merge-queue>;
  bors-ng, <https://github.com/bors-ng/bors-ng>.
- Project data: [`evidence/lint-outcomes.py`](evidence/lint-outcomes.py); rerun with
  `python3 docs/cases/evidence/lint-outcomes.py`, with `gh` signed in.
