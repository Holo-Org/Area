package workflow_test

import (
	"reflect"
	"strings"
	"testing"

	"area/server/workflow"
)

func rejections(errs workflow.Errors) []string {
	var got []string
	for _, e := range errs {
		got = append(got, string(e.Code)+" "+e.Path)
	}
	return got
}

func check(t *testing.T, w workflow.Workflow, want ...string) {
	t.Helper()
	got := rejections(workflow.Validate(registry(t), w))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("rejections = %q, want %q", got, want)
	}
}

func TestPersonaWorkflowsSave(t *testing.T) {
	review := workflow.Workflow{
		Trigger: workflow.Trigger{Action: "github.review_requested", Settings: settings{"repository": "area"}},
		Condition: &workflow.Condition{
			Connective:  workflow.All,
			Comparisons: []workflow.Comparison{equals("{{ trigger.reviewer }}", "matthieuschoen")},
			Then: []workflow.Reaction{
				post("{{ trigger.title }} {{ trigger.url }}"),
				post("{{ trigger.author }} is waiting"),
			},
		},
	}
	assigned := workflow.Workflow{
		Trigger: workflow.Trigger{Action: "github.issue_assigned", Settings: settings{"repository": "area"}},
		Condition: &workflow.Condition{
			Connective:  workflow.All,
			Comparisons: []workflow.Comparison{present("{{ trigger.milestone_due_on }}")},
			Then:        []workflow.Reaction{task("{{ trigger.title }}", "description", "{{ trigger.url }}", "due", "{{ trigger.milestone_due_on }}")},
			Else:        []workflow.Reaction{task("{{ trigger.title }}", "project", "To schedule")},
		},
	}
	assignedWithoutCondition := workflow.Workflow{
		Trigger:   assigned.Trigger,
		Reactions: []workflow.Reaction{task("{{ trigger.title }}", "due", "{{ trigger.milestone_due_on? }}")},
	}
	eventPreparation := workflow.Workflow{
		Trigger: workflow.Trigger{Action: "gcal.event_soon", Settings: settings{"calendar": "association"}},
		Reactions: []workflow.Reaction{
			task("Complete the run sheet", "due", "{{ trigger.start }}"),
			post("{{ trigger.title }} {{ trigger.location? }}"),
		},
	}
	invoices := workflow.Workflow{
		Trigger: workflow.Trigger{Action: "gmail.mail_received"},
		Condition: &workflow.Condition{
			Connective: workflow.Any,
			Comparisons: []workflow.Comparison{
				{KeyPath: "{{ trigger.subject }}", Comparison: "text.contains", Value: ptr("invoice")},
				{KeyPath: "{{ trigger.subject }}", Comparison: "text.contains", Value: ptr("facture")},
				{KeyPath: "{{ trigger.sender }}", Comparison: "text.contains", Value: ptr("billing@")},
			},
			Then: []workflow.Reaction{
				{REAction: "drive.upload_file", Settings: settings{"parent": "F1", "folder_name": "{{ trigger.month }} {{ trigger.sender }}", "file": "{{ trigger.attachment }}"}},
				task("pay {{ trigger.sender }} invoice"),
				post("filed: {{ node_2.url }}"),
				{REAction: "gmail.label", Settings: settings{"message": "{{ trigger.message_id }}", "label": "filed"}},
			},
			Else: []workflow.Reaction{post("not an invoice: {{ trigger.subject }}")},
		},
	}
	cases := map[string]workflow.Workflow{
		"review requested, the false branch is empty":                   review,
		"CI broken on main":                                             brokenMain(),
		"assigned issue, strict reference to a maybe key":               assigned,
		"assigned issue, optional reference, no condition":              assignedWithoutCondition,
		"event preparation, a datetime for a date and a ? in a message": eventPreparation,
		"invoices filed, four reactions":                                invoices,
	}
	for name, w := range cases {
		t.Run(name, func(t *testing.T) { check(t, w) })
	}
}

