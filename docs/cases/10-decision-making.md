# Do we keep wayfinder maps as the way open decisions are made?

| | |
| --- | --- |
| Ticket | [Do we keep wayfinder maps as the way open decisions are made?](https://github.com/Holo-Org/Area/issues/61) |
| Lead | P1 |
| Ready by | Defence: Final, Mon 18 Jan 2027 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/61#issuecomment-7498358043) |
| Verdict | **Keep**, on two conditions |
| Evidence taken | 7 December 2026, 18:46 and 19:03 UTC |
| Criteria | [10. Decision-making](../plan/criteria.md#10-decision-making) |

## The need

[method-and-tools.md](../plan/method-and-tools.md) sets the rule: "When a decision is missing, nobody
guesses." The decision becomes a ticket on a map, and the task that needs it is blocked by that ticket. The
subject asks for two things this has to serve:

- the technical documentation covers "important architectural decisions, including alternatives
  considered, consequences and later revisions";
- by the Final, "each member must explain one architectural decision they materially contributed to,
  including the need, alternatives, evidence, decision, trade-offs, and observed result".

How a map works, from the shared skill (`.claude/skills/wayfinder/SKILL.md`): one `Question` issue is the
map; each open decision is a child ticket typed research, prototype, grilling or task, sized to one agent
session and claimed by assignment. A ticket that needs a human (HITL) resolves only through a live exchange
with that human. A resolution is a comment on the ticket; the ticket closes and the map gains a line. Since
the Plan defence, map
[Map: decisions the MVP depends on](https://github.com/Holo-Org/Area/issues/6) asks every resolution to
state "the alternatives it was weighed against, its security consequences, and the evidence behind it".
Two maps exist: that one, and the map of these cases.

## The alternatives

| Alternative | Gate: free | Gate: a guide its authors still publish | Argued |
| --- | --- | --- | --- |
| Wayfinder maps | Yes, MIT ([mattpocock/skills](https://github.com/mattpocock/skills)) | [The skill's page](https://aihero.dev/skills-wayfinder), v1.1, updated 24 August 2026 | Yes |
| Design documents | Yes | [Design Docs at Google](https://www.industrialempathy.com/posts/design-docs-at-google/), Malte Ubl, 2020, still online | Yes |
| Requests for comments | Yes | [The Rust RFC process](https://github.com/rust-lang/rfcs/blob/master/README.md), last changed 2 December 2026 | Yes |
| Decisions taken in meetings | Yes | No guide; the gate's second item does not apply | Yes |

Architecture decision records are not an alternative. They record a decision once it is made, have no way to
hold up the work that waits on one, and the subject asks for them whatever produces the decision. The
glossary already defines an ADR as "the record written from a case".

No study measures whether any of these leads to better decisions. The wayfinder page itself gives "no
formal study, metrics, or benchmarks".

## The criteria and the evidence

Two scripts give the project's data:

- [`evidence/process-metrics.py`](evidence/process-metrics.py), snapshot
  [`evidence/process-metrics-2026-12-07.md`](evidence/process-metrics-2026-12-07.md), tables named by key;
- [`evidence/resolution-contents.py`](evidence/resolution-contents.py), which reads every closed ticket of
  both maps and reports which sections its resolution holds. It counts headings and bold lead-ins only, so
  it says what was written, not how well.

### An open decision visibly blocks the work that depends on it (decisive)

| | How a waiting task shows |
| --- | --- |
| Wayfinder | A native issue dependency: the task shows as blocked on the board and in the issue until the ticket closes |
| RFC | By convention: an RFC becomes "active" when accepted, and "implies nothing about what priority is assigned to its implementation". No link to the tracker |
| Design document | Nothing in the process described |
| Meeting | Nothing; the decision waits for the next meeting, Monday or Tuesday |

Any of the three could add issue dependencies by hand, at which point it borrows wayfinder's mechanism.

On this project, tickets use it:
[Is every decision the project rests on answered somewhere?](https://github.com/Holo-Org/Area/issues/69)
waits on four (`a_open`). No `Agile` task has been blocked by a ticket yet, because the tasks are not issues
yet (T10, planned for Tuesday 8 December).

### Each decision is written with its alternatives and evidence, where the defence can find it (decisive)

From [`resolution-contents.py`](evidence/resolution-contents.py), run on 7 December 2026 at 19:03 UTC:

| Closed | Tickets | With a resolution | Alternatives | Security | Evidence |
| --- | --- | --- | --- | --- | --- |
| Before 1 December | 4 | 1 | 0 | 0 | 0 |
| From 1 December | 37 | 36 | 33 | 34 | 31 |

So since the rule was set, nearly every decision is written with its alternatives and security
consequences, the day it closes: 40 of the 41 closed tickets have their resolution posted within five
minutes of closing (`a_resolution`).

Where the defence can find it is the weaker half. A resolution lives in a GitHub comment; the skill says
"the map is an index, not a store". The repository's documents are updated separately, and they lag. While
writing these cases, eight documents were found contradicting decisions made since: the two ADRs still
"Proposed", `selection-backend.md` still "to be decided", a criterion contradicting
[How are delegated credentials stored, refreshed and revoked?](https://github.com/Holo-Org/Area/issues/29),
and others ([cross-check](cross-check.md), items 1 and 3 to 9). The index that points from the repository to
every ticket, `docs/decisions.md`, is in a draft pull request,
[docs: index every decision and link where its answer is written](https://github.com/Holo-Org/Area/pull/73).

A design document or an RFC is the record itself, in the repository, by construction. But the documents that
went stale here were this project's own design documents: the ADRs and the selection files. Ubl's guide
names the same weakness: people are "bad at updating documents". Accepted RFCs "should not be
substantially changed"; a change needs a new RFC, which keeps revisions but scatters them. Minutes are only
as good as whoever keeps them.

None does clearly better here: wayfinder writes the decision every time but outside the repository; the
document forms put it in the repository and, on this project, let it go stale.

### Works asynchronously: a remote week, the holidays (supporting)

A ticket is claimed by assignment and resolved by one member with an agent, so it needs neither the room nor
the other members. Ten tickets closed on Sunday 6 December (`a_weekday`). Research tickets, which need no
human, closed in a median of 30 minutes from creation (`a_times`).

An RFC's final comment period lasts ten calendar days, which is four to six of this team's working days. A
meeting needs Monday or Tuesday; P4 is remote from 7 to 13 December. Design documents are reviewed
asynchronously, by pull request.

How the maps hold through the holidays is not known yet.

### Cost per decision (supporting)

On the first map (`a_times`): a median of 3.0 days from creation to closing, 8.0 hours of it within the
planned Monday-to-Wednesday hours; 1.5 hours from first claim to closing. Tickets were created in batches,
so most of the three days is waiting to be claimed. By type, from creation: research 30 minutes, grilling
27.2 hours, prototype 4.9 days.

An RFC costs at least its ten-day comment period. Ubl gives a design document "1-3 pages" for a small
project and no time. No figures exist for meetings.

### Security cost (decisive)

A skill has no advisory record. What it reaches is the agent that runs it: the member's own GitHub
credentials, with the right to create, edit and close issues. The skill's text is third-party instruction
(adapted from an MIT repository) that agents follow; changes to it reach Area through a reviewed pull request,
as the adaptation did ([Share the agent skills for planning and contributing](https://github.com/Holo-Org/Area/issues/34)).

What the process changes is who decides. A ticket closes on one member's word, with no second reader. A
design document or an RFC goes through a pull request, which the `review` ruleset makes another member
approve. That is a real advantage of the document forms. It can be had inside wayfinder: a second member
reads a resolution with security consequences before the ticket closes.

Scenario: a decision with security consequences is made, with those consequences written, before the task
that builds it starts.

- 34 of the 37 resolutions since 1 December carry a security section.
- The audit in [Is every decision the project rests on answered somewhere?](https://github.com/Holo-Org/Area/issues/59)
  found two security decisions with no ticket at all: how local passwords are hashed, and the GraphQL
  endpoint's limits. Both became tickets and closed on 7 December,
  [How are local account passwords hashed, and how is sign-in limited?](https://github.com/Holo-Org/Area/issues/74)
  and [Which limits harden the GraphQL endpoint in production?](https://github.com/Holo-Org/Area/issues/75),
  the day before the local-accounts task (T23) and the server work are planned.
- A written consequence can still be wrong. The case on the API contract found that the limits decided in
  [Which limits harden the GraphQL endpoint in production?](https://github.com/Holo-Org/Area/issues/75) do
  not bound the server's CPU time ([01-api-contract.md](01-api-contract.md)). The map caught it because
  these cases are themselves a map.

Rerun: `python3 docs/cases/evidence/resolution-contents.py`, with `gh` signed in.

### Learning cost (decisive)

All four members have closed tickets: 27, 6, 5 and 3 (`a_closers`). Counted by account, 63 of the 69 issues
were opened from one, and 27 of the 41 closings; agents act under their member's account, so this says who
ran the session, not who decided. The skill's page lists the failure modes to expect: agents that start
building during a planning session, a map that stops making sense as tickets pile up, decision fatigue in
long grillings, and no process for reversing a closed decision. The last one is covered here: a case may
conclude that a decision is overturned
([Which decisions need a written defence, and what does a defence contain?](https://github.com/Holo-Org/Area/issues/32)).

RFCs and design documents would be new to the team; whether any member has used them is not recorded.
Meetings need no learning.

## Verdict

**Keep**, on two conditions:

1. **Before the MVP, the decisions reach the repository.** Merge the decision index
   ([PR #73](https://github.com/Holo-Org/Area/pull/73)) and the fixes listed in the [cross-check](cross-check.md).
   From then on, a resolution that contradicts a document in the repository names it, and the fix is a task
   that blocks nothing but is closed before the next Monday planning.
2. **A resolution with security consequences gets a second member's read** before its ticket closes. This
   takes from the document forms the one thing they do better.

The document forms do better on one point (a second reader), and that point can be adopted without switching.
They do worse on the decisive criterion this process exists for: holding up the work that waits on a
decision.

## Negative consequences accepted

- **Decisions live in the tracker first.** The repository's documents follow by hand, and this case found
  eight that had not.
- **A decision can be made by one member and an agent.** The subject expects every member to explain a
  decision they contributed to; a map does not by itself spread decisions among members.
- **A long map loses its thread.** The first map grew to 37 tickets; the skill's page reports a map of 27
  that no longer made sense by its thirteenth ticket.

## The product under design documents

Each open decision is a Markdown file under `docs/design/`, one to three pages with an "Alternatives
considered" section, opened as a pull request. It is decided when the pull request merges, after one
approval from another member, so every decision gets a second reader. The repository holds every decision as
it was made, and a revision is a new pull request on the same file. A task that waits on a decision is
blocked by hand, through an issue dependency on the issue the pull request closes, or not at all. The first
map's 37 tickets would have been 37 pull requests; at a median of 1.5 hours from opening to first review,
measured on this project's pull requests (`d_pr_summary`), that would have added review time to each
decision.

## Review trigger

- At the MVP (Tue 15 Dec): the decision index is still unmerged, or a document found stale against a
  closed ticket.
- Any `Agile` task started while a ticket it depends on was still open.
- A closed decision reversed by something other than a case.

## Sources

- Subject: `area-project.txt`, technical documentation and the individual architecture defence.
- `.claude/skills/wayfinder/SKILL.md` on `main`; [method-and-tools.md](../plan/method-and-tools.md);
  the organisation's [planning guide](https://github.com/Holo-Org/.github/blob/main/docs/planning.md).
- Wayfinder skill page, <https://aihero.dev/skills-wayfinder>, v1.1, read 7 December 2026.
- Malte Ubl, "Design Docs at Google", 2020, <https://www.industrialempathy.com/posts/design-docs-at-google/>.
- Rust RFC process, <https://github.com/rust-lang/rfcs/blob/master/README.md>, read 7 December 2026.
- Nygard, "Documenting Architecture Decisions", 2011,
  <https://www.cognitect.com/blog/2011/11/15/documenting-architecture-decisions>.
- Project data: [`evidence/process-metrics.py`](evidence/process-metrics.py) and its snapshot;
  [`evidence/resolution-contents.py`](evidence/resolution-contents.py).
