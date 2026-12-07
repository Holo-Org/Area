// Package bunstore is the run-time builder candidate: Go structs are mapped to
// the hand-written schema by their tags, and Bun builds the SQL as the code
// runs. Nothing is generated, so a mismatch shows only when a query runs.
package bunstore

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"

	"area/dataaccess/migrations"
	"area/dataaccess/store"
)

var Candidate = store.Candidate{Name: "bun", Migrations: migrations.FS, Open: Open}

type HookState struct {
	bun.BaseModel `bun:"table:hook_state"`
	HookID        string `bun:"hook_id,pk"`
	Cursor        int64  `bun:"cursor"`
}

type ProcessedEvent struct {
	bun.BaseModel `bun:"table:processed_events"`
	HookID        string `bun:"hook_id,pk"`
	EventID       string `bun:"event_id,pk"`
	FirstSeenVia  string `bun:"first_seen_via"`
}

type Execution struct {
	bun.BaseModel  `bun:"table:executions"`
	ID             int64     `bun:"id,pk,autoincrement"`
	HookID         string    `bun:"hook_id"`
	EventID        string    `bun:"event_id"`
	Via            string    `bun:"via"`
	EventCreatedAt time.Time `bun:"event_created_at"`
}

type Workflow struct {
	bun.BaseModel `bun:"table:workflows"`
	ID            int64   `bun:"id,pk,autoincrement"`
	OwnerID       int64   `bun:"owner_id"`
	Name          string  `bun:"name"`
	Enabled       bool    `bun:"enabled"`
	Nodes         []*Node `bun:"rel:has-many,join:id=workflow_id"`
}

type Node struct {
	bun.BaseModel `bun:"table:nodes"`
	ID            int64  `bun:"id,pk,autoincrement"`
	WorkflowID    int64  `bun:"workflow_id"`
	Position      int32  `bun:"position"`
	Kind          string `bun:"kind"`
}

type Store struct{ db *bun.DB }

func Open(ctx context.Context, cfg *pgx.ConnConfig, maxConns int32) (store.Store, error) {
	sqldb := stdlib.OpenDB(*cfg)
	sqldb.SetMaxOpenConns(int(maxConns))
	sqldb.SetMaxIdleConns(int(maxConns))
	return &Store{db: bun.NewDB(sqldb, pgdialect.New())}, nil
}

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

func (s *Store) Cursor(ctx context.Context, hookID string) (int64, bool, error) {
	var state HookState
	err := s.db.NewSelect().Model(&state).Where("hook_id = ?", hookID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return state.Cursor, true, nil
}

func (s *Store) WorkflowsPage(ctx context.Context, ownerID, after int64, limit int32) ([]store.Workflow, error) {
	var rows []Workflow
	err := s.db.NewSelect().
		Model(&rows).
		Relation("Nodes", func(q *bun.SelectQuery) *bun.SelectQuery { return q.Order("position") }).
		Where("owner_id = ?", ownerID).
		Where("id > ?", after).
		Order("id").
		Limit(int64(limit)).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	page := make([]store.Workflow, len(rows))
	for i, w := range rows {
		page[i] = store.Workflow{ID: w.ID, OwnerID: w.OwnerID, Name: w.Name, Enabled: w.Enabled}
		for _, n := range w.Nodes {
			page[i].Nodes = append(page[i].Nodes, store.Node{ID: n.ID, Position: n.Position, Kind: n.Kind})
		}
	}
	return page, nil
}

func (s *Store) Close() { s.db.Close() }
