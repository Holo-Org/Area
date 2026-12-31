// Package runs executes the runs that the hook runner records, and keeps how each
// one ended.
package runs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"area/server/db/store"
	"area/server/engine"
	"area/server/workflowstore"

	"github.com/jackc/pgx/v5"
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
	outcome, record, err := e.outcome(ctx, q, row)
	if err != nil {
		return err
	}
	saved, err := json.Marshal(record)
	if err != nil {
		return err
	}
	ended, err := q.FinishRun(ctx, store.FinishRunParams{
		ID: row.ID, Status: string(outcome.Status), Record: saved,
		Reason: text(outcome.Reason), Node: text(outcome.Node), Missing: text(outcome.Missing),
	})
	if err != nil {
		return fmt.Errorf("finish run %d: %w", row.ID, err)
	}
	if ended == 1 {
		e.log().Info("a run ended", "run", row.ID, "workflow", row.WorkflowID, "status", outcome.Status)
	}
	return nil
}

func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

func (e *Executor) outcome(ctx context.Context, q *store.Queries, row store.ListUnfinishedRunsRow) (engine.Outcome, engine.Record, error) {
	r := engine.Run{ID: row.ID, Owner: row.OwnerID}
	unreadable := func(err error) (engine.Outcome, engine.Record, error) {
		e.log().Error("a run cannot be read", "run", row.ID, "workflow", row.WorkflowID, "err", err)
		return engine.Outcome{Status: engine.Failed, Reason: "the workflow could not be read"}, r.Record, nil
	}
	if err := json.Unmarshal(row.Record, &r.Record); err != nil {
		return unreadable(err)
	}
	nodes, err := q.ListNodesOfWorkflows(ctx, []int64{row.WorkflowID})
	if err != nil {
		return engine.Outcome{}, r.Record, fmt.Errorf("read the nodes of run %d: %w", row.ID, err)
	}
	// Asked after the nodes were read, so that a workflow saved in between is noticed.
	changed, err := q.WorkflowChangedSinceRun(ctx, row.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return engine.Outcome{}, r.Record, fmt.Errorf("read the workflow of run %d: %w", row.ID, err)
	}
	if changed || err != nil {
		return engine.Changed, r.Record, nil
	}
	if r.Workflow, err = workflowstore.Decode(nodes); err != nil {
		return unreadable(err)
	}
	if err := json.Unmarshal(row.TriggerValues, &r.Trigger); err != nil {
		return unreadable(err)
	}
	r.Save = func(ctx context.Context, record engine.Record) error {
		saved, err := json.Marshal(record)
		if err != nil {
			return err
		}
		return q.SaveRunRecord(ctx, store.SaveRunRecordParams{ID: row.ID, Record: saved})
	}
	return e.Engine.Execute(ctx, r)
}
