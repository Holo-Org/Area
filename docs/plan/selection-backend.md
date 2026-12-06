# Technology selection: back-end

- Status: **API style decided, framework to be decided** at the team meeting on 2026-12-01, before the
  defence: [Which backend framework do we build the server with?](https://github.com/Holo-Org/Area/issues/7)
- Date: 2026-11-30
- Owners: P1 (engine), P3 (API contract), P4 (server and infrastructure)

## What is decided

- **A GraphQL API only**, with the committed `schema.graphql` as the contract, GraphiQL as the browsable
  interface, and a CI test that fails when the code and the schema disagree
  ([ADR-0001](../adr/0001-graphql-instead-of-openapi.md)). A short list of plain HTTP routes stays outside
  GraphQL: OIDC and OAuth callbacks, incoming webhooks, health.
- **Nix builds, runs and deploys the server** ([ADR-0002](../adr/0002-nix-instead-of-docker-compose.md)).
- **The server is a backend-only application.** A full-stack framework is acceptable only in that form:
  no pages, no server-side rendering, and the web client never imports server code. The guardrails are
  in the [research note, §2.3](../../Bootstrap/docs/backend/GraphQL.research.md#23-full-stack-frameworks-allowed-as-a-backend-only-app).
- **Hooks run outside the request cycle**, in a worker. They poll with a persisted cursor, a webhook
  only makes them poll sooner (see [architectural questions](architectural-questions.md)).

## The need

The server holds every business rule: accounts and identities, service subscriptions and their delegated
tokens, workflow validation, the engine that walks the nodes, and the hooks that detect Actions with no
client open. Four people, most of them new to the candidate languages, build it in seven weeks.

## The evidence so far

**First round: REST spikes**, 15 minutes each, `GET /status` (notes in
[`Bootstrap/docs/backend/`](../../Bootstrap/docs/backend/)):

| | Go | Next.js | Laravel |
| --- | --- | --- | --- |
| Everyone reached the target in 15 min | Yes | Yes | No: setup took too long |
| Learning cost | Medium: errors, interfaces, goroutines | Very low for TypeScript users | High: many conventions |
| Hooks and background work | Goroutines in the same process | Needs a separate worker | Queues and scheduler built in, as separate processes |

**Second round: GraphQL research and spikes**
([research note](../../Bootstrap/docs/backend/GraphQL.research.md),
[snippets](../../Bootstrap/spikes/backend-graphql/)). The same three snippets in each stack:

1. a minimal server with GraphiQL;
2. a `createWorkflow` mutation that returns a typed validation error;
3. a bearer token passed into the GraphQL context, plus an OAuth callback route.

`smoke.sh` runs the same checks against each.

| Stack | Snippets run | Note from the research |
| --- | --- | --- |
| TypeScript: Fastify + Yoga + Pothos | Yes | Schema printed from the code in two lines; no-hash Nix builder for npm |
| Next.js (backend-only) + Yoga + Pothos | Yes | Same library as above; long-running work must leave the request server |
| Go: gqlgen | Yes | Schema-first: a mismatch is a compile error; `vendorHash` to update on each dependency change |
| Java: Spring for GraphQL | Yes | Schema inspection reports mismatches; Gradle or Maven hashes in Nix |
| Python: Strawberry + FastAPI | Yes | Still 0.x with frequent breaking releases |
| C#, PHP (Lighthouse), Elixir (Absinthe) | No | Written, not executed |

## Criteria

The backend criteria and weights of [`CRITERIA.md`](../../Bootstrap/decision/CRITERIA.md), read as the two
ADRs revise them:

- *OpenAPI and contract-test tooling* is read as **GraphQL contract-test tooling** (ADR-0001);
- the Docker gate and the Docker-based measurements become **Nix** ones (ADR-0002).

Security is scored through *Ecosystem* (maintained OAuth 2.0 and OIDC libraries) and through the cost of
the GraphQL hardening every candidate needs: query depth and cost limits, error masking, GraphiQL turned
off or protected in production.

## Decision

To be written by the team right after the meeting: the chosen stack, the scores, the two criteria that
drove it, and the cost the team knowingly accepts.
