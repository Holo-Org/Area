package hooks

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"area/server/internal/dbtest"
)

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// seed adds an account and a workflow with a trigger of the given Action, and
// returns the workflow's id.
func seed(t *testing.T, pool *pgxpool.Pool, owner int64, email, trigger string, enabled bool) (int64, int64) {
	t.Helper()
	ctx := context.Background()
	if owner == 0 {
		if err := pool.QueryRow(ctx, `INSERT INTO accounts (email) VALUES ($1) RETURNING id`, email).Scan(&owner); err != nil {
			t.Fatal(err)
		}
	}
	var wf int64
	if err := pool.QueryRow(ctx, `INSERT INTO workflows (owner_id, name, enabled) VALUES ($1, 'w', $2) RETURNING id`, owner, enabled).Scan(&wf); err != nil {
		t.Fatal(err)
	}
	service, action, _ := cutDot(trigger)
	if _, err := pool.Exec(ctx, `INSERT INTO nodes (workflow_id, kind, service, action, settings)
		VALUES ($1, 'trigger', $2, $3, '{"repository": "Holo-Org/playground"}')`, wf, service, action); err != nil {
		t.Fatal(err)
	}
	return owner, wf
}

func cutDot(s string) (string, string, bool) {
	for i := range s {
		if s[i] == '.' {
			return s[:i], s[i+1:], true
		}
	}
	return s, "", false
}

