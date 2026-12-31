package workflowstore_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"area/server/catalogue"
	"area/server/connectors"
	"area/server/db/store"
	"area/server/internal/dbtest"
	"area/server/workflow"
	"area/server/workflowstore"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newStore(t *testing.T) (*workflowstore.Service, func(email string) int64) {
	t.Helper()
	return newStoreChecking(t, nil)
}

// newStoreChecking is newStore with check as the Check of chat.post.
func newStoreChecking(t *testing.T, check catalogue.Check) (*workflowstore.Service, func(email string) int64) {
	t.Helper()
	s, account, _ := newStoreOn(t, check)
	return s, account
}

// newStoreOn is newStoreChecking with the pool the store works on.
func newStoreOn(t *testing.T, check catalogue.Check) (*workflowstore.Service, func(email string) int64, *pgxpool.Pool) {
	t.Helper()
	l := catalogue.Verbatim
	channels := func(context.Context, catalogue.LookupQuery) ([]catalogue.Option, error) { return nil, nil }
	reg, err := catalogue.New(catalogue.Service{
		ID: "chat", Name: l("Chat"), Description: l("Chat"),
		Actions: []catalogue.Action{{
			ID: "chat.mentioned", Name: l("Mentioned"), Description: l("Mentioned"),
			Params: []catalogue.Param{{ID: "room", Label: l("Room"), Kind: catalogue.Text}},
			Keys:   []catalogue.Key{{ID: "title", Label: l("Title"), Kind: catalogue.Text, Presence: catalogue.Always}},
		}},
		REActions: []catalogue.REAction{{
			ID: "chat.post", Name: l("Post"), Description: l("Post"), Check: check,
			Params: []catalogue.Param{
				{ID: "channel", Label: l("Channel"), Kind: catalogue.Choice, Destination: true, Lookup: channels},
				{ID: "message", Label: l("Message"), Kind: catalogue.LongText, Required: true, KeyPaths: true},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	pool := dbtest.New(t)
	account := func(email string) int64 {
		a, err := store.New(pool).CreateAccount(context.Background(), store.CreateAccountParams{Email: email})
		if err != nil {
			t.Fatal(err)
		}
		return a.ID
	}
	return workflowstore.New(pool, reg), account, pool
}

func post(message string) workflow.Reaction {
	return workflow.Reaction{
		REAction: "chat.post",
		Settings: map[string]string{"channel": "42", "message": message},
		Labels:   map[string]string{"channel": "team / #dev"},
	}
}

func trigger() workflow.Trigger {
	return workflow.Trigger{Action: "chat.mentioned", Settings: map[string]string{"room": "area"}, Labels: map[string]string{}}
}

func branching() workflow.Workflow {
	value := "bug"
	return workflow.Workflow{
		Trigger:   trigger(),
		Reactions: []workflow.Reaction{post("first"), post("second")},
		Condition: &workflow.Condition{
			Connective:  workflow.Any,
			Comparisons: []workflow.Comparison{{KeyPath: "{{ trigger.title }}", Comparison: "text.contains", Value: &value}},
			Then:        []workflow.Reaction{post("then 1"), post("then 2")},
			Else:        []workflow.Reaction{post("else 1")},
		},
	}
}

func read(t *testing.T, s *workflowstore.Service, id int64) workflow.Workflow {
	t.Helper()
	nodes, err := s.Nodes(context.Background(), []int64{id})
	if err != nil {
		t.Fatal(err)
	}
	w, err := workflowstore.Decode(nodes[id])
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestAWorkflowIsReadAsItWasSaved(t *testing.T) {
	s, account := newStore(t)
	ctx := context.Background()
	alice := account("alice@example.com")

	saved, err := s.Create(ctx, alice, workflowstore.Draft{Name: "  Triage  ", Workflow: branching()})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Name != "Triage" || saved.Enabled {
		t.Fatalf("%+v", saved)
	}
	if got := read(t, s, saved.ID); !reflect.DeepEqual(got, branching()) {
		t.Fatalf("read %+v\nsaved %+v", got, branching())
	}

	second := post("only")
	second.Labels["message"] = "not a looked-up choice"
	replacement := workflow.Workflow{Trigger: trigger(), Reactions: []workflow.Reaction{second}}
	renamed, err := s.Update(ctx, alice, saved.ID, workflowstore.Draft{Name: "Renamed", Workflow: replacement})
	if err != nil {
		t.Fatal(err)
	}
	if renamed.Name != "Renamed" || renamed.Enabled {
		t.Fatalf("%+v", renamed)
	}
	want := workflow.Workflow{Trigger: trigger(), Reactions: []workflow.Reaction{post("only")}}
	if got := read(t, s, saved.ID); !reflect.DeepEqual(got, want) {
		t.Fatalf("read %+v\nwant %+v", got, want)
	}
}

func TestEnablingAgainForgetsWhereTheHookWas(t *testing.T) {
	s, account, pool := newStoreOn(t, nil)
	ctx := context.Background()
	alice := account("alice@example.com")
	saved, err := s.Create(ctx, alice, workflowstore.Draft{Name: "w", Workflow: branching()})
	if err != nil {
		t.Fatal(err)
	}
	hook := func() {
		t.Helper()
		if _, err := pool.Exec(ctx, `INSERT INTO hooks (workflow_id, cursor, floor, polled_at) VALUES ($1, 'c', 'c', now())`, saved.ID); err != nil {
			t.Fatal(err)
		}
	}
	checked := func() int {
		t.Helper()
		at, err := s.LastChecked(ctx, []int64{saved.ID})
		if err != nil {
			t.Fatal(err)
		}
		return len(at)
	}
	set := func(change func(context.Context, int64, int64) (store.Workflow, error)) {
		t.Helper()
		if _, err := change(ctx, alice, saved.ID); err != nil {
			t.Fatal(err)
		}
	}

	set(s.Enable)
	hook()
	set(s.Enable)
	if checked() != 1 {
		t.Error("enabling an enabled workflow lost its hook")
	}
	set(s.Disable)
	if checked() != 0 {
		t.Error("a disabled workflow keeps its hook")
	}
	hook()
	set(s.Enable)
	if checked() != 0 {
		t.Error("the hook created while it was disabled outlived it")
	}

	got, err := s.Get(ctx, alice, saved.ID)
	if err != nil || !got.UpdatedAt.Time.Equal(saved.UpdatedAt.Time) {
		t.Errorf("enabling counts as a save: %v, %v", got.UpdatedAt, err)
	}
}

func TestTheServiceOfEachNodeIsAskedBeforeItIsEnabled(t *testing.T) {
	var refuse bool
	s, account := newStoreChecking(t, func(context.Context, int64, map[string]string) error {
		if refuse {
			return &connectors.ParamError{Param: "channel", Message: "the channel is gone"}
		}
		return errors.New("the service does not answer")
	})
	ctx := context.Background()
	alice := account("alice@example.com")
	saved, err := s.Create(ctx, alice, workflowstore.Draft{Name: "w", Workflow: workflow.Workflow{Trigger: trigger(), Reactions: []workflow.Reaction{post("a")}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Enable(ctx, alice, saved.ID); err != nil {
		t.Errorf("a service that cannot tell stops it: %v", err)
	}
	if _, err := s.Disable(ctx, alice, saved.ID); err != nil {
		t.Fatal(err)
	}
	refuse = true
	var refused workflow.Errors
	if _, err := s.Enable(ctx, alice, saved.ID); !errors.As(err, &refused) || refused[0].Code != workflow.SettingRefused || refused[0].Path != "reactions[0].channel" {
		t.Errorf("got %v", err)
	}
	if got, _ := s.Get(ctx, alice, saved.ID); got.Enabled {
		t.Error("it is enabled all the same")
	}
}

func TestTheServiceOfEachFilledNodeChecksItsSettingsAtSave(t *testing.T) {
	var asked []string
	check := func(_ context.Context, owner int64, settings map[string]string) error {
		asked = append(asked, fmt.Sprintf("%d %s", owner, settings["message"]))
		switch settings["channel"] {
		case "7":
			return &connectors.ParamError{Param: "channel", Message: "you cannot write in this channel"}
		case "down":
			return errors.New("the service does not answer")
		}
		return nil
	}
	s, account := newStoreChecking(t, check)
	ctx := context.Background()
	alice := account("alice@example.com")
	in := func(channel, message string) workflow.Reaction {
		r := post(message)
		r.Settings["channel"] = channel
		return r
	}

	w := branching()
	w.Reactions = []workflow.Reaction{in("42", "fine"), in("7", "refused"), in("7", "")}
	w.Condition.Else = []workflow.Reaction{in("down", "unknown")}
	_, err := s.Create(ctx, alice, workflowstore.Draft{Name: "Checked", Workflow: w})
	var errs workflow.Errors
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0] != (workflow.Error{
		Code: workflow.SettingRefused, Path: "reactions[1].channel", Message: "you cannot write in this channel",
	}) {
		t.Fatalf("Create = %v, want one refusal of reactions[1].channel", err)
	}
	want := fmt.Sprintf("%[1]d fine,%[1]d refused,%[1]d then 1,%[1]d then 2,%[1]d unknown", alice)
	if got := strings.Join(asked, ","); got != want {
		t.Errorf("asked %s\nwant  %s: every filled node, as its owner, and no half-filled one", got, want)
	}

	w.Reactions = w.Reactions[:1]
	if _, err := s.Create(ctx, alice, workflowstore.Draft{Name: "Saved", Workflow: w}); err != nil {
		t.Errorf("a service that cannot tell refused the save: %v", err)
	}
}

func TestAWorkflowIsItsOwnersOnly(t *testing.T) {
	s, account := newStore(t)
	ctx := context.Background()
	alice, bob := account("alice@example.com"), account("bob@example.com")
	draft := workflowstore.Draft{Name: "Alice's", Workflow: branching()}
	var ids []int64
	for range 3 {
		w, err := s.Create(ctx, alice, draft)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, w.ID)
	}

	if _, err := s.Get(ctx, bob, ids[0]); !errors.Is(err, workflowstore.ErrNotFound) {
		t.Fatalf("Get by another account: %v", err)
	}
	if _, err := s.Update(ctx, bob, ids[0], workflowstore.Draft{Name: "Bob's", Workflow: branching()}); !errors.Is(err, workflowstore.ErrNotFound) {
		t.Fatalf("Update by another account: %v", err)
	}
	if w, err := s.Get(ctx, alice, ids[0]); err != nil || w.Name != "Alice's" {
		t.Fatalf("%+v %v", w, err)
	}
	if list, err := s.List(ctx, bob, 0, 100); err != nil || len(list) != 0 {
		t.Fatalf("another account lists %+v %v", list, err)
	}
	page, err := s.List(ctx, alice, ids[0], 1)
	if err != nil || len(page) != 1 || page[0].ID != ids[1] {
		t.Fatalf("the page after %d: %+v %v", ids[0], page, err)
	}
}

func TestAnInvalidDraftIsNotSaved(t *testing.T) {
	s, account := newStore(t)
	ctx := context.Background()
	alice := account("alice@example.com")

	_, err := s.Create(ctx, alice, workflowstore.Draft{Name: " ", Workflow: workflow.Workflow{Trigger: trigger()}})
	var invalid workflow.Errors
	if !errors.As(err, &invalid) || len(invalid) != 2 {
		t.Fatalf("%v", err)
	}
	if list, err := s.List(ctx, alice, 0, 100); err != nil || len(list) != 0 {
		t.Fatalf("%+v %v", list, err)
	}
}
