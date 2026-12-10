package graph

// Complexity installs the cost hooks gqlgen generates. A list multiplies the
// cost of what it holds, so each list field added to the schema gets its hook
// here: a list that grows with user data takes a `first` argument capped at 100
// on the server, any other list declares a maximum enforced on write. Without a
// hook gqlgen counts a list of 10,000 as one, and the cost limit stops nothing.
func Complexity(c *ComplexityRoot) {}
