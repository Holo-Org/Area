# Do we keep GitHub Issues and Projects for planning and tickets?

| | |
| --- | --- |
| Ticket | [Do we keep GitHub Issues and Projects for planning and tickets?](https://github.com/Holo-Org/Area/issues/63) |
| Lead | P2 |
| Ready by | Defence: Final, Mon 18 Jan 2027 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/63#issuecomment-7498359952) |
| Verdict | **Keep**, on one condition: open a private channel for vulnerability reports |
| Evidence taken | 7 December 2026 |
| Criteria | [12. Planning tracker](../plan/criteria.md#12-planning-tracker) |

## The need

The planning model, in the organisation's
[planning guide](https://github.com/Holo-Org/.github/blob/main/docs/planning.md), needs a tracker that holds:

- reports (`Bug`, `Improvement`, `Build`, `Documentation`, `Question`) and planned work (`Agile`: Epic,
  Story, Feature, Task), with priority, effort and a target date;
- a hierarchy: maps and their tickets, epics and their tasks;
- blocking between them, "native issue dependencies, nothing else", so that a task waiting on a decision
  shows as stalled ([method-and-tools.md](../plan/method-and-tools.md));
- a link from each pull request to its issue, which the `/merge` bot writes as `Closes #n`;
- a board whose status is computed from the issues, never moved by hand;
- access for agents and scripts: the wayfinder skill, the planning lint, the metrics script of these cases.

In two weeks the team opened 69 issues, 61 of them tickets on two maps.

## The alternatives

| Alternative | Gate: free for four members | Gate: maintained | Argued |
| --- | --- | --- | --- |
| GitHub Issues and Projects | Yes | Yes | Yes |
| Jira | Yes: Free up to 10 users and 2 GB; an inactive Free site may be deactivated | Yes | Yes |
| Linear | Free with 2 teams and **250 issues** | Yes | One line, below |
| Trello | Yes: Free up to 10 collaborators per workspace | Yes | Yes |

**Linear** passes the gate only until its 250th issue. At this project's pace, 69 issues in 14 days, that is
about seven weeks, before the Final.

## The criteria and the evidence

### Blocking between tickets and tasks is recorded natively and shows on the board (decisive)

| | Blocking | On the board |
| --- | --- | --- |
| GitHub | Issue dependencies, generally available since 21 August 2025 on every plan: up to 50 of each kind per issue, in the REST and GraphQL APIs and in webhooks; `gh issue create --blocked-by` | A blocked marker on the card |
| Jira | A "Blocks" link type, there by default; whether a plan limits it is not stated | Shown on the issue; on the board, not established |
| Trello | None: a card can link another, with no blocking meaning | No |

In use here: [Is every decision the project rests on answered somewhere?](https://github.com/Holo-Org/Area/issues/69)
is blocked by four open tickets (`a_open` in [the metrics snapshot](evidence/process-metrics-2026-12-07.md)).
No `Agile` task is blocked yet, because the tasks are not issues yet (T10, case 9).

### An issue, its pull request and its merge are linked with no manual step (decisive)

On GitHub the `/merge` bot writes `Closes #n` into the merge commit; GitHub closes the issue when it reaches
`main`, and the board's status follows. The lint refuses a pull request that names no issue (case 17).

Jira and Trello reach GitHub through an integration app that reads issue keys in branch names or commit
messages. Whether those integrations close the issue on merge, and on which plan, was not checked. The bot
and the board automation would have to be rewritten against their APIs.

### Agents and scripts read and write it through one API, with the credentials they already hold (supporting)

On GitHub, the same `gh` login or token that pushes code reads and writes issues, fields, dependencies and
the board, through GraphQL (5,000 points an hour). The wayfinder skill, the planning lint, and the two scripts
under [`evidence/`](evidence/) all work this way. Jira, Linear and Trello need their own token, a second
credential for every agent and every member. Linear offers an MCP server on its free plan.

### The hierarchy and the fields of the planning model, on a free plan for four members (supporting)

| | Hierarchy | Typed fields | Types |
| --- | --- | --- | --- |
| GitHub | Sub-issues, up to 100 per parent and 8 levels (since 9 April 2025) | Issue fields on the Free plan since 2 July 2026, 25 per organisation; Projects allow 50 fields and 50,000 items | Issue types, 25 per organisation |
| Jira Free | Epics; levels above the epic need a paid plan (read in a search snippet only) | Yes | Yes |
| Trello Free | Checklists only | Custom fields are not on the Free plan | No |

On a public project, GitHub shows only the fields marked public.

### Security cost (decisive)

The tracker's vendor record is GitHub's (case 11). Atlassian's and Trello's were not compiled. What the
tracker reaches: the planning, the decisions, and through `Closes #n` the state of issues on every merge.
On GitHub the token that can edit issues can usually also push code; a separate tracker would keep those
credentials apart, at the cost of a second one.

Scenario: a vulnerability report reaches the team without being public.

**It does not today.** Read on 7 December 2026 with `gh api repos/Holo-Org/Area/private-vulnerability-reporting`:
private vulnerability reporting is off, on Area and on `Holo-Org/.github`, and no `SECURITY.md` exists in
either. An outsider who finds a vulnerability has only public issues and comments.

GitHub's private vulnerability reporting is free on public repositories: a reporter opens a draft security
advisory that only the maintainers see. Jira and Trello projects can be private, but an outside reporter then
has no way in without an account the team grants, or a mailbox.

### Learning cost (decisive)

Everything in the planning model is already built and used on GitHub: issue types, the `Wayfinder` field,
sub-issues for both maps, dependencies, the board's automation and the nightly planning lint. All four
members have opened or closed issues (`e_contrib`). A move would cost rewriting the bot, the lint, the board
automation and the skills' tracker instructions, and migrating 69 issues, with 42 days left.

## Verdict

**Keep**, on one condition: **turn on private vulnerability reporting on Area** and add a `SECURITY.md`
pointing to it, so the scenario holds.

No alternative does better on a decisive criterion: no free tier among them holds blocking, hierarchy, typed
fields and the link to pull requests together.

Where the condition stands: private vulnerability reporting is on for Area since 7 December 2026, and
[Holo-Org/Area#84](https://github.com/Holo-Org/Area/pull/84) added the `SECURITY.md` that points to it.

## Negative consequences accepted

- **The board is only as good as the issues.** It holds 12 items today; the planning lives in
  [task-breakdown.md](../plan/task-breakdown.md) until T10.
- **Planning and code share one vendor and one credential.** An agent allowed to edit issues is usually
  allowed to push too.
- **Fields on a public project are public**, unless marked otherwise.

## The product under Jira

A Jira Free site for the four members, with epics, stories and tasks, and "Blocks" links between them. Each
pull request names its Jira key in its branch or title, and the Jira GitHub integration shows it on the
issue; whether it closes the issue on merge is not established. The `/merge` bot, the lint's issue check,
the planning lint, the board's automation and the wayfinder skill are rewritten against Jira's API, with a
Jira token for every member and agent. The maps' 61 tickets move, and their links from commits and documents
break. Outside reporters have no way in.

## Review trigger

- A vulnerability reported in public.
- GitHub removes issue dependencies or issue fields from the free plan.
- The board still empty of `Agile` tasks at the MVP.

## Sources

- The organisation's [planning guide](https://github.com/Holo-Org/.github/blob/main/docs/planning.md) and
  `docs/project-automation.md`; [method-and-tools.md](../plan/method-and-tools.md).
- GitHub changelog and docs: sub-issues and issue types (9 April 2025), issue dependencies (21 August 2025),
  issue fields (2 July 2026), Projects limits, GraphQL rate limits, private vulnerability reporting
  (<https://docs.github.com/en/code-security/security-advisories/working-with-repository-security-advisories/configuring-private-vulnerability-reporting-for-a-repository>).
- Jira pricing, <https://www.atlassian.com/software/jira/pricing>; Linear pricing, <https://linear.app/pricing>;
  Trello pricing, <https://trello.com/pricing>. Read 7 December 2026.
- Repository settings read with `gh api repos/Holo-Org/Area/private-vulnerability-reporting` and
  `gh api repos/Holo-Org/Area/community/profile` on 7 December 2026.
- Project data: [`evidence/process-metrics.py`](evidence/process-metrics.py) and its snapshot.
