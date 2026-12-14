package graph

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"

	"area/server/db/store"
	"area/server/graph/model"
	"area/server/workflow"
	"area/server/workflowstore"
)

const (
	maxPage           = 100
	maxWorkflowErrors = 50
)

func keyOf(id string) (int64, bool) {
	key, err := strconv.ParseInt(id, 10, 64)
	return key, err == nil && key > 0
}

func workflowModel(w store.Workflow) *model.Workflow {
	return &model.Workflow{ID: strconv.FormatInt(w.ID, 10), Key: w.ID, Name: w.Name, Enabled: w.Enabled}
}

func (r *Resolver) nodesOf(ctx context.Context, w *model.Workflow) (workflow.Workflow, error) {
	nodes, err := loadersFrom(ctx).nodes.Load(ctx, w.Key)
	if err != nil {
		return workflow.Workflow{}, err
	}
	return workflowstore.Decode(nodes)
}

func nodeModel(component string, branch *model.Branch, settings, labels map[string]string) *model.WorkflowNode {
	n := &model.WorkflowNode{Component: component, Branch: branch, Settings: []*model.Setting{}}
	for _, id := range slices.Sorted(maps.Keys(settings)) {
		s := &model.Setting{Parameter: id, Value: settings[id]}
		if label, ok := labels[id]; ok {
			s.Label = &label
		}
		n.Settings = append(n.Settings, s)
	}
	return n
}

func reactionsModel(w workflow.Workflow) []*model.WorkflowNode {
	out := []*model.WorkflowNode{}
	add := func(branch *model.Branch, reactions []workflow.Reaction) {
		for _, r := range reactions {
			out = append(out, nodeModel(r.REAction, branch, r.Settings, r.Labels))
		}
	}
	add(nil, w.Reactions)
	if c := w.Condition; c != nil {
		then, otherwise := model.BranchThen, model.BranchElse
		add(&then, c.Then)
		add(&otherwise, c.Else)
	}
	return out
}

func conditionModel(c *workflow.Condition) *model.Condition {
	if c == nil {
		return nil
	}
	out := &model.Condition{Connective: enum[model.Connective](c.Connective), Comparisons: []*model.ConditionComparison{}}
	for _, x := range c.Comparisons {
		out.Comparisons = append(out.Comparisons, &model.ConditionComparison{KeyPath: x.KeyPath, Comparison: x.Comparison, Value: x.Value})
	}
	return out
}

func invalidWorkflow(errs workflow.Errors) model.InvalidWorkflow {
	out := model.InvalidWorkflow{Errors: []*model.WorkflowError{}}
	for _, e := range errs[:min(len(errs), maxWorkflowErrors)] {
		out.Errors = append(out.Errors, &model.WorkflowError{Code: enum[model.WorkflowErrorCode](e.Code), Path: e.Path, Message: e.Message})
	}
	return out
}

// draftOf turns the input into what is saved. It also returns the parameters set
// twice on one node, which the model cannot hold.
func draftOf(in model.WorkflowInput) (workflowstore.Draft, workflow.Errors) {
	var duplicates workflow.Errors
	node := func(path string, n *model.NodeInput) (string, map[string]string, map[string]string) {
		settings, labels := map[string]string{}, map[string]string{}
		for _, s := range n.Settings {
			if _, ok := settings[s.Parameter]; ok {
				duplicates = append(duplicates, workflow.Error{
					Code: workflow.DuplicateParameter, Path: path + "." + s.Parameter,
					Message: "a parameter is set once",
				})
			}
			settings[s.Parameter] = s.Value
			if s.Label != nil {
				labels[s.Parameter] = *s.Label
			}
		}
		return n.Component, settings, labels
	}
	chain := func(name string, nodes []*model.NodeInput) []workflow.Reaction {
		out := make([]workflow.Reaction, len(nodes))
		for i, n := range nodes {
			out[i].REAction, out[i].Settings, out[i].Labels = node(name+"["+strconv.Itoa(i)+"]", n)
		}
		return out
	}

	d := workflowstore.Draft{Name: in.Name}
	d.Workflow.Trigger.Action, d.Workflow.Trigger.Settings, d.Workflow.Trigger.Labels = node("trigger", in.Trigger)
	d.Workflow.Reactions = chain("reactions", in.Reactions)
	if c := in.Condition; c != nil {
		condition := &workflow.Condition{Connective: workflow.Connective(strings.ToLower(string(c.Connective)))}
		for _, x := range c.Comparisons {
			condition.Comparisons = append(condition.Comparisons, workflow.Comparison{KeyPath: x.KeyPath, Comparison: x.Comparison, Value: x.Value})
		}
		condition.Then = chain("then", c.Then)
		condition.Else = chain("else", c.Else)
		d.Workflow.Condition = condition
	}
	return d, duplicates
}
