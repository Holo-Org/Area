package graph

import (
	"context"

	"area/server/catalogue"
)

// This file will not be regenerated automatically.

// Resolver is the dependency injection for the generated resolvers.
type Resolver struct {
	// ServerVersion answers the version query. A function, so that a test can
	// make it fail and watch what the client is told.
	ServerVersion func(ctx context.Context) (string, error)

	Registry *catalogue.Registry

	// Owner is the account the request is signed in as. Until sign-in exists it
	// stays nil, and the queries that need an account refuse every request.
	Owner func(ctx context.Context) (id int64, signedIn bool)
}
