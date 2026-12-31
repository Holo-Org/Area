package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"area/server/catalogue"
	"area/server/connectors"
	"area/server/hooks"
)

// repos is what the connector may watch in the tests: the repository of hook().
var repos = []string{"o/r"}

// fakeGitHub serves the issue events of one repository, newest first, as GitHub
// does: pages, an ETag of the first page and 304 when it still matches.
type fakeGitHub struct {
	t      *testing.T
	mu     sync.Mutex
	events []map[string]any // newest first
	// status, when set, answers every request with it, plus these headers.
	status  int
	headers map[string]string
	poll    string // X-Poll-Interval
	// what the server saw
	requests []string
	auths    []string
	srv      *httptest.Server
}

func newFake(t *testing.T, events ...map[string]any) *fakeGitHub {
	f := &fakeGitHub{t: t, events: events}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeGitHub) client() *Client {
	c := NewClient("secret-token")
	c.BaseURL = f.srv.URL
	return c
}

func (f *fakeGitHub) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, r.URL.Path+"?"+r.URL.RawQuery+" inm="+r.Header.Get("If-None-Match"))
	f.auths = append(f.auths, r.Header.Get("Authorization"))
	if f.poll != "" {
		w.Header().Set("X-Poll-Interval", f.poll)
	}
	if f.status != 0 {
		for k, v := range f.headers {
			w.Header().Set(k, v)
		}
		w.WriteHeader(f.status)
		_, _ = fmt.Fprint(w, `{"message":"no"}`)
		return
	}
	n, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	if n < 1 || size < 1 {
		f.t.Errorf("page %d, per_page %d: the connector must always ask for both", n, size)
	}
	if n == 1 {
		// GitHub's ETag changes whenever the page does: here, with its ids.
		etag := `"p`
		for _, e := range f.events[:min(size, len(f.events))] {
			etag += "-" + strconv.FormatInt(int64(e["id"].(float64)), 10)
		}
		etag += `"`
		w.Header().Set("ETag", etag)
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}
	lo := min((n-1)*size, len(f.events))
	hi := min(lo+size, len(f.events))
	_ = json.NewEncoder(w).Encode(f.events[lo:hi])
}

func (f *fakeGitHub) add(e map[string]any) { // a new, newest event
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append([]map[string]any{e}, f.events...)
}

func (f *fakeGitHub) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.requests)
}

// fixture is what GitHub answered on Holo-Org/playground, cut down to the
// fields the connector reads, newest first. Its ids are real.
func fixture(t *testing.T) []map[string]any {
	t.Helper()
	b, err := os.ReadFile("testdata/events.json")
	if err != nil {
		t.Fatal(err)
	}
	var evs []map[string]any
	if err := json.Unmarshal(b, &evs); err != nil {
		t.Fatal(err)
	}
	return evs
}

var t0 = time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)

// ev builds an event of kind, on a pull request unless pr is false.
func ev(id int64, at time.Time, kind string, reviewer any, pr bool) map[string]any {
	issue := map[string]any{"number": 7, "title": "Fix the login", "html_url": "https://github.com/o/r/issues/7"}
	if pr {
		issue["pull_request"] = map[string]any{"html_url": "https://github.com/o/r/pull/7"}
		issue["html_url"] = "https://github.com/o/r/pull/7"
	} else {
		issue["pull_request"] = nil
	}
	e := map[string]any{"id": float64(id), "event": kind, "created_at": at.Format(time.RFC3339), "issue": issue, "requested_reviewer": nil}
	if reviewer != nil {
		e["requested_reviewer"] = map[string]any{"login": reviewer}
	}
	return e
}

func hook() hooks.Hook {
	return hooks.Hook{ID: 1, WorkflowID: 1, Owner: 1, Settings: map[string]string{"repository": "o/r"}}
}

