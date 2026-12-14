# Technology selection: back-end

- Status: Decided. The API style by [ADR-0001](../adr/0001-graphql-instead-of-openapi.md), the framework
  by [Which backend framework do we build the server with?](https://github.com/Holo-Org/Area/issues/7) on
  2026-12-01. Each is argued against its alternatives in its case:
  [Do we keep GraphQL instead of OpenAPI as the client/server contract?](https://github.com/Holo-Org/Area/issues/51)
  and [Do we keep Go with gqlgen for the server?](https://github.com/Holo-Org/Area/issues/53)
- Date: 2026-11-30, decided 2026-12-01
- Owners: P1 (engine), P3 (API contract), P4 (server and infrastructure)

## What is decided

- **A GraphQL API only**, with the committed `schema.graphql` as the contract, GraphiQL as the browsable
  interface, and a CI test that fails when the code and the schema disagree
  ([ADR-0001](../adr/0001-graphql-instead-of-openapi.md)). A short list of plain HTTP routes stays outside
  GraphQL: OIDC and OAuth callbacks, incoming webhooks, health.
- **Nix builds, runs and deploys the server** ([ADR-0002](../adr/0002-nix-instead-of-docker-compose.md)).
- **The server is a backend-only application.** A full-stack framework is acceptable only in that form:
  no pages, no server-side rendering, and the web client never imports server code. The guardrails are
  in the [research note, §2.3](https://github.com/Holo-Org/Area/blob/extras/Bootstrap/docs/backend/GraphQL.research.md#23-full-stack-frameworks-allowed-as-a-backend-only-app).
- **Hooks run outside the request cycle**, in a worker. They poll with a persisted cursor, a webhook
  only makes them poll sooner (see [architectural questions](architectural-questions.md)).

## The need

The server holds every business rule: accounts and identities, service subscriptions and their delegated
tokens, workflow validation, the engine that walks the nodes, and the hooks that detect Actions with no
client open. Four people, most of them new to the candidate languages, build it in seven weeks.

## The evidence so far

**First round: REST spikes**, 15 minutes each, `GET /status` (notes in
[`docs/backend/`](https://github.com/Holo-Org/Area/tree/extras/Bootstrap/docs/backend)):

| | Go | Next.js | Laravel |
| --- | --- | --- | --- |
| Everyone reached the target in 15 min | Yes | Yes | No: setup took too long |
| Learning cost | Medium: errors, interfaces, goroutines | Very low for TypeScript users | High: many conventions |
| Hooks and background work | Goroutines in the same process | Needs a separate worker | Queues and scheduler built in, as separate processes |

**Second round: GraphQL research and spikes**
([research note](https://github.com/Holo-Org/Area/blob/extras/Bootstrap/docs/backend/GraphQL.research.md),
[snippets](https://github.com/Holo-Org/Area/tree/extras/Bootstrap/spikes/backend-graphql)). The same three snippets in each stack:

1. a minimal server with GraphiQL;
2. a `createWorkflow` mutation that returns a typed validation error;
3. a bearer token passed into the GraphQL context, plus an OAuth callback route.

`smoke.sh` runs the same checks against each.

| Stack | Snippets run | Note from the research |
| --- | --- | --- |
| TypeScript: Fastify + Yoga + Pothos | Yes | Schema printed from the code in two lines; no-hash Nix builder for npm |
| Next.js (backend-only) + Yoga + Pothos | Yes | Same library as above; long-running work must leave the request server |
| Go: gqlgen | Yes | Schema-first: code is generated from `schema.graphql`; `vendorHash` to update on each dependency change |
| Java: Spring for GraphQL | Yes | Schema inspection reports mismatches; Gradle or Maven hashes in Nix |
| Python: Strawberry + FastAPI | Yes | Still 0.x with frequent breaking releases |
| C#, PHP (Lighthouse), Elixir (Absinthe) | No | Written, not executed |

## Criteria

The team chose against the backend criteria of the Bootstrap matrix, which was never validated and had no
security criterion. Both cases above now argue the candidates again against [the cases' criteria](criteria.md),
security included.

## Decision

**Go, with gqlgen** ([Which backend framework do we build the server with?](https://github.com/Holo-Org/Area/issues/7)):

- **Readability.** Go is the candidate the team reads and writes most easily.
- **Schema first.** gqlgen generates the server's types and resolver signatures from the committed
  `schema.graphql`, so the code follows the contract. A build alone does not prove the match: regeneration
  leaves `panic("not implemented")` stubs for new fields, so CI also checks that regeneration leaves no
  diff and no stub ([What does the test strategy cover, and which checks gate a contribution?](https://github.com/Holo-Org/Area/issues/26)).
- **Cost accepted:** the Nix package carries a `vendorHash` to update on every dependency change.

The GraphQL endpoint's hardening is decided in
[Which limits harden the GraphQL endpoint in production?](https://github.com/Holo-Org/Area/issues/75): a
size, a token and a cost limit where every list multiplies its child's cost, so no separate depth limit;
unexpected errors masked; introspection and GraphiQL on in production, since the schema is public.
