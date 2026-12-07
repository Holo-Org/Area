Scratch project for [../../docs/backend/DataAccess.research.md](../../docs/backend/DataAccess.research.md),
which answers [Which data-access layer do we use: an ORM or a query builder?](https://github.com/Holo-Org/Area/issues/10).
Throwaway: it answers a question, and the server will not import it.

Three candidates implement one interface, [`store.Store`](store/store.go):

| Folder | Approach | Source of truth |
| --- | --- | --- |
| `sqlcstore/` | SQL first, sqlc generates Go | `migrations/*.sql` and `sqlcstore/query.sql` |
| `entstore/` | Go first, ent generates the client and Atlas the migrations | `entstore/ent/schema/*.go` |
| `bunstore/` | Built at run time by Bun | `migrations/*.sql`, mirrored by hand in struct tags |

`graph/` serves the workflows read over GraphQL with gqlgen, on sqlc's queries, with and without a
dataloader.

`cmd/harness/` starts a throwaway PostgreSQL 18, runs the same scenarios against each candidate and
writes [`RESULTS.md`](RESULTS.md).

```
nix-shell --run 'go run ./cmd/harness'              # everything, about 2 minutes
nix-shell --run 'go run ./cmd/harness run sqlc'     # one candidate, or graphql
```

Regenerating the code:

```
nix-shell --run 'cd sqlcstore && sqlc generate'
nix-shell --run 'go generate ./entstore/ent ./graph'
nix-shell --run 'go run ./cmd/harness ent-diff <name>'   # ent's next migration, from the Go schema
```
