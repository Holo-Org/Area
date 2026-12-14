package main

import "area/server/hooks"

// sources lists the connectors that poll a trigger, by "service.action". A
// connector adds its own line here, such as "github.review_requested" (T25). A
// workflow whose trigger has no line is skipped, and the runner says so once.
func sources() map[string]hooks.Source {
	return map[string]hooks.Source{}
}
