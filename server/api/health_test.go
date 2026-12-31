package api_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"area/server/api"
	"area/server/graph"
)

func TestHealthReportsEachDependencyWithinASecond(t *testing.T) {
	works := func(context.Context) error { return nil }
	fails := func(context.Context) error {
		return errors.New("dial postgres://area:hunter2@db.internal: refused")
	}
	hangs := func(context.Context) error { select {} }
	type dependency struct {
		name  string
		check func(context.Context) error
	}
	for name, c := range map[string]struct {
		dependencies []dependency
		status       int
		body         string
	}{
		"all work":  {[]dependency{{"database", works}}, 200, `{"status":"ok","dependencies":{"database":"ok"}}`},
		"one fails": {[]dependency{{"database", fails}, {"other", works}}, 503, `{"status":"failing","dependencies":{"database":"failing","other":"ok"}}`},
		"the first hangs": {[]dependency{{"database", hangs}, {"e", works}, {"f", works}, {"g", works}, {"h", works}, {"i", works}, {"j", works}}, 503,
			`{"status":"failing","dependencies":{"database":"failing","e":"ok","f":"ok","g":"ok","h":"ok","i":"ok","j":"ok"}}`},
		"none declared": {nil, 200, `{"status":"ok","dependencies":{}}`},
	} {
		t.Run(name, func(t *testing.T) {
			logs := &bytes.Buffer{}
			var opts []api.Option
			for _, d := range c.dependencies {
				opts = append(opts, api.WithDependency(d.name, d.check))
			}
			h := api.New(&graph.Resolver{}, api.Production, slog.New(slog.NewTextHandler(logs, nil)), opts...)
			began := time.Now()
			rec := do(h, http.MethodGet, "/health", nil)
			if took := time.Since(began); took > time.Second {
				t.Errorf("answered after %s", took)
			}
			if got := strings.TrimSpace(rec.Body.String()); rec.Code != c.status || got != c.body {
				t.Errorf("got %d %s, want %d %s", rec.Code, got, c.status, c.body)
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Error("an old answer may be served from a cache")
			}
			if c.status != 200 && !strings.Contains(logs.String(), "dependency=database") {
				t.Errorf("the operator is not told which one fails: %s", logs)
			}
		})
	}
}
