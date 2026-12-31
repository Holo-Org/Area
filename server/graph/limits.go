package graph

import (
	"area/server/catalogue"
	"area/server/graph/model"
	"area/server/workflow"
)

// Complexity installs the cost hooks gqlgen generates. A list multiplies the
// cost of what it holds, so each list field added to the schema gets its hook
// here: a list that grows with user data takes a `first` argument capped at 100
// on the server, any other list declares a maximum enforced on write. Without a
// hook gqlgen counts a list of 10,000 as one, and the cost limit stops nothing.
//
// The lists of the catalogue are bounded by the registry the server was built
// with, not by its users, so each one is charged at the length of the longest
// such list in the registry. Reading the whole catalogue then costs what its
// worst path does, and the cost limit refuses a registry that outgrows it.
func Complexity(c *ComplexityRoot, reg *catalogue.Registry) {
	var services, actions, reactions, params, keys, options, comparisons, kinds, units int
	if reg != nil {
		services = len(reg.Services())
		for _, s := range reg.Services() {
			actions = max(actions, len(s.Actions))
			reactions = max(reactions, len(s.REActions))
			for _, a := range s.Actions {
				params, keys = max(params, len(a.Params)), max(keys, len(a.Keys))
				options = maxOptions(options, a.Params)
			}
			for _, a := range s.REActions {
				params, keys = max(params, len(a.Params)), max(keys, len(a.Keys))
				options = maxOptions(options, a.Params)
			}
		}
		comparisons = len(reg.Comparisons())
		for _, k := range reg.Comparisons() {
			kinds, units = max(kinds, len(k.Kinds)), max(units, len(k.Units))
		}
	}

	c.Catalogue.Services = times(services)
	c.Catalogue.Comparisons = times(comparisons)
	c.Service.Actions = times(actions)
	c.Service.Reactions = times(reactions)
	c.Action.Parameters = times(params)
	c.Action.Keys = times(keys)
	c.REAction.Parameters = times(params)
	c.REAction.Keys = times(keys)
	c.Parameter.Options = times(options)
	c.Comparison.Kinds = times(kinds)
	c.Comparison.Units = times(units)
	c.Query.ParameterOptions = func(child int, _, _, _ string, first int32, _ model.Locale) int {
		return times(int(first))(child)
	}
	c.Query.Workflows = func(child int, first int32, _ *string) int {
		return times(int(first))(child)
	}
	c.Query.Runs = func(child int, _ string, first int32, _ *string) int {
		return times(int(first))(child)
	}
	c.Run.Nodes = times(workflow.MaxNodes - 1)
	c.RunCondition.Comparisons = times(workflow.MaxComparisons)
	c.Workflow.Reactions = times(workflow.MaxNodes - 1)
	c.WorkflowNode.Settings = times(params)
	c.Condition.Comparisons = times(workflow.MaxComparisons)
	c.InvalidWorkflow.Errors = times(maxWorkflowErrors)
}

func times(n int) func(child int) int {
	return func(child int) int { return max(child, 1) * max(n, 1) }
}

func maxOptions(n int, params []catalogue.Param) int {
	for _, p := range params {
		n = max(n, len(p.Options))
	}
	return n
}
