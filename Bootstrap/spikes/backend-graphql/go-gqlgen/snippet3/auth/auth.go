package auth

import (
	"context"
	"net/http"
	"strings"
)

type User struct{ ID string }
type ctxKey struct{}

// Middleware reads the bearer token and stores the user in the request context.
// Stub: a real app verifies the token (JWT / session lookup).
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
			r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, &User{ID: tok}))
		}
		next.ServeHTTP(w, r)
	})
}

func FromContext(ctx context.Context) *User { u, _ := ctx.Value(ctxKey{}).(*User); return u }
