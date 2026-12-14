package workflowstore_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"area/server/catalogue"
	"area/server/db/store"
	"area/server/internal/dbtest"
	"area/server/workflow"
	"area/server/workflowstore"
)

func newStore(t *testing.T) (*workflowstore.Service, func(email string) int64) {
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
			ID: "chat.post", Name: l("Post"), Description: l("Post"),
			Params: []catalogue.Param{
				{ID: "channel", Label: l("Channel"), Kind: catalogue.Choice, Destination: true, Lookup: channels},
				{ID: "message", Label: l("Message"), Kind: catalogue.LongText, KeyPaths: true},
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
	return workflowstore.New(pool, reg), account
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