// start creates the hook and returns its cursor, as the runner stores it twice.
func start(t *testing.T, a *ReviewRequested) hooks.Cursor {
	t.Helper()
	v, err := a.Start(context.Background(), hook())
	if err != nil {
		t.Fatal(err)
	}
	return hooks.Cursor{Value: v, Floor: v}
}

// poll runs one poll and moves the cursor as the runner would on success.
func poll(t *testing.T, a *ReviewRequested, c *hooks.Cursor) hooks.Result {
	t.Helper()
	r, err := a.Poll(context.Background(), hook(), *c)
	if err != nil {
		t.Fatal(err)
	}
	if r.Cursor != "" {
		c.Value = r.Cursor
	}
	return r
}

func keys(r hooks.Result) []string {
	var k []string
	for _, o := range r.Occurrences {
		k = append(k, o.Key)
	}
	return k
}

func TestAReviewRequestIsOneOccurrenceKeyedByItsEventId(t *testing.T) {
	f := newFake(t, fixture(t)...)
	a := &ReviewRequested{Repositories: repos, Client: f.client()}
	c := start(t, a)
	// The fixture is all before the hook: nothing of it is an occurrence.
	if r := poll(t, a, &c); len(r.Occurrences) != 0 {
		t.Fatalf("a new hook saw %v, which happened before it existed", keys(r))
	}

	f.add(ev(38911554800, t0, "review_requested", "ada", true))
	r := poll(t, a, &c)
	if got := keys(r); len(got) != 1 || got[0] != "38911554800" {
		t.Fatalf("occurrences = %v, want the event id 38911554800", got)
	}
	o := r.Occurrences[0]
	want := map[string]string{
		"requested_reviewer": "ada",
		"pr_title":           "Fix the login",
		"pr_url":             "https://github.com/o/r/pull/7",
	}
	for k, v := range want {
		if o.Values[k] != v {
			t.Errorf("%s = %q, want %q", k, o.Values[k], v)
		}
	}
	if o.OverlapOnly {
		t.Error("a new event was reported as caught only by the overlap")
	}
	if again := poll(t, a, &c); len(again.Occurrences) != 0 {
		t.Fatalf("the same event came back as %v", keys(again))
	}
}

func TestOnlyReviewRequestsOnPullRequestsAreOccurrences(t *testing.T) {
	f := newFake(t, ev(10, t0.Add(-time.Hour), "labeled", nil, true))
	a := &ReviewRequested{Repositories: repos, Client: f.client()}
	c := start(t, a)
	f.add(ev(11, t0, "review_request_removed", "ada", true))
	f.add(ev(12, t0.Add(time.Second), "closed", nil, true))
	f.add(ev(13, t0.Add(2*time.Second), "review_requested", "ada", false)) // an issue, not a pull request
	f.add(ev(14, t0.Add(3*time.Second), "review_requested", "ada", true))
	if got := keys(poll(t, a, &c)); len(got) != 1 || got[0] != "14" {
		t.Fatalf("occurrences = %v, want only 14", got)
	}
}

func TestANullReviewerIsNotPublished(t *testing.T) {
	f := newFake(t, ev(10, t0.Add(-time.Hour), "labeled", nil, true))
	a := &ReviewRequested{Repositories: repos, Client: f.client()}
	c := start(t, a)
	// A request for a team's review carries a requested_team and a null reviewer.
	team := ev(11, t0, "review_requested", nil, true)
	team["requested_team"] = map[string]any{"slug": "core"}
	f.add(team)
	r := poll(t, a, &c)
	if len(r.Occurrences) != 1 {
		t.Fatalf("occurrences = %v", keys(r))
	}
	v := r.Occurrences[0].Values
	if _, there := v["requested_reviewer"]; there {
		t.Errorf("requested_reviewer = %q, want it left out", v["requested_reviewer"])
	}
	if v["pr_title"] == "" || v["pr_url"] == "" {
		t.Errorf("the title and the link are always published, got %v", v)
	}
}

