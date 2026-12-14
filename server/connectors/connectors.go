// Package connectors holds what the connectors for REActions share. A connector
// for an Action implements hooks.Source instead; see package hooks.
//
// The engine (T32) finds the connector of an REAction by its identifier, such as
// "discord.post_message", checks the settings with Check when a workflow is saved,
// and calls Perform for each run that reaches the REAction.
package connectors

import (
	"context"
	"fmt"
)

// Call is one REAction to perform in one run.
type Call struct {
	// Owner is the account whose workflow is running. A connector acts as that
	// person and never beyond what they could do themselves.
	Owner int64
	// Key is the same for every attempt to perform this REAction in this run, such
	// as the run id and the node name. A connector that can, hands it to its
	// service so that a retry after a crash does not do the work twice. It may be
	// empty.
	Key string
	// Params are the settings of the node, key paths already substituted.
	Params map[string]string
}

// REAction is what a connector implements for one REAction of the catalogue.
type REAction interface {
	// Check says whether Owner could perform it with these settings right now,
	// without performing it. The settings of a key path are not known yet, so only
	// what the Owner typed is checked. It returns a *ParamError for a setting that
	// is wrong, and any other error when it could not tell.
	Check(ctx context.Context, owner int64, params map[string]string) error
	// Perform does the work and returns the keys the REAction publishes, if any.
	Perform(ctx context.Context, c Call) (map[string]string, error)
}

// ParamError says that a setting cannot be used, in words fit for its Owner. It
// never holds a secret.
type ParamError struct {
	Param   string
	Message string
}

func (e *ParamError) Error() string { return fmt.Sprintf("%s: %s", e.Param, e.Message) }
