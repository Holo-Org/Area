# Which limits harden the GraphQL endpoint in production?

Research for Holo-Org/Area issue #75. Gathered on 2026-12-07 from the module
source only: `github.com/99designs/gqlgen` v0.17.98 and
`github.com/vektah/gqlparser/v2` v2.5.64, the versions pinned in
`Bootstrap/spikes/backend-graphql/go-gqlgen/*/go.mod`, read in the Go module
cache, and the Go standard library. Paths below start at the module root:
`G/` for gqlgen, `P/` for gqlparser. Where a fact was read but not run, this
file says "read, not run". The decision itself is in the issue; this file holds
the facts it rests on.

## Short answer

| Concern | What gqlgen v0.17.98 does by default | What exists to change it |
|---|---|---|
| Query cost | No limit | `extension.FixedComplexityLimit`; lists multiplied only by our own complexity functions |
| Query depth | No limit | Nothing built in; a custom extension, or the cost limit with multiplied lists |
| Parser tokens | Unlimited (0) | `Server.SetParserTokenLimit` |
| Request body | Read whole, no limit | `http.MaxBytesReader` around the handler |
| Batched operations | Refused by `transport.POST` | Nothing to do |
| Introspection | Off unless `extension.Introspection{}` is added | Per request, through the operation context |
| GraphiQL assets | jsDelivr, pinned, with SRI, plus one inline script | Asset URLs overridable, so self-hosting is possible |
| Resolver errors | Message reaches the client verbatim | A custom `ErrorPresenter` |
| Panics | Masked as `internal system error` | Already safe |
| "Did you mean" | On | `SetDisableSuggestion` covers two rules only |

## 1. Query cost

- `FixedComplexityLimit(limit, opts...)` wraps `ComplexityLimit`
  (`G/graphql/handler/extension/complexity.go:34-42`), an
  `OperationContextMutator` that computes the operation's cost and rejects it
  over the limit (`complexity.go:63-87`).
- A field costs 1 plus its children; scalars and enums cost 1 by default
  (`G/complexity/complexity.go`, `fieldComplexity`; `G/complexity/option.go`).
- **Lists are not multiplied by default.** A list costs `count × child` only
  through a generated `Config.Complexity` function of the form
  `func(childComplexity, count int) int`
  (`G/docs/content/reference/complexity.md:80-103`). gqlgen.yml has no option
  for it besides `omit_complexity` (`G/codegen/config/config.go:45`). A custom
  function's result is used only when it is 1 or more.
- Over the limit: message `operation has complexity N, which exceeds the limit
  of M`, code `COMPLEXITY_LIMIT_EXCEEDED` (`complexity.go:12, 78-86`). The code
  is not registered in `G/graphql/errcode/codes.go:20-23`, so the HTTP status is
  200, although the struct's doc comment says 422.
- `__schema` subtrees are skipped; `__type` is counted (read, not run).
- A named fragment is re-walked at every spread (gqlgen issue 4420, open).

## 2. Query depth

- gqlgen has no depth limit: none in its non-test code or its docs.
- gqlparser has two nearby limits, neither a query-depth limit:
  `MaxNestingDepth = 1000`, a parser stack guard (`P/parser/parser.go:33`), and
  the `MaxIntrospectionDepth` rule, which caps `__Type` list nesting at 3
  (`P/validator/rules/max_introspection_depth.go:9-18`, on in `rules.go:39`).
- The only package found is `github.com/oyyblin/gqlgen-depth-limit-extension`:
  MIT, one release, last pushed 2023-02-10. Its code was not read.
- Nesting only multiplies the server's work through lists. Once every list
  multiplies its child's cost, an over-deep query that does real work is over
  the cost limit; a chain of single objects costs one per level.

## 3. Parser tokens

- `Server.SetParserTokenLimit(limit int)` (`G/graphql/handler/server.go:94`)
  calls `parser.ParseQueryWithTokenLimit` (`G/graphql/executor/executor.go:268`).
  Default 0, unlimited (`executor.go:16, 44`; `P/parser/query.go:13`).
- Over the limit: `exceeded token limit of N` (`P/parser/parser.go:136-137`),
  code `GRAPHQL_PARSE_FAILED`, HTTP 422 (`executor.go:269-275`).
