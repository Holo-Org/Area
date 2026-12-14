// Package workflow models a workflow as the owner builds it, a trigger, reactions
// and at most one condition, and checks it against the catalogue when it is saved.
package workflow

const (
	MaxNodes       = 20
	MaxComparisons = 10
	MaxNameLength  = 100
)

// Workflow is a trigger, the reactions that follow it, and at most one condition
// that ends the workflow in two branches. A workflow without a condition holds
// its reactions in Reactions.
//
// Nodes are named along their path, as in a key path: "trigger", then "node_2"
// for the first reaction after it, "node_3" for the next, and so on. A condition
// is not numbered, so a branch carries on after the reactions that precede it.
type Workflow struct {
	Trigger   Trigger
	Reactions []Reaction
	Condition *Condition
}

// Trigger is the Action a workflow waits for. Settings maps a parameter
// identifier to what the owner typed, and Labels does so for the label a looked-up
// choice had when it was chosen.
type Trigger struct {
	Action   string
	Settings map[string]string
	Labels   map[string]string
}

// Reaction is a task the workflow performs. A parameter of a text kind holds text
// that may contain key paths such as {{ trigger.title }}, or {{ trigger.title? }}
// when its value may be missing. A parameter of another kind holds a single key
// path or a literal.
type Reaction struct {
	REAction string
	Settings map[string]string
	Labels   map[string]string
}

// Condition sends a run down Then or down Else, depending on whether all of its
// comparisons hold or any of them does.
type Condition struct {
	Connective  Connective
	Comparisons []Comparison
	Then        []Reaction
	Else        []Reaction
}

type Connective string

const (
	All Connective = "all"
	Any Connective = "any"
)

// Comparison tests one key path, written alone as {{ trigger.title }}. Value is
// nil for a comparison that takes none.
type Comparison struct {
	KeyPath    string
	Comparison string
	Value      *string
}
