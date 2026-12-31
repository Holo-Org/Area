package api_test

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"area/server/workflow"
)

const runQ = `query($id: ID!) { run(id: $id) {
	id status startedAt finishedAt branch
	problem { node missing message }
	nodes { name component branch state }
	condition { connective holds evaluatedAt comparisons { keyPath comparison holds } }
} }`

// record writes a run as the executor does, with the columns that status needs.
func (a *accountsAPI) record(t *testing.T, workflow string, status string, values ...any) string {
	t.Helper()
	key, _ := strconv.ParseInt(workflow, 10, 64)
	var id int64
	args := append([]any{key, status}, values...)
	for len(args) < 6 {
		args = append(args, nil)
	}
	if args[5] == nil {
		args[5] = "{}"
	}
	if err := a.pool.QueryRow(context.Background(), `
		INSERT INTO runs (workflow_id, occurrence, status, reason, node, missing, record, started_at, finished_at)
		VALUES ($1, gen_random_uuid()::text, $2, $3, $4, $5, $6, '2026-12-15T09:00:00Z',
		        CASE WHEN $2 <> 'running' THEN timestamptz '2026-12-15T09:00:02Z' END) RETURNING id`, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return strconv.FormatInt(id, 10)
}

func TestAnOwnerReadsWhatARunDid(t *testing.T) {
	a, _ := newWorkflowsAPI(t)
	alice := a.signUp(t, "alice", true)
	w := a.create(t, alice, branching("Triage"))["id"].(string)
	id := a.record(t, w, "stopped", "node_3 needs trigger.location, which has no value in this run", "node_3", "trigger.location", `{
		"nodes": [
			{"name": "node_2", "reaction": "chat.post", "state": "done", "published": {"url": "https://secret.example.com"}},
			{"name": "node_3", "reaction": "chat.post", "branch": "then", "state": "stopped"},
			{"name": "node_3", "reaction": "chat.post", "branch": "else", "state": "skipped"}],
		"condition": {"connective": "any", "holds": true, "at": "2026-12-15T09:00:01Z",
			"comparisons": [{"key_path": "{{ trigger.title }}", "comparison": "text.contains", "holds": true}]}}`)

	_, data, errs := a.gql(t, alice, runQ, object{"id": id})
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	want := object{
		"id": id, "status": "STOPPED", "branch": "THEN",
		"startedAt": "2026-12-15T09:00:00Z", "finishedAt": "2026-12-15T09:00:02Z",
		"problem": object{"node": "node_3", "missing": "trigger.location", "message": "node_3 needs trigger.location, which has no value in this run"},
		"nodes": []any{
			object{"name": "node_2", "component": "chat.post", "branch": nil, "state": "DONE"},
			object{"name": "node_3", "component": "chat.post", "branch": "THEN", "state": "STOPPED"},
			object{"name": "node_3", "component": "chat.post", "branch": "ELSE", "state": "SKIPPED"},
		},
		"condition": object{"connective": "ANY", "holds": true, "evaluatedAt": "2026-12-15T09:00:01Z", "comparisons": []any{
			object{"keyPath": "{{ trigger.title }}", "comparison": "text.contains", "holds": true},
		}},
	}
	if got := field(t, data, "run"); !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}

	running := a.record(t, w, "running")
	_, data, _ = a.gql(t, alice, runQ, object{"id": running})
	if got := field(t, data, "run"); got["status"] != "RUNNING" || got["finishedAt"] != nil || got["problem"] != nil || got["condition"] != nil {
		t.Errorf("%v", got)
	}
}

