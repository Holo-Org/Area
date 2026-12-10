package graph

import "context"

// This file will not be regenerated automatically.

// Resolver is the dependency injection for the generated resolvers.
type Resolver struct {
	// ServerVersion answers the version query. A function, so that a test can
	// make it fail and watch what the client is told.
	ServerVersion func(ctx context.Context) (string, error)
}
