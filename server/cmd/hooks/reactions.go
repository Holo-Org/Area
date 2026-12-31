package main

import (
	"os"

	"area/server/connectors"
	"area/server/connectors/discord"
	"area/server/connectors/todoist"
	"area/server/db/store"

	"github.com/jackc/pgx/v5/pgxpool"
)

// reactions lists the connectors that perform a REAction, by its identifier. One
// whose token is not set stays listed, so that its runs fail with a reason.
func reactions(pool *pgxpool.Pool) map[string]connectors.REAction {
	return map[string]connectors.REAction{
		discord.PostMessageID: discord.New(os.Getenv("AREA_DISCORD_BOT_TOKEN"), discord.IdentitiesFrom(store.New(pool))),
		todoist.CreateTaskID:  todoist.New(os.Getenv("AREA_TODOIST_TOKEN")),
	}
}
