package workflow_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"area/server/catalogue"
	"area/server/workflow"
)

func TestANameIsNeededAndBounded(t *testing.T) {
	for name, want := range map[string][]string{
		"Triage":                 nil,
		strings.Repeat("é", 100): nil,
		"":                       {"name_required name"},
		strings.Repeat("é", 101): {"name_too_long name"},
		"a\x00b":                 {"invalid_character name"},
	} {
		if got := rejections(workflow.CheckName(name)); !reflect.DeepEqual(got, want) {
			t.Errorf("CheckName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestALookedUpChoiceKeepsItsLabel(t *testing.T) {
	channels := func(context.Context, catalogue.LookupQuery) ([]catalogue.Option, error) { return nil, nil }
	reg, err := catalogue.New(service("chat",
		[]catalogue.Action{action("chat.mentioned", nil)},
		[]catalogue.REAction{reaction("chat.post", []catalogue.Param{
			{ID: "channel", Label: both("channel"), Kind: catalogue.Choice, Destination: true, Lookup: channels},
			param("message", catalogue.LongText, false, true),
		})}))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name             string
		settings, labels map[string]string
		want             []string
	}{
		{"with its label", settings{"channel": "42"}, settings{"channel": "team / #dev"}, nil},
		{"not chosen yet", settings{"channel": ""}, nil, nil},
		{"without a label", settings{"channel": "42"}, nil, []string{"label_required reactions[0].channel"}},
		{"a NUL in the label", settings{"channel": "42"}, settings{"channel": "a\x00b"}, []string{"invalid_character reactions[0].channel"}},
		{"a NUL in a value", settings{"message": "a\x00b"}, nil, []string{"invalid_character reactions[0].message"}},
	} {
		w := workflow.Workflow{
			Trigger:   workflow.Trigger{Action: "chat.mentioned"},
			Reactions: []workflow.Reaction{{REAction: "chat.post", Settings: c.settings, Labels: c.labels}},
		}
		if got := rejections(workflow.Validate(reg, w)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
