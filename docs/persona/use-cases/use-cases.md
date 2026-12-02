# Use cases: automations for the people likely to use AREA

These are needs that likely users of AREA could have: developers, and people who organise a group. The subject
says each workflow should save its user real time or effort, and that a service, Action or REAction added only
to reach the count is not valued. So every component proposed here serves at least one use case.

**These are hypotheses, not validated needs.** No potential user has been interviewed, and nobody has measured
the time lost today. Nothing shows either that these people already use the services named here.

## Who the users are

| Profile | Context | What they want |
| --- | --- | --- |
| **Developer in a team** | Small team or open-source project on GitHub (UC-01, UC-02) | Reviews and breakages that do not go unnoticed |
| **Freelance developer** | Several clients, several repositories (UC-03) | Not copying work from one tool to another |
| **Association volunteer** | Organises events with other volunteers (UC-04) | Not rebuilding the same preparation by hand |
| **Study group leader** | Weekly sessions (UC-05) | Everyone writing in the same place |
| **Volunteer coach** | Sports club with a shared calendar (UC-06) | Warning the members without a second step |
| **Volunteer coordinator** | Shares a to-do list with a team (UC-07) | Not relaying progress by hand |

## Overview

| Id | Need | Shape | Services |
| --- | --- | --- | --- |
| UC-01 | A review request must not sit unnoticed | AREA | GitHub, Discord |
| UC-02 | A broken `main` gets an owner; a broken branch only gets a notice | Condition | GitHub, Discord |
| UC-03 | A freelancer sees all assigned issues in one to-do list | Condition | GitHub, Todoist |
| UC-04 | An association prepares each event without forgetting a step | 4 REActions | Google Calendar, Google Drive, Todoist, Discord |
| UC-05 | A study group has its shared notes before each session | 2 REActions | Google Calendar, Google Drive, Discord |
| UC-06 | A sports club hears about a cancelled session | AREA | Google Calendar, Discord |
| UC-07 | A volunteer coordinator sees what has been done | AREA | Todoist, Discord |

In the workflows below, `trigger` is the trigger, `node_2` is the first REAction after it and `node_3` the next
one. A condition publishes nothing and is not numbered, so each branch also starts at `node_2`. This is only a
notation: node identifiers are part of the data model, still to be designed. A key marked `?` may be missing at
run time.

---

## UC-01 · A review request must not sit unnoticed

**As a** developer who opened a pull request in a small team or an open-source project, **I want** the others to be
told when it is still waiting for a review, **so that** I do not have to chase people.

- **Today:** someone checks GitHub or asks again by hand. Reviewers who contribute in their spare time miss the
  first notification.
- **Saves:** the checking and chasing, and the waiting time of the author.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | GitHub · *Pull request waiting for review* | Repository; waiting time in hours |
| REAction | Discord · *Post a message* | Project channel; `{{ trigger.title }}`, `{{ trigger.url }}`, `{{ trigger.author }}`, `{{ trigger.reviewer }}` |

- **One occurrence:** one pull request, one reviewer, one review request. It fires once; asking for the review
  again creates a new occurrence.
- **Edge cases:** drafts, closed pull requests and reviews already submitted do not fire. The waiting time also
  runs at night and during the weekend, so a message can arrive on a day off.
- **Limit:** the message shows the reviewer's GitHub login. It cannot mention the Discord account, because
  substitution does not translate one identity into another.

## UC-02 · A broken `main` gets an owner

**As a** developer in a small web team that delivers from `main`, **I want** a failure on `main` to be handled
differently from a failure on a work branch, **so that** the urgent one is not lost among the others.

- **Today:** CI failures show up in GitHub, and nothing says who takes care of `main`.
- **Saves:** writing the bug report, and the time spent building on a broken base.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | GitHub · *CI workflow starts failing* | Repository |
| Condition | `{{ trigger.branch }}` equals `main` | |
| True · 1 | GitHub · *Create an issue* | Title with `{{ trigger.workflow_name }}`; body with `{{ trigger.run_url }}`, `{{ trigger.commit_sha }}` |
| True · 2 | Discord · *Post a message* | "`main` is broken", with `{{ node_2.url }}` of the issue just created |
| False · 1 | Discord · *Post a message* | `{{ trigger.branch }}`, `{{ trigger.author }}`, `{{ trigger.run_url }}` |

- **One occurrence:** the run that turns a workflow from passing to failing on a branch. Later failures do not
  fire until it passes again, so one breakage creates one issue.
- **Edge cases:** cancelled runs are not failures. If the issue cannot be created, the message that links to it
  has no value to use: the failure semantics must say what happens.
- **Good first candidate for the MVP:** a trigger, a condition and two REActions on one branch, with only two
  services and no calendar to prepare. The failure is easy to provoke during a demonstration.

## UC-03 · A freelancer sees all assigned issues in one to-do list

**As a** freelance developer working in several clients' repositories, **I want** each issue assigned to me to
become a task, **so that** I can plan my week in one place.

