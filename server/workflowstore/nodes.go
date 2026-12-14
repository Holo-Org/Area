package workflowstore

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"area/server/catalogue"
	"area/server/db/store"
	"area/server/workflow"

	"github.com/jackc/pgx/v5/pgtype"
)

const (
	kindTrigger   = "trigger"
	kindCondition = "condition"
	kindReaction  = "reaction"

	branchThen = "then"
	branchElse = "else"
)

type conditionSettings struct {
	Connective  workflow.Connective  `json:"connective"`
	Comparisons []comparisonSettings `json:"comparisons"`
}

type comparisonSettings struct {
	KeyPath    string  `json:"key_path"`
	Comparison string  `json:"comparison"`
	Value      *string `json:"value,omitempty"`
}

func (s *Service) insertNodes(ctx context.Context, q *store.Queries, id int64, w workflow.Workflow) error {
	insert := func(n store.CreateNodeParams, settings any, labels map[string]string) (pgtype.Int8, error) {
		n.WorkflowID = id
		var err error
		if n.Settings, err = json.Marshal(settings); err != nil {
			return pgtype.Int8{}, err
		}
		if n.Labels, err = json.Marshal(nonNil(labels)); err != nil {
			return pgtype.Int8{}, err
		}
		created, err := q.CreateNode(ctx, n)
		return pgtype.Int8{Int64: created.ID, Valid: true}, err
	}
	node := func(parent pgtype.Int8, kind, component string, position int) store.CreateNodeParams {
		service, action, _ := strings.Cut(component, ".")
		return store.CreateNodeParams{
			ParentID: parent, Kind: kind, Position: int32(position),
			Service: pgtype.Text{String: service, Valid: true},
			Action:  pgtype.Text{String: action, Valid: true},
		}
	}
	chain := func(parent pgtype.Int8, branch string, reactions []workflow.Reaction) error {
		for i, r := range reactions {
			n := node(parent, kindReaction, r.REAction, i)
			n.Branch = pgtype.Text{String: branch, Valid: branch != ""}
			a, _ := s.reg.REAction(r.REAction)
			if _, err := insert(n, nonNil(r.Settings), lookedUpOnly(a.Params, r.Settings, r.Labels)); err != nil {
				return err
			}
		}
		return nil
	}

	t := w.Trigger
	a, _ := s.reg.Action(t.Action)
	root, err := insert(node(pgtype.Int8{}, kindTrigger, t.Action, 0), nonNil(t.Settings), lookedUpOnly(a.Params, t.Settings, t.Labels))
	if err != nil {
		return err
	}
	if err := chain(root, "", w.Reactions); err != nil {
		return err
	}
	c := w.Condition
	if c == nil {
		return nil
	}
	settings := conditionSettings{Connective: c.Connective, Comparisons: []comparisonSettings{}}
	for _, cmp := range c.Comparisons {
		settings.Comparisons = append(settings.Comparisons, comparisonSettings(cmp))
	}
	condition, err := insert(store.CreateNodeParams{ParentID: root, Kind: kindCondition, Position: int32(len(w.Reactions))}, settings, nil)
	if err != nil {
		return err
	}
	if err := chain(condition, branchThen, c.Then); err != nil {
		return err
	}
	return chain(condition, branchElse, c.Else)
}

// Decode rebuilds a workflow from its nodes, given in any order.
func Decode(nodes []store.Node) (workflow.Workflow, error) {
	var w workflow.Workflow
	var then, otherwise []workflow.Reaction
	hasTrigger := false
	nodes = slices.Clone(nodes)
	slices.SortStableFunc(nodes, func(a, b store.Node) int { return cmp.Compare(a.Position, b.Position) })
	for _, n := range nodes {
		if n.Kind == kindCondition {
			var s conditionSettings
			if err := json.Unmarshal(n.Settings, &s); err != nil {
				return w, fmt.Errorf("node %d: %w", n.ID, err)
			}
			w.Condition = &workflow.Condition{Connective: s.Connective}
			for _, c := range s.Comparisons {
				w.Condition.Comparisons = append(w.Condition.Comparisons, workflow.Comparison(c))
			}
			continue
		}
		var settings, labels map[string]string
		if err := errors.Join(json.Unmarshal(n.Settings, &settings), json.Unmarshal(n.Labels, &labels)); err != nil {
			return w, fmt.Errorf("node %d: %w", n.ID, err)
		}
		component := n.Service.String + "." + n.Action.String
		reaction := workflow.Reaction{REAction: component, Settings: settings, Labels: labels}
		switch {
		case n.Kind == kindTrigger:
			w.Trigger, hasTrigger = workflow.Trigger{Action: component, Settings: settings, Labels: labels}, true
		case n.Branch.String == branchThen:
			then = append(then, reaction)
		case n.Branch.String == branchElse:
			otherwise = append(otherwise, reaction)
		default:
			w.Reactions = append(w.Reactions, reaction)
		}
	}
	if !hasTrigger {
		return w, errors.New("the workflow has no trigger node")
	}
	if w.Condition != nil {
		w.Condition.Then, w.Condition.Else = then, otherwise
	}
	return w, nil
}

// lookedUpOnly keeps the labels of the looked-up choices that are set. What a
// client sends for any other parameter is not trusted, nor kept.
func lookedUpOnly(params []catalogue.Param, settings, labels map[string]string) map[string]string {
	kept := map[string]string{}
	for _, p := range params {
		if p.Lookup != nil && settings[p.ID] != "" && labels[p.ID] != "" {
			kept[p.ID] = labels[p.ID]
		}
	}
	return kept
}

func nonNil(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}
