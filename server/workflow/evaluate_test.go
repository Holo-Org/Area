package workflow_test

import (
	"maps"
	"testing"

	"area/server/workflow"
)

func values() workflow.Values {
	return workflow.Values{
		"trigger": {"title": "Fix {{ trigger.url }}", "url": "https://example.com/1", "author": "Ada", "empty": ""},
		"node_2":  {"url": "https://example.com/2"},
	}
}

func TestRenderSubstitutesOnceAndTreatsAMissingValueAsTheReferenceAsks(t *testing.T) {
	for name, c := range map[string]struct {
		in      settings
		want    settings
		missing string
	}{
		"plain text":                       {in: settings{"a": "hello"}, want: settings{"a": "hello"}},
		"several key paths":                {in: settings{"a": "{{ trigger.author }}: {{node_2.url}}"}, want: settings{"a": "Ada: https://example.com/2"}},
		"a value is never expanded again":  {in: settings{"a": "{{ trigger.title }}"}, want: settings{"a": "Fix {{ trigger.url }}"}},
		"an empty value is present":        {in: settings{"a": "[{{ trigger.empty }}]"}, want: settings{"a": "[]"}},
		"a strict reference stops":         {in: settings{"a": "at {{ trigger.location }}"}, missing: "trigger.location"},
		"an unknown node stops":            {in: settings{"a": "{{ node_9.url }}"}, missing: "node_9.url"},
		"the first missing one is told":    {in: settings{"b": "{{ trigger.b }}", "a": "{{ trigger.a }}"}, missing: "trigger.a"},
		"an optional one in a text":        {in: settings{"a": "at {{ trigger.location? }}."}, want: settings{"a": "at ."}},
		"an optional one alone":            {in: settings{"a": "{{ trigger.location? }}", "b": "x"}, want: settings{"b": "x"}},
		"an optional one that has a value": {in: settings{"a": "{{ trigger.author? }}"}, want: settings{"a": "Ada"}},
	} {
		t.Run(name, func(t *testing.T) {
			got, missing, err := workflow.Render(c.in, values())
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case c.missing != "":
				if missing == nil || missing.String() != c.missing {
					t.Fatalf("missing = %v, want %s", missing, c.missing)
				}
			case missing != nil:
				t.Fatalf("missing = %v", missing)
			case !maps.Equal(got, c.want):
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestComparisonsIgnoreCaseAndFollowTheRuleOfMissingValues(t *testing.T) {
	type expected struct{ same, other, missing bool }
	cases := map[string]struct {
		value *string
		expected
	}{
		"text.equals":              {ptr("ADA lovelace"), expected{true, false, false}},
		"text.does_not_equal":      {ptr("ADA lovelace"), expected{false, true, true}},
		"text.contains":            {ptr("a LOVE"), expected{true, false, false}},
		"text.does_not_contain":    {ptr("a LOVE"), expected{false, true, true}},
		"text.starts_with":         {ptr("aDa"), expected{true, false, false}},
		"text.does_not_start_with": {ptr("aDa"), expected{false, true, true}},
		"text.ends_with":           {ptr("LACE"), expected{true, false, false}},
		"text.does_not_end_with":   {ptr("LACE"), expected{false, true, true}},
		"any.is_present":           {nil, expected{true, true, false}},
		"any.is_absent":            {nil, expected{false, false, true}},
	}
	for _, declared := range registry(t).Comparisons() {
		if _, ok := cases[declared.ID]; !ok {
			t.Errorf("%s is declared and has no case here", declared.ID)
		}
	}
	for id, c := range cases {
		holds := func(v map[string]string) bool {
			condition := workflow.Condition{Connective: workflow.All, Comparisons: []workflow.Comparison{
				{KeyPath: "{{ trigger.author }}", Comparison: id, Value: c.value},
			}}
			_, ok := condition.Evaluate(workflow.Values{"trigger": v})
			return ok
		}
		got := expected{
			same:    holds(map[string]string{"author": "Ada Lovelace"}),
			other:   holds(map[string]string{"author": "Grace Hopper"}),
			missing: holds(nil),
		}
		if got != c.expected {
			t.Errorf("%s: got %+v, want %+v", id, got, c.expected)
		}
	}
}

func TestTextIsCaseFoldedAndNothingElse(t *testing.T) {
	for _, c := range []struct {
		actual, expected string
		equal            bool
	}{
		{"STRASSE", "straße", true},
		{"ΣΊΣΥΦΟΣ", "σίσυφος", true},
		{"été", "ete", false},
		{" ada", "ada", false},
	} {
		condition := workflow.Condition{Connective: workflow.All, Comparisons: []workflow.Comparison{equals("{{ trigger.x }}", c.expected)}}
		if _, got := condition.Evaluate(workflow.Values{"trigger": {"x": c.actual}}); got != c.equal {
			t.Errorf("%q equals %q: got %v", c.actual, c.expected, got)
		}
	}
}

func TestTheConnectiveJoinsEveryComparison(t *testing.T) {
	yes, no := present("{{ trigger.author }}"), present("{{ trigger.location }}")
	for _, c := range []struct {
		connective  workflow.Connective
		comparisons []workflow.Comparison
		want        bool
	}{
		{workflow.All, []workflow.Comparison{yes, yes}, true},
		{workflow.All, []workflow.Comparison{yes, no}, false},
		{workflow.Any, []workflow.Comparison{no, yes}, true},
		{workflow.Any, []workflow.Comparison{no, no}, false},
	} {
		results, got := workflow.Condition{Connective: c.connective, Comparisons: c.comparisons}.Evaluate(values())
		if got != c.want || len(results) != len(c.comparisons) {
			t.Errorf("%s %v: got %v %v", c.connective, c.comparisons, results, got)
		}
	}
}