func TestANewHookSeesOnlyWhatHappensFromNow(t *testing.T) {
	// Every event of the fixture is a review request from before the hook.
	f := newFake(t, fixture(t)...)
	a := &ReviewRequested{Repositories: repos, Client: f.client(), Overlap: 24 * 365 * time.Hour} // an overlap reaching far back
	c := start(t, a)
	if r := poll(t, a, &c); len(r.Occurrences) != 0 {
		t.Fatalf("a new hook started on %v, which it never saw happen", keys(r))
	}
}

func TestTheOverlapCatchesALateEventOnceAndSaysSo(t *testing.T) {
	f := newFake(t, ev(10, t0.Add(-time.Hour), "labeled", nil, true))
	a := &ReviewRequested{Repositories: repos, Client: f.client(), Overlap: 2 * time.Minute}
	c := start(t, a)
	f.add(ev(20, t0, "review_requested", "ada", true))
	if got := keys(poll(t, a, &c)); len(got) != 1 {
		t.Fatalf("occurrences = %v", got)
	}
	// GitHub shows event 15 only now, though its id and time are older than 20's.
	late := ev(15, t0.Add(-time.Minute), "review_requested", "bob", true)
	f.mu.Lock()
	f.events = append([]map[string]any{f.events[0], late}, f.events[1:]...)
	f.mu.Unlock()
	r := poll(t, a, &c)
	if got := keys(r); len(got) != 2 {
		t.Fatalf("occurrences = %v, want the late event and the one the key will absorb", got)
	}
	var lateOcc *hooks.Occurrence
	for i, o := range r.Occurrences {
		if o.Key == "15" {
			lateOcc = &r.Occurrences[i]
		}
	}
	if lateOcc == nil || !lateOcc.OverlapOnly {
		t.Fatalf("the late event must be reported as caught only by the overlap: %+v", r.Occurrences)
	}
}

func TestAnEventOlderThanTheOverlapIsNotReadAgain(t *testing.T) {
	f := newFake(t, ev(10, t0.Add(-time.Hour), "labeled", nil, true))
	a := &ReviewRequested{Repositories: repos, Client: f.client(), Overlap: time.Minute}
	c := start(t, a)
	f.add(ev(20, t0, "review_requested", "ada", true))
	poll(t, a, &c)
	f.add(ev(30, t0.Add(10*time.Minute), "labeled", nil, true))
	// Event 20 is still within the overlap of this poll, and the key absorbs it.
	if got := keys(poll(t, a, &c)); len(got) != 1 || got[0] != "20" {
		t.Fatalf("occurrences = %v, want only 20, read again", got)
	}
	// The cursor has moved to event 30, ten minutes on: 20 is no longer read.
	f.add(ev(31, t0.Add(11*time.Minute), "labeled", nil, true))
	if r := poll(t, a, &c); len(r.Occurrences) != 0 {
		t.Fatalf("occurrences = %v, want none: event 20 is outside the overlap", keys(r))
	}
}

func TestAnUnchangedRepositoryIsAskedWithItsETagAndAnswers304(t *testing.T) {
	f := newFake(t, ev(10, t0.Add(-time.Hour), "labeled", nil, true))
	a := &ReviewRequested{Repositories: repos, Client: f.client()}
	c := start(t, a)
	f.add(ev(11, t0, "review_requested", "ada", true))
	poll(t, a, &c) // 200: remembers the ETag
	if !strings.Contains(c.Value, `"etag"`) {
		t.Fatalf("the cursor %s keeps no ETag", c.Value)
	}
	before := f.count()
	r := poll(t, a, &c)
	if len(r.Occurrences) != 0 || r.Cursor != "" {
		t.Fatalf("a 304 must change nothing: %+v", r)
	}
	if got := f.count() - before; got != 1 {
		t.Fatalf("a 304 costs %d requests, want 1", got)
	}
	if last := f.requests[len(f.requests)-1]; !strings.Contains(last, `inm="p-11-10"`) {
		t.Fatalf("the request %q did not send If-None-Match", last)
	}
}