- **Today:** I copy titles and links by hand, or I forget an issue in a repository I rarely open.
- **Saves:** one manual copy per assignment, and a forgotten request from a client.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | GitHub · *Issue assigned to me* | Repository |
| Condition | `{{ trigger.milestone_due_on }}` is present | |
| True · 1 | Todoist · *Create a task* | `{{ trigger.title }}`, `{{ trigger.url }}`, due `{{ trigger.milestone_due_on }}?` |
| False · 1 | Todoist · *Create a task* | `{{ trigger.title }}`, `{{ trigger.url }}`, no due date, project "To schedule" |

- **One occurrence:** one assignment of one issue to me. Editing the issue does not create a second task.
- **Edge cases:** being unassigned does not remove the task, and closing the issue does not complete it. A
  GitHub Project date field is not the milestone date and is not covered.
- **Limit:** one workflow watches one repository, so a freelancer creates one per client.
- **Why it matters:** it gives a concrete test of the missing-value rules.

## UC-04 · An association prepares each event without forgetting a step

**As an** association volunteer who organises events, **I want** the preparation to be set up when an event gets
close, **so that** nothing is forgotten, even when someone else organises it.

- **Today:** someone remembers the date, creates a folder and a run sheet, notes what must be done, then tells
  the other volunteers.
- **Saves:** the same four manual steps before each event, and the risk of forgetting one.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | Google Calendar · *Event starts within a lead time* | Association calendar; 14 days; title contains `Event` |
| REAction 1 | Google Drive · *Create a folder* | Name with `{{ trigger.title }}` and `{{ trigger.start }}` |
| REAction 2 | Google Drive · *Create a document* | Run sheet in `{{ node_2.folder_id }}`; `{{ trigger.location }}?` |
| REAction 3 | Todoist · *Create a task* | "Complete the run sheet"; link `{{ node_3.document_url }}`; due `{{ trigger.start }}` |
| REAction 4 | Discord · *Post a message* | `{{ trigger.title }}`, date, `{{ node_2.folder_url }}` and `{{ node_3.document_url }}` |

- **One occurrence:** one calendar event at one start time. Editing its description does not fire again; moving
  it to another date does.
- **Edge cases:** an event created less than 14 days ahead fires at the next check. The folder belongs to the
  workflow owner, so the other volunteers need access to it (a shared parent folder, for instance).
- **Limit:** substitution cannot compute a date, so the task is due on the day of the event, not before it.
- **Why it matters:** this is the proposed demonstration of the four-REAction requirement. Each node does a
  different job, and later nodes reuse what earlier ones published. The filter on the title is a trigger
  parameter, so the workflow stays linear.
- **For the demonstration:** the trigger depends only on an event we create ourselves, so we can fire it on
  demand.

## UC-05 · A study group has its shared notes before each session

**As the** person who runs a study group, **I want** an empty notes document to be ready and shared before each
session, **so that** everyone writes in the same place.

- **Today:** someone creates the document when the session starts and pastes the link.
- **Saves:** a few minutes at each session, and notes split between several files.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | Google Calendar · *Event starts within a lead time* | Calendar; 15 minutes; title contains `Study` |
| REAction 1 | Google Drive · *Create a document* | Parent folder; title with `{{ trigger.title }}` and `{{ trigger.start }}` |
| REAction 2 | Discord · *Post a message* | `{{ node_2.document_url }}`, `{{ trigger.location }}?` |

- **One occurrence:** one instance of a recurring event, so each week fires once.
- **Edge cases:** a cancelled session must not fire. The members need access to the parent folder.
- **Shared Action:** UC-04 and UC-05 use the same Calendar Action with a different lead time, so it counts as
  **one** Action.

## UC-06 · A sports club hears about a cancelled session

**As a** volunteer coach, **I want** the members to be told when I cancel a session in the club calendar, **so that**
nobody travels for nothing.

- **Today:** I cancel the event, then write a separate message, and sometimes forget the second step.
- **Saves:** the second step at each cancellation, and wasted trips.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | Google Calendar · *Event cancelled* | Club calendar |
| REAction | Discord · *Post a message* | `{{ trigger.title }}`, `{{ trigger.start }}`, `{{ trigger.location }}?` |

- **One occurrence:** one cancellation of one event or of one instance of a recurring event.
- **Edge cases:** past events do not fire. Cancelling a whole series must not post one message per instance.
  The hook may need to remember the title and date, in case the calendar no longer returns them.
- **To check:** that the members read a Discord server. If they use e-mail or a phone messaging application,
  this workflow does not reach them. A delay in detection also matters for a last-minute cancellation.

## UC-07 · A volunteer coordinator sees what has been done

**As the** coordinator of a volunteer team, **I want** a message when a task of our shared project is completed,
**so that** the others know they can start what depends on it, without asking me.

- **Today:** I open the to-do list to check, then pass the news on to the group.
- **Saves:** the checking and relaying.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | Todoist · *Task completed* | Shared project |
| REAction | Discord · *Post a message* | Team channel; `{{ trigger.content }}`, `{{ trigger.completed_at }}` |

