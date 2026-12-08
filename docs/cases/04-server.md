# Do we keep Go with gqlgen for the server?

| | |
| --- | --- |
| Ticket | [Do we keep Go with gqlgen for the server?](https://github.com/Holo-Org/Area/issues/53) |
| Lead | P1 |
| Ready by | Defence: MVP, Mon 14 Dec 2026 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/53#issuecomment-7498351239) |
| Verdict | **Keep**, on two conditions |
| Evidence taken | 7 December 2026 |
| Criteria | [4. Server](../plan/criteria.md#4-server) |

## The need

The server holds every business rule: accounts and their Connections, the delegated tokens, workflow
validation, the engine that walks the nodes, and the hooks that detect events with no client open. It serves
the GraphQL contract `schema.graphql` (case 1) and a short list of plain HTTP routes, and its hooks run in a
second process built from the same code (case 7). Four people build it in seven weeks.

[Which backend framework do we build the server with?](https://github.com/Holo-Org/Area/issues/7) chose Go
with gqlgen on 1 December 2026, for readability and because gqlgen generates the server from the schema. It
accepted one cost: a `vendorHash` to update in the Nix package on every dependency change. No server code is
on `main` yet; T11 lays out its skeleton.

## The alternatives

| Alternative | Gate | Argued |
| --- | --- | --- |
| Go with gqlgen | gqlgen v0.17.98 (MIT, 22 October 2026; 14 releases in twelve months, still 0.x), Go 1.27.4 | Yes |
| TypeScript: Fastify, Yoga and Pothos | Fastify 5.12.8 (MIT, 2 November 2026), Yoga 6.1.1 (MIT, 23 November 2026), Pothos 4.18.1 (ISC, 20 November 2026) | Yes |
| Java: Spring for GraphQL | 2.1.0 with Spring Boot 4.2.0 (Apache-2.0, 19 November 2026) | Yes |
| Python: Strawberry with FastAPI | Strawberry 0.345.3 (MIT, 7 December 2026; 161 releases in twelve months, seven of them announced as breaking), FastAPI 0.165.2 (MIT) | Yes |

Each ran the same three GraphQL snippets in the Bootstrap (a server with GraphiQL, a mutation returning a
typed validation error, a bearer token in the context and an OAuth callback route). Not argued:

- **Next.js, backend-only**, is the TypeScript alternative with a framework whose pages the server may not
  use; it ran on the same Yoga and Pothos.
- **Laravel** did not reach the REST spike's target in 15 minutes. **C#, PHP with Lighthouse and Elixir with
  Absinthe** were written but never run.

Strawberry's pace is not a gate failure: gqlgen and FastAPI are 0.x too, and gqlgen's v0.17.92 and v0.17.94
also announced breaking changes.

## The criteria and the evidence

### The contract is enforced: a mismatch between the code and `schema.graphql` fails a required check on every pull request (decisive)

| | Where the contract comes from | What fails on a mismatch |
| --- | --- | --- |
| Go, gqlgen | `schema.graphql`; Go types and resolver signatures are generated from it | Nothing at build time (below): a check that regeneration leaves no diff and no stub |
| TypeScript, Pothos | The code; the schema is printed from it with `printSchema` | A check that the printed schema equals the committed file |
| Java, Spring for GraphQL | Schema files, mapped to annotated controllers | Spring Boot's schema inspection is on by default and only logs unmapped fields; it never stops startup. A test that fails on its report was not tried |
| Python, Strawberry | The code; `strawberry export-schema` | A check that the export equals the committed file. Python checks no type before run time unless the team adds a type checker |

Run with gqlgen v0.17.98 (case 1): a field added to the schema leaves the code building, and regeneration
adds a stub that builds and panics when called; a changed type breaks the build only after regeneration; a
removed field leaves the old code in a commented block, still building. #7's "a mismatch between the code and
the contract is a compile error" is therefore not true; `selection-backend.md` already says so, and
[What does the test strategy cover, and which checks gate a contribution?](https://github.com/Holo-Org/Area/issues/26)
adds the check that is.

So no alternative meets the criterion from its build alone, and each meets it with one check in CI. The
difference is where a change starts: schema-first, the pull request edits `schema.graphql`, the file the
clients read; code-first, it edits code and the check makes it commit the printed schema. Neither does better
on the criterion.

### Background work for hooks, outside the request cycle (decisive)

Hooks poll with a persisted cursor per hook
([Do we adopt the hooks prototype's hybrid detection model?](https://github.com/Holo-Org/Area/issues/13)),
in a worker process run from the same codebase as the API (case 7). No job queue is decided. So every stack
meets the criterion the same way, with a second entry point; what differs is how one process runs many
pollers at once:

- **Go** runs each poller as a goroutine, preempted by the runtime since Go 1.14. What CPU-bound pollers do to
  the API's latency in one process is measured in case 7.
- **Node.js** runs all JavaScript on one thread: pollers waiting on HTTP do not block each other, but a long
  synchronous step in one delays every other one in that process (the Node.js guide "Don't Block the Event
  Loop").
- **Java 21** has virtual threads; **Python** has `asyncio` on one thread.

Should a queue be needed later, each has one on PostgreSQL: River v0.51.2 for Go (MPL-2.0, 0.x), pg-boss
12.41.0 and graphile-worker 0.18.1 for Node.js (MIT), db-scheduler v17.3.0 (Apache-2.0) for Java, procrastinate
3.12.0 for Python (MIT; not in nixpkgs). Every alternative meets the criterion; Go needs nothing extra.

### Maintained OAuth 2.0 and OIDC libraries (supporting)

| Stack | Libraries |
| --- | --- |
| Go | `golang.org/x/oauth2` v0.38.0 (BSD-3-Clause, 6 November 2026), `go-oidc` v3.22.0 (Apache-2.0, 3 December 2026) |
| TypeScript | `openid-client` 6.9.1 (MIT) |
| Java | Spring Security 7.2.0 (Apache-2.0) |
| Python | Authlib 1.9.11 (BSD-3-Clause) |

All four pass. One trap, read in Go's source and left open by
[How are delegated credentials stored, refreshed and revoked?](https://github.com/Holo-Org/Area/issues/29):
`x/oauth2`'s token refresher, on a refresh, keeps the new refresh token in memory and returns the new token to
the caller (`oauth2.go`, lines 274 to 291, v0.38.0); nothing saves it. With providers that replace the refresh
token on each use, as GitHub and Todoist do, the one refresh path of #29 must save the token it gets back
whenever it changed, or the Connection breaks at the next restart. The other libraries were not read for the
same point.

### Cost of packaging it with Nix, on every dependency change (supporting)

| Stack | Nix builder | Cost on a dependency change |
| --- | --- | --- |
| Go | `buildGoModule` | `vendorHash` to update; or `vendorHash = null` with a committed `vendor/` directory, which removes the hash and commits the dependencies' source |
| TypeScript | `buildNpmPackage` with `importNpmLock` | None: "There is no need to specify a hash" |
| Java | Maven: `mvnHash`; Gradle: `fetchDeps` with a lock file | A hash or a lock file to regenerate |
| Python | `buildPythonApplication` from nixpkgs, or uv2nix (a community project) | nixpkgs lags: Strawberry 0.319.0 against 0.345.3, FastAPI 0.141.1; procrastinate is absent |

TypeScript does better on this criterion. Go's cost is the one #7 accepted, and it can be removed.

### Security cost (decisive)

Advisory record, 7 December 2023 to 7 December 2026, from the GitHub Advisory Database, OSV, the Go
vulnerability database and the vendors' pages, each advisory counted once:

| Stack | GraphQL layer | Web layer and libraries | Runtime | In all |
| --- | --- | --- | --- | --- |
| Go | gqlgen 0; gqlparser 1, medium, a parser denial of service | `x/net` 22; `x/crypto` 24, its 8 critical all in its SSH packages, which a web server does not use; `x/oauth2` 1; `go-oidc` 0 | Standard library 90, of which 64 in the packages an HTTP server on Linux reaches | 128, 13 critical |
| TypeScript | graphql-js 0; Yoga 4, all high, all denials of service, in 2026; Pothos 0 | Fastify 14 | Node.js 89, of which 52 an HTTP server reaches, by a filter on their titles | 107, none critical |
| Java | graphql-java 1; Spring for GraphQL 3 | Spring Boot 3, Spring Web 8, Spring Web MVC 17, embedded Tomcat 45 | The JDK, not counted | 77 without the JDK, 12 critical |
| Python | Strawberry 17, five of them denials of service through the query, two of those exponential in repeated fragment spreads (1 December 2026) | FastAPI 2, Starlette 8 | CPython 79, fixed a median of 14 days after publication, and up to 614 | 106, 4 critical |

Every library advisory was fixed the day it was published; only CPython's took longer. On the record no stack
stands apart: Go's advisories sit mostly in its standard library, where the other runtimes carry as many, and
at the GraphQL layer Go has the fewest. Go's toolchain adds 29 (`cmd/go`, the compiler), which touch the
build, not the running server. gqlgen's costing flaw (case 1) is an open issue, not an advisory, of the class
Strawberry fixed on 1 December.

Scenario: an unexpected error reaches the client masked, with nothing of the server's internals.

**Reproduced** in [`prototype/error-masking`](https://github.com/Holo-Org/Area/tree/prototype/error-masking/Bootstrap/spikes/backend-graphql/error-masking),
on 7 December 2026, with each stack at the version its Bootstrap spike pins. One query, three cases:
`leak`, a resolver error carrying a database driver's message
(`pq: password authentication failed for user "area_app" (10.0.0.5:5432)`); `crash`, a nil dereference or
its equivalent; `missing`, an expected `NOT_FOUND` the client must see. Rerun with `./run.sh` in that
directory, which fetches every toolchain through Nix.

| Stack, configuration | `leak` | `crash` | `missing` |
| --- | --- | --- | --- |
| Go, default | **The driver's message, verbatim** | `internal system error` | Passes |
| Go, with an error presenter | Masked | Masked | Passes |
| TypeScript, default (`NODE_ENV` unset) | `Unexpected error.` | Masked | Passes |
| TypeScript, `NODE_ENV=development` | Masked, but `extensions.originalError` carries the message, the stack and file paths | The same | Passes |
| Java, default | `INTERNAL_ERROR for <executionId>` | Masked | **Masked too**, with no code |
| Java, with a resolver for `NOT_FOUND` | Masked | Masked | Passes |
| Python, default | **Verbatim** | **Verbatim** (`'NoneType' object has no attribute 'id'`) | Passes |
| Python, with `MaskErrors` and a predicate | `Unexpected error.` | Masked | Passes |

The work to reach the baseline:

- **Go**: an error presenter, 7 lines and 4 imports. The first one written masked nothing: gqlgen wraps every
  resolver error in a `*gqlerror.Error` before the presenter sees it, so the test that works is that the
  wrapped error's `Err` is `nil`. gqlgen logs nothing for an error it passes through, so the presenter must
  log what it masks.
- **TypeScript**: nothing with `NODE_ENV` unset; one line (`maskedErrors: { isDev: false }`) so that
  `NODE_ENV=development` cannot turn the masking off. A thrown `GraphQLError` is never masked (read in Yoga's
  source, not run).
- **Java**: nothing to mask; a 19-line class to let `NOT_FOUND` through. Its client message carries the
  `executionId` of its log line.
- **Python**: 2 lines and 2 imports; a first, naive predicate also masked the client's own validation errors.

TypeScript and Java mask by default, Go and Python leak by default. The gap is a presenter and a test, and
gqlgen's default makes the mistake easy: a resolver's `return nil, err` sends any library's message to the
client. Masking is already decided in
[Which limits harden the GraphQL endpoint in production?](https://github.com/Holo-Org/Area/issues/75).

The CPU-time attacks of case 1 (a fragment bomb, repeated fields) were measured on gqlgen only. Whether
another stack's validation and costing do better was not tested.

### Learning cost (decisive)

The Bootstrap's REST spikes, 15 minutes each: every member reached the target in Go and in Next.js. Their
notes rate Go's learning cost "Medium: errors, interfaces, goroutines" and Next.js's "Very low for TypeScript
users". The team then judged Go the candidate it "reads and writes most easily" (#7). Java and Python were
only run as snippets.

Since #7, Go code exists beyond the snippets: a gqlgen and sqlc data-access prototype with a dataloader
([`prototype/go-data-access`](https://github.com/Holo-Org/Area/tree/prototype/go-data-access)), the GitHub
polling prototype ([`prototype/github-polling`](https://github.com/Holo-Org/Area/tree/prototype/github-polling)),
and this case's error-masking and case 1's cost prototypes.

The argument for TypeScript is that the clients are TypeScript already (Vue, and graphql-codegen's output), so
a TypeScript server would leave the team one language instead of two. It is reasoned, not measured, and the
team's own judgement in #7 went the other way.

## Verdict

**Keep**, on two conditions:

1. **Mask what was not built for the client**, in T08 (the server skeleton): an error presenter that passes a
   `*gqlerror.Error` only when its `Err` is `nil`, logs everything else with its path, and returns a generic
   message; and a test with the prototype's three cases, `leak`, `crash` and `missing`.
2. **Save the refresh token `x/oauth2` hands back**, in T57 (delegated tokens): #29's one refresh path writes
   the new token whenever its refresh token changed, with a test against a provider double that rotates it.

TypeScript does better on one part of a decisive criterion, masking by default, and on a supporting one, Nix
packaging. The first condition gives Go the same masking for a few lines; on the contract, the background work
and the advisory record Go does as well or better; and learning, the other decisive criterion, rests on the
team's own judgement in #7, which nothing measured contradicts.

## Negative consequences accepted

- **gqlgen leaks by default.** Every resolver that returns an error it did not build for the client depends on
  the presenter; a test keeps it.
- **Two languages in the team**: Go on the server, TypeScript in the clients.
- **gqlgen is 0.x**, with breaking changes announced in minor releases, and its costing has open performance
  issues (case 1). Every upgrade is read before it lands.
- **A `vendorHash`**, or a committed `vendor/` directory, on every dependency change.

## The product under TypeScript, with Fastify, Yoga and Pothos

The server is a Fastify application with Yoga on `/graphql` and the plain routes beside it. Pothos builds the
schema from code; `schema.graphql` is printed from it, and CI fails when the print differs from the committed
file. Yoga masks unexpected errors, with `maskedErrors: { isDev: false }` so no environment variable turns it
off. The worker is a second entry point of the same package, polling with the same domain modules; a
CPU-heavy step runs in a worker thread or is split, since one blocks every poller in its process.
`openid-client` handles the providers. Nix builds it with `buildNpmPackage` and `importNpmLock`, with no hash.
The team writes TypeScript everywhere.

## Review trigger

- gqlgen stops releasing, or a release breaks the generated code in a way the team cannot follow before the
  Final.
- The presenter's test fails, or a leak is found in a log or a response.
- A member cannot read or review the server's Go after two weeks of work on it.

## Sources

- Tickets [#7](https://github.com/Holo-Org/Area/issues/7), [#13](https://github.com/Holo-Org/Area/issues/13),
  [#26](https://github.com/Holo-Org/Area/issues/26), [#29](https://github.com/Holo-Org/Area/issues/29),
  [#75](https://github.com/Holo-Org/Area/issues/75); [selection-backend.md](../plan/selection-backend.md);
  the Bootstrap's REST spike notes and GraphQL research note.
- gqlgen v0.17.98: README, `graphql/error.go`, `graphql/recovery.go`, `plugin/resolvergen`; release notes of
  v0.17.92 and v0.17.94.
- Yoga 6.1.1, error masking (`utils/mask-error.js`); Pothos, printing schemas; Spring for GraphQL reference,
  request execution and schema mapping inspection; Strawberry, `export-schema` and `MaskErrors`.
- `golang.org/x/oauth2` v0.38.0, `oauth2.go`; `go-oidc` v3.22.0; `openid-client` 6.9.1; Spring Security 7.2.0;
  Authlib 1.9.11.
- River, pg-boss, graphile-worker, db-scheduler, JobRunr, procrastinate: release pages read 7 December 2026.
- nixpkgs manual: Go (`vendorHash`), JavaScript (`importNpmLock`), Maven and Gradle; nixpkgs-unstable package
  versions read 7 December 2026.
- Node.js, "Don't Block the Event Loop (or the Worker Pool)", <https://nodejs.org/en/learn/asynchronous-work/dont-block-the-event-loop>.
- [`prototype/error-masking`](https://github.com/Holo-Org/Area/tree/prototype/error-masking/Bootstrap/spikes/backend-graphql/error-masking),
  its `evidence/` directory.
- Advisory record: [`evidence/advisories/server-contract-build/`](evidence/advisories/server-contract-build/),
  `advisories.md` and the script that rebuilds it.
