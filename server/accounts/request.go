package accounts

import (
	"context"
	"strings"

	"golang.org/x/text/unicode/norm"
)

func normalisePassword(p string) string { return norm.NFC.String(p) }

// Request is what the HTTP layer tells the resolvers about the caller.
type Request struct {
	IP    string // the client address, after the proxies the server trusts
	Token string // the Bearer token, or ""
}

type requestKey struct{}

func WithRequest(ctx context.Context, r Request) context.Context {
	return context.WithValue(ctx, requestKey{}, r)
}

func RequestFrom(ctx context.Context) Request {
	r, _ := ctx.Value(requestKey{}).(Request)
	return r
}

// BearerToken extracts the token of an "Authorization: Bearer <token>" header.
func BearerToken(header string) string {
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}
