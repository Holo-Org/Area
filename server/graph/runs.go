package graph

import (
	"strconv"

	"area/server/engine"
	"area/server/graph/model"
	"area/server/runs"
)

func runModel(r runs.Run) *model.Run {
	out := &model.Run{
		ID: strconv.FormatInt(r.ID, 10), Status: model.RunStatusRunning,
		StartedAt: r.StartedAt, FinishedAt: r.FinishedAt, Nodes: []*model.RunNode{},
	}
	if o := r.Outcome; o.Status != "" {
		out.Status = enum[model.RunStatus](o.Status)
		if o.Status != engine.Succeeded {
			out.Problem = &model.RunProblem{Node: orNil(o.Node), Missing: orNil(o.Missing), Message: o.Reason}
		}
	}
	for _, n := range r.Record.Nodes {
		out.Nodes = append(out.Nodes, &model.RunNode{
			Name: n.Name, Component: n.REAction, Branch: branchModel(n.Branch), State: enum[model.RunNodeState](n.State),
		})
	}
	if c := r.Record.Condition; c != nil {
		out.Branch = branchModel(c.Chosen())
		out.Condition = &model.RunCondition{
			Connective: enum[model.Connective](c.Connective), Holds: c.Holds, EvaluatedAt: c.At, Comparisons: []*model.RunComparison{},
		}
		for _, x := range c.Comparisons {
			out.Condition.Comparisons = append(out.Condition.Comparisons,
				&model.RunComparison{KeyPath: x.KeyPath, Comparison: x.Comparison, Holds: x.Holds})
		}
	}
	return out
}

func branchModel(b engine.Branch) *model.Branch {
	if b == "" {
		return nil
	}
	branch := enum[model.Branch](b)
	return &branch
}

func orNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
