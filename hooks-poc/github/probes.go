package main

// PROTOTYPE, throwaway. The probes against real GitHub, on Holo-Org/playground.

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

type Env struct {
	GH       *GitHub
	Store    *Store
	Repo     string
	Reviewer string
	PRs      []int
	DB       string
	Out      *strings.Builder
}

func (e *Env) printf(f string, a ...any) { fmt.Fprintf(e.Out, f, a...) }

func (e *Env) path(pr int) string {
	return fmt.Sprintf("/repos/%s/pulls/%d/requested_reviewers", e.Repo, pr)
}

// request asks the reviewer to review pr, and returns when GitHub answered.
func (e *Env) request(ctx context.Context, pr int) time.Time {
	_, _, _, err := e.GH.Do(ctx, "POST", e.path(pr), map[string]any{"reviewers": []string{e.Reviewer}}, "")
	if err != nil {
		log.Printf("request #%d: %v", pr, err)
	}
	return time.Now()
}

func (e *Env) unrequest(ctx context.Context, pr int) {
	_, _, _, err := e.GH.Do(ctx, "DELETE", e.path(pr), map[string]any{"reviewers": []string{e.Reviewer}}, "")
	if err != nil {
		log.Printf("unrequest #%d: %v", pr, err)
	}
}

// rerequest removes then requests the review again: a new occurrence.
func (e *Env) rerequest(ctx context.Context, pr int) time.Time {
	e.unrequest(ctx, pr)
	return e.request(ctx, pr)
}

func (e *Env) newestID(ctx context.Context) int64 {
	_, _, evs, err := e.GH.Page(ctx, e.Repo, 1, 1, "")
	if err != nil {
		log.Fatalf("newest event: %v", err)
	}
	if len(evs) == 0 {
		return 0
	}
	return evs[0].ID
}

// truth lists the review_requested events with an id above after: what a hook
// started at after should process, each exactly once.
func (e *Env) truth(ctx context.Context, after int64) []IssueEvent {
	var out []IssueEvent
	for page := 1; page <= 20; page++ {
		_, _, evs, err := e.GH.Page(ctx, e.Repo, page, 100, "")
		if err != nil {
			log.Fatalf("truth: %v", err)
		}
		stop := len(evs) < 100
		for _, ev := range evs {
			if ev.ID <= after {
				stop = true
				continue
			}
			if ev.Event == "review_requested" {
				out = append(out, ev)
			}
		}
		if stop {
			break
		}
	}
	return out
}

// settle waits until the review_requested events above after reach want, or
// the timeout passes, and returns how long that took.
func (e *Env) settle(ctx context.Context, after int64, want int, timeout time.Duration) ([]IssueEvent, time.Duration) {
	t0 := time.Now()
	for {
		got := e.truth(ctx, after)
		if len(got) >= want || time.Since(t0) > timeout {
			return got, time.Since(t0)
		}
		time.Sleep(2 * time.Second)
	}
}

// extra counts executions of occurrences outside truth: review requests from
// before the hook existed.
type tally struct{ once, missed, doubled, extra int }

func compare(truth []IssueEvent, execs map[string]int) (t tally, missed []string) {
	in := map[string]bool{}
	for _, ev := range truth {
		in[fmt.Sprint(ev.ID)] = true
	}
	for k, n := range execs {
		if !in[k] {
			t.extra += n
		}
	}
	for _, ev := range truth {
		k := fmt.Sprint(ev.ID)
		switch n := execs[k]; {
		case n == 0:
			t.missed++
			missed = append(missed, describe(ev))
		case n == 1:
			t.once++
		default:
			t.doubled++
		}
	}
	return
}

// ---------------------------------------------------------------------------
// 1. Which endpoint, and what a re-request looks like

func (e *Env) probeShape(ctx context.Context) {
	e.printf("## 1. The review request in the issue events\n\n")
	for _, pr := range e.PRs {
		e.unrequest(ctx, pr) // start from no pending request
	}
	time.Sleep(3 * time.Second)
	start := e.newestID(ctx)
	sent := e.request(ctx, e.PRs[0])
	got, waited := e.settle(ctx, start, 1, 3*time.Minute)
	if len(got) == 0 {
		e.printf("No review_requested event appeared within %s.\n\n", waited.Round(time.Second))
		return
	}
	ev := got[0]
	e.printf("A request on pull request #%d appeared as event `%d` after %s (created_at %s, request answered %s).\n\n",
		ev.Issue.Number, ev.ID, waited.Round(time.Second), ev.CreatedAt.Format(time.RFC3339), sent.UTC().Format(time.RFC3339))
	who, by := "none", "none"
	if ev.Reviewer != nil {
		who = ev.Reviewer.Login
	}
	if ev.Requester != nil {
		by = ev.Requester.Login
	}
	e.printf("| Field | Value |\n| --- | --- |\n| `event` | `%s` |\n| `requested_reviewer.login` | `%s` |\n| `review_requester.login` | `%s` |\n| `issue.number` | %d |\n| `issue.pull_request` present | %v |\n\n",
		ev.Event, who, by, ev.Issue.Number, ev.Issue.PullRequest != nil)

	e.request(ctx, e.PRs[0]) // again, while it is still pending
	time.Sleep(30 * time.Second)
	n1 := len(e.truth(ctx, start))
	e.rerequest(ctx, e.PRs[0]) // removed, then requested again
	got, _ = e.settle(ctx, start, n1+1, 2*time.Minute)
	e.printf("- Requesting the same reviewer again while the request is pending: %d review_requested event(s) in all, so %s.\n",
		n1, map[bool]string{true: "no new occurrence", false: "a new event"}[n1 == 1])
	e.printf("- Removing the request, then requesting again: %d event(s) in all, so %s.\n\n",
		len(got), map[bool]string{true: "a new occurrence with its own id", false: "no new event"}[len(got) == n1+1])
}

