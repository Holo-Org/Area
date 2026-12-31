package hooks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"area/server/db/store"
)

const (
	// DefaultInterval is how often each hook is polled, unless its service asks
	// for longer. GitHub's issue events answer 304 without costing quota, and
	// report 60 seconds as their own interval.
	DefaultInterval = 60 * time.Second

	maxBackoff   = 15 * time.Minute
	pollTimeout  = 30 * time.Second
	concurrently = 4

	// lockKey is the advisory lock that makes the runner a single instance.
	lockKey int64 = 0x4152_4541_484f_4f4b // "AREAHOOK"
)

// Runner polls every enabled workflow's hook. Run exactly one per database: Run
// takes an advisory lock and refuses to start when another runner holds it.
type Runner struct {
	Pool *pgxpool.Pool
	// Sources maps "service.action" to the connector that polls it.
	Sources  map[string]Source
	Interval time.Duration // DefaultInterval when zero
	// Timeout bounds each Start and each Poll, so one hung service never holds up the
	// others. pollTimeout when zero.
	Timeout time.Duration
	// Execute performs the runs that are recorded and not finished. Run calls it when
	// it starts and after every turn, beside the polling and never twice at once, and
	// only while it holds the lock. Nil leaves the runs unfinished.
	Execute func(context.Context) error
	Log     *slog.Logger // slog.Default() when nil

	store *Store
	mu    sync.Mutex
	later map[int64]time.Time // hook id -> not before
	fails map[int64]int       // hook id -> consecutive failures
	// A workflow whose Start failed waits the same way, before it has a hook.
	startLater map[int64]time.Time // workflow id -> not before
	startFails map[int64]int       // workflow id -> consecutive failures
	warn       map[string]bool     // a missing source is reported once
}

func (r *Runner) init() {
	if r.store == nil {
		r.store = NewStore(r.Pool)
		r.later = map[int64]time.Time{}
		r.fails = map[int64]int{}
		r.startLater = map[int64]time.Time{}
		r.startFails = map[int64]int{}
		r.warn = map[string]bool{}
	}
	if r.Interval <= 0 {
		r.Interval = DefaultInterval
	}
	if r.Timeout <= 0 {
		r.Timeout = pollTimeout
	}
	if r.Log == nil {
		r.Log = slog.Default()
	}
}

