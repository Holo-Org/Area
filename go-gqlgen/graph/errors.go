package graph

import "github.com/vektah/gqlparser/v2/gqlerror"

// NotFound is the expected, typed error the client must see: a
// *gqlerror.Error carrying an extension code. gqlgen v0.17.98 has no
// ExtendedError hook; this type is how a resolver gives an error a code.
// A function, not a shared value: gqlgen writes the path and locations into it.
// Kept outside schema.resolvers.go: gqlgen rewrites that file on `generate`.
func NotFound() error {
	return &gqlerror.Error{Message: "workflow not found", Extensions: map[string]any{"code": "NOT_FOUND"}}
}
