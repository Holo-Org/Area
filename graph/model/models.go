// PROTOTYPE, throwaway. Plain data structs; no relation fields, so that gqlgen
// generates a resolver for every relation (and a complexity hook for lists).
package model

type User struct {
	ID    string
	Email string
}

type Workflow struct {
	ID      string
	Name    string
	Enabled bool
	OwnerID string
}

type Node struct {
	ID   string
	Kind NodeKind
}

type Run struct {
	ID         string
	Status     string
	WorkflowID string
}

type Service struct {
	ID   string
	Name string
}
