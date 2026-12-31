// Package functional tests the server through its GraphQL API, on a real PostgreSQL
// and with a fake in place of every outside service.
package functional_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"slices"
	"testing"
	"time"

	"area/server/accounts"
	"area/server/api"
	"area/server/connectors/github"
	"area/server/db/store"
	"area/server/engine"
	"area/server/graph"
	"area/server/hooks"
	"area/server/internal/dbtest"
	"area/server/runs"
	"area/server/services"
	"area/server/workflowstore"

	"github.com/jackc/pgx/v5/pgxpool"
)

// product is the server and the hook runner, put together as their commands do.
type product struct {
	t        *testing.T
	pool     *pgxpool.Pool
	mail     *accounts.MemoryMailer
	url      string
	token    string
	runner   *hooks.Runner
	executor *runs.Executor
}

func newProduct(t *testing.T, o *outside) *product {
	t.Helper()
	pool := dbtest.New(t)
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	env := map[string]string{
		github.TokenVariable: "github-token", github.RepositoriesVariable: repository,
		services.DiscordTokenVariable: "discord-token", services.TodoistTokenVariable: "todoist-token",
	}
	s := services.FromEnv(func(k string) string { return env[k] }, store.New(pool), quiet)
	s.GitHub.Client.BaseURL, s.Discord.Client.BaseURL, s.Todoist.BaseURL = o.github.URL, o.dscrd.URL, o.todo.URL

	mail := &accounts.MemoryMailer{}
	acc, err := accounts.New(pool, accounts.Config{Mailer: mail, Log: quiet})
	if err != nil {
		t.Fatal(err)
	}
	registry, err := s.Catalogue()
	if err != nil {
		t.Fatal(err)
	}
	res := &graph.Resolver{
		Accounts: acc, Registry: registry, WorkflowStore: workflowstore.New(pool, registry), History: runs.NewHistory(pool),
		Owner: func(ctx context.Context) (int64, bool) {
			p, err := acc.Authenticate(ctx, accounts.RequestFrom(ctx).Token)
			return p.Account.ID, err == nil
		},
	}
	server := httptest.NewServer(api.New(res, api.Production, quiet))
	t.Cleanup(server.Close)
	return &product{
		t: t, pool: pool, mail: mail, url: server.URL + api.Path,
		runner:   &hooks.Runner{Pool: pool, Sources: s.Sources(), Interval: time.Nanosecond, Log: quiet},
		executor: &runs.Executor{Pool: pool, Engine: &engine.Engine{REActions: s.REActions(), Log: quiet}, Log: quiet},
	}
}

