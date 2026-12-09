package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// Mode decides how much of an unexpected error a client sees. It changes
// nothing else: the limits are the same in both modes.
type Mode string

const (
	Production  Mode = "production"
	Development Mode = "development"
)

// ParseMode accepts "" as production, so that forgetting to set it is the safe
// choice.
func ParseMode(s string) (Mode, error) {
	switch Mode(s) {
	case "", Production:
		return Production, nil
	case Development:
		return Development, nil
	}
	return "", fmt.Errorf("unknown mode %q: use %q or %q", s, Production, Development)
}

type requestIDKey struct{}

// RequestID is the id of the request ctx belongs to, or "" outside one.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// withRequestID gives every request an id, in its context and in the
// X-Request-Id response header, so that a client quoting an `internal error`
// lets us find its logged detail.
func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b [8]byte
		if _, err := rand.Read(b[:]); err != nil {
			panic(err) // crypto/rand does not fail on a working system
		}
		id := hex.EncodeToString(b[:])
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id)))
	})
}

// errorPresenter lets errors that carry a code through as they are: parse and
// validation errors, the limits, and later authentication. Any other error is
// unexpected: its detail is logged, and a production client only sees
// `internal error` and the request id. Domain failures are result unions in the
// schema, never errors.
func errorPresenter(mode Mode, log *slog.Logger) graphql.ErrorPresenterFunc {
	return func(ctx context.Context, err error) *gqlerror.Error {
		presented := graphql.DefaultErrorPresenter(ctx, err)
		if _, ok := presented.Extensions["code"]; ok {
			return presented
		}
		id := RequestID(ctx)
		log.Error("unexpected error", "request_id", id, "path", presented.Path.String(), "error", err.Error())
		if mode == Production {
			presented.Message = "internal error"
			presented.Locations = nil
			presented.Extensions = nil
		}
		if presented.Extensions == nil {
			presented.Extensions = map[string]any{}
		}
		presented.Extensions["code"] = "INTERNAL_ERROR"
		presented.Extensions["requestId"] = id
		return presented
	}
}

// recoverFunc turns a panic in a resolver into an error for errorPresenter,
// which masks it, and logs the stack.
func recoverFunc(log *slog.Logger) graphql.RecoverFunc {
	return func(ctx context.Context, v any) error {
		log.Error("panic", "request_id", RequestID(ctx), "panic", fmt.Sprint(v), "stack", string(debug.Stack()))
		return fmt.Errorf("panic: %v", v)
	}
}
