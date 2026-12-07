// Package store is the one interface every candidate implements, so that the
// harness runs the same scenarios against each of them.
package store

import (
	"context"
	"io/fs"
	"time"

	"github.com/jackc/pgx/v5"
)

type Event struct {
	ID        string
	CreatedAt time.Time
}

type Node struct {
	ID       int64
	Position int32
	Kind     string
}

type Workflow struct {
	ID      int64
	OwnerID int64
	Name    string
	Enabled bool
	Nodes   []Node
}

type Store interface {
	// Ingest records an event detected by a hook, and reports whether it
	// starts a workflow: false when the event was already recorded. A non-nil
	// newCursor is written in the same transaction.
	Ingest(ctx context.Context, hookID string, ev Event, via string, newCursor *int64) (bool, error)
	Cursor(ctx context.Context, hookID string) (cursor int64, found bool, err error)
	// WorkflowsPage returns the owner's workflows with an id above after, in
	// id order, each with its nodes in position order.
	WorkflowsPage(ctx context.Context, ownerID, after int64, limit int32) ([]Workflow, error)
	Close()
}

type Candidate struct {
	Name       string
	Migrations fs.FS
	// Open receives a ConnConfig carrying the harness's tracer, so that every
	// candidate's SQL is recorded at the driver, whatever sits above it.
	Open func(ctx context.Context, cfg *pgx.ConnConfig, maxConns int32) (Store, error)
}