func TestRunsAreListedNewestFirstAndOnlyToTheirOwner(t *testing.T) {
	a, _ := newWorkflowsAPI(t)
	alice, bob := a.signUp(t, "alice", true), a.signUp(t, "bob", true)
	mine := a.create(t, alice, simple("mine"))["id"].(string)
	other := a.create(t, alice, simple("other"))["id"].(string)
	var ids []string
	for range 5 {
		ids = append(ids, a.record(t, mine, "succeeded"))
	}
	a.record(t, other, "succeeded")

	list := func(token, args string) ([]string, any) {
		t.Helper()
		_, data, errs := a.gql(t, token, fmt.Sprintf(`{ runs(workflow: %s) { id } }`, args), nil)
		if len(errs) != 0 {
			return nil, code(errs)
		}
		got := []string{}
		for _, r := range data["runs"].([]any) {
			got = append(got, r.(object)["id"].(string))
		}
		return got, nil
	}
	for _, c := range []struct {
		token, args string
		want        []string
		refused     any
	}{
		{alice, mine, []string{ids[4], ids[3], ids[2], ids[1], ids[0]}, nil},
		{alice, mine + ", first: 2", []string{ids[4], ids[3]}, nil},
		{alice, mine + ", first: 2, before: " + ids[3], []string{ids[2], ids[1]}, nil},
		{alice, mine + ", first: 100, before: " + ids[0], []string{}, nil},
		{bob, mine, []string{}, nil},
		{alice, `"nothing"`, []string{}, nil},
		{alice, mine + ", first: 0", nil, "BAD_USER_INPUT"},
		{alice, mine + ", first: 101", nil, "BAD_USER_INPUT"},
		{alice, mine + `, before: "x"`, nil, "BAD_USER_INPUT"},
		{"", mine, nil, "UNAUTHENTICATED"},
	} {
		if got, refused := list(c.token, c.args); !reflect.DeepEqual(got, c.want) || refused != c.refused {
			t.Errorf("runs(workflow: %s) = %v, %v; want %v, %v", c.args, got, refused, c.want, c.refused)
		}
	}

	for _, id := range []string{ids[0], "x"} {
		if _, data, errs := a.gql(t, bob, runQ, object{"id": id}); len(errs) != 0 || data["run"] != nil {
			t.Errorf("bob reads run %s: %v %v", id, data, errs)
		}
	}
	if _, _, errs := a.gql(t, "", runQ, object{"id": ids[0]}); code(errs) != "UNAUTHENTICATED" {
		t.Errorf("a stranger reads a run: %v", errs)
	}
}

// The web client lists workflows eight at a time, with their steps and last run.
const overviewQ = `{ workflows(first: 8) {
	__typename id name enabled lastCheckedAt
	trigger { __typename component }
	reactions { __typename component branch }
	condition { __typename connective comparisons { __typename keyPath comparison value } }
	lastRun { __typename id status startedAt branch }
} }`

func TestAListShowsTheNewestRunOfEachWorkflowInOneQuery(t *testing.T) {
	a, log := newWorkflowsAPI(t)
	alice := a.signUp(t, "alice", true)
	ran := a.create(t, alice, branching("ran"))["id"].(string)
	never := a.create(t, alice, simple("never"))["id"].(string)
	a.record(t, ran, "succeeded")
	newest := a.record(t, ran, "succeeded", nil, nil, nil, `{"condition": {"connective": "all", "holds": false}}`)

	before := log.count("ListLastRuns")
	_, data, errs := a.gql(t, alice, overviewQ, nil)
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	got := map[string]any{}
	for _, w := range data["workflows"].([]any) {
		got[w.(object)["id"].(string)] = w.(object)["lastRun"]
	}
	want := map[string]any{never: nil, ran: object{
		"__typename": "Run", "id": newest, "status": "SUCCEEDED", "startedAt": "2026-12-15T09:00:00Z", "branch": "ELSE",
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
	if n := log.count("ListLastRuns") - before; n != 1 {
		t.Errorf("%d queries for the last run of two workflows", n)
	}
}

func TestTheLargestRunIsReadWithinTheCostLimit(t *testing.T) {
	a, _ := newWorkflowsAPI(t)
	alice := a.signUp(t, "alice", true)
	w := a.create(t, alice, simple("Largest"))["id"].(string)
	nodes := make([]string, workflow.MaxNodes-1)
	for i := range nodes {
		nodes[i] = fmt.Sprintf(`{"name": "node_%d", "reaction": "chat.post", "state": "done"}`, i+2)
	}
	id := a.record(t, w, "succeeded", nil, nil, nil, `{"nodes": [`+strings.Join(nodes, ",")+`]}`)
	_, data, errs := a.gql(t, alice, runQ, object{"id": id})
	if len(errs) != 0 || len(field(t, data, "run")["nodes"].([]any)) != len(nodes) {
		t.Fatalf("%v %v", data, errs)
	}
	page := `{ runs(workflow: ` + w + `, first: 100) { id status startedAt finishedAt branch problem { node missing } } }`
	if _, _, errs := a.gql(t, alice, page, nil); len(errs) != 0 {
		t.Errorf("a full page without its details: %v", errs)
	}
	if _, _, errs := a.gql(t, alice, `{ runs(workflow: `+w+`, first: 100) { nodes { name state } } }`, nil); code(errs) != "COMPLEXITY_LIMIT_EXCEEDED" {
		t.Errorf("a full page with every node: %v", errs)
	}
}
