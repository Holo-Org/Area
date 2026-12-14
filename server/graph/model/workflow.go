package model

// Workflow holds what a workflow's own row says. Its nodes are loaded only when a
// query asks for them.
type Workflow struct {
	ID      string
	Key     int64
	Name    string
	Enabled bool
}
