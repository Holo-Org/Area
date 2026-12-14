package hooks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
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

// LastChecked is when the hook of one of the owner's workflows last finished a
// poll, or nil when it has not yet, the workflow has no hook, or it is not the
// owner's.
func LastChecked(ctx context.Context, db store.DBTX, owner, workflow int64) (*time.Time, error) {
	at, err := store.New(db).GetHookCheckedAt(ctx, store.GetHookCheckedAtParams{WorkflowID: workflow, OwnerID: owner})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read when the hook was last checked: %w", err)
	}
	if !at.Valid {
		return nil, nil
	}
	return &at.Time, nil
}
