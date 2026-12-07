package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The third-party service is simulated by a pure function: the n-th occurrence
// of a hook is always the same payload. There is no network and no database
// read on the "provider" side, so the worker's cost is the CPU work plus the
// one transaction per occurrence, and nothing else.
func payload(hook, n int) []byte {
	return []byte(fmt.Sprintf(
		`{"id":%d,"hook":%d,"event":"review_requested","actor":{"login":"user%d","id":%d},`+
			`"repo":"Holo-Org/Area","title":"Occurrence %d of hook %d","labels":["a","b","c"],`+
			`"body":"%0600d","created_at":"2026-12-07T10:00:00Z"}`,
		n, hook, n%97, n%1013, n, hook, n))
}

// work is the CPU part of one occurrence: parse the JSON payload, then hash it
// `rounds` times (each round hashes the previous digest followed by the payload).
func work(p []byte, rounds int) [32]byte {
	var v map[string]any
	if err := json.Unmarshal(p, &v); err != nil {
		panic(err)
	}
	buf := make([]byte, 32+len(p))
	copy(buf[32:], p)
	var sum [32]byte
	for i := 0; i < rounds; i++ {
		sum = sha256.Sum256(buf)
		copy(buf[:32], sum[:])
	}
	return sum
}

type workerStats struct {
	processed  atomic.Int64
	violations atomic.Int64
}

// runWorker catches up every hook from its persisted cursor to perHook.
// `concurrency` hooks are processed at the same time; each hook is sequential.
func runWorker(ctx context.Context, pool *pgxpool.Pool, rounds, perHook, concurrency int) error {
	rows, err := pool.Query(ctx, `SELECT id FROM hooks ORDER BY id`)
	if err != nil {
		return err
	}
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	fmt.Fprintf(os.Stderr, "worker started pid=%d hooks=%d per-hook=%d concurrency=%d rounds=%d\n",
		os.Getpid(), len(ids), perHook, concurrency, rounds)

	var st workerStats
	jobs := make(chan int)
	errc := make(chan error, concurrency)
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for h := range jobs {
				if err := catchUp(ctx, pool, h, rounds, perHook, &st); err != nil && ctx.Err() == nil {
					errc <- err
					return
				}
			}
		}()
	}
	stopLog := make(chan struct{})
	go func() {
		t := time.NewTicker(2 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				fmt.Fprintf(os.Stderr, "worker processed=%d unique-violations=%d\n", st.processed.Load(), st.violations.Load())
			case <-stopLog:
				return
			}
		}
	}()
feed:
	for _, id := range ids {
		select {
		case jobs <- id:
		case <-ctx.Done():
			break feed
		case err := <-errc:
			close(jobs)
			wg.Wait()
			close(stopLog)
			return err
		}
	}
	close(jobs)
	wg.Wait()
	close(stopLog)
	fmt.Fprintf(os.Stderr, "worker done processed=%d unique-violations=%d\n", st.processed.Load(), st.violations.Load())
	select {
	case err := <-errc:
		return err
	default:
		return nil
	}
}

func catchUp(ctx context.Context, pool *pgxpool.Pool, hook, rounds, perHook int, st *workerStats) error {
	var cursor int64
	if err := pool.QueryRow(ctx, `SELECT cursor FROM hooks WHERE id = $1`, hook).Scan(&cursor); err != nil {
		return err
	}
	for n := cursor + 1; n <= int64(perHook); n++ {
		if ctx.Err() != nil {
			return nil
		}
		digest := work(payload(hook, int(n)), rounds)

		// One transaction: the occurrence under its unique key, and the cursor.
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx,
			`INSERT INTO occurrences (hook, occurrence, digest) VALUES ($1, $2, $3)`, hook, n, digest[:])
		if err != nil {
			tx.Rollback(ctx)
			var pg *pgconn.PgError
			if errors.As(err, &pg) && pg.Code == "23505" {
				st.violations.Add(1)
				fmt.Fprintf(os.Stderr, "worker UNIQUE VIOLATION hook=%d occurrence=%d\n", hook, n)
				continue
			}
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE hooks SET cursor = $2 WHERE id = $1 AND cursor = $3`, hook, n, n-1)
		if err != nil {
			tx.Rollback(ctx)
			return err
		}
		if tag.RowsAffected() != 1 {
			tx.Rollback(ctx)
			return fmt.Errorf("hook %d: cursor moved under us (another worker?)", hook)
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		st.processed.Add(1)
	}
	return nil
}
