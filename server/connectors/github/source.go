package github

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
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
	Client   *Client
	Overlap  time.Duration // DefaultOverlap when zero
	MaxPages int           // DefaultMaxPages when zero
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

func repository(h hooks.Hook) (string, error) {
	repo := h.Settings["repository"]
	return repo, CheckRepository(repo)
}

// Start returns the newest event of the repository, if any. It is the floor of
// the hook: nothing at or below it is ever read, so a new hook sees only what
// happens from now on.
func (a *ReviewRequested) Start(ctx context.Context, h hooks.Hook) (string, error) {
	repo, err := repository(h)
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
	repo, err := repository(h)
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

	var read []event
	var etag string
	var wait time.Duration
	for n := 1; n <= maxPages; n++ {
		sent := ""
		if n == 1 {
			sent = cur.ETag
		}
		p, err := a.Client.events(ctx, repo, n, perPage, sent)
		if err != nil {
			return hooks.Result{}, err
		}
		wait = max(wait, p.PollInterval)
		if p.NotModified {
			// Nothing changed since the last poll, which GitHub does not count.
			return hooks.Result{Wait: wait}, nil
		}
		if n == 1 {
			etag = p.ETag
		}
		read = append(read, p.Events...)
		// The page is newest first, so one event at or below the floor, or older
		// than the horizon, means the pages after it hold nothing to read.
		done := len(p.Events) < perPage
		for _, e := range p.Events {
			if e.ID <= floor.ID || e.CreatedAt.Before(horizon) {
				done = true
			}
		}
		if done {
			break
		}
	}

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
	step := cursor{ID: cur.ID, At: cur.At, ETag: cur.ETag}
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
