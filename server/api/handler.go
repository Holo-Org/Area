package api

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"

	"area/server/graph"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
)

// Path is where the GraphQL endpoint answers POST and GraphiQL answers GET.
const Path = "/graphql"

// New builds the HTTP handler of the server.
//
// Only POST executes GraphQL: no GET, WebSocket, multipart or persisted query,
// and no batching. Introspection and GraphiQL stay on in every mode, since the
// schema is committed in a public repository; the protection is the bounds
// below, not secrecy.
func New(res *graph.Resolver, mode Mode, log *slog.Logger) http.Handler {
	cfg := graph.Config{Resolvers: res}
	graph.Complexity(&cfg.Complexity, res.Registry)
	srv := handler.New(graph.NewExecutableSchema(cfg))
	srv.AddTransport(transport.POST{})
	srv.SetParserTokenLimit(TokenLimit)
	srv.Use(extension.Introspection{})
	srv.Use(bounds{maxSelections: MaxSelections}) // before the cost, which it protects
	srv.Use(extension.FixedComplexityLimit(CostLimit))
	// The deadline wraps the execution itself: a context cancelled in
	// AroundOperations would be cancelled before the response is produced.
	srv.AroundResponses(func(ctx context.Context, next graphql.ResponseHandler) *graphql.Response {
		ctx, cancel := context.WithTimeout(ctx, OperationTimeout)
		defer cancel()
		return next(ctx)
	})
	srv.SetErrorPresenter(errorPresenter(mode, log))
	srv.SetRecoverFunc(recoverFunc(log))

	mux := http.NewServeMux()
	mux.Handle("POST "+Path, bodyCap(srv, MaxBodyBytes))
	mux.Handle("GET "+Path, graphiQL("AREA", Path))
	mux.Handle("POST "+ReportsPath, bodyCap(cspReports(log), MaxReportBytes))
	return withRequestID(mux)
}

// bodyCap answers 413 before gqlgen reads the body. It reads at most max+1 bytes
// itself, so that a chunked body with no Content-Length is covered too, and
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
