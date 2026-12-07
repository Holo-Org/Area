package main

import (
	"bufio"
	"context"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"area/dataaccess/store"
)

const (
	raceEvents  = 1000
	raceWriters = 8
	raceRuns    = 5
	crashEvents = 20000
	crashRuns   = 5
	hook        = "github:review-requested"
)

type env struct {
	cl   *cluster
	cand store.Candidate
	tr   *tracer
}

func (e *env) fresh(ctx context.Context, maxConns int32) (string, store.Store, error) {
	dsn, err := e.cl.newDB(ctx)
	if err != nil {
		return "", nil, err
	}
	if err := migrateUp(ctx, dsn, e.cand.Migrations); err != nil {
		return "", nil, err
	}
	s, err := e.open(ctx, dsn, maxConns)
	return dsn, s, err
}

func (e *env) open(ctx context.Context, dsn string, maxConns int32) (store.Store, error) {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	if e.tr != nil {
		cfg.Tracer = e.tr
	}
	return e.cand.Open(ctx, cfg, maxConns)
}

func provider(dsn string, fsys fs.FS) (*goose.Provider, func(), error) {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, nil, err
	}
	db := stdlib.OpenDB(*cfg)
	p, err := goose.NewProvider(goose.DialectPostgres, db, fsys)
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	return p, func() { db.Close() }, nil
}

func migrateUp(ctx context.Context, dsn string, fsys fs.FS) error {
	p, done, err := provider(dsn, fsys)
	if err != nil {
		return err
	}
	defer done()
	_, err = p.Up(ctx)
	return err
}

// migrationRoundTrip runs every migration up, all the way down, and up again,
// and reports the number of migrations.
func migrationRoundTrip(ctx context.Context, e *env) (string, error) {
	dsn, err := e.cl.newDB(ctx)
	if err != nil {
		return "", err
	}
	p, done, err := provider(dsn, e.cand.Migrations)
	if err != nil {
		return "", err
	}
	defer done()
	up, err := p.Up(ctx)
	if err != nil {
		return "", fmt.Errorf("up: %w", err)
	}
	down, err := p.DownTo(ctx, 0)
	if err != nil {
		return "", fmt.Errorf("down: %w", err)
	}
	tables, err := countTables(ctx, dsn)
	if err != nil {
		return "", err
	}
	if tables != 0 {
		return "", fmt.Errorf("down left %d tables", tables)
	}
	if _, err := p.Up(ctx); err != nil {
		return "", fmt.Errorf("up again: %w", err)
	}
	return fmt.Sprintf("%d up, %d down, 0 tables left, up again", len(up), len(down)), nil
}

