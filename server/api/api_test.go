package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"area/server/api"
	"area/server/graph"
)

type response struct {
	Data   map[string]any `json:"data"`
	Errors []struct {
		Message    string         `json:"message"`
		Extensions map[string]any `json:"extensions"`
	} `json:"errors"`
}

func (r response) code(t *testing.T) string {
	t.Helper()
	if len(r.Errors) != 1 {
		t.Fatalf("want exactly one error, got %+v", r.Errors)
	}
	code, _ := r.Errors[0].Extensions["code"].(string)
	return code
}

func newHandler(t *testing.T, mode api.Mode, version func(context.Context) (string, error)) (http.Handler, *bytes.Buffer) {
	t.Helper()
	if version == nil {
		version = func(context.Context) (string, error) { return "test", nil }
	}
	logs := &bytes.Buffer{}
	h := api.New(&graph.Resolver{ServerVersion: version}, mode, slog.New(slog.NewTextHandler(logs, nil)))
	return h, logs
}

func do(h http.Handler, method, target string, body io.Reader) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, body))
	return rec
}

func query(t *testing.T, h http.Handler, q string) (*httptest.ResponseRecorder, response) {
	t.Helper()
	payload, err := json.Marshal(map[string]string{"query": q})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, api.Path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var resp response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("status %d, body is not a GraphQL response: %q", rec.Code, rec.Body.String())
	}
	return rec, resp
}

// repeated is "{ version version … }": n selections of one cheap field.
func repeated(n int) string { return "{" + strings.Repeat(" version", n) + " }" }

func TestPostAnswers(t *testing.T) {
	h, _ := newHandler(t, api.Production, nil)
	rec, resp := query(t, h, "{ version }")
	if rec.Code != http.StatusOK || resp.Data["version"] != "test" {
		t.Fatalf("status %d, response %+v", rec.Code, resp)
	}
}

func TestOnlyPostExecutes(t *testing.T) {
	h, _ := newHandler(t, api.Production, nil)
	for _, method := range []string{http.MethodPut, http.MethodDelete, http.MethodPatch} {
		if rec := do(h, method, api.Path, strings.NewReader(`{"query":"{ version }"}`)); rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: status %d, want 405", method, rec.Code)
		}
	}
	// A GET carrying a query gets the GraphiQL page, never a result.
	rec := do(h, http.MethodGet, api.Path+"?query=%7Bversion%7D", nil)
	if !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") || strings.Contains(rec.Body.String(), `"data"`) {
		t.Errorf("GET executed or did not serve the page: %q", rec.Header().Get("Content-Type"))
	}
	// Batching is refused.
	rec = do(h, http.MethodPost, api.Path, strings.NewReader(`[{"query":"{ version }"},{"query":"{ version }"}]`))
	if strings.Contains(rec.Body.String(), `"version"`) {
		t.Errorf("a batch was executed: %s", rec.Body)
	}
}

func TestGraphiQLOpensInEveryMode(t *testing.T) {
	for _, mode := range []api.Mode{api.Production, api.Development} {
		h, _ := newHandler(t, mode, nil)
		rec := do(h, http.MethodGet, api.Path, nil)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "GraphiQL") {
			t.Fatalf("%s: GraphiQL did not open: status %d", mode, rec.Code)
		}
	}
}

// The page's CSP must name the hash of every inline block the page carries, and
// every script or stylesheet it pulls from jsDelivr must carry its SRI hash.
func TestGraphiQLPageAndPolicyAgree(t *testing.T) {
	h, _ := newHandler(t, api.Production, nil)
	rec := do(h, http.MethodGet, api.Path, nil)
	page, csp := rec.Body.String(), rec.Header().Get("Content-Security-Policy")

	for _, block := range regexp.MustCompile(`(?s)<(?:script|style)>(.*?)</(?:script|style)>`).FindAllString(page, -1) {
		if !regexp.MustCompile(`'sha256-[A-Za-z0-9+/=]+'`).MatchString(csp) {
			t.Fatalf("an inline block %.30q… but no hash in %q", block, csp)
		}
	}
	for _, tag := range regexp.MustCompile(`(?s)<(?:script|link)[^>]*(?:src|href)="https://[^>]*>`).FindAllString(page, -1) {
		if !strings.Contains(tag, "https://cdn.jsdelivr.net/") {
			t.Errorf("an asset outside jsDelivr: %s", tag)
		}
		if !strings.Contains(tag, `integrity="sha`) {
			t.Errorf("an asset without SRI: %s", tag)
		}
	}
	for _, want := range []string{"default-src 'none'", "https://cdn.jsdelivr.net", "font-src https://cdn.jsdelivr.net data:", "frame-ancestors 'none'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP lacks %q: %s", want, csp)
		}
	}
}

