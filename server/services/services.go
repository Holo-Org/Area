// Package services is the list of the product's connectors: what the catalogue
// offers, what the hook runner polls and what performs each REAction all come from it.
package services

import (
	"log/slog"

	"area/server/catalogue"
	"area/server/connectors"
	"area/server/connectors/discord"
	"area/server/connectors/github"
	"area/server/connectors/todoist"
	"area/server/hooks"
)

// The environment variables that hold the tokens of the connectors that act.
const (
	DiscordTokenVariable = "AREA_DISCORD_BOT_TOKEN"
	TodoistTokenVariable = "AREA_TODOIST_TOKEN"
)

// Services holds one connector per service.
type Services struct {
	// GitHub is nil when it is not configured. It is then not offered, since a
	// workflow it starts would never run.
	GitHub *github.ReviewRequested
	// Discord and Todoist are always offered. Without its token, a connector fails
	// the runs that need it.
	Discord *discord.Connector
	Todoist *todoist.Connector
}

// FromEnv configures the connectors from the environment.
//
// Until delegated tokens exist (T57), GitHub is read with one token, for the
// repositories listed beside it and no others, since the workflow of any account
// would be read with the same token.
func FromEnv(getenv func(string) string, identities discord.IdentityQueries, log *slog.Logger) Services {
	s := Services{
		Discord: discord.New(getenv(DiscordTokenVariable), discord.IdentitiesFrom(identities)),
		Todoist: todoist.New(getenv(TodoistTokenVariable)),
	}
	repos, err := github.ParseRepositories(getenv(github.RepositoriesVariable))
	switch {
	case err != nil:
		log.Error(github.RepositoriesVariable+" is not a list of owner/name, so GitHub is left out", "err", err)
	case !github.Configured(getenv):
		log.Warn(github.TokenVariable + " and " + github.RepositoriesVariable + " are not both set, so GitHub is left out")
	default:
		s.GitHub = &github.ReviewRequested{Client: github.NewClient(getenv(github.TokenVariable)), Repositories: repos, Log: log}
	}
	return s
}

// Catalogue describes the services to the clients and to the validation of a
// workflow.
func (s Services) Catalogue() (*catalogue.Registry, error) {
	var offered []catalogue.Service
	if s.GitHub != nil {
		offered = append(offered, github.Service(s.GitHub.Repositories))
	}
	return catalogue.New(append(offered, s.Discord.Service(), todoist.Service())...)
}

// Sources lists what polls each trigger, by the identifier of its Action.
func (s Services) Sources() map[string]hooks.Source {
	sources := map[string]hooks.Source{}
	if s.GitHub != nil {
		sources[github.ReviewRequestedID] = s.GitHub
	}
	return sources
}

// REActions lists what performs each REAction, by its identifier.
func (s Services) REActions() map[string]connectors.REAction {
	return map[string]connectors.REAction{
		discord.PostMessageID: s.Discord,
		todoist.CreateTaskID:  s.Todoist,
	}
}
