package functional_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"
)

type object = map[string]any

const (
	repository   = "holo/demo"
	discordUser  = "100"
	discordBot   = "900"
	discordGuild = "500"
	channel      = "501"
)

// outside is GitHub, Discord and Todoist, each answering what its connector asks.
type outside struct {
	t      *testing.T
	github *httptest.Server
	dscrd  *httptest.Server
	todo   *httptest.Server

	mu       sync.Mutex
	events   []object // newest first, as GitHub lists them
	messages []object
	tasks    []object
}

func newOutside(t *testing.T) *outside {
	o := &outside{t: t}
	serve := func(routes map[string]http.HandlerFunc) *httptest.Server {
		mux := http.NewServeMux()
		for pattern, h := range routes {
			mux.HandleFunc(pattern, h)
		}
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			t.Errorf("no fake answers %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotImplemented)
		})
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			o.mu.Lock()
			defer o.mu.Unlock()
			mux.ServeHTTP(w, r)
		}))
		t.Cleanup(s.Close)
		return s
	}
	answer := func(v any) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { o.send(w, v) }
	}
	// Bits 10 and 11 are the permissions to see a channel and to write in it.
	general := object{"id": channel, "guild_id": discordGuild, "name": "general", "type": 0}
	role := object{"id": discordGuild, "permissions": strconv.Itoa(1<<10 | 1<<11)}

	o.github = serve(map[string]http.HandlerFunc{
		"GET /repos/" + repository + "/issues/events": func(w http.ResponseWriter, _ *http.Request) { o.send(w, o.events) },
	})
	o.dscrd = serve(map[string]http.HandlerFunc{
		"GET /users/@me":                                          answer(object{"id": discordBot}),
		"GET /users/@me/guilds":                                   answer([]object{{"id": discordGuild, "name": "Team"}}),
		"GET /guilds/" + discordGuild:                             answer(object{"id": discordGuild, "name": "Team", "owner_id": "1"}),
		"GET /guilds/" + discordGuild + "/roles":                  answer([]object{role}),
		"GET /guilds/" + discordGuild + "/channels":               answer([]object{general}),
		"GET /guilds/" + discordGuild + "/members/" + discordUser: answer(object{}),
		"GET /guilds/" + discordGuild + "/members/" + discordBot:  answer(object{}),
		"GET /channels/" + channel:                                answer(general),
		"POST /channels/" + channel + "/messages": func(w http.ResponseWriter, r *http.Request) {
			o.messages = append(o.messages, o.body(r))
			o.send(w, object{"id": "1"})
		},
	})
	o.todo = serve(map[string]http.HandlerFunc{
		"POST /tasks": func(w http.ResponseWriter, r *http.Request) {
			o.tasks = append(o.tasks, o.body(r))
			o.send(w, object{"id": "1"})
		},
	})
	return o
}

func (o *outside) send(w http.ResponseWriter, v any) {
	if err := json.NewEncoder(w).Encode(v); err != nil {
		o.t.Errorf("a fake could not answer: %v", err)
	}
}

func (o *outside) body(r *http.Request) object {
	var v object
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		o.t.Errorf("%s was sent something else than JSON: %v", r.URL.Path, err)
	}
	return v
}

// requestReview is what GitHub lists once somebody asks reviewer to review a pull
// request.
func (o *outside) requestReview(id int, reviewer, title string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	url := "https://github.com/" + repository + "/pull/" + strconv.Itoa(id)
	o.events = slices.Insert(o.events, 0, object{
		"id": id, "event": "review_requested", "created_at": time.Now().UTC().Format(time.RFC3339),
		"requested_reviewer": object{"login": reviewer},
		"issue":              object{"title": title, "html_url": url, "pull_request": object{"html_url": url}},
	})
}

// did lists the messages posted and the tasks created so far.
func (o *outside) did() (messages, tasks []string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, m := range o.messages {
		messages = append(messages, m["content"].(string))
	}
	for _, x := range o.tasks {
		tasks = append(tasks, x["content"].(string))
	}
	return messages, tasks
}