func TestBodyOver64KiBIs413(t *testing.T) {
	h, _ := newHandler(t, api.Production, nil)
	padding := strings.Repeat(" ", api.MaxBodyBytes)
	body := `{"query":"{ version }","extensions":"` + padding + `"}`

	// With a Content-Length, and chunked, without one.
	rec := do(h, http.MethodPost, api.Path, strings.NewReader(body))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("with Content-Length: status %d, want 413", rec.Code)
	}
	req := httptest.NewRequest(http.MethodPost, api.Path, io.NopCloser(strings.NewReader(body)))
	req.ContentLength = -1
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("chunked: status %d, want 413", rec.Code)
	}
}

func TestLimits(t *testing.T) {
	h, _ := newHandler(t, api.Production, nil)

	// 64 KiB of tokens, spread so that no other limit trips first.
	tooManyTokens := "{" + strings.Repeat(" version", api.TokenLimit) + " }"

	// 1,001 selections of a field costing 1 each.
	overCost := repeated(api.CostLimit + 1)

	// A fragment of 1,000 fields spread three times: 3,000 fields once expanded,
	// in a few thousand bytes.
	overFields := "fragment F on Query {" + strings.Repeat(" version", 1000) + " } { ...F ...F ...F }"

	// 25 levels of two spreads each: 2^25 fields once expanded, in 1 KB.
	var bomb strings.Builder
	bomb.WriteString("{ ...F0 }")
	for i := 0; i < 25; i++ {
		bomb.WriteString(" fragment F" + itoa(i) + " on Query { ...F" + itoa(i+1) + " ...F" + itoa(i+1) + " }")
	}
	bomb.WriteString(" fragment F25 on Query { version }")

	twoRoots := "{ a: __schema { queryType { name } } b: __schema { queryType { name } } }"
	mixedRoots := `{ __schema { queryType { name } } __type(name: "Query") { name } }`

	for _, tc := range []struct {
		name, query, code string
	}{
		{"tokens", tooManyTokens, "GRAPHQL_PARSE_FAILED"},
		{"cost", overCost, "COMPLEXITY_LIMIT_EXCEEDED"},
		{"fields once fragments are expanded", overFields, api.CodeSelectionLimit},
		{"fragment bomb", bomb.String(), api.CodeSelectionLimit},
		{"two __schema", twoRoots, api.CodeIntrospectionLimit},
		{"__schema and __type", mixedRoots, api.CodeIntrospectionLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := time.Now()
			_, resp := query(t, h, tc.query)
			if got := resp.code(t); got != tc.code {
				t.Errorf("code %q, want %q (%s)", got, tc.code, resp.Errors[0].Message)
			}
			if took := time.Since(start); took > 100*time.Millisecond {
				t.Errorf("refused after %v, want under 100 ms", took)
			}
		})
	}

	for name, q := range map[string]string{
		"at the cost limit":     repeated(api.CostLimit),
		"one introspection":     "{ __schema { queryType { name } } }",
		"one __type":            `{ __type(name: "Query") { name } }`,
		"a fragment used twice": "fragment F on Query { version } { a: version ...F ...F }",
	} {
		t.Run("allows "+name, func(t *testing.T) {
			if _, resp := query(t, h, q); len(resp.Errors) != 0 {
				t.Errorf("refused: %+v", resp.Errors)
			}
		})
	}
}