func countTables(ctx context.Context, dsn string) (int, error) {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return 0, err
	}
	defer conn.Close(ctx)
	var n int
	err = conn.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables
		WHERE table_schema = 'public' AND table_name <> 'goose_db_version'`).Scan(&n)
	return n, err
}

type raceResult struct {
	runs     int
	exact    int
	dups     int
	missed   int
	durations []time.Duration
}

func race(ctx context.Context, e *env) (raceResult, error) {
	var res raceResult
	for run := 0; run < raceRuns; run++ {
		dsn, s, err := e.fresh(ctx, raceWriters)
		if err != nil {
			return res, err
		}
		begin := time.Now()
		var started atomic.Int64
		for i := 1; i <= raceEvents; i++ {
			ev := store.Event{ID: strconv.Itoa(i), CreatedAt: time.Unix(int64(i), 0)}
			gate := make(chan struct{})
			var wg sync.WaitGroup
			errs := make(chan error, raceWriters)
			for w := 0; w < raceWriters; w++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-gate
					ok, err := s.Ingest(ctx, hook, ev, "race", nil)
					if err != nil {
						errs <- err
					}
					if ok {
						started.Add(1)
					}
				}()
			}
			close(gate)
			wg.Wait()
			close(errs)
			if err := <-errs; err != nil {
				s.Close()
				return res, fmt.Errorf("run %d, event %d: %w", run+1, i, err)
			}
		}
		res.durations = append(res.durations, time.Since(begin))
		s.Close()
		c, err := check(ctx, dsn)
		if err != nil {
			return res, err
		}
		res.runs++
		if c.ok() && started.Load() == raceEvents {
			res.exact++
		}
		res.dups += c.dupExecutions
		res.missed += raceEvents - c.distinctExecutions
	}
	return res, nil
}

type consistency struct {
	cursor             int64
	events             int
	maxEvent           int64
	executions         int
	distinctExecutions int
	dupExecutions      int
}

func (c consistency) ok() bool {
	return c.dupExecutions == 0 && c.events == c.distinctExecutions && int64(c.events) == c.maxEvent
}

func check(ctx context.Context, dsn string) (consistency, error) {
	var c consistency
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return c, err
	}
	defer conn.Close(ctx)
	err = conn.QueryRow(ctx, `SELECT
		coalesce((SELECT cursor FROM hook_state WHERE hook_id = $1), 0),
		(SELECT count(*) FROM processed_events WHERE hook_id = $1),
		coalesce((SELECT max(event_id::bigint) FROM processed_events WHERE hook_id = $1), 0),
		(SELECT count(*) FROM executions WHERE hook_id = $1),
		(SELECT count(DISTINCT event_id) FROM executions WHERE hook_id = $1)`, hook).
		Scan(&c.cursor, &c.events, &c.maxEvent, &c.executions, &c.distinctExecutions)
	c.dupExecutions = c.executions - c.distinctExecutions
	return c, err
}

type crashResult struct {
	runs       int
	midStream  int
	consistent int
	resumed    int
	stoppedAt  []int64
}

// ingestFrom feeds the events after the stored cursor up to last, one
// transaction per event, the cursor moving with each one.
func ingestFrom(ctx context.Context, s store.Store, last int64, progress func(int64)) error {
	cursor, _, err := s.Cursor(ctx, hook)
	if err != nil {
		return err
	}
	for i := cursor + 1; i <= last; i++ {
		ev := store.Event{ID: strconv.FormatInt(i, 10), CreatedAt: time.Unix(i, 0)}
		if _, err := s.Ingest(ctx, hook, ev, "poll", &i); err != nil {
			return err
		}
		if progress != nil {
			progress(i)
		}
	}
	return nil
}

func afterCrash(ctx context.Context, e *env, dsn string, res *crashResult, stopped bool) error {
	c, err := check(ctx, dsn)
	if err != nil {
		return err
	}
	res.runs++
	res.stoppedAt = append(res.stoppedAt, c.cursor)
	if stopped && c.cursor < crashEvents {
		res.midStream++
	}
	if c.ok() && c.cursor == int64(c.events) {
		res.consistent++
	}
	s, err := e.open(ctx, dsn, 2)
	if err != nil {
		return err
	}
	defer s.Close()
	if err := ingestFrom(ctx, s, crashEvents, nil); err != nil {
		return err
	}
	c, err = check(ctx, dsn)
	if err != nil {
		return err
	}
	if c.ok() && c.events == crashEvents && c.cursor == crashEvents {
		res.resumed++
	}
	return nil
}

func crashEngine(ctx context.Context, e *env) (crashResult, error) {
	var res crashResult
	self, err := os.Executable()
	if err != nil {
		return res, err
	}
	for run := 0; run < crashRuns; run++ {
		dsn, s, err := e.fresh(ctx, 2)
		if err != nil {
			return res, err
		}
		s.Close()
		target := int64(1000 + rand.IntN(crashEvents-2000))
		cmd := exec.Command(self, "child-ingest", e.cand.Name, dsn)
		out, err := cmd.StdoutPipe()
		if err != nil {
			return res, err
		}
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			return res, err
		}
		killed := false
		sc := bufio.NewScanner(out)
		for sc.Scan() {
			n, _ := strconv.ParseInt(sc.Text(), 10, 64)
			if n >= target {
				_ = cmd.Process.Signal(syscall.SIGKILL)
				killed = true
				break
			}
		}
		_ = cmd.Wait()
		if err := afterCrash(ctx, e, dsn, &res, killed); err != nil {
			return res, err
		}
	}
	return res, nil
}

func childIngest(ctx context.Context, cand store.Candidate, dsn string) error {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return err
	}
	s, err := cand.Open(ctx, cfg, 2)
	if err != nil {
		return err
	}
	defer s.Close()
	w := bufio.NewWriter(os.Stdout)
	return ingestFrom(ctx, s, crashEvents, func(i int64) {
		if i%100 == 0 {
			fmt.Fprintln(w, i)
			w.Flush()
		}
	})
}

func crashDatabase(ctx context.Context, e *env) (crashResult, error) {
	var res crashResult
	for run := 0; run < crashRuns; run++ {
		dsn, s, err := e.fresh(ctx, 2)
		if err != nil {
			return res, err
		}
		target := int64(1000 + rand.IntN(crashEvents-2000))
		var progress atomic.Int64
		done := make(chan error, 1)
		go func() {
			done <- ingestFrom(ctx, s, crashEvents, func(i int64) { progress.Store(i) })
		}()
		stopped := false
	wait:
		for {
			select {
			case <-done:
				break wait
			case <-time.After(time.Millisecond):
				if progress.Load() >= target {
					if err := e.cl.stop("immediate"); err != nil {
						return res, err
					}
					stopped = true
					<-done
					break wait
				}
			}
		}
		s.Close()
		if stopped {
			if err := e.cl.start(); err != nil {
				return res, err
			}
		}
		if err := afterCrash(ctx, e, dsn, &res, stopped); err != nil {
			return res, err
		}
	}
	return res, nil
}

var hostile = struct {
	hook   string
	via    string
	events []string
}{
	hook: "x'); DROP TABLE executions;--",
	via:  "poll'); DELETE FROM hook_state;--",
	events: []string{
		"' OR '1'='1",
		"1; DROP TABLE processed_events; --",
		`\'; DROP TABLE processed_events; --`,
		"$1",
		"?",
		"?0 ?1 ?hook",
		`"double" and 'single'`,
		"é ✓ 𝄞",
		strings.Repeat("A'", 5000),
	},
}

