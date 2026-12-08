# Choosing a GraphQL-only backend for the AREA project

*Research date: 2026-11-30. All versions and dates were read from the package registries on that day (npm, PyPI, Maven Central, NuGet, proxy.golang.org, Hex, crates.io, Packagist, RubyGems) and from the nixpkgs-unstable channel. Every factual claim links to its source (the links are reference-style, defined in [§11 Sources](#11-sources)). Opinions are kept apart under **Assessment (judgement)** headings. Side-by-side code for the finalists is in [§8](#8-parallel-code-snippets). The runnable scratch projects are in [`Bootstrap/spikes/backend-graphql/`](../../spikes/backend-graphql/).*

> **Corrected since the research date.** Three statements below no longer hold; the text is kept as it
> was read on 2026-11-30.
>
> - *gqlgen mismatches "become compile errors"* (§1): regeneration writes `panic("not implemented")`
>   stubs that compile, so a build alone proves no match. CI also checks that regeneration leaves no diff
>   and no stub ([#26](https://github.com/Holo-Org/Area/issues/26)).
> - *Apollo Kotlin for Android* (§6.1, §6.2): the Android client is the Vue web client packaged with
>   Capacitor, so both clients use GraphQL Code Generator
>   ([selection-frontend.md](../../../docs/plan/selection-frontend.md)).
> - *GraphiQL "in development"* (§6.1): introspection and GraphiQL stay on in production, bounded by the
>   endpoint's limits ([#75](https://github.com/Holo-Org/Area/issues/75)).

---

## 1. TL;DR: one pick per situation

The deciding factors are: a small team that has to learn fast and review each other's code; a committed `schema.graphql` that CI can check against the code; a few plain HTTP routes next to `/graphql`; reliable background workers; and **Nix as the build and deploy system**. Docker is out of scope for this project.

| Situation | Pick | Why (1–3 lines) |
|---|---|---|
| **Team strongest in TypeScript** | **GraphQL Yoga + Pothos** (code-first) on **Fastify** (or Hono). Workers: pg-boss or BullMQ | Yoga ships GraphiQL, SSE subscriptions, error masking and a `/health` route ([Yoga GraphiQL][yoga-graphiql], [subscriptions][yoga-subs], [masking][yoga-mask], [health][yoga-health]). Pothos resolvers are plain, explicit TS, and the schema prints to SDL in 2 lines ([Pothos printing][pothos-print]). Fastify integration is documented by the Yoga maintainers ([Yoga+Fastify][yoga-fastify]). Nix: `buildNpmPackage` with `importNpmLock` needs no hash ([nixpkgs manual][nixman]). |
| **Same framework/language for the web client and the server** | **Next.js, as a separate backend-only app** (Yoga in a Route Handler) + a **separate worker process** for hooks | Yoga documents the Next.js Route Handler setup ([Yoga+Next][yoga-next]). Route Handlers are plain Web `Request`/`Response` handlers, so OAuth callbacks and webhooks are trivial ([Next Route Handlers][next-rh]). Weak points: WebSockets need a custom server ([Yoga+Next][yoga-next]), and long-running pollers should not live inside the request server (see §5.1). No other meta-framework clearly beats Next.js here (§5.2). |
| **Team strongest in Go** | **gqlgen** (schema-first + codegen) on **net/http** (Gin works too). Workers: River (Postgres) | Schema-first, type-safe and code-generated ([gqlgen][gqlgen-home]). Mismatches between schema and resolvers become compile errors, so drift shows up in a plain diff. Nix friction: `vendorHash` must be updated whenever `go.sum` changes ([nixpkgs manual][nixman]). |
| **Team strongest in Java/Kotlin** | **Spring for GraphQL** on Spring Boot (schema-first, annotated controllers) | Its *schema mapping inspection* reports unmapped fields, arguments and nullness mismatches, which is exactly the "code vs contract" test the subject asks for ([Spring inspection][spring-inspect]). GraphiQL is built in ([Boot GraphQL][boot-graphql]). Nix: Gradle needs a recorded `deps.json` (mitm-cache) and Maven an `mvnHash`; both add friction on every dependency change ([nixpkgs manual: Gradle, Maven][nixman]). |
| **Team strongest in C#** | **Hot Chocolate** on ASP.NET Core | Has a `schema export` command for CI ([HC CLI][hc-cli]), typed domain errors through mutation conventions ([HC mutations][hc-mut]), DataLoader ([HC DataLoader][hc-dl]), subscriptions over WebSocket/SSE ([HC subs][hc-subs]), and an IDE plus SDL download endpoint ([HC endpoints][hc-endpoints]). Nix: `buildDotnetModule` with a generated `deps.json` ([nixman][nixman]). |
| **Team strongest in Python** | **Strawberry** (code-first) + **FastAPI**; if you insist on schema-first, **Ariadne** | Strawberry provides `GraphQLRouter` for FastAPI, GraphiQL, DataLoader, subscriptions and `strawberry export-schema` ([FastAPI][straw-fastapi], [export][straw-export]). Caveat: still 0.x with frequent breaking releases ([breaking changes][straw-breaking]). Nix: uv2nix is a community tool; poetry2nix is unmaintained ([uv2nix][uv2nix], [poetry2nix][poetry2nix]). |
| **Team strongest in PHP** | **Laravel + Lighthouse** (schema-first SDL + directives) | `lighthouse:validate-schema` and `lighthouse:print-schema` commands ([Lighthouse commands][lh-commands]). Laravel ships queues, a scheduler and Socialite for OAuth ([queues][laravel-queues], [scheduling][laravel-sched], [Socialite][laravel-socialite]). Directives hide a lot of behaviour ("magic"). Nix: `php.buildComposerProject2` with `vendorHash` ([nixman][nixman]). |
| **Strict schema-first** | **gqlgen** (Go) or **Spring for GraphQL** (JVM). In TS: Yoga + GraphQL Code Generator `typescript-resolvers` / server preset | The `.graphql` file is the source of truth, and the toolchain fails when the code does not match it (§6.2). |
| **Maximum learning in a new language** | **Elixir: Phoenix + Absinthe + Oban** | Absinthe has SDL export (`mix absinthe.schema.sdl`), Dataloader and subscriptions over Phoenix channels ([sdl task][abs-sdl], [dataloader][abs-dl], [subs][abs-subs]). Oban covers jobs and cron ([Oban][oban-docs], [Cron][oban-cron]). It is a steep but coherent stack. Nix: `mixRelease` + `fetchMixDeps` (hash), or mix2nix ([nixman][nixman]). Runner-up: **Rust + async-graphql + axum**, which has the smoothest Nix story (`importCargoLock` needs no hash, [nixman][nixman]) and the steepest learning curve. |

**What Nix changed in these picks (judgement):** dependency-hash churn is a daily cost for a team of 4 that iterates fast. Ecosystems with a **hash-free, lockfile-driven** builder (npm via `importNpmLock`, Rust via `importCargoLock`, Python via the community uv2nix) are the most comfortable. Ecosystems that need a **fixed-output hash or a regenerated deps file** on every dependency change (Go `vendorHash`, Gradle `deps.json`, Maven `mvnHash`, Composer `vendorHash`, Mix `fetchMixDeps`, NuGet `deps.json`, sbt) add a small but recurring step. This reinforces TypeScript. It slightly penalises JVM/Gradle and Elixir, though it never disqualifies them. Bun (Elysia) needs the community `bun2nix`, because the nixpkgs manual has no Bun builder (§7).

---

## 2. Scope note

### 2.1 Routers are not GraphQL frameworks
Gin, Fastify, Express, Elysia, FastAPI, Hono, etc. are **HTTP routers or host frameworks**. The real choice is the **GraphQL library** (Yoga, Apollo Server, Mercurius, gqlgen, Strawberry...) and how well it attaches to the router. Both axes are evaluated: libraries in §3–§4, routers in the compatibility matrix (§3.2). Example: gqlgen's own Gin recipe just wraps gqlgen's `http.Handler` in a Gin handler ([gqlgen+Gin][gqlgen-gin]). Yoga is a WHATWG-fetch handler that can be adapted to any environment ([Yoga other envs][yoga-other]).

### 2.2 Excluded: database-generated GraphQL APIs
Hasura, PostGraphile, Supabase `pg_graphql`, Grafbase and similar tools generate the GraphQL API from the database schema. They are out of scope because the project's real work is business logic: OAuth token handling, hook runners, workflow validation, key-path data mapping, deduplication. A generated CRUD API would replace the part the team is supposed to design and write, and the business rules would end up in database functions or webhooks around the generator. Only stacks where the team **writes the resolvers** are considered.

### 2.3 Full-stack frameworks: allowed as a *backend-only app*
The subject "strongly discourages" full-stack frameworks because a single codebase blurs the client/server boundary. The team's interpretation, which this report adopts: **what is discouraged is front-end and back-end living in the same app**. A monorepo with **two separate apps** is acceptable if they communicate **only through the public GraphQL API**. Example: a backend-only Next.js (or Nuxt/SvelteKit/...) app that serves `/graphql` plus a few plain routes, next to a separate web-client app. This applies to every framework in this report, including Laravel, Rails, Phoenix and Django, which are also "full-stack" by origin and are used here as backend-only apps.

**Reusable defence paragraph (generalised):**
> *We use [framework] strictly as an HTTP server framework for a backend-only application. The server lives in its own app (`apps/server`) with its own build, its own Nix package and its own deployment unit. The web client is a separate app (`apps/web`), and the Android client is a third. The web client never imports server code and never uses the framework's server-side features (server components, server actions, loaders that touch the database, shared in-process modules). It talks to the server exactly like the mobile client does: over HTTP, through the public GraphQL endpoint described by the committed `schema.graphql`. The client/server boundary is therefore the same as with any standalone backend framework, and it is enforced by tooling (below), not just by convention.*

**Guardrails that keep the boundary honest (judgement, with tooling references):**
- Separate packages in the monorepo (`apps/server`, `apps/web`, `packages/graphql-client`), each with its own `package.json`/lockfile entry and its own Nix derivation and service.
- An ESLint `no-restricted-imports` rule in `apps/web` that forbids importing from `apps/server/**` or any server-only package ([ESLint rule][eslint-nri]). Mirror it in `apps/server`.
- The web client's only server dependency is the **generated** GraphQL client, built by GraphQL Code Generator from the committed `schema.graphql` ([Codegen schema field][codegen-schema]).
- The backend app contains no pages: it serves only `/graphql`, GraphiQL and the residual plain routes (§6.4). The web app has no Route Handlers / server actions that touch business logic.
- CI job: "web builds with server package absent". Build `apps/web` in its own Nix derivation whose source excludes `apps/server`.

---

## 3. Comparison tables

### 3.1 Main table (GraphQL libraries)

Legend: **SF** = schema-first, **CF** = code-first. "Nix" = how a routine "add a dependency" change works in the nixpkgs builder for that ecosystem (details in §7). Versions are the latest **stable** release found on 2026-11-30.

| Library | Lang | SF/CF | Latest stable (date) | GraphiQL | SDL export / schema test | DataLoader | Subscriptions | Maintenance signal | Nix (add-a-dep friction) |
|---|---|---|---|---|---|---|---|---|---|
| GraphQL Yoga | TS | Either (bring schema; `createSchema` = SF) [yoga-ctx] | [6.1.1 (2026-11-23)][npm-yoga] | Built in, dev only by default [yoga-graphiql] | `printSchema` from graphql-js (any CF builder) | via Envelop/`dataloader` (no built-in) | SSE default, graphql-ws option [yoga-subs] | Releases weekly-ish; alpha 2026-11-28 [npm-yoga] | npm: `importNpmLock` = no hash [nixman] |
| Apollo Server | TS | Either | [5.5.2 (2026-11-11)][npm-apollo] | Apollo Sandbox (non-prod) [apollo-landing] | `printSchema` | external `dataloader` | **No built-in**; add graphql-ws, not with `startStandaloneServer` [apollo-subs] | v5 GA, no EOL date; v4 EOL 2026-01-26 [apollo-versions] | npm |
| Mercurius | TS (Fastify) | SF (SDL + resolvers) | [16.13.0 (2026-11-25)][npm-mercurius] | `graphiql` option [merc-opts] | `printSchema` | **Built-in loaders** [merc-readme] | Built in [merc-readme] | Active [npm-mercurius] | npm |
| Pothos | TS | CF | [@pothos/core 4.18.1 (2026-11-20)][npm-pothos] | via server (Yoga) | `printSchema` → `schema.graphql` [pothos-print] | plugin [pothos-dl] | via server | 10 core releases in 2026 [npm-pothos] | npm |
| NestJS GraphQL | TS | **Both** [nest-qs] | [@nestjs/graphql 14.2.2 (2026-11-26)][npm-nestgql] | GraphiQL (non-prod default) [nest-qs] | CF: `autoSchemaFile` / `GraphQLSchemaBuilderModule` [nest-sdl]; SF: generates TS typings [nest-qs] | via `dataloader` (manual) | graphql-ws [nest-subs] | v14 removed Playground and subscriptions-transport-ws [nest-qs][nest-subs] | npm |
| TypeGraphQL | TS | CF | **No stable since [1.1.1 (2020-11-04)][npm-tgql]**; `latest` tag = 2.0.0-rc.3 (2026-02-08) | via server | `emitSchemaFile` (not verified) | – | via server | v2 in RC since 2024 [npm-tgql] | npm |
| Nexus | TS | CF | [1.3.0 (2022-03-05)][npm-nexus], no release since | – | – | – | – | **Effectively unmaintained** (no npm release in 4.5 years) | – |
| Elysia GraphQL plugin | TS (Bun) | SF (Yoga typeDefs, typed by Mobius) [elysia-yoga] | [@elysia/graphql-yoga 1.4.1 (2026-04-23)][npm-elysia-yoga] | Yoga GraphiQL [elysia-yoga] | `printSchema` | via Yoga | Unknown / not documented | Plugin last released 2026-04 | **Bun: no nixpkgs builder; community bun2nix** [bun2nix] |
| gqlgen | Go | **SF + codegen** [gqlgen-home] | [v0.17.98 (2026-10-22)][go-gqlgen] | `playground.Handler` serves GraphiQL (also Apollo Sandbox, Altair) [gqlgen-pg] | `gqlgen generate` + `git diff --exit-code` + `go build` | documented (dataloadgen) [gqlgen-dl] | WebSocket transport [gqlgen-subs] | Still 0.x; frequent releases | `buildGoModule` `vendorHash` update per change [nixman]; alt. gomod2nix [gomod2nix] |
| graph-gophers/graphql-go | Go | SF (no codegen) | [v1.11.2 (2026-11-29)][go-ggo] | Not built in | Schema parsed at startup with "schema type-checking against resolvers" [ggo-readme] | not built in | yes (sample WS transport) [ggo-readme] | Active | as gqlgen |
| Spring for GraphQL | Java/Kotlin | **SF** (+ annotated controllers) [spring-ctrl] | [2.1.0 (2026-11-19)][mvn-spring-graphql] (Boot [4.2.0, 2026-11-19][mvn-boot]) | `/graphiql`, off by default; `spring.graphql.graphiql.enabled` [boot-graphql] | **Schema mapping inspection report** [spring-inspect]; `/graphql/schema` printer [boot-graphql] | `@BatchMapping` [spring-ctrl] | WebSocket + SSE [spring-transports] | Spring/Broadcom project, regular releases | Gradle `deps.json` (mitm-cache) or Maven `mvnHash` [nixman] |
| Netflix DGS | Java/Kotlin | SF + Gradle codegen [dgs-codegen] | [12.1.1 (2026-11-11)][mvn-dgs] | via Spring for GraphQL | codegen from schema | yes (via Spring GraphQL) | yes | Now built on Spring for GraphQL internally [dgs-spring] | Gradle (recommended by DGS [dgs-home]) |
| Quarkus SmallRye GraphQL | Java | CF (annotations) | [quarkus-smallrye-graphql 4.0.1 (2026-11-25)][mvn-quarkus] | GraphiQL at `/q/graphql-ui/`, dev/test by default [quarkus-gql] | Schema served at `/graphql/schema.graphql` [quarkus-gql] | batch `@Source List<>` [quarkus-gql] | `@Subscription` + `Multi` over WebSocket [quarkus-gql] | Red Hat project, regular releases | Maven/Gradle (as above) |
| graphql-kotlin | Kotlin | CF (reflection, `toSchema`) [gk-gen] | [11.0.0 (2026-10-07)][mvn-gk] | `/graphiql` [gk-spring] | `/sdl` endpoint [gk-spring] | yes (not verified here) | `/subscriptions` [gk-spring] | Expedia; major release 2026-10 | Gradle |
| Hot Chocolate | C# | CF (implementation-first + descriptor code-first) [hc-schema] | [16.7.8 (2026-11-30)][nuget-hc] | **Nitro** IDE (not GraphiQL) [hc-endpoints] | `dotnet run -- schema export --output schema.graphql` [hc-cli]; `?sdl` endpoint [hc-endpoints] | built in [hc-dl] | WebSocket/SSE, in-memory/Redis/NATS/Postgres [hc-subs] | ChilliCream; 16.8 previews ongoing [nuget-hc] | `buildDotnetModule` + `deps.json` via `fetch-deps` [nixman] |
| GraphQL.NET | C# | **Both** [gqlnet-intro] | [8.8.5 (2026-08-18)][nuget-gqlnet] | `GraphQL.Server.Ui.GraphiQL` [gqlnet-server] | `schema.Print()` [gqlnet-mig8] | `GraphQL.DataLoader` [gqlnet-dl] | graphql-ws + legacy protocol [gqlnet-server] | Community; slower cadence | as HC |
| Strawberry | Python | CF (dataclasses/type hints) [straw-intro] | [0.341.3 (2026-11-23)][pypi-straw] | GraphiQL default (`graphql_ide`) [straw-fastapi] | `strawberry export-schema ... --output schema.graphql` [straw-export] | built in [straw-dl] | WS / multipart / SSE [straw-subs] | Very active; **frequent breaking changes in 0.x** [straw-breaking] | uv2nix (community) [uv2nix] |
| Ariadne | Python | **SF** [ariadne-readme] | [1.1.1 (2026-10-07)][pypi-ariadne] | Built-in GraphiQL explorer [ariadne-readme] | SDL files are the source; binding to an undefined field raises `ValueError` [ariadne-objects] | docs page [ariadne-dl] | yes [ariadne-readme] | Mirumee; 1.x | uv2nix |
| Graphene | Python | CF | [3.4.3 (2024-11-09)][pypi-graphene] | via integrations | `schema` print | – | – | **No release for 2 years**; README asks for contributors [graphene-readme] | – |
| Lighthouse | PHP (Laravel) | **SF + directives** | [v6.77.0 (2026-11-30)][pk-lighthouse] | `mll-lab/laravel-graphiql` (recommended add-on) [lh-install] | `lighthouse:validate-schema`, `lighthouse:print-schema --write` [lh-commands] | relation batching built in [lh-n1] | Pusher / Laravel Echo drivers [lh-subs] | Very active | `buildComposerProject2` `vendorHash` [nixman] |
| webonyx/graphql-php | PHP | Either (low level) | [v15.43.0 (2026-11-30)][pk-gqlphp] | no | `SchemaPrinter` (not verified) | deferred (not verified) | no | Active | as Lighthouse |
| graphql-ruby | Ruby (Rails) | CF (classes) | [2.6.16 (2026-11-17)][gem-graphql] | graphiql-rails added by installer [gqlrb-readme] | `rake graphql:schema:dump` → `to_definition` [gqlrb-rake] | `GraphQL::Dataloader` [gqlrb-dl] | ActionCable [gqlrb-cable] | Very active (weekly releases) | `bundlerEnv` + bundix `gemset.nix` [nixman] |
| Absinthe | Elixir (Phoenix) | CF (macro DSL); SDL import exists | [1.12.0 (2026-09-02)][hex-absinthe] | `Absinthe.Plug.GraphiQL` [abs-graphiql] | `mix absinthe.schema.sdl` [abs-sdl] | Dataloader [abs-dl] | Phoenix channels (`absinthe_phoenix`) [abs-subs] | Active | `mixRelease` + `fetchMixDeps` hash or mix2nix [nixman] |
| async-graphql | Rust | CF (macros) | [7.2.1 (2026-01-20)][crates-agql]; 8.0.0-rc.5 (2026-04-21) | `GraphiQLSource` [agql-readme] | `schema.sdl()` [agql-sdl] | built in [agql-dl] | yes (Stream) [agql-subs] | 8.0 in RC since early 2026 | **`importCargoLock`: no hash** [nixman] |
| Juniper | Rust | CF (macros) | [0.18.0 (2026-10-30)][crates-juniper] | embedded GraphiQL in integrations [juniper-readme] | – | – | yes (juniper_graphql_ws) | Active again (0.17→0.18 in 2026) | as above |
| Caliban | Scala | CF (derived at compile time); SF codegen available [caliban-schema] | [3.2.1 (2026-11-06)][mvn-caliban] | via adapters | `api.render` [caliban-docs] | ZQuery batching (not verified) | yes | Active | sbt: community sbt-derivation, hash per change [sbt-deriv] |

**Full-stack frameworks used as backend-only apps** (details in §5):

| Framework | Latest stable (date) | Documented GraphQL integration | Plain HTTP routes | Long-running work | Nix |
|---|---|---|---|---|---|
| Next.js | [16.4.6 (2026-11-09)][npm-next] | Yoga (Guild-maintained guide) [yoga-next]; Apollo via community `@as-integrations/next` [apollo-integrations] | Route Handlers (Web Request/Response) [next-rh] | `instrumentation.ts` `register()` runs once per server start [next-instr]; `after()` bound by route max duration [next-after] | npm; `output: 'standalone'` [next-output] |
| Nuxt (Nitro) | [nuxt 4.7.1 (2026-11-30)][npm-nuxt]; [nitropack 2.14.0 (2026-11-23)][npm-nitropack] | Apollo via community `@as-integrations/h3` [apollo-integrations]; no Yoga guide found | `server/api`, `server/routes` [nuxt-server] | Runtime plugins run once at startup [nitro-plugins]; tasks **experimental** [nitro-tasks] | npm |
| SvelteKit | [@sveltejs/kit 3.4.1 (2026-11-25)][npm-svelte] | Yoga guide (`+server.ts`) [yoga-svelte] | `+server` files [svelte-routing] | hooks module code runs at startup [svelte-hooks]; adapter-node graceful shutdown [svelte-node] | npm |
| React Router (framework mode) | [react-router 8.5.3 (2026-11-24)][npm-rr] | None found | Resource routes ("webhooks" listed as a use case) [rr-resource] | Unknown / not documented | npm |
| SolidStart | [@solidjs/start 2.2.4 (2026-11-30)][npm-solid] | Docs example uses plain `graphql` lib in an API route [solid-api] | API routes exporting `GET`/`POST` [solid-api] | Unknown | npm |
| TanStack Start | [@tanstack/react-start 1.170.0 (2026-11-28)][npm-tanstack] | None found | Server routes [tanstack-sr] | Unknown | npm |
| AdonisJS | [@adonisjs/core 7.7.2 (2026-11-30)][npm-adonis] | Yoga guide via community `@foadonis/graphql` [1.2.1, 2026-09-14][npm-foadonis] [yoga-adonis] | `start/routes.ts` router [adonis-routing] | Not verified | npm |

### 3.2 Router / host framework × GraphQL library compatibility matrix

"First-party" = written or maintained by the GraphQL library's own team or the router's own team. "Community" = third party, explicitly not supported by the library vendor.

| Router / host | GraphQL integrations (status, version, date) | Glue for a minimal setup | GraphiQL via integration | Auth context → resolvers | Subscriptions through it | Plain routes next to `/graphql` |
|---|---|---|---|---|---|---|
| **Express** [5.3.0, 2026-10-09][npm-express] | Apollo: **first-party** `@as-integrations/express5` [1.1.2, 2025-07-17][npm-as-express5] [apollo-integrations]; Yoga: documented [yoga-express] | `app.use('/graphql', expressMiddleware(server))` / `app.use(yoga.graphqlEndpoint, yoga)` | Apollo Sandbox / Yoga GraphiQL | Context function receives `req` (Passport etc. run before) | Apollo: separate graphql-ws server [apollo-subs]; Yoga: SSE | Trivial (normal Express routes) [express-routing] |
| **Fastify** [5.12.8, 2026-11-02][npm-fastify] | **Mercurius** (Fastify-native plugin) [merc-readme]; Yoga documented [yoga-fastify]; Apollo **community** `@as-integrations/fastify` [3.1.0, 2025-10-10][npm-as-fastify] | `app.register(mercurius, {schema, resolvers, graphiql:true})` or a `route()` calling `yoga.handleNodeRequestAndResponse` [yoga-fastify] | Mercurius `graphiql` option [merc-opts]; Yoga GraphiQL | Mercurius `context(request, reply)` [merc-opts]; Yoga gets `req`/`reply` as server context [yoga-fastify] | Mercurius built-in [merc-readme]; Yoga SSE | Trivial [fastify-routes] |
| **Hono** [4.13.23, 2026-11-26][npm-hono] | `@hono/graphql-server` [0.7.1, 2026-10-28][npm-hono-gql] (Hono middleware repo; plain graphql-js, declares `graphql ^16.5.0` [hono-gql-pkg]); Yoga via generic `yoga.fetch` adapter [yoga-other] | `app.use('/graphql', graphqlServer({schema, rootResolver, graphiql:true}))` [hono-gql-readme] | `graphiql: true` [hono-gql-readme] | `rootResolver(c)` receives Hono context [hono-gql-readme] | Not in `@hono/graphql-server` (no subscription code in source) [hono-gql-src]; Yoga SSE via fetch (judgement) | Trivial |
| **Elysia** [1.4.32, 2026-11-11][npm-elysia] | `@elysia/graphql-yoga`, `@elysia/apollo` (Elysia team) [elysia-yoga] [elysia-apollo] | `.use(yoga({typeDefs, resolvers}))` [elysia-yoga] | Yes (Yoga) [elysia-yoga] | `context` option [elysia-yoga-md] | Unknown | Trivial |
| **NestJS** [@nestjs/core 12.6.3][npm-nestcore] | Drivers: `@nestjs/apollo`, `@nestjs/mercurius` (Nest team) [npm-nestgql]; `@graphql-yoga/nestjs` (Guild) [5.1.1, 2026-11-23][npm-yoga-nest] [yoga-nest] | `GraphQLModule.forRoot({driver, autoSchemaFile})` | GraphiQL [nest-qs] | Guards/interceptors shared with REST [nest-other] | graphql-ws [nest-subs] | Controllers next to resolvers |
| **Next.js** (backend app) | Yoga guide [yoga-next]; Apollo community [apollo-integrations] [npm-as-next] | `app/api/graphql/route.ts` exporting `GET/POST/OPTIONS` [yoga-next] | Yoga GraphiQL | Yoga context from `Request`; Apollo `context(req,res)` [as-next-readme] | WS **not** in Route Handlers, custom server needed [yoga-next] | Route Handlers [next-rh] |
| **Nuxt / Nitro** | Apollo community `@as-integrations/h3` [3.0.0, 2026-11-20][npm-as-h3] [apollo-integrations] | event handler in `server/` | Apollo Sandbox | h3 event | Nitro has WebSocket support (CrossWS) [nitro-ws]; no GraphQL-over-WS integration documented | `server/routes` [nuxt-server] |
| **SvelteKit** | Yoga guide [yoga-svelte] | `src/routes/api/graphql/+server.ts` exporting GET/POST/OPTIONS [yoga-svelte] | Yoga GraphiQL | `createYoga<RequestEvent>` [yoga-svelte] | Unknown | `+server` endpoints [svelte-routing] |
| **React Router / SolidStart / TanStack Start** | No first-party GraphQL integration found; SolidStart docs show raw `graphql` [solid-api] | Resource/API/server route forwarding to a fetch-based server (judgement: Yoga) | Via Yoga | Request object | Unknown | Resource routes [rr-resource] / API routes [solid-api] / server routes [tanstack-sr] |
| **AdonisJS** | `@foadonis/graphql` (community, Yoga driver, code-first) [yoga-adonis] | per its guide | Yoga | Adonis HTTP context | Unknown | Router [adonis-routing] |
| **net/http (Go)** | gqlgen `handler` is an `http.Handler` [gqlgen-pg]; graphql-go `relay.Handler` [ggo-readme] | `http.Handle("/query", srv)` | `playground.Handler` (GraphiQL) [gqlgen-pg] | middleware puts user in `context.Context` [gqlgen-auth] | gqlgen WS transport [gqlgen-subs] | Trivial |
| **Gin** [v1.12.0, 2026-02-28][go-gin] | No Gin-specific package; gqlgen recipe [gqlgen-gin] | wrap `h.ServeHTTP(c.Writer, c.Request)` [gqlgen-gin] | `playground.Handler` [gqlgen-gin] | Needs `GinContextToContextMiddleware` [gqlgen-gin] | Via gqlgen WS (not Gin-specific, unverified) | Trivial |
| **Spring Boot** | Spring for GraphQL starter (first-party) [boot-graphql]; DGS on top [dgs-spring] | starter + `.graphqls` in `resources/graphql` [boot-graphql] | `/graphiql` [boot-graphql] | Spring Security context propagation to data fetchers [spring-security] | WS + SSE [spring-transports] | `@RestController` next to GraphQL (GraphQL `RouterFunction` has `@Order(0)`) [boot-graphql] |
| **Quarkus** | SmallRye GraphQL extension (first-party) [quarkus-gql] | annotate `@GraphQLApi` class | `/q/graphql-ui/` [quarkus-gql] | Quarkus security (not verified) | WebSocket [quarkus-gql] | REST endpoints alongside |
| **Ktor** | `graphql-kotlin-ktor-server` (Expedia) [gk-ktor] | Ktor plugin | yes (not verified for Ktor) | – | – | Ktor routes |
| **ASP.NET Core** | Hot Chocolate `MapGraphQL()` [hc-endpoints]; GraphQL.NET server [8.3.3, 2025-11-17][nuget-gqlnet-server] | `builder.AddGraphQL().AddQueryType<Query>(); app.MapGraphQL();` [hc-cli] | Nitro (HC) / GraphiQL package (GraphQL.NET) | `ClaimsPrincipal` available in resolvers [hc-authn]; `@authorize` uses ASP.NET policies [hc-authz] | WS/SSE [hc-subs] | Minimal APIs / controllers |
| **FastAPI** [0.165.0, 2026-11-18][pypi-fastapi] | Strawberry `GraphQLRouter` (first-party) [straw-fastapi]; Ariadne FastAPI integration [ariadne-fastapi] | `app.include_router(GraphQLRouter(schema), prefix="/graphql")` [straw-fastapi] | `graphql_ide` default GraphiQL [straw-fastapi] | `context_getter` is a FastAPI dependency (`Depends`) [straw-fastapi] | `subscription_protocols` (graphql-transport-ws) [straw-fastapi] | Trivial |
| **Django** [6.1.3, 2026-11-03][pypi-django] | strawberry-graphql-django [0.99.0, 2026-11-28][pypi-straw-django]; Ariadne Django integration [ariadne-readme]; graphene-django [3.2.3, 2025-03-13][pypi-graphene-django] | URL route to view | yes | Django request/user | Channels (not verified) | Django views |
| **Laravel** [v13.44.1, 2026-11-24][pk-laravel] | Lighthouse (first-party to Laravel ecosystem, not Laravel team) [lh-install] | `composer require nuwave/lighthouse` + `schema.graphql` | add-on [lh-install] | Laravel guards (not verified) | Pusher/Echo [lh-subs] | `routes/web.php` |
| **Rails** [8.1.4.1, 2026-11-04][gem-rails] | graphql-ruby installer generator [gqlrb-readme] | `rails generate graphql:install` [gqlrb-readme] | graphiql-rails [gqlrb-readme] | `context:` hash from controller | ActionCable [gqlrb-cable] | Rails routes |
| **Phoenix** [1.8.17, 2026-11-20][hex-phoenix] | absinthe_plug [1.5.10, 2026-05-16][hex-absinthe-plug], absinthe_phoenix [2.0.6, 2026-10-27][hex-absinthe-phoenix] | `forward "/api", Absinthe.Plug` | `Absinthe.Plug.GraphiQL` [abs-graphiql] | Plug conn → context | Phoenix channels [abs-subs] | Phoenix router |
| **Axum** [0.8.9, 2026-04-14][crates-axum] | `async-graphql-axum` [7.2.1][crates-agql-axum]; `juniper_axum` [0.4.0, 2026-10-30][crates-juniper-axum] | Router route to `GraphQL::new(schema)` (README shows Poem) [agql-readme] | `GraphiQLSource` handler [agql-readme] | request data → `Context` (not verified) | async-graphql subscriptions (axum WS handler not verified) | Trivial |
| **Actix-web** | Juniper pre-built integration [juniper-readme]; async-graphql-actix-web (not verified) | – | Juniper embedded GraphiQL [juniper-readme] | – | – | Trivial |
| **http4s / zio-http / Play / Pekko** | Caliban adapters (first-party), QuickAdapter on zio-http [caliban-adapters] | adapter call | – | – | – | – |

**Router notes (judgement):**
- In every ecosystem, adding plain routes next to `/graphql` is easy. The real differences are (a) whether subscriptions/WebSockets go through the same router, and (b) how much glue it takes to get the authenticated user into the GraphQL context.
- **Fastify + Mercurius** is the most "native" combination in Node (loaders, GraphiQL, subscriptions all in one plugin). **Fastify/Hono + Yoga** is the most portable: the same Yoga code runs on Next.js, SvelteKit, Bun or Hono, so the team keeps its options open.
- **Gin** adds a context-bridging middleware for no GraphQL benefit. Plain `net/http` (Go 1.22+ routing) or chi is simpler. The gqlgen recipe works, though.
- **Hono's own `@hono/graphql-server`** is minimal: no subscriptions and an older graphql-js peer range. Prefer Yoga on Hono.
- **Elysia** adds the Bun/Nix gap (§7). Its plugins are maintained by the Elysia team but were last released in April 2026.

---

## 4. Per-candidate details

### 4.1 TypeScript / JavaScript

#### GraphQL Yoga (The Guild)
**Facts**
- Latest [6.1.1, 2026-11-23][npm-yoga]; canary/alpha builds published on 2026-11-28 [npm-yoga].
- GraphiQL: "By default, GraphiQL is enabled only when in development and served under the /graphql route" [yoga-graphiql].
- Errors: "Yoga automatically masks unexpected errors and prevents leaking sensitive information to clients". Expected errors are thrown as `GraphQLError` with extensions [yoga-mask].
- Subscriptions: SSE quick start, plus a GraphQL-over-WebSocket option via graphql-ws [yoga-subs].
- Context is "constructed for each incoming HTTP request" from the Fetch API `Request` [yoga-ctx].
- Built-in `/health` liveness route and a readiness plugin [yoga-health].
- Integrations documented for Express, Fastify, NestJS, Next.js, SvelteKit, Bun, AdonisJS and a generic fetch adapter [yoga-express][yoga-fastify][yoga-nest][yoga-next][yoga-svelte][yoga-adonis][yoga-other].
- Ecosystem: Envelop plugin system ([@envelop/core 6.0.1][npm-envelop]), OpenTelemetry plugin ([@envelop/opentelemetry 10.0.1, 2026-11-12][npm-envelop-otel]), GraphQL Armor for depth/cost/alias limits ([3.2.1, 2026-11-27][npm-armor]).
- Schema-first typing through GraphQL Code Generator `typescript-resolvers` [codegen-resolvers] or the server preset [codegen-server-preset].

**Assessment (judgement)**: The best general-purpose TS GraphQL server for this team. It is small and explicit, has sane defaults (masking, GraphiQL, health) and runs on any router. It does not dictate how the schema is built, so pair it with Pothos (code-first) or Codegen (schema-first).

#### Apollo Server
**Facts**
- Latest [5.5.2, 2026-11-11][npm-apollo]. Apollo Server 5 has "no planned end-of-life date"; Apollo Server 4 has been EOL since January 26, 2026 [apollo-versions].
- Apollo maintains only the Express integrations. Fastify, Next.js, h3 and others are community-maintained, and "Apollo does not provide official support" for them [apollo-integrations].
- "Apollo Server does not provide built-in support for subscriptions in non-federated graphs", and subscriptions are "not supported by `startStandaloneServer`" [apollo-subs].
- Errors: `errors` array with `extensions.code`; stack traces stripped when `NODE_ENV` is production or test; `formatError` hook [apollo-errors].
- Landing page: embedded Apollo Sandbox in non-production environments [apollo-landing].

**Assessment (judgement)**: Solid and well documented, but for this project it is strictly weaker than Yoga: no built-in subscriptions, only Express is officially supported, and four major versions in about five years.

#### Mercurius (Fastify)
**Facts**: Latest [16.13.0, 2026-11-25][npm-mercurius]. Features: automatic loader integration against N+1, JIT via graphql-jit, subscriptions, federation [merc-readme]. Options include `graphiql`, `loaders`, `context(request, reply)` and `errorFormatter` [merc-opts].
**Assessment (judgement)**: An excellent choice if the team commits to Fastify. Its loaders are the least-boilerplate N+1 solution in Node. It is less portable than Yoga.

#### Pothos (code-first schema builder)
**Facts**: [@pothos/core 4.18.1, 2026-11-20][npm-pothos], with 10 core releases in 2026 [npm-pothos]. The schema prints with `printSchema` into `schema.graphql` [pothos-print]. Plugins: errors (result unions for expected failures) [pothos-errors], dataloader [pothos-dl], scope-auth [pothos-auth].
**Assessment (judgement)**: The most review-friendly TS code-first option. No decorators or reflection, everything is plain function calls with full inference, and the errors plugin gives typed error unions for the contract. The learning curve is moderate (builder generics).

#### NestJS GraphQL
**Facts**: [@nestjs/graphql 14.2.2, 2026-11-26][npm-nestgql]. Supports code-first and schema-first: "Nest offers two ways of building GraphQL applications" [nest-qs]. In schema-first mode Nest generates TS definitions from SDL [nest-qs]. v14 removed Playground (GraphiQL is now the only IDE) [nest-qs] and removed subscriptions-transport-ws [nest-subs]. SDL can be generated without running the app via `GraphQLSchemaBuilderModule` [nest-sdl]. Guards and interceptors work for GraphQL like for REST [nest-other]. Jobs: `@nestjs/schedule` [12.0.4][npm-nest-schedule] and `@nestjs/bullmq` [12.0.2][npm-nest-bullmq] ([scheduling docs][nest-sched], [queues docs][nest-queues]).
**Assessment (judgement)**: It gives the strongest structure out of the box (modules, DI, guards, scheduling, queues), which helps HOWTOCONTRIBUTE.md. The price is decorator "magic" and indirection that juniors find harder to review. A good choice if one team member already knows Nest; otherwise Yoga + Pothos is faster to learn.

#### TypeGraphQL
**Facts**: Last stable [1.1.1, 2020-11-04][npm-tgql]. The npm `latest` tag points to 2.0.0-rc.3 (2026-02-08); rc.4 was published 2026-02-26 [npm-tgql].
**Assessment (judgement)**: Avoid. Depending on a release candidate for a graded project is a risk, and Pothos covers the same need.

#### Nexus
**Facts**: Last npm release [1.3.0 on 2022-03-05][npm-nexus]. No archive notice was found on the README, but there has been no release in about 4.5 years.
**Assessment (judgement)**: Dead for practical purposes. Do not start a project on it.

#### Elysia GraphQL plugins / Hono
See §3.2. **Facts**: `@elysia/graphql-yoga` uses Mobius to infer resolver types from `typeDefs` [elysia-yoga-md]. `@hono/graphql-server` 0.7.1 is a thin graphql-js middleware with GraphiQL [hono-gql-readme].
**Assessment (judgement)**: Elysia is attractive but ties you to Bun, and Bun is the weakest Nix story among JS runtimes (no nixpkgs builder). Hono is a fine router for Yoga.

### 4.2 Go

#### gqlgen
**Facts**: [v0.17.98, 2026-10-22][go-gqlgen]. "gqlgen is based on a Schema first approach", "prioritizes Type safety", "enables Codegen" [gqlgen-home]. Config chooses schema globs and the generated layout [gqlgen-config]. GraphiQL via `playground.Handler`; Apollo Sandbox and Altair handlers also exist [gqlgen-pg]. Dataloader guide [gqlgen-dl], WebSocket subscriptions [gqlgen-subs], complexity limiting extension [gqlgen-complexity]. Errors: resolvers return Go errors, and an error presenter can be customised [gqlgen-errors]. Auth via middleware writing into `context.Context` [gqlgen-auth]. Ecosystem: River [v0.51.2, 2026-11-09][go-river] ([docs][river-docs]), Asynq [v0.26.0][go-asynq], go-oidc [v3.21.0, 2026-09-01][go-oidc], x/oauth2 [go-oauth2].
**Assessment (judgement)**: Probably the best fit of all for the "schema is the contract" argument. The SDL is the input, the generated code is deterministic, and resolver stubs make it obvious where business logic goes. Go is quick to learn and diffs are very explicit. The downsides are the generated-code volume in diffs (keep it in a separate directory and mark it `linguist-generated`) and gqlgen still being 0.x.

#### graph-gophers/graphql-go
**Facts**: [v1.11.2, 2026-11-29][go-ggo]. Minimal API, "schema type-checking against resolvers", subscriptions, OpenTelemetry [ggo-readme].
**Assessment (judgement)**: Simpler than gqlgen but has no codegen, so type mismatches surface at startup instead of at compile time. gqlgen is the better default.

### 4.3 JVM

#### Spring for GraphQL (Spring Boot)
**Facts**: [spring-graphql 2.1.0, 2026-11-19][mvn-spring-graphql]; [Spring Boot 4.2.0, 2026-11-19][mvn-boot]. Schema files are picked up from `src/main/resources/graphql/**` [boot-graphql]. Annotated controllers: `@QueryMapping`, `@SchemaMapping`, `@BatchMapping` [spring-ctrl]. Schema mapping inspection reports unmapped fields, unmapped registrations, unmapped arguments and nullness errors [spring-inspect]. GraphiQL at `/graphiql`, disabled by default (`spring.graphql.graphiql.enabled`), and a schema printer at `/graphql/schema` [boot-graphql]. Transports: HTTP, SSE, WebSocket, RSocket [spring-transports]. Testing via `GraphQlTester` [spring-testing]. Security via Spring Security with context propagation to data fetching [spring-security]. OAuth2/OIDC login [spring-oauth2]; scheduling [spring-sched]. Engine: graphql-java [26.2, 2026-11-13][mvn-graphql-java].
**Assessment (judgement)**: The strongest "contract test" story of any stack (turn the inspection report into a failing test), plus a complete ecosystem (Security OAuth2 client/OIDC, `@Scheduled`, Spring Batch/Quartz). The costs are JVM startup, annotation magic, and a heavier Nix story (Gradle/Maven).

#### Netflix DGS
**Facts**: [12.1.1, 2026-11-11][mvn-dgs]. It "now integrates with Spring for GraphQL internally" [dgs-spring]. Gradle codegen plugin; the Maven plugin is community-maintained [dgs-codegen]. Requires Spring Boot 3 and JDK 17 per its getting-started page [dgs-home].
**Assessment (judgement)**: Choose it only if you want DGS codegen and its annotations. Otherwise plain Spring for GraphQL means one less layer.

#### Quarkus SmallRye GraphQL
**Facts**: [4.0.1, 2026-11-25][mvn-quarkus]. Code-first annotations, schema at `/graphql/schema.graphql`, GraphiQL at `/q/graphql-ui/` (dev/test by default), batching via `@Source List<>`, subscriptions with `Multi` [quarkus-gql]. Scheduler extension [quarkus-sched]; OIDC code flow [quarkus-oidc].
**Assessment (judgement)**: Good dev mode and a code-first design. The community is smaller than Spring's.

#### graphql-kotlin (Expedia)
**Facts**: [11.0.0, 2026-10-07][mvn-gk]. Code-first via `toSchema` and Kotlin reflection [gk-gen]. The Spring server exposes `/graphql`, `/subscriptions`, `/sdl`, `/graphiql` [gk-spring]; a Ktor server plugin also exists [gk-ktor].
**Assessment (judgement)**: The nicest Kotlin code-first option. It is less mainstream than Spring for GraphQL.

### 4.4 .NET

#### Hot Chocolate
**Facts**: [16.7.8, 2026-11-30][nuget-hc]; 16.8.0 previews in progress. Two C# authoring styles, implementation-first and code-first, "both of which produce GraphQL SDL" [hc-schema]. `dotnet run -- schema export --output schema.graphql`, with a proper exit code for CI [hc-cli]. `MapGraphQL()` serves HTTP and WebSockets, the Nitro IDE, and SDL via `?sdl` [hc-endpoints]. Mutation conventions generate payloads with typed domain errors (`[Error]`) [hc-mut]. DataLoader [hc-dl]. Subscriptions over WebSocket/SSE with in-memory/Redis/NATS/Postgres providers [hc-subs]. Authorization through ASP.NET Core policies [hc-authz]. Ecosystem: [Hangfire.Core 1.8.25][nuget-hangfire], [Quartz 4.9.0][nuget-quartz], `IHostedService` background services [aspnet-hosted], OIDC [aspnet-oidc] ([package 11.0.0][nuget-ms-oidc]). Release dates for those three NuGet packages were not checked.
**Assessment (judgement)**: The most feature-complete server here, and the typed-errors convention maps cleanly onto "errors are part of the contract". The source-generator attributes are a moderate amount of magic. The IDE is Nitro rather than GraphiQL, which is fine for the "browsable interface" requirement, but say so in the README.

#### GraphQL.NET
**Facts**: [8.8.5, 2026-08-18][nuget-gqlnet]. "Schema first approach" and "GraphType first approach" [gqlnet-intro]. DataLoader package [gqlnet-dl]. The server package (8.3.3, 2025-11-17) supports graphql-ws and the legacy protocol and ships a GraphiQL UI package [gqlnet-server] [nuget-gqlnet-server]. `schema.Print()` [gqlnet-mig8].
**Assessment (judgement)**: Viable, but more verbose and slower-moving than Hot Chocolate.

### 4.5 Python

#### Strawberry
**Facts**: [0.341.3, 2026-11-23][pypi-straw]. Built on dataclasses and type hints [straw-intro]. FastAPI `GraphQLRouter` with `graphql_ide` (default GraphiQL), `context_getter` as a FastAPI dependency, and `subscription_protocols` [straw-fastapi]. `strawberry export-schema package.module:schema --output schema.graphql` [straw-export]. Built-in DataLoader [straw-dl]. Permission classes [straw-perm]. The docs recommend union result types for expected errors [straw-errors]. Breaking changes were listed for 0.339.0, 0.338.0, 0.328.0 and 0.320.0 in 2026 alone [straw-breaking]. Django integration [straw-django] ([strawberry-graphql-django 0.99.0][pypi-straw-django]). Ecosystem: Celery [5.7.0][pypi-celery], APScheduler [3.11.3][pypi-apscheduler], Procrastinate [3.12.0][pypi-procrastinate], Authlib [1.9.10][pypi-authlib].
**Assessment (judgement)**: The most pleasant Python option and very readable. Pin the version exactly and read the breaking-changes page before each upgrade.

#### Ariadne
**Facts**: [1.1.1, 2026-10-07][pypi-ariadne]. "Schema-first", built-in GraphiQL explorer, subscriptions, ASGI/WSGI with Django/FastAPI/Flask/Starlette integrations, OpenTelemetry extension [ariadne-readme]. Binding a resolver to a field that is not in the schema raises `ValueError("Field ... is not defined on type ...")` [ariadne-objects]. Docs: FastAPI [ariadne-fastapi], dataloaders [ariadne-dl].
**Assessment (judgement)**: The Python pick for strict schema-first. Note that unbound fields fall back to default resolvers, so "code missing for a field" is not caught automatically. Add a test that checks every schema field has a bound resolver.

#### Graphene
**Facts**: Latest [3.4.3, 2024-11-09][pypi-graphene], with no release since. The README says "We are looking for contributors" [graphene-readme].
**Assessment (judgement)**: Do not start new projects on it.

### 4.6 PHP

#### Laravel Lighthouse
**Facts**: [v6.77.0, 2026-11-30][pk-lighthouse] (several releases the same day). `lighthouse:validate-schema`; `lighthouse:print-schema` (with `--write`), because "the root .graphql files do not necessarily contain the whole schema" [lh-commands]. GraphiQL via `mll-lab/laravel-graphiql` [lh-install]. Relationship directives are batched to avoid N+1 [lh-n1]. Subscriptions via Pusher or Laravel Echo [lh-subs]. Errors follow webonyx `ClientAware` [lh-errors]. Ecosystem: Laravel [v13.44.1][pk-laravel] queues/scheduler [laravel-queues][laravel-sched], Socialite [v5.33.0][pk-socialite] [laravel-socialite]. The lighthouse-php.com site was returning HTTP 503 on 2026-11-30, so the docs were read from the GitHub repo instead.
**Assessment (judgement)**: The fastest way to get CRUD-like GraphQL in PHP, but directives (`@belongsTo`, `@paginate`, ...) hide behaviour. For a project graded on business-logic isolation, keep most resolvers as explicit classes. **webonyx/graphql-php** ([v15.43.0][pk-gqlphp]) is the low-level engine underneath; too low-level to use directly here.

### 4.7 Ruby, Elixir, Rust, Scala

- **graphql-ruby** ([2.6.16, 2026-11-17][gem-graphql]): class-based code-first. `rails generate graphql:install` adds graphiql-rails [gqlrb-readme]. `rake graphql:schema:dump` writes the SDL via `to_definition` [gqlrb-rake]. `GraphQL::Dataloader` [gqlrb-dl], ActionCable subscriptions [gqlrb-cable], and an "Errors as Data" guide [gqlrb-errors]. Jobs: Solid Queue [1.7.2][gem-solidqueue], Sidekiq [8.1.7][gem-sidekiq], GoodJob [4.24.1][gem-goodjob]; OIDC: omniauth_openid_connect [0.8.1][gem-omniauth-oidc]. *Judgement:* very mature and productive, but Rails conventions are a lot to learn in parallel with the rest of the project.
- **Absinthe** ([1.12.0, 2026-09-02][hex-absinthe]): see TL;DR. Oban [2.24.2][hex-oban]; OIDC via oidcc [3.9.2][hex-oidcc] / ueberauth_oidcc [0.5.0][hex-ueberauth-oidcc]. *Judgement:* the BEAM's supervision trees suit long-running hook runners, and Oban is excellent. The macro DSL is unfamiliar.
- **async-graphql** ([7.2.1, 2026-01-20][crates-agql]; 8.0.0-rc.5 on 2026-04-21): `schema.sdl()` [agql-sdl], GraphiQL [agql-readme], DataLoader [agql-dl], subscriptions [agql-subs]. Jobs: apalis [1.3.0][crates-apalis]; OIDC: openidconnect [4.1.0][crates-openidconnect]. *Judgement:* the best Rust option. The 8.0 RC has been pending for 7+ months, so stay on 7.x.
- **Juniper** ([0.18.0, 2026-10-30][crates-juniper]): no web server of its own; pre-built Actix/Hyper/Rocket/Warp integrations with GraphiQL, plus axum examples [juniper-readme]. *Judgement:* a less complete feature set than async-graphql.
- **Caliban** ([3.2.1, 2026-11-06][mvn-caliban]): the schema is derived at compile time and can also be generated from a schema file [caliban-schema]; `api.render` prints the SDL [caliban-docs]; adapters for http4s, Play, Pekko, zio-http [caliban-adapters]. *Judgement:* only if someone already knows Scala/ZIO.

---

## 5. Full-stack frameworks as backend-only apps

### 5.1 Next.js (full treatment)
**Facts**
- Latest [16.4.6, 2026-11-09][npm-next].
- Route Handlers "allow you to create custom request handlers for a given route using the Web Request and Response APIs" and support GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS [next-rh]. This covers OAuth callbacks, incoming webhooks (raw body available via `request.text()` on the standard `Request`) and health checks.
- GraphQL: Yoga documents `app/api/graphql/route.ts` exporting `GET`, `POST`, `OPTIONS` [yoga-next]. Apollo is available through the community-maintained `@as-integrations/next` ([4.1.0, 2025-10-28][npm-as-next]), which supports the App Router and passes `req`/`res` to the context function [as-next-readme]. Apollo explicitly does not provide official support for it [apollo-integrations].
- Subscriptions: "WebSockets cannot be used with Next.js API Routes, we therefore have to create a custom Next.js server" [yoga-next]. Whether Yoga's SSE subscriptions work through Route Handlers was **not explicitly documented** (Unknown / could not verify; likely, because Route Handlers return streaming `Response` objects).
- Startup code: `instrumentation.ts` `register()` "will be called once when a new Next.js server instance is initiated" and runs in all runtimes, so Node-only code must be guarded with `NEXT_RUNTIME` [next-instr].
- `after()` runs work after a response, but only "for the platform's default or configured max duration of your route"; it is supported on a Node.js server and not in static export [next-after]. Self-hosting guidance asks platforms to allow a drain period for pending `after()` callbacks on shutdown [next-selfhost].
- `output: 'standalone'` creates `.next/standalone`, which "can then be deployed on its own without installing node_modules" [next-output].
- On serverless/ephemeral platforms, local disk is "non-persistent or unavailable" [next-selfhost].
- Testing: no GraphQL-specific Next.js testing story. Test the Yoga instance directly (Yoga's testing guide: [yoga-testing]) and keep resolvers in framework-independent modules.

**Fit for the AREA server (judgement)**
- **Plain HTTP routes**: excellent.
- **GraphQL endpoint**: fine with Yoga; GraphiQL works out of the box.
- **Hooks / background work**: do **not** run pollers inside the Next.js request server. Run a **separate worker process** from the same package (`apps/server/src/worker.ts`) that uses the same domain modules and a Postgres-backed queue (pg-boss [12.40.0][npm-pgboss], graphile-worker [0.18.0][npm-graphile-worker]) or BullMQ [6.7.10][npm-bullmq] ([docs][bullmq-docs]). Under Nix this becomes two systemd units from one derivation (§7). Starting a scheduler from `instrumentation.ts` is possible under `next start` [next-instr], but it couples job lifetime to web-server restarts. On serverless platforms it would not work at all.
- **Serverless vs `next start`**: target `next start`/standalone on a long-lived host. Serverless deployment is incompatible with in-process pollers.
- **Net**: viable and defensible, at the cost of one extra process and the WebSocket limitation. Choose it mainly for the "one framework across web and server" benefit. If that benefit does not matter to the team, Fastify/Hono + Yoga is simpler.

### 5.2 Other full-stack frameworks (short)
- **Nuxt / Nitro**: Nuxt [4.7.1][npm-nuxt]; Nitro [2.14.0][npm-nitropack] (Nitro 3 RC also published [npm-nitro]). Server routes live in `server/api` and `server/routes`, and Nuxt says not to mix Vue app code into server code [nuxt-server]. Runtime plugins are "executed once during server startup" [nitro-plugins]. Tasks (incl. scheduled) are **experimental** [nitro-tasks]. Cross-platform WebSocket support via CrossWS [nitro-ws]. GraphQL: Apollo via community `@as-integrations/h3` ([3.0.0, 2026-11-20][npm-as-h3]); no Yoga guide was found in Yoga's integration list. *Judgement:* comparable to Next.js. The documented WebSocket support is a plus, but tasks are experimental and the GraphQL integration is community-only. It does not beat Next.js unless the team prefers Vue.
- **SvelteKit**: [3.4.1][npm-svelte]. Yoga guide with `+server.ts` [yoga-svelte]; `+server` files run only on the server [svelte-routing]; hooks modules run at startup [svelte-hooks]; adapter-node builds a standalone Node server with graceful shutdown on SIGTERM [svelte-node]. Subscriptions: Unknown. *Judgement:* it has the cleanest official Yoga path after Next.js. It does not beat Next.js overall.
- **React Router (framework mode; current major is 8)**: [8.5.3][npm-rr]. Resource routes serve "JSON payloads, webhooks, etc." [rr-resource]. No GraphQL integration found. *Judgement:* possible via Yoga's fetch adapter, but no advantage.
- **SolidStart**: [2.2.4, 2026-11-30][npm-solid]. API routes export `GET`/`POST`; the docs' GraphQL example uses raw `graphql` [solid-api]. *Judgement:* no advantage.
- **TanStack Start**: [@tanstack/react-start 1.170.0][npm-tanstack]. Server routes "are meant for HTTP endpoints that need to be called from outside" the app [tanstack-sr]. *Judgement:* no advantage.
- **AdonisJS**: [7.7.2][npm-adonis]. A backend framework more than a meta-framework, with ORM, auth and IoC. GraphQL via community `@foadonis/graphql` (Yoga driver, code-first) [yoga-adonis] [npm-foadonis]. *Judgement:* interesting for a Laravel-like TS experience, but the GraphQL layer is a small community package.

---

## 6. The contract: GraphQL instead of OpenAPI

### 6.1 Reusable "Why the divergence" paragraph
> *The subject asks for an OpenAPI description, a browsable interface, and a test that fails when implementation and description disagree. Our server is GraphQL-only, so we meet the same three goals with GraphQL's native equivalents. **Contract:** the GraphQL schema, committed as `schema.graphql` in SDL and following the GraphQL specification ([spec][gql-spec]), describes every type, query, mutation, subscription, argument and nullability rule, as well as our expected error cases, which are modelled as typed result unions. **Browsable interface:** the server exposes GraphiQL (an in-browser IDE with docs explorer and autocompletion) on the GraphQL endpoint in development. **Conformance test:** CI regenerates or validates the schema from the code and fails if it differs from the committed `schema.graphql`, and a schema-diff step flags breaking changes. Both clients generate their typed API code from the same file (GraphQL Code Generator for the web client, Apollo Kotlin for Android), so a contract change that breaks a client also breaks that client's build. The few endpoints that cannot be GraphQL (OAuth redirects, incoming webhooks, health checks) are listed and documented separately.*

### 6.2 Schema-vs-code test per approach
- **Code-first** (Pothos, Nest code-first, Strawberry, Hot Chocolate, graphql-ruby, Absinthe, async-graphql, graphql-kotlin, Quarkus, Caliban): print the schema in CI and `git diff --exit-code schema.graphql`.
  - Pothos/graphql-js: `printSchema` [pothos-print]; Nest: `GraphQLSchemaBuilderModule` [nest-sdl]; Strawberry: `strawberry export-schema` [straw-export]; Hot Chocolate: `dotnet run -- schema export` [hc-cli]; graphql-ruby: `rake graphql:schema:dump` [gqlrb-rake]; Absinthe: `mix absinthe.schema.sdl` [abs-sdl]; async-graphql: `schema.sdl()` [agql-sdl]; Quarkus: `/graphql/schema.graphql` [quarkus-gql]; graphql-kotlin: `/sdl` [gk-spring]; Caliban: `api.render` [caliban-docs].
  - Sort the output (e.g. `lexicographicSortSchema` in graphql-js) so the diff is stable (judgement).
- **Schema-first**: the file is the source; the test must prove the code implements it.
  - gqlgen: `go run github.com/99designs/gqlgen generate && git diff --exit-code && go build ./...` (generated interfaces fail to compile if resolvers are missing) [gqlgen-home].
  - Spring for GraphQL: assert that the schema-inspection report is empty (unmapped fields/arguments/nullness) [spring-inspect].
  - Lighthouse: `php artisan lighthouse:validate-schema` + `lighthouse:print-schema --write` + diff [lh-commands].
  - Ariadne: binding to a non-existent field raises `ValueError` [ariadne-objects]; add an "every field has a resolver" test (judgement).
  - graph-gophers: resolver type-checking at schema parse time [ggo-readme].
  - TS schema-first: GraphQL Code Generator `typescript-resolvers` / server preset + `tsc --noEmit` [codegen-resolvers][codegen-server-preset].
- **Breaking-change gate** (any stack): GraphQL Inspector `diff` between `main` and the PR's `schema.graphql` lists "breaking, potentially dangerous and safe changes" [inspector-diff] ([CLI 7.0.10][npm-inspector]).
- **Clients**: GraphQL Code Generator loads the schema from a local file [codegen-schema] ([CLI 8.0.0][npm-codegen]); Apollo Kotlin uses a `schema.graphqls` file (or introspection download) [apollo-kotlin-config].

### 6.3 Errors in the contract
- The transport-level `errors` array is defined by the spec; Apollo adds `extensions.code` [apollo-errors]; Yoga masks unexpected errors [yoga-mask].
- **Domain errors belong in the schema as result unions or payload error fields**: Pothos errors plugin [pothos-errors], Hot Chocolate mutation conventions with `[Error]` [hc-mut], graphql-ruby "Errors as Data" [gqlrb-errors], Strawberry's union recommendation [straw-errors], Nest `createUnionType` [nest-unions].
- *Judgement:* use unions for workflow validation failures (e.g. `WorkflowValidationError { nodeId, path, reason }`), so validation-on-save errors are part of the published contract.

### 6.4 Residual plain HTTP routes and how to document them
| Route | Why it can't be GraphQL |
|---|---|
| `GET /auth/oidc/callback` | OIDC redirect from the identity provider (browser redirect with `code`/`state`) |
| `GET /oauth/{service}/callback` | per-service OAuth 2.0 authorization-code redirect |
| `POST /webhooks/{service}` | incoming webhooks; the provider fixes the payload format and the signature header, and signature checks need the raw body |
| `GET /health` (+ `/ready`) | liveness/readiness for systemd/monitoring; Yoga already provides `/health` [yoga-health] |
| *(if needed)* static discovery file | only if a fixed URL is required. Otherwise service discovery is a GraphQL query (`services { actions reactions }`) and versioned through the schema |

*Judgement:* document these in a short `docs/http-routes.md` (method, path, purpose, auth, request/response, error codes), or in a **tiny OpenAPI file covering only these routes**. The second option also partly satisfies the letter of the subject. Mention in the README that the GraphQL endpoint itself follows the GraphQL-over-HTTP draft ([spec draft][gql-over-http]).

---

## 7. Nix friendliness (nixpkgs-unstable)

### 7.1 Toolchain versions in nixpkgs-unstable
Source: the channel's `packages.json` for nixpkgs-unstable at git revision `d9479961b0aad699cf4ab2f6b5b4d8751dabeaea` (channel file last modified 2026-11-29) [nix-channel-rev] [nix-packages-json]. Search UI: [search.nixos.org][nix-search].

| Toolchain | Default attr → version | Other attrs |
|---|---|---|
| Node.js | `nodejs` → 24.22.3 | `nodejs_22` 22.23.5, `nodejs_26` 26.13.1 (`nodejs_latest`) |
| Bun | `bun` → 1.4.4 | – |
| pnpm / Yarn Berry | `pnpm` 12.9.0 / `yarn-berry` 4.19.0 | – |
| Go | `go` → 1.27.4 | `go_1_26` 1.26.11 |
| JDK | `jdk` → 21.0.13.1+2 | `jdk25` 25.0.5.1+2, `jdk17` |
| Gradle / Maven / sbt | `gradle` 8.14.8 (`gradle_9` 9.9.3) / `maven` 3.10.2 / `sbt` 2.1.0 | – |
| .NET SDK | `dotnet-sdk` → 8.0.428 | `dotnet-sdk_10` 10.0.404, `dotnet-sdk_9` 9.0.321, `dotnet-sdk_11` 11.0.100 |
| Python | `python3` → 3.14.10 | `python313` 3.13.18; `uv` 0.13.9 |
| PHP | `php` → 8.5.13 | `php84` 8.4.28; `phpPackages.composer` 2.11.3 |
| Ruby | `ruby` → 3.4.13 | `ruby_4_0` 4.0.10 |
| Elixir / Erlang | `beam27/28/29Packages.elixir` → 1.18.6; Erlang 27.3.4.20 / 28.5.0.9 / 29.1.3 | `elixir_1_19` 1.19.7, `elixir_1_20` 1.20.5. The default top-level `erlang` was not determined (Unknown) |
| Rust | `rustc`/`cargo` → 1.99.1 | `crane` 0.22.1 packaged |

Note: the nixpkgs manual's Ruby section still says the default is "MRI 3.3" [nixman], while the package set shows `ruby` = 3.4.13. Trust the package set.

### 7.2 Builders, pinning, and "add a dependency" friction
All from the nixpkgs manual (unstable) [nixman] unless noted.

| Ecosystem | Builder / tool | How deps are pinned | Friction when adding a dependency |
|---|---|---|---|
| npm | `buildNpmPackage` (`npmDepsHash`) or `importNpmLock` | `package-lock.json`; `importNpmLock` "replaces the npm dependency references ... with paths to the Nix store" | **Low** with `importNpmLock` (no hash); otherwise update `npmDepsHash` (FOD) |
| pnpm | `fetchPnpmDeps` + `pnpmConfigHook` | fixed-output pnpm store; the manual recommends pinning the pnpm major "due to regular breaking changes in the store format" | Medium: update hash per lockfile change |
| Yarn | `fetchYarnDeps` (v1), `fetchYarnBerryDeps` (v3/v4) | lockfile + hash | Medium |
| **Bun** | **No nixpkgs builder in the manual**; community **bun2nix** converts Bun v1.2+ lockfiles to Nix expressions [bun2nix] | `bun.lock` → generated Nix | Medium: rerun bun2nix; community-maintained |
| Go | `buildGoModule` (`vendorHash`); community gomod2nix (`gomod2nix.toml`) [gomod2nix] | `go.sum` + FOD hash | Medium: update `vendorHash` on every `go.sum` change (or regenerate gomod2nix) |
| Gradle (Spring/DGS/Quarkus/Kotlin) | `gradle.fetchDeps` + `mitmCache` with a recorded `deps.json` | "Gradle itself doesn't currently provide tools to make dependency resolution reproducible", so nixpkgs records requests through a proxy | **High-ish**: regenerate `deps.json` via the update script after dependency changes |
| Maven | `maven.buildMavenPackage` (`mvnHash`) | FOD hash | Medium |
| .NET | `buildDotnetModule` (`nugetDeps` = `deps.json`, generated with `passthru.fetch-deps`) | JSON lock of NuGet packages | Medium: rerun `fetch-deps` |
| Python | `buildPythonApplication` (nixpkgs packages); community **uv2nix** ("Ingest uv workspaces") [uv2nix]; **poetry2nix "⚠️ Unmaintained ⚠️"** [poetry2nix]; the manual warns uv downloads dynamically linked Pythons unless `UV_PYTHON` points to a Nix Python | `uv.lock` (uv2nix) | Low–medium with uv2nix; avoid poetry2nix |
| PHP | `php.buildComposerProject2` (`vendorHash`) | `composer.lock` + FOD hash | Medium |
| Ruby | `bundlerEnv` + `bundix` → `gemset.nix` | `Gemfile.lock` → `gemset.nix` | Medium: rerun `bundix` |
| Elixir | `beamPackages.mixRelease` + `fetchMixDeps` (FOD hash, "The first build will complain about the hash value") or `mix2nix` / `deps_nix` | `mix.lock` | Medium (hash) / low with mix2nix (can't handle git deps) |
| Rust | `rustPlatform.buildRustPackage` (`cargoHash`) or `importCargoLock` ("does not require a hash (unless git dependencies are used)"); community crane ("Source fetching: automatically done using a Cargo.lock file", incremental) [crane] | `Cargo.lock` | **Lowest** |
| Scala (sbt) | No nixpkgs manual section; community **sbt-derivation**, which uses a FOD hash: "if you update nixpkgs, sbt-derivation or the dependencies in your project, the hash will change!" [sbt-deriv] | hash | Medium–high |

**Running as a service:** on NixOS, custom services are declared under `systemd.services` [nixos-manual]. The usual layout (judgement): one flake exposing `packages.server`, `devShells.default`, and a NixOS module that defines two units, `area-server` (HTTP) and `area-worker` (hooks/scheduler), plus PostgreSQL. A flake `checks` output can run lint/tests/schema-diff in CI.

**Dev shells (judgement):** every ecosystem above works in `mkShell` with the toolchain from §7.1. The friction is only in the *packaged build* (the hash/lock step), not in day-to-day development with the native package manager inside the dev shell. A common team workflow is to iterate in the dev shell and update the hash in the same PR, letting CI's `nix build` catch a stale hash.

**Next.js standalone under Nix:** `output: 'standalone'` produces a self-contained `.next/standalone` folder plus a minimal set of `node_modules` [next-output], which suits a `buildNpmPackage` derivation that copies that folder into `$out` and wraps `node server.js`. **No official nixpkgs or Next.js documentation covering this combination was found (Unknown / could not verify).** Prototype it in week 1, especially Next's native SWC binaries in the sandbox.

---

## 8. Parallel code snippets

All snippets in this section implement exactly the same thing in every stack, using the same AREA domain. **Snippet 1**: a `workflows` query + GraphiQL. **Snippet 2**: a `createWorkflow` mutation returning `union CreateWorkflowResult = Workflow | ValidationError` (stub rule: a workflow needs a trigger node). **Snippet 3**: bearer token → user in the GraphQL context → `me` query, plus a plain `GET /oauth/:service/callback` route on the same server. Only the TL;DR finalists are shown: TypeScript (Fastify + Yoga + Pothos, code-first), Next.js (backend-only, Yoga + Pothos, code-first), Go (gqlgen, schema-first), Java (Spring for GraphQL, schema-first), C# (Hot Chocolate, implementation-first), Python (Strawberry + FastAPI, code-first), PHP (Laravel + Lighthouse, schema-first), Elixir (Phoenix + Absinthe, code-first).

The scratch projects live in **[`Bootstrap/spikes/backend-graphql/`](../../spikes/backend-graphql/)**, one folder per stack, with a shared `smoke.sh` that runs the same curl checks against each server. For executed stacks, these checks passed: Snippet 1 returned the workflow list and GraphiQL answered `GET` with HTML. Snippet 2 returned `__typename: Workflow` for a valid input and `ValidationError {field: "nodes", message: ...}` for an input without a trigger. Snippet 3 returned `me: "alice"` with `Authorization: Bearer alice`, `me: null` without it, and the callback route answered.

**Things that only showed up by running the snippets:**

- Pothos refuses to type-check without `strict: true` (`Property 'notStrict' is missing`). Next.js generates a non-strict `tsconfig.json` by default.
- In Next.js 16, Next's route-type check rejects `export { handleRequest as GET }` from Yoga unless Yoga is typed with the `NextContext` interface from Yoga's Next guide.
- gqlgen rewrites `schema.resolvers.go` on every `generate`. A helper function placed there was moved into a commented-out "will be deleted" block. Keep domain code in other files or packages.
- Spring Boot logs the **schema inspection report** (`Unmapped fields: {}` ...) at startup, so the contract test only has to assert on it.
- Spring's GraphiQL is served at `/graphiql` (a `307` redirect to `/graphiql?path=/graphql`). Every other stack serves its IDE on `GET /graphql` (Hot Chocolate: Nitro).
- FastAPI returns the callback's string as JSON (`"OAuth callback ..."`). Use `PlainTextResponse` if plain text matters.

### Snippet 1: minimal server (`workflows` query + GraphiQL)

#### TypeScript: Fastify + GraphQL Yoga + Pothos (code-first)
✅ executed: Node 22.23.5, fastify 5.12.8, graphql-yoga 6.1.1, @pothos/core 4.18.1, graphql 17.1.0 (run with tsx 4.23.15; `tsc --strict --noEmit` passes); checked the `workflows` query and that GraphiQL answers with HTML. Adapted from [Yoga + Fastify][yoga-fastify].

`snippet1.ts`
```ts
import Fastify, { FastifyReply, FastifyRequest } from 'fastify'
import { createYoga } from 'graphql-yoga'
import SchemaBuilder from '@pothos/core'

type Node = { id: string; kind: 'TRIGGER' | 'REACTION' | 'CONDITION' }
type Workflow = { id: string; name: string; enabled: boolean; nodes: Node[] }
const workflows: Workflow[] = [
  { id: '1', name: 'Mail to Discord', enabled: true, nodes: [{ id: 'n1', kind: 'TRIGGER' }] },
]

const builder = new SchemaBuilder<{ Objects: { Workflow: Workflow; Node: Node } }>({})
const NodeKind = builder.enumType('NodeKind', { values: ['TRIGGER', 'REACTION', 'CONDITION'] as const })
builder.objectType('Node', {
  fields: (t) => ({ id: t.exposeID('id'), kind: t.field({ type: NodeKind, resolve: (n) => n.kind }) }),
})
builder.objectType('Workflow', {
  fields: (t) => ({
    id: t.exposeID('id'),
    name: t.exposeString('name'),
    enabled: t.exposeBoolean('enabled'),
    nodes: t.field({ type: ['Node'], resolve: (w) => w.nodes }),
  }),
})
builder.queryType({ fields: (t) => ({ workflows: t.field({ type: ['Workflow'], resolve: () => workflows }) }) })

const yoga = createYoga<{ req: FastifyRequest; reply: FastifyReply }>({ schema: builder.toSchema() })
const app = Fastify()
app.route({
  url: yoga.graphqlEndpoint, // /graphql, GraphiQL on GET in a browser
  method: ['GET', 'POST', 'OPTIONS'],
  handler: (req, reply) => yoga.handleNodeRequestAndResponse(req, reply, { req, reply }),
})
app.listen({ port: 4000 })
```

#### Next.js (backend-only app): Yoga + Pothos in a Route Handler (code-first)
✅ executed: Next.js 16.4.6 `next build` (with `output: 'standalone'`, `strict: true`) then `node .next/standalone/server.js`; graphql-yoga 6.1.1, @pothos/core 4.18.1; same checks. Adapted from [Yoga + Next.js][yoga-next]. `next.config.mjs`: `export default { output: 'standalone' }`; `tsconfig.json` must have `"strict": true`.

`app/graphql/route.ts`
```ts
import { createYoga } from 'graphql-yoga'
import SchemaBuilder from '@pothos/core'

type Node = { id: string; kind: 'TRIGGER' | 'REACTION' | 'CONDITION' }
type Workflow = { id: string; name: string; enabled: boolean; nodes: Node[] }
const workflows: Workflow[] = [
  { id: '1', name: 'Mail to Discord', enabled: true, nodes: [{ id: 'n1', kind: 'TRIGGER' }] },
]

const builder = new SchemaBuilder<{ Objects: { Workflow: Workflow; Node: Node } }>({})
const NodeKind = builder.enumType('NodeKind', { values: ['TRIGGER', 'REACTION', 'CONDITION'] as const })
builder.objectType('Node', {
  fields: (t) => ({ id: t.exposeID('id'), kind: t.field({ type: NodeKind, resolve: (n) => n.kind }) }),
})
builder.objectType('Workflow', {
  fields: (t) => ({
    id: t.exposeID('id'),
    name: t.exposeString('name'),
    enabled: t.exposeBoolean('enabled'),
    nodes: t.field({ type: ['Node'], resolve: (w) => w.nodes }),
  }),
})
builder.queryType({ fields: (t) => ({ workflows: t.field({ type: ['Workflow'], resolve: () => workflows }) }) })

// Yoga's documented Next.js context type (keeps Next's route-type check happy)
interface NextContext { params: Promise<Record<string, string>> }
const { handleRequest } = createYoga<NextContext>({
  schema: builder.toSchema(),
  graphqlEndpoint: '/graphql', // must match the file location app/graphql/route.ts
  fetchAPI: { Response },
})
export { handleRequest as GET, handleRequest as POST, handleRequest as OPTIONS }
```

#### Go: gqlgen (schema-first) on net/http
✅ executed: Go toolchain go1.26.0 (selected by `go.mod`), gqlgen v0.17.98 (`gqlgen init`, then `gqlgen generate`, `go vet`, `go build`); same checks. Adapted from [gqlgen getting started][gqlgen-start]. `gqlgen.yml`, `graph/generated.go` and `graph/model/models_gen.go` are generated and not shown.

`graph/schema.graphqls`
```graphql
enum NodeKind { TRIGGER REACTION CONDITION }

type Node { id: ID! kind: NodeKind! }

type Workflow { id: ID! name: String! enabled: Boolean! nodes: [Node!]! }

type Query { workflows: [Workflow!]! }
```

`graph/schema.resolvers.go (stub generated, body hand-written)`
```go
package graph

import (
	"area/snippet1/graph/model"
	"context"
)

// Workflows is the resolver for the workflows field.
func (r *queryResolver) Workflows(ctx context.Context) ([]*model.Workflow, error) {
	return []*model.Workflow{{
		ID: "1", Name: "Mail to Discord", Enabled: true,
		Nodes: []*model.Node{{ID: "n1", Kind: model.NodeKindTrigger}},
	}}, nil
}

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type queryResolver struct{ *Resolver }
```

`server.go`
```go
package main

import (
	"log"
	"net/http"

	"area/snippet1/graph"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
)

func main() {
	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{}}))
	srv.AddTransport(transport.POST{})
	srv.Use(extension.Introspection{})

	mux := http.NewServeMux()
	mux.Handle("POST /graphql", srv)
	mux.Handle("GET /graphql", playground.Handler("AREA", "/graphql")) // GraphiQL
	log.Fatal(http.ListenAndServe(":4002", mux))
}
```

#### Java: Spring for GraphQL on Spring Boot (schema-first)
✅ executed: OpenJDK 21.0.13.1, Maven 3.9.11, Spring Boot 4.2.0 (spring-graphql 2.1.0, graphql-java 26.1, Spring MVC 7.1.0); `mvn package` then `java -jar`; same checks. Adapted from [Boot GraphQL][boot-graphql] and [annotated controllers][spring-ctrl]. `pom.xml`: parent `spring-boot-starter-parent:4.2.0`, deps `spring-boot-starter-graphql` + `spring-boot-starter-webmvc` (full file in the folder).

`src/main/resources/graphql/schema.graphqls`
```graphql
enum NodeKind { TRIGGER REACTION CONDITION }

type Node { id: ID! kind: NodeKind! }

type Workflow { id: ID! name: String! enabled: Boolean! nodes: [Node!]! }

type Query { workflows: [Workflow!]! }
```

`src/main/resources/application.properties (same in all 3 snippets)`
```properties
server.port=4004
spring.graphql.graphiql.enabled=true
```

`src/main/java/area/App.java`
```java
package area;

import java.util.List;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.graphql.data.method.annotation.QueryMapping;
import org.springframework.stereotype.Controller;

@SpringBootApplication
public class App {
  public static void main(String[] args) { SpringApplication.run(App.class, args); }
}

enum NodeKind { TRIGGER, REACTION, CONDITION }
record Node(String id, NodeKind kind) {}
record Workflow(String id, String name, boolean enabled, List<Node> nodes) {}

@Controller
class WorkflowController {
  @QueryMapping // binds to Query.workflows in schema.graphqls
  List<Workflow> workflows() {
    return List.of(new Workflow("1", "Mail to Discord", true, List.of(new Node("n1", NodeKind.TRIGGER))));
  }
}
```

#### C#: Hot Chocolate on ASP.NET Core (implementation-first)
⚠️ adapted from official docs, not executed: no .NET SDK in this workspace (installing one was out of scope). Sources: [HC get started][hc-getstarted], [queries][hc-queries], [unions][hc-unions], [endpoints][hc-endpoints], [CLI][hc-cli], [authentication][hc-authn]

`Program.cs`
```csharp
var builder = WebApplication.CreateBuilder(args);
builder.AddGraphQL().AddTypes(); // AddTypes is source-generated from [QueryType] etc.

var app = builder.Build();
app.MapGraphQL(); // POST /graphql; GET /graphql in a browser serves the Nitro IDE
app.RunWithGraphQLCommands(args); // also enables `dotnet run -- schema export`

public enum NodeKind { Trigger, Reaction, Condition } // -> TRIGGER, REACTION, CONDITION

public record Node([property: ID] string Id, NodeKind Kind);
public record Workflow([property: ID] string Id, string Name, bool Enabled, List<Node> Nodes);

[QueryType]
public static partial class WorkflowQueries
{
    public static List<Workflow> GetWorkflows() => // field "workflows" (Get prefix stripped)
        [new("1", "Mail to Discord", true, [new("n1", NodeKind.Trigger)])];
}
```

#### Python: Strawberry + FastAPI (code-first)
✅ executed: Python 3.13.18, strawberry-graphql 0.341.3, FastAPI 0.165.0, uvicorn 0.55.0; same checks. Adapted from [Strawberry FastAPI][straw-fastapi].

`snippet1.py`
```python
from enum import Enum

import strawberry
from fastapi import FastAPI
from strawberry.fastapi import GraphQLRouter


@strawberry.enum
class NodeKind(Enum):
    TRIGGER = "TRIGGER"
    REACTION = "REACTION"
    CONDITION = "CONDITION"


@strawberry.type
class Node:
    id: strawberry.ID
    kind: NodeKind


@strawberry.type
class Workflow:
    id: strawberry.ID
    name: str
    enabled: bool
    nodes: list[Node]


WORKFLOWS = [Workflow(id="1", name="Mail to Discord", enabled=True, nodes=[Node(id="n1", kind=NodeKind.TRIGGER)])]


@strawberry.type
class Query:
    @strawberry.field
    def workflows(self) -> list[Workflow]:
        return WORKFLOWS


app = FastAPI()
app.include_router(GraphQLRouter(strawberry.Schema(Query)), prefix="/graphql")  # GraphiQL on GET
```

#### PHP: Laravel + Lighthouse (schema-first)
⚠️ adapted from official docs, not executed: Composer could not download package archives here (dist downloads via api.github.com were refused: "Could not authenticate against github.com"). `php -l` passes on PHP 8.3.6. Sources: [Lighthouse fields][lh-fields], [types/unions][lh-types], [default union resolver (`class_basename`)][lh-typeregistry], [authentication][lh-auth], [Laravel `Auth::viaRequest`][laravel-auth], [laravel-graphiql][lh-install]

`graphql/schema.graphql`
```graphql
enum NodeKind { TRIGGER REACTION CONDITION }

type Node { id: ID! kind: NodeKind! }

type Workflow { id: ID! name: String! enabled: Boolean! nodes: [Node!]! }

type Query { workflows: [Workflow!]! }
```

`app/GraphQL/Queries/Workflows.php`
```php
<?php

namespace App\GraphQL\Queries;

// Found by convention: Query.workflows -> App\GraphQL\Queries\Workflows::__invoke
final class Workflows
{
    public function __invoke(): array
    {
        return [[
            'id' => '1', 'name' => 'Mail to Discord', 'enabled' => true,
            'nodes' => [['id' => 'n1', 'kind' => 'TRIGGER']],
        ]];
    }
}
```

GraphiQL: `composer require mll-lab/laravel-graphiql`, then visit `/graphiql` ([Lighthouse install][lh-install]).

#### Elixir: Phoenix + Absinthe (code-first)
⚠️ adapted from official docs, not executed: no Elixir/Erlang toolchain in this workspace. Sources: [Absinthe.Plug (Phoenix `forward`)][abs-plug], [GraphiQL plug][abs-graphiql], [context & authentication guide][abs-context], [Schema.Notation (`resolve_type`)][abs-notation]

`lib/area_web/schema.ex`
```elixir
defmodule AreaWeb.Schema do
  use Absinthe.Schema

  enum :node_kind do
    value :trigger
    value :reaction
    value :condition
  end

  object :node do
    field :id, non_null(:id)
    field :kind, non_null(:node_kind)
  end

  object :workflow do
    field :id, non_null(:id)
    field :name, non_null(:string)
    field :enabled, non_null(:boolean)
    field :nodes, non_null(list_of(non_null(:node)))
  end

  query do
    field :workflows, non_null(list_of(non_null(:workflow))) do
      resolve fn _, _, _ ->
        {:ok, [%{id: "1", name: "Mail to Discord", enabled: true, nodes: [%{id: "n1", kind: :trigger}]}]}
      end
    end
  end
end
```

`lib/area_web/router.ex`
```elixir
defmodule AreaWeb.Router do
  use AreaWeb, :router

  pipeline :api do
    plug :accepts, ["json"]
  end

  scope "/" do
    pipe_through :api
    forward "/graphql", Absinthe.Plug, schema: AreaWeb.Schema
  end

  forward "/graphiql", Absinthe.Plug.GraphiQL, schema: AreaWeb.Schema, interface: :simple
end
```

### Snippet 2: `createWorkflow` with a typed `ValidationError` result

Schema contract shared by all stacks (written by hand in schema-first stacks, generated from code in code-first stacks):
```graphql
input NodeInput { kind: NodeKind! }
input CreateWorkflowInput { name: String! nodes: [NodeInput!]! }
type ValidationError { field: String! message: String! }
union CreateWorkflowResult = Workflow | ValidationError
type Mutation { createWorkflow(input: CreateWorkflowInput!): CreateWorkflowResult! }
```

#### TypeScript: Fastify + Yoga + Pothos
✅ executed: Node 22.23.5, fastify 5.12.8, graphql-yoga 6.1.1, @pothos/core 4.18.1, graphql 17.1.0 (run with tsx 4.23.15; `tsc --strict --noEmit` passes); checked both union branches. Adapted from [Pothos unions/objects docs][pothos-docs]. (The Pothos [errors plugin][pothos-errors] can generate such unions automatically, but its generated type names differ, so an explicit union is used here to keep names identical across stacks.)

`snippet2.ts`
```ts
import Fastify, { FastifyReply, FastifyRequest } from 'fastify'
import { createYoga } from 'graphql-yoga'
import SchemaBuilder from '@pothos/core'

type NodeKind = 'TRIGGER' | 'REACTION' | 'CONDITION'
type Node = { id: string; kind: NodeKind }
type Workflow = { id: string; name: string; enabled: boolean; nodes: Node[] }
class ValidationError { constructor(public field: string, public message: string) {} }
const workflows: Workflow[] = []

const builder = new SchemaBuilder<{ Objects: { Workflow: Workflow; Node: Node } }>({})
const NodeKindEnum = builder.enumType('NodeKind', { values: ['TRIGGER', 'REACTION', 'CONDITION'] as const })
const NodeRef = builder.objectType('Node', {
  fields: (t) => ({ id: t.exposeID('id'), kind: t.field({ type: NodeKindEnum, resolve: (n) => n.kind }) }),
})
const WorkflowRef = builder.objectType('Workflow', {
  isTypeOf: (v) => !(v instanceof ValidationError),
  fields: (t) => ({
    id: t.exposeID('id'),
    name: t.exposeString('name'),
    enabled: t.exposeBoolean('enabled'),
    nodes: t.field({ type: [NodeRef], resolve: (w) => w.nodes }),
  }),
})
const ValidationErrorRef = builder.objectType(ValidationError, {
  name: 'ValidationError',
  isTypeOf: (v) => v instanceof ValidationError,
  fields: (t) => ({ field: t.exposeString('field'), message: t.exposeString('message') }),
})
const CreateWorkflowResult = builder.unionType('CreateWorkflowResult', { types: [WorkflowRef, ValidationErrorRef] })
const NodeInput = builder.inputType('NodeInput', { fields: (t) => ({ kind: t.field({ type: NodeKindEnum, required: true }) }) })
const CreateWorkflowInput = builder.inputType('CreateWorkflowInput', {
  fields: (t) => ({ name: t.string({ required: true }), nodes: t.field({ type: [NodeInput], required: true }) }),
})

// Domain rule (stub): a workflow needs a trigger node.
function validate(nodes: { kind: NodeKind }[]): ValidationError | null {
  return nodes.some((n) => n.kind === 'TRIGGER') ? null : new ValidationError('nodes', 'A workflow needs a trigger node')
}

builder.queryType({ fields: (t) => ({ workflows: t.field({ type: [WorkflowRef], resolve: () => workflows }) }) })
builder.mutationType({
  fields: (t) => ({
    createWorkflow: t.field({
      type: CreateWorkflowResult,
      args: { input: t.arg({ type: CreateWorkflowInput, required: true }) },
      resolve: (_, { input }) => {
        const error = validate(input.nodes)
        if (error) return error
        const wf: Workflow = {
          id: String(workflows.length + 1), name: input.name, enabled: false,
          nodes: input.nodes.map((n, i) => ({ id: `n${i + 1}`, kind: n.kind })),
        }
        workflows.push(wf)
        return wf
      },
    }),
  }),
})

const yoga = createYoga<{ req: FastifyRequest; reply: FastifyReply }>({ schema: builder.toSchema() })
const app = Fastify()
app.route({
  url: yoga.graphqlEndpoint,
  method: ['GET', 'POST', 'OPTIONS'],
  handler: (req, reply) => yoga.handleNodeRequestAndResponse(req, reply, { req, reply }),
})
app.listen({ port: 4000 })
```

#### Next.js (backend-only)
✅ executed: Next.js 16.4.6 `next build` (with `output: 'standalone'`, `strict: true`) then `node .next/standalone/server.js`; graphql-yoga 6.1.1, @pothos/core 4.18.1; checked both union branches. The schema/resolver code is **identical to the TypeScript snippet 2 above** (minus the `fastify` import). Only the server tail changes:

`app/graphql/route.ts` (tail; full file in the folder)
```ts
// Yoga's documented Next.js context type (keeps Next's route-type check happy)
interface NextContext { params: Promise<Record<string, string>> }
const { handleRequest } = createYoga<NextContext>({ schema: builder.toSchema(), graphqlEndpoint: '/graphql', fetchAPI: { Response } })
export { handleRequest as GET, handleRequest as POST, handleRequest as OPTIONS }
```

#### Go: gqlgen
✅ executed: Go toolchain go1.26.0 (selected by `go.mod`), gqlgen v0.17.98 (`gqlgen init`, then `gqlgen generate`, `go vet`, `go build`); checked both union branches. Adapted from [gqlgen getting started][gqlgen-start]. Append the shared contract above to `graph/schema.graphqls` and run `gqlgen generate`: gqlgen adds a `CreateWorkflow` stub and generates `model.CreateWorkflowResult` as a Go interface implemented by `Workflow` and `ValidationError`.

`graph/resolver.go`
```go
package graph

import "area/snippet2/graph/model"

// Resolver is the root; dependencies (DB, services) go here.
type Resolver struct{ workflows []*model.Workflow }
```

`graph/validate.go`
```go
package graph

import "area/snippet2/graph/model"

// validate is the domain rule (stub): a workflow needs a trigger node.
// Kept outside schema.resolvers.go: gqlgen rewrites that file on `generate`.
func validate(in model.CreateWorkflowInput) *model.ValidationError {
	for _, n := range in.Nodes {
		if n.Kind == model.NodeKindTrigger {
			return nil
		}
	}
	return &model.ValidationError{Field: "nodes", Message: "A workflow needs a trigger node"}
}
```

`graph/schema.resolvers.go`
```go
package graph

// This file will be automatically regenerated based on the schema, any resolver
// implementations
// will be copied through when generating and any unknown code will be moved to the end.
// Code generated by github.com/99designs/gqlgen version v0.17.98

import (
	"area/snippet2/graph/model"
	"context"
	"fmt"
)

// CreateWorkflow is the resolver for the createWorkflow field.
func (r *mutationResolver) CreateWorkflow(ctx context.Context, input model.CreateWorkflowInput) (model.CreateWorkflowResult, error) {
	if verr := validate(input); verr != nil {
		return verr, nil // typed error, part of the schema
	}
	wf := &model.Workflow{ID: fmt.Sprint(len(r.workflows) + 1), Name: input.Name, Enabled: false}
	for i, n := range input.Nodes {
		wf.Nodes = append(wf.Nodes, &model.Node{ID: fmt.Sprintf("n%d", i+1), Kind: n.Kind})
	}
	r.workflows = append(r.workflows, wf)
	return wf, nil
}

// Workflows is the resolver for the workflows field.
func (r *queryResolver) Workflows(ctx context.Context) ([]*model.Workflow, error) {
	return r.workflows, nil
}

// Mutation returns MutationResolver implementation.
func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type (
	mutationResolver struct{ *Resolver }
	queryResolver    struct{ *Resolver }
)
```

`server.go`: same as snippet 1.

#### Java: Spring for GraphQL
✅ executed: OpenJDK 21.0.13.1, Maven 3.9.11, Spring Boot 4.2.0 (spring-graphql 2.1.0, graphql-java 26.1, Spring MVC 7.1.0); `mvn package` then `java -jar`; checked both union branches; the startup inspection reported no unmapped fields or arguments. Adapted from [annotated controllers][spring-ctrl]. `schema.graphqls` = snippet 1 schema + the shared contract above.

`src/main/java/area/App.java`
```java
package area;

import java.util.ArrayList;
import java.util.List;
import java.util.Optional;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.graphql.data.method.annotation.Argument;
import org.springframework.graphql.data.method.annotation.MutationMapping;
import org.springframework.graphql.data.method.annotation.QueryMapping;
import org.springframework.stereotype.Controller;

@SpringBootApplication
public class App {
  public static void main(String[] args) { SpringApplication.run(App.class, args); }
}

enum NodeKind { TRIGGER, REACTION, CONDITION }
record Node(String id, NodeKind kind) {}
// Union members: the default type resolver maps the class simple name to the GraphQL type name.
record Workflow(String id, String name, boolean enabled, List<Node> nodes) {}
record ValidationError(String field, String message) {}
record NodeInput(NodeKind kind) {}
record CreateWorkflowInput(String name, List<NodeInput> nodes) {}

@Controller
class WorkflowController {
  private final List<Workflow> workflows = new ArrayList<>();

  // Domain rule (stub): a workflow needs a trigger node.
  static Optional<ValidationError> validate(CreateWorkflowInput in) {
    return in.nodes().stream().anyMatch(n -> n.kind() == NodeKind.TRIGGER)
        ? Optional.empty()
        : Optional.of(new ValidationError("nodes", "A workflow needs a trigger node"));
  }

  @QueryMapping
  List<Workflow> workflows() { return workflows; }

  @MutationMapping
  Object createWorkflow(@Argument CreateWorkflowInput input) { // Workflow | ValidationError
    var error = validate(input);
    if (error.isPresent()) return error.get();
    var nodes = new ArrayList<Node>();
    for (int i = 0; i < input.nodes().size(); i++) nodes.add(new Node("n" + (i + 1), input.nodes().get(i).kind()));
    var wf = new Workflow(String.valueOf(workflows.size() + 1), input.name(), false, nodes);
    workflows.add(wf);
    return wf;
  }
}
```

#### C#: Hot Chocolate
⚠️ adapted from official docs, not executed: no .NET SDK in this workspace (installing one was out of scope). Sources: [HC get started][hc-getstarted], [queries][hc-queries], [unions][hc-unions], [endpoints][hc-endpoints], [CLI][hc-cli], [authentication][hc-authn]

`Program.cs`
```csharp
var builder = WebApplication.CreateBuilder(args);
builder.AddGraphQL().AddTypes();

var app = builder.Build();
app.MapGraphQL();
app.RunWithGraphQLCommands(args);

public enum NodeKind { Trigger, Reaction, Condition }

public record Node([property: ID] string Id, NodeKind Kind);

[UnionType("CreateWorkflowResult")]
public interface ICreateWorkflowResult;

public record Workflow([property: ID] string Id, string Name, bool Enabled, List<Node> Nodes) : ICreateWorkflowResult;
public record ValidationError(string Field, string Message) : ICreateWorkflowResult;

public record NodeInput(NodeKind Kind);
public record CreateWorkflowInput(string Name, List<NodeInput> Nodes);

public static class WorkflowStore { public static readonly List<Workflow> All = []; }

[QueryType]
public static partial class WorkflowQueries
{
    public static List<Workflow> GetWorkflows() => WorkflowStore.All;
}

[MutationType]
public static partial class WorkflowMutations
{
    // Domain rule (stub): a workflow needs a trigger node.
    private static ValidationError? Validate(CreateWorkflowInput input) =>
        input.Nodes.Any(n => n.Kind == NodeKind.Trigger) ? null : new("nodes", "A workflow needs a trigger node");

    public static ICreateWorkflowResult CreateWorkflow(CreateWorkflowInput input)
    {
        if (Validate(input) is { } error) return error;
        var wf = new Workflow((WorkflowStore.All.Count + 1).ToString(), input.Name, false,
            input.Nodes.Select((n, i) => new Node($"n{i + 1}", n.Kind)).ToList());
        WorkflowStore.All.Add(wf);
        return wf;
    }
}
```

#### Python: Strawberry + FastAPI
✅ executed: Python 3.13.18, strawberry-graphql 0.341.3, FastAPI 0.165.0, uvicorn 0.55.0; checked both union branches. Adapted from [Strawberry errors guide (union results)][straw-errors].

`snippet2.py`
```python
from enum import Enum
from typing import Annotated, Union

import strawberry
from fastapi import FastAPI
from strawberry.fastapi import GraphQLRouter


@strawberry.enum
class NodeKind(Enum):
    TRIGGER = "TRIGGER"
    REACTION = "REACTION"
    CONDITION = "CONDITION"


@strawberry.type
class Node:
    id: strawberry.ID
    kind: NodeKind


@strawberry.type
class Workflow:
    id: strawberry.ID
    name: str
    enabled: bool
    nodes: list[Node]


@strawberry.type
class ValidationError:
    field: str
    message: str


CreateWorkflowResult = Annotated[Union[Workflow, ValidationError], strawberry.union("CreateWorkflowResult")]


@strawberry.input
class NodeInput:
    kind: NodeKind


@strawberry.input
class CreateWorkflowInput:
    name: str
    nodes: list[NodeInput]


WORKFLOWS: list[Workflow] = []


def validate(data: CreateWorkflowInput) -> ValidationError | None:
    """Domain rule (stub): a workflow needs a trigger node."""
    if any(n.kind == NodeKind.TRIGGER for n in data.nodes):
        return None
    return ValidationError(field="nodes", message="A workflow needs a trigger node")


@strawberry.type
class Query:
    @strawberry.field
    def workflows(self) -> list[Workflow]:
        return WORKFLOWS


@strawberry.type
class Mutation:
    @strawberry.mutation
    def create_workflow(self, input: CreateWorkflowInput) -> CreateWorkflowResult:
        if error := validate(input):
            return error
        wf = Workflow(
            id=strawberry.ID(str(len(WORKFLOWS) + 1)), name=input.name, enabled=False,
            nodes=[Node(id=strawberry.ID(f"n{i + 1}"), kind=n.kind) for i, n in enumerate(input.nodes)],
        )
        WORKFLOWS.append(wf)
        return wf


app = FastAPI()
app.include_router(GraphQLRouter(strawberry.Schema(Query, Mutation)), prefix="/graphql")
```

#### PHP: Laravel + Lighthouse
⚠️ adapted from official docs, not executed: Composer could not download package archives here (dist downloads via api.github.com were refused: "Could not authenticate against github.com"). `php -l` passes on PHP 8.3.6. Sources: [Lighthouse fields][lh-fields], [types/unions][lh-types], [default union resolver (`class_basename`)][lh-typeregistry], [authentication][lh-auth], [Laravel `Auth::viaRequest`][laravel-auth], [laravel-graphiql][lh-install]
`graphql/schema.graphql` = snippet 1 schema + the shared contract above. `Queries/Workflows.php` as in snippet 1.

`app/GraphQL/Types/Results.php`
```php
<?php

namespace App\GraphQL\Types;

// Union members: Lighthouse's default union type resolver uses class_basename($root),
// so these class names must match the GraphQL type names.
final class Workflow
{
    public function __construct(public string $id, public string $name, public bool $enabled, public array $nodes) {}
}

final class ValidationError
{
    public function __construct(public string $field, public string $message) {}
}
```

`app/GraphQL/Mutations/CreateWorkflow.php`
```php
<?php

namespace App\GraphQL\Mutations;

use App\GraphQL\Types\ValidationError;
use App\GraphQL\Types\Workflow;

final class CreateWorkflow
{
    // Domain rule (stub): a workflow needs a trigger node.
    private function validate(array $input): ?ValidationError
    {
        foreach ($input['nodes'] as $node) {
            if ($node['kind'] === 'TRIGGER') return null;
        }
        return new ValidationError('nodes', 'A workflow needs a trigger node');
    }

    public function __invoke(mixed $root, array $args): Workflow|ValidationError
    {
        $input = $args['input'];
        if ($error = $this->validate($input)) return $error;
        $nodes = array_map(fn ($n, $i) => ['id' => 'n'.($i + 1), 'kind' => $n['kind']], $input['nodes'], array_keys($input['nodes']));
        return new Workflow('1', $input['name'], false, $nodes); // persistence omitted
    }
}
```

#### Elixir: Phoenix + Absinthe
⚠️ adapted from official docs, not executed: no Elixir/Erlang toolchain in this workspace. Sources: [Absinthe.Plug (Phoenix `forward`)][abs-plug], [GraphiQL plug][abs-graphiql], [context & authentication guide][abs-context], [Schema.Notation (`resolve_type`)][abs-notation]

`lib/area_web/schema.ex (router as in snippet 1)`
```elixir
defmodule AreaWeb.Schema do
  use Absinthe.Schema

  enum :node_kind do
    value :trigger
    value :reaction
    value :condition
  end

  object :node do
    field :id, non_null(:id)
    field :kind, non_null(:node_kind)
  end

  object :workflow do
    field :id, non_null(:id)
    field :name, non_null(:string)
    field :enabled, non_null(:boolean)
    field :nodes, non_null(list_of(non_null(:node)))
  end

  object :validation_error do
    field :field, non_null(:string)
    field :message, non_null(:string)
  end

  union :create_workflow_result do
    types [:workflow, :validation_error]
    resolve_type fn
      %{message: _}, _ -> :validation_error
      _, _ -> :workflow
    end
  end

  input_object :node_input do
    field :kind, non_null(:node_kind)
  end

  input_object :create_workflow_input do
    field :name, non_null(:string)
    field :nodes, non_null(list_of(non_null(:node_input)))
  end

  query do
    field :workflows, non_null(list_of(non_null(:workflow))), resolve: fn _, _, _ -> {:ok, []} end
  end

  mutation do
    field :create_workflow, non_null(:create_workflow_result) do
      arg :input, non_null(:create_workflow_input)
      resolve fn _, %{input: input}, _ -> {:ok, create_workflow(input)} end
    end
  end

  # Domain rule (stub): a workflow needs a trigger node.
  defp create_workflow(%{name: name, nodes: nodes}) do
    if Enum.any?(nodes, &(&1.kind == :trigger)) do
      nodes = nodes |> Enum.with_index(1) |> Enum.map(fn {n, i} -> %{id: "n#{i}", kind: n.kind} end)
      %{id: "1", name: name, enabled: false, nodes: nodes} # persistence omitted
    else
      %{field: "nodes", message: "A workflow needs a trigger node"}
    end
  end
end
```

### Snippet 3: bearer token → GraphQL context, plus `GET /oauth/:service/callback`

Schema for all stacks: `type Query { me: String }`. The token check is a stub (token = user id). A real implementation verifies a JWT or session.

#### TypeScript: Fastify + Yoga + Pothos
✅ executed: Node 22.23.5, fastify 5.12.8, graphql-yoga 6.1.1, @pothos/core 4.18.1, graphql 17.1.0 (run with tsx 4.23.15; `tsc --strict --noEmit` passes); checked `me` with and without the token, and the callback route. Adapted from [Yoga context][yoga-ctx] and [Fastify routes][fastify-routes].

`snippet3.ts`
```ts
import Fastify, { FastifyReply, FastifyRequest } from 'fastify'
import { createYoga } from 'graphql-yoga'
import SchemaBuilder from '@pothos/core'

type User = { id: string }
type Context = { user: User | null }

const builder = new SchemaBuilder<{ Context: Context }>({})
builder.queryType({
  fields: (t) => ({ me: t.string({ nullable: true, resolve: (_, __, ctx) => ctx.user?.id ?? null }) }),
})

// Stub: a real app verifies the token (JWT / session lookup).
const userFromAuthHeader = (h?: string): User | null =>
  h?.startsWith('Bearer ') ? { id: h.slice('Bearer '.length) } : null

const yoga = createYoga<{ req: FastifyRequest; reply: FastifyReply }, Context>({
  schema: builder.toSchema(),
  context: ({ req }) => ({ user: req.user }), // set by the Fastify hook below
})

declare module 'fastify' { interface FastifyRequest { user: User | null } }
const app = Fastify()
app.decorateRequest('user', null)
app.addHook('onRequest', async (req) => { req.user = userFromAuthHeader(req.headers.authorization) })

app.route({
  url: yoga.graphqlEndpoint,
  method: ['GET', 'POST', 'OPTIONS'],
  handler: (req, reply) => yoga.handleNodeRequestAndResponse(req, reply, { req, reply }),
})
// Plain HTTP route next to /graphql
app.get<{ Params: { service: string } }>('/oauth/:service/callback', async (req) =>
  `OAuth callback for ${req.params.service} (code=${(req.query as any).code ?? ''})`)
app.listen({ port: 4000 })
```

#### Next.js (backend-only)
✅ executed: Next.js 16.4.6 `next build` (with `output: 'standalone'`, `strict: true`) then `node .next/standalone/server.js`; graphql-yoga 6.1.1, @pothos/core 4.18.1; same checks. Route Handlers have no middleware chain that can hand objects to a handler, so the Yoga `context` factory reads the header. Adapted from [Yoga + Next.js][yoga-next] and [Route Handlers][next-rh].

`app/graphql/route.ts`
```ts
import { createYoga } from 'graphql-yoga'
import SchemaBuilder from '@pothos/core'

type User = { id: string }
type Context = { user: User | null }

const builder = new SchemaBuilder<{ Context: Context }>({})
builder.queryType({
  fields: (t) => ({ me: t.string({ nullable: true, resolve: (_, __, ctx) => ctx.user?.id ?? null }) }),
})

// Stub: a real app verifies the token (JWT / session lookup).
const userFromAuthHeader = (h: string | null): User | null =>
  h?.startsWith('Bearer ') ? { id: h.slice('Bearer '.length) } : null

interface NextContext { params: Promise<Record<string, string>> }
const { handleRequest } = createYoga<NextContext, Context>({
  schema: builder.toSchema(),
  graphqlEndpoint: '/graphql',
  fetchAPI: { Response },
  // Route Handlers have no per-request middleware chain: the context factory plays that role.
  context: ({ request }) => ({ user: userFromAuthHeader(request.headers.get('authorization')) }),
})
export { handleRequest as GET, handleRequest as POST, handleRequest as OPTIONS }
```

`app/oauth/[service]/callback/route.ts`
```ts
// Plain HTTP route next to /graphql: GET /oauth/:service/callback
export async function GET(request: Request, { params }: { params: Promise<{ service: string }> }) {
  const { service } = await params
  const code = new URL(request.url).searchParams.get('code') ?? ''
  return new Response(`OAuth callback for ${service} (code=${code})`)
}
```

#### Go: gqlgen on net/http
✅ executed: Go toolchain go1.26.0 (selected by `go.mod`), gqlgen v0.17.98 (`gqlgen init`, then `gqlgen generate`, `go vet`, `go build`); same checks. Adapted from [gqlgen authentication recipe][gqlgen-auth].

`auth/auth.go`
```go
package auth

import (
	"context"
	"net/http"
	"strings"
)

type User struct{ ID string }
type ctxKey struct{}

// Middleware reads the bearer token and stores the user in the request context.
// Stub: a real app verifies the token (JWT / session lookup).
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
			r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, &User{ID: tok}))
		}
		next.ServeHTTP(w, r)
	})
}

func FromContext(ctx context.Context) *User { u, _ := ctx.Value(ctxKey{}).(*User); return u }
```

`graph/schema.resolvers.go`
```go
package graph

// This file will be automatically regenerated based on the schema, any resolver
// implementations
// will be copied through when generating and any unknown code will be moved to the end.
// Code generated by github.com/99designs/gqlgen version v0.17.98

import (
	"area/snippet3/auth"
	"context"
)

// Me is the resolver for the me field.
func (r *queryResolver) Me(ctx context.Context) (*string, error) {
	if u := auth.FromContext(ctx); u != nil {
		return &u.ID, nil
	}
	return nil, nil
}

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type queryResolver struct{ *Resolver }
```

`server.go`
```go
package main

import (
	"fmt"
	"log"
	"net/http"

	"area/snippet3/auth"
	"area/snippet3/graph"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
)

func main() {
	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{}}))
	srv.AddTransport(transport.POST{})
	srv.Use(extension.Introspection{})

	mux := http.NewServeMux()
	mux.Handle("POST /graphql", auth.Middleware(srv))
	mux.Handle("GET /graphql", playground.Handler("AREA", "/graphql"))
	// Plain HTTP route next to /graphql
	mux.HandleFunc("GET /oauth/{service}/callback", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "OAuth callback for %s (code=%s)", r.PathValue("service"), r.URL.Query().Get("code"))
	})
	log.Fatal(http.ListenAndServe(":4002", mux))
}
```

#### Java: Spring for GraphQL
✅ executed: OpenJDK 21.0.13.1, Maven 3.9.11, Spring Boot 4.2.0 (spring-graphql 2.1.0, graphql-java 26.1, Spring MVC 7.1.0); `mvn package` then `java -jar`; same checks. Adapted from [interception (`WebGraphQlInterceptor`)][spring-transports] and [`@ContextValue`][spring-ctrl]. In production use Spring Security, whose context is propagated to data fetchers ([security][spring-security]).

`src/main/java/area/App.java`
```java
package area;

import java.util.Map;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.graphql.data.method.annotation.ContextValue;
import org.springframework.graphql.data.method.annotation.QueryMapping;
import org.springframework.graphql.server.WebGraphQlInterceptor;
import org.springframework.graphql.server.WebGraphQlRequest;
import org.springframework.graphql.server.WebGraphQlResponse;
import org.springframework.stereotype.Component;
import org.springframework.stereotype.Controller;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import reactor.core.publisher.Mono;

@SpringBootApplication
public class App {
  public static void main(String[] args) { SpringApplication.run(App.class, args); }
}

record User(String id) {}

// "Middleware": reads the bearer token and puts the user into the GraphQL context.
// Stub: a real app would use Spring Security and verify the token.
@Component
class AuthInterceptor implements WebGraphQlInterceptor {
  @Override
  public Mono<WebGraphQlResponse> intercept(WebGraphQlRequest request, Chain chain) {
    String auth = request.getHeaders().getFirst("Authorization");
    if (auth != null && auth.startsWith("Bearer ")) {
      User user = new User(auth.substring("Bearer ".length()));
      request.configureExecutionInput((input, builder) -> builder.graphQLContext(Map.of("user", user)).build());
    }
    return chain.next(request);
  }
}

@Controller
class MeController {
  @QueryMapping
  String me(@ContextValue(required = false) User user) { return user == null ? null : user.id(); }
}

@RestController // plain HTTP route next to /graphql
class OAuthCallbackController {
  @GetMapping("/oauth/{service}/callback")
  String callback(@PathVariable String service, @RequestParam(defaultValue = "") String code) {
    return "OAuth callback for " + service + " (code=" + code + ")";
  }
}
```

#### C#: Hot Chocolate
⚠️ adapted from official docs, not executed: no .NET SDK in this workspace (installing one was out of scope). Sources: [HC get started][hc-getstarted], [queries][hc-queries], [unions][hc-unions], [endpoints][hc-endpoints], [CLI][hc-cli], [authentication][hc-authn]

`Program.cs`
```csharp
using System.Security.Claims;

var builder = WebApplication.CreateBuilder(args);
builder.AddGraphQL().AddTypes();

var app = builder.Build();

// Middleware: reads the bearer token and sets HttpContext.User.
// Stub: a real app uses AddAuthentication().AddJwtBearer(...) and verifies the token.
app.Use(async (ctx, next) =>
{
    var auth = ctx.Request.Headers.Authorization.ToString();
    if (auth.StartsWith("Bearer "))
        ctx.User = new ClaimsPrincipal(new ClaimsIdentity([new Claim("sub", auth["Bearer ".Length..])], "Bearer"));
    await next();
});

app.MapGraphQL();
// Plain HTTP route next to /graphql
app.MapGet("/oauth/{service}/callback", (string service, string? code) =>
    $"OAuth callback for {service} (code={code})");
app.RunWithGraphQLCommands(args);

[QueryType]
public static partial class MeQueries
{
    // Hot Chocolate injects the current ClaimsPrincipal into resolvers.
    public static string? GetMe(ClaimsPrincipal user) =>
        user.Identity?.IsAuthenticated == true ? user.FindFirstValue("sub") : null;
}
```

#### Python: Strawberry + FastAPI
✅ executed: Python 3.13.18, strawberry-graphql 0.341.3, FastAPI 0.165.0, uvicorn 0.55.0; same checks. Adapted from [Strawberry FastAPI `context_getter`][straw-fastapi].

`snippet3.py`
```python
from dataclasses import dataclass

import strawberry
from fastapi import Depends, FastAPI, Request
from strawberry.fastapi import BaseContext, GraphQLRouter


@dataclass
class User:
    id: str


def current_user(request: Request) -> User | None:
    """FastAPI dependency: reads the bearer token. Stub: a real app verifies it."""
    auth = request.headers.get("authorization", "")
    return User(id=auth.removeprefix("Bearer ")) if auth.startswith("Bearer ") else None


@dataclass
class Context(BaseContext):
    user: User | None


async def get_context(user: User | None = Depends(current_user)) -> Context:
    return Context(user=user)


@strawberry.type
class Query:
    @strawberry.field
    def me(self, info: strawberry.Info[Context, None]) -> str | None:
        return info.context.user.id if info.context.user else None


app = FastAPI()
app.include_router(GraphQLRouter(strawberry.Schema(Query), context_getter=get_context), prefix="/graphql")


@app.get("/oauth/{service}/callback")  # plain HTTP route next to /graphql
def oauth_callback(service: str, code: str = "") -> str:
    return f"OAuth callback for {service} (code={code})"
```

#### PHP: Laravel + Lighthouse
⚠️ adapted from official docs, not executed: Composer could not download package archives here (dist downloads via api.github.com were refused: "Could not authenticate against github.com"). `php -l` passes on PHP 8.3.6. Sources: [Lighthouse fields][lh-fields], [types/unions][lh-types], [default union resolver (`class_basename`)][lh-typeregistry], [authentication][lh-auth], [Laravel `Auth::viaRequest`][laravel-auth], [laravel-graphiql][lh-install]

`graphql/schema.graphql`
```graphql
type Query { me: String }
```

`app/GraphQL/Queries/Me.php`
```php
<?php

namespace App\GraphQL\Queries;

use Nuwave\Lighthouse\Support\Contracts\GraphQLContext;

final class Me
{
    public function __invoke(mixed $root, array $args, GraphQLContext $context): ?string
    {
        return $context->user()?->getAuthIdentifier();
    }
}
```

`app/Providers/AppServiceProvider.php`
```php
<?php

namespace App\Providers;

use Illuminate\Auth\GenericUser;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    public function boot(): void
    {
        // "Middleware": a closure request guard reads the bearer token.
        // Stub: a real app verifies the token (Sanctum / JWT / session).
        Auth::viaRequest('bearer-stub', fn (Request $request) =>
            ($token = $request->bearerToken()) ? new GenericUser(['id' => $token]) : null);
    }
}
```

`config/auth.php` / `config/lighthouse.php`
```php
// config/auth.php:        'guards' => [ /* ... */ 'api' => ['driver' => 'bearer-stub'] ],
// config/lighthouse.php:  'guards' => ['api'],
// (Lighthouse's default route middleware already includes AttemptAuthentication.)
```

`routes/web.php`
```php
<?php

use Illuminate\Support\Facades\Route;

// Plain HTTP route next to /graphql (Lighthouse registers /graphql itself)
Route::get('/oauth/{service}/callback', fn (string $service) =>
    "OAuth callback for {$service} (code=".request('code', '').')');
```

#### Elixir: Phoenix + Absinthe
⚠️ adapted from official docs, not executed: no Elixir/Erlang toolchain in this workspace. Sources: [Absinthe.Plug (Phoenix `forward`)][abs-plug], [GraphiQL plug][abs-graphiql], [context & authentication guide][abs-context], [Schema.Notation (`resolve_type`)][abs-notation]

`lib/area_web/context.ex`
```elixir
defmodule AreaWeb.Context do
  @moduledoc "Plug: reads the bearer token and puts the user into the Absinthe context. Stub: no verification."
  @behaviour Plug
  import Plug.Conn

  def init(opts), do: opts

  def call(conn, _opts) do
    context =
      case get_req_header(conn, "authorization") do
        ["Bearer " <> token] -> %{current_user: %{id: token}}
        _ -> %{}
      end

    Absinthe.Plug.put_options(conn, context: context)
  end
end
```

`lib/area_web/schema.ex`
```elixir
defmodule AreaWeb.Schema do
  use Absinthe.Schema

  query do
    field :me, :string do
      resolve fn
        _, _, %{context: %{current_user: user}} -> {:ok, user.id}
        _, _, _ -> {:ok, nil}
      end
    end
  end
end
```

`lib/area_web/router.ex (+ controller)`
```elixir
defmodule AreaWeb.Router do
  use AreaWeb, :router

  pipeline :api do
    plug :accepts, ["json"]
  end

  pipeline :graphql do
    plug AreaWeb.Context
  end

  scope "/" do
    pipe_through [:api, :graphql]
    forward "/graphql", Absinthe.Plug, schema: AreaWeb.Schema
  end

  # Plain HTTP route next to /graphql
  scope "/", AreaWeb do
    get "/oauth/:service/callback", OAuthController, :callback
  end
end

defmodule AreaWeb.OAuthController do
  use AreaWeb, :controller

  def callback(conn, %{"service" => service} = params),
    do: text(conn, "OAuth callback for #{service} (code=#{params["code"]})")
end
```

---

## 9. Ecosystem helpers relevant to optional features (brief)
- **Query depth/cost limits (security)**: GraphQL Armor for Yoga/Apollo [npm-armor]; gqlgen complexity extension [gqlgen-complexity]; Hot Chocolate cost analysis (docs page not verified).
- **Observability**: `@envelop/opentelemetry` [npm-envelop-otel] ([OTel SDK][npm-otel]); graph-gophers OpenTelemetry tracer [ggo-readme]; Ariadne OpenTelemetry extension [ariadne-readme]; Next.js `instrumentation.ts` with OTel [next-instr].
- **OIDC/OAuth clients**: `openid-client` [6.9.1, 2026-11-20][npm-openid-client]; go-oidc + x/oauth2 [go-oidc][go-oauth2]; Spring Security OAuth2 login [spring-oauth2]; ASP.NET Core OIDC [aspnet-oidc]; Authlib [pypi-authlib][authlib-docs]; Laravel Socialite [laravel-socialite]; omniauth_openid_connect [gem-omniauth-oidc]; oidcc [hex-oidcc]; openidconnect (Rust) [crates-openidconnect].
- **Jobs with retries/idempotency**: pg-boss / graphile-worker / BullMQ (Node); River / Asynq (Go); Spring scheduling / Quartz; Hangfire / Quartz.NET; Celery / Procrastinate; Laravel queues; Solid Queue / Sidekiq / GoodJob; Oban; apalis. Versions are linked in §4.
- **Performance (tiebreaker only)**: no neutral, primary-source benchmark covering these libraries was found. Vendor claims (e.g. Mercurius's JIT [merc-readme], Caliban's "best performance of any Scala GraphQL library" [caliban-docs]) are self-published and biased, and were not used in the ranking.

---

## 10. Open questions / could not verify
- **Snippets not executed**: C# (no .NET SDK in the workspace), PHP/Laravel (Composer could not download archives from GitHub), Elixir (no toolchain). These are adapted from official docs; details unverified include the Hot Chocolate `[property: ID]` on record parameters, `ClaimsPrincipal` injection without `AddAuthorization()`, and Lighthouse's `class_basename` union fallback with plain PHP objects.
- Whether Yoga SSE subscriptions work through **Next.js Route Handlers** and **SvelteKit endpoints** in production (not documented; likely).
- A documented, maintained recipe for **Next.js standalone + Nix**.
- Subscriptions/WebSocket support through the **Elysia** plugin, **Nuxt + Apollo h3** and **axum + async-graphql** (handler details not verified).
- Release dates of Hangfire.Core 1.8.25, Quartz 4.9.0 and Microsoft.AspNetCore.Authentication.OpenIdConnect 11.0.0 (version found, date not read).
- TypeGraphQL `emitSchemaFile`, webonyx `SchemaPrinter`, Caliban batching and graphql-kotlin DataLoader: the features are believed to exist but were not checked against docs in this pass.
- Hot Chocolate's cost-analysis page and the Hono docs' GraphQL example returned no content/404 during this research.
- The default top-level `erlang`/`elixir` attribute in nixpkgs-unstable (only versioned `beamNNPackages` attrs were found in `packages.json`).
- The lighthouse-php.com site was down (HTTP 503); its docs were read from the GitHub repository's `docs/master` folder.
- Maintenance status of Nexus on GitHub (archived or not) could not be read: GitHub API access was blocked, so the assessment relies on npm release history.

---

## 11. Sources

### Registries (versions and dates)
[npm-yoga]: https://www.npmjs.com/package/graphql-yoga
[npm-apollo]: https://www.npmjs.com/package/@apollo/server
[npm-mercurius]: https://www.npmjs.com/package/mercurius
[npm-pothos]: https://www.npmjs.com/package/@pothos/core
[npm-tgql]: https://www.npmjs.com/package/type-graphql?activeTab=versions
[npm-nexus]: https://www.npmjs.com/package/nexus?activeTab=versions
[npm-nestgql]: https://www.npmjs.com/package/@nestjs/graphql
[npm-nestcore]: https://www.npmjs.com/package/@nestjs/core
[npm-nest-schedule]: https://www.npmjs.com/package/@nestjs/schedule
[npm-nest-bullmq]: https://www.npmjs.com/package/@nestjs/bullmq
[npm-yoga-nest]: https://www.npmjs.com/package/@graphql-yoga/nestjs
[npm-elysia-yoga]: https://www.npmjs.com/package/@elysia/graphql-yoga
[npm-elysia]: https://www.npmjs.com/package/elysia
[npm-hono]: https://www.npmjs.com/package/hono
[npm-hono-gql]: https://www.npmjs.com/package/@hono/graphql-server
[npm-express]: https://www.npmjs.com/package/express
[npm-fastify]: https://www.npmjs.com/package/fastify
[npm-as-express5]: https://www.npmjs.com/package/@as-integrations/express5
[npm-as-fastify]: https://www.npmjs.com/package/@as-integrations/fastify
[npm-as-next]: https://www.npmjs.com/package/@as-integrations/next
[npm-as-h3]: https://www.npmjs.com/package/@as-integrations/h3
[npm-next]: https://www.npmjs.com/package/next
[npm-nuxt]: https://www.npmjs.com/package/nuxt
[npm-nitropack]: https://www.npmjs.com/package/nitropack
[npm-nitro]: https://www.npmjs.com/package/nitro
[npm-svelte]: https://www.npmjs.com/package/@sveltejs/kit
[npm-rr]: https://www.npmjs.com/package/react-router
[npm-solid]: https://www.npmjs.com/package/@solidjs/start
[npm-tanstack]: https://www.npmjs.com/package/@tanstack/react-start
[npm-adonis]: https://www.npmjs.com/package/@adonisjs/core
[npm-foadonis]: https://www.npmjs.com/package/@foadonis/graphql
[npm-envelop]: https://www.npmjs.com/package/@envelop/core
[npm-envelop-otel]: https://www.npmjs.com/package/@envelop/opentelemetry
[npm-otel]: https://www.npmjs.com/package/@opentelemetry/sdk-node
[npm-armor]: https://www.npmjs.com/package/@escape.tech/graphql-armor
[npm-codegen]: https://www.npmjs.com/package/@graphql-codegen/cli
[npm-inspector]: https://www.npmjs.com/package/@graphql-inspector/cli
[npm-pgboss]: https://www.npmjs.com/package/pg-boss
[npm-graphile-worker]: https://www.npmjs.com/package/graphile-worker
[npm-bullmq]: https://www.npmjs.com/package/bullmq
[npm-openid-client]: https://www.npmjs.com/package/openid-client
[go-gqlgen]: https://pkg.go.dev/github.com/99designs/gqlgen?tab=versions
[go-ggo]: https://pkg.go.dev/github.com/graph-gophers/graphql-go?tab=versions
[go-gin]: https://pkg.go.dev/github.com/gin-gonic/gin?tab=versions
[go-river]: https://pkg.go.dev/github.com/riverqueue/river?tab=versions
[go-asynq]: https://pkg.go.dev/github.com/hibiken/asynq?tab=versions
[go-oidc]: https://pkg.go.dev/github.com/coreos/go-oidc/v3/oidc
[go-oauth2]: https://pkg.go.dev/golang.org/x/oauth2
[mvn-spring-graphql]: https://repo1.maven.org/maven2/org/springframework/graphql/spring-graphql/2.1.0/
[mvn-boot]: https://repo1.maven.org/maven2/org/springframework/boot/spring-boot/4.2.0/
[mvn-dgs]: https://repo1.maven.org/maven2/com/netflix/graphql/dgs/graphql-dgs-spring-graphql-starter/12.1.1/
[mvn-quarkus]: https://repo1.maven.org/maven2/io/quarkus/quarkus-smallrye-graphql/4.0.1/
[mvn-gk]: https://repo1.maven.org/maven2/com/expediagroup/graphql-kotlin-server/11.0.0/
[mvn-graphql-java]: https://repo1.maven.org/maven2/com/graphql-java/graphql-java/26.2/
[mvn-caliban]: https://repo1.maven.org/maven2/com/github/ghostdogpr/caliban_3/3.2.1/
[nuget-hc]: https://www.nuget.org/packages/HotChocolate.AspNetCore
[nuget-gqlnet]: https://www.nuget.org/packages/GraphQL
[nuget-gqlnet-server]: https://www.nuget.org/packages/GraphQL.Server.Transports.AspNetCore
[nuget-hangfire]: https://www.nuget.org/packages/Hangfire.Core
[nuget-quartz]: https://www.nuget.org/packages/Quartz
[nuget-ms-oidc]: https://www.nuget.org/packages/Microsoft.AspNetCore.Authentication.OpenIdConnect
[pypi-straw]: https://pypi.org/project/strawberry-graphql/
[pypi-straw-django]: https://pypi.org/project/strawberry-graphql-django/
[pypi-ariadne]: https://pypi.org/project/ariadne/
[pypi-graphene]: https://pypi.org/project/graphene/#history
[pypi-graphene-django]: https://pypi.org/project/graphene-django/
[pypi-fastapi]: https://pypi.org/project/fastapi/
[pypi-django]: https://pypi.org/project/Django/
[pypi-celery]: https://pypi.org/project/celery/
[pypi-apscheduler]: https://pypi.org/project/APScheduler/
[pypi-procrastinate]: https://pypi.org/project/procrastinate/
[pypi-authlib]: https://pypi.org/project/Authlib/
[pk-lighthouse]: https://packagist.org/packages/nuwave/lighthouse
[pk-gqlphp]: https://packagist.org/packages/webonyx/graphql-php
[pk-laravel]: https://packagist.org/packages/laravel/framework
[pk-socialite]: https://packagist.org/packages/laravel/socialite
[gem-graphql]: https://rubygems.org/gems/graphql/versions
[gem-rails]: https://rubygems.org/gems/rails/versions
[gem-sidekiq]: https://rubygems.org/gems/sidekiq
[gem-solidqueue]: https://rubygems.org/gems/solid_queue
[gem-goodjob]: https://rubygems.org/gems/good_job
[gem-omniauth-oidc]: https://rubygems.org/gems/omniauth_openid_connect
[hex-absinthe]: https://hex.pm/packages/absinthe
[hex-absinthe-plug]: https://hex.pm/packages/absinthe_plug
[hex-absinthe-phoenix]: https://hex.pm/packages/absinthe_phoenix
[hex-phoenix]: https://hex.pm/packages/phoenix
[hex-oban]: https://hex.pm/packages/oban
[hex-oidcc]: https://hex.pm/packages/oidcc
[hex-ueberauth-oidcc]: https://hex.pm/packages/ueberauth_oidcc
[crates-agql]: https://crates.io/crates/async-graphql/versions
[crates-agql-axum]: https://crates.io/crates/async-graphql-axum
[crates-juniper]: https://crates.io/crates/juniper/versions
[crates-juniper-axum]: https://crates.io/crates/juniper_axum
[crates-axum]: https://crates.io/crates/axum/versions
[crates-apalis]: https://crates.io/crates/apalis
[crates-openidconnect]: https://crates.io/crates/openidconnect

### Specs and cross-cutting tooling
[gql-spec]: https://spec.graphql.org/
[gql-over-http]: https://graphql.github.io/graphql-over-http/draft/
[codegen-schema]: https://the-guild.dev/graphql/codegen/docs/config-reference/schema-field
[codegen-resolvers]: https://the-guild.dev/graphql/codegen/plugins/typescript/typescript-resolvers
[codegen-server-preset]: https://the-guild.dev/graphql/codegen/docs/guides/graphql-server-apollo-yoga-with-server-preset
[inspector-diff]: https://the-guild.dev/graphql/inspector/docs/commands/diff
[apollo-kotlin-config]: https://www.apollographql.com/docs/kotlin/advanced/plugin-configuration
[eslint-nri]: https://eslint.org/docs/latest/rules/no-restricted-imports

### Yoga / Apollo / Mercurius / Pothos / Nest / Elysia / Hono
[yoga-graphiql]: https://the-guild.dev/graphql/yoga-server/docs/features/graphiql
[yoga-subs]: https://the-guild.dev/graphql/yoga-server/docs/features/subscriptions
[yoga-mask]: https://the-guild.dev/graphql/yoga-server/docs/features/error-masking
[yoga-ctx]: https://the-guild.dev/graphql/yoga-server/docs/features/context
[yoga-health]: https://the-guild.dev/graphql/yoga-server/docs/features/health-check
[yoga-testing]: https://the-guild.dev/graphql/yoga-server/docs/features/testing
[yoga-express]: https://the-guild.dev/graphql/yoga-server/docs/integrations/integration-with-express
[yoga-fastify]: https://the-guild.dev/graphql/yoga-server/docs/integrations/integration-with-fastify
[yoga-nest]: https://the-guild.dev/graphql/yoga-server/docs/integrations/integration-with-nestjs
[yoga-next]: https://the-guild.dev/graphql/yoga-server/docs/integrations/integration-with-nextjs
[yoga-svelte]: https://the-guild.dev/graphql/yoga-server/docs/integrations/integration-with-sveltekit
[yoga-adonis]: https://the-guild.dev/graphql/yoga-server/docs/integrations/integration-with-adonisjs
[yoga-other]: https://the-guild.dev/graphql/yoga-server/docs/integrations/z-other-environments
[apollo-integrations]: https://www.apollographql.com/docs/apollo-server/integrations/integration-index
[apollo-subs]: https://www.apollographql.com/docs/apollo-server/data/subscriptions
[apollo-errors]: https://www.apollographql.com/docs/apollo-server/data/errors
[apollo-landing]: https://www.apollographql.com/docs/apollo-server/api/plugin/landing-pages
[apollo-versions]: https://www.apollographql.com/docs/apollo-server/previous-versions
[as-next-readme]: https://github.com/apollo-server-integrations/apollo-server-integration-next/blob/main/README.md
[merc-readme]: https://github.com/mercurius-js/mercurius/blob/master/README.md
[merc-opts]: https://github.com/mercurius-js/mercurius/blob/master/docs/api/options.md
[pothos-print]: https://pothos-graphql.dev/docs/guide/printing-schemas
[pothos-errors]: https://pothos-graphql.dev/docs/plugins/errors
[pothos-dl]: https://pothos-graphql.dev/docs/plugins/dataloader
[pothos-auth]: https://pothos-graphql.dev/docs/plugins/scope-auth
[nest-qs]: https://docs.nestjs.com/graphql/quick-start
[nest-subs]: https://docs.nestjs.com/graphql/subscriptions
[nest-sdl]: https://docs.nestjs.com/graphql/generating-sdl
[nest-other]: https://docs.nestjs.com/graphql/other-features
[nest-unions]: https://docs.nestjs.com/graphql/unions-and-enums
[nest-sched]: https://docs.nestjs.com/techniques/task-scheduling
[nest-queues]: https://docs.nestjs.com/techniques/queues
[elysia-yoga]: https://elysiajs.com/plugins/graphql-yoga
[elysia-yoga-md]: https://elysiajs.com/plugins/graphql-yoga.md
[elysia-apollo]: https://elysiajs.com/plugins/graphql-apollo
[hono-gql-readme]: https://github.com/honojs/middleware/blob/main/packages/graphql-server/README.md
[hono-gql-pkg]: https://github.com/honojs/middleware/blob/main/packages/graphql-server/package.json
[hono-gql-src]: https://github.com/honojs/middleware/blob/main/packages/graphql-server/src/index.ts
[express-routing]: https://expressjs.com/en/guide/routing.html
[fastify-routes]: https://fastify.dev/docs/latest/Reference/Routes/
[bullmq-docs]: https://docs.bullmq.io/

### Full-stack frameworks
[next-rh]: https://nextjs.org/docs/app/getting-started/route-handlers
[next-instr]: https://nextjs.org/docs/app/guides/instrumentation
[next-after]: https://nextjs.org/docs/app/api-reference/functions/after
[next-output]: https://nextjs.org/docs/app/api-reference/config/next-config-js/output
[next-selfhost]: https://nextjs.org/docs/app/guides/self-hosting
[nuxt-server]: https://nuxt.com/docs/guide/directory-structure/server
[nitro-plugins]: https://nitro.build/guide/plugins
[nitro-tasks]: https://nitro.build/guide/tasks
[nitro-ws]: https://nitro.build/guide/websocket
[svelte-routing]: https://svelte.dev/docs/kit/routing
[svelte-hooks]: https://svelte.dev/docs/kit/hooks
[svelte-node]: https://svelte.dev/docs/kit/adapter-node
[rr-resource]: https://reactrouter.com/how-to/resource-routes
[solid-api]: https://docs.solidjs.com/solid-start/building-your-application/api-routes
[tanstack-sr]: https://tanstack.com/start/latest/docs/framework/react/guide/server-routes
[adonis-routing]: https://docs.adonisjs.com/guides/basics/routing

### Go
[gqlgen-home]: https://gqlgen.com/
[gqlgen-config]: https://gqlgen.com/config/
[gqlgen-gin]: https://gqlgen.com/recipes/gin/
[gqlgen-pg]: https://pkg.go.dev/github.com/99designs/gqlgen/graphql/playground
[gqlgen-dl]: https://gqlgen.com/reference/dataloaders/
[gqlgen-subs]: https://gqlgen.com/recipes/subscriptions/
[gqlgen-errors]: https://gqlgen.com/reference/errors/
[gqlgen-auth]: https://gqlgen.com/recipes/authentication/
[gqlgen-complexity]: https://gqlgen.com/reference/complexity/
[ggo-readme]: https://github.com/graph-gophers/graphql-go/blob/master/README.md
[river-docs]: https://riverqueue.com/docs

### JVM
[spring-inspect]: https://docs.spring.io/spring-graphql/reference/request-execution.html
[spring-ctrl]: https://docs.spring.io/spring-graphql/reference/controllers.html
[spring-transports]: https://docs.spring.io/spring-graphql/reference/transports.html
[spring-testing]: https://docs.spring.io/spring-graphql/reference/testing.html
[spring-security]: https://docs.spring.io/spring-graphql/reference/security.html
[boot-graphql]: https://docs.spring.io/spring-boot/reference/web/spring-graphql.html
[spring-oauth2]: https://docs.spring.io/spring-security/reference/servlet/oauth2/login/index.html
[spring-sched]: https://docs.spring.io/spring-framework/reference/integration/scheduling.html
[dgs-home]: https://netflix.github.io/dgs/
[dgs-spring]: https://netflix.github.io/dgs/spring-graphql-integration/
[dgs-codegen]: https://netflix.github.io/dgs/generating-code-from-schema/
[quarkus-gql]: https://quarkus.io/guides/smallrye-graphql
[quarkus-sched]: https://quarkus.io/guides/scheduler
[quarkus-oidc]: https://quarkus.io/guides/security-oidc-code-flow-authentication
[gk-gen]: https://opensource.expediagroup.com/graphql-kotlin/docs/schema-generator/schema-generator-getting-started
[gk-spring]: https://opensource.expediagroup.com/graphql-kotlin/docs/server/spring-server/spring-overview
[gk-ktor]: https://opensource.expediagroup.com/graphql-kotlin/docs/server/ktor-server/ktor-overview
[caliban-docs]: https://ghostdogpr.github.io/caliban/docs/
[caliban-schema]: https://ghostdogpr.github.io/caliban/docs/schema.html
[caliban-adapters]: https://ghostdogpr.github.io/caliban/docs/adapters.html

### .NET
[hc-schema]: https://chillicream.com/docs/hotchocolate/v16/defining-a-schema
[hc-cli]: https://chillicream.com/docs/hotchocolate/v16/server/command-line
[hc-endpoints]: https://chillicream.com/docs/hotchocolate/v16/server/endpoints
[hc-mut]: https://chillicream.com/docs/hotchocolate/v16/defining-a-schema/mutations
[hc-dl]: https://chillicream.com/docs/hotchocolate/v16/resolvers-and-data/dataloader
[hc-subs]: https://chillicream.com/docs/hotchocolate/v16/defining-a-schema/subscriptions
[hc-authz]: https://chillicream.com/docs/hotchocolate/v16/securing-your-api/authorization
[hc-authn]: https://chillicream.com/docs/hotchocolate/v16/securing-your-api/authentication
[gqlnet-intro]: https://graphql-dotnet.github.io/docs/getting-started/introduction
[gqlnet-dl]: https://graphql-dotnet.github.io/docs/guides/dataloader
[gqlnet-mig8]: https://graphql-dotnet.github.io/docs/migrations/migration8
[gqlnet-server]: https://github.com/graphql-dotnet/server/blob/master/README.md
[aspnet-hosted]: https://learn.microsoft.com/en-us/aspnet/core/fundamentals/host/hosted-services
[aspnet-oidc]: https://learn.microsoft.com/en-us/aspnet/core/security/authentication/configure-oidc-web-authentication

### Python
[straw-intro]: https://strawberry.rocks/docs
[straw-fastapi]: https://strawberry.rocks/docs/integrations/fastapi
[straw-django]: https://strawberry.rocks/docs/integrations/django
[straw-export]: https://strawberry.rocks/docs/guides/schema-export
[straw-dl]: https://strawberry.rocks/docs/guides/dataloaders
[straw-subs]: https://strawberry.rocks/docs/general/subscriptions
[straw-errors]: https://strawberry.rocks/docs/guides/errors
[straw-perm]: https://strawberry.rocks/docs/guides/permissions
[straw-breaking]: https://strawberry.rocks/docs/breaking-changes
[ariadne-readme]: https://github.com/mirumee/ariadne/blob/main/README.md
[ariadne-objects]: https://github.com/mirumee/ariadne/blob/main/ariadne/objects.py
[ariadne-fastapi]: https://ariadnegraphql.org/server/1.0.0/Integrations/fastapi-integration
[ariadne-dl]: https://ariadnegraphql.org/server/1.0.0/Docs/dataloaders
[graphene-readme]: https://github.com/graphql-python/graphene/blob/master/README.md
[authlib-docs]: https://docs.authlib.org/en/latest/

### PHP
[lh-commands]: https://github.com/nuwave/lighthouse/blob/master/docs/master/api-reference/commands.md
[lh-install]: https://github.com/nuwave/lighthouse/blob/master/docs/master/getting-started/installation.md
[lh-subs]: https://github.com/nuwave/lighthouse/blob/master/docs/master/subscriptions/getting-started.md
[lh-n1]: https://github.com/nuwave/lighthouse/blob/master/docs/master/performance/n-plus-one.md
[lh-errors]: https://github.com/nuwave/lighthouse/blob/master/docs/master/digging-deeper/error-handling.md
[laravel-queues]: https://laravel.com/docs/queues
[laravel-sched]: https://laravel.com/docs/scheduling
[laravel-socialite]: https://laravel.com/docs/socialite

### Ruby / Elixir / Rust
[gqlrb-readme]: https://github.com/rmosolgo/graphql-ruby/blob/master/readme.md
[gqlrb-rake]: https://github.com/rmosolgo/graphql-ruby/blob/master/lib/graphql/rake_task.rb
[gqlrb-dl]: https://graphql-ruby.org/guides/dataloader/overview_md.html
[gqlrb-cable]: https://graphql-ruby.org/guides/subscriptions/action_cable_implementation_md.html
[gqlrb-errors]: https://graphql-ruby.org/guides/mutations/mutation_errors_md.html
[abs-sdl]: https://hexdocs.pm/absinthe/Mix.Tasks.Absinthe.Schema.Sdl.html
[abs-dl]: https://hexdocs.pm/absinthe/dataloader.html
[abs-subs]: https://hexdocs.pm/absinthe/subscriptions.html
[abs-graphiql]: https://hexdocs.pm/absinthe_plug/Absinthe.Plug.GraphiQL.html
[oban-docs]: https://hexdocs.pm/oban/Oban.html
[oban-cron]: https://hexdocs.pm/oban/Oban.Plugins.Cron.html
[agql-readme]: https://github.com/async-graphql/async-graphql/blob/master/README.md
[agql-sdl]: https://docs.rs/async-graphql/latest/async_graphql/struct.Schema.html
[agql-dl]: https://async-graphql.github.io/async-graphql/en/dataloader.html
[agql-subs]: https://async-graphql.github.io/async-graphql/en/subscription.html
[juniper-readme]: https://github.com/graphql-rust/juniper/blob/master/README.md

### Nix
[nixman]: https://nixos.org/manual/nixpkgs/unstable/
[nixos-manual]: https://nixos.org/manual/nixos/unstable/
[nix-packages-json]: https://channels.nixos.org/nixpkgs-unstable/packages.json.br
[nix-channel-rev]: https://github.com/NixOS/nixpkgs/tree/d9479961b0aad699cf4ab2f6b5b4d8751dabeaea
[nix-search]: https://search.nixos.org/packages?channel=unstable
[bun2nix]: https://github.com/nix-community/bun2nix
[uv2nix]: https://github.com/pyproject-nix/uv2nix
[poetry2nix]: https://github.com/nix-community/poetry2nix
[gomod2nix]: https://github.com/nix-community/gomod2nix
[crane]: https://github.com/ipetkov/crane
[sbt-deriv]: https://github.com/zaninime/sbt-derivation

### Added for the snippets section
[hc-getstarted]: https://chillicream.com/docs/hotchocolate/v16/get-started-with-graphql-in-net-core
[hc-queries]: https://chillicream.com/docs/hotchocolate/v16/defining-a-schema/queries
[hc-unions]: https://chillicream.com/docs/hotchocolate/v16/defining-a-schema/unions
[lh-fields]: https://github.com/nuwave/lighthouse/blob/master/docs/master/the-basics/fields.md
[lh-types]: https://github.com/nuwave/lighthouse/blob/master/docs/master/the-basics/types.md
[lh-auth]: https://github.com/nuwave/lighthouse/blob/master/docs/master/security/authentication.md
[lh-typeregistry]: https://github.com/nuwave/lighthouse/blob/master/src/Schema/TypeRegistry.php
[laravel-auth]: https://laravel.com/docs/authentication
[abs-plug]: https://hexdocs.pm/absinthe_plug/Absinthe.Plug.html
[abs-context]: https://hexdocs.pm/absinthe/context-and-authentication.html
[abs-notation]: https://hexdocs.pm/absinthe/Absinthe.Schema.Notation.html
[gqlgen-start]: https://gqlgen.com/getting-started/
[pothos-docs]: https://pothos-graphql.dev/docs/guide/unions
