// Package sqlcstore is the SQL-first candidate: the schema and the queries are
// SQL files, and sqlc generates the Go code in db/ from them.
package sqlcstore

//go:generate sqlc generate

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"area/dataaccess/migrations"
	"area/dataaccess/sqlcstore/db"
	"area/dataaccess/store"
)

var Candidate = store.Candidate{Name: "sqlc", Migrations: migrations.FS, Open: Open}

type Store struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func Open(ctx context.Context, cfg *pgx.ConnConfig, maxConns int32) (store.Store, error) {
	poolCfg, err := pgxpool.ParseConfig("")
	if err != nil {
		return nil, err
	}
	poolCfg.ConnConfig = cfg
	poolCfg.MaxConns = maxConns
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, err
	}
	return &Store{pool: pool, q: db.New(pool)}, nil
}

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

func (s *Store) Cursor(ctx context.Context, hookID string) (int64, bool, error) {
	cursor, err := s.q.GetCursor(ctx, hookID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	return cursor, err == nil, err
}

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

func (s *Store) Close() { s.pool.Close() }