func itoa(i int) string { return strconv.Itoa(i) }

func TestUnexpectedErrorIsMaskedInProduction(t *testing.T) {
	const secret = "pq: password authentication failed for user area"
	for name, version := range map[string]func(context.Context) (string, error){
		"error": func(context.Context) (string, error) { return "", errors.New(secret) },
		"panic": func(context.Context) (string, error) { panic(secret) },
	} {
		t.Run(name, func(t *testing.T) {
			h, logs := newHandler(t, api.Production, version)
			rec, resp := query(t, h, "{ version }")

			if len(resp.Errors) != 1 || resp.Errors[0].Message != "internal error" {
				t.Fatalf("response %+v", resp.Errors)
			}
			id, _ := resp.Errors[0].Extensions["requestId"].(string)
			if id == "" || id != rec.Header().Get("X-Request-Id") {
				t.Errorf("request id %q in the error, %q in the header", id, rec.Header().Get("X-Request-Id"))
			}
			if strings.Contains(rec.Body.String(), secret) {
				t.Errorf("the client saw the detail: %s", rec.Body)
			}
			if !strings.Contains(logs.String(), secret) || !strings.Contains(logs.String(), id) {
				t.Errorf("the detail and the request id are not both logged: %s", logs)
			}
		})
	}
}

func TestDevelopmentUnmasksOnlyTheDetail(t *testing.T) {
	h, _ := newHandler(t, api.Development, func(context.Context) (string, error) { return "", errors.New("boom") })
	_, resp := query(t, h, "{ version }")
	if len(resp.Errors) != 1 || resp.Errors[0].Message != "boom" || resp.Errors[0].Extensions["requestId"] == "" {
		t.Fatalf("response %+v", resp.Errors)
	}

	// The limits are the same in development.
	_, resp = query(t, h, repeated(api.CostLimit+1))
	if resp.code(t) != "COMPLEXITY_LIMIT_EXCEEDED" {
		t.Errorf("the cost limit is off in development: %+v", resp.Errors)
	}
}

func TestCodedErrorsPassAsTheyAre(t *testing.T) {
	h, logs := newHandler(t, api.Production, nil)
	_, resp := query(t, h, "{ nope }")
	if resp.code(t) != "GRAPHQL_VALIDATION_FAILED" || !strings.Contains(resp.Errors[0].Message, "nope") {
		t.Errorf("response %+v", resp.Errors)
	}
	if logs.Len() != 0 {
		t.Errorf("a client mistake was logged as unexpected: %s", logs)
	}
}

func TestOperationDeadline(t *testing.T) {
	h, _ := newHandler(t, api.Production, func(ctx context.Context) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	})
	start := time.Now()
	_, resp := query(t, h, "{ version }")
	if took := time.Since(start); took < api.OperationTimeout-time.Second || took > api.OperationTimeout+2*time.Second {
		t.Errorf("the operation ended after %v, want about %v", took, api.OperationTimeout)
	}
	if len(resp.Errors) != 1 || resp.Errors[0].Message != "internal error" {
		t.Errorf("response %+v", resp.Errors)
	}
}

func TestRequestIDsDiffer(t *testing.T) {
	h, _ := newHandler(t, api.Production, nil)
	a, b := do(h, http.MethodGet, api.Path, nil), do(h, http.MethodGet, api.Path, nil)
	if a.Header().Get("X-Request-Id") == "" || a.Header().Get("X-Request-Id") == b.Header().Get("X-Request-Id") {
		t.Errorf("ids %q and %q", a.Header().Get("X-Request-Id"), b.Header().Get("X-Request-Id"))
	}
}

func TestParseMode(t *testing.T) {
	for in, want := range map[string]api.Mode{"": api.Production, "production": api.Production, "development": api.Development} {
		if got, err := api.ParseMode(in); err != nil || got != want {
			t.Errorf("ParseMode(%q) = %q, %v", in, got, err)
		}
	}
	if _, err := api.ParseMode("staging"); err == nil {
		t.Error("an unknown mode was accepted")
	}
}
