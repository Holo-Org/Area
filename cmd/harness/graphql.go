package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"area/dataaccess/graph"
	"area/dataaccess/migrations"
	"area/dataaccess/sqlcstore/db"
	"area/dataaccess/store"
)

const workflowsQuery = `query ($after: ID) {
  workflows(after: $after, first: 10) { id name enabled nodes { id position kind } }
}`

type graphqlResult struct {
	naive  readResult
	loaded readResult
}

// graphqlReads pages through the owner's workflows over GraphQL, with the
// nodes resolved by a dataloader, then by one query per workflow.
func graphqlReads(ctx context.Context, cl *cluster) (graphqlResult, error) {
	var res graphqlResult
	dsn, err := cl.newDB(ctx)
	if err != nil {
		return res, err
	}
	if err := migrateUp(ctx, dsn, migrations.FS); err != nil {
		return res, err
	}
	owner, err := seedWorkflows(ctx, dsn)
	if err != nil {
		return res, err
	}
	tr := &tracer{}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return res, err
	}
	cfg.ConnConfig.Tracer = tr
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return res, err
	}
	defer pool.Close()
	q := db.New(pool)

	owned, err := ownedIDs(ctx, dsn, owner)
	if err != nil {
		return res, err
	}
	for _, naive := range []bool{true, false} {
		srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{Q: q, Naive: naive}}))
		srv.AddTransport(transport.POST{})
		h := graph.Middleware(q, srv)
		r, err := pageOverGraphQL(ctx, h, tr, owner, owned)
		if err != nil {
			return res, err
		}
		if naive {
			res.naive = r
		} else {
			res.loaded = r
		}
	}
	return res, nil
}

func pageOverGraphQL(ctx context.Context, h http.Handler, tr *tracer, owner int64, owned map[int64]bool) (readResult, error) {
	var res readResult
	var seen []store.Workflow
	var after *string
	for {
		body, err := json.Marshal(map[string]any{"query": workflowsQuery, "variables": map[string]any{"after": after}})
		if err != nil {
			return res, err
		}
		req := httptest.NewRequestWithContext(graph.WithOwner(ctx, owner), http.MethodPost, "/graphql", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		tr.record()
		h.ServeHTTP(rec, req)
		statements := tr.stop()

		var out struct {
			Data struct {
				Workflows []struct {
					ID      string
					Name    string
					Enabled bool
					Nodes   []struct {
						ID       string
						Position int32
						Kind     string
					}
				}
			}
			Errors []json.RawMessage
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			return res, fmt.Errorf("decoding %s: %w", rec.Body.String(), err)
		}
		if len(out.Errors) > 0 {
			return res, fmt.Errorf("graphql errors: %s", out.Errors)
		}
		res.queries = append(res.queries, len(statements))
		if res.statements == nil {
			for _, st := range statements {
				res.statements = append(res.statements, st.SQL)
			}
		}
		if len(out.Data.Workflows) == 0 {
			break
		}
		res.pages++
		for _, w := range out.Data.Workflows {
			id, err := strconv.ParseInt(w.ID, 10, 64)
			if err != nil {
				return res, err
			}
			got := store.Workflow{ID: id, Name: w.Name, Enabled: w.Enabled}
			if owned[id] {
				got.OwnerID = owner
			}
			for _, n := range w.Nodes {
				nid, err := strconv.ParseInt(n.ID, 10, 64)
				if err != nil {
					return res, err
				}
				got.Nodes = append(got.Nodes, store.Node{ID: nid, Position: n.Position, Kind: n.Kind})
			}
			seen = append(seen, got)
		}
		last := strconv.FormatInt(seen[len(seen)-1].ID, 10)
		after = &last
	}
	res.workflows = len(seen)
	res.ok = checkWorkflows(seen, owner)
	return res, nil
}

func ownedIDs(ctx context.Context, dsn string, owner int64) (map[int64]bool, error) {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return nil, err
	}
	defer conn.Close(ctx)
	rows, err := conn.Query(ctx, "SELECT id FROM workflows WHERE owner_id = $1", owner)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, err
	}
	owned := make(map[int64]bool, len(ids))
	for _, id := range ids {
		owned[id] = true
	}
	return owned, nil
}
