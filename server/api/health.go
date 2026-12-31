package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// HealthPath answers whether the server and what it depends on work.
const HealthPath = "/health"

// HealthTimeout bounds the check of each dependency, so that the route answers within
// a second whatever hangs.
const HealthTimeout = 800 * time.Millisecond

type dependency struct {
	name  string
	check func(context.Context) error
}

// WithDependency has the health route report something the server cannot work without.
// Its check returns nil while it works, and should end with its context.
func WithDependency(name string, check func(context.Context) error) Option {
	return func(o *options) { o.dependencies = append(o.dependencies, dependency{name, check}) }
}

const (
	healthOK      = "ok"
	healthFailing = "failing"
)

type healthReport struct {
	Status       string            `json:"status"`
	Dependencies map[string]string `json:"dependencies"`
}

// health checks every dependency at once. Why one fails is for the operator, who finds
// it in the log: the route is public, and the error may name a host or a user.
func health(dependencies []dependency, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), HealthTimeout)
		defer cancel()
		answers := make([]chan error, len(dependencies))
		for i, d := range dependencies {
			// Buffered, so that a check that outlives its context ends all the same.
			answers[i] = make(chan error, 1)
			go func() { answers[i] <- d.check(ctx) }()
		}
		status := http.StatusOK
		report := healthReport{Status: healthOK, Dependencies: map[string]string{}}
		for i, d := range dependencies {
			err := errors.New("no answer in time")
			select {
			case err = <-answers[i]:
			case <-ctx.Done():
				// Waiting for another one may have used the time this one answered in.
				select {
				case err = <-answers[i]:
				default:
				}
			}
			report.Dependencies[d.name] = healthOK
			if err != nil {
				log.ErrorContext(r.Context(), "a dependency is failing", "dependency", d.name, "err", err)
				report.Dependencies[d.name] = healthFailing
				status, report.Status = http.StatusServiceUnavailable, healthFailing
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(report)
	})
}
