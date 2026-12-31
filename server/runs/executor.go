// Package runs executes the runs that the hook runner records, and keeps how each
// one ended.
package runs

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"

	"area/server/db/store"
	"area/server/engine"
	"area/server/workflowstore"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	concurrently = 4
	batch        = 100
)

// Executor executes the runs left unfinished in the database, which is its queue: a
// run is written there with the occurrence that starts it, so a crash loses none.
// Only one may work on a database at a time; the hook runner's lock sees to that.
type Executor struct {
	Pool   *pgxpool.Pool
	Engine *engine.Engine
	Log    *slog.Logger // slog.Default() when nil
}

func (e *Executor) log() *slog.Logger {
	if e.Log == nil {
		return slog.Default()
	}
	return e.Log
}

// Drain executes every unfinished run and returns once none is left, or as soon as
// it cannot go on. Several workflows run at once, but the runs of one follow the
// order of their occurrences.
func (e *Executor) Drain(ctx context.Context) error {
	q := store.New(e.Pool)
	for {
		rows, err := q.ListUnfinishedRuns(ctx, batch)
		if err != nil {
			return fmt.Errorf("list the unfinished runs: %w", err)
		}
		if len(rows) == 0 {
			return nil
		}
		if err := e.each(ctx, q, rows); err != nil {
			return err
		}
	}
}

// each executes a page of runs, one goroutine per workflow. The first error stops
// that workflow's runs, so that none overtakes the one that is left unfinished.
func (e *Executor) each(ctx context.Context, q *store.Queries, rows []store.ListUnfinishedRunsRow) error {
	var (
		sem   = make(chan struct{}, concurrently)
		wg    sync.WaitGroup
		mu    sync.Mutex
		first error
	)
	for start := 0; start < len(rows); {
		end := start + 1
		for end < len(rows) && rows[end].WorkflowID == rows[start].WorkflowID {
			end++
		}
		group := rows[start:end]
		start = end
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			for _, row := range group {
				if err := e.execute(ctx, q, row); err != nil {
					mu.Lock()
					if first == nil {
						first = err
					}
					mu.Unlock()
					return
				}
			}
		})
	}
	wg.Wait()
	return first
}

func (e *Executor) execute(ctx context.Context, q *store.Queries, row store.ListUnfinishedRunsRow) error {
	outcome, err := e.outcome(ctx, q, row)
	if err != nil {
		return err
	}
	if _, err := q.FinishRun(ctx, store.FinishRunParams{
		ID: row.ID, Status: string(outcome.Status),
		Reason: pgtype.Text{String: outcome.Reason, Valid: outcome.Reason != ""},
	}); err != nil {
		return fmt.Errorf("finish run %d: %w", row.ID, err)
	}
	e.log().Info("a run ended", "run", row.ID, "workflow", row.WorkflowID, "status", outcome.Status)
	return nil
}

func (e *Executor) outcome(ctx context.Context, q *store.Queries, row store.ListUnfinishedRunsRow) (engine.Outcome, error) {
	// The nodes are read when the run is executed, so a workflow saved since its
	// occurrence would run nodes that the occurrence was never meant for.
	if row.WorkflowUpdatedAt.Time.After(row.StartedAt.Time) {
		return engine.Outcome{Status: engine.Failed, Reason: "the workflow changed before this run was executed"}, nil
	}
	nodes, err := q.ListNodesOfWorkflows(ctx, []int64{row.WorkflowID})
	if err != nil {
		return engine.Outcome{}, fmt.Errorf("read the nodes of run %d: %w", row.ID, err)
	}
	r := engine.Run{ID: row.ID, Owner: row.OwnerID}
	if r.Workflow, err = workflowstore.Decode(nodes); err == nil {
		err = json.Unmarshal(row.TriggerValues, &r.Trigger)
	}
	if err != nil {
		e.log().Error("a run cannot be read", "run", row.ID, "workflow", row.WorkflowID, "err", err)
		return engine.Outcome{Status: engine.Failed, Reason: "the workflow could not be read"}, nil
	}
	return e.Engine.Execute(ctx, r)
}
