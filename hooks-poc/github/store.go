package main

// PROTOTYPE, throwaway. The Go port of the hooks prototype's Store, on PostgreSQL.

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const schema = `
CREATE TABLE IF NOT EXISTS hook_state (
    hook_id text PRIMARY KEY,
    cursor  text NOT NULL
);
CREATE TABLE IF NOT EXISTS occurrences (
    hook_id       text NOT NULL,
    occurrence_id text NOT NULL,
    seen_at       timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (hook_id, occurrence_id)
);
CREATE TABLE IF NOT EXISTS executions (
    id            bigserial PRIMARY KEY,
    hook_id       text NOT NULL,
    occurrence_id text NOT NULL,
    detail        text NOT NULL,
    started_at    timestamptz NOT NULL DEFAULT clock_timestamp()
);
`

type Store struct{ pool *pgxpool.Pool }

func OpenStore(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if _, err := pool.Exec(ctx, schema); err != nil {
		return nil, err
	}
	return &Store{pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

// Ingest records one occurrence and, in the same transaction, the cursor that
// moves past it. It returns true when the occurrence is new, which starts the
// workflow: the execution row is written in that transaction too.
func (s *Store) Ingest(ctx context.Context, hook, occurrence, detail, cursor string) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx,
		`INSERT INTO occurrences (hook_id, occurrence_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		hook, occurrence)
	if err != nil {
		return false, err
	}
	started := tag.RowsAffected() == 1
	if started {
		if _, err := tx.Exec(ctx,
			`INSERT INTO executions (hook_id, occurrence_id, detail) VALUES ($1, $2, $3)`,
			hook, occurrence, detail); err != nil {
			return false, err
		}
	}
	if cursor != "" {
		if err := setCursor(ctx, tx, hook, cursor); err != nil {
			return false, err
		}
	}
	return started, tx.Commit(ctx)
}

func setCursor(ctx context.Context, tx pgx.Tx, hook, cursor string) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO hook_state VALUES ($1, $2) ON CONFLICT (hook_id) DO UPDATE SET cursor = excluded.cursor`,
		hook, cursor)
	return err
}

func (s *Store) SetCursor(ctx context.Context, hook, cursor string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := setCursor(ctx, tx, hook, cursor); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Cursor returns the hook's cursor, and false when the hook has none yet.
func (s *Store) Cursor(ctx context.Context, hook string) (string, bool, error) {
	var c string
	err := s.pool.QueryRow(ctx, `SELECT cursor FROM hook_state WHERE hook_id = $1`, hook).Scan(&c)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return c, err == nil, err
}

// Executions counts the executions per occurrence of one hook.
func (s *Store) Executions(ctx context.Context, hook string) (map[string]int, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT occurrence_id, count(*) FROM executions WHERE hook_id = $1 GROUP BY occurrence_id`, hook)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}