// Run takes the lock and runs Tick every interval until ctx ends. It returns
// ErrAlreadyRunning without polling anything when another runner holds the lock,
// and stops with an error when its own connection, which holds the lock, is lost: a
// database restart frees the lock, and another runner may have taken it by then.
// It checks before each turn, so a turn under way when the lock goes still finishes
// and may poll what the other runner polls too. That costs quota and nothing more,
// since a run is started once per occurrence whoever ingests it.
func (r *Runner) Run(ctx context.Context) error {
	r.init()
	conn, err := r.Pool.Acquire(ctx)
	if err != nil {
		return err
	}
	// The lock belongs to this connection: it is released when the process dies,
	// however it dies.
	locked := false
	defer func() {
		if locked {
			// Never hand a connection that holds the lock back to the pool.
			_ = conn.Hijack().Close(context.Background())
			return
		}
		conn.Release()
	}()
	var got bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, lockKey).Scan(&got); err != nil {
		return fmt.Errorf("take the runner lock: %w", err)
	}
	if !got {
		return ErrAlreadyRunning
	}
	locked = true
	defer func() {
		_, err := conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, lockKey)
		locked = err != nil
	}()

	turn, stop := r.executing(ctx)
	defer stop()

	t := time.NewTicker(r.tick())
	defer t.Stop()
	for {
		if _, err := conn.Exec(ctx, `SELECT 1`); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("the runner lock is lost: %w", err)
		}
		r.Tick(ctx)
		turn()
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// executing calls Execute in a goroutine of its own, once now and once after each call
// of turn. stop interrupts it and waits for it to return.
func (r *Runner) executing(ctx context.Context) (turn, stop func()) {
	if r.Execute == nil {
		return func() {}, func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	wake, done := make(chan struct{}, 1), make(chan struct{})
	turn = func() {
		select {
		case wake <- struct{}{}:
		default:
		}
	}
	go func() {
		defer close(done)
		for {
			if err := r.Execute(ctx); err != nil && ctx.Err() == nil {
				r.Log.Error("execute the runs", "err", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-wake:
			}
		}
	}()
	return turn, func() { cancel(); <-done }
}

// tick is how often Run looks for hooks that are due. A hook is polled only when
// its own time has come, so this only bounds how late that can be.
func (r *Runner) tick() time.Duration { return max(r.Interval/4, time.Second) }

// Tick is one turn: it drops the hook of every workflow whose trigger changed,
// creates the hook of every enabled workflow that lacks one, then polls each hook
// that is due.
func (r *Runner) Tick(ctx context.Context) {
	r.init()
	r.dropStaleHooks(ctx)

	starts, err := r.store.q.ListWorkflowsWithoutHook(ctx)
	if err != nil {
		r.Log.Error("list the workflows without a hook", "err", err)
		return
	}
	// A Start and a Poll are bounded by the same timeout, and a Start that fails
	// waits before its next try, so a service that hangs delays one turn by at most
	// that timeout.
	r.each(len(starts), func(i int) bool { return r.dueStart(starts[i].WorkflowID, time.Now()) },
		func(i int) { r.startOne(ctx, starts[i]) })

	targets, err := r.store.q.ListPollTargets(ctx)
	if err != nil {
		r.Log.Error("list the hooks", "err", err)
		return
	}
	r.each(len(targets), func(i int) bool { return r.due(targets[i].HookID, time.Now()) },
		func(i int) { r.pollOne(ctx, targets[i]) })
}

// each runs job for every index that is due, a few at a time, and waits for them.
func (r *Runner) each(n int, due func(int) bool, job func(int)) {
	sem := make(chan struct{}, concurrently)
	var wg sync.WaitGroup
	for i := range n {
		if !due(i) {
			continue
		}
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() { <-sem; wg.Done() }()
			job(i)
		}()
	}
	wg.Wait()
}

// due reports whether a hook's time has come. That time is a "not before": a service
// that asked for a wait is never called sooner.
func (r *Runner) due(hook int64, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return !now.Before(r.later[hook])
}

func (r *Runner) dueStart(workflow int64, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return !now.Before(r.startLater[workflow])
}

// dropStaleHooks deletes the hook of each workflow whose trigger is no longer the one
// the hook was made for. Its cursor and the occurrences it has seen belong to the old
// trigger: the next turn starts a new hook, whose first cursor is its floor.
func (r *Runner) dropStaleHooks(ctx context.Context) {
	dropped, err := r.store.q.DeleteStaleHooks(ctx)
	if err != nil {
		r.Log.Error("drop the hooks whose trigger changed", "err", err)
		return
	}
	for _, workflow := range dropped {
		r.Log.Info("the trigger changed, so its hook starts again", "workflow", workflow)
	}
}

// startOne gives a workflow without one its hook. The Source's Start runs outside any
// transaction; its cursor becomes the hook's floor too.
func (r *Runner) startOne(ctx context.Context, w store.ListWorkflowsWithoutHookRow) {
	src, ok := r.source(w.Service.String, w.Action.String)
	if !ok {
		return
	}
	h := Hook{WorkflowID: w.WorkflowID, Owner: w.OwnerID}
	var err error
	if h.Settings, err = settings(w.Settings); err != nil {
		r.Log.Error("read the trigger's settings", "workflow", w.WorkflowID, "err", err)
		r.mu.Lock()
		r.startLater[w.WorkflowID] = time.Now().Add(maxBackoff)
		r.mu.Unlock()
		return
	}
	sctx, cancel := context.WithTimeout(ctx, r.Timeout)
	defer cancel()
	cur, err := src.Start(sctx, h)
	if err == nil && cur == "" {
		err = errors.New("no cursor")
	}
	if err != nil {
		wait := r.failedIn(r.startLater, r.startFails, w.WorkflowID, err)
		r.Log.Warn("start a hook", "workflow", w.WorkflowID, "retry_in", wait, "err", err)
		return
	}
	// Written at once: a restart before the first occurrence would otherwise
	// compute "now" again and skip what happened in between.
	if _, err := r.store.q.CreateHook(ctx, store.CreateHookParams{
		WorkflowID: w.WorkflowID, Cursor: cur, Fingerprint: w.Fingerprint,
	}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		wait := r.failedIn(r.startLater, r.startFails, w.WorkflowID, err)
		r.Log.Error("create a hook", "workflow", w.WorkflowID, "retry_in", wait, "err", err)
		return
	}
	r.mu.Lock()
	delete(r.startFails, w.WorkflowID)
	delete(r.startLater, w.WorkflowID)
	r.mu.Unlock()
}

func (r *Runner) pollOne(ctx context.Context, t store.ListPollTargetsRow) {
	src, ok := r.source(t.Service.String, t.Action.String)
	if !ok {
		r.later1(t.HookID, maxBackoff)
		return
	}
	began := time.Now()
	h := Hook{ID: t.HookID, WorkflowID: t.WorkflowID, Owner: t.OwnerID}
	var err error
	if h.Settings, err = settings(t.Settings); err != nil {
		r.Log.Error("read the trigger's settings", "workflow", t.WorkflowID, "err", err)
		r.later1(t.HookID, maxBackoff)
		return
	}

	pctx, cancel := context.WithTimeout(ctx, r.Timeout)
	defer cancel()
	res, err := src.Poll(pctx, h, Cursor{Value: t.Cursor, Floor: t.Floor})
	if err != nil {
		wait := r.failed(t.HookID, err)
		r.Log.Warn("poll a hook", "hook", t.HookID, "workflow", t.WorkflowID, "retry_in", wait, "err", err)
		return
	}
	for _, o := range res.Occurrences {
		started, err := r.store.Ingest(ctx, h, o)
		if err != nil {
			// What was ingested stays, with its cursor. The rest is read again.
			wait := r.failed(t.HookID, err)
			r.Log.Error("ingest an occurrence", "hook", t.HookID, "occurrence", o.Key, "retry_in", wait, "err", err)
			return
		}
		if started && o.OverlapOnly {
			r.Log.Info("the overlap caught an occurrence", "hook", t.HookID, "occurrence", o.Key)
		}
	}
	if err := r.store.Checked(ctx, h, res.Cursor); err != nil {
		wait := r.failed(t.HookID, err)
		r.Log.Error("record a check", "hook", t.HookID, "retry_in", wait, "err", err)
		return
	}
	r.mu.Lock()
	delete(r.fails, t.HookID)
	// Counted from the start of the poll, so a slow one does not stretch the interval.
	// The interval alone is half a tick short: the runner only looks every tick, so the
	// tick that falls just before it would otherwise leave the hook for the next one.
	r.later[t.HookID] = began.Add(max(r.Interval-r.tick()/2, res.Wait))
	r.mu.Unlock()
}

// failed schedules the next try of a hook that failed, with a doubling wait, or
// the wait the service asked for, and returns it.
func (r *Runner) failed(hook int64, err error) time.Duration {
	return r.failedIn(r.later, r.fails, hook, err)
}

func (r *Runner) failedIn(later map[int64]time.Time, fails map[int64]int, id int64, err error) time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	fails[id]++
	wait := backoff(r.Interval, fails[id])
	var retry *RetryLater
	if errors.As(err, &retry) && retry.After > 0 {
		wait = retry.After
	}
	later[id] = time.Now().Add(wait)
	return wait
}

func (r *Runner) later1(hook int64, d time.Duration) {
	r.mu.Lock()
	r.later[hook] = time.Now().Add(d)
	r.mu.Unlock()
}

// backoff is the wait after the nth consecutive failure: the interval, doubled
// each time, up to fifteen minutes.
func backoff(interval time.Duration, failures int) time.Duration {
	d := interval
	for i := 1; i < failures && d < maxBackoff; i++ {
		d *= 2
	}
	return min(d, maxBackoff)
}

func (r *Runner) source(service, action string) (Source, bool) {
	name := service + "." + action
	if src, ok := r.Sources[name]; ok {
		return src, true
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.warn[name] {
		r.warn[name] = true
		r.Log.Warn("no source polls this trigger; its workflows are skipped", "trigger", name)
	}
	return nil, false
}

func settings(raw []byte) (map[string]string, error) {
	m := map[string]string{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return m, nil
}
