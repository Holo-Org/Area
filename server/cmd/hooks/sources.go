package main

import (
	"log/slog"
	"os"

	"area/server/connectors/github"
	"area/server/hooks"
)

// sources lists the connectors that poll a trigger, by "service.action". A
// connector adds its own lines here. A workflow whose trigger has no line is
// skipped, and the runner says so once.
//
// Until delegated tokens exist (T57), GitHub is read with one personal token
// from AREA_GITHUB_TOKEN. Without it the Action is left out, not fatal: the
// runner still serves the other triggers.
func sources(log *slog.Logger) map[string]hooks.Source {
	m := map[string]hooks.Source{}
	if token := os.Getenv("AREA_GITHUB_TOKEN"); token != "" {
		m[github.ReviewRequestedID] = &github.ReviewRequested{Client: github.NewClient(token)}
	} else {
		log.Warn("AREA_GITHUB_TOKEN is not set, so workflows triggered by " + github.ReviewRequestedID + " will not run")
	}
	return m
}
