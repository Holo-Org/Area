# ADR-0001: GraphQL schema as the client/server contract instead of OpenAPI

- Status: Accepted, once the teaching staff agreed to the divergence in
  [Get the teaching staff's written agreement on our divergences from the subject](https://github.com/Holo-Org/Area/issues/20)
- Date: 2026-11-30, accepted 2026-12-07
- Argued against its alternatives in its case,
  [Do we keep GraphQL instead of OpenAPI as the client/server contract?](https://github.com/Holo-Org/Area/issues/51),
  on [the cases' criteria](../plan/criteria.md)
- Related: [ADR-0002](0002-nix-instead-of-docker-compose.md),
  [GraphQL backend research](https://github.com/Holo-Org/Area/blob/extras/Bootstrap/docs/backend/GraphQL.research.md)

## Context

The subject asks the application server to serve an OpenAPI description of its
HTTP API with a browsable interface. That description is the contract between
the client and server developers, who work in parallel. It must cover every
endpoint the clients call, including error responses, and a test must fail when
the implementation and the description disagree
([subject](../subject/area-project.pdf), "Clients & Server").

The subject sets three goals: a contract, a browsable interface, and a test that
fails on mismatch. OpenAPI is how the subject meets them, but it is not the goal
itself. We want the server to expose a GraphQL API only, because both clients
mostly read and change one connected graph (users, services, workflows, nodes,
runs), and GraphQL describes that graph, its nullability and its errors in one
typed schema.

The subject allows the divergence: *"A decision may change when evidence
invalidates it, provided the change, its reason and its consequences are
documented."*

## Decision

The application server exposes a GraphQL API. We meet the subject's three
goals with GraphQL's own equivalents:

| Subject goal | What we do instead |
|---|---|
| Contract | The GraphQL schema, committed as `schema.graphql` (SDL). It covers every type, query, mutation, argument and nullability rule. Expected errors, such as workflow validation failures, are typed result unions in the schema, not just entries in the transport-level `errors` array. |
| Browsable interface | GraphiQL, served on the GraphQL endpoint. |
| Mismatch test | CI regenerates the server's code from `schema.graphql` and fails on any diff or leftover `panic("not implemented")` stub, both clients generate their code from it and build, and a functional test reads the running server's schema back. A schema diff against `main` reports breaking changes without blocking ([#26](https://github.com/Holo-Org/Area/issues/26)). |

Both clients generate their typed API code from the same `schema.graphql`, so a
contract change that breaks a client also breaks that client's build.

A few routes cannot be GraphQL and stay plain HTTP: the OIDC and per-service
OAuth 2.0 redirect callbacks, incoming webhooks (the provider fixes the payload
format, and checking the signature needs the raw body), and health checks.
They are listed in `docs/http-routes.md`, with method, path, purpose, auth,
request/response and error codes, and a test fails when the router's routes
differ from that list ([#26](https://github.com/Holo-Org/Area/issues/26)).

Service discovery (the Services, Actions and REActions catalogue) is a GraphQL
query, versioned through the schema.

The server framework is Go with gqlgen, decided in
[Which backend framework do we build the server with?](https://github.com/Holo-Org/Area/issues/7).
The research note lists, for each candidate stack, how it produces or checks
`schema.graphql`, serves GraphiQL and models errors.

## Alternatives considered

- **REST + OpenAPI, as the subject describes.** Mature tooling and closest to
  the letter of the subject. Rejected because the clients' main reads, such as a
  workflow with its nodes, latest executions and service metadata, would need
  several endpoints or ad hoc "expand" parameters, each documented and tested
  separately.
- **Both REST/OpenAPI and GraphQL.** Two contracts to keep in sync and two test
  suites, for no extra capability. Rejected.

## Consequences

- The contract test changes shape. Instead of "OpenAPI vs. implementation", it
  becomes "`schema.graphql` vs. code", and it runs in CI on every
  contribution, like the lint, tests and build. With gqlgen a build alone
  proves no match, since regeneration leaves stubs that compile.
- Error responses become part of the schema as result unions. Resolvers must
  return them instead of throwing, and reviewers should check this.
- GraphQL lets a client ask for arbitrarily deep or expensive queries. The
  server bounds every request: its size, its tokens, and its cost, where every
  list multiplies the cost of what it holds. Computing the cost is itself
  bounded: before it, an operation may select at most 2,000 fields once its
  fragments are expanded, the same number as its token limit, and at most one
  `__schema` or `__type`. Introspection and GraphiQL stay on in production,
  because the committed schema is already public; the one-root rule removes
  what made introspection an amplifier. The limits and their values are
  decided in
  [Which limits harden the GraphQL endpoint in production?](https://github.com/Holo-Org/Area/issues/75),
  and measured against hostile queries in
  [`prototype/graphql-cost`](https://github.com/Holo-Org/Area/tree/prototype/graphql-cost/Bootstrap/spikes/backend-graphql/cost-limit).
- We give up HTTP-level caching per endpoint. This hardly matters for an
  authenticated, per-user API.
- We keep a short list of plain HTTP routes, documented separately (see
  above).
- At the defence, we have to show the three equivalents live: the committed
  schema, GraphiQL, and a CI run where the schema test fails after a
  deliberate mismatch: editing `schema.graphql` without regenerating.
