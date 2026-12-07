package main

import (
	"context"
	"flag"
	"fmt"
	"strings"
	"time"
)

const schema = `
CREATE TABLE IF NOT EXISTS workflows (
	id         int PRIMARY KEY,
	name       text NOT NULL,
	definition jsonb NOT NULL
);
CREATE TABLE IF NOT EXISTS executions (
	id          bigserial PRIMARY KEY,
	workflow_id int NOT NULL REFERENCES workflows (id),
	note        text NOT NULL,
	created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS hooks (
	id     int PRIMARY KEY,
	cursor bigint NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS occurrences (
	hook       int NOT NULL REFERENCES hooks (id),
	occurrence bigint NOT NULL,
	digest     bytea NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now(),
	PRIMARY KEY (hook, occurrence)
);`

func setupCmd(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("setup", flag.ExitOnError)
	var c common
	c.register(fs)
	reset := fs.Bool("reset", false, "empty executions, occurrences and cursors first")
	fs.Parse(args)
	pool, err := connect(ctx, c.dsn, 1)
	if err != nil {
		return err
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, schema); err != nil {
		return err
	}
	if *reset {
		if _, err := pool.Exec(ctx, `TRUNCATE occurrences, executions, hooks, workflows RESTART IDENTITY CASCADE`); err != nil {
			return err
		}
	}
	// 100 workflows with a definition of about 2 kB, so that the read is not empty.
	if _, err := pool.Exec(ctx, `
		INSERT INTO workflows (id, name, definition)
		SELECT g, 'workflow ' || g, jsonb_build_object('nodes', (SELECT jsonb_agg(jsonb_build_object('n', i, 'kind', 'node', 'text', repeat('x', 40))) FROM generate_series(1, 40) i))
		FROM generate_series(1, $1::int) g
		ON CONFLICT DO NOTHING`, c.workflow); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `INSERT INTO hooks (id) SELECT g FROM generate_series(1, $1::int) g ON CONFLICT DO NOTHING`, c.hooks); err != nil {
		return err
	}
	fmt.Printf("setup ok: workflows=%d hooks=%d reset=%v\n", c.workflow, c.hooks, *reset)
	return nil
}

func watchCmd(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("watch", flag.ExitOnError)
	var c common
	c.register(fs)
	dur := fs.Duration("duration", 30*time.Second, "how long to sample")
	every := fs.Duration("every", 250*time.Millisecond, "sampling interval")
	fs.Parse(args)
	pool, err := connect(ctx, c.dsn, 1)
	if err != nil {
		return err
	}
	defer pool.Close()
	start := time.Now()
	t := time.NewTicker(*every)
	defer t.Stop()
	for time.Since(start) < *dur {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
		var sum int64
		if err := pool.QueryRow(ctx, `SELECT coalesce(sum(cursor), 0) FROM hooks`).Scan(&sum); err != nil {
			return err
		}
		fmt.Printf("WATCH epoch_ms=%d cursor_sum=%d\n", time.Now().UnixMilli(), sum)
	}
	return nil
}

// verifyCmd checks that every hook's occurrences are exactly 1..cursor, with no
// gap and no duplicate, and (with -expect) that the total is the backlog.
func verifyCmd(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	var c common
	c.register(fs)
	quick := fs.Bool("quick", false, "only print the sum of the cursors")
	fs.Parse(args)
	pool, err := connect(ctx, c.dsn, 1)
	if err != nil {
		return err
	}
	defer pool.Close()
	var cursorSum int64
	if err := pool.QueryRow(ctx, `SELECT coalesce(sum(cursor), 0) FROM hooks`).Scan(&cursorSum); err != nil {
		return err
	}
	if *quick {
		fmt.Printf("STATS cursor_sum=%d\n", cursorSum)
		return nil
	}
	var rowsN, distinctN, gapHooks, behind int64
	if err := pool.QueryRow(ctx, `SELECT count(*), count(DISTINCT (hook, occurrence)) FROM occurrences`).Scan(&rowsN, &distinctN); err != nil {
		return err
	}
	// gaps: a hook whose rows are not exactly 1..cursor.
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM hooks h
		LEFT JOIN (SELECT hook, count(*) n, min(occurrence) lo, max(occurrence) hi FROM occurrences GROUP BY hook) o ON o.hook = h.id
		WHERE coalesce(o.n, 0) <> h.cursor OR coalesce(o.hi, 0) <> h.cursor OR (o.n > 0 AND o.lo <> 1)`).Scan(&gapHooks); err != nil {
		return err
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM hooks WHERE cursor <> $1`, c.perHook).Scan(&behind); err != nil {
		return err
	}
	expected := int64(c.hooks) * int64(c.perHook)
	var problems []string
	if rowsN != expected {
		problems = append(problems, fmt.Sprintf("rows %d != expected %d", rowsN, expected))
	}
	if distinctN != rowsN {
		problems = append(problems, "duplicate (hook, occurrence)")
	}
	if cursorSum != rowsN {
		problems = append(problems, fmt.Sprintf("cursor sum %d != rows %d", cursorSum, rowsN))
	}
	if gapHooks != 0 {
		problems = append(problems, fmt.Sprintf("%d hooks whose rows are not exactly 1..cursor", gapHooks))
	}
	if behind != 0 {
		problems = append(problems, fmt.Sprintf("%d hooks short of %d", behind, c.perHook))
	}
	verdict := "PASS"
	if len(problems) > 0 {
		verdict = "FAIL (" + strings.Join(problems, "; ") + ")"
	}
	fmt.Printf("VERIFY expected=%d rows=%d distinct=%d cursor_sum=%d hooks_with_gap_or_mismatch=%d hooks_short=%d => %s\n",
		expected, rowsN, distinctN, cursorSum, gapHooks, behind, verdict)
	if len(problems) > 0 {
		return fmt.Errorf("verification failed")
	}
	return nil
}

func calibrateCmd(args []string) error {
	fs := flag.NewFlagSet("calibrate", flag.ExitOnError)
	target := fs.Duration("target", time.Millisecond, "CPU time wanted per occurrence")
	fs.Parse(args)
	p := payload(1, 1)
	measure := func(rounds, reps int) time.Duration {
		start := time.Now()
		for i := 0; i < reps; i++ {
			work(p, rounds)
		}
		return time.Since(start) / time.Duration(reps)
	}
	measure(1000, 200) // warm up
	base := measure(0, 2000)
	per := measure(2000, 500)
	perRound := float64(per-base) / 2000
	rounds := int(float64(*target-base) / perRound)
	got := measure(rounds, 1000)
	fmt.Printf("CALIBRATE parse_only_us=%.1f per_round_ns=%.1f rounds=%d measured_us=%.1f payload_bytes=%d\n",
		float64(base)/1e3, perRound, rounds, float64(got)/1e3, len(p))
	return nil
}
