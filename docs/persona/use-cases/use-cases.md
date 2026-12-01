# Use cases: automations our own team could need

These are needs a four-person student team could have while building AREA. The subject says each workflow
should save its user real time or effort, and that a service, Action or REAction added only to reach the count
is not valued. So every component proposed here serves at least one use case.

**These are hypotheses, not validated needs.** Nobody has measured the time lost today. Before building a use
case, someone in the team should confirm that they would leave it switched on.

## Who the users are

| Profile | Context | What they want |
| --- | --- | --- |
| **Contributor** | Any member, working on their own issues | Not copying work from one tool to another |
| **Reviewer** | A member asked to review a pull request | Knowing that someone is waiting for them |
| **Coordinator** | The member who looks after deadlines, meetings and releases this week | Not rebuilding the same checklist by hand |

These are roles, not people: each member can hold all three.

## Overview

| Id | Need | Shape | Services |
| --- | --- | --- | --- |
| UC-01 | A review request must not sit unnoticed | AREA | GitHub, Discord |
| UC-02 | A broken `main` gets an owner; a broken branch only gets a notice | Condition | GitHub, Discord |
| UC-03 | Prepare each defence without forgetting a step | 4 REActions | Google Calendar, GitHub, Google Drive, Todoist, Discord |
| UC-04 | My assigned issues appear in my own to-do list | Condition | GitHub, Todoist |
| UC-05 | A decision that was taken gets written down | Condition | GitHub, Todoist, Discord |
| UC-06 | A release reaches the team with its Android application | Condition | GitHub, Discord, Todoist |
| UC-07 | Meeting notes exist before the meeting starts | 2 REActions | Google Calendar, Google Drive, Discord |
| UC-08 | Leave a handover before four days away | AREA | Timer, Discord |

In the workflows below, `trigger` is the trigger, `node_2` is the first REAction after it and `node_3` the next
one. A condition publishes nothing and is not numbered, so each branch also starts at `node_2`. This is only a
notation: node identifiers are part of the data model, still to be designed. A key marked `?` may be missing at
run time.

Dates and team habits quoted here come from the Plan milestone documents (branch
`docs/documentation/milestone-1-plan`, not merged into `main` when this was written). Nothing shows that the
team uses Todoist, Google Drive or Discord every day: confirm it before choosing them.

---

## UC-01 · A review request must not sit unnoticed

**As a** member who opened a pull request, **I want** the team to be told when it is still waiting for a review,
**so that** I do not have to chase people.

- **Today:** someone checks GitHub or asks again by hand. The plan limits the team to three pull requests in
  review, so one forgotten review can block the next one.
- **Saves:** the checking and chasing, and the waiting time of the author.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | GitHub · *Pull request waiting for review* | Repository; waiting time in hours |
| REAction | Discord · *Post a message* | Team channel; `{{ trigger.title }}`, `{{ trigger.url }}`, `{{ trigger.author }}`, `{{ trigger.reviewer }}` |

- **One occurrence:** one pull request, one reviewer, one review request. It fires once; asking for the review
  again creates a new occurrence.
- **Edge cases:** drafts, closed pull requests and reviews already submitted do not fire. The waiting time also
  runs during the weekend, so a request made on Wednesday evening can fire on a day off.
- **Limit:** the message shows the reviewer's GitHub login. It cannot mention the Discord account, because
  substitution does not translate one identity into another.

## UC-02 · A broken `main` gets an owner

**As a** contributor, **I want** a failure on `main` to be handled differently from a failure on a work branch,
**so that** the urgent one is not lost among the others.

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

## UC-03 · Prepare each defence

**As the** coordinator, **I want** the preparation to be set up when a defence gets close, **so that** nothing
such as the fallback recording is forgotten.

- **Today:** someone remembers the date, creates the checklist and the folder, then shares the links. The plan
  has fixed dates (14 December, 18 January).
- **Saves:** the same four manual steps before each defence, and the risk of forgetting one.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | Google Calendar · *Event starts within N days* | Calendar; N = 7; title contains `Defence` |
| REAction 1 | Google Drive · *Create a folder* | Name with `{{ trigger.title }}`, for the slides and the fallback recording |
| REAction 2 | GitHub · *Create an issue* | Preparation checklist; `{{ trigger.start }}` and `{{ node_2.folder_url }}` |
| REAction 3 | Todoist · *Create a task* | "Rehearse and record the fallback demo"; link `{{ node_3.url }}`; due `{{ trigger.start }}` |
| REAction 4 | Discord · *Post a message* | Date, `{{ node_3.url }}` and `{{ node_2.folder_url }}` |

- **One occurrence:** one calendar event at one start time. Editing its description does not fire again; moving
  it to another date does.
- **Edge cases:** an event created less than N days ahead fires at the next check. The folder is created in the
  account of the workflow owner, so the others need access to it (a shared parent folder, for instance).
- **Limit:** substitution cannot compute a date, so the task is due on the day of the defence, not before it.
- **Why it matters:** this is the proposed demonstration of the four-REAction requirement. Each node does a
  different job, and two of them reuse what an earlier node published. The filter on the title is a trigger
  parameter, so the workflow stays linear.
