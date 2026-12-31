package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

	"area/server/hooks"
)

// ReviewRequestedID is the identifier of the Action in the catalogue.
const ReviewRequestedID = "github.review_requested"

const (
	// DefaultOverlap is how far before its cursor a poll reads again. GitHub was
	// never seen to show an event late, so the overlap is a safeguard whose use
	// the runner counts; it costs one occurrence-key lookup per event reread.
	DefaultOverlap = 2 * time.Minute
	// DefaultMaxPages bounds one poll. A repository with more than MaxPages*100
	// issue events between two polls loses the oldest of them.
	DefaultMaxPages = 10
)

// ReviewRequested is the Action "Review requested on a pull request", polled from
// the repository's issue events. One occurrence is one review_requested event,
// keyed by its id: requesting the same review again after removing it makes a new
// event, and requesting it while it is pending makes none.
type ReviewRequested struct {
	Client *Client
	// Repositories are the only ones a workflow may watch, as "owner/name", compared
	// without regard to case. The token reads whatever it was granted, so without this
	// list any account could read a private repository through it: an empty list
	// allows none.
	Repositories []string
	Overlap      time.Duration // DefaultOverlap when zero
	MaxPages     int           // DefaultMaxPages when zero
	Log          *slog.Logger  // slog.Default() when nil
}

var _ hooks.Source = (*ReviewRequested)(nil)

// cursor is the Action's own, opaque to the runner: the newest event read so far
// and the ETag of the first page. Its first value is also the hook's floor.
type cursor struct {
	ID   int64     `json:"id"`
	At   time.Time `json:"at"`
	ETag string    `json:"etag,omitempty"`
}

func (c cursor) String() string {
	b, _ := json.Marshal(c)
	return string(b)
}

func parse(s string) (cursor, error) {
	var c cursor
	if err := json.Unmarshal([]byte(s), &c); err != nil {
		return cursor{}, fmt.Errorf("github: the cursor %q is not one of this connector's: %w", s, err)
	}
	return c, nil
}

func (a *ReviewRequested) repository(h hooks.Hook) (string, error) {
	repo := h.Settings["repository"]
	return repo, watchable(a.Repositories, repo)
}

// watchable refuses a repository that is not "owner/name" or not on the list.
func watchable(repositories []string, repo string) error {
	if err := CheckRepository(repo); err != nil {
		return err
	}
	for _, allowed := range repositories {
		if strings.EqualFold(allowed, repo) {
			return nil
		}
	}
	return fmt.Errorf("github: this server does not read %s: it is not among the repositories it may watch", repo)
}

// Start returns the newest event of the repository, if any. It is the floor of
// the hook: nothing at or below it is ever read, so a new hook sees only what
// happens from now on.
func (a *ReviewRequested) Start(ctx context.Context, h hooks.Hook) (string, error) {
	repo, err := a.repository(h)
	if err != nil {
		return "", err
	}
	p, err := a.Client.events(ctx, repo, 1, 1, "")
	if err != nil {
		return "", err
	}
	var c cursor
	if len(p.Events) > 0 {
		c.ID, c.At = p.Events[0].ID, p.Events[0].CreatedAt
	}
	return c.String(), nil
}

