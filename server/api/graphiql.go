package api

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"

	"github.com/99designs/gqlgen/graphql/playground"
)

var inlineBlock = regexp.MustCompile(`(?s)<(script|style)>(.*?)</(?:script|style)>`)

// graphiQL serves gqlgen's GraphiQL page, whose scripts and styles come from
// jsDelivr at a pinned version with their SRI hashes. Its Content-Security-Policy
// is the page's own: it allows cdn.jsdelivr.net and the hash of each inline
// script and style the page carries, computed from the page itself, so that a
// gqlgen upgrade cannot leave the two out of step.
func graphiQL(title, endpoint string) http.Handler {
	page := httptest.NewRecorder()
	playground.Handler(title, endpoint).ServeHTTP(page, httptest.NewRequest(http.MethodGet, endpoint, nil))
	body := page.Body.Bytes()

	hashes := map[string][]string{}
	for _, m := range inlineBlock.FindAllSubmatch(body, -1) {
		sum := sha256.Sum256(m[2])
		hashes[string(m[1])] = append(hashes[string(m[1])], "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
	}
	const cdn = "https://cdn.jsdelivr.net"
	csp := strings.Join([]string{
		"default-src 'none'",
		fmt.Sprintf("script-src %s %s", cdn, strings.Join(hashes["script"], " ")),
		fmt.Sprintf("style-src %s %s", cdn, strings.Join(hashes["style"], " ")),
		"connect-src 'self'",
		"img-src 'self' data:",
		"font-src " + cdn + " data:",
		"base-uri 'none'",
		"form-action 'none'",
		"frame-ancestors 'none'",
	}, "; ")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		_, _ = w.Write(body)
	})
}
