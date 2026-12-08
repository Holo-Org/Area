# Criteria for the cases

- Status: Decided by [Which criteria does every stack case score its candidates against?](https://github.com/Holo-Org/Area/issues/50)
  for the stack cases. The criteria of the method and tool cases are proposed, for the team to grill.
- Date: 2026-12-07
- Replaces: `Bootstrap/decision/CRITERIA.md`, removed from the tree and kept in the history

The eight stack and architecture decisions below are the choices the product rests on; the ten method and
tool decisions after them are how the team builds it. Each has a case: the written argument that the decision
should stand against its alternatives, backed by evidence the team produced. This file lists what every case
argues against, so that all eighteen answer the same questions in the same terms.

## When these criteria were written

After the decisions, in December 2026, to argue each one against its alternatives. They are not a matrix
locked before the spikes, and nothing in the cases is scored. Where the earlier records or the code already
imply a criterion, the case says so and names where it comes from.

The old `CRITERIA.md` was written for the Bootstrap exercise, was never validated, and had no security
criterion, although the subject requires security among the criteria of every selection. Two of its gate
items, two of its criteria and two of its measurement protocols were already revised by
[ADR-0001](../adr/0001-graphql-instead-of-openapi.md) and [ADR-0002](../adr/0002-nix-instead-of-docker-compose.md).
This file starts again from the need.

## How a case uses this file

A case follows the format fixed in
[Which decisions need a written defence, and what does a defence contain?](https://github.com/Holo-Org/Area/issues/32):
the need, the criteria, the real alternatives, the evidence, the verdict, an accepted negative consequence,
the product under the strongest rejected alternative, and the review trigger.

For its criteria, the case takes the two shared ones and its own list below, and argues each alternative
against them in prose, in a table where that reads better. Every criterion is either:

- **decisive**: the verdict turns on it, and an alternative that does clearly better here is a reason to
  switch;
- **supporting**: it counts, but it cannot carry the verdict alone.

The two shared criteria are decisive in every case.

## The gate

Before an alternative is argued, it must pass every item below. One that fails gets one line in the case
saying which item and why, and is not argued further.

1. **Reproducible.** The product builds and runs with it from a clean checkout, with every dependency pinned.
2. **Maintained.** A release in the last 12 months, and security fixes published when advisories are filed.
3. **Usable licence.** Its licence allows our use, and the product's distribution, without a paid tier.

A case may add gate items of its own. They are listed with its criteria.

## Shared criteria

### Security cost (decisive)

What the alternative exposes, and what the team must build or watch to make it safe. The baseline is the same
for every alternative of a case: the security requirements the subject sets and those the project selected.

The case argues it from two sources:

- **The advisory record** of the alternative and of what it pulls in by default, from the
  [GitHub Advisory Database](https://github.com/advisories) or [OSV](https://osv.dev): how many advisories
  over the last three years, how severe, and how long they stayed unfixed.
- **The work to reach the baseline**: the hardening the alternative needs that the others do not, and the
  mistakes it makes easy.

Each case reproduces one scenario where the choice changes the security outcome, and says how to rerun it.
Existing evidence counts: a case produces new evidence only where none exists.

### Learning cost (decisive)

What the four members had to learn, or still have to, before they could build with the alternative, and how
long that took. Learning counts because seven weeks leave little room for it, and because every member must
be able to defend the case at the Final.

The case argues it from the spikes and from the work done since: who reached the spike's target, how fast,
and what slowed them.

## Measured criteria

A criterion that can be measured states its measure and a threshold. The threshold comes from the need, such
as the load the personas bring or the length of a CI run, never from a figure already measured. The case
gives the raw figures next to it, so the size of every gap stays visible.

## The verdict

A decision stands unless an alternative does better on a decisive criterion **and** switching to it fits
before the Final. Where an alternative is better on any criterion, the case says so plainly, and says why
switching does not pay.

Switching fits when it takes at most one hour of documentation changes and reopens at most two decisions
already made. Anything larger does not fit the time left, and the decision stands.

When the decisive criteria split, the alternative doing better on one and worse on another, the lead weighs
them and writes down why one side wins, the security cost always among what is weighed. Without that written
weighing in the alternative's favour, the decision stands.

## The criteria of each stack case

### 1. API contract

[Do we keep GraphQL instead of OpenAPI as the client/server contract?](https://github.com/Holo-Org/Area/issues/51)

Alternatives: GraphQL, REST described with OpenAPI, both.

| Criterion | Kind |
| --- | --- |
| Meets the subject's three goals: a contract, a browsable interface, and a test that fails when the code and the contract disagree | Decisive |
| Fits the shape of the data: a workflow with its nodes, its latest runs and its services in one read | Decisive |
| Expected errors, such as a workflow that fails validation, are typed in the contract | Supporting |
| Both clients generate their API code from the contract | Supporting |

Security scenario: a query whose nested lists multiply past the cost limit is refused.

### 2. Web client

[Do we keep Vue for the web client?](https://github.com/Holo-Org/Area/issues/52)

Alternatives: Vue, Solid, Svelte.

| Criterion | Kind |
| --- | --- |
| A maintained library for the form the workflow builder takes: a node-graph editor for a canvas, form tooling for a list of steps or a wizard ([Which form does the workflow builder take?](https://github.com/Holo-Org/Area/issues/15)) | Decisive |
| Tooling for WCAG AA and for two languages on the whole main flow | Decisive |
| Ecosystem: routing, state, forms, testing | Supporting |
| Code shared with the Android client | Supporting |

Security scenario: where the session token lives, and what the framework escapes for us when it renders
user content.

### 3. Android client

[Do we keep the Vue webapp, packaged with Capacitor, as the Android client?](https://github.com/Holo-Org/Area/issues/55)

Alternatives: the Vue webapp packaged with Capacitor, Flutter, React Native, Kotlin Multiplatform.

Gate item: it produces an installable Android application.

| Criterion | Kind |
| --- | --- |
| Parity with the web client, since features are counted on the less complete client | Decisive |
| Reproducible APK build from a clean checkout. Threshold: it fits in a CI run, under 10 minutes | Decisive |
| Sign-in on the device: system browser, deep link back to the app, PKCE | Supporting |
| Consistent behaviour across Android versions and their WebViews | Supporting |

Security scenario: a forged deep link and a replayed sign-in code are both rejected.

### 4. Server

[Do we keep Go with gqlgen for the server?](https://github.com/Holo-Org/Area/issues/53)

Alternatives: Go with gqlgen, TypeScript with Yoga and Pothos, Java with Spring for GraphQL, Python with
Strawberry.

| Criterion | Kind |
| --- | --- |
| The contract is enforced: a mismatch between the code and `schema.graphql` fails a required check on every pull request | Decisive |
| Background work for hooks, outside the request cycle | Decisive |
| Maintained OAuth 2.0 and OIDC libraries | Supporting |
| Cost of packaging it with Nix, on every dependency change | Supporting |

Security scenario: an unexpected error reaches the client masked, with nothing of the server's internals.

### 5. Database

[Do we keep PostgreSQL 18 as the database?](https://github.com/Holo-Org/Area/issues/54)

Alternatives: PostgreSQL, SQLite, MongoDB.

| Criterion | Kind |
| --- | --- |
| An occurrence starts its workflow at most once, with the hook's cursor written in the same transaction | Decisive |
| The server and the hook worker write at the same time. Threshold: while the worker catches up a backlog, the server's writes stay under 100 ms at p99 and none is refused | Decisive |
| Backups taken on a schedule and restored with one command | Supporting |
| Carries a job queue later without a new service | Supporting |

Security scenario: the application's role cannot change the schema.

### 6. Build and deployment

[Do we keep Nix instead of Docker Compose to build, run and deploy?](https://github.com/Holo-Org/Area/issues/56)

Alternatives: Nix, Docker Compose.

| Criterion | Kind |
| --- | --- |
| Pinned all the way down, dependencies of dependencies included | Decisive |
| A failed post-deployment check brings the previous release back with no human action | Decisive |
| One description for development, CI and the host | Supporting |
| Someone without Nix can still build and run the product | Supporting |

Security scenario: the host refuses a release closure that the binary cache's key did not sign, and never
builds anything itself.

### 7. Process split

[Do we keep one codebase, run as an API process and a hook-worker process?](https://github.com/Holo-Org/Area/issues/57)

Alternatives: one codebase run as two processes, one process, separate services.

| Criterion | Kind |
| --- | --- |
| Hooks keep running with no client open, and through a restart of the API | Decisive |
| A backlog on the worker does not slow the API down | Decisive |
| One store and one schema, shared by both | Supporting |
| Number of units to build, deploy and watch | Supporting |

Security scenario: a request from the network reaches the API but never the worker, which listens on no
address. The split does not keep the delegated credentials from the API:
[How are delegated credentials stored, refreshed and revoked?](https://github.com/Holo-Org/Area/issues/29)
gives their key to every server instance and to the worker, and the server refreshes tokens too.

### 8. Repository layout

[Do we keep one repository for the server, the clients and the infrastructure?](https://github.com/Holo-Org/Area/issues/58)

Alternatives: one repository, one repository per component.

| Criterion | Kind |
| --- | --- |
| A change to the contract lands in one pull request, with the server and both clients | Decisive |
| One flake and one CI | Supporting |
| Review boundaries between the parts | Supporting |

Security scenario: which secrets a CI run can reach, and how far a compromised workflow could go.

## Method and tool cases

The ten cases below defend how the team works rather than what it ships. They are ready by the Final
(Mon 18 Jan), as [Which decisions need a written defence, and what does a defence contain?](https://github.com/Holo-Org/Area/issues/32)
set. They follow the same format, the same verdict rule and the same rule for measured criteria as the stack
cases. Three things change.

### Their gate

The stack gate's first item, a product built from a clean checkout, does not apply to a method or a service.
Its other two items become:

1. **Free for the team.** A plan or a licence that covers the four members until the Final at no cost.
2. **Maintained.** For software or a service, a release or a documented change in the last 12 months, and
   security fixes published when advisories are filed. For a method, a guide its authors still publish.

### Their two shared criteria

Security cost and Learning cost stay decisive in every case. Their sources change:

- **Security cost** is argued from the tool's own record (the vendor's security advisories and disclosed
  incidents over the last three years) and from what it can reach: the repository, its secrets, the members'
  accounts, the right to merge or release. For a method, it is what the method changes in who decides,
  reviews, merges and releases, and how fast a security fix gets through it. Each case still reproduces one
  scenario, or says plainly why nothing can be reproduced.
- **Learning cost** is argued from the project's own data, since none of these was spiked: how long each
  member took to work in it, and what went wrong while they learned.

### Their evidence

[Which decisions need a written defence, and what does a defence contain?](https://github.com/Holo-Org/Area/issues/32)
asks a method or tool case for the project's own data: lead time on the board, work-in-progress limit
breaches, review latency. That data comes from a script anyone can rerun against the repository and its
issues, and the case names the date it was taken.

### 9. Method

[Do we keep Kanban with work-in-progress limits and the weekly rhythm?](https://github.com/Holo-Org/Area/issues/60)

Alternatives: Kanban with work-in-progress limits, Scrum, Extreme Programming.

| Criterion | Kind |
| --- | --- |
| Fits three working days a week and the fixed defence dates. Threshold: the method's fixed meetings take at most a tenth of the 24 working hours of a week | Decisive |
| A blocked or stalled task shows within a day, since each member plans one day at a time | Decisive |
| Absorbs uneven pieces of work: decisions, spikes, features, documents | Supporting |
| Produces the planning artefacts the Final asks for, reflecting what actually happened | Supporting |

Security scenario: a security fix (a leaked secret, a vulnerable dependency) starts the day it is known,
without breaking the method's own rules.

### 10. Decision-making

[Do we keep wayfinder maps as the way open decisions are made?](https://github.com/Holo-Org/Area/issues/61)

Alternatives: wayfinder maps, design documents, requests for comments, decisions taken in meetings.

| Criterion | Kind |
| --- | --- |
| An open decision visibly blocks the work that depends on it until it is made | Decisive |
| Each decision is written with its alternatives and evidence, where the defence can find it | Decisive |
| Works asynchronously: a remote week, the holidays | Supporting |
| Cost per decision: the time from opening to resolution | Supporting |

Security scenario: a decision with security consequences is made, with those consequences written, before
the task that builds it starts.

### 11. Forge

[Do we keep GitHub as the forge: hosting, pull requests and Actions?](https://github.com/Holo-Org/Area/issues/62)

Alternatives: GitHub, GitLab.com, Codeberg, a self-hosted Forgejo.

| Criterion | Kind |
| --- | --- |
| CI runs the flake's checks and the NixOS VM test on every pull request, free for a public repository | Decisive |
| Protects `main`: required checks and a merge that refuses a red or pending check | Decisive |
| Secret scanning and push protection | Supporting |
| A container registry and static pages, for the Compose images and the OIDC relay page | Supporting |

Security scenario: a secret pushed by mistake is blocked before it reaches the repository.

### 12. Planning tracker

[Do we keep GitHub Issues and Projects for planning and tickets?](https://github.com/Holo-Org/Area/issues/63)

Alternatives: GitHub Issues and Projects, Jira, Linear, Trello.

| Criterion | Kind |
| --- | --- |
| Blocking between tickets and tasks is recorded natively and shows on the board | Decisive |
| An issue, its pull request and its merge are linked with no manual step | Decisive |
| Agents and scripts read and write it through one API, with the credentials they already hold | Supporting |
| The hierarchy and the fields of the planning model, on a free plan for four members | Supporting |

Security scenario: a vulnerability report reaches the team without being public.

### 13. Version control

[Do we keep Git as the version-control system and protocol?](https://github.com/Holo-Org/Area/issues/64)

Alternatives: Git, Mercurial, Fossil, Pijul.

| Criterion | Kind |
| --- | --- |
| Supported by the forge, CI, Nix flake inputs and every member's tools | Decisive |
| The history supports each member's explanation of their own contribution | Supporting |
| Tags and commits can be signed and verified | Supporting |

Security scenario: a release tag cannot be moved or deleted once pushed.

### 14. Team communication

[Do we keep Discord for the team's communication?](https://github.com/Holo-Org/Area/issues/65)

Alternatives: Discord, Slack, Matrix, Microsoft Teams, e-mail.

| Criterion | Kind |
| --- | --- |
| Free for four members, with the history kept until the Final | Decisive |
| Voice and screen sharing for the days the team is not in the same room | Decisive |
| GitHub notifications reach a channel | Supporting |
| Every member already uses it | Supporting |

Security scenario: where a secret pasted by mistake ends up, who can read it, and how it is removed.

### 15. Versioning

[Do we keep semantic versioning, bumped by the release labels of merged pull requests?](https://github.com/Holo-Org/Area/issues/66)

Alternatives: semantic versions bumped by pull request labels, semantic versions bumped from Conventional
Commits, calendar versions, no version but the commit.

| Criterion | Kind |
| --- | --- |
| The version says whether a client built against the previous `schema.graphql` still works | Decisive |
| The bump is decided once, by a person, at review | Decisive |
| A tag produces the release that SYS-RELEASE deploys | Supporting |

Security scenario: a running host's reported version leads back to one commit and one store path.

### 16. Checks

[Do we keep jj-vet to run the checks locally and in CI?](https://github.com/Holo-Org/Area/issues/67)

Alternatives: jj-vet, plain GitHub Actions workflows, `pre-commit`, `nix flake check` alone.

Gate item: it runs with the members' version-control clients, Jujutsu and Git alike.

| Criterion | Kind |
| --- | --- |
| One declaration of the checks, run before a push and in CI | Decisive |
| One required status per check, and none left pending on a pull request that changes no matching path | Decisive |
| Time to a full result on a pull request. Threshold: under 10 minutes with a warm cache | Supporting |
| Who can fix it when it breaks | Supporting |

Security scenario: a commit holding a secret is stopped before the push, and again in CI when the local
stage was skipped.

### 17. Conventions

[Do we keep the organisation's conventions and their CI lint?](https://github.com/Holo-Org/Area/issues/68)

Alternatives: the organisation's conventions with their lint and the `/merge` bot, Conventional Commits
with commitlint, GitHub's merge button with light rules, no conventions.

| Criterion | Kind |
| --- | --- |
| Every merged change leads to one issue and one reviewed pull request | Decisive |
| What following them costs per pull request: lint failures, and the time to fix them | Decisive |
| The same conventions in every repository of the organisation | Supporting |
| Readable by agents and scripts | Supporting |

Security scenario: a pull request with a red or pending check, or without an approval, cannot be merged.

### 18. Coding agents

[Do we keep coding agents working tickets, guided by the shared skills?](https://github.com/Holo-Org/Area/issues/70)

Alternatives: coding agents that take tickets and open pull requests, assistants used in chat with no
access to the repository, completion in the editor only, no AI assistance.

| Criterion | Kind |
| --- | --- |
| Every change an agent drafts is reviewed, merged and explained by a member | Decisive |
| An agent cannot reach a secret, merge, or answer a ticket in a member's place | Decisive |
| Time saved on the tickets marked `acting: agent` | Supporting |
| The same conventions apply whatever the tool | Supporting |

Security scenario: an instruction planted in an issue or a pull request does not lead to a merge, a leaked
secret or a ticket closed in a member's place.