func TestXPollIntervalIsPassedToTheRunner(t *testing.T) {
	f := newFake(t, ev(10, t0, "labeled", nil, true))
	f.poll = "90"
	a := &ReviewRequested{Repositories: repos, Client: f.client()}
	c := start(t, a)
	if r := poll(t, a, &c); r.Wait != 90*time.Second {
		t.Fatalf("Wait = %v, want 1m30s", r.Wait)
	}
	// And on a 304, which is where GitHub sends it most.
	f.add(ev(11, t0.Add(time.Second), "labeled", nil, true))
	poll(t, a, &c)
	if r := poll(t, a, &c); r.Wait != 90*time.Second {
		t.Fatalf("Wait on a 304 = %v, want 1m30s", r.Wait)
	}
}

func TestAServiceThatAsksToWaitMakesARetryLater(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	cases := []struct {
		name    string
		status  int
		headers map[string]string
		want    time.Duration // 0: a plain error
	}{
		{"429 with Retry-After", 429, map[string]string{"Retry-After": "120"}, 2 * time.Minute},
		{"secondary limit: 403 with Retry-After", 403, map[string]string{"Retry-After": "30"}, 30 * time.Second},
		{"primary limit: 403 with the quota used", 403, map[string]string{
			"X-RateLimit-Remaining": "0", "X-RateLimit-Reset": strconv.FormatInt(now.Add(10*time.Minute).Unix(), 10)}, 10 * time.Minute},
		{"429 with nothing said", 429, nil, defaultRetry},
		{"403 that is a permission", 403, nil, 0},
		{"500", 500, nil, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake(t)
			f.status, f.headers = tc.status, tc.headers
			cl := f.client()
			cl.Now = func() time.Time { return now }
			a := &ReviewRequested{Repositories: repos, Client: cl}
			_, err := a.Poll(context.Background(), hook(), hooks.Cursor{Value: cursor{}.String(), Floor: cursor{}.String()})
			var later *hooks.RetryLater
			switch {
			case err == nil:
				t.Fatal("no error")
			case tc.want == 0 && errors.As(err, &later):
				t.Fatalf("%v is a RetryLater, but waiting does not fix it", err)
			case tc.want != 0 && !errors.As(err, &later):
				t.Fatalf("%v is not a RetryLater", err)
			case tc.want != 0 && later.After != tc.want:
				t.Fatalf("After = %v, want %v", later.After, tc.want)
			}
		})
	}
}

func TestErrorsNameTheProblemAndNeverTheToken(t *testing.T) {
	for _, status := range []int{401, 404, 500} {
		f := newFake(t)
		f.status = status
		a := &ReviewRequested{Repositories: repos, Client: f.client()}
		_, err := a.Poll(context.Background(), hook(), hooks.Cursor{Value: cursor{}.String(), Floor: cursor{}.String()})
		if err == nil {
			t.Fatalf("%d: no error", status)
		}
		if strings.Contains(err.Error(), "secret-token") {
			t.Errorf("%d: the error holds the token: %v", status, err)
		}
	}
	f := newFake(t)
	f.status = 401
	_, err := (&ReviewRequested{Repositories: repos, Client: f.client()}).Poll(context.Background(), hook(), hooks.Cursor{Value: "{}", Floor: "{}"})
	if err == nil || !strings.Contains(err.Error(), "token") {
		t.Errorf("a 401 must say the token was refused, got %v", err)
	}
}

func TestTheTokenIsSentToGitHubAsABearer(t *testing.T) {
	f := newFake(t, ev(10, t0, "labeled", nil, true))
	a := &ReviewRequested{Repositories: repos, Client: f.client()}
	start(t, a)
	if len(f.auths) == 0 || f.auths[0] != "Bearer secret-token" {
		t.Fatalf("Authorization = %q", f.auths)
	}
}