- **One occurrence:** one completion of one task. Reopening then completing it again is a new occurrence, as is
  each completion of a recurring task.
- **Edge cases:** completing many tasks at once produces many messages. Choose a small project.
- **To check:** whether the notifications of Todoist already cover this need for the people concerned.

---

## Needs about using the product itself

These are not workflows. They are situations these users would meet, which the clients must handle.

| Situation | Need | Related requirement |
| --- | --- | --- |
| Another association wants the UC-04 workflow | Import it and bind their own accounts and folders, without receiving the author's | ENG-TEMPLATES |
| The sports season ends | Switch off the coach's workflow (UC-06) from the phone | Mobile client: list, enable, disable |
| A message never arrived | See whether the trigger fired, which branch ran and which node failed, also from the phone | Run history |
| Access to a service has expired or was revoked | See which workflows are affected and reconnect, without silently losing events | Delegated credential lifecycle |
| The coach or a volunteer does not know what a key path is | Pick values from a list in the web builder, with an understandable error when saving | Builder, key-path validation |
| A team workflow (UC-01, 02, 04, 05, 06, 07) | Only one member enables it, otherwise each message, issue or folder is duplicated | The product as described has individual owners |
| A member leaves the association and owned its workflows | Know that they stop with that account, and set them up again with another one | The product as described has individual owners |
| Users do not all read the same language | Register and create an automation in their own language, among at least two | Two languages on the main flow |

## Catalogue these use cases require

With four members the subject asks for at least **5 services**, at least half of them with OAuth 2.0, and
**Actions + REActions ≥ 10**.

| Service | Actions | REActions | Delegated access |
| --- | --- | --- | --- |
| GitHub | Pull request waiting for review (01) · CI workflow starts failing (02) · Issue assigned to me (03) | Create an issue (02) | OAuth 2.0 |
| Google Calendar | Event starts within a lead time (04, 05) · Event cancelled (06) | None | OAuth 2.0 |
| Google Drive | None | Create a folder (04) · Create a document (04, 05) | OAuth 2.0 |
| Todoist | Task completed (07) | Create a task (03, 04) | OAuth 2.0 |
| Discord | None | Post a message (01, 02, 04, 05, 06, 07) | To decide: OAuth 2.0 installation with a bot, or an incoming webhook |

Total: **5 services**, **6 Actions** and **5 REActions**, so **A + R = 11**.

Points to settle before relying on this count:

- **No margin on services.** Five is the minimum. Calendar and Drive share one provider: if they count as a
  single Google service, the total drops to 4. Ask the teaching staff, or find a real need for a sixth service.
- **Components per service.** The subject says "Each Service offers at least two components: an Action [...] a
  REAction". If it means two components of any kind, Discord falls short. If it means at least one Action and
  one REAction, only GitHub and Todoist comply.
- **Discord** only counts towards the OAuth 2.0 half if the user really grants access through OAuth 2.0. GitHub,
  Calendar, Drive and Todoist already cover that half.

## Feasibility to verify

The points about Google below come from the team's OAuth services research (issue
[#11](https://github.com/Holo-Org/Area/issues/11), branch `research/oauth-services`). That research relies on
documentation only; nothing was run.

| Point | Consequence |
| --- | --- |
| A Google application in testing mode loses its authorisations after 7 days | Reconnect before each demonstration; real users could not rely on this mode (UC-04, UC-05, UC-06) |
| The `drive.file` scope is non-sensitive but limited | Check that it allows creating inside a shared parent folder chosen by the user (UC-04, UC-05). It is also why no "new file in Drive" Action is proposed without more study |
| The sensitivity of the Calendar scopes was not verified | Check it before choosing UC-04, UC-05 or UC-06 |
| The GitHub events feed can be hours late | Do not base the GitHub Actions on it alone |
| How to detect pending reviews, CI runs and assignments was not studied | Prototype each GitHub Action before committing to it. Receiving less access than requested must also be handled |
| How to detect a cancelled event or a completed task was not tested | Prototype both Actions and check which values are still available |
| Demonstrations may run without a public URL | Every Action here should work by polling |

## Suggested order

1. **MVP:** UC-02, then UC-01, which reuses the same two services.
2. **Four REActions:** UC-04, which brings in Calendar, Drive and Todoist.
3. **Next:** UC-03, UC-05, UC-06, UC-07.

## Ideas set aside

| Idea | Why not |
| --- | --- |
| Weekly summary of merged pull requests or completed tasks | It gathers many events. Key-path substitution does not aggregate; it would need a dedicated Action or node |
| Remind again every day until the review is done | The workflow model has no loop and no wait |
| Mention the right person on Discord from their GitHub login | It needs a lookup table, which substitution does not provide |
| Turn client e-mails into tasks with Gmail | Gmail read scopes are restricted: a long review would be needed to publish the application |
| React to Discord messages | Reading their text needs a privileged intent, and no need here justifies it |
| Call any web address chosen by the user | No need here requires it, and it opens the risk covered by SEC-SSRF, which the team has not selected |
| Post a Spotify track or a Strava activity | No need identified here, and the research rates both as weak fits |
