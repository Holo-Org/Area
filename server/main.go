// Command server runs the AREA server.
//
// It reads two environment variables. AREA_ADDR is the address to listen on and
// defaults to 127.0.0.1:8080. AREA_MODE is "production" (the default) or
// "development", which only unmasks the detail of unexpected errors.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"area/server/api"
	"area/server/catalogue"
	"area/server/graph"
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

	registry, err := catalogue.New()
	if err != nil {
		return err
	}
	res := &graph.Resolver{
		ServerVersion: func(context.Context) (string, error) { return version, nil },
		Registry:      registry,
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           api.New(res, mode, log),
		ReadHeaderTimeout: api.ReadHeaderTimeout,
		ReadTimeout:       api.ReadTimeout,
		WriteTimeout:      api.WriteTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()

	log.Info("listening", "addr", addr, "mode", mode, "version", version)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