- **For the demonstration:** the trigger depends only on an event we create ourselves, so we can fire it on
  demand.

## UC-04 · My assigned issues appear in my to-do list

**As a** contributor, **I want** each issue assigned to me to become a task, **so that** I can plan my day in one
place.

- **Today:** I copy titles and links by hand, or I forget an issue. The team plans one day at a time.
- **Saves:** one manual copy per assignment.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | GitHub · *Issue assigned to me* | Repository |
| Condition | `{{ trigger.milestone_due_on }}` is present | |
| True · 1 | Todoist · *Create a task* | `{{ trigger.title }}`, `{{ trigger.url }}`, due `{{ trigger.milestone_due_on }}?` |
| False · 1 | Todoist · *Create a task* | `{{ trigger.title }}`, `{{ trigger.url }}`, no due date, project "To schedule" |

- **One occurrence:** one assignment of one issue to me. Editing the issue does not create a second task.
- **Edge cases:** being unassigned does not remove the task, and closing the issue does not complete it. A
  GitHub Project date field is not the milestone date and is not covered.
- **Why it matters:** it gives a concrete test of the missing-value rules. It is also the best example of a
  workflow that every member would install for themselves.

## UC-05 · A decision that was taken gets written down

**As the** coordinator, **I want** a follow-up when a decision ticket is closed, **so that** the decision record
is written while we still remember the alternatives.

- **Today:** the discussion ends, the ticket is closed and the record waits until the end of the project. The
  team has declared ENG-ADR.
- **Saves:** rebuilding the reasons weeks later.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | GitHub · *Issue closed* | Repository; label that marks a decision ticket |
| Condition | `{{ trigger.state_reason }}` equals `completed` | |
| True · 1 | GitHub · *Create an issue* | "Record the decision: `{{ trigger.title }}`", linking `{{ trigger.url }}` |
| True · 2 | Todoist · *Create a task* | "Write the decision record", linking `{{ node_2.url }}` |
| False · 1 | Discord · *Post a message* | "Closed without a decision", with `{{ trigger.url }}` |

- **One occurrence:** one closing of one issue. Reopening then closing it again is a new occurrence.
- **Edge cases:** the follow-up issue must not carry the decision label, or closing it would start a loop. Not
  every decision deserves a record: the label has to be used with care.
- **To check:** which label the team uses for decision tickets. This use case assumes there is one.

## UC-06 · A release reaches the team with its Android application

**As the** coordinator, **I want** to know when a release is published and whether it carries the Android
application, **so that** the demonstration phone runs the right version.

- **Today:** someone opens the release page, looks for the APK and tells the others.
- **Saves:** that check, and the late discovery of an incomplete release.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | GitHub · *Release published* | Repository |
| Condition | `{{ trigger.apk_url }}` is present | |
| True · 1 | Discord · *Post a message* | `{{ trigger.version }}`, `{{ trigger.notes }}?`, `{{ trigger.apk_url }}?` |
| True · 2 | Todoist · *Create a task* | "Install `{{ trigger.version }}` on the demo phone" |
| False · 1 | GitHub · *Create an issue* | "Release `{{ trigger.version }}` has no Android application", linking `{{ trigger.url }}` |

- **One occurrence:** one release. Editing its notes does not fire again.
- **Edge cases:** if the automation uploads the APK **after** publishing the release, the *False* branch fires
  by mistake. The release automation must publish only once all assets are attached. A long changelog can
  exceed the Discord message size limit.

## UC-07 · Meeting notes exist before the meeting starts

**As the** coordinator, **I want** an empty notes document to be ready and shared before each team meeting,
**so that** everyone writes in the same place.

- **Today:** someone creates the document at the start of the meeting and pastes the link.
- **Saves:** a few minutes at each planning and review, and notes split between several files.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | Google Calendar · *Event starts within N minutes* | Calendar; N = 15; title contains `Planning` or `Review` |
| REAction 1 | Google Drive · *Create a document* | Parent folder; title with `{{ trigger.title }}` and `{{ trigger.start }}` |
| REAction 2 | Discord · *Post a message* | `{{ node_2.document_url }}`, `{{ trigger.location }}?` |

- **One occurrence:** one instance of a recurring event, so each week fires once.
- **Edge cases:** a cancelled meeting must not fire. The two Calendar triggers (days in UC-03, minutes here) can
  be one Action with a configurable lead time; they then count as **one** Action.

## UC-08 · Leave a handover before four days away

**As a** member, **I want** a prompt at the end of the working week to say what is done and what is blocked,
**so that** the others can resume on Monday without asking.

- **Today:** the team works Monday to Wednesday, and context fades over the four days between.
- **Saves:** the catching up on Monday morning, if people answer the prompt.

| Node | Component | Configuration |
| --- | --- | --- |
| Trigger | Timer · *Every week at a given day and time* | Wednesday, 16:30; time zone |
| REAction | Discord · *Post a message* | Handover prompt with a link to the board |

