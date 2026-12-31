package engine_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"

	"area/server/connectors"
	"area/server/engine"
	"area/server/workflow"
)

type fake struct {
	calls   []connectors.Call
	publish map[string]string
	fail    map[string]error // by the text of the call
	hang    bool
}

func (f *fake) Check(context.Context, int64, map[string]string) error { return nil }

func (f *fake) Perform(ctx context.Context, c connectors.Call) (map[string]string, error) {
	f.calls = append(f.calls, c)
	if f.hang {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return f.publish, f.fail[c.Params["text"]]
}

func (f *fake) texts() []string {
	var out []string
	for _, c := range f.calls {
		out = append(out, c.Params["text"])
	}
	return out
}

func say(text string) workflow.Reaction {
	return workflow.Reaction{REAction: "chat.say", Settings: map[string]string{"text": text}}
}

func reviewer(login string, then, otherwise []workflow.Reaction) *workflow.Condition {
	return &workflow.Condition{
		Connective:  workflow.All,
		Comparisons: []workflow.Comparison{{KeyPath: "{{ trigger.reviewer }}", Comparison: "text.equals", Value: &login}},
		Then:        then, Else: otherwise,
	}
}

func TestARunFollowsItsWorkflowToOneOfThreeOutcomes(t *testing.T) {
	event := map[string]string{"reviewer": "Ada", "title": "Fix the form"}
	for name, c := range map[string]struct {
		reactions []workflow.Reaction
		condition *workflow.Condition
		want      []string
		outcome   engine.Outcome
		record    string // "<node><branch> <state>" for each reaction
	}{
		"reactions run in order": {
			reactions: []workflow.Reaction{say("one"), say("{{ trigger.title }}")},
			want:      []string{"one", "Fix the form"},
			outcome:   engine.Outcome{Status: engine.Succeeded},
			record:    "node_2 done, node_3 done",
		},
		"the branch the condition chooses": {
			reactions: []workflow.Reaction{say("first")},
			condition: reviewer("ada", []workflow.Reaction{say("then")}, []workflow.Reaction{say("else")}),
			want:      []string{"first", "then"},
			outcome:   engine.Outcome{Status: engine.Succeeded},
			record:    "node_2 done, node_3 then done, node_3 else skipped",
		},
		"an empty branch": {
			condition: reviewer("grace", []workflow.Reaction{say("then")}, nil),
			outcome:   engine.Outcome{Status: engine.Succeeded},
			record:    "node_2 then skipped",
		},
		"a branch reads what the nodes before the condition published": {
			reactions: []workflow.Reaction{say("first")},
			condition: reviewer("ada", []workflow.Reaction{say("{{ node_2.id }}"), say("{{ node_3.id }}")}, nil),
			want:      []string{"first", "m1", "m1"},
			outcome:   engine.Outcome{Status: engine.Succeeded},
			record:    "node_2 done, node_3 then done, node_4 then done",
		},
		"a failure ends the run": {
			reactions: []workflow.Reaction{say("one"), say("boom"), say("never")},
			condition: reviewer("ada", []workflow.Reaction{say("never")}, nil),
			want:      []string{"one", "boom"},
			outcome:   engine.Outcome{Status: engine.Failed, Node: "node_3", Reason: "node_3: the service did not perform chat.say"},
			record:    "node_2 done, node_3 failed, node_4 not_reached, node_5 then not_reached",
		},
		"a refused setting is told to the owner": {
			reactions: []workflow.Reaction{say("refused")},
			want:      []string{"refused"},
			outcome:   engine.Outcome{Status: engine.Failed, Node: "node_2", Reason: "node_2: text: too rude"},
			record:    "node_2 failed",
		},
		"a missing value stops the run before the reaction": {
			reactions: []workflow.Reaction{say("one"), say("at {{ trigger.location }}"), say("never")},
			want:      []string{"one"},
			outcome: engine.Outcome{
				Status: engine.Stopped, Node: "node_3", Missing: "trigger.location",
				Reason: "node_3 needs trigger.location, which has no value in this run",
			},
			record: "node_2 done, node_3 stopped, node_4 not_reached",
		},
		"a reaction nobody performs": {
			reactions: []workflow.Reaction{{REAction: "chat.unknown"}},
			outcome:   engine.Outcome{Status: engine.Failed, Node: "node_2", Reason: "node_2: the service did not perform chat.unknown"},
			record:    "node_2 failed",
		},
	} {
		t.Run(name, func(t *testing.T) {
			chat := &fake{publish: map[string]string{"id": "m1"}, fail: map[string]error{
				"boom":    errors.New("500 with a secret"),
				"refused": &connectors.ParamError{Param: "text", Message: "too rude"},
			}}
			logs := &bytes.Buffer{}
			e := engine.Engine{REActions: map[string]connectors.REAction{"chat.say": chat}, Log: slog.New(slog.NewTextHandler(logs, nil))}
			got, record, err := e.Execute(context.Background(), engine.Run{
				ID: 7, Owner: 3, Trigger: event, Workflow: workflow.Workflow{Reactions: c.reactions, Condition: c.condition},
			})
			if err != nil || got != c.outcome {
				t.Errorf("got %+v, %v; want %+v", got, err, c.outcome)
			}
			if states(record) != c.record {
				t.Errorf("recorded %s, want %s", states(record), c.record)
			}
			if !reflect.DeepEqual(chat.texts(), c.want) {
				t.Errorf("performed %q, want %q", chat.texts(), c.want)
			}
			if got.Status == engine.Failed && !strings.Contains(logs.String(), "run=7") {
				t.Errorf("the failure is not logged: %s", logs)
			}
		})
	}
}

func states(r engine.Record) string {
	var out []string
	for _, n := range r.Nodes {
		out = append(out, strings.Join(strings.Fields(n.Name+" "+string(n.Branch)+" "+string(n.State)), " "))
	}
	return strings.Join(out, ", ")
}

func TestTheConditionIsRecordedWithoutTheValuesItCompared(t *testing.T) {
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.FixedZone("CET", 3600))
	c := reviewer("secret-login", []workflow.Reaction{say("then")}, nil)
	c.Connective = workflow.Any
	c.Comparisons = append(c.Comparisons, workflow.Comparison{KeyPath: "{{ trigger.reviewer }}", Comparison: "any.is_present"})
	e := engine.Engine{REActions: map[string]connectors.REAction{"chat.say": &fake{}}, Now: func() time.Time { return now }}
	_, record, err := e.Execute(context.Background(), engine.Run{
		Trigger: map[string]string{"reviewer": "secret-reviewer"}, Workflow: workflow.Workflow{Condition: c},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &engine.Condition{Connective: workflow.Any, Holds: true, At: now.UTC(), Comparisons: []engine.Comparison{
		{KeyPath: "{{ trigger.reviewer }}", Comparison: "text.equals", Holds: false},
		{KeyPath: "{{ trigger.reviewer }}", Comparison: "any.is_present", Holds: true},
	}}
	if !reflect.DeepEqual(record.Condition, want) {
		t.Errorf("%+v", record.Condition)
	}
	saved, _ := json.Marshal(record)
	if strings.Contains(string(saved), "secret") {
		t.Errorf("a compared value is recorded: %s", saved)
	}
}

func TestAnInterruptedRunGoesOnAfterWhatItSaved(t *testing.T) {
	w := workflow.Workflow{
		Reactions: []workflow.Reaction{say("first")},
		Condition: reviewer("ada", []workflow.Reaction{say("{{ node_2.id }}"), say("last {{ node_3.id }}")}, []workflow.Reaction{say("else")}),
	}
	chat := &fake{publish: map[string]string{"id": "m1"}}
	e := engine.Engine{REActions: map[string]connectors.REAction{"chat.say": chat}}
	ctx, cancel := context.WithCancel(context.Background())
	var saved []byte
	r := engine.Run{ID: 7, Trigger: map[string]string{"reviewer": "ada"}, Workflow: w}
	r.Save = func(_ context.Context, record engine.Record) error {
		saved, _ = json.Marshal(record)
		if len(chat.calls) == 2 {
			chat.hang = true
			cancel()
		}
		return nil
	}
	if _, _, err := e.Execute(ctx, r); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}

	chat.hang, chat.calls = false, nil
	if err := json.Unmarshal(saved, &r.Record); err != nil {
		t.Fatal(err)
	}
	// The branch was chosen before the interruption, so it is not chosen again.
	r.Trigger = map[string]string{"reviewer": "grace"}
	got, record, err := e.Execute(context.Background(), r)
	if err != nil || got.Status != engine.Succeeded {
		t.Fatalf("%+v, %v", got, err)
	}
	if want := []string{"last m1"}; !reflect.DeepEqual(chat.texts(), want) {
		t.Errorf("performed %q, want %q", chat.texts(), want)
	}
	if want := "node_2 done, node_3 then done, node_4 then done, node_3 else skipped"; states(record) != want {
		t.Errorf("recorded %s, want %s", states(record), want)
	}

	r.Workflow.Reactions = append(r.Workflow.Reactions, say("new"))
	if got, _, err := e.Execute(context.Background(), r); err != nil || got != engine.Changed {
		t.Errorf("a record of other nodes: %+v, %v", got, err)
	}
}

func TestARunIsLeftUnfinishedWhenItCannotBeSaved(t *testing.T) {
	full := errors.New("the disk is full")
	e := engine.Engine{REActions: map[string]connectors.REAction{"chat.say": &fake{}}}
	_, _, err := e.Execute(context.Background(), engine.Run{
		Workflow: workflow.Workflow{Reactions: []workflow.Reaction{say("a")}},
		Save:     func(context.Context, engine.Record) error { return full },
	})
	if !errors.Is(err, full) {
		t.Errorf("got %v", err)
	}
}

func TestEachReactionKeepsItsKeyAcrossAttempts(t *testing.T) {
	chat := &fake{}
	e := engine.Engine{REActions: map[string]connectors.REAction{"chat.say": chat}}
	r := engine.Run{ID: 7, Owner: 3, Workflow: workflow.Workflow{Reactions: []workflow.Reaction{say("a"), say("b")}}}
	for range 2 {
		if _, _, err := e.Execute(context.Background(), r); err != nil {
			t.Fatal(err)
		}
	}
	a, b, again := chat.calls[0], chat.calls[1], chat.calls[2]
	if a.Owner != 3 || a.Key == "" || a.Key == b.Key || a.Key != again.Key {
		t.Fatalf("%+v", chat.calls)
	}
}

func TestAReactionThatHangsFailsTheRunButAnInterruptionLeavesItUnfinished(t *testing.T) {
	quiet := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	e := engine.Engine{REActions: map[string]connectors.REAction{"chat.say": &fake{hang: true}}, Timeout: 20 * time.Millisecond, Log: quiet}
	r := engine.Run{Workflow: workflow.Workflow{Reactions: []workflow.Reaction{say("a")}}}

	if got, _, err := e.Execute(context.Background(), r); err != nil || got.Status != engine.Failed {
		t.Errorf("a service that hangs: %+v, %v", got, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got, _, err := e.Execute(ctx, r); !errors.Is(err, context.Canceled) || got != (engine.Outcome{}) {
		t.Errorf("an interrupted run: %+v, %v", got, err)
	}
}
