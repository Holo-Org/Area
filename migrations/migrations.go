// Package migrations holds the hand-written schema that sqlc reads and that
// the sqlc and Bun candidates run on.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