// ---------------------------------------------------------------------------
// 2. Late visibility: does an event appear after a newer one was already read?

func (e *Env) probeVisibility(ctx context.Context) {
	e.printf("## 2. Visibility lag, order, and a cursor without overlap\n\n")
	start := e.newestID(ctx)
	strict := &ReviewRequested{GH: e.GH, Repo: e.Repo, Strict: true, MaxPages: 10}
	overlap := &ReviewRequested{GH: e.GH, Repo: e.Repo, Overlap: 2 * time.Minute, MaxPages: 10}
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	hooks := map[string]Action{"vis-strict": strict, "vis-overlap": overlap}
	for id, a := range hooks {
		if _, err := PollOnce(ctx, e.Store, id, a); err != nil { // sets the start cursor
			log.Fatal(err)
		}
		wg.Add(1)
		go func(id string, a Action) {
			defer wg.Done()
			for ctx.Err() == nil {
				if _, err := PollOnce(ctx, e.Store, id, a); err != nil && ctx.Err() == nil {
					log.Printf("%s: %v", id, err)
				}
				sleep(ctx, 2*time.Second)
			}
		}(id, a)
	}

	// The observer reads the first page every second and notes when each event
	// first appears, to catch an event that shows up after a newer one.
	type seen struct {
		poll int
		at   time.Time
		ev   IssueEvent
	}
	first := map[int64]seen{}
	var mu sync.Mutex
	wg.Add(1)
	go func() {
		defer wg.Done()
		tag := ""
		for poll := 0; ctx.Err() == nil; poll++ {
			st, etag, evs, err := e.GH.Page(ctx, e.Repo, 1, 100, tag)
			if err == nil && st == 200 {
				tag = etag
				now := time.Now()
				mu.Lock()
				for _, ev := range evs {
					if _, ok := first[ev.ID]; !ok && ev.ID > start {
						first[ev.ID] = seen{poll, now, ev}
					}
				}
				mu.Unlock()
			}
			sleep(ctx, time.Second)
		}
	}()

	sentAt := map[int][]time.Time{}
	const bursts = 4
	for b := 0; b < bursts; b++ {
		var bw sync.WaitGroup
		var sm sync.Mutex
		for _, pr := range e.PRs[1:] {
			bw.Add(1)
			go func(pr int) {
				defer bw.Done()
				t := e.rerequest(ctx, pr)
				sm.Lock()
				sentAt[pr] = append(sentAt[pr], t)
				sm.Unlock()
			}(pr)
		}
		bw.Wait()
		time.Sleep(5 * time.Second)
	}
	want := bursts * len(e.PRs[1:])
	truth, waited := e.settle(context.Background(), start, want, 5*time.Minute)
	time.Sleep(20 * time.Second) // let both hooks take a last turn
	cancel()
	wg.Wait()

	// Late arrivals, in the observer's view.
	mu.Lock()
	var ids []int64
	for id := range first {
		ids = append(ids, id)
	}
	mu.Unlock()
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	late, inversions := 0, 0
	var lags []time.Duration
	for i, id := range ids {
		s := first[id]
		lags = append(lags, s.at.Sub(s.ev.CreatedAt))
		for _, newer := range ids[i+1:] {
			if first[newer].poll < s.poll {
				late++
				break
			}
		}
		for _, newer := range ids[i+1:] {
			if first[newer].ev.CreatedAt.Before(s.ev.CreatedAt) {
				inversions++
				break
			}
		}
	}
	sort.Slice(lags, func(i, j int) bool { return lags[i] < lags[j] })
	e.printf("%d bursts of %d concurrent re-requests: %d review_requested events expected, %d listed after %s.\n\n",
		bursts, len(e.PRs[1:]), want, len(truth), waited.Round(time.Second))
	if len(lags) > 0 {
		e.printf("- Lag from `created_at` to first appearing on the first page: median %s, max %s, over %d events (all kinds).\n",
			lags[len(lags)/2].Round(100*time.Millisecond), lags[len(lags)-1].Round(100*time.Millisecond), len(lags))
	}
	e.printf("- Events that appeared after an event with a higher id had already appeared: %d.\n", late)
	e.printf("- Events whose `created_at` is later than that of an event with a higher id: %d.\n\n", inversions)
	e.printf("| Hook | Exactly once | Missed | Twice or more | Started on requests from before the hook |\n| --- | ---: | ---: | ---: | ---: |\n")
	for _, id := range []string{"vis-strict", "vis-overlap"} {
		execs, _ := e.Store.Executions(context.Background(), id)
		t, missed := compare(truth, execs)
		e.printf("| %s | %d/%d | %d | %d | %d |\n", id, t.once, len(truth), t.missed, t.doubled, t.extra)
		for _, m := range missed {
			log.Printf("%s missed %s", id, m)
		}
	}
	e.printf("\n")
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// ---------------------------------------------------------------------------
// 3. Experiment C on GitHub: the hook is killed while occurrences happen

func (e *Env) spawnHook(id string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], "hook", id)
	cmd.Env = os.Environ()
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	return cmd
}