- **One occurrence:** one scheduled time. After a server restart, the group decides whether a missed time is
  replayed or skipped. A late prompt is probably useless, so skipping is the suggestion.
- **Weakest use case:** a Discord scheduled message or a calendar reminder does almost the same. Keep it only if
  the team needs a time-based Action.

---

## Needs about using the product itself

These are not workflows. They are situations our workflows create, which the clients must handle.

| Situation | Need | Related requirement |
| --- | --- | --- |
| A teammate wants the UC-04 workflow too | Import it and bind their own accounts, without receiving mine | ENG-TEMPLATES |
| The holidays start (20 December to 3 January) | Switch off UC-03, UC-07 and UC-08 from the phone | Mobile client: list, enable, disable |
| A message never arrived | See whether the trigger fired, which branch ran and which node failed, also from the phone | Run history |
| Access to a service has expired or was revoked | See which workflows are affected and reconnect, without silently losing events | Delegated credential lifecycle |
| A team-wide workflow (UC-01, 02, 03, 05, 06, 07, 08) | Only one member enables it, otherwise each message, issue or folder is duplicated | The product as described has individual owners |
| I read French, a teammate prefers English | Build and monitor in either language | Two languages on the main flow |

## Catalogue these use cases require

With four members the subject asks for at least **5 services**, at least half of them with OAuth 2.0, and
**Actions + REActions ≥ 10**.

| Service | Actions | REActions | Delegated access |
| --- | --- | --- | --- |
| GitHub | Pull request waiting for review (01) · CI workflow starts failing (02) · Issue assigned to me (04) · Issue closed (05) · Release published (06) | Create an issue (02, 03, 05, 06) | OAuth 2.0 |
| Google Calendar | Event starts within a lead time (03, 07) | None | OAuth 2.0 |
| Google Drive | None | Create a folder (03) · Create a document (07) | OAuth 2.0 |
| Todoist | None | Create a task (03, 04, 05, 06) | OAuth 2.0 |
| Discord | None | Post a message (01, 02, 03, 05, 06, 07, 08) | To decide: OAuth 2.0 installation with a bot, or an incoming webhook |
| Timer | Every week at a given time (08) | None | None |

Total: **6 services**, **7 Actions** (5 on GitHub, 1 on Calendar, 1 on Timer) and **5 REActions** (create an
issue, create a folder, create a document, create a task, post a message), so **A + R = 12**. The Calendar
Action is counted once, whatever its lead time.

Points to settle before relying on this count:

- **Components per service.** The subject says "Each Service offers at least two components: an Action [...] a
  REAction". It can be read as a definition of the two kinds, or as a minimum for **each** service. Under the
  strict reading, Calendar, Todoist, Discord and Timer fall short. Ask the teaching staff.
- **Calendar and Drive** share one provider. If they count as a single Google service, the total drops to 5,
  and to 4 without Timer, which is below the minimum.
- **Discord** only counts towards the OAuth 2.0 half if the user really grants access through OAuth 2.0. GitHub,
  Calendar, Drive and Todoist already cover that half.

## Feasibility to verify

The points about Google below come from the team's OAuth services research (issue
[#11](https://github.com/Holo-Org/Area/issues/11), branch `research/oauth-services`). That research relies on
documentation only; nothing was run.

| Point | Consequence |
| --- | --- |
| A Google application in testing mode loses its authorisations after 7 days | Reconnect before each defence (UC-03, UC-07) |
| The `drive.file` scope is non-sensitive but limited | Check that it allows creating inside a shared parent folder chosen by the user (UC-03, UC-07). It is also why no "new file in Drive" Action is proposed without more study |
| The sensitivity of the Calendar scopes was not verified | Check it before choosing UC-03 or UC-07 |
| The GitHub events feed can be hours late | Do not base the GitHub Actions on it alone |
| How to detect pending reviews, CI runs, assignments and releases was not studied | Prototype each GitHub Action before committing to it. Receiving less access than requested must also be handled |
| Demonstrations may run without a public URL | Every Action here should work by polling |

## Suggested order

1. **MVP:** UC-02, then UC-01, which reuses the same two services.
2. **Four REActions:** UC-03, which brings in the three other main services.
3. **Next:** UC-04, UC-06, UC-05, UC-07.
4. **Only if justified:** UC-08.

## Ideas set aside

| Idea | Why not |
| --- | --- |
| Weekly summary of merged pull requests and blocked issues | It gathers many events. Key-path substitution does not aggregate; it would need a dedicated Action or node |
| Remind again every day until the review is done | The workflow model has no loop and no wait |
| Mention the right person on Discord from their GitHub login | It needs a lookup table, which substitution does not provide |
| Turn school e-mails into tasks with Gmail | Gmail read scopes are restricted: a long review would be needed to publish the application |
| React to Discord messages | Reading their text needs a privileged intent, and no need here justifies it |
| Call any web address chosen by the user | No need here requires it, and it opens the risk covered by SEC-SSRF, which the team has not selected |
| Post a Spotify track or a Strava activity | No team need, and the research rates both as weak fits |
