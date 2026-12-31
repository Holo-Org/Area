// Command server runs the AREA server.
//
// It reads these environment variables:
//
//	AREA_ADDR            the address to listen on; default 127.0.0.1:8080
//	AREA_MODE            "production" (the default) or "development", which only
//	                     unmasks the detail of unexpected errors
//	AREA_DATABASE_URL    how to reach PostgreSQL, as the role area_app; required
//	AREA_SMTP_HOST       the mail relay that sends confirmation codes; required in
//	                     production, localhost in development
//	AREA_SMTP_PORT       default 587 in production, 1025 (Mailpit) in development
//	AREA_SMTP_USER       with AREA_SMTP_PASSWORD, authenticates to the relay; both
//	                     optional
//	AREA_SMTP_PASSWORD
//	AREA_SMTP_FROM       the sender of those mails; default area@<AREA_SMTP_HOST>
//	AREA_TRUSTED_PROXIES how many reverse proxies stand in front of the server;
//	                     default 0, so X-Forwarded-For is ignored
//	AREA_DISCORD_BOT_TOKEN the token of AREA's Discord bot, which lists the channels
//	                     an Owner may choose; without it the channel list is an error
//	AREA_GITHUB_TOKEN    with AREA_GITHUB_REPOSITORIES (a comma separated list of
//	                     owner/name), offers the GitHub trigger in the catalogue.
//	                     The hook runner reads the same two variables
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"area/server/accounts"
	"area/server/api"
	"area/server/catalogue"
	"area/server/connectors/discord"
	"area/server/connectors/github"
	"area/server/connectors/todoist"
	"area/server/db/store"
	"area/server/graph"
	"area/server/runs"
	"area/server/workflowstore"

	"github.com/jackc/pgx/v5/pgxpool"
)

// version is set at build time: -ldflags "-X main.version=…".
var version = "dev"

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	mode, err := api.ParseMode(os.Getenv("AREA_MODE"))
	if err != nil {
		return err
	}
	addr := os.Getenv("AREA_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL := os.Getenv("AREA_DATABASE_URL")
	if dbURL == "" {
		return errors.New("AREA_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("AREA_DATABASE_URL: %w", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("database: %w", err)
	}

	mailer, err := mailerFromEnv(mode)
	if err != nil {
		return err
	}
	proxies := 0
	if v := os.Getenv("AREA_TRUSTED_PROXIES"); v != "" {
		if proxies, err = strconv.Atoi(v); err != nil || proxies < 0 {
			return fmt.Errorf("AREA_TRUSTED_PROXIES: want a number of proxies, got %q", v)
		}
	}
	acc, err := accounts.New(pool, accounts.Config{Mailer: mailer, Log: log})
	if err != nil {
		return err
	}
	go acc.RunUpkeep(ctx, time.Hour)

	discordBot := discord.New(os.Getenv("AREA_DISCORD_BOT_TOKEN"), discord.IdentitiesFrom(store.New(pool)))
	// A trigger whose connector is not configured is not offered, since a workflow
	// built on it would never run.
	var services []catalogue.Service
	if github.Configured(os.Getenv) {
		repos, err := github.ParseRepositories(os.Getenv(github.RepositoriesVariable))
		if err != nil {
			log.Error(github.RepositoriesVariable+" is not a list of owner/name, so GitHub is not offered", "err", err)
		} else {
			services = append(services, github.Service(repos))
		}
	}
	services = append(services, discordBot.Service(), todoist.Service())
	registry, err := catalogue.New(services...)
	if err != nil {
		return err
	}
	res := &graph.Resolver{
		ServerVersion: func(context.Context) (string, error) { return version, nil },
		Accounts:      acc,
		Registry:      registry,
		WorkflowStore: workflowstore.New(pool, registry),
		History:       runs.NewHistory(pool),
		Owner:         ownerOf(acc),
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           api.New(res, mode, log, api.WithTrustedProxies(proxies)),
		ReadHeaderTimeout: api.ReadHeaderTimeout,
		ReadTimeout:       api.ReadTimeout,
		WriteTimeout:      api.WriteTimeout,
	}

	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			log.Error("shutdown", "error", err)
		}
	}()

	log.Info("listening", "addr", addr, "mode", mode, "version", version)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func mailerFromEnv(mode api.Mode) (accounts.Mailer, error) {
	host, port := os.Getenv("AREA_SMTP_HOST"), os.Getenv("AREA_SMTP_PORT")
	if host == "" {
		if mode == api.Production {
			return nil, errors.New("AREA_SMTP_HOST is not set")
		}
		host = "localhost"
	}
	if port == "" {
		port = "587"
		if mode == api.Development {
			port = "1025"
		}
	}
	from := os.Getenv("AREA_SMTP_FROM")
	if from == "" {
		from = "area@" + host
	}
	return &accounts.SMTPMailer{
		Host: host, Port: port, From: from,
		Username: os.Getenv("AREA_SMTP_USER"), Password: os.Getenv("AREA_SMTP_PASSWORD"),
	}, nil
}

// ownerOf tells the queries that need an account who is signed in. A failure to
// check the session counts as signed out: those queries then refuse the request.
func ownerOf(acc *accounts.Service) func(context.Context) (int64, bool) {
	return func(ctx context.Context) (int64, bool) {
		p, err := acc.Authenticate(ctx, accounts.RequestFrom(ctx).Token)
		if err != nil {
			return 0, false
		}
		return p.Account.ID, true
	}
}
