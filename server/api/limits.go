// Package api is the HTTP surface of the server: the GraphQL endpoint, GraphiQL
// on it, the endpoint for CSP reports, and the limits that bound every request.
package api

import "time"

// The bounds on every request, decided in the ticket "Which limits harden the
// GraphQL endpoint in production?" and its amendment of 7 Dec 2026. They are the
// same in every mode: a developer must meet a limit before production does.
const (
	MaxBodyBytes  = 64 << 10 // a larger body is answered 413 before gqlgen reads it
	TokenLimit    = 2000     // parser tokens in one document
	MaxSelections = 2000     // fields in one operation once its fragments are expanded
	CostLimit     = 1000     // gqlgen complexity, where every list multiplies its child

	ReadHeaderTimeout = 5 * time.Second
	ReadTimeout       = 15 * time.Second
	WriteTimeout      = 30 * time.Second
	OperationTimeout  = 10 * time.Second
)