func newHook(t *testing.T, pool *pgxpool.Pool, wf int64, cursor string) Hook {
	t.Helper()
	var h Hook
	h.WorkflowID = wf
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO hooks (workflow_id, cursor, floor, fingerprint)
		 SELECT $1, $2, $2, nodes.service || '.' || nodes.action || E'\n' || nodes.settings::text
		 FROM nodes WHERE nodes.workflow_id = $1 AND nodes.kind = 'trigger' RETURNING id`, wf, cursor).Scan(&h.ID); err != nil {
		t.Fatal(err)
	}
	return h
}

func count(t *testing.T, pool *pgxpool.Pool, query string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func cursorOf(t *testing.T, pool *pgxpool.Pool, hook int64) string {
	t.Helper()
	var c string
	if err := pool.QueryRow(context.Background(), `SELECT cursor FROM hooks WHERE id = $1`, hook).Scan(&c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestIngestWritesOccurrenceRunAndCursorTogether(t *testing.T) {
	pool := dbtest.New(t)
	s := NewStore(pool)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	h := newHook(t, pool, wf, "c0")

	started, err := s.Ingest(context.Background(), h, Occurrence{
		Key: "e1", Cursor: "c1", Values: map[string]string{"title": "Fix it"},
	})
	if err != nil || !started {
		t.Fatalf("Ingest = %v, %v; want a started run", started, err)
	}
	if got := count(t, pool, `SELECT count(*) FROM runs WHERE hook_id = $1 AND occurrence = 'e1' AND status = 'running'
		AND trigger_values = '{"title": "Fix it"}'`, h.ID); got != 1 {
		t.Errorf("%d runs, want 1 with the trigger's values", got)
	}
	if c := cursorOf(t, pool, h.ID); c != "c1" {
		t.Errorf("cursor = %q, want c1", c)
	}

	// The same occurrence again starts nothing, and an empty cursor moves nothing.
	started, err = s.Ingest(context.Background(), h, Occurrence{Key: "e1"})
	if err != nil || started {
		t.Fatalf("second Ingest = %v, %v; want no new run", started, err)
	}
	if got := count(t, pool, `SELECT count(*) FROM runs WHERE hook_id = $1`, h.ID); got != 1 {
		t.Errorf("%d runs, want 1", got)
	}
	if c := cursorOf(t, pool, h.ID); c != "c1" {
		t.Errorf("cursor = %q, want c1 still", c)
	}
}

// Eight writers ingest the same thousand occurrences, as two runners that raced
// would: each occurrence starts exactly one run.
func TestRaceStartsEachOccurrenceOnce(t *testing.T) {
	pool := dbtest.New(t)
	s := NewStore(pool)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	h := newHook(t, pool, wf, "c0")

	const writers, occurrences = 8, 1000
	var started atomic.Int64
	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			order := rand.Perm(occurrences)
			for _, i := range order {
				ok, err := s.Ingest(context.Background(), h, Occurrence{Key: fmt.Sprint("e", i), Cursor: fmt.Sprint("c", i)})
				if err != nil {
					errs <- err
					return
				}
				if ok {
					started.Add(1)
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}

	if started.Load() != occurrences {
		t.Errorf("%d occurrences reported as new, want %d", started.Load(), occurrences)
	}
	if got := count(t, pool, `SELECT count(*) FROM runs WHERE hook_id = $1`, h.ID); got != occurrences {
		t.Errorf("%d runs, want %d", got, occurrences)
	}
	if got := count(t, pool, `SELECT count(DISTINCT occurrence) FROM runs WHERE hook_id = $1`, h.ID); got != occurrences {
		t.Errorf("%d distinct occurrences with a run, want %d", got, occurrences)
	}
}

// A process killed at any point of the transaction leaves nothing of it: no
// occurrence without its run, no run without its occurrence, no cursor that moved
// past an occurrence that was not recorded.
func TestCrashLeavesNothingHalfWritten(t *testing.T) {
	pool := dbtest.New(t)
	s := NewStore(pool)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	h := newHook(t, pool, wf, "c0")

	for _, stage := range []string{"occurrence", "run", "cursor"} {
		s.crash = func(at string) error {
			if at == stage {
				return errors.New("killed")
			}
			return nil
		}
		if _, err := s.Ingest(context.Background(), h, Occurrence{Key: "e1", Cursor: "c1"}); err == nil {
			t.Fatalf("a crash at %q went unnoticed", stage)
		}
		if n := count(t, pool, `SELECT count(*) FROM hook_occurrences WHERE hook_id = $1`, h.ID); n != 0 {
			t.Errorf("crash at %q left %d occurrences", stage, n)
		}
		if n := count(t, pool, `SELECT count(*) FROM runs WHERE hook_id = $1`, h.ID); n != 0 {
			t.Errorf("crash at %q left %d runs", stage, n)
		}
		if c := cursorOf(t, pool, h.ID); c != "c0" {
			t.Errorf("crash at %q moved the cursor to %q", stage, c)
		}
	}

	s.crash = nil
	if ok, err := s.Ingest(context.Background(), h, Occurrence{Key: "e1", Cursor: "c1"}); err != nil || !ok {
		t.Fatalf("the retry = %v, %v; want a started run", ok, err)
	}
}

// A crash at a random stage of roughly one transaction in thirty, over two
// thousand occurrences, each time rereading from the persisted cursor with a
// small overlap, as a restarted runner does.
func TestRepeatedCrashesStartEachOccurrenceExactlyOnce(t *testing.T) {
	pool := dbtest.New(t)
	s := NewStore(pool)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	h := newHook(t, pool, wf, "0")

	const total = 2000
	s.crash = func(string) error {
		if rand.IntN(90) == 0 { // three stages per transaction
			return errors.New("killed")
		}
		return nil
	}
	for done := 0; done < total; {
		// What a restarted runner does: read the persisted cursor, and ingest what
		// follows it, plus an overlap of 3 that the occurrence key absorbs.
		var cur int
		if _, err := fmt.Sscan(cursorOf(t, pool, h.ID), &cur); err != nil {
			t.Fatal(err)
		}
		for i := max(cur-3, 0); i < total; i++ {
			next := max(cur, i+1)
			_, err := s.Ingest(context.Background(), h, Occurrence{Key: fmt.Sprint("e", i), Cursor: fmt.Sprint(next)})
			if err != nil {
				break // killed: start over from the cursor
			}
		}
		if _, err := fmt.Sscan(cursorOf(t, pool, h.ID), &done); err != nil {
			t.Fatal(err)
		}
	}

	if got := count(t, pool, `SELECT count(*) FROM runs WHERE hook_id = $1`, h.ID); got != total {
		t.Errorf("%d runs, want %d", got, total)
	}
	if got := count(t, pool, `SELECT count(*) FROM (SELECT occurrence FROM runs WHERE hook_id = $1 GROUP BY occurrence HAVING count(*) > 1) d`, h.ID); got != 0 {
		t.Errorf("%d occurrences started more than once", got)
	}
	if got := count(t, pool, `SELECT count(*) FROM hook_occurrences WHERE hook_id = $1`, h.ID); got != total {
		t.Errorf("%d occurrences recorded, want %d", got, total)
	}
}

type fake struct {
	mu       sync.Mutex
	start    string
	startErr error // what Start fails with
	hang     bool  // Start waits for its context to end
	starts   int
	polls    int
	result   Result
	err      error
	seen     []Cursor
	started  []Hook
}

func (f *fake) Start(ctx context.Context, h Hook) (string, error) {
	f.mu.Lock()
	f.starts++
	f.started = append(f.started, h)
	hang, err, start := f.hang, f.startErr, f.start
	f.mu.Unlock()
	if hang {
		<-ctx.Done()
		return "", ctx.Err()
	}
	return start, err
}

func (f *fake) Poll(_ context.Context, _ Hook, c Cursor) (Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.polls++
	f.seen = append(f.seen, c)
	return f.result, f.err
}

func runner(pool *pgxpool.Pool, src Source) *Runner {
	return &Runner{Pool: pool, Sources: map[string]Source{"github.review_requested": src}, Interval: time.Hour, Log: quiet()}
}

func TestANewHooksFirstCursorIsItsFloor(t *testing.T) {
	pool := dbtest.New(t)
	owner, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	src := &fake{start: "now-42"}
	r := runner(pool, src)

	r.Tick(context.Background())
	r.Tick(context.Background())

	var cursor, floor string
	if err := pool.QueryRow(context.Background(), `SELECT cursor, floor FROM hooks WHERE workflow_id = $1`, wf).Scan(&cursor, &floor); err != nil {
		t.Fatal(err)
	}
	if cursor != "now-42" || floor != "now-42" {
		t.Errorf("cursor, floor = %q, %q; want both the Source's Start", cursor, floor)
	}
	if src.starts != 1 {
		t.Errorf("Start ran %d times, want 1: the second tick found the hook", src.starts)
	}
	if got := src.started[0]; got.Owner != owner || got.WorkflowID != wf || got.Settings["repository"] != "Holo-Org/playground" {
		t.Errorf("Start saw %+v, want the owner, the workflow and the trigger's settings", got)
	}
	// The first poll is handed the floor it must not read below.
	if len(src.seen) != 1 || src.seen[0] != (Cursor{Value: "now-42", Floor: "now-42"}) {
		t.Errorf("Poll saw %+v", src.seen)
	}
}

func TestPollStartsOneRunPerOccurrenceAndRecordsWhatOnlyTheOverlapCaught(t *testing.T) {
	pool := dbtest.New(t)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	src := &fake{start: "10"}
	r := runner(pool, src)
	r.Tick(context.Background())

	src.result = Result{
		Occurrences: []Occurrence{
			{Key: "9", Values: map[string]string{"title": "late"}, OverlapOnly: true},
			{Key: "11", Values: map[string]string{"title": "first"}, Cursor: "11"},
			{Key: "12", Values: map[string]string{"title": "second"}, Cursor: "12"},
		},
		Cursor: "12",
	}
	r.later = map[int64]time.Time{}
	r.Tick(context.Background())

	if got := count(t, pool, `SELECT count(*) FROM runs WHERE workflow_id = $1`, wf); got != 3 {
		t.Errorf("%d runs, want 3", got)
	}
	if got := count(t, pool, `SELECT count(*) FROM hook_occurrences WHERE overlap_only`); got != 1 {
		t.Errorf("%d occurrences marked overlap-only, want 1", got)
	}
	if got := count(t, pool, `SELECT count(*) FROM hook_occurrences WHERE overlap_only AND occurrence = '9'`); got != 1 {
		t.Errorf("the overlap-only one is not occurrence 9")
	}

	// The same poll again, as an overlap would repeat it: nothing new starts.
	r.later = map[int64]time.Time{}
	r.Tick(context.Background())
	if got := count(t, pool, `SELECT count(*) FROM runs WHERE workflow_id = $1`, wf); got != 3 {
		t.Errorf("%d runs after a repeated poll, want 3", got)
	}
	if got := src.seen[len(src.seen)-1]; got.Value != "12" || got.Floor != "10" {
		t.Errorf("the last poll saw %+v, want cursor 12 above floor 10", got)
	}
}

func TestLastCheckedMovesOnAnIdlePollButNotOnAFailedOne(t *testing.T) {
	pool := dbtest.New(t)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	_, never := seed(t, pool, 0, "b@example.org", "github.review_requested", false)
	src := &fake{start: "c0"}
	r := runner(pool, src)
	ctx := context.Background()

	r.Tick(ctx) // creates the hook, then polls it: nothing found
	checked, err := LastChecked(ctx, pool, []int64{wf, never})
	first, ok := checked[wf]
	if err != nil || !ok {
		t.Fatalf("LastChecked after an idle poll = %v, %v; want a time for %d", checked, err, wf)
	}
	if _, ok := checked[never]; ok {
		t.Errorf("a workflow that was never polled has a time: %v", checked)
	}

	time.Sleep(5 * time.Millisecond)
	src.err = errors.New("GitHub is down")
	r.later = map[int64]time.Time{}
	r.Tick(ctx)
	checked, _ = LastChecked(ctx, pool, []int64{wf})
	if again := checked[wf]; !again.Equal(first) {
		t.Errorf("a failed poll moved the time from %v to %v", first, again)
	}
	if len(r.fails) != 1 {
		t.Errorf("%d hooks counted as failing, want 1", len(r.fails))
	}
}

func TestADisabledWorkflowIsNotPolled(t *testing.T) {
	pool := dbtest.New(t)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", false)
	src := &fake{start: "c0"}
	r := runner(pool, src)

	r.Tick(context.Background())
	if src.starts != 0 || src.polls != 0 {
		t.Fatalf("a disabled workflow was started %d and polled %d times", src.starts, src.polls)
	}

	newHook(t, pool, wf, "c0")
	r.Tick(context.Background())
	if src.polls != 0 {
		t.Errorf("a disabled workflow's hook was polled")
	}
	if _, err := pool.Exec(context.Background(), `UPDATE workflows SET enabled = true WHERE id = $1`, wf); err != nil {
		t.Fatal(err)
	}
	r.Tick(context.Background())
	if src.polls != 1 {
		t.Errorf("polled %d times once enabled, want 1", src.polls)
	}
}

func TestATriggerWithoutASourceIsSkipped(t *testing.T) {
	pool := dbtest.New(t)
	seed(t, pool, 0, "a@example.org", "todoist.task_completed", true)
	src := &fake{start: "c0"}
	r := runner(pool, src)

	r.Tick(context.Background())
	if got := count(t, pool, `SELECT count(*) FROM hooks`); got != 0 {
		t.Errorf("%d hooks created for a trigger nobody polls", got)
	}
	if src.starts != 0 {
		t.Error("the wrong source was started")
	}
}

func TestAFailingPollWaitsAndTheServiceCanAskForMore(t *testing.T) {
	pool := dbtest.New(t)
	seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	src := &fake{start: "c0", err: errors.New("boom")}
	r := runner(pool, src)
	r.Interval = 10 * time.Second
	ctx := context.Background()

	r.Tick(ctx)
	r.Tick(ctx) // too soon: not polled again
	if src.polls != 1 {
		t.Errorf("polled %d times, want 1 while backing off", src.polls)
	}
	var id int64
	for id = range r.later {
	}
	if wait := time.Until(r.later[id]); wait < 5*time.Second || wait > 10*time.Second {
		t.Errorf("first retry in %v, want about the interval", wait)
	}

	src.err = &RetryLater{After: 3 * time.Minute, Err: errors.New("429")}
	r.later[id] = time.Time{}
	r.Tick(ctx)
	if wait := time.Until(r.later[id]); wait < 2*time.Minute+50*time.Second || wait > 3*time.Minute {
		t.Errorf("retry in %v, want the 3 minutes the service asked for", wait)
	}

	src.err = nil
	src.result = Result{Wait: 5 * time.Minute}
	r.later[id] = time.Time{}
	r.Tick(ctx)
	if wait := time.Until(r.later[id]); wait < 4*time.Minute+50*time.Second {
		t.Errorf("next poll in %v, want at least the 5 minutes the service asked for", wait)
	}
	if r.fails[id] != 0 {
		t.Error("a good poll did not clear the failures")
	}
}

func TestBackoffDoublesUpToAQuarterOfAnHour(t *testing.T) {
	for failures, want := range map[int]time.Duration{
		1: time.Minute, 2: 2 * time.Minute, 3: 4 * time.Minute, 4: 8 * time.Minute,
		5: 15 * time.Minute, 30: 15 * time.Minute,
	} {
		if got := backoff(time.Minute, failures); got != want {
			t.Errorf("backoff after %d failures = %v, want %v", failures, got, want)
		}
	}
}

func TestReadFromNeverGoesBelowTheFloor(t *testing.T) {
	floor := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name   string
		cursor time.Time
		want   time.Time
	}{
		{"a new hook", floor, floor},
		{"just after the floor", floor.Add(2 * time.Minute), floor},
		{"long after the floor", floor.Add(time.Hour), floor.Add(55 * time.Minute)},
	} {
		if got := ReadFrom(c.cursor, floor, 5*time.Minute); !got.Equal(c.want) {
			t.Errorf("%s: ReadFrom = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestOnlyOneRunnerRunsAtATime(t *testing.T) {
	pool := dbtest.New(t)
	ctx, stop := context.WithCancel(context.Background())
	first := runner(pool, &fake{start: "c0"})
	done := make(chan error, 1)
	go func() { done <- first.Run(ctx) }()

	// Wait for the first to hold the lock.
	held := func() bool {
		return count(t, pool, `SELECT count(*) FROM pg_locks
			WHERE locktype = 'advisory' AND granted AND ((classid::bigint << 32) | objid::bigint) = $1`, lockKey) == 1
	}
	for deadline := time.Now().Add(5 * time.Second); !held(); time.Sleep(10 * time.Millisecond) {
		select {
		case err := <-done:
			t.Fatalf("the first runner stopped with %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("the first runner never took the lock")
		}
	}
	if err := runner(pool, &fake{}).Run(context.Background()); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("a second runner = %v, want ErrAlreadyRunning", err)
	}

	stop()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	// The lock is free again.
	ctx2, stop2 := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer stop2()
	if err := runner(pool, &fake{start: "c0"}).Run(ctx2); err != nil {
		t.Errorf("a runner after the first stopped = %v, want it to run", err)
	}
}

func TestChangingTheTriggerStartsANewHook(t *testing.T) {
	pool := dbtest.New(t)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	src := &fake{start: "c0", result: Result{Occurrences: []Occurrence{{Key: "e1", Cursor: "c1"}}}}
	r := runner(pool, src)
	ctx := context.Background()

	r.Tick(ctx)
	if src.starts != 1 || count(t, pool, `SELECT count(*) FROM hook_occurrences`) != 1 {
		t.Fatalf("started %d times, want 1 hook that has seen e1", src.starts)
	}
	var old int64
	if err := pool.QueryRow(ctx, `SELECT id FROM hooks WHERE workflow_id = $1`, wf).Scan(&old); err != nil {
		t.Fatal(err)
	}

	// The owner points the trigger at another repository, as an update of the workflow does.
	if _, err := pool.Exec(ctx, `UPDATE nodes SET settings = '{"repository": "Holo-Org/other"}'
		WHERE workflow_id = $1 AND kind = 'trigger'`, wf); err != nil {
		t.Fatal(err)
	}
	src.mu.Lock()
	src.start, src.result = "c-new", Result{}
	src.mu.Unlock()
	r.Tick(ctx)

	if src.starts != 2 {
		t.Fatalf("Start ran %d times, want 2: once for each trigger", src.starts)
	}
	if got := src.started[1].Settings["repository"]; got != "Holo-Org/other" {
		t.Errorf("the new hook was started for %q", got)
	}
	var id int64
	var cursor, floor string
	if err := pool.QueryRow(ctx, `SELECT id, cursor, floor FROM hooks WHERE workflow_id = $1`, wf).Scan(&id, &cursor, &floor); err != nil {
		t.Fatal(err)
	}
	if id == old || cursor != "c-new" || floor != "c-new" {
		t.Errorf("hook %d (was %d) stands at %q, %q; want a new hook that starts from the new trigger", id, old, cursor, floor)
	}
	if got := count(t, pool, `SELECT count(*) FROM hook_occurrences`); got != 0 {
		t.Errorf("%d occurrences kept from the old trigger, want 0", got)
	}

	// Left alone, the hook is not replaced again.
	r.Tick(ctx)
	if src.starts != 2 {
		t.Errorf("Start ran %d times after an unchanged tick, want 2", src.starts)
	}
}

func TestChangingTheTriggerKeepsTheRuns(t *testing.T) {
	pool := dbtest.New(t)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	src := &fake{start: "c0", result: Result{Occurrences: []Occurrence{{Key: "e1", Cursor: "c1"}, {Key: "e2", Cursor: "c2"}}}}
	r := runner(pool, src)
	ctx := context.Background()
	r.Tick(ctx)
	if _, err := pool.Exec(ctx, `UPDATE runs SET status = 'succeeded', finished_at = now() WHERE occurrence = 'e1'`); err != nil {
		t.Fatal(err)
	}

	if _, err := pool.Exec(ctx, `UPDATE nodes SET settings = '{"repository": "Holo-Org/other"}'
		WHERE workflow_id = $1 AND kind = 'trigger'`, wf); err != nil {
		t.Fatal(err)
	}
	src.mu.Lock()
	src.start, src.result = "c-new", Result{}
	src.mu.Unlock()
	r.Tick(ctx)

	if got := count(t, pool, `SELECT count(*) FROM hook_occurrences`); got != 0 {
		t.Errorf("%d occurrences kept from the old trigger, want 0", got)
	}
	rows, err := pool.Query(ctx, `SELECT occurrence, status, hook_id IS NULL FROM runs WHERE workflow_id = $1 ORDER BY occurrence`, wf)
	if err != nil {
		t.Fatal(err)
	}
	type run struct {
		occurrence, status string
		detached           bool
	}
	got, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (run, error) {
		var r run
		err := row.Scan(&r.occurrence, &r.status, &r.detached)
		return r, err
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []run{{"e1", "succeeded", true}, {"e2", "running", true}}
	if !slices.Equal(got, want) {
		t.Errorf("runs after the trigger changed = %v, want %v", got, want)
	}
}

func TestAHookMadeBeforeFingerprintsIsReplacedOnce(t *testing.T) {
	pool := dbtest.New(t)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	if _, err := pool.Exec(context.Background(), `INSERT INTO hooks (workflow_id, cursor, floor) VALUES ($1, 'old', 'old')`, wf); err != nil {
		t.Fatal(err)
	}
	src := &fake{start: "c0"}
	r := runner(pool, src)
	r.Tick(context.Background())
	r.Tick(context.Background())
	if src.starts != 1 {
		t.Errorf("Start ran %d times, want 1", src.starts)
	}
	if c := cursorOf(t, pool, hookOf(t, pool, wf)); c != "c0" {
		t.Errorf("cursor = %q, want the new hook's", c)
	}
}

func hookOf(t *testing.T, pool *pgxpool.Pool, wf int64) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(context.Background(), `SELECT id FROM hooks WHERE workflow_id = $1`, wf).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestAHungStartDoesNotHoldUpTheOtherHooks(t *testing.T) {
	pool := dbtest.New(t)
	_, hung := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	_, healthy := seed(t, pool, 0, "b@example.org", "github.review_requested", true)
	newHook(t, pool, healthy, "c0")
	src := &fake{start: "c0", hang: true}
	r := runner(pool, src)
	r.Timeout = 300 * time.Millisecond

	began := time.Now()
	r.Tick(context.Background())
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("a tick took %v with a hung Start, want about the timeout", took)
	}
	if src.polls != 1 {
		t.Errorf("polled %d times, want 1: the healthy hook is polled while the other Start hangs", src.polls)
	}
	if got := count(t, pool, `SELECT count(*) FROM hooks WHERE workflow_id = $1`, hung); got != 0 {
		t.Errorf("a hook was created for the workflow whose Start never answered")
	}
}

func TestAFailingStartWaitsBeforeTryingAgain(t *testing.T) {
	pool := dbtest.New(t)
	seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	src := &fake{startErr: &RetryLater{After: time.Hour, Err: errors.New("429")}}
	r := runner(pool, src)
	ctx := context.Background()

	for range 3 {
		r.Tick(ctx)
	}
	if src.starts != 1 {
		t.Errorf("Start ran %d times in three ticks, want 1 while the service asks for an hour", src.starts)
	}

	src.mu.Lock()
	src.startErr = errors.New("boom")
	src.mu.Unlock()
	for id := range r.startLater {
		r.startLater[id] = time.Time{}
	}
	r.Tick(ctx)
	r.Tick(ctx)
	if src.starts != 2 {
		t.Errorf("Start ran %d times, want 2: a plain failure backs off as well", src.starts)
	}
}

func TestARunnerStopsWhenItLosesTheLock(t *testing.T) {
	pool := dbtest.New(t)
	r := runner(pool, &fake{start: "c0"})
	r.Interval = 40 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel) // runs before the pool closes, so a runner that never stops cannot hold it
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	locked := func() int {
		return count(t, pool, `SELECT count(*) FROM pg_locks
			WHERE locktype = 'advisory' AND granted AND ((classid::bigint << 32) | objid::bigint) = $1`, lockKey)
	}
	for deadline := time.Now().Add(5 * time.Second); locked() != 1; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the runner never took the lock")
		}
	}
	// The database drops the connection that holds the lock, as a restart would.
	if _, err := pool.Exec(context.Background(), `SELECT pg_terminate_backend(pid) FROM pg_locks
		WHERE locktype = 'advisory' AND granted AND ((classid::bigint << 32) | objid::bigint) = $1`, lockKey); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err == nil {
			t.Error("the runner stopped without saying the lock was lost")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the runner kept running without its lock")
	}
}

func TestARunnerExecutesRunsWhenItStartsAndAfterEachTurn(t *testing.T) {
	pool := dbtest.New(t)
	r := runner(pool, &fake{start: "c0"})
	r.Interval = 40 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	started, release, returned := make(chan struct{}), make(chan struct{}), make(chan struct{})
	r.Execute = func(ctx context.Context) error {
		started <- struct{}{}
		select {
		case <-release:
			return errors.New("the next turn tries again")
		case <-ctx.Done():
			close(returned)
			return ctx.Err()
		}
	}
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	wait := func(what string, c <-chan struct{}) {
		t.Helper()
		select {
		case <-c:
		case <-time.After(5 * time.Second):
			t.Fatal(what)
		}
	}
	wait("the runs were never executed", started)
	release <- struct{}{}
	wait("the runs were not executed again after a turn", started)
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	select {
	case <-returned:
	default:
		t.Error("the runner gave its lock back while it still executed runs")
	}
}

func TestLastCheckedReportsADatabaseError(t *testing.T) {
	pool := dbtest.New(t)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if at, err := LastChecked(ctx, pool, []int64{wf}); err == nil {
		t.Errorf("LastChecked on a cancelled context = %v, nil; want the error", at)
	}
}

func TestAHookIsPolledOnceAnIntervalEvenWhenThePollIsSlow(t *testing.T) {
	pool := dbtest.New(t)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	src := &fake{start: "c0"}
	r := runner(pool, src)
	r.Interval = 4 * time.Second // a tick is a second
	began := time.Now()
	r.Tick(context.Background())
	id := hookOf(t, pool, wf)
	// The next poll is due once the interval, less half a tick, has passed since the
	// poll began, so the tick that falls just short of the interval takes it.
	if !r.due(id, began.Add(4*time.Second-400*time.Millisecond)) {
		t.Error("a hook just short of its time was left for the following tick")
	}
	if r.due(id, began.Add(3*time.Second)) {
		t.Error("a hook a whole tick early was polled")
	}
}

func TestTheWaitAServiceAsksForIsNeverCutShort(t *testing.T) {
	pool := dbtest.New(t)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	src := &fake{start: "c0", result: Result{Wait: 5 * time.Second}}
	r := runner(pool, src)
	r.Interval = 4 * time.Second // a tick is a second
	ctx := context.Background()

	began := time.Now()
	r.Tick(ctx)
	id := hookOf(t, pool, wf)
	if r.due(id, began.Add(5*time.Second-100*time.Millisecond)) {
		t.Error("a hook was due before the wait its last poll asked for")
	}

	src.mu.Lock()
	src.err = &RetryLater{After: 5 * time.Second, Err: errors.New("429")}
	src.mu.Unlock()
	r.later[id] = time.Time{}
	began = time.Now()
	r.Tick(ctx)
	if r.due(id, began.Add(5*time.Second-100*time.Millisecond)) {
		t.Error("a hook was due before the RetryLater of its failed poll")
	}
}

func TestTheWaitAFailedStartAsksForIsNeverCutShort(t *testing.T) {
	pool := dbtest.New(t)
	_, wf := seed(t, pool, 0, "a@example.org", "github.review_requested", true)
	src := &fake{startErr: &RetryLater{After: 5 * time.Second, Err: errors.New("429")}}
	r := runner(pool, src)
	r.Interval = 4 * time.Second // a tick is a second
	began := time.Now()
	r.Tick(context.Background())
	if r.dueStart(wf, began.Add(5*time.Second-100*time.Millisecond)) {
		t.Error("a Start was due before the RetryLater it failed with")
	}
}
