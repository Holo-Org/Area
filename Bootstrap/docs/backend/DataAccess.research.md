# Choosing the server's data-access layer

*Research date: 2026-12-07. It answers [Which data-access layer do we use: an ORM or a query
builder?](https://github.com/Holo-Org/Area/issues/10), on the [map of the decisions the MVP depends
on](https://github.com/Holo-Org/Area/issues/6). Versions were read from proxy.golang.org, the
libraries' repositories and nixpkgs-unstable on 2026-12-06. Side-by-side code is in
[§4](#4-parallel-code-snippets). The runnable proof of concept is in
[`Bootstrap/spikes/backend-data-access/`](../../spikes/backend-data-access/), and its measured output
in [`RESULTS.md`](../../spikes/backend-data-access/RESULTS.md).*

---

## 1. TL;DR

Fixed by earlier decisions: a Go server with gqlgen, chosen because it is schema-first
([#7](https://github.com/Holo-Org/Area/issues/7)); PostgreSQL 18 with an owner role for migrations and
an application role for data ([#9](https://github.com/Holo-Org/Area/issues/9)); expand/contract
migrations with down-migrations ([#19](https://github.com/Holo-Org/Area/issues/19)); and a hooks store
whose guarantees are a unique key, `ON CONFLICT DO NOTHING` with its row count, and a cursor written in
the same transaction ([#8](https://github.com/Holo-Org/Area/issues/8)).

Three ways to sit between Go and PostgreSQL, one representative each, all run on the same scenarios:

| Approach | Representative | Verdict (judgement) |
| --- | --- | --- |
| **(a) SQL first**: SQL schema and queries are the source, Go code is generated | **sqlc** 1.31.1 on pgx v5 | **Proposed.** Every value travels as a bind parameter, a query that does not match the schema fails at generation, and the hooks store is written exactly as the SQL we measured in #8. The same argument as gqlgen. |
| (b) Go first: the schema is Go code, the client and migrations are generated | ent 0.14.6, migrations by Atlas's library | Runner-up. Safe and type-checked, but it cannot express the `(hook_id, event_id)` primary key, it hides the row count the deduplication relies on, and it adds 17,665 generated lines. |
| (c) Built at run time: no generation, structs mapped by tags | Bun 1.3.0 | Set aside. It escapes values into the SQL text instead of binding them, and a wrong column name compiles and passes until that query first runs. |

**Proposal, pending the team's approval: sqlc with `pgxpool` (pgx ≥ 5.13.0), migrations with goose.**
GORM was not run; its own security page settles the question it raises ([§7](#7-gorm-by-reading)).

The three candidates do not differ on correctness: all three passed every scenario. They differ on
what a mistake costs and on what reaches the database.

The one read where sqlc needs more hand-written code than the others, a workflow with its nodes, is
not how gqlgen resolves it anyway: gqlgen calls a resolver per workflow for `nodes`, and its
documentation batches those calls with a dataloader. Over sqlc, that loader is the same `= ANY($1)`
query, and a page costs 2 statements instead of 11 ([Snippet 4](#snippet-4-the-same-read-through-gqlgen-with-a-dataloader)).

## 2. Scope

### 2.1 What the data-access layer must do

- The hooks store's transaction: record the event with `ON CONFLICT DO NOTHING`, read the row count
  (1 means a new event), start an execution only then, and upsert the cursor, all in one transaction.
- The API's reads: mostly fixed queries, such as an owner's workflows with their nodes, paged by
  keyset. Lists filtered or sorted at the user's choice are **not** an MVP need (decided on #10), so a
  candidate only has to show it can get there later.
- Keep user input out of the SQL text.
- Work with migrations that run up and down, under the owner role, on NixOS and in Docker Compose.

### 2.2 Why these three representatives

- **sqlc** for (a). [go-jet](https://github.com/go-jet/jet) also generates code, but supports pgx v5
  only on an experimental branch and generates from a live database rather than from files.
- **ent** for (b): the schema is Go, and both the client and the migrations come from it. It also has
  a gqlgen integration (entgql). GORM is the better-known ORM but is struct-first with optional
  generation; it is covered by reading in §7.
- **Bun** for (c): the most active builder (62 commits in the 90 days to 6 December 2026). goqu
  inlines values by default, squirrel declares itself in maintenance, and sqlx has had no commit since
  January 2025.

### 2.3 Not covered

Plain pgx without a layer: sqlc's output *is* plain pgx, generated, so writing it by hand gives up the
schema check and gains nothing. Database-generated GraphQL (Hasura, PostGraphile) was excluded with the
backend choice.

## 3. Results

Every candidate ran the same harness through one interface,
[`store.Store`](../../spikes/backend-data-access/store/store.go), on PostgreSQL 18.7 with default
settings. A pgx tracer on the connection recorded every statement as it reached the driver, so the
three are observed at the same point. Full output: [`RESULTS.md`](../../spikes/backend-data-access/RESULTS.md).

| Scenario | sqlc | ent | Bun |
| --- | --- | --- | --- |
| Migrations: all up, all down (no table left), up again | ✅ 2 hand-written files | ✅ 1 generated file | ✅ the same 2 files as sqlc |
| Race: 1000 events, each ingested by 8 connections at once, 5 runs | ✅ one workflow per event, 5 of 5; 0.27 to 0.30 s a run | ✅ 5 of 5; 0.31 to 0.32 s | ✅ 5 of 5; 0.30 to 0.31 s |
| Crash (a): engine killed by SIGKILL mid-ingestion of 20,000 events, 5 runs | ✅ stopped mid-stream 5 of 5; cursor, events and executions agreed 5 of 5; all 20,000 once after resuming | ✅ same | ✅ same |
| Crash (b): `pg_ctl -m immediate` mid-ingestion, 5 runs | ✅ same | ✅ same | ✅ same |
| Injection probe: 9 hostile event ids, a hostile hook id and channel | ✅ stored byte for byte, nothing dropped; **45 of 45 statements bound the values** | ✅ same; **45 of 45 bound** | ✅ stored byte for byte, nothing dropped; **0 of 45 bound: all 45 inlined the values, escaped** |
| API read: 25 workflows × 3 nodes, pages of 10, another owner's 25 alongside | ✅ 2 statements a page (no N+1) | ✅ 2 a page | ✅ 2 a page |
| A misspelt column (`cursor` → `curser`) | ❌ `sqlc generate`: `column "curser" does not exist` | ❌ `go build`: `state.Curser undefined` | ✅ builds; passes the race; fails only when the cursor query first runs: `column "curser" of relation "hook_state" does not exist (SQLSTATE 42703)` |
| Hand-written lines (store, queries, schema) | 141, plus 53 lines of migrations | 308 | 145, plus the same migrations |
| Generated lines | 233 | 17,665, plus 43 lines of migration | 0 |

The race and the crashes are the scenarios of the PostgreSQL prototype
([#8](https://github.com/Holo-Org/Area/issues/8)), now in Go, through each layer. Speed does not separate
the candidates; it is reported only to show none is pathological.

## 4. Parallel code snippets

All snippets implement the same thing on the same AREA domain. **Snippet 1**: the hooks tables.
**Snippet 2**: `Ingest`, the hooks store's transaction. **Snippet 3**: an owner's workflows with their
nodes, paged by keyset. **Snippet 4**: the same read as a GraphQL query through gqlgen, over sqlc only.
Each is the code that ran; imports are cut.

### Snippet 1: the hooks tables

#### sqlc and Bun: hand-written goose migration
✅ executed: goose v3.30.2 as a library, up, down to zero, up again. sqlc reads the same files as its
schema (`schema: ../migrations` in `sqlc.yaml`).

`migrations/00001_hooks.sql`
```sql
-- +goose Up
CREATE TABLE hook_state (
    hook_id TEXT PRIMARY KEY,
    cursor  BIGINT NOT NULL
);

CREATE TABLE processed_events (
    hook_id        TEXT NOT NULL,
    event_id       TEXT NOT NULL,
    first_seen_via TEXT NOT NULL,
    seen_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (hook_id, event_id)
);

CREATE TABLE executions (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    hook_id          TEXT NOT NULL,
    event_id         TEXT NOT NULL,
    via              TEXT NOT NULL,
    event_created_at TIMESTAMPTZ NOT NULL,
    started_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE executions;
DROP TABLE processed_events;
DROP TABLE hook_state;
```

Bun then mirrors the columns by hand in struct tags:

```go
type ProcessedEvent struct {
	bun.BaseModel `bun:"table:processed_events"`
	HookID        string `bun:"hook_id,pk"`
	EventID       string `bun:"event_id,pk"`
	FirstSeenVia  string `bun:"first_seen_via"`
}
```

#### ent: Go schema, migration generated by Atlas's library
✅ executed: ent v0.14.6 (`go tool ent generate --feature sql/upsert,sql/versioned-migration`), then
`go run ./cmd/harness ent-diff init`, which replays the existing migrations on an empty database and
writes the difference in goose's format, down-migration included.

`entstore/ent/schema/hooks.go` (excerpt)
```go
// ProcessedEvent carries a surrogate id because ent identifies every row by a
// single column: the (hook_id, event_id) key the deduplication relies on is a
// unique index instead of the primary key.
type ProcessedEvent struct{ ent.Schema }

func (ProcessedEvent) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("hook_id").Immutable(),
		field.String("event_id").Immutable(),
		field.String("first_seen_via").Immutable(),
		field.Time("seen_at").Default(time.Now).Immutable(),
	}
}

func (ProcessedEvent) Indexes() []ent.Index {
	return []ent.Index{index.Fields("hook_id", "event_id").Unique()}
}
```

`entstore/migrations/20261207102042_init.sql` (generated, excerpt)
```sql
-- +goose Up
CREATE TABLE "processed_events" ("id" bigint NOT NULL GENERATED BY DEFAULT AS IDENTITY, "hook_id" character varying NOT NULL, "event_id" character varying NOT NULL, "first_seen_via" character varying NOT NULL, "seen_at" timestamptz NOT NULL, PRIMARY KEY ("id"));
CREATE UNIQUE INDEX "processedevent_hook_id_event_id" ON "processed_events" ("hook_id", "event_id");
-- +goose Down
DROP INDEX "processedevent_hook_id_event_id";
DROP TABLE "processed_events";
```

### Snippet 2: `Ingest`, the hooks store's transaction

#### sqlc
✅ executed: sqlc v1.31.1 (`sqlc generate`, `sqlc compile`), pgx v5.13.0 `pgxpool`. The race, both
crashes and the injection probe passed.

`sqlcstore/query.sql` (excerpt)
```sql
-- name: RecordEvent :execrows
INSERT INTO processed_events (hook_id, event_id, first_seen_via)
VALUES ($1, $2, $3)
ON CONFLICT (hook_id, event_id) DO NOTHING;

-- name: StartExecution :exec
INSERT INTO executions (hook_id, event_id, via, event_created_at)
VALUES ($1, $2, $3, $4);

-- name: SetCursor :exec
INSERT INTO hook_state (hook_id, cursor)
VALUES ($1, $2)
ON CONFLICT (hook_id) DO UPDATE SET cursor = EXCLUDED.cursor;
```

`sqlcstore/store.go`
```go
func (s *Store) Ingest(ctx context.Context, hookID string, ev store.Event, via string, newCursor *int64) (bool, error) {
	started := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		recorded, err := q.RecordEvent(ctx, db.RecordEventParams{HookID: hookID, EventID: ev.ID, FirstSeenVia: via})
		if err != nil {
			return err
		}
		if recorded == 1 {
			started = true
			err = q.StartExecution(ctx, db.StartExecutionParams{
				HookID: hookID, EventID: ev.ID, Via: via,
				EventCreatedAt: pgtype.Timestamptz{Time: ev.CreatedAt, Valid: true},
			})
			if err != nil {
				return err
			}
		}
		if newCursor != nil {
			return q.SetCursor(ctx, db.SetCursorParams{HookID: hookID, Cursor: *newCursor})
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	return started, nil
}
```

What reached the driver for the first hostile event:
```sql
INSERT INTO processed_events (hook_id, event_id, first_seen_via)
VALUES ($1, $2, $3)
ON CONFLICT (hook_id, event_id) DO NOTHING
-- bind parameters: "x'); DROP TABLE executions;--", "' OR '1'='1", "poll'); DELETE FROM hook_state;--"
```

#### ent
✅ executed: ent v0.14.6 over pgx v5.13.0 through `database/sql` (`stdlib.OpenDB`). Same scenarios
passed.

`entstore/store.go`
```go
func (s *Store) Ingest(ctx context.Context, hookID string, ev store.Event, via string, newCursor *int64) (bool, error) {
	started := false
	err := withTx(ctx, s.client, func(tx *ent.Tx) error {
		_, err := tx.ProcessedEvent.Create().
			SetHookID(hookID).SetEventID(ev.ID).SetFirstSeenVia(via).
			OnConflictColumns(processedevent.FieldHookID, processedevent.FieldEventID).
			DoNothing().
			ID(ctx)
		switch {
		case errors.Is(err, stdsql.ErrNoRows):
		case err != nil:
			return err
		default:
			started = true
			err = tx.Execution.Create().
				SetHookID(hookID).SetEventID(ev.ID).SetVia(via).SetEventCreatedAt(ev.CreatedAt).
				Exec(ctx)
			if err != nil {
				return err
			}
		}
		if newCursor != nil {
			return tx.HookState.Create().
				SetID(hookID).SetCursor(*newCursor).
				OnConflictColumns(hookstate.FieldID).
				UpdateCursor().
				Exec(ctx)
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	return started, nil
}
```

`withTx` (commit, or roll back on error) is ours: ent documents the pattern but does not provide it.

What reached the driver:
```sql
INSERT INTO "processed_events" ("hook_id", "event_id", "first_seen_via", "seen_at") VALUES ($1, $2, $3, $4) ON CONFLICT ("hook_id", "event_id") DO NOTHING RETURNING "id"
-- bind parameters: "x'); DROP TABLE executions;--", "' OR '1'='1", "poll'); DELETE FROM hook_state;--", 2026-12-07T10:25:15.373728Z
```

#### Bun
✅ executed: Bun v1.3.0 with `pgdialect` over pgx v5.13.0 through `database/sql`. Same scenarios
passed.

`bunstore/store.go`
```go
func (s *Store) Ingest(ctx context.Context, hookID string, ev store.Event, via string, newCursor *int64) (bool, error) {
	started := false
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.NewInsert().
			Model(&ProcessedEvent{HookID: hookID, EventID: ev.ID, FirstSeenVia: via}).
			On("CONFLICT (hook_id, event_id) DO NOTHING").
			Exec(ctx)
		if err != nil {
			return err
		}
		recorded, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if recorded == 1 {
			started = true
			_, err = tx.NewInsert().
				Model(&Execution{HookID: hookID, EventID: ev.ID, Via: via, EventCreatedAt: ev.CreatedAt}).
				ExcludeColumn("id").
				Exec(ctx)
			if err != nil {
				return err
			}
		}
		if newCursor != nil {
			_, err = tx.NewInsert().
				Model(&HookState{HookID: hookID, Cursor: *newCursor}).
				On("CONFLICT (hook_id) DO UPDATE").
				Set("cursor = EXCLUDED.cursor").
				Exec(ctx)
		}
		return err
	})
	if err != nil {
		return false, err
	}
	return started, nil
}
```

What reached the driver:
```sql
INSERT INTO "processed_events" AS "processed_event" ("hook_id", "event_id", "first_seen_via") VALUES ('x''); DROP TABLE executions;--', ''' OR ''1''=''1', 'poll''); DELETE FROM hook_state;--') ON CONFLICT (hook_id, event_id) DO NOTHING
-- bind parameters: none
```

### Snippet 3: an owner's workflows with their nodes, paged by keyset

#### sqlc
✅ executed: 2 statements a page; `ANY($1::bigint[])` loads every page's nodes at once.

`sqlcstore/query.sql` (excerpt)
```sql
-- name: WorkflowsPage :many
SELECT id, owner_id, name, enabled
FROM workflows
WHERE owner_id = sqlc.arg(owner_id) AND id > sqlc.arg(after)
ORDER BY id
LIMIT sqlc.arg(page_size);

-- name: NodesOfWorkflows :many
SELECT id, workflow_id, position, kind
FROM nodes
WHERE workflow_id = ANY(sqlc.arg(workflow_ids)::bigint[])
ORDER BY workflow_id, position;
```

`sqlcstore/store.go`
```go
func (s *Store) WorkflowsPage(ctx context.Context, ownerID, after int64, limit int32) ([]store.Workflow, error) {
	rows, err := s.q.WorkflowsPage(ctx, db.WorkflowsPageParams{OwnerID: ownerID, After: after, PageSize: limit})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	ids := make([]int64, len(rows))
	byID := make(map[int64]*store.Workflow, len(rows))
	page := make([]store.Workflow, len(rows))
	for i, w := range rows {
		ids[i] = w.ID
		page[i] = store.Workflow{ID: w.ID, OwnerID: w.OwnerID, Name: w.Name, Enabled: w.Enabled}
		byID[w.ID] = &page[i]
	}
	nodes, err := s.q.NodesOfWorkflows(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, n := range nodes {
		w := byID[n.WorkflowID]
		w.Nodes = append(w.Nodes, store.Node{ID: n.ID, Position: n.Position, Kind: n.Kind})
	}
	return page, nil
}
```

#### ent
✅ executed: 2 statements a page; `WithNodes` eager-loads with `IN ($1, …, $10)`.

```go
rows, err := s.client.Workflow.Query().
	Where(workflow.OwnerID(ownerID), workflow.IDGT(after)).
	Order(workflow.ByID()).
	Limit(int(limit)).
	WithNodes(func(q *ent.NodeQuery) { q.Order(node.ByPosition()) }).
	All(ctx)
```

#### Bun
✅ executed: 2 statements a page; `Relation` loads with `IN (1, 3, 5, …)`, values inlined.

```go
var rows []Workflow
err := s.db.NewSelect().
	Model(&rows).
	Relation("Nodes", func(q *bun.SelectQuery) *bun.SelectQuery { return q.Order("position") }).
	Where("owner_id = ?", ownerID).
	Where("id > ?", after).
	Order("id").
	Limit(int64(limit)).
	Scan(ctx)
```

The read is where sqlc costs the most code: it has no relation loading, so stitching the nodes to
their workflows is hand-written (15 lines). ent and Bun do it in one call. Snippet 4 shows where that
stitching goes once the read is served by gqlgen.

### Snippet 4: the same read through gqlgen, with a dataloader

gqlgen does not ask the data layer for "workflows with their nodes". It resolves `workflows`, then
calls the `nodes` resolver once per workflow in the response, and only if the client asked for
`nodes`. Its documentation batches those calls with a dataloader, `vikstrous/dataloadgen`
([gqlgen dataloaders][gqlgen-dl]). So the eager loading ent and Bun offer in Snippet 3 has no caller
in a plain gqlgen resolver, and the stitching sqlc needed becomes the loader's batch function.

#### sqlc + gqlgen + dataloadgen
✅ executed: gqlgen v0.17.98 (`go tool gqlgen generate`), dataloadgen v0.0.10, the sqlc queries of
Snippet 3 unchanged, gqlgen's handler called in-process. The same 25 workflows came back in both
runs below, nodes in position order, none of the other owner's.

| Nodes resolved by | Statements per page of 10 |
| --- | --- |
| One `NodesOfWorkflows` call per workflow | 11, 11, 6, then 1 for the empty last page |
| The dataloader | 2, 2, 2, then 1 |

`graph/schema.graphqls`
```graphql
type Query {
  "The signed-in owner's workflows, in id order, after the given id."
  workflows(after: ID, first: Int!): [Workflow!]!
}

type Workflow { id: ID! name: String! enabled: Boolean! nodes: [Node!]! }

type Node { id: ID! position: Int! kind: String! }
```

`graph/gqlgen.yml` (excerpt): the GraphQL types bind straight to sqlc's generated structs, with no
model layer in between.
```yaml
models:
  ID:
    model:
      - area/dataaccess/graph.Int64ID
  Int:
    model:
      - github.com/99designs/gqlgen/graphql.Int32
  Workflow:
    model: area/dataaccess/sqlcstore/db.Workflow
    fields:
      nodes:
        resolver: true
  Node:
    model: area/dataaccess/sqlcstore/db.Node
```

`graph/resolver.go` (stubs generated, bodies hand-written)
```go
func (r *queryResolver) Workflows(ctx context.Context, after *int64, first int32) ([]*db.Workflow, error) {
	var from int64
	if after != nil {
		from = *after
	}
	rows, err := r.Q.WorkflowsPage(ctx, db.WorkflowsPageParams{OwnerID: OwnerFrom(ctx), After: from, PageSize: first})
	if err != nil {
		return nil, err
	}
	page := make([]*db.Workflow, len(rows))
	for i := range rows {
		page[i] = &rows[i]
	}
	return page, nil
}

func (r *workflowResolver) Nodes(ctx context.Context, obj *db.Workflow) ([]*db.Node, error) {
	return LoadersFrom(ctx).Nodes.Load(ctx, obj.ID)
}
```

`graph/loaders.go` (excerpt)
```go
type Loaders struct {
	Nodes *dataloadgen.Loader[int64, []*db.Node]
}

func NewLoaders(q *db.Queries) *Loaders {
	return &Loaders{Nodes: dataloadgen.NewLoader(nodesOfWorkflows(q), dataloadgen.WithWait(time.Millisecond))}
}

// nodesOfWorkflows answers in the order of workflowIDs, as dataloadgen
// matches results to keys by position; a workflow with no node gets an empty
// list, not a missing entry.
func nodesOfWorkflows(q *db.Queries) func(ctx context.Context, workflowIDs []int64) ([][]*db.Node, []error) {
	return func(ctx context.Context, workflowIDs []int64) ([][]*db.Node, []error) {
		rows, err := q.NodesOfWorkflows(ctx, workflowIDs)
		if err != nil {
			errs := make([]error, len(workflowIDs))
			for i := range errs {
				errs[i] = err
			}
			return nil, errs
		}
		byWorkflow := make(map[int64][]*db.Node, len(workflowIDs))
		for i := range rows {
			byWorkflow[rows[i].WorkflowID] = append(byWorkflow[rows[i].WorkflowID], &rows[i])
		}
		nodes := make([][]*db.Node, len(workflowIDs))
		for i, id := range workflowIDs {
			nodes[i] = byWorkflow[id]
			if nodes[i] == nil {
				nodes[i] = []*db.Node{}
			}
		}
		return nodes, nil
	}
}

// Middleware gives every request its own loaders, so that nothing is cached
// across requests, nor across owners.
func Middleware(q *db.Queries, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), loadersKey, NewLoaders(q))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

What reached the driver for one page: the two sqlc queries of Snippet 3, unchanged.

The batch function is written once per relation and does not depend on the page or the caller, so
sqlc's extra code does not grow with the number of reads. Bun would need the same loader here: its
eager loading does not fit a resolver that sees one workflow at a time. ent's GraphQL extension,
entgql, may avoid the loader by loading what the query selects; this proof of concept did not try it.

## 5. Things that only showed up by running the snippets

- **`database/sql` closes all but 2 idle connections by default.** ent and Bun go through it. In the
  race, 8 writers a time made it close and reopen 6 connections per event, and macOS ran out of local
  ports (`connect: can't assign requested address`) in the third run. `SetMaxIdleConns` equal to
  `SetMaxOpenConns` fixed it. sqlc on `pgxpool` keeps its connections and never hit it.
- **ent cannot make `(hook_id, event_id)` the primary key.** ent identifies every row by one column, so
  `processed_events` gets a surrogate `id`, and the deduplication key becomes a unique index. It holds
  in every scenario, but the table no longer says what identifies an event.
- **ent reports a skipped conflict only as `sql.ErrNoRows`.** On PostgreSQL ent appends `RETURNING
  "id"`, so a conflict returns no row and `ID(ctx)` returns `sql.ErrNoRows`. ent's docs do not say so;
  the row count that #8 relies on is not available.
- **ent's generated schema drifts from what we would write.** `seen_at` and `started_at` get no database
  default: ent fills them from the Go clock. `kind` becomes `character varying` with no `CHECK`: the
  enum is enforced in Go only. Identities are `BY DEFAULT`, not `ALWAYS`, so a hand-written insert can
  set an id.
- **ent's migrations need no Atlas CLI and no licence.** ent writes them through Atlas's Go library
  (Apache-2.0), in goose's format, with a `-- +goose Down` section computed from the reverse of each
  change. The free Atlas CLI in nixpkgs cannot run down-migrations, but here goose runs them.
- **Bun's `?` placeholders are filled in by Bun, in Go.** Even through pgx's extended protocol, Bun
  sends finished SQL text with no bind parameters, its values escaped (`'` doubled). The hostile
  values, including a backslash and a `?`, came back byte for byte, so the escaping is correct on
  PostgreSQL's default `standard_conforming_strings = on`.
- **Bun built and passed the race with a misspelt column.** The race does not touch the cursor; only
  the first query that did failed.
- **sqlc's numbered and named parameters mix badly.** `$1` and `sqlc.arg(after)` in one query numbered
  the named one `$3`, after `LIMIT $2`; generation accepted it, but the SQL became harder to read. All
  named, as in the final query, reads in order.
- **gqlgen writes an `int64` ID as a JSON number.** Mapping GraphQL's `ID` to sqlc's `int64` with
  gqlgen's `graphql.Int64` serialises it as `42`, where the GraphQL spec serialises an ID as a string.
  gqlgen's string form, `IntID`, exists only for Go's `int`. A small `Int64ID` marshaller
  (`graph/id.go`) writes `"42"`, and accepts a string or an integer on input, as the spec allows.
- **dataloadgen matches results to keys by position.** The batch function must answer in the order
  of the keys, and give a workflow with no node an empty list: its map-based variant,
  `NewMappedLoader`, returns `ErrNotFound` for a missing key instead.
- **The loaders live for one request.** gqlgen's documentation creates them in an HTTP middleware;
  a loader shared across requests would cache one owner's nodes for the next.
- **`go tool` registers ent's generator in `go.mod`.** Go 1.24 and later keeps `go generate` on the
  pinned ent version without a `tools.go`, but its dependencies enter `go.sum`, and so the Nix
  `vendorHash`.

## 6. Security consequences

| | sqlc | ent | Bun |
| --- | --- | --- | --- |
| Where values go | Bind parameters, on pgx's extended protocol | Bind parameters, through `database/sql` | Escaped into the SQL text by Bun |
| APIs that take raw SQL strings | None in the generated code; the SQL is reviewed as files | `sql.P`, `sql.ExprP`, the `sql/execquery` and `sql/modifier` features | `Where`, `ColumnExpr`, `TableExpr`, `OrderExpr`, `Join`, and `bun.Safe`, which inserts a string unquoted |
| Mistakes caught before running | Schema and query mismatch at generation; Go types at build | Go types at build | None |
| Advisories, last 3 years | None | None | GO-2025-3765, in Bun's own `pgdriver` only (not used here) |

For all three:

- **pgx must be 5.13.0 or later.** GO-2026-5004 and GHSA-j38q-h3ph-jjpq are SQL injections in pgx's
  simple protocol, fixed in 5.9.2 and 5.12.0; GHSA-95fj-3fxw-g62g (`require_auth` skipped) is fixed in
  5.12.0, GHSA-w9rp-vfrh-q8vv (a panic) in 5.13.0. The two injections affect only the simple protocol,
  which none of the candidates turned on. Bun's PostgreSQL guide shows turning it on: we do not follow
  that sample.
- **No library makes dynamic identifiers safe.** A future user-chosen sort order cannot be a bind
  parameter in any of them; it needs a whitelist of columns, whatever the layer.
- **Never call a third-party service inside the transaction** ([#9](https://github.com/Holo-Org/Area/issues/9)).
  All three take a callback for the transaction, which makes it easy to slip a call in; reviewers
  should check that `Ingest`-like callbacks hold only database calls.
- **The owner and application roles are unaffected.** All three run as the application role; only
  goose, at deployment, runs as the owner.

## 7. GORM, by reading

GORM's own security page lists the methods that do not escape their input: `Select`, `Distinct`,
`Pluck`, `Group`, `Having`, `Raw`, `Exec`, `Order`, `Table`, `Joins`, `InnerJoins`, `Delete` with a
string condition, `Where`, `Not` and `Or` with string literals, and `Find` with a string condition; and
`First`, `FirstOrCreate`, `FirstOrInit`, `Last` and `Take` as open to blind injection. It warns that
`gorm.Expr` "is still injectable" even inside a parameterised `Exec`. Its advice is to pass user input
only as an argument and to whitelist anything else ([GORM security][gorm-sec]).

GORM is also struct-first with no required generation, so a schema mismatch is a runtime error, as in
Bun, and its PostgreSQL driver v1.6.3 pins pgx 5.10.0, below the fixes above ([GORM
postgres][gorm-pg]). It would sit with Bun on every axis that separates the candidates, with a longer
list of unsafe methods; running it would not change the outcome.

## 8. Migration tool: goose

| Tool | Up and down | Format | nixpkgs-unstable | Note |
| --- | --- | --- | --- | --- |
| **goose** 3.30.2 | Yes, one file | SQL, or Go functions | `goose` 3.30.0 | **Chosen.** Runs as a CLI or as a library inside a Go binary; ran here as a library |
| tern 2.4.3 | Yes, one file | SQL with templates | `tern` 2.4.3 | By pgx's author |
| dbmate 2.38.2 | Yes, one file | SQL | `dbmate` 2.38.2 | CLI first |
| golang-migrate 4.20.1 | Yes, two files | SQL | `go-migrate` 4.20.1 | No release between 2025-11 and 2026-09 |
| Atlas 1.4.0 | No down-migrations in the free build | SQL plus `atlas.sum` | `atlas` 1.4.0 | Down needs Atlas Pro ([Atlas community][atlas-ce]) |

sqlc reads the migrations of all five as its schema, ignoring the down sections ([sqlc
DDL][sqlc-ddl]). Both of goose's modes ran: the hand-written files for sqlc and Bun, ent's generated
file for ent.

## 9. Limits of the evidence

- One macOS laptop, loopback, where `fsync` does not reach the disk by default: the crash results
  carry over, the timings do not. No power-loss test.
- Experiment C of #8 (engine strategies across a restart) was not rerun: it tests the engine, not the
  layer.
- One hook id, `READ COMMITTED`, one engine instance, as in #8.
- The injection probe proves what reached the driver for these statements; it says nothing about raw
  APIs the snippets do not use (§6).
- entgql was not tried with our hand-written `schema.graphql`.
- Snippet 4 calls gqlgen's handler in-process, without the server's authentication: the owner is put
  in the request's context by the harness, standing in for the session.
- The proof of concept is not the server's code. If sqlc is approved, the server's own store still
  passes these scenarios before it is merged (T12).

## 10. Sources

- PoC: [`Bootstrap/spikes/backend-data-access/`](../../spikes/backend-data-access/), run with
  `nix-shell --run 'go run ./cmd/harness'`; [`RESULTS.md`](../../spikes/backend-data-access/RESULTS.md).
- [sqlc query annotations][sqlc-ann], [sqlc DDL and migration tools][sqlc-ddl], [sqlc 1.31.1 in nixpkgs][nix-sqlc].
- [ent upsert template][ent-upsert], [ent feature flags][ent-flags], [ent migrations][ent-migrate].
- [Bun placeholders][bun-ph], [Bun on PostgreSQL][bun-pg], [GO-2025-3765][bun-vuln].
- [pgx `QueryExecMode`][pgx-conn], [pgx advisories][pgx-adv], [GO-2026-5004][pgx-vuln].
- [GORM security][gorm-sec], [GORM postgres driver][gorm-pg].
- [gqlgen dataloaders][gqlgen-dl], [dataloadgen][dataloadgen], [GraphQL spec, ID][gql-id].
- [goose][goose], [Atlas community edition][atlas-ce], [Atlas features][atlas-features].
- [PostgreSQL 18 `INSERT`][pg-insert]: the command tag counts inserted rows, so a skipped conflict is 0.

[sqlc-ann]: https://docs.sqlc.dev/en/latest/reference/query-annotations.html
[sqlc-ddl]: https://docs.sqlc.dev/en/latest/howto/ddl.html
[nix-sqlc]: https://github.com/NixOS/nixpkgs/blob/0239e8531fa85b5e6c75eb4bac462c20a9aae230/pkgs/by-name/sq/sqlc/package.nix
[ent-upsert]: https://github.com/ent/ent/blob/master/entc/gen/template/dialect/sql/feature/upsert.tmpl
[ent-flags]: https://entgo.io/docs/feature-flags
[ent-migrate]: https://entgo.io/docs/migrate
[bun-ph]: https://bun.uptrace.dev/guide/placeholders.html
[bun-pg]: https://bun.uptrace.dev/postgres/
[bun-vuln]: https://github.com/advisories/GHSA-h4h6-vccr-44h2
[pgx-conn]: https://github.com/jackc/pgx/blob/master/conn.go
[pgx-adv]: https://github.com/jackc/pgx/security/advisories
[pgx-vuln]: https://pkg.go.dev/vuln/GO-2026-5004
[gorm-sec]: https://gorm.io/docs/security.html
[gorm-pg]: https://github.com/go-gorm/postgres/blob/master/go.mod
[gqlgen-dl]: https://gqlgen.com/reference/dataloaders/
[dataloadgen]: https://github.com/vikstrous/dataloadgen
[gql-id]: https://spec.graphql.org/October2021/#sec-ID
[goose]: https://github.com/pressly/goose
[atlas-ce]: https://atlasgo.io/community-edition
[atlas-features]: https://atlasgo.io/features
[pg-insert]: https://www.postgresql.org/docs/18/sql-insert.html
