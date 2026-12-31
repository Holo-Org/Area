package engine

import (
	"slices"
	"strconv"
	"time"

	"area/server/workflow"
)

// State is what became of one reaction in a run.
type State string

const (
	NotReached State = "not_reached"
	Done       State = "done"
	// StateFailed and StateStopped are the reaction that ended the run.
	StateFailed  State = "failed"
	StateStopped State = "stopped"
	// Skipped is a reaction of the branch the condition did not choose.
	Skipped State = "skipped"
)

// Branch is the branch of the condition a reaction is in, empty before it.
type Branch string

const (
	Then Branch = "then"
	Else Branch = "else"
)

// Node is one reaction of a run.
type Node struct {
	// Name is what key paths call it, such as "node_2".
	Name string `json:"name"`
	// REAction is its identifier in the catalogue.
	REAction string `json:"reaction"`
	Branch   Branch `json:"branch,omitempty"`
	State    State  `json:"state"`
	// Published lets a run that was interrupted go on after this node. It holds what a
	// service answered, so it is never shown.
	Published map[string]string `json:"published,omitempty"`
}

// Comparison is one test of the condition, without the values it compared: they can
// be personal data.
type Comparison struct {
	KeyPath    string `json:"key_path"`
	Comparison string `json:"comparison"`
	Holds      bool   `json:"holds"`
}

// Condition is how the condition of a run was decided.
type Condition struct {
	Connective  workflow.Connective `json:"connective"`
	Comparisons []Comparison        `json:"comparisons"`
	Holds       bool                `json:"holds"`
	At          time.Time           `json:"at"`
}

// Chosen is the branch the condition sent the run down.
func (c Condition) Chosen() Branch {
	if c.Holds {
		return Then
	}
	return Else
}

// Record is what a run did, node by node.
type Record struct {
	// Nodes holds every reaction of the workflow: those before the condition, then
	// those of each branch.
	Nodes []Node `json:"nodes,omitempty"`
	// Condition is nil until the run reaches it.
	Condition *Condition `json:"condition,omitempty"`
}

func newRecord(w workflow.Workflow) Record {
	var r Record
	add := func(branch Branch, first int, reactions []workflow.Reaction) int {
		for i, reaction := range reactions {
			r.Nodes = append(r.Nodes, Node{
				Name: "node_" + strconv.Itoa(first+i), REAction: reaction.REAction, Branch: branch, State: NotReached,
			})
		}
		return first + len(reactions)
	}
	next := add("", 2, w.Reactions)
	if c := w.Condition; c != nil {
		add(Then, next, c.Then)
		add(Else, next, c.Else)
	}
	return r
}

// sameNodes says whether two records are of the same reactions in the same places.
func sameNodes(a, b Record) bool {
	return slices.EqualFunc(a.Nodes, b.Nodes, func(a, b Node) bool {
		return a.Name == b.Name && a.REAction == b.REAction && a.Branch == b.Branch
	})
}
