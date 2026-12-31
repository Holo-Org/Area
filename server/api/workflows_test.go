package api_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"area/server/accounts"
	"area/server/api"
	"area/server/catalogue"
	"area/server/graph"
	"area/server/graph/model"
	"area/server/internal/dbtest"
	"area/server/runs"
	"area/server/workflow"
	"area/server/workflowstore"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func testRegistry(t *testing.T) *catalogue.Registry {
	t.Helper()
	l := catalogue.Verbatim
	channels := func(context.Context, catalogue.LookupQuery) ([]catalogue.Option, error) { return nil, nil }
	reg, err := catalogue.New(catalogue.Service{
		ID: "chat", Name: l("Chat"), Description: l("Chat"),
		Actions: []catalogue.Action{{
			ID: "chat.mentioned", Name: l("Mentioned"), Description: l("Mentioned"),
			Params: []catalogue.Param{{ID: "room", Label: l("Room"), Kind: catalogue.Text, Required: true}},
			Keys: []catalogue.Key{
				{ID: "title", Label: l("Title"), Kind: catalogue.Text, Presence: catalogue.Always},
				{ID: "url", Label: l("URL"), Kind: catalogue.URL, Presence: catalogue.Always},
			},
		}},
		REActions: []catalogue.REAction{{
			ID: "chat.post", Name: l("Post"), Description: l("Post"),
			Params: []catalogue.Param{
				{ID: "channel", Label: l("Channel"), Kind: catalogue.Choice, Required: true, Destination: true, Lookup: channels},
				{ID: "message", Label: l("Message"), Kind: catalogue.LongText, Required: true, KeyPaths: true},
				{ID: "footer", Label: l("Footer"), Kind: catalogue.Text, KeyPaths: true},
				{ID: "link", Label: l("Link"), Kind: catalogue.URL, KeyPaths: true},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

type queryLog struct {
	mu  sync.Mutex
	sql []string
}

func (l *queryLog) TraceQueryStart(ctx context.Context, _ *pgx.Conn, d pgx.TraceQueryStartData) context.Context {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sql = append(l.sql, d.SQL)
	return ctx
}

func (*queryLog) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func (l *queryLog) count(name string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, s := range l.sql {
		if strings.HasPrefix(s, "-- name: "+name+" ") {
			n++
		}
	}
	return n
}

func newWorkflowsAPI(t *testing.T) (*accountsAPI, *queryLog) {
	t.Helper()
	log := &queryLog{}
	cfg := dbtest.New(t).Config()
	cfg.ConnConfig.Tracer = log
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	quiet := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	mail := &accounts.MemoryMailer{}
	svc, err := accounts.New(pool, accounts.Config{Mailer: mail, Log: quiet})
	if err != nil {
		t.Fatal(err)
	}
	reg := testRegistry(t)
	res := &graph.Resolver{Accounts: svc, Registry: reg, WorkflowStore: workflowstore.New(pool, reg), History: runs.NewHistory(pool)}
	return &accountsAPI{h: api.New(res, api.Production, quiet), res: res, mail: mail, pool: pool}, log
}

func (a *accountsAPI) signUp(t *testing.T, name string, confirm bool) string {
	t.Helper()
	a.gql(t, "", registerQ, map[string]any{"i": map[string]any{"username": name, "email": name + "@example.com", "password": strongPassword}})
	_, data, _ := a.gql(t, "", signInQ, map[string]any{"i": map[string]any{"login": name, "password": strongPassword}})
	token := field(t, data, "signIn")["token"].(string)
	if confirm {
		sent := a.mail.Sent()
		code := regexp.MustCompile(`\b\d{6}\b`).FindString(sent[len(sent)-1].Body)
		_, data, _ = a.gql(t, token, confirmQ, map[string]any{"c": code})
		if field(t, data, "confirmEmail")["__typename"] != "EmailConfirmed" {
			t.Fatalf("%v", data)
		}
	}
	return token
}

const (
	workflowFields = `id name enabled
		trigger { component branch settings { parameter value label } }
		reactions { component branch settings { parameter value label } }
		condition { connective comparisons { keyPath comparison value } }`
	resultFields = `__typename
		... on WorkflowSaved { workflow { ` + workflowFields + ` } }
		... on InvalidWorkflow { errors { code path message } }`
	createQ = `mutation($i: WorkflowInput!) { createWorkflow(input: $i) { ` + resultFields + ` } }`
	updateQ = `mutation($id: ID!, $i: WorkflowInput!) { updateWorkflow(id: $id, input: $i) { ` + resultFields + ` ... on WorkflowNotFound { message } } }`
	readQ   = `query($id: ID!) { workflow(id: $id) { ` + workflowFields + ` } }`
	listQ   = `query($first: Int!, $after: ID) { workflows(first: $first, after: $after) { id name enabled trigger { component } reactions { component } condition { connective } } }`
)

type object = map[string]any

func node(component string, settings ...object) object {
	return object{"component": component, "settings": append([]object{}, settings...)}
}

func set(parameter, value string) object { return object{"parameter": parameter, "value": value} }

func post(message string) object {
	channel := set("channel", "42")
	channel["label"] = "team / #dev"
	return node("chat.post", channel, set("message", message))
}

func simple(name string) object {
	return object{"name": name, "trigger": node("chat.mentioned", set("room", "area")), "reactions": []object{post("{{ trigger.title }}")}}
}

func branching(name string) object {
	return object{
		"name":      name,
		"trigger":   node("chat.mentioned", set("room", "area")),
		"reactions": []object{post("first"), post("second")},
		"condition": object{
			"connective": "ANY",
			"comparisons": []object{
				{"keyPath": "{{ trigger.title }}", "comparison": "text.contains", "value": "bug"},
				{"keyPath": "{{ trigger.url }}", "comparison": "any.is_present"},
			},
			"then": []object{post("then 1 {{ trigger.url }}"), post("then 2")},
			"else": []object{post("else 1")},
		},
	}
}

// messages lists each reaction of a read workflow as "branch message".
func messages(w object) []string {
	var got []string
	for _, r := range w["reactions"].([]any) {
		n := r.(object)
		branch, _ := n["branch"].(string)
		for _, s := range n["settings"].([]any) {
			if s := s.(object); s["parameter"] == "message" {
				got = append(got, branch+" "+s["value"].(string))
			}
		}
	}
	return got
}

func (a *accountsAPI) create(t *testing.T, token string, input object) object {
	t.Helper()
	_, data, errs := a.gql(t, token, createQ, object{"i": input})
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	r := field(t, data, "createWorkflow")
	if r["__typename"] != "WorkflowSaved" {
		t.Fatalf("%v", r)
	}
	return field(t, r, "workflow")
}

func code(errs []object) any {
	if len(errs) != 1 {
		return errs
	}
	ext, _ := errs[0]["extensions"].(object)
	return ext["code"]
}

func rejected(t *testing.T, r object) []string {
	t.Helper()
	if r["__typename"] != "InvalidWorkflow" {
		t.Fatalf("%v", r)
	}
	var got []string
	for _, e := range r["errors"].([]any) {
		e := e.(object)
		got = append(got, e["code"].(string)+" "+e["path"].(string))
	}
	return got
}

func TestAnOwnerCreatesReadsListsAndUpdatesWorkflows(t *testing.T) {
	a, _ := newWorkflowsAPI(t)
	alice := a.signUp(t, "alice", true)

	saved := a.create(t, alice, branching("  Triage  "))
	id := saved["id"].(string)
	if saved["name"] != "Triage" || saved["enabled"] != false {
		t.Fatalf("%v", saved)
	}
	_, data, errs := a.gql(t, alice, readQ, object{"id": id})
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	read := field(t, data, "workflow")
	if !reflect.DeepEqual(read, saved) {
		t.Fatalf("read %v\nsaved %v", read, saved)
	}
	want := []string{" first", " second", "THEN then 1 {{ trigger.url }}", "THEN then 2", "ELSE else 1"}
	if got := messages(read); !reflect.DeepEqual(got, want) {
		t.Fatalf("reactions = %q, want %q", got, want)
	}
	wantCondition := object{"connective": "ANY", "comparisons": []any{
		object{"keyPath": "{{ trigger.title }}", "comparison": "text.contains", "value": "bug"},
		object{"keyPath": "{{ trigger.url }}", "comparison": "any.is_present", "value": nil},
	}}
	if !reflect.DeepEqual(read["condition"], wantCondition) {
		t.Fatalf("%v", read["condition"])
	}
	channel := read["reactions"].([]any)[0].(object)["settings"].([]any)[0]
	if !reflect.DeepEqual(channel, object{"parameter": "channel", "value": "42", "label": "team / #dev"}) {
		t.Fatalf("the looked-up choice is read as %v", channel)
	}

	_, data, errs = a.gql(t, alice, updateQ, object{"id": id, "i": simple("Renamed")})
	if len(errs) != 0 || field(t, data, "updateWorkflow")["__typename"] != "WorkflowSaved" {
		t.Fatalf("%v %v", data, errs)
	}
	_, data, _ = a.gql(t, alice, readQ, object{"id": id})
	read = field(t, data, "workflow")
	if read["name"] != "Renamed" || read["condition"] != nil || read["enabled"] != false {
		t.Fatalf("%v", read)
	}
	if got := messages(read); !reflect.DeepEqual(got, []string{" {{ trigger.title }}"}) {
		t.Fatalf("reactions after the update = %q", got)
	}

	second := a.create(t, alice, simple("Second"))["id"].(string)
	_, data, errs = a.gql(t, alice, listQ, object{"first": 30})
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	list := data["workflows"].([]any)
	if len(list) != 2 || list[0].(object)["id"] != id || list[1].(object)["id"] != second {
		t.Fatalf("%v", list)
	}
}

func TestEachUpdateOfOneRequestAnswersWithItsOwnNodes(t *testing.T) {
	a, _ := newWorkflowsAPI(t)
	alice := a.signUp(t, "alice", true)
	id := a.create(t, alice, simple("x"))["id"].(string)

	update := `updateWorkflow(id: $id, input: %s) { ... on WorkflowSaved { workflow { reactions { settings { parameter value } } } } }`
	one, two := simple("one"), branching("two")
	_, data, errs := a.gql(t, alice, `mutation($id: ID!, $one: WorkflowInput!, $two: WorkflowInput!) {
		one: `+fmt.Sprintf(update, "$one")+`
		two: `+fmt.Sprintf(update, "$two")+` }`, object{"id": id, "one": one, "two": two})
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	for alias, want := range map[string]int{"one": 1, "two": 5} {
		if got := len(field(t, field(t, data, alias), "workflow")["reactions"].([]any)); got != want {
			t.Errorf("%s answers with %d reactions, want %d", alias, got, want)
		}
	}
}

func TestAWorkflowIsSeenAndChangedByItsOwnerOnly(t *testing.T) {
	a, _ := newWorkflowsAPI(t)
	alice := a.signUp(t, "alice", true)
	bob := a.signUp(t, "bobby", true)
	id := a.create(t, alice, simple("Alice's"))["id"].(string)

	_, data, errs := a.gql(t, bob, readQ, object{"id": id})
	if len(errs) != 0 || data["workflow"] != nil {
		t.Fatalf("another account reads it: %v %v", data, errs)
	}
	_, data, errs = a.gql(t, bob, listQ, object{"first": 30})
	if len(errs) != 0 || len(data["workflows"].([]any)) != 0 {
		t.Fatalf("another account lists it: %v %v", data, errs)
	}
	for _, other := range []string{id, "999999", "nope", "-1"} {
		_, data, errs = a.gql(t, bob, updateQ, object{"id": other, "i": simple("Bob's now")})
		if len(errs) != 0 || field(t, data, "updateWorkflow")["__typename"] != "WorkflowNotFound" {
			t.Fatalf("update of %q: %v %v", other, data, errs)
		}
	}
	_, data, _ = a.gql(t, alice, readQ, object{"id": id})
	w := field(t, data, "workflow")
	if w["name"] != "Alice's" || len(messages(w)) != 1 {
		t.Fatalf("another account changed it: %v", w)
	}

	for _, c := range []struct {
		q    string
		vars object
	}{
		{readQ, object{"id": id}},
		{listQ, object{"first": 10}},
		{createQ, object{"i": simple("x")}},
		{updateQ, object{"id": id, "i": simple("x")}},
	} {
		if _, _, errs := a.gql(t, "", c.q, c.vars); code(errs) != "UNAUTHENTICATED" {
			t.Fatalf("without a session: %v", errs)
		}
	}
}

func TestAnUnconfirmedAccountSavesNothing(t *testing.T) {
	a, log := newWorkflowsAPI(t)
	carol := a.signUp(t, "carol", false)

	if _, _, errs := a.gql(t, carol, createQ, object{"i": simple("x")}); code(errs) != "EMAIL_UNCONFIRMED" {
		t.Fatalf("%v", errs)
	}
	if _, _, errs := a.gql(t, carol, updateQ, object{"id": "1", "i": simple("x")}); code(errs) != "EMAIL_UNCONFIRMED" {
		t.Fatalf("%v", errs)
	}
	_, data, errs := a.gql(t, carol, listQ, object{"first": 10})
	if len(errs) != 0 || len(data["workflows"].([]any)) != 0 || log.count("CreateWorkflow") != 0 {
		t.Fatalf("%v %v", data, errs)
	}
}

func TestAnInvalidWorkflowReturnsTypedErrorsAndIsNotSaved(t *testing.T) {
	a, log := newWorkflowsAPI(t)
	alice := a.signUp(t, "alice", true)
	kept := a.create(t, alice, simple("Kept"))["id"].(string)

	unlabelled := node("chat.post", set("channel", "42"), set("message", "{{ node_2.title }}"), set("volume", "11"))
	twice := node("chat.post", set("message", "a"), set("message", "b"))
	long := make([]object, 40)
	for i := range long {
		long[i] = post("x")
	}
	nul := simple("a\x00b")
	nul["reactions"] = []object{post("a\x00b")}

	cases := []struct {
		name  string
		input object
		want  []string
	}{
		{"rules of the workflow", object{"name": " ", "trigger": node("chat.nothing"), "reactions": []object{unlabelled}},
			[]string{"NAME_REQUIRED name", "UNKNOWN_COMPONENT trigger", "LABEL_REQUIRED reactions[0].channel", "NOT_UPSTREAM reactions[0].message", "UNKNOWN_PARAMETER reactions[0].volume"}},
		{"a parameter set twice", object{"name": "x", "trigger": node("chat.mentioned"), "reactions": []object{twice}},
			[]string{"DUPLICATE_PARAMETER reactions[0].message"}},
		{"no reaction", object{"name": "x", "trigger": node("chat.mentioned")}, []string{"NO_REACTION workflow"}},
		{"too many nodes", object{"name": "x", "trigger": node("chat.mentioned"), "reactions": long}, []string{"TOO_MANY_NODES workflow"}},
		{"a long name", simple(strings.Repeat("é", 101)), []string{"NAME_TOO_LONG name"}},
		{"a NUL character", nul, []string{"INVALID_CHARACTER name", "INVALID_CHARACTER reactions[0].message"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before := log.count("CreateNode")
			_, data, errs := a.gql(t, alice, createQ, object{"i": c.input})
			if len(errs) != 0 {
				t.Fatal(errs)
			}
			if got := rejected(t, field(t, data, "createWorkflow")); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("create: %q, want %q", got, c.want)
			}
			_, data, errs = a.gql(t, alice, updateQ, object{"id": kept, "i": c.input})
			if len(errs) != 0 {
				t.Fatal(errs)
			}
			if got := rejected(t, field(t, data, "updateWorkflow")); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("update: %q, want %q", got, c.want)
			}
			if log.count("CreateNode") != before {
				t.Fatal("an invalid workflow wrote nodes")
			}
		})
	}
	_, data, _ := a.gql(t, alice, listQ, object{"first": 30})
	list := data["workflows"].([]any)
	if len(list) != 1 || list[0].(object)["name"] != "Kept" {
		t.Fatalf("%v", list)
	}
}

func TestErrorsAreCapped(t *testing.T) {
	a, _ := newWorkflowsAPI(t)
	alice := a.signUp(t, "alice", true)
	var settings []object
	for i := range 80 {
		settings = append(settings, set("unknown"+strconv.Itoa(i), "x"))
	}
	input := object{"name": "x", "trigger": node("chat.mentioned"), "reactions": []object{node("chat.post", settings...)}}
	_, data, errs := a.gql(t, alice, createQ, object{"i": input})
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	if n := len(rejected(t, field(t, data, "createWorkflow"))); n != 50 {
		t.Fatalf("%d errors", n)
	}
}

func TestListsArePagedAndLoadTheirNodesInOneQuery(t *testing.T) {
	a, log := newWorkflowsAPI(t)
	alice := a.signUp(t, "alice", true)
	var ids []string
	for _, name := range []string{"one", "two", "three"} {
		ids = append(ids, a.create(t, alice, branching(name))["id"].(string))
	}

	before := log.count("ListNodesOfWorkflows")
	_, data, errs := a.gql(t, alice, listQ, object{"first": 2})
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	page := data["workflows"].([]any)
	if len(page) != 2 || page[0].(object)["id"] != ids[0] || page[1].(object)["id"] != ids[1] {
		t.Fatalf("%v", page)
	}
	if n := log.count("ListNodesOfWorkflows") - before; n != 1 {
		t.Fatalf("%d queries for the nodes of two workflows", n)
	}
	_, data, _ = a.gql(t, alice, listQ, object{"first": 2, "after": ids[1]})
	page = data["workflows"].([]any)
	if len(page) != 1 || page[0].(object)["id"] != ids[2] {
		t.Fatalf("%v", page)
	}

	for _, args := range []string{`first: 0`, `first: 101`, `first: 10, after: "x"`} {
		if _, _, errs := a.gql(t, alice, `{ workflows(`+args+`) { id } }`, nil); code(errs) != "BAD_USER_INPUT" {
			t.Fatalf("%s: %v", args, errs)
		}
	}
}

func TestAListReadsWhenEachTriggerWasLastCheckedInOneQuery(t *testing.T) {
	a, log := newWorkflowsAPI(t)
	alice := a.signUp(t, "alice", true)
	checked := a.create(t, alice, simple("checked"))["id"].(string)
	never := a.create(t, alice, simple("never"))["id"].(string)
	key, _ := strconv.ParseInt(checked, 10, 64)
	at := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	if _, err := a.pool.Exec(context.Background(),
		`INSERT INTO hooks (workflow_id, cursor, floor, polled_at) VALUES ($1, 'c', 'c', $2)`, key, at); err != nil {
		t.Fatal(err)
	}

	before := log.count("ListHookCheckedAt")
	_, data, errs := a.gql(t, alice, `{ workflows { id lastCheckedAt } }`, nil)
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	got := map[string]any{}
	for _, w := range data["workflows"].([]any) {
		got[w.(object)["id"].(string)] = w.(object)["lastCheckedAt"]
	}
	if want := (map[string]any{checked: "2026-12-15T09:00:00Z", never: nil}); !reflect.DeepEqual(got, want) {
		t.Errorf("lastCheckedAt = %v, want %v", got, want)
	}
	if n := log.count("ListHookCheckedAt") - before; n != 1 {
		t.Errorf("%d queries for when two workflows were checked", n)
	}
}

// Every workflow a client may save must also be one it can read back.
func TestTheLargestWorkflowIsReadWithinTheCostLimit(t *testing.T) {
	a, _ := newWorkflowsAPI(t)
	alice := a.signUp(t, "alice", true)
	full := post("{{ trigger.title }}")
	full["settings"] = append(full["settings"].([]object), set("footer", "f"), set("link", "{{ trigger.url }}"))
	chain := func(n int) []object {
		out := make([]object, n)
		for i := range out {
			out[i] = full
		}
		return out
	}
	comparisons := make([]object, workflow.MaxComparisons)
	for i := range comparisons {
		comparisons[i] = object{"keyPath": "{{ trigger.title }}", "comparison": "text.contains", "value": "bug"}
	}
	input := object{"name": "Largest", "trigger": node("chat.mentioned", set("room", "area")), "reactions": chain(9),
		"condition": object{"connective": "ALL", "comparisons": comparisons, "then": chain(5), "else": chain(4)}}

	saved := a.create(t, alice, input)
	_, data, errs := a.gql(t, alice, readQ, object{"id": saved["id"]})
	if len(errs) != 0 || len(field(t, data, "workflow")["reactions"].([]any)) != 18 {
		t.Fatalf("%v %v", data, errs)
	}
	if _, _, errs := a.gql(t, alice, `{ workflows(first: 100) { `+workflowFields+` } }`, nil); code(errs) != "COMPLEXITY_LIMIT_EXCEEDED" {
		t.Fatalf("a hundred whole workflows in one request: %v", errs)
	}
}

const enableQ = `mutation($id: ID!, $on: Boolean!) { setWorkflowEnabled(id: $id, enabled: $on) { ` + resultFields + ` ... on WorkflowNotFound { message } } }`

func (a *accountsAPI) enable(t *testing.T, token, id string, on bool) object {
	t.Helper()
	_, data, errs := a.gql(t, token, enableQ, object{"id": id, "on": on})
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	return field(t, data, "setWorkflowEnabled")
}

func TestAnOwnerEnablesAndDisablesTheirOwnWorkflow(t *testing.T) {
	a, _ := newWorkflowsAPI(t)
	alice, bob := a.signUp(t, "alice", true), a.signUp(t, "bob", true)
	id := a.create(t, alice, simple("Triage"))["id"].(string)

	for _, on := range []bool{true, true, false, false, true} {
		if got := field(t, a.enable(t, alice, id, on), "workflow"); got["enabled"] != on || got["name"] != "Triage" {
			t.Fatalf("enabled: %v answered %v", on, got)
		}
		_, data, _ := a.gql(t, alice, readQ, object{"id": id})
		if got := field(t, data, "workflow")["enabled"]; got != on {
			t.Fatalf("enabled: %v reads %v", on, got)
		}
	}
	for _, unknown := range []string{id, "999999", "x"} {
		if got := a.enable(t, bob, unknown, false); got["__typename"] != "WorkflowNotFound" {
			t.Errorf("bob disables %s: %v", unknown, got)
		}
	}
	carol := a.signUp(t, "carol", false)
	if _, _, errs := a.gql(t, carol, enableQ, object{"id": id, "on": true}); code(errs) != "EMAIL_UNCONFIRMED" {
		t.Errorf("an unconfirmed account: %v", errs)
	}
	if _, _, errs := a.gql(t, "", enableQ, object{"id": id, "on": true}); code(errs) != "UNAUTHENTICATED" {
		t.Errorf("no account: %v", errs)
	}
	_, data, _ := a.gql(t, alice, readQ, object{"id": id})
	if field(t, data, "workflow")["enabled"] != true {
		t.Error("somebody else disabled it")
	}
}

func TestAnIncompleteWorkflowIsNotEnabledAndAnEnabledOneStaysComplete(t *testing.T) {
	a, _ := newWorkflowsAPI(t)
	alice := a.signUp(t, "alice", true)
	draft := simple("Draft")
	draft["trigger"] = node("chat.mentioned")
	draft["reactions"] = []object{node("chat.post", set("message", " "))}
	id := a.create(t, alice, draft)["id"].(string)

	missing := []string{"PARAMETER_REQUIRED trigger.room", "PARAMETER_REQUIRED reactions[0].channel", "PARAMETER_REQUIRED reactions[0].message"}
	if got := rejected(t, a.enable(t, alice, id, true)); !reflect.DeepEqual(got, missing) {
		t.Errorf("%v", got)
	}
	if _, data, _ := a.gql(t, alice, readQ, object{"id": id}); field(t, data, "workflow")["enabled"] != false {
		t.Error("it is enabled all the same")
	}

	update := func(in object) object {
		_, data, errs := a.gql(t, alice, updateQ, object{"id": id, "i": in})
		if len(errs) != 0 {
			t.Fatal(errs)
		}
		return field(t, data, "updateWorkflow")
	}
	update(simple("Complete"))
	a.enable(t, alice, id, true)
	if got := rejected(t, update(draft)); !reflect.DeepEqual(got, missing) {
		t.Errorf("%v", got)
	}
	_, data, _ := a.gql(t, alice, readQ, object{"id": id})
	if got := field(t, data, "workflow"); got["name"] != "Complete" || got["enabled"] != true {
		t.Errorf("the refused draft was saved: %v", got)
	}
}

func TestAnOwnerDeletesTheirOwnWorkflowWithItsRuns(t *testing.T) {
	const deleteQ = `mutation($id: ID!) { deleteWorkflow(id: $id) { __typename ... on WorkflowDeleted { id } } }`
	a, _ := newWorkflowsAPI(t)
	alice, bob := a.signUp(t, "alice", true), a.signUp(t, "bob", true)
	id := a.create(t, alice, branching("Triage"))["id"].(string)
	kept := a.create(t, alice, simple("Kept"))["id"].(string)
	a.enable(t, alice, id, true)
	run := a.record(t, id, "succeeded")

	remove := func(token, id string) object {
		t.Helper()
		_, data, errs := a.gql(t, token, deleteQ, object{"id": id})
		if len(errs) != 0 {
			t.Fatal(errs)
		}
		return field(t, data, "deleteWorkflow")
	}
	if got := remove(bob, id); got["__typename"] != "WorkflowNotFound" {
		t.Fatalf("bob deletes it: %v", got)
	}
	if got := remove(alice, id); got["id"] != id {
		t.Fatalf("%v", got)
	}
	for _, gone := range []string{id, "x"} {
		if got := remove(alice, gone); got["__typename"] != "WorkflowNotFound" {
			t.Errorf("deleting %q again: %v", gone, got)
		}
	}
	if _, data, _ := a.gql(t, alice, runQ, object{"id": run}); data["run"] != nil {
		t.Errorf("its run is still there: %v", data)
	}
	_, data, _ := a.gql(t, alice, listQ, object{"first": 10})
	if left := data["workflows"].([]any); len(left) != 1 || left[0].(object)["id"] != kept {
		t.Errorf("%v", left)
	}
	carol := a.signUp(t, "carol", false)
	if _, _, errs := a.gql(t, carol, deleteQ, object{"id": kept}); code(errs) != "EMAIL_UNCONFIRMED" {
		t.Errorf("an unconfirmed account: %v", errs)
	}
}

func TestEveryRuleHasACodeInTheSchema(t *testing.T) {
	for _, c := range workflow.Codes() {
		if !model.WorkflowErrorCode(strings.ToUpper(string(c))).IsValid() {
			t.Errorf("WorkflowErrorCode lacks %q", c)
		}
	}
	if len(workflow.Codes()) != len(model.AllWorkflowErrorCode) {
		t.Errorf("%d rules for %d codes in the schema", len(workflow.Codes()), len(model.AllWorkflowErrorCode))
	}
}
