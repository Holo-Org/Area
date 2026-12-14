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
// Until delegated tokens exist (T57), GitHub is read with one token from
// AREA_GITHUB_TOKEN, for the repositories listed in AREA_GITHUB_REPOSITORIES and no
// others, since every account's workflow would be read with the same token. Without
// both the Action is left out, not fatal: the runner still serves the other
// triggers.
func sources(log *slog.Logger) map[string]hooks.Source {
	m := map[string]hooks.Source{}
	repos, err := github.ParseRepositories(os.Getenv(github.RepositoriesVariable))
	switch {
	case err != nil:
		log.Error(github.RepositoriesVariable+" is not a list of owner/name, so workflows triggered by "+github.ReviewRequestedID+" will not run", "err", err)
	case !github.Configured(os.Getenv):
		log.Warn(github.TokenVariable + " and " + github.RepositoriesVariable + " are not both set, so workflows triggered by " + github.ReviewRequestedID + " will not run")
	default:
		m[github.ReviewRequestedID] = &github.ReviewRequested{
			Client:       github.NewClient(os.Getenv(github.TokenVariable)),
			Repositories: repos,
			Log:          log,
		}
	}
	return m
}