func (e *Env) probeRestart(ctx context.Context) {
	e.printf("## 3. Experiment C on GitHub\n\n")
	const id = "c-overlap"
	start := e.newestID(ctx)
	cmd := e.spawnHook(id)
	for { // wait for the hook's start cursor
		if _, ok, _ := e.Store.Cursor(ctx, id); ok {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	waitExec := func(n int, d time.Duration) int {
		t0 := time.Now()
		for {
			execs, _ := e.Store.Executions(ctx, id)
			if len(execs) >= n || time.Since(t0) > d {
				return len(execs)
			}
			time.Sleep(time.Second)
		}
	}
	p := e.PRs
	e.rerequest(ctx, p[0])
	e.rerequest(ctx, p[1])
	before := waitExec(2, 3*time.Minute)
	cmd.Process.Signal(syscall.SIGKILL)
	cmd.Wait()
	e.rerequest(ctx, p[2])
	e.rerequest(ctx, p[3])
	e.rerequest(ctx, p[2]) // the same review on the same pull request, again
	time.Sleep(10 * time.Second)
	cmd = e.spawnHook(id)
	e.rerequest(ctx, p[4])
	e.rerequest(ctx, p[5])
	truth, _ := e.settle(ctx, start, 7, 5*time.Minute)
	after := waitExec(len(truth), 3*time.Minute)
	time.Sleep(10 * time.Second)
	cmd.Process.Signal(syscall.SIGKILL)
	cmd.Wait()
	execs, _ := e.Store.Executions(ctx, id)
	t, missed := compare(truth, execs)
	e.printf("2 review requests before the hook is killed (SIGKILL), 3 while it is down (one of them a second request of the same review on #%d), 2 after it restarts.\n\n", p[2])
	e.printf("| Executions before the kill | Listed by GitHub | Exactly once | Missed | Twice or more | Started on requests from before the hook | Executions in all |\n| ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	e.printf("| %d | %d | %d | %d | %d | %d | %d |\n\n", before, len(truth), t.once, t.missed, t.doubled, t.extra, after)
	for _, m := range missed {
		log.Printf("c-overlap missed %s", m)
	}
}

// RunHook is the hook as its own process, for experiment C.
func RunHook(ctx context.Context, e *Env, id string) {
	a := &ReviewRequested{GH: e.GH, Repo: e.Repo, Overlap: 2 * time.Minute, MaxPages: 10}
	for {
		r, err := PollOnce(ctx, e.Store, id, a)
		if err != nil {
			log.Printf("hook %s: %v", id, err)
		} else if r.Read > 0 {
			log.Printf("hook %s: read %d, started %d", id, r.Read, r.Started)
		}
		time.Sleep(2 * time.Second)
	}
}

// ---------------------------------------------------------------------------
// 4. Quota: what an idle hook costs

func (e *Env) probeQuota(ctx context.Context, d, every time.Duration) {
	e.printf("## 4. What an idle hook costs\n\n")
	a := &ReviewRequested{GH: e.GH, Repo: e.Repo, Overlap: 2 * time.Minute, MaxPages: 10}
	const id = "quota"
	PollOnce(ctx, e.Store, id, a)
	PollOnce(ctx, e.Store, id, a) // the first poll after Start fetches; this one has the ETag
	used0 := e.GH.Used(ctx)
	e.GH.mu.Lock()
	s200, s304 := e.GH.Status[200], e.GH.Status[304]
	e.GH.mu.Unlock()
	polls := 0
	for t0 := time.Now(); time.Since(t0) < d; polls++ {
		PollOnce(ctx, e.Store, id, a)
		time.Sleep(every)
	}
	e.GH.mu.Lock()
	d200, d304 := e.GH.Status[200]-s200, e.GH.Status[304]-s304
	e.GH.mu.Unlock()
	used1 := e.GH.Used(ctx)
	e.printf("%d polls, one every %s, with nothing happening in the repository: %d answered 304 and %d answered 200. `X-RateLimit-Used` moved by %d (from %d to %d; `/rate_limit` itself is free, and other use of the same token counts too).\n\n",
		polls, every, d304, d200, used1-used0, used0, used1)
	if e.GH.PollInterval != "" {
		e.printf("GitHub sent `X-Poll-Interval: %s` on this endpoint.\n\n", e.GH.PollInterval)
	} else {
		e.printf("GitHub sent no `X-Poll-Interval` header on this endpoint.\n\n")
	}
}
