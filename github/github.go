package main

// PROTOTYPE, throwaway. A bare GitHub REST client and the "review requested"
// Action, polled from the repository's issue events.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"
)

type GitHub struct {
	Token string
	c     http.Client

	mu           sync.Mutex
	Status       map[int]int // responses per status code
	LastUsed     int         // X-RateLimit-Used of the last response
	PollInterval string      // X-Poll-Interval, if GitHub ever sends one here
}

func NewGitHub(token string) *GitHub {
	return &GitHub{Token: token, c: http.Client{Timeout: 20 * time.Second}, Status: map[int]int{}}
}

// Do sends one request and returns the status, the ETag and the body.
func (g *GitHub) Do(ctx context.Context, method, path string, body any, etag string) (int, string, []byte, error) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, "https://api.github.com"+path, rd)
	if err != nil {
		return 0, "", nil, err
	}
	req.Header.Set("Authorization", "Bearer "+g.Token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	res, err := g.c.Do(req)
	if err != nil {
		return 0, "", nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	g.mu.Lock()
	g.Status[res.StatusCode]++
	if u, e := strconv.Atoi(res.Header.Get("X-RateLimit-Used")); e == nil {
		g.LastUsed = u
	}
	if p := res.Header.Get("X-Poll-Interval"); p != "" {
		g.PollInterval = p
	}
	g.mu.Unlock()
	if res.StatusCode >= 400 {
		return res.StatusCode, "", b, fmt.Errorf("%s %s: %d %s", method, path, res.StatusCode, b)
	}
	return res.StatusCode, res.Header.Get("ETag"), b, err
}

func (g *GitHub) Used(ctx context.Context) int {
	_, _, b, err := g.Do(ctx, "GET", "/rate_limit", nil, "")
	if err != nil {
		return -1
	}
	var r struct {
		Resources struct{ Core struct{ Used int } }
	}
	json.Unmarshal(b, &r)
	return r.Resources.Core.Used
}

// IssueEvent is the part of GET /repos/{o}/{r}/issues/events the Action reads.
type IssueEvent struct {
	ID        int64     `json:"id"`
	Event     string    `json:"event"`
	CreatedAt time.Time `json:"created_at"`
	Reviewer  *struct {
		Login string `json:"login"`
	} `json:"requested_reviewer"`
	Team *struct {
		Slug string `json:"slug"`
	} `json:"requested_team"`
	Requester *struct {
		Login string `json:"login"`
	} `json:"review_requester"`
	Issue struct {
		Number      int `json:"number"`
		PullRequest *struct {
			HTMLURL string `json:"html_url"`
		} `json:"pull_request"`
	} `json:"issue"`
}

// Page reads one page of the repository's issue events, newest first.
func (g *GitHub) Page(ctx context.Context, repo string, page, per int, etag string) (int, string, []IssueEvent, error) {
	st, tag, b, err := g.Do(ctx, "GET",
		fmt.Sprintf("/repos/%s/issues/events?per_page=%d&page=%d", repo, per, page), nil, etag)
	if err != nil || st == http.StatusNotModified {
		return st, tag, nil, err
	}
	var evs []IssueEvent
	err = json.Unmarshal(b, &evs)
	return st, tag, evs, err
}

// ghCursor is the Action's own cursor, opaque to the runner: the newest event
// read so far, the ETag of the first page, and the floor, the newest event when
// the hook was created. The overlap never reads below the floor: without it, a
// new hook rereads the minutes before its creation and starts workflows on them,
// since its occurrence keys are still empty.
type ghCursor struct {
	ID    int64     `json:"id"`
	At    time.Time `json:"at"`
	Floor int64     `json:"floor"`
	ETag  string    `json:"etag,omitempty"`
}

func (c ghCursor) String() string { b, _ := json.Marshal(c); return string(b) }

// ReviewRequested is the MVP's Action: a review requested on a pull request.
// Its occurrence is one review_requested issue event, keyed by the event's id:
// requesting the same review again makes a new event, so a new occurrence.
//
// Strict reads only events with an id above the cursor's, which is what the
// simulated service of the Python prototype allowed. Otherwise it also rereads
// the Overlap before the cursor's time and lets the occurrence key absorb what
// it has already seen.
type ReviewRequested struct {
	GH       *GitHub
	Repo     string
	Strict   bool
	Overlap  time.Duration
	MaxPages int
}

func (a *ReviewRequested) Start(ctx context.Context) (string, error) {
	_, _, evs, err := a.GH.Page(ctx, a.Repo, 1, 1, "")
	if err != nil {
		return "", err
	}
	c := ghCursor{}
	if len(evs) > 0 {
		c.ID, c.At, c.Floor = evs[0].ID, evs[0].CreatedAt, evs[0].ID
	}
	return c.String(), nil
}

func (a *ReviewRequested) Poll(ctx context.Context, raw string) ([]Step, string, error) {
	var cur ghCursor
	if err := json.Unmarshal([]byte(raw), &cur); err != nil {
		return nil, raw, err
	}
	horizon := cur.At.Add(-a.Overlap)
	var read []IssueEvent
	var newTag string
	for page := 1; page <= a.MaxPages; page++ {
		tag := ""
		if page == 1 {
			tag = cur.ETag
		}
		st, etag, evs, err := a.GH.Page(ctx, a.Repo, page, 100, tag)
		if err != nil {
			return nil, raw, err
		}
		if st == http.StatusNotModified {
			return nil, raw, nil // nothing changed, and the quota is untouched
		}
		if page == 1 {
			newTag = etag
		}
		read = append(read, evs...)
		done := len(evs) < 100
		for _, e := range evs {
			if a.Strict && e.ID <= cur.ID || !a.Strict && e.CreatedAt.Before(horizon) {
				done = true
			}
		}
		if done {
			break
		}
	}
	next := cur
	next.ETag = newTag
	var occ []IssueEvent
	for _, e := range read {
		if e.ID > next.ID {
			next.ID = e.ID
		}
		if e.CreatedAt.After(next.At) {
			next.At = e.CreatedAt
		}
		if e.Event != "review_requested" {
			continue
		}
		if e.ID <= cur.Floor || a.Strict && e.ID <= cur.ID || !a.Strict && e.ID <= cur.ID && e.CreatedAt.Before(horizon) {
			continue
		}
		occ = append(occ, e)
	}
	sort.Slice(occ, func(i, j int) bool {
		if !occ[i].CreatedAt.Equal(occ[j].CreatedAt) {
			return occ[i].CreatedAt.Before(occ[j].CreatedAt)
		}
		return occ[i].ID < occ[j].ID
	})
	// Each step moves the cursor no further than its own occurrence, so a crash
	// in the middle of the batch resumes from the last one ingested. The ETag is
	// only kept with the final cursor, once the whole batch is in.
	steps := make([]Step, 0, len(occ))
	run := ghCursor{ID: cur.ID, At: cur.At, Floor: cur.Floor, ETag: cur.ETag}
	for _, e := range occ {
		if e.ID > run.ID {
			run.ID = e.ID
		}
		if e.CreatedAt.After(run.At) {
			run.At = e.CreatedAt
		}
		steps = append(steps, Step{Occurrence: Occurrence{
			Key:    strconv.FormatInt(e.ID, 10),
			At:     e.CreatedAt,
			Detail: describe(e),
		}, Cursor: run.String()})
	}
	return steps, next.String(), nil
}

func describe(e IssueEvent) string {
	who := "?"
	if e.Reviewer != nil {
		who = e.Reviewer.Login
	} else if e.Team != nil {
		who = "team:" + e.Team.Slug
	}
	return fmt.Sprintf("#%d reviewer=%s at=%s", e.Issue.Number, who, e.CreatedAt.Format(time.RFC3339))
}
