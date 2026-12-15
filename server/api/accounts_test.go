package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"area/server/accounts"
	"area/server/api"
	"area/server/graph"
	"area/server/internal/dbtest"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

const strongPassword = "correct horse battery staple"

type accountsAPI struct {
	h    http.Handler
	res  *graph.Resolver
	mail *accounts.MemoryMailer
	pool *pgxpool.Pool
}

func newAccountsAPI(t *testing.T, opts ...api.Option) *accountsAPI {
	t.Helper()
	mail := &accounts.MemoryMailer{}
	svc, err := accounts.New(dbtest.New(t), accounts.Config{Mailer: mail, Log: slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))})
	if err != nil {
		t.Fatal(err)
	}
	res := &graph.Resolver{
		ServerVersion: func(context.Context) (string, error) { return "test", nil },
		Accounts:      svc,
	}
	h := api.New(res, api.Production, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), opts...)
	return &accountsAPI{h: h, res: res, mail: mail}
}

// gql posts one operation, optionally with a Bearer token, and decodes the answer.
func (a *accountsAPI) gql(t *testing.T, token, q string, vars map[string]any) (*httptest.ResponseRecorder, map[string]any, []map[string]any) {
	t.Helper()
	body, err := json.Marshal(map[string]any{"query": q, "variables": vars})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, api.Path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "203.0.113.7:4242"
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	var out struct {
		Data   map[string]any   `json:"data"`
		Errors []map[string]any `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("%v: %s", err, rec.Body)
	}
	return rec, out.Data, out.Errors
}

func field(t *testing.T, data map[string]any, name string) map[string]any {
	t.Helper()
	m, ok := data[name].(map[string]any)
	if !ok {
		t.Fatalf("%s is %#v in %#v", name, data[name], data)
	}
	return m
}

const (
	registerQ = `mutation($i: RegisterInput!) { register(input: $i) { __typename ... on Registered { email } ... on InvalidInput { field reason } ... on TooManyRequests { retryAfterSeconds } } }`
	signInQ   = `mutation($i: SignInInput!) { signIn(input: $i) { __typename ... on SignedIn { token account { username emailConfirmed } } ... on TooManyRequests { retryAfterSeconds } } }`
	meQ       = `{ me { username email emailConfirmed } }`
	confirmQ  = `mutation($c: String!) { confirmEmail(code: $c) { __typename ... on EmailConfirmed { account { emailConfirmed } } ... on WrongCode { attemptsLeft } } }`
)

func TestRegisterConfirmAndSignInOverGraphQL(t *testing.T) {
	a := newAccountsAPI(t)

	_, data, errs := a.gql(t, "", registerQ, map[string]any{"i": map[string]any{
		"username": "alice", "email": "alice@example.com", "password": strongPassword,
	}})
	if len(errs) != 0 || field(t, data, "register")["__typename"] != "Registered" {
		t.Fatalf("%v %v", data, errs)
	}
	sent := a.mail.Sent()
	if len(sent) != 1 || sent[0].To != "alice@example.com" {
		t.Fatalf("%+v", sent)
	}
	code := regexp.MustCompile(`\b\d{6}\b`).FindString(sent[0].Body)

	// Without a token there is no one.
	_, data, errs = a.gql(t, "", meQ, nil)
	if len(errs) != 0 || data["me"] != nil {
		t.Fatalf("me without a session: %v %v", data, errs)
	}

	rec, data, errs := a.gql(t, "", signInQ, map[string]any{"i": map[string]any{"login": "alice", "password": strongPassword}})
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("a response with a token may be cached: %q", rec.Header().Get("Cache-Control"))
	}
	signedIn := field(t, data, "signIn")
	token, _ := signedIn["token"].(string)
	if signedIn["__typename"] != "SignedIn" || token == "" || field(t, signedIn, "account")["emailConfirmed"] != false {
		t.Fatalf("%v", signedIn)
	}

	_, data, errs = a.gql(t, token, meQ, nil)
	if len(errs) != 0 || field(t, data, "me")["username"] != "alice" {
		t.Fatalf("%v %v", data, errs)
	}

	_, data, _ = a.gql(t, token, confirmQ, map[string]any{"c": "abc"})
	if field(t, data, "confirmEmail")["__typename"] != "WrongCode" {
		t.Fatalf("%v", data)
	}
	_, data, errs = a.gql(t, token, confirmQ, map[string]any{"c": code})
	if len(errs) != 0 || field(t, data, "confirmEmail")["__typename"] != "EmailConfirmed" {
		t.Fatalf("%v %v", data, errs)
	}
	_, data, _ = a.gql(t, token, meQ, nil)
	if field(t, data, "me")["emailConfirmed"] != true {
		t.Fatalf("%v", data)
	}

	_, data, errs = a.gql(t, token, `mutation { signOut }`, nil)
	if len(errs) != 0 || data["signOut"] != true {
		t.Fatalf("%v %v", data, errs)
	}
	_, data, _ = a.gql(t, token, meQ, nil)
	if data["me"] != nil {
		t.Fatalf("the token still works after signing out: %v", data)
	}
}

func TestConfirmingNeedsASession(t *testing.T) {
	a := newAccountsAPI(t)
	for _, token := range []string{"", "not-a-token"} {
		_, _, errs := a.gql(t, token, confirmQ, map[string]any{"c": "123456"})
		if len(errs) != 1 || errs[0]["extensions"].(map[string]any)["code"] != "UNAUTHENTICATED" {
			t.Fatalf("token %q: %v", token, errs)
		}
	}
	_, _, errs := a.gql(t, "", `mutation { resendConfirmation { __typename } }`, nil)
	if len(errs) != 1 || errs[0]["extensions"].(map[string]any)["code"] != "UNAUTHENTICATED" {
		t.Fatalf("%v", errs)
	}
}

func TestInvalidInputIsAResultNotAnError(t *testing.T) {
	a := newAccountsAPI(t)
	_, data, errs := a.gql(t, "", registerQ, map[string]any{"i": map[string]any{
		"username": "alice", "email": "alice@example.com", "password": "short",
	}})
	r := field(t, data, "register")
	if len(errs) != 0 || r["__typename"] != "InvalidInput" || r["field"] != "PASSWORD" || r["reason"] != "TOO_SHORT" {
		t.Fatalf("%v %v", data, errs)
	}
}

func TestTheGuardRefusesAnUnconfirmedAccount(t *testing.T) {
	a := newAccountsAPI(t)
	a.gql(t, "", registerQ, map[string]any{"i": map[string]any{"username": "alice", "email": "alice@example.com", "password": strongPassword}})
	_, data, _ := a.gql(t, "", signInQ, map[string]any{"i": map[string]any{"login": "alice", "password": strongPassword}})
	token := field(t, data, "signIn")["token"].(string)
	ctx := accounts.WithRequest(context.Background(), accounts.Request{Token: token})

	_, err := a.res.RequireConfirmed(ctx)
	var ge *gqlerror.Error
	if !errors.As(err, &ge) || ge.Extensions["code"] != "EMAIL_UNCONFIRMED" {
		t.Fatalf("got %v, want an EMAIL_UNCONFIRMED error", err)
	}
	if _, err := a.res.RequireConfirmed(accounts.WithRequest(context.Background(), accounts.Request{})); !errors.As(err, &ge) || ge.Extensions["code"] != "UNAUTHENTICATED" {
		t.Fatalf("got %v, want an UNAUTHENTICATED error", err)
	}

	code := regexp.MustCompile(`\b\d{6}\b`).FindString(a.mail.Sent()[0].Body)
	a.gql(t, token, confirmQ, map[string]any{"c": code})
	if _, err := a.res.RequireConfirmed(ctx); err != nil {
		t.Fatalf("a confirmed account was refused: %v", err)
	}
}

func TestSignInThrottleReachesTheClient(t *testing.T) {
	a := newAccountsAPI(t)
	var last map[string]any
	for i := 0; i < 6; i++ {
		_, data, errs := a.gql(t, "", signInQ, map[string]any{"i": map[string]any{"login": "nobody", "password": "wrong wrong wrong"}})
		if len(errs) != 0 {
			t.Fatal(errs)
		}
		last = field(t, data, "signIn")
	}
	if last["__typename"] != "TooManyRequests" || last["retryAfterSeconds"].(float64) < 1 {
		t.Fatalf("%v", last)
	}
}

func TestClientIP(t *testing.T) {
	req := func(remote string, xff ...string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		r.RemoteAddr = remote
		for _, v := range xff {
			r.Header.Add("X-Forwarded-For", v)
		}
		return r
	}
	for _, c := range []struct {
		name    string
		r       *http.Request
		proxies int
		want    string
	}{
		{"direct", req("203.0.113.7:1234"), 0, "203.0.113.7"},
		{"header ignored without a proxy", req("203.0.113.7:1234", "1.2.3.4"), 0, "203.0.113.7"},
		{"one proxy: the last entry", req("10.0.0.1:80", "1.2.3.4"), 1, "1.2.3.4"},
		{"a spoofed prefix is ignored", req("10.0.0.1:80", "6.6.6.6, 1.2.3.4"), 1, "1.2.3.4"},
		{"two proxies", req("10.0.0.1:80", "6.6.6.6, 1.2.3.4, 10.0.0.2"), 2, "1.2.3.4"},
		{"several header lines", req("10.0.0.1:80", "6.6.6.6", "1.2.3.4"), 1, "1.2.3.4"},
		{"fewer hops than proxies: the connection", req("10.0.0.1:80"), 1, "10.0.0.1"},
		{"ipv6 counts as its /64", req("[2001:db8:1:2:aaaa:bbbb:cccc:dddd]:80"), 0, "2001:db8:1:2::/64"},
		{"ipv4-mapped ipv6", req("[::ffff:203.0.113.7]:80"), 0, "203.0.113.7"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := api.ClientIP(c.r, c.proxies); got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}