func TestKeyPaths(t *testing.T) {
	inThen := func(r ...workflow.Reaction) workflow.Workflow {
		w := brokenMain()
		w.Condition.Then = r
		return w
	}
	inElse := func(then []workflow.Reaction, els ...workflow.Reaction) workflow.Workflow {
		w := brokenMain()
		w.Condition.Then, w.Condition.Else = then, els
		return w
	}
	assigned := func(r workflow.Reaction) workflow.Workflow {
		return workflow.Workflow{
			Trigger:   workflow.Trigger{Action: "github.issue_assigned", Settings: settings{"repository": "area"}},
			Reactions: []workflow.Reaction{r},
		}
	}
	mail := func(r workflow.Reaction) workflow.Workflow {
		return workflow.Workflow{Trigger: workflow.Trigger{Action: "gmail.mail_received"}, Reactions: []workflow.Reaction{r}}
	}
	upload := func(folder, file string) workflow.Reaction {
		return workflow.Reaction{REAction: "drive.upload_file", Settings: settings{"parent": "F1", "folder_name": folder, "file": file}}
	}
	cases := []struct {
		name string
		w    workflow.Workflow
		want []string
	}{
		{"a node refers to itself", inThen(post("{{ node_2.url }}")), []string{"not_upstream then[0].content"}},
		{"a node refers to a later one", inThen(post("{{ node_3.url }}"), issue("t", "b")), []string{"not_upstream then[0].content"}},
		{"a node refers to the other branch", inElse(
			[]workflow.Reaction{issue("t", "b"), post("x")},
			post("{{ node_2.url }}")), []string{"not_upstream else[0].content"}},
		{"a reference names no node", inThen(post("{{ node_9.url }}")), []string{"not_upstream then[0].content"}},
		{"a reference names the first node, which is the trigger", inThen(post("{{ node_1.url }}")), []string{"not_upstream then[0].content"}},
		{"a key the node does not declare", inThen(post("{{ trigger.nope }}")), []string{"unknown_key then[0].content"}},
		{"a key of a reaction that does not declare it", inThen(issue("t", "b"), post("{{ node_2.title }}")), []string{"unknown_key then[1].content"}},
		{"a key path is never closed", inThen(post("{{ trigger.title")), []string{"invalid_key_path then[0].content"}},
		{"a key path without a node", inThen(post("{{ title }}")), []string{"invalid_key_path then[0].content"}},
		{"a number goes into text", assigned(task("{{ trigger.comments }}")), nil},
		{"a date goes into a date and time", assigned(task("t", "reminder", "{{ trigger.milestone_due_on }}")), []string{"kind_mismatch reactions[0].reminder"}},
		{"a date goes into a date", assigned(task("t", "due", "{{ trigger.milestone_due_on }}")), nil},
		{"text around a date", assigned(task("t", "due", "by {{ trigger.milestone_due_on }}")), []string{"kind_mismatch reactions[0].due"}},
		{"a file goes into a file parameter", mail(upload("{{ trigger.month }}", "{{ trigger.attachment }}")), nil},
		{"a file goes into text", mail(upload("{{ trigger.attachment }}", "{{ trigger.attachment }}")), []string{"kind_mismatch reactions[0].folder_name"}},
		{"a file goes into a long text", mail(workflow.Reaction{REAction: "discord.post_message", Settings: settings{"content": "{{ trigger.attachment }}"}}), []string{"kind_mismatch reactions[0].content"}},
		{"text goes into a file parameter", mail(upload("m", "{{ trigger.subject }}")), []string{"kind_mismatch reactions[0].file"}},
		{"a destination takes a key path", inThen(workflow.Reaction{REAction: "discord.post_message", Settings: settings{"channel": "{{ trigger.author }}"}}), []string{"key_path_not_accepted then[0].channel"}},
		{"a destination of another reaction takes a key path", mail(workflow.Reaction{REAction: "drive.upload_file", Settings: settings{"parent": "{{ trigger.sender }}"}}), []string{"key_path_not_accepted reactions[0].parent"}},
		{"a trigger takes a key path", workflow.Workflow{
			Trigger:   workflow.Trigger{Action: "github.ci_failing", Settings: settings{"repository": "{{ trigger.branch }}"}},
			Reactions: []workflow.Reaction{post("x")},
		}, []string{"key_path_not_accepted trigger.repository"}},
		{"a parameter that takes no key path", mail(workflow.Reaction{REAction: "gmail.label", Settings: settings{"message": "m", "label": "{{ trigger.subject }}"}}), []string{"key_path_not_accepted reactions[0].label"}},
		{"a literal in a destination", inThen(post("x")), nil},
		{"? on an optional parameter", assigned(task("t", "due", "{{ trigger.milestone_due_on? }}")), nil},
		{"? on an always published key of an optional parameter", inThen(post("{{ trigger.branch? }}")), nil},
		{"? on a required parameter", assigned(task("{{ trigger.title? }}")), []string{"optional_not_allowed reactions[0].content"}},
		{"? among text on a required parameter", assigned(task("{{ trigger.title }} {{ trigger.url? }}")), []string{"optional_not_allowed reactions[0].content"}},
		{"an unknown parameter", inThen(workflow.Reaction{REAction: "discord.post_message", Settings: settings{"colour": "red"}}), []string{"unknown_parameter then[0].colour"}},
		{"an unknown reaction", inThen(workflow.Reaction{REAction: "discord.nothing"}), []string{"unknown_component then[0]"}},
		{"an action used as a reaction", inThen(workflow.Reaction{REAction: "github.ci_failing"}), []string{"unknown_component then[0]"}},
		{"later references to an unknown reaction are not checked", inThen(workflow.Reaction{REAction: "discord.nothing"}, post("{{ node_2.anything }}")), []string{"unknown_component then[0]"}},
		{"an unknown trigger", workflow.Workflow{Trigger: workflow.Trigger{Action: "github.nothing"}, Reactions: []workflow.Reaction{post("{{ trigger.title }}")}}, []string{"unknown_component trigger"}},
		{"a reaction before the condition publishes for the branches", func() workflow.Workflow {
			w := brokenMain()
			w.Reactions = []workflow.Reaction{issue("t", "b")}
			w.Condition.Then = []workflow.Reaction{post("{{ node_2.url }}")}
			w.Condition.Else = []workflow.Reaction{post("{{ node_2.url }} {{ node_3.url }}")}
			return w
		}(), []string{"not_upstream else[0].content"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { check(t, c.w, c.want...) })
	}
}

func TestCondition(t *testing.T) {
	with := func(c workflow.Condition) workflow.Workflow {
		w := brokenMain()
		c.Then, c.Else = w.Condition.Then, w.Condition.Else
		w.Condition = &c
		return w
	}
	many := func(n int) []workflow.Comparison {
		var cs []workflow.Comparison
		for i := 0; i < n; i++ {
			cs = append(cs, equals("{{ trigger.branch }}", "main"))
		}
		return cs
	}
	one := func(c workflow.Comparison) workflow.Workflow {
		return with(workflow.Condition{Connective: workflow.Any, Comparisons: []workflow.Comparison{c}})
	}
	const at = "condition.comparisons[0]"
	cases := []struct {
		name string
		w    workflow.Workflow
		want []string
	}{
		{"one comparison", with(workflow.Condition{Connective: workflow.All, Comparisons: many(1)}), nil},
		{"ten comparisons", with(workflow.Condition{Connective: workflow.Any, Comparisons: many(10)}), nil},
		{"no comparison", with(workflow.Condition{Connective: workflow.All}), []string{"comparison_count condition"}},
		{"eleven comparisons", with(workflow.Condition{Connective: workflow.All, Comparisons: many(11)}), []string{"comparison_count condition"}},
		{"no connective", with(workflow.Condition{Comparisons: many(1)}), []string{"unknown_connective condition"}},
		{"another connective", with(workflow.Condition{Connective: "xor", Comparisons: many(1)}), []string{"unknown_connective condition"}},
		{"text around the left side", one(equals("branch {{ trigger.branch }}", "main")), []string{"left_side " + at}},
		{"two key paths on the left side", one(equals("{{ trigger.branch }}{{ trigger.author }}", "main")), []string{"left_side " + at}},
		{"no key path on the left side", one(equals("main", "main")), []string{"left_side " + at}},
		{"a ? on the left side", one(equals("{{ trigger.branch? }}", "main")), []string{"optional_not_allowed " + at}},
		{"a key the trigger does not publish", one(equals("{{ trigger.nope }}", "main")), []string{"unknown_key " + at}},
		{"a node that is not before the condition", one(equals("{{ node_2.url }}", "main")), []string{"not_upstream " + at}},
		{"an unknown comparison", one(workflow.Comparison{KeyPath: "{{ trigger.branch }}", Comparison: "text.matches", Value: ptr("m")}), []string{"unknown_comparison " + at}},
		{"text comparison over a file", func() workflow.Workflow {
			return workflow.Workflow{
				Trigger: workflow.Trigger{Action: "gmail.mail_received"},
				Condition: &workflow.Condition{
					Connective:  workflow.All,
					Comparisons: []workflow.Comparison{equals("{{ trigger.attachment }}", "x")},
					Then:        []workflow.Reaction{post("x")},
				},
			}
		}(), []string{"comparison_kind " + at}},
		{"presence over a file", func() workflow.Workflow {
			return workflow.Workflow{
				Trigger: workflow.Trigger{Action: "gmail.mail_received"},
				Condition: &workflow.Condition{
					Connective:  workflow.All,
					Comparisons: []workflow.Comparison{present("{{ trigger.attachment }}")},
					Then:        []workflow.Reaction{post("x")},
				},
			}
		}(), nil},
		{"a value missing", one(workflow.Comparison{KeyPath: "{{ trigger.branch }}", Comparison: "text.equals"}), []string{"value_required " + at}},
		{"a value on a comparison that takes none", one(workflow.Comparison{KeyPath: "{{ trigger.branch }}", Comparison: "any.is_absent", Value: ptr("x")}), []string{"value_not_allowed " + at}},
		{"equals an empty string", one(equals("{{ trigger.branch }}", "")), nil},
		{"does not equal an empty string", one(workflow.Comparison{KeyPath: "{{ trigger.branch }}", Comparison: "text.does_not_equal", Value: ptr("")}), nil},
		{"a literal that looks like a key path", one(equals("{{ trigger.branch }}", "{{ trigger.author }}")), nil},
		{"a comparison on every problem at once", one(workflow.Comparison{KeyPath: "{{ trigger.nope }}", Comparison: "text.contains", Value: ptr("")}), []string{"unknown_key " + at, "empty_value " + at}},
	}
	for _, id := range []string{"contains", "does_not_contain", "starts_with", "does_not_start_with", "ends_with", "does_not_end_with"} {
		cases = append(cases, struct {
			name string
			w    workflow.Workflow
			want []string
		}{"an empty value for " + id, one(workflow.Comparison{KeyPath: "{{ trigger.branch }}", Comparison: "text." + id, Value: ptr("")}), []string{"empty_value " + at}})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { check(t, c.w, c.want...) })
	}
}