func TestARepositoryThatIsNotOwnerSlashNameNeverReachesGitHub(t *testing.T) {
	f := newFake(t)
	a := &ReviewRequested{Repositories: repos, Client: f.client()}
	for _, repo := range []string{"", "o", "o/r/extra", "o/../x", "../r", "o/r?x=1", "o/r#f", "o /r", "http://evil/x", "/o/r", "o/.", "o/.."} {
		h := hook()
		h.Settings["repository"] = repo
		if _, err := a.Start(context.Background(), h); err == nil {
			t.Errorf("Start accepted %q", repo)
		}
		if _, err := a.Poll(context.Background(), h, hooks.Cursor{Value: "{}", Floor: "{}"}); err == nil {
			t.Errorf("Poll accepted %q", repo)
		}
	}
	if n := f.count(); n != 0 {
		t.Fatalf("%d requests went out for repositories that are not valid", n)
	}
	for _, repo := range []string{"Holo-Org/Area", "a.b/c_d-e", "o/.github"} {
		if err := CheckRepository(repo); err != nil {
			t.Errorf("%q refused: %v", repo, err)
		}
	}
}

func TestManyEventsAreReadAcrossPagesAndTheOldestOfThemAreNotLostWithinTheLimit(t *testing.T) {
	f := newFake(t, ev(1, t0.Add(-time.Hour), "labeled", nil, true))
	a := &ReviewRequested{Repositories: repos, Client: f.client()}
	c := start(t, a)
	const n = 250
	for i := 0; i < n; i++ {
		f.add(ev(int64(100+i), t0.Add(time.Duration(i)*time.Second), "review_requested", "ada", true))
	}
	r := poll(t, a, &c)
	if len(r.Occurrences) != n {
		t.Fatalf("read %d occurrences over 3 pages, want %d", len(r.Occurrences), n)
	}
	for i, o := range r.Occurrences {
		if want := strconv.Itoa(100 + i); o.Key != want {
			t.Fatalf("occurrence %d is %s, want %s: they must come oldest first", i, o.Key, want)
		}
	}
	if len(f.requests) != 4 { // start, then pages 1 to 3 (the third is short)
		t.Errorf("%d requests: %v", len(f.requests), f.requests)
	}
}

func TestEachOccurrenceMovesTheCursorNoFurtherThanItself(t *testing.T) {
	f := newFake(t, ev(1, t0.Add(-time.Hour), "labeled", nil, true))
	a := &ReviewRequested{Repositories: repos, Client: f.client()}
	c := start(t, a)
	// A first poll leaves an ETag in the cursor, as every later poll finds it.
	poll(t, a, &c)
	if before, _ := parse(c.Value); before.ETag == "" {
		t.Fatal("the cursor holds no ETag after a poll, so the check below would prove nothing")
	}
	f.add(ev(10, t0, "review_requested", "ada", true))
	f.add(ev(20, t0.Add(time.Second), "review_requested", "bob", true))
	r := poll(t, a, &c)
	if len(r.Occurrences) != 2 {
		t.Fatalf("occurrences = %v", keys(r))
	}
	first, err := parse(r.Occurrences[0].Cursor)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != 10 {
		t.Errorf("after the first occurrence the cursor is at %d, want 10: a crash before the second would skip it", first.ID)
	}
	if first.ETag != "" {
		t.Error("the ETag must only be kept with the final cursor, or a crash would hide the second occurrence")
	}
	last, _ := parse(r.Cursor)
	if last.ID != 20 || last.ETag == "" {
		t.Errorf("the final cursor %+v must reach 20 and keep the ETag", last)
	}
}

