package todoist

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"area/server/catalogue"
	"area/server/connectors"
)

type seen struct {
	method, path, auth, requestID string
	body                          map[string]any
}

func server(t *testing.T, status int, reply string) (*Connector, *[]seen) {
	t.Helper()
	var got []seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(b, &body); err != nil {
			t.Errorf("the request body is not JSON: %v", err)
		}
		got = append(got, seen{r.Method, r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("X-Request-Id"), body})
		w.WriteHeader(status)
		_, _ = io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	c := New("todo-secret")
	c.BaseURL = srv.URL
	return c, &got
}

func call(title, link string) connectors.Call {
	return connectors.Call{Owner: 1, Key: "run-1/node_3", Params: map[string]string{"title": title, "link": link}}
}

func TestATaskIsCreatedWithItsTitleAsALink(t *testing.T) {
	c, got := server(t, 200, `{"id":"1"}`)
	if _, err := c.Perform(context.Background(), call("Review Fix the login", "https://github.com/o/r/pull/7")); err != nil {
		t.Fatal(err)
	}
	g := (*got)[0]
	if g.method != "POST" || g.path != "/tasks" || g.auth != "Bearer todo-secret" {
		t.Errorf("request = %+v", g)
	}
	if want := "[Review Fix the login](https://github.com/o/r/pull/7)"; g.body["content"] != want {
		t.Errorf("content = %q, want %q", g.body["content"], want)
	}
	if len(g.requestID) != 32 {
		t.Errorf("X-Request-Id = %q: a retry could create the task twice", g.requestID)
	}
}

func TestATitleFromAStrangerCannotEndTheLinkEarly(t *testing.T) {
	c, got := server(t, 200, `{}`)
	_, err := c.Perform(context.Background(), call(`x](https://evil.example) [y`, "https://github.com/o/r/pull/7?a=(1)"))
	if err != nil {
		t.Fatal(err)
	}
	want := `[x\](https://evil.example) \[y](https://github.com/o/r/pull/7?a=%281%29)`
	if g := (*got)[0].body["content"]; g != want {
		t.Errorf("content = %q, want %q", g, want)
	}
}

func TestWithoutALinkTheTitleIsPlain(t *testing.T) {
	c, got := server(t, 200, `{}`)
	if _, err := c.Perform(context.Background(), call("Buy milk [2]", "")); err != nil {
		t.Fatal(err)
	}
	if g := (*got)[0].body["content"]; g != "Buy milk [2]" {
		t.Errorf("content = %q", g)
	}
}

func TestWhatIsNotAWebAddressIsRefused(t *testing.T) {
	c, got := server(t, 200, `{}`)
	for _, l := range []string{"javascript:alert(1)", "file:///etc/passwd", "//evil", "not a link", "ftp://x/y"} {
		var pe *connectors.ParamError
		if _, err := c.Perform(context.Background(), call("t", l)); !errors.As(err, &pe) || pe.Param != "link" {
			t.Errorf("%q: got %v", l, err)
		}
		if err := c.Check(context.Background(), 1, map[string]string{"link": l}); err == nil {
			t.Errorf("%q passed Check", l)
		}
	}
	if len(*got) != 0 {
		t.Fatalf("%d requests went out", len(*got))
	}
	// A key path is not known until a run, so it is not judged at save.
	if err := c.Check(context.Background(), 1, map[string]string{"link": "{{ trigger.pr_url }}"}); err != nil {
		t.Errorf("a key path was refused: %v", err)
	}
}

func TestAnEmptyTitleIsRefused(t *testing.T) {
	c, got := server(t, 200, `{}`)
	var pe *connectors.ParamError
	if _, err := c.Perform(context.Background(), call("  ", "")); !errors.As(err, &pe) || pe.Param != "title" || len(*got) != 0 {
		t.Fatalf("got %v after %d requests", err, len(*got))
	}
}

func TestErrorsNameTheStatusAndNeverTheToken(t *testing.T) {
	c, _ := server(t, 401, "Forbidden")
	_, err := c.Perform(context.Background(), call("t", ""))
	if err == nil || !strings.Contains(err.Error(), "401") || strings.Contains(err.Error(), "todo-secret") {
		t.Fatalf("got %v", err)
	}
	if _, err := New("").Perform(context.Background(), call("t", "")); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("without a token: %v", err)
	}
}

func TestTheCatalogueDeclarationIsValid(t *testing.T) {
	reg, err := catalogue.New(Service())
	if err != nil {
		t.Fatal(err)
	}
	a, ok := reg.REAction(CreateTaskID)
	if !ok || len(a.Params) != 2 || !a.Params[0].Required || a.Params[1].Required {
		t.Fatalf("declaration = %+v", a)
	}
}
