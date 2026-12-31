package runs_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"sync"
	"testing"

	"area/server/connectors"
	"area/server/engine"
	"area/server/internal/dbtest"
	"area/server/runs"

	"github.com/jackc/pgx/v5/pgxpool"
)

type chat struct {
	mu   sync.Mutex
	said []string
	on   func(text string)
}

func (c *chat) Check(context.Context, int64, map[string]string) error { return nil }

func (c *chat) Perform(ctx context.Context, call connectors.Call) (map[string]string, error) {
	if c.on != nil {
		c.on(call.Params["text"])
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.said = append(c.said, call.Params["text"])
	return nil, nil
}

func executor(pool *pgxpool.Pool, c *chat) *runs.Executor {
	quiet := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	return &runs.Executor{Pool: pool, Log: quiet, Engine: &engine.Engine{REActions: map[string]connectors.REAction{"chat.say": c}, Log: quiet}}
}

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// workflow says "<name> {{ trigger.n }}" for each of its runs.
func workflow(t *testing.T, pool *pgxpool.Pool, name string) int64 {
	t.Helper()
	owner := exec(t, pool, `INSERT INTO accounts (email) VALUES ($1) RETURNING id`, name+"@example.com")
	w := exec(t, pool, `INSERT INTO workflows (owner_id, name, enabled) VALUES ($1, $2, true) RETURNING id`, owner, name)
	root := exec(t, pool, `INSERT INTO nodes (workflow_id, kind, service, action) VALUES ($1, 'trigger', 'chat', 'heard') RETURNING id`, w)
	exec(t, pool, `INSERT INTO nodes (workflow_id, parent_id, kind, service, action, settings)
		VALUES ($1, $2, 'reaction', 'chat', 'say', jsonb_build_object('text', $3::text)) RETURNING id`, w, root, name+" {{ trigger.n }}")
	return w
}

func record(t *testing.T, pool *pgxpool.Pool, workflow int64, n int) int64 {
	t.Helper()
	return exec(t, pool, `INSERT INTO runs (workflow_id, occurrence, trigger_values)
		VALUES ($1, $2, jsonb_build_object('n', $2::text)) RETURNING id`, workflow, fmt.Sprint(n))
}

func statuses(t *testing.T, pool *pgxpool.Pool) map[string]int {
	t.Helper()
	rows, err := pool.Query(context.Background(), `SELECT status, count(*) FROM runs GROUP BY status`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[string]int{}
	for rows.Next() {
		var s string
		var n int
		if err := rows.Scan(&s, &n); err != nil {
			t.Fatal(err)
		}
		got[s] = n
	}
	return got
}

func TestDrainExecutesEveryRunOnceInTheOrderOfItsWorkflow(t *testing.T) {
	pool := dbtest.New(t)
	const each = 60
	for _, name := range []string{"a", "b"} {
		w := workflow(t, pool, name)
		for n := range each {
			record(t, pool, w, n)
		}
	}
	c := &chat{}
	e := executor(pool, c)
	for range 2 {
		if err := e.Drain(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"a", "b"} {
		var want []string
		for n := range each {
			want = append(want, fmt.Sprintf("%s %d", name, n))
		}
		got := slices.DeleteFunc(slices.Clone(c.said), func(s string) bool { return s[:1] != name })
		if !slices.Equal(got, want) {
			t.Errorf("%s said %q", name, got)
		}
	}
	if got := statuses(t, pool); !reflect.DeepEqual(got, map[string]int{"succeeded": 2 * each}) {
		t.Errorf("%v", got)
	}
}

func TestAnInterruptedRunIsExecutedAgain(t *testing.T) {
	pool := dbtest.New(t)
	w := workflow(t, pool, "a")
	for n := range 3 {
		record(t, pool, w, n)
	}
	ctx, cancel := context.WithCancel(context.Background())
	c := &chat{on: func(text string) {
		if text == "a 1" {
			cancel()
		}
	}}
	if err := executor(pool, c).Drain(ctx); err == nil {
		t.Fatal("an interrupted drain says nothing")
	}
	if got := statuses(t, pool); !reflect.DeepEqual(got, map[string]int{"succeeded": 1, "running": 2}) {
		t.Fatalf("after the interruption: %v", got)
	}
	if err := executor(pool, c).Drain(context.Background()); err != nil {
		t.Fatal(err)
	}
	if want := []string{"a 0", "a 1", "a 2"}; !slices.Equal(c.said, want) {
		t.Errorf("said %q, want %q", c.said, want)
	}
	if got := statuses(t, pool); !reflect.DeepEqual(got, map[string]int{"succeeded": 3}) {
		t.Errorf("%v", got)
	}
}

func TestARunKeepsWhereItEndedAndWhatItDid(t *testing.T) {
	pool := dbtest.New(t)
	w := workflow(t, pool, "a")
	root := exec(t, pool, `SELECT id FROM nodes WHERE workflow_id = $1 AND kind = 'trigger'`, w)
	exec(t, pool, `INSERT INTO nodes (workflow_id, parent_id, kind, position, service, action, settings)
		VALUES ($1, $2, 'reaction', 1, 'chat', 'say', '{"text": "{{ trigger.location }}"}') RETURNING id`, w, root)
	id := record(t, pool, w, 1)
	owner := exec(t, pool, `SELECT owner_id FROM workflows WHERE id = $1`, w)
	if err := executor(pool, &chat{}).Drain(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := runs.NewHistory(pool).Get(context.Background(), owner, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Outcome.Status != engine.Stopped || got.Outcome.Node != "node_3" || got.Outcome.Missing != "trigger.location" || got.FinishedAt == nil {
		t.Errorf("%+v", got)
	}
	want := []engine.Node{
		{Name: "node_2", REAction: "chat.say", State: engine.Done},
		{Name: "node_3", REAction: "chat.say", State: engine.StateStopped},
	}
	if !reflect.DeepEqual(got.Record.Nodes, want) {
		t.Errorf("%+v", got.Record.Nodes)
	}
	if _, err := runs.NewHistory(pool).Get(context.Background(), owner+1, id); !errors.Is(err, runs.ErrNotFound) {
		t.Errorf("another account reads it: %v", err)
	}
}

func TestARunNeverUsesNodesSavedAfterItsOccurrence(t *testing.T) {
	pool := dbtest.New(t)
	w := workflow(t, pool, "a")
	run := record(t, pool, w, 1)
	exec(t, pool, `UPDATE workflows SET updated_at = now() + interval '1 second' WHERE id = $1 RETURNING id`, w)
	c := &chat{}
	if err := executor(pool, c).Drain(context.Background()); err != nil {
		t.Fatal(err)
	}
	var status, reason string
	if err := pool.QueryRow(context.Background(), `SELECT status, reason FROM runs WHERE id = $1`, run).Scan(&status, &reason); err != nil {
		t.Fatal(err)
	}
	if status != "failed" || reason != "the workflow changed before this run was over" || len(c.said) != 0 {
		t.Errorf("%s: %s, said %q", status, reason, c.said)
	}
}
