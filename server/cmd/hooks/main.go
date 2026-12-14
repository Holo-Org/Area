// Command hooks polls the trigger of every enabled workflow and starts one run
// per occurrence. It runs beside the server, never inside it, and only one
// instance may run per database: a second one exits at once.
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

	"area/server/hooks"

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
	// One connection holds the lock, and up to four polls write at once.
	cfg.MaxConns = max(cfg.MaxConns, 8)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	log.Info("the hook runner starts", "interval", interval)
	r := &hooks.Runner{Pool: pool, Sources: sources(log), Interval: interval, Log: log}
	if err := r.Run(ctx); err != nil {
		return err
	}
	log.Info("the hook runner stops")
	return nil
}