// ask sends one operation as the signed-in account and returns its only field.
func (p *product) ask(query string, variables object) any {
	p.t.Helper()
	body, err := json.Marshal(object{"query": query, "variables": variables})
	if err != nil {
		p.t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, p.url, bytes.NewReader(body))
	if err != nil {
		p.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if p.token != "" {
		req.Header.Set("Authorization", "Bearer "+p.token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var out struct {
		Data   object
		Errors []object
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		p.t.Fatal(err)
	}
	if len(out.Errors) != 0 || len(out.Data) != 1 {
		p.t.Fatalf("%s\nanswered %v %v", query, out.Data, out.Errors)
	}
	for _, v := range out.Data {
		return v
	}
	return nil
}

// signIn opens the session of a new, confirmed account linked to Discord.
func (p *product) signIn(name string) {
	p.t.Helper()
	const password = "correct horse battery staple"
	p.ask(`mutation($i: RegisterInput!) { register(input: $i) { __typename } }`,
		object{"i": object{"username": name, "email": name + "@example.com", "password": password}})
	session := p.ask(`mutation($i: SignInInput!) { signIn(input: $i) { ... on SignedIn { token } } }`,
		object{"i": object{"login": name, "password": password}}).(object)
	p.token = session["token"].(string)
	sent := p.mail.Sent()
	code := regexp.MustCompile(`\b\d{6}\b`).FindString(sent[len(sent)-1].Body)
	p.ask(`mutation($c: String!) { confirmEmail(code: $c) { __typename } }`, object{"c": code})
	if _, err := p.pool.Exec(context.Background(), `INSERT INTO external_identities (account_id, provider, subject)
		SELECT id, 'discord', $1 FROM accounts WHERE email = $2`, discordUser, name+"@example.com"); err != nil {
		p.t.Fatal(err)
	}
}

// turn has the hook runner look at every trigger once, then execute what started.
func (p *product) turn() {
	p.t.Helper()
	p.runner.Tick(context.Background())
	if err := p.executor.Drain(context.Background()); err != nil {
		p.t.Fatal(err)
	}
}

func (p *product) enable(id any, on bool) {
	p.t.Helper()
	got := p.ask(`mutation($id: ID!, $on: Boolean!) { setWorkflowEnabled(id: $id, enabled: $on) { __typename ... on WorkflowSaved { workflow { enabled } } } }`,
		object{"id": id, "on": on})
	if want := (object{"__typename": "WorkflowSaved", "workflow": object{"enabled": on}}); !reflect.DeepEqual(got, want) {
		p.t.Fatalf("enabled: %v answered %v", on, got)
	}
}

// history lists the runs of a workflow, newest first.
func (p *product) history(id any) []any {
	p.t.Helper()
	return p.ask(`query($id: ID!) { runs(workflow: $id, first: 5) { status branch nodes { name state } condition { holds comparisons { comparison holds } } } }`,
		object{"id": id}).([]any)
}

func set(parameter, value string) object { return object{"parameter": parameter, "value": value} }

func TestAReviewRequestedFromTheOwnerPostsAMessageAndCreatesATask(t *testing.T) {
	o := newOutside(t)
	p := newProduct(t, o)
	p.signIn("ada")
	o.requestReview(1, "ada", "Asked before the workflow was enabled")

	channels := p.ask(`{ parameterOptions(component: "discord.post_message", parameter: "channel") { value label } }`, nil).([]any)
	if len(channels) != 1 {
		t.Fatalf("offered %v", channels)
	}
	chosen := channels[0].(object)
	saved := p.ask(`mutation($i: WorkflowInput!) { createWorkflow(input: $i) { __typename ... on WorkflowSaved { workflow { id enabled } } ... on InvalidWorkflow { errors { path message } } } }`,
		object{"i": object{
			"name":    "Reviews asked of me",
			"trigger": object{"component": "github.review_requested", "settings": []object{set("repository", repository)}},
			"condition": object{
				"connective":  "ALL",
				"comparisons": []object{{"keyPath": "{{ trigger.requested_reviewer }}", "comparison": "text.equals", "value": "Ada"}},
				"then": []object{
					{"component": "discord.post_message", "settings": []object{
						{"parameter": "channel", "value": chosen["value"], "label": chosen["label"]},
						set("message", "Review {{ trigger.pr_title }}: {{ trigger.pr_url }}"),
					}},
					{"component": "todoist.create_task", "settings": []object{
						set("title", "Review {{ trigger.pr_title }}"), set("link", "{{ trigger.pr_url }}"),
					}},
				},
			},
		}}).(object)
	if saved["__typename"] != "WorkflowSaved" {
		t.Fatalf("%v", saved)
	}
	id := saved["workflow"].(object)["id"]

	quiet := func(when string) {
		t.Helper()
		p.turn()
		if messages, tasks := o.did(); len(messages)+len(tasks) != 0 {
			t.Fatalf("%s: posted %q and created %q", when, messages, tasks)
		}
	}
	quiet("before the workflow is enabled")
	p.enable(id, true)
	quiet("for a review asked before it was enabled")

	o.requestReview(2, "ada", "Fix the {{ trigger.pr_url }} form")
	p.turn()
	p.turn()
	messages, tasks := o.did()
	if want := []string{"<@100> Review Fix the {{ trigger.pr_url }} form: https://github.com/holo/demo/pull/2"}; !slices.Equal(messages, want) {
		t.Errorf("posted %q, want %q", messages, want)
	}
	if want := []string{"[Review Fix the {{ trigger.pr_url }} form](https://github.com/holo/demo/pull/2)"}; !slices.Equal(tasks, want) {
		t.Errorf("created %q, want %q", tasks, want)
	}
	comparison := func(holds bool) object {
		return object{"holds": holds, "comparisons": []any{object{"comparison": "text.equals", "holds": holds}}}
	}
	mine := object{
		"status": "SUCCEEDED", "branch": "THEN", "condition": comparison(true),
		"nodes": []any{object{"name": "node_2", "state": "DONE"}, object{"name": "node_3", "state": "DONE"}},
	}
	if got := p.history(id); !reflect.DeepEqual(got, []any{mine}) {
		t.Errorf("recorded %v, want %v", got, mine)
	}

	o.requestReview(3, "grace", "Asked of somebody else")
	p.turn()
	if messages, tasks := o.did(); len(messages) != 1 || len(tasks) != 1 {
		t.Errorf("a review asked of somebody else: posted %q and created %q", messages, tasks)
	}
	theirs := object{
		"status": "SUCCEEDED", "branch": "ELSE", "condition": comparison(false),
		"nodes": []any{object{"name": "node_2", "state": "SKIPPED"}, object{"name": "node_3", "state": "SKIPPED"}},
	}
	if got := p.history(id); !reflect.DeepEqual(got, []any{theirs, mine}) {
		t.Errorf("recorded %v, want %v first", got, theirs)
	}

	p.enable(id, false)
	o.requestReview(4, "ada", "Asked while it was disabled")
	p.turn()
	p.enable(id, true)
	p.turn()
	p.turn()
	if messages, tasks := o.did(); len(messages) != 1 || len(tasks) != 1 || len(p.history(id)) != 2 {
		t.Errorf("a review asked while it was disabled: posted %q and created %q", messages, tasks)
	}
}
