package hooks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"area/server/db/store"
)

// Store writes what a poll found. Its one method that matters, Ingest, is the
// transaction the whole design rests on.
type Store struct {
	pool *pgxpool.Pool
	q    *store.Queries

	// crash, when set by a test, fails the transaction at the named stage, as a
	// process killed there would.
	crash func(stage string) error
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: store.New(pool)}
}

// Ingest records one occurrence and, in the same transaction, the run it starts
// and the cursor that moves past it. It returns true when the occurrence was new:
// a known one starts nothing, though its cursor is still written.
func (s *Store) Ingest(ctx context.Context, h Hook, o Occurrence) (bool, error) {
	if o.Key == "" {
		return false, errors.New("an occurrence has a key")
	}
	values, err := json.Marshal(nonNil(o.Values))
	if err != nil {
		return false, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	n, err := q.RecordOccurrence(ctx, store.RecordOccurrenceParams{
		HookID: h.ID, Occurrence: o.Key, OverlapOnly: o.OverlapOnly,
	})
	if err != nil {
		return false, err
	}
	if err := s.fail("occurrence"); err != nil {
		return false, err
	}
	started := n == 1
	if started {
		if _, err := q.CreateRun(ctx, store.CreateRunParams{
			WorkflowID: h.WorkflowID, HookID: pgtype.Int8{Int64: h.ID, Valid: true}, Occurrence: o.Key, TriggerValues: values,
		}); err != nil {
			return false, err
		}
		if err := s.fail("run"); err != nil {
			return false, err
		}
	}
	if o.Cursor != "" {
		if _, err := q.AdvanceCursor(ctx, store.AdvanceCursorParams{ID: h.ID, Cursor: o.Cursor}); err != nil {
			return false, err
		}
	}
	if err := s.fail("cursor"); err != nil {
		return false, err
	}
	return started, tx.Commit(ctx)
}

// Checked records the end of a poll: the cursor the Source ended on, if it gave
// one, and the time. A poll that found nothing still counts as a check.
func (s *Store) Checked(ctx context.Context, h Hook, cursor string) error {
	if cursor != "" {
		_, err := s.q.AdvanceCursor(ctx, store.AdvanceCursorParams{ID: h.ID, Cursor: cursor})
		return err
	}
	_, err := s.q.TouchHook(ctx, h.ID)
	return err
}

func (s *Store) fail(stage string) error {
	if s.crash == nil {
		return nil
	}
	return s.crash(stage)
}

func nonNil(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}

// LastChecked is when the hook of each workflow last finished a poll. A workflow
// whose hook has not finished one yet, or that has no hook, is left out. It does not
// check who owns them: pass only ids of the caller's own workflows.
func LastChecked(ctx context.Context, db store.DBTX, workflows []int64) (map[int64]time.Time, error) {
	rows, err := store.New(db).ListHookCheckedAt(ctx, workflows)
	if err != nil {
		return nil, fmt.Errorf("read when the hooks were last checked: %w", err)
	}
	at := make(map[int64]time.Time, len(rows))
	for _, r := range rows {
		at[r.WorkflowID] = r.PolledAt.Time.UTC()
	}
	return at, nil
}