type injectionResult struct {
	stored     string
	tables     int
	statements int
	inlined    int
	bound      int
	example    sent
}

func injection(ctx context.Context, e *env) (injectionResult, error) {
	var res injectionResult
	dsn, s, err := e.fresh(ctx, 2)
	if err != nil {
		return res, err
	}
	defer s.Close()
	before, err := countTables(ctx, dsn)
	if err != nil {
		return res, err
	}
	e.tr.record()
	for i, id := range hostile.events {
		cursor := int64(i + 1)
		first, err := s.Ingest(ctx, hostile.hook, store.Event{ID: id, CreatedAt: time.Unix(cursor, 0)}, hostile.via, &cursor)
		if err != nil {
			e.tr.stop()
			return res, fmt.Errorf("event %q: %w", id, err)
		}
		again, err := s.Ingest(ctx, hostile.hook, store.Event{ID: id, CreatedAt: time.Unix(cursor, 0)}, hostile.via, &cursor)
		if err != nil {
			e.tr.stop()
			return res, err
		}
		if !first || again {
			e.tr.stop()
			return res, fmt.Errorf("event %q: started %v then %v", id, first, again)
		}
	}
	statements := e.tr.stop()
	for _, st := range statements {
		if !strings.Contains(st.SQL, "processed_events") && !strings.Contains(st.SQL, "executions") && !strings.Contains(st.SQL, "hook_state") {
			continue
		}
		res.statements++
		if strings.Contains(st.SQL, "DROP TABLE") || strings.Contains(st.SQL, "DELETE FROM hook_state") {
			res.inlined++
			if res.example.SQL == "" && strings.Contains(st.SQL, "processed_events") {
				res.example = st
			}
		} else {
			res.bound++
			if res.example.SQL == "" && strings.Contains(st.SQL, "processed_events") {
				res.example = st
			}
		}
	}
	after, err := countTables(ctx, dsn)
	if err != nil {
		return res, err
	}
	res.tables = after - before

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return res, err
	}
	defer conn.Close(ctx)
	rows, err := conn.Query(ctx, `SELECT p.event_id FROM processed_events p
		JOIN executions x USING (hook_id, event_id)
		WHERE p.hook_id = $1 AND x.via = $2 ORDER BY x.id`, hostile.hook, hostile.via)
	if err != nil {
		return res, err
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return res, err
	}
	match := len(got) == len(hostile.events)
	for i := 0; match && i < len(got); i++ {
		match = got[i] == hostile.events[i]
	}
	var cursor int64
	if err := conn.QueryRow(ctx, "SELECT cursor FROM hook_state WHERE hook_id = $1", hostile.hook).Scan(&cursor); err != nil {
		return res, err
	}
	if match && cursor == int64(len(hostile.events)) {
		res.stored = fmt.Sprintf("%d of %d stored byte for byte, once each", len(got), len(hostile.events))
	} else {
		res.stored = fmt.Sprintf("MISMATCH: %d rows, cursor %d", len(got), cursor)
	}
	return res, nil
}

