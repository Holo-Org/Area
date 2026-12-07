// Package entstore is the Go-first candidate: the schema is Go code in
// ent/schema, and ent generates the client, and Atlas the migrations, from it.
package entstore

import (
	"context"
	stdsql "database/sql"
	"embed"
	"errors"
	"fmt"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"area/dataaccess/entstore/ent"
	"area/dataaccess/entstore/ent/hookstate"
	"area/dataaccess/entstore/ent/node"
	"area/dataaccess/entstore/ent/processedevent"
	"area/dataaccess/entstore/ent/workflow"
	"area/dataaccess/store"
)

//go:embed migrations
var migrationsFS embed.FS

var Candidate = store.Candidate{Name: "ent", Migrations: mustSub(migrationsFS, "migrations"), Open: Open}

type Store struct{ client *ent.Client }

func Open(ctx context.Context, cfg *pgx.ConnConfig, maxConns int32) (store.Store, error) {
	db := stdlib.OpenDB(*cfg)
	db.SetMaxOpenConns(int(maxConns))
	db.SetMaxIdleConns(int(maxConns))
	return &Store{client: ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, db)))}, nil
}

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

func (s *Store) Cursor(ctx context.Context, hookID string) (int64, bool, error) {
	state, err := s.client.HookState.Get(ctx, hookID)
	if ent.IsNotFound(err) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return state.Cursor, true, nil
}

func (s *Store) WorkflowsPage(ctx context.Context, ownerID, after int64, limit int32) ([]store.Workflow, error) {
	rows, err := s.client.Workflow.Query().
		Where(workflow.OwnerID(ownerID), workflow.IDGT(after)).
		Order(workflow.ByID()).
		Limit(int(limit)).
		WithNodes(func(q *ent.NodeQuery) { q.Order(node.ByPosition()) }).
		All(ctx)
	if err != nil {
		return nil, err
	}
	page := make([]store.Workflow, len(rows))
	for i, w := range rows {
		page[i] = store.Workflow{ID: w.ID, OwnerID: w.OwnerID, Name: w.Name, Enabled: w.Enabled}
		for _, n := range w.Edges.Nodes {
			page[i].Nodes = append(page[i].Nodes, store.Node{ID: n.ID, Position: n.Position, Kind: string(n.Kind)})
		}
	}
	return page, nil
}

func (s *Store) Close() { s.client.Close() }

func withTx(ctx context.Context, client *ent.Client, fn func(tx *ent.Tx) error) error {
	tx, err := client.Tx(ctx)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		if rerr := tx.Rollback(); rerr != nil {
			err = fmt.Errorf("%w: rolling back: %v", err, rerr)
		}
		return err
	}
	return tx.Commit()
}
