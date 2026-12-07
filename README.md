# PROTOTYPE: does the cost limit reject a query nested too deep?

Throwaway code for the security review of
[Do we keep GraphQL instead of OpenAPI as the client/server contract?](https://github.com/Holo-Org/Area/issues/51),
whose scenario reads "a query nested too deep is rejected by the cost limit", and
for the limits decided in
[Which limits harden the GraphQL endpoint in production?](https://github.com/Holo-Org/Area/issues/75).
The research behind those limits read gqlgen's source and ran nothing; this runs
it. It is not the AREA server. The verdict is in the ticket's comment; this file
only says what is here and how to run it again.

- `graph/schema.graphqls`: a cyclic slice of AREA's schema. `Query.me`,
  `User.workflows(first)`, `Workflow.{owner,nodes,runs(first),services}`,
  `Run.workflow`. Three additions, not in the brief's slice: `Workflow.latestRun`
  (a single-object edge, so that a chain with no list exists), `Query.workflow(id)`
  (the builder's entry point) and `User.email`.
- `graph/model/models.go`: hand-written plain structs without relations, so that
  gqlgen generates a resolver for every relation. `graph/generated.go` and
  `graph/model/models_gen.go` are gqlgen v0.17.98 output
  (`go run github.com/99designs/gqlgen generate`).
- `graph/limits.go`: the decided list bounds and the complexity functions. A list
  costs `count x child` (the form in gqlgen's `docs/content/reference/complexity.md`).
  `PageSize` is the one function that turns `first` into a count, used by both the
  resolvers and the complexity functions. `first` is capped at 100, `nodes` has a
  multiplier of 20. Assumed, not decided: `first` omitted means 20, `services` has
  a multiplier of 10, `first: -1` is a resolver error, `first: 100000` is clamped.
- `graph/resolver.go`, `graph/schema.resolvers.go`: in-memory data (1 user, 50
  workflows, each with 20 nodes, 100 runs, 3 services) and the resolvers.
- `graph/stats.go`: what the evidence calls "resolver calls" (a counter in each
  resolver), "fields executed" (a `FieldInterceptor` counting every field gqlgen
  runs, scalars included) and "cost" (a `CostProbe` that calls
  `complexity.Calculate`, as the stock limit does, and keeps the number for
  `GET /debug/stats`). The stock limit's own number is in its error message;
  `run.sh` prints both and they agree.
- `server.go`: `LIMITS=none` (no limit at all) or `LIMITS=decided`: 64 KiB body
  cap (413, before gqlgen reads the body, with or without Content-Length), parser
  token limit 5,000, `extension.FixedComplexityLimit(1000)`, POST only,
  introspection on, GraphiQL on (the GET page of the team's snippet). Error
  masking, timeouts and request ids are not here: other prototypes cover them.
  `PROBE=off` and `EXPERIMENT_DROP_RULE=<rule>` exist only for the timing runs
  of scenarios 5d and 7b.
- `queries/introspection.graphql`: graphql-js 16.x.x `getIntrospectionQuery()`
  with its defaults, what GraphiQL sends.
- `graph/bounds.go`, `LIMITS=t08` and `run-t08.sh`: the bounds proposed for T08
  against the three attacks the decided limits let through (scenario 9).
  `run-t08.sh` writes `evidence/09-t08-bounds.txt` and `summary-t08.tsv`.
- `run.sh`: builds the server, starts five on ports 43101-43105, runs every
  scenario with curl, writes `evidence/`.
- `evidence/`: the output of the last run, one file per scenario.
  `08-summary.txt` (and `summary.tsv`) has one line per request.
- `flake.nix`, `flake.lock`: nixpkgs-unstable at
  `9166c1c574e359658c018c4a8a852ded7e553a18` (Go 1.27.4, curl 8.23.0, jq 1.8.2).
  `go.mod` pins gqlgen v0.17.98 and gqlparser v2.5.64, the latest releases on
  2026-12-07, as the team's spikes do.

## What each scenario showed

| Scenario | Result |
| --- | --- |
| 1. No limits, `me.workflows(first:100).runs(first:100).workflow.runs(first:100)` | 8.6 MB, 520,102 fields, 10,052 resolver calls, 0.3-0.6 s, 0.9 GiB allocated. A third level on one workflow: 16.4 MB, 1,040,404 fields, 2 GiB allocated. With 50 workflows it would be 50 times that, not run |
| 2. Same queries, decided limits | Refused before any resolver ran. HTTP 200, code `COMPLEXITY_LIMIT_EXCEEDED`, message `operation has complexity 1030101, which exceeds the limit of 1000`. Even the two-list query `workflows(first:100){runs(first:100){id}}` is refused (10,101) |
| 2b. Same `first` at every level | Most `runs` levels accepted (K, two hops each): `first` 100 none, 10 one, 5 two, 3 four, 2 six, 1 333 (1,333 fields at cost 999). Cost bounds work, not depth |
| 3. Builder read, list page | Cost 84 and 41, accepted. Room for 47 scalar fields per node. A list page with each card's nodes costs 861; with nodes and services 1,261, refused |
| 4. Chain of single objects | 50 hops: cost 52, accepted, 51 resolver calls, 0.5 ms. 998 hops accepted (cost 1,000); 999 refused by the parser, not the cost limit: HTTP 422 `GRAPHQL_PARSE_FAILED` "exceeded maximum nesting depth of 1000", with no limit configured |
| 5a. Body size | 66,560 bytes: 413 `request body too large`, Content-Length or chunked. 65,536 passes, 65,537 gets 413 |
| 5b. Tokens | `{ me { id x N } }` has N+5 tokens: 5,000 passes the parser, 5,001 gets HTTP 422 `GRAPHQL_PARSE_FAILED` "exceeded token limit of 5000". A 20,000-character comment or string argument passes under the limit |
| 5c. Aliases | 1,600 aliases of `id` fit in 5,000 tokens and cost 1,601: refused. Largest accepted: 998 aliases (cost 999). 10 aliases of `workflows(first:100)` cost 1,001: refused |
| 5d. Repeated field | `{ me { id id id ... } }` with 4,995 `id` (15 KB, under the token limit) takes 0.5-0.8 s and 287 MiB to validate, before the cost limit runs. 10 at once take 1.2-3 s each. Removing the validation rule `OverlappingFieldsCanBeMerged` brings it to 1.5 ms |
| 6. Introspection | Allowed, HTTP 200, cost 0 for the full GraphiQL query (24 KB answer). `__schema` is not costed at all: 250 aliases of a nested `__schema` walk (16 KB) cost 0 and run 45,500 fields. `__type` is costed. Three nested `fields` levels are refused by the validator (`GRAPHQL_VALIDATION_FAILED`, HTTP 422) |
| 7. Fragments | A depth hidden in fragments is counted (cost 10,201 for two levels). But the limit walks a fragment again at every spread: 2^n spreads in n levels. 24 levels (1 KB) take 0.9-1.4 s, 28 levels 14-26 s and 12 GiB allocated, to answer a refusal. Without the limit the same query is instant |
| 9. Bounds proposed for T08 (`LIMITS=t08`, `run-t08.sh`) | Token limit 2,000, and `graph/bounds.go` before the cost limit: at most 2,000 fields once fragments are expanded (each fragment counted once), at most one `__schema` or `__type`. Fragment bombs of 24, 28 and 40 levels: refused in under 1 ms (`SELECTION_LIMIT_EXCEEDED`), against 0.8 s for 24 levels under the decided limits. `id` x 1,995: 74 ms, ten at once 0.2 s each; 1,996 and more refused by the parser. Two `__schema`, `__schema` with `__type`, or `__schema` twice through root fragments: refused (`INTROSPECTION_LIMIT_EXCEEDED`); 250 aliases no longer parse. GraphiQL's full introspection query, the builder read and the list page: accepted, costs unchanged |

Times vary between runs (this laptop shared CPU with other jobs); the counts do
not.

## Run

```sh
nix develop path:. -c ./run.sh     # or just ./run.sh: it re-enters nix develop itself
```

About one minute. The first run downloads the Go modules. `run.sh` writes
`evidence/` and leaves a binary and logs in `.build/` (untracked). To rebuild the
generated code:

```sh
nix develop path:. -c go run github.com/99designs/gqlgen generate
```

To poke at the servers by hand:

```sh
LIMITS=decided ADDR=127.0.0.1:43102 .build/costlimit &
curl -s -X POST -H 'Content-Type: application/json' -d '{"query":"{ me { workflows(first:100) { runs(first:100) { id } } } }"}' http://127.0.0.1:43102/graphql
curl -s http://127.0.0.1:43102/debug/stats     # cost, resolver calls, fields executed
```
