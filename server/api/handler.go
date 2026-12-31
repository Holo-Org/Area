package api

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"area/server/accounts"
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
func New(res *graph.Resolver, mode Mode, log *slog.Logger, opts ...Option) http.Handler {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	mux := http.NewServeMux()
	for pattern, h := range routes(res, mode, log, o) {
		mux.Handle(pattern, h)
	}
	return withRequestID(mux)
}

// routes is every route the server answers, by its pattern. docs/http-routes.md
// describes each of them.
func routes(res *graph.Resolver, mode Mode, log *slog.Logger, o options) map[string]http.Handler {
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

	return map[string]http.Handler{
		"POST " + Path:        noStore(withCaller(bodyCap(withLoaders(srv, res), MaxBodyBytes), o.trustedProxies)),
		"GET " + Path:         graphiQL("AREA", Path),
		"POST " + ReportsPath: bodyCap(cspReports(log), MaxReportBytes),
		"GET " + HealthPath:   noStore(health(o.dependencies, log)),
	}
}

type options struct {
	trustedProxies int
	dependencies   []dependency
}

// Option configures New.
type Option func(*options)

// WithTrustedProxies says how many reverse proxies stand between the clients
// and the server. Each one appends the address it saw to X-Forwarded-For, so
// the client is the nth entry from the right; with 0, the default, the header
// is ignored and the client is whoever opened the connection. Trusting a header
// nobody sets lets any client pick its own address, and with it escape the
// per-IP limits.
func WithTrustedProxies(n int) Option { return func(o *options) { o.trustedProxies = n } }

// noStore keeps a response, which may carry a session token, out of caches.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// withLoaders gives each request dataloaders of its own, so that nothing loaded
// for one account is served to another.
func withLoaders(next http.Handler, res *graph.Resolver) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(res.WithLoaders(r.Context())))
	})
}

// withCaller puts the client address and the Bearer token in the context, for
// the resolvers that need to know who is asking.
func withCaller(next http.Handler, trustedProxies int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := accounts.WithRequest(r.Context(), accounts.Request{
			IP:    ClientIP(r, trustedProxies),
			Token: accounts.BearerToken(r.Header.Get("Authorization")),
		})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ClientIP is the address the request came from, behind trustedProxies reverse
// proxies. An IPv6 address counts as its /64, since one machine usually holds a
// whole one and could otherwise change address at will.
func ClientIP(r *http.Request, trustedProxies int) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if trustedProxies > 0 {
		var hops []string
		for _, h := range r.Header.Values("X-Forwarded-For") {
			for _, part := range strings.Split(h, ",") {
				hops = append(hops, strings.TrimSpace(part))
			}
		}
		if len(hops) >= trustedProxies {
			host = hops[len(hops)-trustedProxies]
		}
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	addr = addr.Unmap()
	if addr.Is6() {
		if p, err := addr.Prefix(64); err == nil {
			return p.String()
		}
	}
	return addr.String()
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
