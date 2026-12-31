package graph

import (
	"context"

	"area/server/accounts"
	"area/server/catalogue"
	"area/server/runs"
	"area/server/workflowstore"
)

// This file will not be regenerated automatically.

// Resolver is the dependency injection for the generated resolvers.
type Resolver struct {
	// ServerVersion answers the version query. A function, so that a test can
	// make it fail and watch what the client is told.
	ServerVersion func(ctx context.Context) (string, error)

	// Accounts serves the account operations. Nil in tests that do not use them.
	Accounts *accounts.Service

	Registry *catalogue.Registry

	// WorkflowStore serves the workflow operations. Nil in tests that do not use them.
	WorkflowStore *workflowstore.Service

	// History serves the runs. Nil in tests that do not use it.
	History *runs.History

	// Owner is the account the request is signed in as. While it is nil, the
	// queries that need an account refuse every request.
	Owner func(ctx context.Context) (id int64, signedIn bool)
}
