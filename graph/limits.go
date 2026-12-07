package graph

import "fmt"

// The decided list bounds (ticket "Which limits harden the GraphQL endpoint in
// production?"). MaxPage and MaxNodes are decided; DefaultPage, MaxServices and
// the clamping of `first` are this prototype's assumptions.
const (
	MaxPage     = 100 // decided: `first` capped at 100 on the server
	DefaultPage = 20  // ASSUMED: what a list returns when `first` is omitted
	MaxNodes    = 20  // decided: at most 20 nodes per workflow
	MaxServices = 10  // ASSUMED: nothing decided yet for services
)

// PageSize is the single place that turns `first` into a number of items.
// The resolvers and the complexity functions both call it, so that the cost
// charged for a list is exactly the number of items the resolver can return.
// A negative value is an error in the resolver; here it only needs a number.
func PageSize(first *int32) int {
	switch {
	case first == nil:
		return DefaultPage
	case *first < 0:
		return 0
	case int(*first) > MaxPage:
		return MaxPage
	default:
		return int(*first)
	}
}

func checkFirst(first *int32) error {
	if first != nil && *first < 0 {
		return fmt.Errorf("first must not be negative")
	}
	return nil
}

// times is the multiplier the research describes: a list costs count x child
// (gqlgen docs, reference/complexity.md, "Custom Complexity Calculation").
func times(count, childComplexity int) int { return count * childComplexity }

// Complexity installs the generated hooks. Only list fields get one; every
// other field keeps gqlgen's default of 1 (plus its children).
func Complexity(c *ComplexityRoot) {
	c.User.Workflows = func(child int, first *int32) int { return times(PageSize(first), child) }
	c.Workflow.Runs = func(child int, first *int32) int { return times(PageSize(first), child) }
	c.Workflow.Nodes = func(child int) int { return times(MaxNodes, child) }
	c.Workflow.Services = func(child int) int { return times(MaxServices, child) }
}
