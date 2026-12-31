// Command hooks polls the trigger of every enabled workflow, starts one run per
// occurrence and executes it. It runs beside the server, never inside it, and only
// one instance may run per database: a second one exits at once.
//
// It reads these environment variables:
//
//	AREA_DATABASE_URL        how to reach PostgreSQL, as the role area_app; required
//	AREA_GITHUB_TOKEN        a fine-grained, read-only token for the repositories
//	                         below; without it GitHub triggers are skipped
//	                         (replaced by delegated tokens in T57)
//	AREA_GITHUB_REPOSITORIES the repositories a workflow may watch, as a comma
//	                         separated list of owner/name; the token serves every
//	                         account, so any other repository is refused
//	AREA_DISCORD_BOT_TOKEN   the token of AREA's Discord bot; without it a run that
//	                         posts a message fails
//	AREA_TODOIST_TOKEN       a personal token; every task is created in its account,
//	                         and without it a run that creates one fails (replaced
//	                         by delegated tokens in T57)
//	AREA_HOOKS_POLL_INTERVAL how often each hook is polled, as a Go duration such
//	                         as "30s"; default 60s
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"area/server/db/store"
	"area/server/engine"
	"area/server/hooks"
	"area/server/runs"
	"area/server/services"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("the hook runner stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	url := os.Getenv("AREA_DATABASE_URL")
	if url == "" {
		return errors.New("AREA_DATABASE_URL is not set")
	}
	interval := hooks.DefaultInterval
	if v := os.Getenv("AREA_HOOKS_POLL_INTERVAL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < time.Second {
			return fmt.Errorf("AREA_HOOKS_POLL_INTERVAL: want a duration of at least 1s, got %q", v)
		}
		interval = d
	}

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return fmt.Errorf("AREA_DATABASE_URL: %w", err)
	}
	// One connection holds the lock, and up to four polls and four runs write at once.
	cfg.MaxConns = max(cfg.MaxConns, 12)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	log.Info("the hook runner starts", "interval", interval)
	configured := services.FromEnv(os.Getenv, store.New(pool), log)
	executor := &runs.Executor{Pool: pool, Engine: &engine.Engine{REActions: configured.REActions(), Log: log}, Log: log}
	r := &hooks.Runner{Pool: pool, Sources: configured.Sources(), Interval: interval, Execute: executor.Drain, Log: log}
	if err := r.Run(ctx); err != nil {
		return err
	}
	log.Info("the hook runner stops")
	return nil
}
