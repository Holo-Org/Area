# Criteria for the stack cases

- Status: Decided by [Which criteria does every stack case score its candidates against?](https://github.com/Holo-Org/Area/issues/50)
- Date: 2026-12-07
- Replaces: `Bootstrap/decision/CRITERIA.md`, removed from the tree and kept in the history

The eight decisions below are the stack and architecture choices the product rests on. Each has a case: the
written argument that the decision should stand against its alternatives, backed by evidence the team
produced. This file lists what every case argues against, so that all eight answer the same questions in the
same terms.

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

## The criteria of each case

### 1. API contract

[Do we keep GraphQL instead of OpenAPI as the client/server contract?](https://github.com/Holo-Org/Area/issues/51)

Alternatives: GraphQL, REST described with OpenAPI, both.

| Criterion | Kind |
| --- | --- |
| Meets the subject's three goals: a contract, a browsable interface, and a test that fails when the code and the contract disagree | Decisive |
| Fits the shape of the data: a workflow with its nodes, its latest runs and its services in one read | Decisive |
| Expected errors, such as a workflow that fails validation, are typed in the contract | Supporting |
| Both clients generate their API code from the contract | Supporting |

Security scenario: a query nested too deep is rejected by the depth limit.

### 2. Web client

[Do we keep Vue for the web client?](https://github.com/Holo-Org/Area/issues/52)

Alternatives: Vue, Solid, Svelte.

| Criterion | Kind |
| --- | --- |
| A maintained library for the workflow builder: nodes, edges, and their settings | Decisive |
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
| The contract is enforced: a mismatch between the code and `schema.graphql` fails the build | Decisive |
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

Security scenario: only the worker uses the delegated credentials, and it listens on no network address.

### 8. Repository layout

[Do we keep one repository for the server, the clients and the infrastructure?](https://github.com/Holo-Org/Area/issues/58)

Alternatives: one repository, one repository per component.

| Criterion | Kind |
| --- | --- |
| A change to the contract lands in one pull request, with the server and both clients | Decisive |
| One flake and one CI | Supporting |
| Review boundaries between the parts | Supporting |

Security scenario: which secrets a CI run can reach, and how far a compromised workflow could go.
