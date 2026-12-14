package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"area/server/api"
)

func report(h http.Handler, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, api.ReportsPath, strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestLegacyReportIsLogged(t *testing.T) {
	h, logs := newHandler(t, api.Production, nil)
	rec := report(h, "application/csp-report", `{"csp-report": {
		"document-uri": "http://127.0.0.1:8080/",
		"blocked-uri": "inline",
		"violated-directive": "script-src-elem",
		"disposition": "report",
		"script-sample": "alert(1)"}}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d, want 204", rec.Code)
	}
	for _, want := range []string{"csp violation", "blocked=inline", "directive=script-src-elem", "disposition=report", `sample=alert(1)`} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log lacks %q: %s", want, logs)
		}
	}
}

func TestReportingAPIReportsAreLogged(t *testing.T) {
	h, logs := newHandler(t, api.Production, nil)
	rec := report(h, "application/reports+json", `[
		{"type": "csp-violation", "age": 10, "url": "http://127.0.0.1:8080/", "user_agent": "test",
		 "body": {"documentURL": "http://127.0.0.1:8080/", "blockedURL": "https://evil.example/x.js",
		          "effectiveDirective": "script-src-elem", "disposition": "report", "lineNumber": 3}},
		{"type": "deprecation", "body": {"id": "x"}}]`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d, want 204", rec.Code)
	}
	if n := strings.Count(logs.String(), "csp violation"); n != 1 {
		t.Fatalf("logged %d violations, want 1: %s", n, logs)
	}
	for _, want := range []string{"blocked=https://evil.example/x.js", "line=3"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log lacks %q: %s", want, logs)
		}
	}
}

func TestReportsRefuseWhatIsNotAReport(t *testing.T) {
	h, logs := newHandler(t, api.Production, nil)
	for _, c := range []struct {
		contentType, body string
		want              int
	}{
		{"application/json", `{"csp-report": {}}`, http.StatusUnsupportedMediaType},
		{"application/csp-report", `not json`, http.StatusBadRequest},
		{"application/reports+json", `{"not": "an array"}`, http.StatusBadRequest},
		{"application/csp-report", `{"csp-report": {"sample": "` + strings.Repeat("x", api.MaxReportBytes) + `"}}`, http.StatusRequestEntityTooLarge},
	} {
		if rec := report(h, c.contentType, c.body); rec.Code != c.want {
			t.Errorf("%s %.30q: status %d, want %d", c.contentType, c.body, rec.Code, c.want)
		}
	}
	if rec := do(h, http.MethodGet, api.ReportsPath, nil); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET: status %d, want 405", rec.Code)
	}
	if strings.Contains(logs.String(), "csp violation") {
		t.Errorf("a refused body was logged: %s", logs)
	}
}

// The API never answers a cross-origin request: the web client shares its
// origin, so no response carries a CORS header, preflight included.
func TestNoCORSHeader(t *testing.T) {
	h, _ := newHandler(t, api.Production, nil)
	for _, method := range []string{http.MethodOptions, http.MethodPost, http.MethodGet} {
		for _, path := range []string{api.Path, api.ReportsPath} {
			req := httptest.NewRequest(method, path, strings.NewReader(`{"query":"{ version }"}`))
			req.Header.Set("Origin", "https://evil.example")
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Access-Control-Request-Method", "POST")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			for name := range rec.Header() {
				if strings.HasPrefix(strings.ToLower(name), "access-control-") {
					t.Errorf("%s %s: %s: %s", method, path, name, rec.Header().Get(name))
				}
			}
		}
	}
}
