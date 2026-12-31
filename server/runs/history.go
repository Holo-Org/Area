package runs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"area/server/db/store"
	"area/server/engine"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound says that the owner has no such run, whether or not somebody else has
// one with that id.
var ErrNotFound = errors.New("run not found")

// Run is one run in the history of a workflow.
type Run struct {
	ID        int64
	StartedAt time.Time
	// FinishedAt is nil, and Outcome empty, while the run is not over.
	FinishedAt *time.Time
	Outcome    engine.Outcome
	Record     engine.Record
}

// History reads the runs of an account's own workflows.
type History struct{ q *store.Queries }

func NewHistory(pool *pgxpool.Pool) *History { return &History{q: store.New(pool)} }

// Get returns one run of the owner's workflows, or ErrNotFound.
func (h *History) Get(ctx context.Context, owner, id int64) (Run, error) {
	row, err := h.q.GetRun(ctx, store.GetRunParams{ID: id, OwnerID: owner})
	if errors.Is(err, pgx.ErrNoRows) {
		return Run{}, ErrNotFound
	} else if err != nil {
		return Run{}, err
	}
	return read(row)
}

// List returns at most limit runs of one of the owner's workflows, newest first, and
// below the id before unless it is zero.
func (h *History) List(ctx context.Context, owner, workflow, before int64, limit int32) ([]Run, error) {
	rows, err := h.q.ListRuns(ctx, store.ListRunsParams{
		OwnerID: owner, WorkflowID: workflow, PageSize: limit,
		BeforeID: pgtype.Int8{Int64: before, Valid: before != 0},
	})
	if err != nil {
		return nil, err
	}
	out := make([]Run, len(rows))
	for i, row := range rows {
		if out[i], err = read(row); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Last returns the newest run of each of several workflows, whoever owns them. A
// workflow that never ran is not in the map.
func (h *History) Last(ctx context.Context, workflows []int64) (map[int64]Run, error) {
	rows, err := h.q.ListLastRuns(ctx, workflows)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]Run, len(rows))
	for _, row := range rows {
		if out[row.WorkflowID], err = read(row); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func read(row store.Run) (Run, error) {
	r := Run{ID: row.ID, StartedAt: row.StartedAt.Time.UTC()}
	if err := json.Unmarshal(row.Record, &r.Record); err != nil {
		return Run{}, fmt.Errorf("read the record of run %d: %w", row.ID, err)
	}
	if row.FinishedAt.Valid {
		at := row.FinishedAt.Time.UTC()
		r.FinishedAt = &at
		r.Outcome = engine.Outcome{
			Status: engine.Status(row.Status), Reason: row.Reason.String, Node: row.Node.String, Missing: row.Missing.String,
		}
	}
	return r, nil
}