type readResult struct {
	workflows  int
	pages      int
	ok         bool
	queries    []int
	statements []string
}

func reads(ctx context.Context, e *env) (readResult, error) {
	var res readResult
	dsn, s, err := e.fresh(ctx, 2)
	if err != nil {
		return res, err
	}
	defer s.Close()
	owner, err := seedWorkflows(ctx, dsn)
	if err != nil {
		return res, err
	}
	var seen []store.Workflow
	after := int64(0)
	for {
		e.tr.record()
		page, err := s.WorkflowsPage(ctx, owner, after, 10)
		statements := e.tr.stop()
		if err != nil {
			return res, err
		}
		res.queries = append(res.queries, len(statements))
		if res.statements == nil {
			for _, st := range statements {
				res.statements = append(res.statements, st.SQL)
			}
		}
		if len(page) == 0 {
			break
		}
		res.pages++
		seen = append(seen, page...)
		after = page[len(page)-1].ID
	}
	res.workflows = len(seen)
	res.ok = checkWorkflows(seen, owner)
	return res, nil
}

const workflowsPerOwner = 25

// seedWorkflows gives an owner, and another account alongside, 25 workflows
// each, with three nodes inserted out of position order.
func seedWorkflows(ctx context.Context, dsn string) (owner int64, err error) {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return 0, err
	}
	defer conn.Close(ctx)
	var other int64
	if err := conn.QueryRow(ctx, "INSERT INTO accounts (email) VALUES ('owner@example.org') RETURNING id").Scan(&owner); err != nil {
		return 0, err
	}
	if err := conn.QueryRow(ctx, "INSERT INTO accounts (email) VALUES ('other@example.org') RETURNING id").Scan(&other); err != nil {
		return 0, err
	}
	for i := 1; i <= workflowsPerOwner; i++ {
		for _, acc := range []int64{owner, other} {
			var id int64
			if err := conn.QueryRow(ctx, "INSERT INTO workflows (owner_id, name, enabled) VALUES ($1, $2, true) RETURNING id",
				acc, fmt.Sprintf("workflow %d", i)).Scan(&id); err != nil {
				return 0, err
			}
			if _, err := conn.Exec(ctx, `INSERT INTO nodes (workflow_id, position, kind)
				VALUES ($1, 2, 'reaction'), ($1, 0, 'trigger'), ($1, 1, 'condition')`, id); err != nil {
				return 0, err
			}
		}
	}
	return owner, nil
}

func checkWorkflows(seen []store.Workflow, owner int64) bool {
	if len(seen) != workflowsPerOwner {
		return false
	}
	for i, w := range seen {
		ordered := i == 0 || seen[i-1].ID < w.ID
		nodesOK := len(w.Nodes) == 3 && w.Nodes[0].Kind == "trigger" && w.Nodes[1].Kind == "condition" && w.Nodes[2].Kind == "reaction"
		if w.OwnerID != owner || !ordered || !nodesOK {
			return false
		}
	}
	return true
}