func TestTheCatalogueDeclarationIsValidAndMatchesWhatTheActionPublishes(t *testing.T) {
	reg, err := catalogue.New(Service([]string{"Holo-Org/playground"}))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := reg.Action(ReviewRequestedID)
	if !ok {
		t.Fatalf("%s is not in the catalogue", ReviewRequestedID)
	}
	for repo, want := range map[string]bool{"holo-org/Playground": true, "Holo-Org/Area": false, "https://github.com/Holo-Org/playground": false} {
		err := a.Check(context.Background(), 1, map[string]string{"repository": repo})
		var refusal *connectors.ParamError
		if got := err == nil; got != want || (err != nil && (!errors.As(err, &refusal) || refusal.Param != "repository")) {
			t.Errorf("Check(%q) = %v, want accepted %v with a ParamError on repository", repo, err, want)
		}
	}
	if len(a.Params) != 1 || a.Params[0].ID != "repository" || !a.Params[0].Required {
		t.Errorf("params = %+v, want one required repository", a.Params)
	}
	declared := map[string]catalogue.Presence{}
	for _, k := range a.Keys {
		declared[k.ID] = k.Presence
	}
	// What the Action publishes, for a user and for a team.
	user := values(event{Reviewer: &struct {
		Login string `json:"login"`
	}{Login: "ada"}, Issue: issueOf("t", "https://x/pull/1")})
	team := values(event{Issue: issueOf("t", "https://x/pull/1")})
	for k := range user {
		if _, ok := declared[k]; !ok {
			t.Errorf("the Action publishes %q, which the catalogue does not declare", k)
		}
	}
	for k, p := range declared {
		if _, ok := user[k]; !ok {
			t.Errorf("the catalogue declares %q, which the Action does not publish", k)
		}
		if _, ok := team[k]; !ok && p == catalogue.Always {
			t.Errorf("%q is declared always, but a request for a team's review does not publish it", k)
		}
	}
}

func issueOf(title, link string) (i struct {
	Title       string `json:"title"`
	HTMLURL     string `json:"html_url"`
	PullRequest *struct {
		HTMLURL string `json:"html_url"`
	} `json:"pull_request"`
}) {
	i.Title = title
	i.PullRequest = &struct {
		HTMLURL string `json:"html_url"`
	}{HTMLURL: link}
	return
}

func TestAWorkflowMayOnlyWatchTheRepositoriesTheServerLists(t *testing.T) {
	f := newFake(t, ev(1, t0, "labeled", nil, true))
	h := func(repo string) hooks.Hook {
		return hooks.Hook{ID: 1, WorkflowID: 1, Owner: 1, Settings: map[string]string{"repository": repo}}
	}
	for _, c := range []struct {
		name  string
		list  []string
		repo  string
		reads bool
	}{
		{"a listed repository", []string{"o/r"}, "o/r", true},
		{"a listed one, in another case", []string{"Holo-Org/Playground"}, "holo-org/playground", true},
		{"one of several", []string{"a/b", "o/r"}, "o/r", true},
		{"a private repository the token happens to read", []string{"o/r"}, "o/private", false},
		{"the same name under another owner", []string{"o/r"}, "x/r", false},
		{"no list at all", nil, "o/r", false},
	} {
		before := f.count()
		a := &ReviewRequested{Client: f.client(), Repositories: c.list}
		_, startErr := a.Start(context.Background(), h(c.repo))
		_, pollErr := a.Poll(context.Background(), h(c.repo), hooks.Cursor{Value: "{}", Floor: "{}"})
		if c.reads {
			if startErr != nil || pollErr != nil {
				t.Errorf("%s: refused: %v, %v", c.name, startErr, pollErr)
			}
			continue
		}
		if startErr == nil || pollErr == nil {
			t.Errorf("%s: read", c.name)
		}
		if n := f.count() - before; n != 0 {
			t.Errorf("%s: %d requests went to GitHub with the token", c.name, n)
		}
	}
}

