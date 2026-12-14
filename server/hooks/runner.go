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
	Log      *slog.Logger  // slog.Default() when nil

	store *Store
	mu    sync.Mutex
	later map[int64]time.Time // hook id -> not before
	fails map[int64]int       // hook id -> consecutive failures
	warn  map[string]bool     // a missing source is reported once
}

func (r *Runner) init() {
	if r.store == nil {
		r.store = NewStore(r.Pool)
		r.later = map[int64]time.Time{}
		r.fails = map[int64]int{}
		r.warn = map[string]bool{}
	}
	if r.Interval <= 0 {
		r.Interval = DefaultInterval
	}
	if r.Log == nil {
		r.Log = slog.Default()
	}
}

// Run takes the lock and runs Tick every interval until ctx ends. It returns
// ErrAlreadyRunning without polling anything when another runner holds the lock.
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
			conn.Hijack().Close(context.Background())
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

	t := time.NewTicker(r.tick())
	defer t.Stop()
	for {
		r.Tick(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// tick is how often Run looks for hooks that are due. A hook is polled only when
// its own time has come, so this only bounds how late that can be.
func (r *Runner) tick() time.Duration { return max(r.Interval/4, time.Second) }

// Tick is one turn: it creates the hook of every enabled workflow that lacks one,
// then polls each hook that is due.
func (r *Runner) Tick(ctx context.Context) {
	r.init()
	r.createHooks(ctx)

	targets, err := r.store.q.ListPollTargets(ctx)
	if err != nil {
		r.Log.Error("list the hooks", "err", err)
		return
	}
	now := time.Now()
	sem := make(chan struct{}, concurrently)
	var wg sync.WaitGroup
	for _, t := range targets {
		if !r.due(t.HookID, now) {
			continue
		}
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() { <-sem; wg.Done() }()
			r.pollOne(ctx, t)
		}()
	}
	wg.Wait()
}

func (r *Runner) due(hook int64, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return !now.Before(r.later[hook])
}

// createHooks gives each enabled workflow without one its hook. The Source's
// Start runs outside any transaction; its cursor becomes the hook's floor too.
func (r *Runner) createHooks(ctx context.Context) {
	rows, err := r.store.q.ListWorkflowsWithoutHook(ctx)
	if err != nil {
		r.Log.Error("list the workflows without a hook", "err", err)
		return
	}
	for _, w := range rows {
		h := Hook{WorkflowID: w.WorkflowID, Owner: w.OwnerID}
		src, ok := r.source(w.Service.String, w.Action.String)
		if !ok {
			continue
		}
		if h.Settings, err = settings(w.Settings); err != nil {
			r.Log.Error("read the trigger's settings", "workflow", w.WorkflowID, "err", err)
			continue
		}
		cur, err := src.Start(ctx, h)
		if err != nil || cur == "" {
			r.Log.Error("start a hook", "workflow", w.WorkflowID, "err", errors.Join(err, emptyIf(cur == "", "no cursor")))
			continue
		}
		// Written at once: a restart before the first occurrence would otherwise
		// compute "now" again and skip what happened in between.
		if _, err := r.store.q.CreateHook(ctx, store.CreateHookParams{WorkflowID: w.WorkflowID, Cursor: cur}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			r.Log.Error("create a hook", "workflow", w.WorkflowID, "err", err)
		}
	}
}

func (r *Runner) pollOne(ctx context.Context, t store.ListPollTargetsRow) {
	src, ok := r.source(t.Service.String, t.Action.String)
	if !ok {
		r.later1(t.HookID, maxBackoff)
		return
	}
	h := Hook{ID: t.HookID, WorkflowID: t.WorkflowID, Owner: t.OwnerID}
	var err error
	if h.Settings, err = settings(t.Settings); err != nil {
		r.Log.Error("read the trigger's settings", "workflow", t.WorkflowID, "err", err)
		r.later1(t.HookID, maxBackoff)
		return
	}

	pctx, cancel := context.WithTimeout(ctx, pollTimeout)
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
	r.later[t.HookID] = time.Now().Add(max(r.Interval, res.Wait))
	r.mu.Unlock()
}

// failed schedules the next try of a hook that failed, with a doubling wait, or
// the wait the service asked for, and returns it.
func (r *Runner) failed(hook int64, err error) time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fails[hook]++
	wait := backoff(r.Interval, r.fails[hook])
	var later *RetryLater
	if errors.As(err, &later) && later.After > 0 {
		wait = later.After
	}
	r.later[hook] = time.Now().Add(wait)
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

func emptyIf(cond bool, msg string) error {
	if cond {
		return errors.New(msg)
	}
	return nil
}
