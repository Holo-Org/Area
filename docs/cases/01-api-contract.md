# Do we keep GraphQL instead of OpenAPI as the client/server contract?

| | |
| --- | --- |
| Ticket | [Do we keep GraphQL instead of OpenAPI as the client/server contract?](https://github.com/Holo-Org/Area/issues/51) |
| Lead | P3 |
| Ready by | Defence: MVP, Tue 15 Dec 2026 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/51#issuecomment-7498349310) |
| Verdict | **Keep**: switching to REST with OpenAPI reopens more than two decisions, and the bounds decided for T08 close the gaps it did better on |
| Evidence taken | 7 December 2026 |
| Criteria | [1. API contract](../plan/criteria.md#1-api-contract) |

## The need

The subject: the application server "serves an OpenAPI description of its HTTP API, together with a browsable
interface". "Clients and server are built in parallel by different members: this description is the contract
between them. It covers every endpoint the clients call, error responses included. A test fails when the
implementation and the description disagree." The MVP expects the description "served" and covering the
MVP's endpoints; the Final, "tests [that] prove that the OpenAPI description matches the implementation".

The team chose GraphQL instead, in [ADR-0001](../adr/0001-graphql-instead-of-openapi.md), and has the
teaching staff's written agreement to the divergence
([Get the teaching staff's written agreement on our divergences from the subject](https://github.com/Holo-Org/Area/issues/20)).
So the case has to show that GraphQL meets what the requirement asks for, and that it beats doing what the
subject says.

What is decided around it:

- the contract is the committed `schema.graphql`; the server is Go with gqlgen
  ([Which backend framework do we build the server with?](https://github.com/Holo-Org/Area/issues/7));
  both clients, which share one codebase (case 3), generate their code from it with graphql-codegen;
- the plain HTTP routes outside GraphQL (OAuth callbacks, webhooks, `/health`) are listed in
  `docs/http-routes.md`, and a test fails when the router's routes differ from the list;
- the endpoint's limits:
  [Which limits harden the GraphQL endpoint in production?](https://github.com/Holo-Org/Area/issues/75)
  bounds each request by size (64 KiB), tokens (5,000) and cost (1,000, every list multiplying its child's
  cost), keeps introspection and GraphiQL on in production because the schema is public anyway, and masks
  unexpected errors.

## The alternatives

| Alternative | Gate | Argued |
| --- | --- | --- |
| GraphQL, `schema.graphql` | gqlgen v0.17.98 (MIT, 22 October 2026), graphql-codegen CLI 8.0.0 and client preset 7.0.1 (MIT) | Yes |
| REST described with OpenAPI | oapi-codegen v2.9.0 (Apache-2.0, 21 November 2026), kin-openapi v0.153.0 (MIT), openapi-typescript 7.13.0 (MIT, 11 February 2026) | Yes |
| Both: GraphQL for the clients, an OpenAPI description beside it | The union of the two | Yes, briefly |

Not argued, with the reasons checked against their documentation on 7 December 2026:

- **tRPC** shares the server's TypeScript types with the client. Its home page offers "typesafe APIs without
  schemas or code generation", which ties the server to TypeScript, against the Go server decided in #7. The
  earlier note that it leaves "no schema file" is out of date: `@trpc/openapi` "generates an OpenAPI 3.1
  specification from your tRPC router", but "is in alpha" and "requires TypeScript 7.1-beta or later".
- **gRPC** cannot be called from a browser as is: gRPC-Web "clients connect to gRPC services via a special
  proxy", Envoy by default. The Connect protocol removes the proxy: Connect servers have "direct support for
  the gRPC-Web protocol … without relying on a translating proxy like Envoy". The earlier note's "moving part"
  is therefore only the protobuf toolchain (buf, `protoc-gen-es`), not a proxy. It is not argued because no
  spike tried it, and its reads are designed per call like REST's, so it brings nothing on the second
  criterion that REST does not.

## The criteria and the evidence

### Meets the subject's three goals: a contract, a browsable interface, and a test that fails when the code and the contract disagree (decisive)

| | Contract | Browsable interface | A test that fails on a mismatch |
| --- | --- | --- | --- |
| GraphQL | `schema.graphql`, committed | GraphiQL, served by the server | Needs one: gqlgen's build passes on a schema the code does not match |
| OpenAPI | `openapi.yaml`, committed | Swagger UI 5.36.0, Redoc 3.3.0 or Scalar 1.87.0 | Needs one: the generated server does not check its own responses |

gqlgen, run on v0.17.98 with Go 1.27.4: add a field to the schema without regenerating, and the code still
builds; regenerate, and it builds with a stub, `panic(fmt.Errorf("not implemented: …"))`. Change a field's type
where a resolver exists, and only regeneration breaks the build. Remove a field, and the build passes with the
old code kept in a commented `!!! WARNING !!!` block. So a build proves nothing. The check decided in
[What does the test strategy cover, and which checks gate a contribution?](https://github.com/Holo-Org/Area/issues/26)
is the real one: regeneration leaves no diff, no stub is left, both clients generate and build, and the
running server's schema, read back in a functional test, equals `schema.graphql`.

OpenAPI in Go: oapi-codegen's strict server makes a missing handler a compile error, but it does not validate
requests (a middleware does), and "it is not currently possible to validate the HTTP response with a
middleware" (its README; issue #1038, open). kin-openapi's `openapi3filter.ValidateResponse` can make a Go test
fail when a response does not match.

Both meet the three goals, each with a test the team writes. The plain HTTP routes are outside the contract
under GraphQL; their list and its test cover them.

### Fits the shape of the data: a workflow with its nodes, its latest runs and its services in one read (decisive)

GraphQL: one query. In
[`prototype/graphql-cost`](https://github.com/Holo-Org/Area/tree/prototype/graphql-cost/Bootstrap/spikes/backend-graphql/cost-limit)
(gqlgen v0.17.98, the decided limits), the builder's read of a workflow with 20 nodes, its last 10 runs and
the services costs 84 of the 1,000 allowed; a page of 20 workflows with their nodes costs 861.

REST: either several requests per screen, or an endpoint built for that screen (`GET /workflows/{id}` that
embeds its nodes, runs and services), described in OpenAPI like any other. The second is what a REST design
for this product would do; it costs one endpoint per screen and a change to the server whenever a screen needs
more.

GraphQL does better here; REST meets the criterion at the cost of screen-shaped endpoints.

### Expected errors are typed in the contract (supporting)

Run with graphql-codegen's client preset: a result declared as a union (`Workflow | ValidationError`) becomes a
discriminated union in TypeScript when the query selects `__typename`, and a structural one narrowed with `in`
when it does not. Run with openapi-typescript: the `201` and `422` responses are typed, and openapi-fetch
returns `data` for a 2xx and `error` for a 4xx or 5xx, without narrowing by status. Both type expected
errors. One trap on the GraphQL side: gqlgen's default error presenter sends a thrown error's text to the
client as it is (case 4), so an error that is not a union member leaks unless it is masked.

### Both clients generate their API code from the contract (supporting)

The web client and the Android client are one codebase (case 3), so there is one generator to choose.
graphql-codegen is current. openapi-typescript had two releases in twelve months, declares TypeScript 5 as its
peer, and crashed when run under TypeScript 7.0.2, the current release ("reading 'createKeywordTypeNode'");
it works under TypeScript 5. orval 8.52.0 (73 releases in twelve months) and `@hey-api/openapi-ts` 0.99.0
are the other OpenAPI generators. Both pass, GraphQL with less risk today.

### Security cost (decisive)

Advisory record, 7 December 2023 to 7 December 2026, from the GitHub Advisory Database, OSV and the
projects' repository listings, each advisory counted once:

| Side | Packages | Advisories |
| --- | --- | --- |
| GraphQL | gqlgen, gqlparser, GraphiQL, graphql-codegen | 1, medium: a denial of service in gqlparser's directive parser, fixed in 2.5.14 the day it was published |
| REST with OpenAPI | kin-openapi, oapi-codegen, ogen, Swagger UI, openapi-typescript, openapi-fetch | 26: 1 critical, 12 high. kin-openapi has 15, the critical one an authentication bypass through its validation handler's default (fixed in 0.144.0); oapi-codegen has 11, 8 of them with no patched version recorded. Seven of those 8 end before a later release; the eighth (code injection through `x-go-type-import`, medium, July 2026) names only `HEAD`, so whether v2.9.0 still has it is not known |

On the record, GraphQL's libraries do better. The record counts what was reported: gqlgen's costing flaw below
is an open issue, not an advisory, while Strawberry fixed the same class of flaw (exponential time with
repeated fragment spreads) as two high advisories on 1 December 2026.

The work to reach the baseline differs. The OWASP GraphQL Cheat Sheet (last changed 25 November 2026): depth
and amount limits "by default … can both be unlimited", and enforcing them "usually requires a small custom
implementation"; add cost analysis, a batching limit, and introspection and GraphiQL disabled or restricted
"based on your needs". Broken object-level authorisation, injection and verbose errors are the same for both;
property-level authorisation moves from the endpoint to each field. REST's cost per request is fixed by the
endpoint the server defines; a GraphQL query's cost is chosen by the client, which is the class of attack the
scenario tests.

Scenario: a query nested too deep is rejected by the cost limit.

Reproduced in [`prototype/graphql-cost`](https://github.com/Holo-Org/Area/tree/prototype/graphql-cost/Bootstrap/spikes/backend-graphql/cost-limit),
gqlgen v0.17.98 and gqlparser v2.5.64, with the limits of #75 and without them. Rerun with
`nix develop path:. -c ./run.sh` in that directory, about a minute.

| Query | Without limits | With the decided limits |
| --- | --- | --- |
| `workflows(first:100) { runs(first:100) { workflow { runs(first:100) … } } }`, two levels | 8.6 MB answered, 0.3 to 0.6 s, 0.9 GiB allocated | Refused before any resolver runs: cost 1,030,101, `COMPLEXITY_LIMIT_EXCEEDED`, HTTP 200, under 1 ms |
| A chain of 998 single objects (`run { workflow { latestRun { … } } }`) | Answered | Answered: its cost is exactly 1,000. At 999 hops, the parser's own nesting limit refuses it (422) |
| 2^28 fragment spreads in a 1 KB query | Answered in 0.5 ms | Refused, but **after 14 to 26 seconds** of computing the cost |
| `id` repeated 4,995 times, 15 KB | Answered | Refused, but **after 0.5 to 0.8 s and 287 MiB**, spent in validation before the cost is counted; ten at once took 1.2 to 3 s each on ten cores |
| 250 aliases of `__schema { types { fields { … } } }`, 16 KB | Answered | **Answered**: introspection costs 0, so 623 KB and 45,500 fields came back in 50 to 65 ms, growing with the schema |

So the scenario holds for nesting through lists, which is what it means, and the criterion's wording should
say so: "a query whose nested lists multiply past the cost limit". It does not hold for CPU time. gqlgen's cost
calculation walks a fragment again at every spread, so its own work grows exponentially with nesting:
[issue #4420](https://github.com/99designs/gqlgen/issues/4420) is open, and two fixes,
[#4421](https://github.com/99designs/gqlgen/pull/4421) and [#4479](https://github.com/99designs/gqlgen/pull/4479),
are open pull requests. The calculation takes a context and never checks it (read, not run), so the 10-second
operation deadline may not stop it. Repeated fields cost quadratic time in a validation rule the GraphQL
specification requires. Introspection is outside the cost count.

A REST endpoint has no equivalent: the request's shape cannot multiply the server's work. On the scenario,
REST with OpenAPI did better, and the gap was measured; on the advisory record, GraphQL does.

The gap closes once the work is bounded before the cost is counted. The same prototype's scenario 9 runs the
bounds ADR-0001 now sets for T08, the token limit lowered to 2,000, at most 2,000 fields once fragments are
expanded, at most one `__schema` or `__type`: the fragment bombs are refused in under 1 ms, 1,995 repeated
fields take 74 ms and longer ones no longer parse, and the 250 aliases of `__schema` are refused, while
GraphiQL's introspection query is still answered. This holds only once T08 builds the bounds.

### Learning cost (decisive)

No member's time to learn GraphQL was recorded in the Bootstrap; the REST spikes took about 15 minutes each in
Go and in Next.js. Since then, hardening GraphQL has cost a research note, a grilling
([#75](https://github.com/Holo-Org/Area/issues/75)), this prototype, and a test that runs every query the
clients ship against every limit, none of which REST would need. On the client side, graphql-codegen is
already chosen and working; OpenAPI's TypeScript generator would be new.

### Both

Serving an OpenAPI description beside GraphQL would meet the subject's wording, at the cost of a second
contract, a second generator and a second mismatch test, and with GraphQL's security cost unchanged. Nothing it
adds is decisive.

## Verdict

**Keep.** As first measured, REST with OpenAPI did better on the security scenario, with gaps and no fix
released: a 1 KB query that held the server for 14 to 26 seconds, a 15 KB one that took a second and 287 MiB,
introspection that answered 40 times its request size for free. GraphQL does better on the shape of the data,
and its libraries carry 1 advisory where REST's carry 26.

Two things settle the split since:

- **Switching does not fit.** The [verdict rule](../plan/criteria.md#the-verdict) bounds a switch to one hour
  of documentation and two decisions reopened. REST reopens at least four: ADR-0001 itself, the limits of
  [#75](https://github.com/Holo-Org/Area/issues/75), the contract test of
  [#26](https://github.com/Holo-Org/Area/issues/26), and the catalogue as a GraphQL query in
  [#30](https://github.com/Holo-Org/Area/issues/30), with gqlgen in
  [#7](https://github.com/Holo-Org/Area/issues/7) going with it.
- **The gaps are closed, measured.** [ADR-0001](../adr/0001-graphql-instead-of-openapi.md) now bounds the work
  before the cost is computed, for T08: a token limit of 2,000, at most 2,000 fields once fragments are
  expanded, and at most one `__schema` or `__type`. In `prototype/graphql-cost`, scenario 9, fragment bombs of
  24 to 40 levels are refused in under 1 ms, 1,995 repeated fields take 74 ms, a second introspection root is
  refused, and GraphiQL, the builder read and the list page are answered at unchanged cost.

What T08 still owes: the bounds above and a test for each of the three attacks, failing above 100 ms on a CI
runner. P3, who leads #51, confirms this verdict.

## Negative consequences accepted, if GraphQL stays

- **The client chooses each request's work.** Every list added later needs a capped `first` or a declared
  maximum (#75), and every gqlgen upgrade is a security review of the costing.
- **The plain HTTP routes are outside the contract**, covered by a list and a test instead of a description.
- **A divergence from the subject** to explain at every defence, with the staff's agreement.

## The product under REST with OpenAPI

`openapi.yaml` is the contract, served at `/openapi.yaml` with Swagger UI or Scalar beside it. The server is
Go with oapi-codegen's strict server, every route in the description; a test validates every response of the
functional tests against the description with kin-openapi. The client uses orval or openapi-typescript (under
TypeScript 5) to generate its calls. The builder reads `GET /workflows/{id}` with its nodes, latest runs and
services embedded, and the list page has its own endpoint. Errors are typed per status, `422` for a workflow
that fails validation. There is no cost limit, no token limit, no introspection to restrict: the size limit,
timeouts and rate limiting remain. The callbacks and webhooks are routes in the same description.

## Review trigger

- gqlgen releases a fix for issue #4420, or the limits' test fails on one of the three attacks.
- A screen that needs a read REST could not serve with one endpoint, which strengthens GraphQL's case.
- The schema grows enough that introspection's answer passes 1 MB.

## Sources

- Subject: `area-project.txt`, the contract, MVP and Final expectations.
- [ADR-0001](../adr/0001-graphql-instead-of-openapi.md); tickets [#7](https://github.com/Holo-Org/Area/issues/7),
  [#20](https://github.com/Holo-Org/Area/issues/20), [#26](https://github.com/Holo-Org/Area/issues/26),
  [#75](https://github.com/Holo-Org/Area/issues/75).
- gqlgen v0.17.98: README, `plugin/resolvergen/resolver.go`, `complexity/complexity.go`; issue #4420, pull
  requests #4421 and #4479 (state read 7 December 2026).
- oapi-codegen v2.9.0, README and issue #1038; kin-openapi v0.153.0, `openapi3filter`; openapi-typescript
  7.13.0 and openapi-fetch 0.17.0; orval 8.52.0; `@hey-api/openapi-ts` 0.99.0; swagger-ui-dist 5.36.0, redoc
  3.3.0, `@scalar/api-reference` 1.87.0.
- graphql-codegen CLI 8.0.0, client preset 7.0.1.
- tRPC, <https://trpc.io/docs/openapi>; grpc-web README; Connect, <https://connectrpc.com/docs/introduction>.
- OWASP GraphQL Cheat Sheet, <https://cheatsheetseries.owasp.org/cheatsheets/GraphQL_Cheat_Sheet.html>; OWASP
  API Security Top 10 2023.
- [`prototype/graphql-cost`](https://github.com/Holo-Org/Area/tree/prototype/graphql-cost/Bootstrap/spikes/backend-graphql/cost-limit),
  evidence files `01` to `08`.
- Advisory record: [`evidence/advisories/server-contract-build/`](evidence/advisories/server-contract-build/),
  `advisories.md` and the script that rebuilds it; GHSA-2hmf-46v7-v6fx, GHSA-r277-6w6q-xmqw,
  GHSA-9c2f-gr95-7wqw, GHSA-9gvj-vrvj-vjwh, GHSA-354v-2m7p-9q7m.
