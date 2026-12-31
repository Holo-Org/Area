package engine_test

import (
	"bytes"
	"context"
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
	}{
		"reactions run in order": {
			reactions: []workflow.Reaction{say("one"), say("{{ trigger.title }}")},
			want:      []string{"one", "Fix the form"},
			outcome:   engine.Outcome{Status: engine.Succeeded},
		},
		"the branch the condition chooses": {
			reactions: []workflow.Reaction{say("first")},
			condition: reviewer("ada", []workflow.Reaction{say("then")}, []workflow.Reaction{say("else")}),
			want:      []string{"first", "then"},
			outcome:   engine.Outcome{Status: engine.Succeeded},
		},
		"an empty branch": {
			condition: reviewer("grace", []workflow.Reaction{say("then")}, nil),
			outcome:   engine.Outcome{Status: engine.Succeeded},
		},
		"a branch reads what the nodes before the condition published": {
			reactions: []workflow.Reaction{say("first")},
			condition: reviewer("ada", []workflow.Reaction{say("{{ node_2.id }}"), say("{{ node_3.id }}")}, nil),
			want:      []string{"first", "m1", "m1"},
			outcome:   engine.Outcome{Status: engine.Succeeded},
		},
		"a failure ends the run": {
			reactions: []workflow.Reaction{say("one"), say("boom"), say("never")},
			want:      []string{"one", "boom"},
			outcome:   engine.Outcome{Status: engine.Failed, Reason: "node_3: the service did not perform chat.say"},
		},
		"a refused setting is told to the owner": {
			reactions: []workflow.Reaction{say("refused")},
			want:      []string{"refused"},
			outcome:   engine.Outcome{Status: engine.Failed, Reason: "node_2: text: too rude"},
		},
		"a missing value stops the run before the reaction": {
			reactions: []workflow.Reaction{say("one"), say("at {{ trigger.location }}"), say("never")},
			want:      []string{"one"},
			outcome:   engine.Outcome{Status: engine.Stopped, Reason: "node_3 needs trigger.location, which has no value in this run"},
		},
		"a reaction nobody performs": {
			reactions: []workflow.Reaction{{REAction: "chat.unknown"}},
			outcome:   engine.Outcome{Status: engine.Failed, Reason: "node_2: the service did not perform chat.unknown"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			chat := &fake{publish: map[string]string{"id": "m1"}, fail: map[string]error{
				"boom":    errors.New("500 with a secret"),
				"refused": &connectors.ParamError{Param: "text", Message: "too rude"},
			}}
			logs := &bytes.Buffer{}
			e := engine.Engine{REActions: map[string]connectors.REAction{"chat.say": chat}, Log: slog.New(slog.NewTextHandler(logs, nil))}
			got, err := e.Execute(context.Background(), engine.Run{
				ID: 7, Owner: 3, Trigger: event, Workflow: workflow.Workflow{Reactions: c.reactions, Condition: c.condition},
			})
			if err != nil || got != c.outcome {
				t.Errorf("got %+v, %v; want %+v", got, err, c.outcome)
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

func TestEachReactionKeepsItsKeyAcrossAttempts(t *testing.T) {
	chat := &fake{}
	e := engine.Engine{REActions: map[string]connectors.REAction{"chat.say": chat}}
	r := engine.Run{ID: 7, Owner: 3, Workflow: workflow.Workflow{Reactions: []workflow.Reaction{say("a"), say("b")}}}
	for range 2 {
		if _, err := e.Execute(context.Background(), r); err != nil {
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

	if got, err := e.Execute(context.Background(), r); err != nil || got.Status != engine.Failed {
		t.Errorf("a service that hangs: %+v, %v", got, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got, err := e.Execute(ctx, r); !errors.Is(err, context.Canceled) || got != (engine.Outcome{}) {
		t.Errorf("an interrupted run: %+v, %v", got, err)
	}
}
