# Do we keep Kanban with work-in-progress limits and the weekly rhythm?

| | |
| --- | --- |
| Ticket | [Do we keep Kanban with work-in-progress limits and the weekly rhythm?](https://github.com/Holo-Org/Area/issues/60) |
| Lead | P1 |
| Ready by | Defence: Final, Mon 18 Jan 2027 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/60#issuecomment-7498357205) |
| Verdict | **Keep**, on three conditions |
| Evidence taken | 7 December 2026, 18:46 UTC |
| Criteria | [9. Method](../plan/criteria.md#9-method) |

## The need

The subject asks for "the project management method and the various tools your team has chosen" at the
Plan, professionally justified, and for "the final planning artifacts reflecting what actually happened"
at the Final. The method has to fit how this team works, as
[the task breakdown](../plan/task-breakdown.md) records it:

- four members, working Monday to Wednesday, 9:00 to 17:00: 24 planned hours a week each. Monday and
  Tuesday are in person; Wednesday can be remote;
- P4 remote from 7 to 13 December, and a fortnight of holidays (20 December to 3 January) with at most 10
  hours each;
- three defences whose dates the team cannot move: Plan (Tue 1 Dec), MVP (Tue 15 Dec), Final (Mon 18 Jan);
- work in uneven pieces: decisions, spikes, features, documents.

The decision, in [method-and-tools.md](../plan/method-and-tools.md) (30 November): Kanban, with at most
2 issues In Progress per person and 3 pull requests In Review for the team, a planning on Monday, a short
review on Tuesday, and each member planning one day at a time on tasks sized to half a day. A task that
needs a missing decision is blocked by that decision's ticket.

## The alternatives

| Alternative | Gate: free | Gate: a guide its authors still publish | Argued |
| --- | --- | --- | --- |
| Kanban with WIP limits | Yes | [The Kanban Guide](https://kanbanguides.org/english/), v2025.5, May 2025 | Yes |
| Scrum | Yes | [The Scrum Guide](https://scrumguides.org/scrum-guide.html), November 2020 | Yes |
| Extreme Programming | Yes | Beck and Andres, *Extreme Programming Explained*, 2nd ed., 2004, still sold | Yes, from secondary sources only |

Not argued:

- **Shape Up** ([basecamp.com/shapeup](https://basecamp.com/shapeup)) works in six-week cycles, the length
  of the whole project, and cancels unfinished work at the end of a cycle, which fixed defence dates do not
  allow. For tiny teams its own appendix says to "throw out most of the structure", which leaves roughly
  what the team does now.
- **SAFe** coordinates several agile teams. With one team of four there is nothing to coordinate. This is
  our reading; no SAFe source was read for this case.

No study compares these methods for a team like this one. The only systematic review found, of Kanban in
software engineering (Ahmad et al., *JSS* 137, 2018,
[doi:10.1016/j.jss.2017.11.045](https://doi.org/10.1016/j.jss.2017.11.045)), calls its 23 primary studies
"largely descriptive". The case therefore rests on fit and on the project's own data, not on literature.

## The criteria and the evidence

The project's data come from [`evidence/process-metrics.py`](evidence/process-metrics.py), run on
7 December 2026; the tables are in [`evidence/process-metrics-2026-12-07.md`](evidence/process-metrics-2026-12-07.md),
named below by their key (for example `c_issue_wip_days`). The method was decided on 30 November, so the
data cover one full week and one Monday. Treat every figure as a first reading, not a trend.

### Fits three working days a week and the fixed defence dates (decisive)

Threshold: the method's fixed meetings take at most a tenth of a week's 24 hours, 2.4 hours.

| | Fixed meetings the method prescribes | Against 2.4 h a week |
| --- | --- | --- |
| Kanban | None: "There is no requirement, however, to wait for a formal meeting at a regular cadence" (Kanban Guide). The team added a Monday planning and a Tuesday review | **Unknown**: neither meeting has ever been timed |
| Scrum | Planning 8 h, Review 4 h, Retrospective 3 h at most for a one-month sprint, and a 15-minute Daily Scrum every working day | About 18 h of 104 h, **17%**, at the maxima of a one-month sprint of 13 working days. The guide says shorter sprints have "usually shorter" events, with no ratio, so a one-week sprint may or may not fit |
| XP | A weekly cycle that starts with planning; meeting lengths are not in the sources read | Unknown. Two of its practices, Sit Together and Pair Programming, need the members in one room, which happens two days a week |

The 17% is our arithmetic: (8 + 4 + 3) h plus 13 × 15 min, over 13 days × 8 h. It is an upper bound.

The defence dates are milestones on GitHub (`Defence: …`), checked at each Monday planning. Kanban has no
cadence of its own to align with them; one-week Scrum sprints or XP weekly cycles could end on the Wednesday
before each Monday defence.

What the data show of the rhythm (`f_weekday`, `f_windows`): 82% of the 329 recorded actions on GitHub
happened Monday to Wednesday, none on any Thursday or Friday, and 18% at weekends, each weekend day from a
single account. The in-person meetings leave no trace on GitHub.

### A blocked or stalled task shows within a day (decisive)

Each member plans one day at a time, so a stalled task has to be visible by the next morning.

- **Blocking by a decision works.** Tickets record what they wait on as native issue dependencies:
  [Is every decision the project rests on answered somewhere?](https://github.com/Holo-Org/Area/issues/69)
  shows four open blockers (`a_open`).
- **The board has not been used for planned work yet.** It holds 12 items: 3 `Agile` issues and 9 pull
  requests. No issue has ever been In Progress on it, and no `Start date` has ever been set, so cycle time
  has no data point (`b_board`, `b_agile`). The tasks are still rows in
  [the task breakdown](../plan/task-breakdown.md): T10, which turns them into issues and sets the limits on
  the board, is planned for Tuesday 8 December.
- **Nothing enforces the limits.** The organisation's nightly planning lint checks milestones, target dates
  and the hierarchy, not WIP. Counted by assignment, which is how the organisation defines In Progress,
  every member went above 2 on some day (maximum 6), each time by claiming several tickets within a minute,
  always Monday to Wednesday, and never above 2 at the end of a day (`c_issue_wip_days`, `c_assign`). Two
  tickets claimed on 2 December sat assigned for five days.
- **Scrum's answer** is the Daily Scrum, held "every working day of the Sprint" to "identify impediments".
  Kanban does not forbid a daily check; the team could add one without changing method.

So Kanban, as practised, has not yet shown this criterion: the evidence that would show it does not exist
until T10 is done. No alternative is shown to do better here; Scrum's mechanism is a meeting the team can
adopt inside Kanban.

### Absorbs uneven pieces of work (supporting)

From creation to closing (`a_times`), research tickets took a median of 30 minutes, grilling tickets 27.2
hours, prototype tickets 4.9 days. Tickets were created in batches, so these figures include time spent
waiting before anyone claimed them. From first claim to closing, the median is 1.5 hours.

A pull system takes a 30-minute research ticket and a five-day prototype side by side. A one-week Scrum
sprint has three working days, so a five-day prototype spans two sprints and the Sprint Goal has to allow
for it. XP's stories assume pieces sized to the weekly cycle.

### Produces the planning artefacts the Final asks for (supporting)

The board's `Start date` and `End date` fields are set by automation the first time an issue reaches In
Progress and the first time it closes. Together with the metrics script, they give cycle time, throughput
and work in progress after the fact: the Kanban Guide's four flow metrics, apart from Work Item Age, which
the script does not compute yet. Today they give nothing for planned work, for the same reason as above.

The decision tickets already leave a record: 40 of the 41 closed tickets have their resolution written
within five minutes of closing (`a_resolution`). The comparison of planned against actual durations that
the task breakdown asks for at each Monday planning is not recorded anywhere yet.

Scrum's artefacts (Product Backlog, Sprint Backlog, Increment) also depend on someone keeping them.

### Security cost (decisive)

A method holds no code and has no advisory record. What it changes is who may start a fix and when.

Scenario: a security fix, for a leaked secret or a vulnerable dependency, starts the day it is known,
without breaking the method's own rules.

- **Under the written rules, it does not.**
  [Do we keep Dependabot security updates on this repository?](https://github.com/Holo-Org/Area/issues/71)
  decided on 7 December that new alerts "are triaged at the Monday planning", so a vulnerable dependency
  "waits at most until the next Monday planning, unless someone acts sooner". Whether plannings are held on
  the two holiday Mondays is not written.
- A member already holding 2 issues can start the fix only by breaking the WIP limit. The Kanban Guide
  expects this: "Any acceptable exceptions to controlling WIP should be made explicit as part of the DoW."
  [method-and-tools.md](../plan/method-and-tools.md) states no exception. With 3 pull requests in review,
  the fix's pull request waits too; that limit has never been reached (maximum 2, `c_pr_wip`).
- **Scrum** lets scope be "renegotiated with the Product Owner as more is learned", provided no change would
  "endanger the Sprint Goal"; only the Product Owner may cancel a sprint. The fix waits for the Product
  Owner's agreement, not for a meeting.
- **XP** keeps "Slack", work planned so it can be dropped when needed (secondary source), which leaves room
  for an unplanned fix.

Nothing here can be reproduced as an experiment. The scenario was checked against the written rules, and the
WIP history that would show a breach is in the metrics script.

None of the three is safer by nature. Kanban's gap is one missing sentence: an exception for security fixes,
which the Kanban Guide asks for anyway.

### Learning cost (decisive)

Since 30 November:

- claiming by assignment was learnt at once: 44 of the 45 assignments were made by the member themself
  (`c_assign`);
- the WIP limit, counted by assignment, was exceeded by all four members through batch claims, so its
  meaning (two pieces of work at once, not two tickets) is not yet shared;
- the board, the part of the method that would show a stalled task, has not been used, so its cost of
  learning is unknown;
- the Bootstrap's kanban exercise asked each team to justify its limits in writing and to commit
  `planning/board-before.md`, `planning/board-after.md` and `planning/board-project.md`. None of these files
  exists in the repository; the limits' only justification is one line each in
  [method-and-tools.md](../plan/method-and-tools.md).

Scrum would add two roles (Product Owner and Scrum Master) among four members, and five events. Whether any
member has worked in Scrum before is not recorded. XP's Test-First Programming and Ten-Minute Build need the
CI that is planned for Wednesday 9 December (T20).

### The basis of the limits

The method states one reason for 2 issues per person: one main task, and one to switch to when the first is
blocked. Little's Law (Little, *Operations Research* 59(3), 2011,
[doi:10.1287/opre.1110.0940](https://doi.org/10.1287/opre.1110.0940)) gives the arithmetic: the average
number of items in progress equals throughput times the average time each spends in progress. At best, four
members finish 24 half-day tasks a week. With 8 tasks in progress, each spends at least a third of a week in
progress, about one working day; with 4, about half a day. The second slot costs a day per task unless the
first task really is blocked. Little's own paper warns that the law "will not tell the managers how to
handle trade-offs": it relates three averages and does not promise that a lower limit shortens anything.

## Verdict

**Keep**, on three conditions to be met before the MVP revision of the plan (Tue 15 Dec):

1. **Do T10**: the `Agile` tasks on the board, with their dependencies, so a stalled task can show at all.
2. **Complete the Definition of Workflow** in [method-and-tools.md](../plan/method-and-tools.md) with the
   two things the Kanban Guide requires and it lacks: a service level expectation (a best guess now, the
   85th percentile of cycle time once there is history), and an explicit exception that lets a security fix
   start the day it is known, above the WIP limit. The exception has to be reconciled with the Monday
   triage that [Do we keep Dependabot security updates on this repository?](https://github.com/Holo-Org/Area/issues/71)
   decided.
3. **Time the Monday planning and the Tuesday review** for two weeks, against the 2.4-hour threshold.

No alternative does better on a decisive criterion. Scrum's Daily Scrum is the one mechanism worth taking
from it, and adopting it does not require switching.

Where condition 2 stands: P1 added both to the Definition of Workflow on 7 December 2026, the exception for a
critical or high alert that has a fix, as [#71](https://github.com/Holo-Org/Area/issues/71) was amended, and
a service level expectation of 85% of issues closed within 2 working days of reaching *In Progress*. P4
accepted the value as written and extended the exception: the fix's pull request is reviewed the day it
opens, outside the limit of 3 in review.

## Negative consequences accepted

- **No time-box forces a look back.** Kanban has no retrospective; unless the Tuesday review covers it, the
  post-mortem at the Final is the first formal one.
- **The limits are discipline only.** Nothing on GitHub refuses a third claim, and the data already show
  that claims come in batches.
- **A slipping task shows only through its target date.** Without a sprint end, the Monday planning is the
  only point where scope is cut.

## The product under Scrum

One-week sprints, Monday to Wednesday. Monday's planning sets a Sprint Goal and a Sprint Backlog; a 15-minute
Daily Scrum on Monday, Tuesday (in person) and Wednesday (remote); Wednesday afternoon holds the Review and
the Retrospective. One member is Product Owner, another Scrum Master, both also developers. The MVP and
Final defences fall on the Monday after a sprint ends. The holiday fortnight is two sprints of 10 hours per
person, or a pause. Prototypes longer than three days are split or carried over. The board, the issue
dependencies, the wayfinder maps and the defence milestones stay as they are: most of what the team does
would not change, apart from the role names, the fixed events and the retrospective.

## Review trigger

- At the MVP revision (Tue 15 Dec): the board still holds no `Agile` issue with a `Start date`, or the two
  meetings, once timed, take more than 2.4 hours a week.
- On Mon 4 Jan, after the holidays: rerun the metrics script and compare throughput and cycle time across
  the holiday weeks.
- Any security fix that waited past the day it was known.

## Sources

- Subject: `area-project.txt`, milestones Plan and Final; `area-bootstrap.txt`, "The flatshare kanban".
- [method-and-tools.md](../plan/method-and-tools.md), [task-breakdown.md](../plan/task-breakdown.md),
  organisation [planning guide](https://github.com/Holo-Org/.github/blob/main/docs/planning.md) and
  `docs/project-automation.md` in `Holo-Org/.github`.
- The Kanban Guide v2025.5, <https://kanbanguides.org/english/>, read 7 December 2026.
- The Scrum Guide, November 2020, <https://scrumguides.org/scrum-guide.html>, read 7 December 2026.
- Beck and Andres, *Extreme Programming Explained*, 2nd ed., Addison-Wesley, 2004, ISBN 0321278658: table
  of contents only; Bill Wake, <https://xp123.com/?p=197>, 2005.
- Shape Up, <https://basecamp.com/shapeup>, appendix 2.
- Ahmad, Dennehy, Conboy, Oivo, "Kanban in software engineering: A systematic mapping study", *JSS* 137,
  2018, abstract only.
- Little, "Little's Law as Viewed on Its 50th Anniversary", *Operations Research* 59(3), 2011.
- [Do we keep Dependabot security updates on this repository?](https://github.com/Holo-Org/Area/issues/71)
- Project data: [`evidence/process-metrics.py`](evidence/process-metrics.py), snapshot
  [`evidence/process-metrics-2026-12-07.md`](evidence/process-metrics-2026-12-07.md). Rerun with
  `python3 docs/cases/evidence/process-metrics.py all` from a checkout, with `gh` signed in.