func TestStructure(t *testing.T) {
	reactions := func(n int) []workflow.Reaction {
		var rs []workflow.Reaction
		for i := 0; i < n; i++ {
			rs = append(rs, post("x"))
		}
		return rs
	}
	withBranches := func(before, then, els int) workflow.Workflow {
		w := brokenMain()
		w.Reactions = reactions(before)
		w.Condition.Then, w.Condition.Else = reactions(then), reactions(els)
		return w
	}
	cases := []struct {
		name string
		w    workflow.Workflow
		want []string
	}{
		{"an empty else branch", withBranches(0, 2, 0), nil},
		{"an empty then branch", withBranches(0, 0, 1), nil},
		{"two empty branches", withBranches(0, 0, 0), []string{"both_branches_empty condition"}},
		{"two empty branches after a reaction", withBranches(1, 0, 0), []string{"both_branches_empty condition"}},
		{"no reaction and no condition", workflow.Workflow{Trigger: ciFailing()}, []string{"no_reaction workflow"}},
		{"twenty nodes in a chain", workflow.Workflow{Trigger: ciFailing(), Reactions: reactions(19)}, nil},
		{"twenty-one nodes in a chain", workflow.Workflow{Trigger: ciFailing(), Reactions: reactions(20)}, []string{"too_many_nodes workflow"}},
		{"twenty nodes around a condition", withBranches(3, 8, 7), nil},
		{"the condition counts as a node", withBranches(3, 8, 8), []string{"too_many_nodes workflow"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { check(t, c.w, c.want...) })
	}
}

func TestErrorsReadAsOneError(t *testing.T) {
	errs := workflow.Validate(registry(t), workflow.Workflow{Trigger: workflow.Trigger{Action: "x.y"}})
	var err error = errs
	for _, want := range []string{"trigger: ", "workflow: ", "; "} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%q lacks %q", err, want)
		}
	}
	if workflow.Validate(registry(t), brokenMain()) != nil {
		t.Fatal("a valid workflow returned errors")
	}
}