func TestTheRepositoriesAreReadFromTheEnvironment(t *testing.T) {
	got, err := ParseRepositories(" Holo-Org/Area, o/r ,,")
	if err != nil || len(got) != 2 || got[0] != "Holo-Org/Area" || got[1] != "o/r" {
		t.Errorf("ParseRepositories = %v, %v", got, err)
	}
	if _, err := ParseRepositories("o/r, https://github.com/o/r"); err == nil {
		t.Error("a URL was taken for a repository")
	}
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	for _, c := range []struct {
		env  map[string]string
		want bool
	}{
		{map[string]string{TokenVariable: "t", RepositoriesVariable: "o/r"}, true},
		{map[string]string{TokenVariable: "t"}, false},
		{map[string]string{RepositoriesVariable: "o/r"}, false},
		{map[string]string{TokenVariable: "t", RepositoriesVariable: " "}, false},
		{nil, false},
	} {
		if got := Configured(env(c.env)); got != c.want {
			t.Errorf("Configured(%v) = %v, want %v", c.env, got, c.want)
		}
	}
}

func TestAPageTooLargeToReadIsAskedAgainInSmallerPages(t *testing.T) {
	f := newFake(t, ev(1, t0.Add(-time.Hour), "labeled", nil, true))
	a := &ReviewRequested{Repositories: repos, Client: f.client()}
	c := start(t, a)
	const n = 60
	for i := 0; i < n; i++ {
		e := ev(int64(100+i), t0.Add(time.Duration(i)*time.Second), "review_requested", "ada", true)
		e["body"] = strings.Repeat("x", 150_000) // 60 of them are over 8 MiB, 50 are not
		f.add(e)
	}
	r := poll(t, a, &c)
	if len(r.Occurrences) != n {
		t.Fatalf("read %d occurrences, want %d: the poll must not stay blocked on a page it cannot read", len(r.Occurrences), n)
	}
	for i, o := range r.Occurrences {
		if want := strconv.Itoa(100 + i); o.Key != want {
			t.Fatalf("occurrence %d is %s, want %s", i, o.Key, want)
		}
	}
	// What cannot be read at any size is an error, not a silent gap.
	big := newFake(t, ev(1, t0.Add(-time.Hour), "labeled", nil, true))
	b := &ReviewRequested{Repositories: repos, Client: big.client()}
	bc := start(t, b)
	for i := 0; i < 3; i++ {
		e := ev(int64(100+i), t0.Add(time.Duration(i)*time.Second), "review_requested", "ada", true)
		e["body"] = strings.Repeat("x", 9<<20)
		big.add(e)
	}
	if _, err := b.Poll(context.Background(), hook(), bc); err == nil {
		t.Error("a poll that cannot read even the smallest page returned no error")
	}
}

func TestEventsPastTheLimitAreLostWithAWarning(t *testing.T) {
	f := newFake(t, ev(1, t0.Add(-time.Hour), "labeled", nil, true))
	var out bytes.Buffer
	a := &ReviewRequested{Repositories: repos, Client: f.client(), MaxPages: 2, Log: slog.New(slog.NewTextHandler(&out, nil))}
	c := start(t, a)
	for i := 0; i < 250; i++ {
		f.add(ev(int64(100+i), t0.Add(time.Duration(i)*time.Second), "review_requested", "ada", true))
	}
	r := poll(t, a, &c)
	if len(r.Occurrences) != 200 {
		t.Fatalf("read %d occurrences, want the 200 of two pages", len(r.Occurrences))
	}
	if !strings.Contains(out.String(), "the oldest are lost") || !strings.Contains(out.String(), "o/r") {
		t.Errorf("no warning that events were lost, the log says %q", out.String())
	}

	out.Reset()
	quiet := &ReviewRequested{Repositories: repos, Client: f.client(), MaxPages: 10, Log: slog.New(slog.NewTextHandler(&out, nil))}
	qc := start(t, quiet)
	f.add(ev(900, t0.Add(time.Hour), "review_requested", "ada", true))
	poll(t, quiet, &qc)
	if out.Len() != 0 {
		t.Errorf("a poll within the limit logged %q", out.String())
	}
}
