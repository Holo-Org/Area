# ADR-0001: GraphQL schema as the client/server contract instead of OpenAPI

- Status: Proposed
- Date: 2026-11-30
- Supersedes, in part: [`Bootstrap/decision/CRITERIA.md`](../../Bootstrap/decision/CRITERIA.md),
  gate item 2 and the backend criterion *OpenAPI and contract-test tooling*
- Related: [ADR-0002](0002-nix-instead-of-docker-compose.md),
  [GraphQL backend research](../../Bootstrap/docs/backend/GraphQL.research.md)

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
executions), and GraphQL describes that graph, its nullability and its errors
in one typed schema.

[`CRITERIA.md`](../../Bootstrap/decision/CRITERIA.md) is locked and still gates
backend candidates on producing an OpenAPI description. This ADR revises that
gate, as the subject allows: *"A decision may change when evidence invalidates
it, provided the change, its reason and its consequences are documented."*

## Decision

The application server exposes a GraphQL API. We meet the subject's three
goals with GraphQL's own equivalents:

| Subject goal | What we do instead |
|---|---|
| Contract | The GraphQL schema, committed as `schema.graphql` (SDL). It covers every type, query, mutation, argument and nullability rule. Expected errors, such as workflow validation failures, are typed result unions in the schema, not just entries in the transport-level `errors` array. |
| Browsable interface | GraphiQL, served on the GraphQL endpoint. |
| Mismatch test | CI rebuilds or validates the schema from the code and fails if it differs from the committed `schema.graphql`. A schema-diff step also flags breaking changes. |

Both clients generate their typed API code from the same `schema.graphql`, so a
contract change that breaks a client also breaks that client's build.

A few routes cannot be GraphQL and stay plain HTTP: the OIDC and per-service
OAuth 2.0 redirect callbacks, incoming webhooks (the provider fixes the payload
format, and checking the signature needs the raw body), and health checks.
They are listed and documented separately, with method, path, purpose, auth,
request/response and error codes, either in `docs/http-routes.md` or in a small
OpenAPI file that covers only these routes.

Service discovery (the Services, Actions and REActions catalogue) is a GraphQL
query, versioned through the schema.

This ADR does not choose the server framework or library. That choice follows
the weighted matrix. The research note lists, for each candidate stack, how it
produces or checks `schema.graphql`, serves GraphiQL and models errors.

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
  becomes "`schema.graphql` vs. code", and it has to run in CI on every
  contribution, like the lint, tests and build.
- Error responses become part of the schema as result unions. Resolvers must
  return them instead of throwing, and reviewers should check this.
- GraphQL lets a client ask for arbitrarily deep or expensive queries. The
  server bounds every request: its size, its tokens, and its cost, where every
  list multiplies the cost of what it holds. Introspection and GraphiQL stay on
  in production, because the committed schema is already public. The limits
  and their values are decided in
  [Which limits harden the GraphQL endpoint in production?](https://github.com/Holo-Org/Area/issues/75).
- We give up HTTP-level caching per endpoint. This hardly matters for an
  authenticated, per-user API.
- We keep a short list of plain HTTP routes, documented separately (see
  above).
- At the defence, we have to show the three equivalents live: the committed
  schema, GraphiQL, and a CI run where the schema test fails after a
  deliberate mismatch.
- The backend criterion *OpenAPI and contract-test tooling* in `CRITERIA.md`
  is read as *GraphQL contract-test tooling* when backends are scored.
