# Personas and the use cases they bring

These are hypotheses grounded in public automation catalogues, not needs validated with users. The full
decision, with the alternatives, the security consequences and the evidence, is the resolution of
[Who uses the product, and which real use cases do they bring?](https://github.com/Holo-Org/Area/issues/22#issuecomment-7316426091).
This file keeps the result in the repository, next to the [candidate use cases](use-cases/use-cases.md) it was
compared with.

## The three personas

| Persona | Who | What they want | Where |
| --- | --- | --- | --- |
| Small-team developer | Project lead or maintainer of a small team or open-source project on GitHub | Review traffic that reaches the team chat, and a review queue that does not depend on memory | Builds on the web; follows on the phone |
| Freelancer | Self-employed, receives invoices and documents by e-mail | Documents filed and payments planned without copying by hand | Builds on the web |
| Busy student or planner | Tracks deadlines in a calendar and tasks in a to-do list | A deadline typed once, not twice | Mostly the phone: enables, disables and checks what ran |

The team runs the developer's first workflow itself, on its own repository and Discord server.

## The three use cases

| Persona | Workflow | Trigger | Condition | Reactions |
| --- | --- | --- | --- | --- |
| Developer | Review requested (MVP candidate) | GitHub, review requested on a pull request | The requested reviewer is the owner's GitHub login | True: Discord message mentioning the owner; Todoist task "Review <title>". False: none, if an empty branch is valid |
| Developer | Pull request opened | GitHub, pull request opened | The pull request is a draft | False: Discord message with title, author and link. Enabled by one member for the team channel |
| Freelancer | Invoices filed (Final, four reactions) | Gmail, new e-mail with an attachment | The subject or sender matches an invoice keyword | True: upload to Drive; Todoist task "pay <sender> invoice"; Discord message with the Drive link; Gmail label "filed". False: Discord note |
| Student | Deadline becomes a task | Google Calendar, new event titled "deadline", "exam" or "due" | The event is within 7 days | True: Todoist task due on the event's date; Discord message. False: the task only |

## How this relates to the candidate use cases

Both sets agree that Discord, GitHub, Calendar, Drive and Todoist carry the demand, and on the 7-day
expiry of Google's testing mode. They differ in two places:

- **Gmail.** The candidates set it aside for its restricted scope. In testing mode, Gmail stands on the same
  footing as Calendar and Drive, so the freelancer's workflow keeps it.
- **The review ping.** The candidates cannot mention a Discord account, since substitution cannot map one
  identity to another. Here only the owner is pinged, so no such table exists, and a branch that posts for
  everybody else's requests is left out, since it would duplicate once per member who enables the workflow.

The candidates remain additional options for the services ticket. In particular "CI starts failing on `main`"
is a second MVP candidate. Which workflow becomes the MVP's is decided in
[Which services and Actions/REActions do we ship, and which form the MVP workflow?](https://github.com/Holo-Org/Area/issues/12).
