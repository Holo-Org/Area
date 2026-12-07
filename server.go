// PROTOTYPE, throwaway: does the cost limit reject an over-deep query?
// LIMITS=none    gqlgen with no limit at all (baseline).
// LIMITS=decided the limits of the ticket "Which limits harden the GraphQL
//
//	endpoint in production?": 64 KiB body (413), 5,000 tokens,
//	cost 1,000, POST only, introspection and GraphiQL on.
//
// Knobs for the timing experiments only: PROBE=off, EXPERIMENT_DROP_RULE=<rule>.
// Not covered: error masking, timeouts, request ids (other prototypes).
package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"

	"area/costlimit/graph"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/vektah/gqlparser/v2/validator/rules"
)

const (
	maxBody    = 64 << 10 // 64 KiB
	tokenLimit = 5000
	// LIMITS=t08: the bounds proposed for T08 on top of the decided limits.
	t08TokenLimit = 2000
	costLimit     = 1000
	defaultAddr   = "127.0.0.1:4003"
)

func main() {
	mode := os.Getenv("LIMITS")
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = defaultAddr
	}
	stats := graph.NewStats()
	cfg := graph.Config{Resolvers: &graph.Resolver{Data: graph.NewData(), Stats: stats}}
	graph.Complexity(&cfg.Complexity)

	srv := handler.New(graph.NewExecutableSchema(cfg))
	srv.AddTransport(transport.POST{})
	srv.Use(extension.Introspection{})
	srv.Use(graph.FieldCounter{S: stats})
	if os.Getenv("PROBE") != "off" {
		// before the limit, so refused operations are measured too. It walks the
		// operation a second time: PROBE=off removes it for the timing runs.
		srv.Use(graph.NewCostProbe(stats))
	}
	if name := os.Getenv("EXPERIMENT_DROP_RULE"); name != "" {
		// Attribution experiment only (scenario 5d): remove one validation rule.
		srv.SetValidationRulesFn(func() *rules.Rules {
			r := rules.NewDefaultRules()
			r.RemoveRule(name)
			return r
		})
	}

	var gql http.Handler = srv
	switch mode {
	case "none":
	case "decided":
		srv.SetParserTokenLimit(tokenLimit)
		srv.Use(extension.FixedComplexityLimit(costLimit))
		gql = bodyCap(srv, maxBody)
	case "t08":
		srv.SetParserTokenLimit(t08TokenLimit)
		srv.Use(graph.Bounds{MaxSelections: t08TokenLimit})
		srv.Use(extension.FixedComplexityLimit(costLimit))
		gql = bodyCap(srv, maxBody)
	default:
		log.Fatal("set LIMITS=none, LIMITS=decided or LIMITS=t08")
	}

	mux := http.NewServeMux()
	mux.Handle("POST /graphql", gql)
	mux.Handle("GET /graphql", playground.Handler("AREA", "/graphql")) // GraphiQL
	mux.HandleFunc("GET /debug/stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats.Snapshot())
	})
	mux.HandleFunc("POST /debug/reset", func(w http.ResponseWriter, r *http.Request) {
		stats.Reset()
	})
	log.Printf("LIMITS=%s listening on %s", mode, addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

// bodyCap answers 413 before gqlgen reads the body. It reads at most max+1
// bytes itself (so a chunked body with no Content-Length is covered too), and
// hands gqlgen a copy of what it read.
func bodyCap(next http.Handler, max int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > max {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		b, err := io.ReadAll(io.LimitReader(r.Body, max+1))
		if err != nil {
			http.Error(w, "cannot read body", http.StatusBadRequest)
			return
		}
		if int64(len(b)) > max {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(b))
		next.ServeHTTP(w, r)
	})
}