- Every `next()` call counts one token (`P/parser/parser.go:130-145`), including
  punctuation, aliases, directives and comments: a comment is consumed through
  `next()` (`parser.go:61-74`). A comment or a string literal of any length is one
  token. The `variables` JSON is not parsed by gqlparser and uses no token.
- No separate limit on aliases, directives or operations per document.

## 4. Request size

- `transport.POST` reads the body with a plain `io.ReadAll`
  (`G/graphql/handler/transport/http_post.go:88`); only `MultipartForm` has
  `MaxUploadSize` (`http_form_multipart.go:16, 69`).
- Under `http.MaxBytesReader`, the read fails with `http: request body too
  large`, and gqlgen answers a GraphQL error `could not read request body: …`
  with HTTP 200, since that path writes no status (`http_post.go:88-94`). A 413
  needs a check before gqlgen reads the body.
- The two limits do not overlap: 64 KiB of `{ a a a … }` is about 32,000 tokens,
  and a body of large variables or one long comment passes any token limit.

## 5. Batching

`transport.POST` decodes one JSON object into `graphql.RawParams`
(`http_post.go:96-98`) and refuses an array. No batching code was found in the
transport directory (read, not run).

## 6. Introspection

- `OperationContext.DisableIntrospection` starts `true`
  (`G/graphql/executor/executor.go:59`); `extension.Introspection{}` sets it to
  `false` (`extension/introspection.go:31`).
- It can be set per request, in `AroundOperations` or an
  `OperationContextMutator` (`G/docs/content/reference/introspection.md:39-55`).
- When off, `__schema` and `__type` resolve to the error `introspection
  disabled` with HTTP 200 (`G/graphql/execution_context_state.go:111-123`);
  `__typename` is still served (`G/codegen/object.gotpl:72`).

## 7. GraphiQL

- `playground.Handler` serves GraphiQL 4.1.2, React 18.2.0 and
  `@graphiql/plugin-explorer` 4.0.6 from `https://cdn.jsdelivr.net/npm/…`, each
  with an SRI sha256 and `crossorigin="anonymous"`
  (`G/graphql/playground/playground.go:22-60, 325-352`).
- The page has one inline `<script>` (`playground.go:74`), so its CSP needs that
  script's hash, a nonce, or `unsafe-inline`.
- `WithGraphiqlVersion`, `WithGraphiqlReactVersion` and
  `WithGraphiqlPluginExplorerVersion` override the URLs and hashes
  (`playground.go:204-229`); gqlgen serves no assets itself.

## 8. Errors

- `handler.New` installs `DefaultErrorPresenter` and `DefaultRecover`
  (`G/graphql/executor/executor.go:38-46`).
- `DefaultErrorPresenter` sets the message to `err.Error()`
  (`G/graphql/error.go:12-20`; `P/gqlerror/error.go:322-331`): a resolver's Go
  error reaches the client verbatim.
- `DefaultRecover` logs the panic to stderr and returns `internal system error`
  (`G/graphql/recovery.go:14-19`); a panic in `ServeHTTP` gives HTTP 500 with the
  same message (`G/graphql/handler/server.go:117-127`).

## 9. `handler.NewDefaultServer`

Deprecated, "not suitable for production use"
(`G/graphql/handler/server.go:34-47`). It adds the WebSocket, OPTIONS, GET, POST
and multipart transports, a 1,000-entry query cache, introspection and automatic
persisted queries; no cost limit, presenter or recovery of its own
(`server.go:48-67`).

## 10. "Did you mean" suggestions

- `FieldsOnCorrectType`, `KnownArgumentNames`, `KnownTypeNames` and
  `ValuesOfCorrectType` append suggestions
  (`P/validator/rules/fields_on_correct_type.go:28-37`).
- `Server.SetDisableSuggestion(true)` (`G/graphql/handler/server.go:98`) swaps
  only `FieldsOnCorrectType` and `ScalarLeafs` (`executor.go:297-305`); the
  other rules need `SetValidationRulesFn` and their `…WithoutSuggestions`
  variants (read, not run).