func (a *ReviewRequested) Poll(ctx context.Context, h hooks.Hook, c hooks.Cursor) (hooks.Result, error) {
	repo, err := a.repository(h)
	if err != nil {
		return hooks.Result{}, err
	}
	cur, err := parse(c.Value)
	if err != nil {
		return hooks.Result{}, err
	}
	floor, err := parse(c.Floor)
	if err != nil {
		return hooks.Result{}, err
	}
	overlap, maxPages := a.Overlap, a.MaxPages
	if overlap <= 0 {
		overlap = DefaultOverlap
	}
	if maxPages <= 0 {
		maxPages = DefaultMaxPages
	}
	horizon := hooks.ReadFrom(cur.At, floor.At, overlap)

	// A page larger than the connector reads is asked again in smaller pages. The
	// number of events one poll may read stays the same.
	var got batch
	for size := perPage; ; size /= 2 {
		got, err = a.read(ctx, repo, cur.ETag, floor, horizon, maxPages*perPage/size, size)
		if errors.Is(err, errTooLarge) && size/2 >= minPerPage {
			continue
		}
		break
	}
	if err != nil {
		return hooks.Result{}, err
	}
	if got.notModified {
		// Nothing changed since the last poll, which GitHub does not count.
		return hooks.Result{Wait: got.wait}, nil
	}
	if got.exhausted {
		a.log().Warn("more events than one poll reads, so the oldest are lost",
			"repository", repo, "hook", h.ID, "limit", maxPages*perPage)
	}
	read, etag, wait := got.events, got.etag, got.wait

	var found []event
	next := cur
	for _, e := range read {
		next.ID, next.At = max(next.ID, e.ID), laterOf(next.At, e.CreatedAt)
		if e.Event != "review_requested" || e.Issue.PullRequest == nil {
			continue
		}
		if e.ID <= floor.ID || e.ID <= cur.ID && e.CreatedAt.Before(horizon) {
			continue
		}
		found = append(found, e)
	}
	sort.Slice(found, func(i, j int) bool {
		if !found[i].CreatedAt.Equal(found[j].CreatedAt) {
			return found[i].CreatedAt.Before(found[j].CreatedAt)
		}
		return found[i].ID < found[j].ID
	})

	// Each occurrence moves the cursor no further than itself, so a crash in the
	// middle of a batch resumes after the last one ingested. The ETag is kept
	// only with the final cursor, once the whole batch is in.
	res := hooks.Result{Wait: wait}
	step := cursor{ID: cur.ID, At: cur.At}
	for _, e := range found {
		step.ID, step.At = max(step.ID, e.ID), laterOf(step.At, e.CreatedAt)
		res.Occurrences = append(res.Occurrences, hooks.Occurrence{
			Key:         strconv.FormatInt(e.ID, 10),
			Values:      values(e),
			Cursor:      step.String(),
			OverlapOnly: e.ID <= cur.ID,
		})
	}
	next.ETag = etag
	res.Cursor = next.String()
	return res, nil
}

// values are the keys the Action publishes. A null is not published: the key is
// left out, as the catalogue declares for "requested_reviewer", which a request
// for a team's review does not have.
func values(e event) map[string]string {
	v := map[string]string{
		"pr_title": e.Issue.Title,
		"pr_url":   e.Issue.PullRequest.HTMLURL,
	}
	if v["pr_url"] == "" {
		v["pr_url"] = e.Issue.HTMLURL
	}
	if e.Reviewer != nil && e.Reviewer.Login != "" {
		v["requested_reviewer"] = e.Reviewer.Login
	}
	return v
}

func laterOf(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

func (a *ReviewRequested) log() *slog.Logger {
	if a.Log != nil {
		return a.Log
	}
	return slog.Default()
}

// batch is what one poll read of the repository's events, newest first.
type batch struct {
	events      []event
	etag        string // of the first page
	wait        time.Duration
	notModified bool
	// exhausted is set when the pages ran out before the floor or the horizon was
	// reached: older events than the ones read may exist.
	exhausted bool
}

// read asks for pages of size events until one reaches the floor or the horizon, or
// pages are used up.
func (a *ReviewRequested) read(ctx context.Context, repo, etag string, floor cursor, horizon time.Time, pages, size int) (batch, error) {
	var b batch
	for n := 1; n <= pages; n++ {
		sent := ""
		if n == 1 {
			sent = etag
		}
		p, err := a.Client.events(ctx, repo, n, size, sent)
		if err != nil {
			return batch{}, err
		}
		b.wait = max(b.wait, p.PollInterval)
		if p.NotModified {
			b.notModified = true
			return b, nil
		}
		if n == 1 {
			b.etag = p.ETag
		}
		b.events = append(b.events, p.Events...)
		// The page is newest first, so one event at or below the floor, or older
		// than the horizon, means the pages after it hold nothing to read.
		done := len(p.Events) < size
		for _, e := range p.Events {
			if e.ID <= floor.ID || e.CreatedAt.Before(horizon) {
				done = true
			}
		}
		if done {
			return b, nil
		}
	}
	b.exhausted = true
	return b, nil
}
