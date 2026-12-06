// PROTOTYPE, throwaway. Not for production. See ../README.md.
//
// A minimal OIDC login server, standard library only. It exists to see which
// "return" designs the providers accept, and how the browser gets back to the
// Android app when the user types the server address:
//
//	A  the provider redirects to the typed server address (the Host header)
//	B  the provider redirects to a loopback address (adb reverse maps it)
//	C  the provider redirects to a fixed HTTPS relay page, which forwards the
//	   result to the app by deep link; the app hands it back to the server
//
// The server is the only OIDC client: it holds the client secret, runs the
// code exchange with its own PKCE, and the app proves possession of its own
// PKCE verifier before it gets a session. The ID token's signature is not
// checked: it comes straight from the token endpoint over TLS (OIDC Core
// 3.1.3.7), and #28's prototype already tests our signature rules.
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const callbackPath = "/auth/oidc/callback"

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

var (
	port         = env("PORT", "8080")
	loopbackBase = env("LOOPBACK_BASE", "http://localhost:"+port)
	relayURL     = env("RELAY_URL", "https://holo-org.github.io/playground/oidc-relay/")
	appScheme    = env("APP_SCHEME", "eu.holo.area.oidc")
	client       = &http.Client{Timeout: 15 * time.Second}
)

type provider struct {
	name, issuer, idEnv, secretEnv string
	once                           sync.Once
	authURL, tokenURL              string
	err                            error
}

var providers = map[string]*provider{
	"google": {name: "google", issuer: "https://accounts.google.com", idEnv: "GOOGLE_CLIENT_ID", secretEnv: "GOOGLE_CLIENT_SECRET"},
	"gitlab": {name: "gitlab", issuer: "https://gitlab.com", idEnv: "GITLAB_CLIENT_ID", secretEnv: "GITLAB_CLIENT_SECRET"},
}

func (p *provider) discover() error {
	p.once.Do(func() {
		resp, err := client.Get(p.issuer + "/.well-known/openid-configuration")
		if err != nil {
			p.err = err
			return
		}
		defer resp.Body.Close()
		var d struct {
			Auth  string `json:"authorization_endpoint"`
			Token string `json:"token_endpoint"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&d); err != nil || d.Auth == "" || d.Token == "" {
			p.err = fmt.Errorf("discovery of %s failed: %v", p.name, err)
			return
		}
		p.authURL, p.tokenURL = d.Auth, d.Token
	})
	return p.err
}

// One login in flight, found by its state. Single use, ten minutes.
type pending struct {
	Provider, Design, Ret, AppChallenge string
	Verifier, Nonce, RedirectURI        string
	Created                             time.Time
}

// What the app swaps for a session (designs A and B). Single use, two minutes.
type result struct {
	Provider, FP, AppChallenge string
	Created                    time.Time
}

var (
	mu   sync.Mutex
	pend = map[string]*pending{}
	otcs = map[string]*result{}
)

func randToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func s256(v string) string {
	h := sha256.Sum256([]byte(v))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

func take(state string) *pending {
	mu.Lock()
	defer mu.Unlock()
	p := pend[state]
	delete(pend, state)
	if p == nil || time.Since(p.Created) > 10*time.Minute {
		return nil
	}
	return p
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func readJSON(r *http.Request, v any) error {
	return json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(v)
}

// POST /auth/start {provider, design, ret, challenge} -> {authorize_url, redirect_uri}
func start(w http.ResponseWriter, r *http.Request) {
	var in struct{ Provider, Design, Ret, Challenge string }
	if err := readJSON(r, &in); err != nil || in.Challenge == "" {
		writeJSON(w, 400, map[string]string{"error": "bad request"})
		return
	}
	p := providers[in.Provider]
	if p == nil {
		writeJSON(w, 400, map[string]string{"error": "unknown provider"})
		return
	}
	id := os.Getenv(p.idEnv)
	if id == "" {
		writeJSON(w, 500, map[string]string{"error": p.idEnv + " is not set on the server"})
		return
	}
	if err := p.discover(); err != nil {
		writeJSON(w, 502, map[string]string{"error": err.Error()})
		return
	}
	var redirect string
	switch in.Design {
	case "A":
		// The address the app typed. A real server would not trust the Host header.
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		redirect = scheme + "://" + r.Host + callbackPath
	case "B":
		redirect = loopbackBase + callbackPath
	case "C":
		redirect = relayURL
	default:
		writeJSON(w, 400, map[string]string{"error": "unknown design"})
		return
	}
	st := randToken(16)
	pd := &pending{Provider: p.name, Design: in.Design, Ret: in.Ret, AppChallenge: in.Challenge,
		Verifier: randToken(32), Nonce: randToken(16), RedirectURI: redirect, Created: time.Now()}
	mu.Lock()
	pend[st] = pd
	mu.Unlock()
	q := url.Values{
		"response_type":         {"code"},
		"client_id":             {id},
		"redirect_uri":          {redirect},
		"scope":                 {"openid email profile"},
		"state":                 {st},
		"nonce":                 {pd.Nonce},
		"code_challenge":        {s256(pd.Verifier)},
		"code_challenge_method": {"S256"},
	}
	if p.name == "google" {
		q.Set("prompt", "select_account")
	}
	log.Printf("start    provider=%s design=%s redirect_uri=%s", p.name, in.Design, redirect)
	writeJSON(w, 200, map[string]string{"authorize_url": p.authURL + "?" + q.Encode(), "redirect_uri": redirect})
}

// The code exchange with the provider. Returns the fingerprint of (iss, sub).
func (pd *pending) exchange(code string) (string, error) {
	pr := providers[pd.Provider]
	resp, err := client.PostForm(pr.tokenURL, url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {pd.RedirectURI},
		"client_id":     {os.Getenv(pr.idEnv)},
		"client_secret": {os.Getenv(pr.secretEnv)},
		"code_verifier": {pd.Verifier},
	})
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		var e struct {
			Error       string `json:"error"`
			Description string `json:"error_description"`
		}
		json.Unmarshal(body, &e)
		return "", fmt.Errorf("token endpoint HTTP %d: %s %s", resp.StatusCode, e.Error, e.Description)
	}
	var t struct {
		IDToken string `json:"id_token"`
	}
	json.Unmarshal(body, &t)
	parts := strings.Split(t.IDToken, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("no id_token in the response")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	var c struct {
		Iss, Sub, Nonce string
		Aud             json.RawMessage
		Email           string
		EmailVerified   json.RawMessage `json:"email_verified"`
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return "", err
	}
	if c.Iss != pr.issuer && c.Iss != strings.TrimPrefix(pr.issuer, "https://") {
		return "", fmt.Errorf("unexpected issuer")
	}
	if !strings.Contains(string(c.Aud), os.Getenv(pr.idEnv)) || c.Nonce != pd.Nonce || c.Sub == "" {
		return "", fmt.Errorf("audience, nonce or subject check failed")
	}
	h := sha256.Sum256([]byte(c.Iss + "\x00" + c.Sub))
	log.Printf("identity provider=%s fp=%s email_claim=%t email_verified_claim=%s",
		pd.Provider, hex.EncodeToString(h[:6]), c.Email != "", orNone(string(c.EmailVerified)))
	return hex.EncodeToString(h[:6]), nil
}

func orNone(s string) string {
	if s == "" {
		return "absent"
	}
	return s
}

// GET /auth/oidc/callback (designs A and B): the provider redirects the browser here.
func callback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	pd := take(q.Get("state"))
	if pd == nil {
		log.Printf("callback unknown or expired state")
		http.Error(w, "unknown or expired state", 400)
		return
	}
	if e := q.Get("error"); e != "" {
		log.Printf("callback provider=%s design=%s provider_error=%s", pd.Provider, pd.Design, e)
		returnToApp(w, r, pd, url.Values{"error": {e}})
		return
	}
	fp, err := pd.exchange(q.Get("code"))
	if err != nil {
		log.Printf("callback provider=%s design=%s exchange failed: %v", pd.Provider, pd.Design, err)
		returnToApp(w, r, pd, url.Values{"error": {"exchange_failed"}})
		return
	}
	otc := randToken(16)
	mu.Lock()
	otcs[otc] = &result{Provider: pd.Provider, FP: fp, AppChallenge: pd.AppChallenge, Created: time.Now()}
	mu.Unlock()
	log.Printf("callback provider=%s design=%s ok, returning to the app (%s)", pd.Provider, pd.Design, pd.Ret)
	returnToApp(w, r, pd, url.Values{"code": {otc}})
}

func returnToApp(w http.ResponseWriter, r *http.Request, pd *pending, v url.Values) {
	deep := appScheme + "://cb?" + v.Encode()
	if pd.Ret == "page" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1">
<body style="font:16px system-ui;margin:16px"><h3>PROTOTYPE: back to the app</h3>
<p><a href="%s" style="font-size:20px">Open AREA</a></p></body>`, html.EscapeString(deep))
		return
	}
	http.Redirect(w, r, deep, http.StatusFound)
}

// POST /auth/exchange {code, verifier} (designs A and B) -> {session, provider, fp}
func exchange(w http.ResponseWriter, r *http.Request) {
	var in struct{ Code, Verifier string }
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "bad request"})
		return
	}
	mu.Lock()
	res := otcs[in.Code]
	delete(otcs, in.Code)
	mu.Unlock()
	if res == nil || time.Since(res.Created) > 2*time.Minute || s256(in.Verifier) != res.AppChallenge {
		log.Printf("exchange refused")
		writeJSON(w, 400, map[string]string{"error": "refused"})
		return
	}
	log.Printf("exchange ok provider=%s fp=%s", res.Provider, res.FP)
	writeJSON(w, 200, map[string]string{"session": randToken(16), "provider": res.Provider, "fp": res.FP})
}

// POST /auth/complete {code, state, verifier} (design C): the provider's code
// came through the relay page and the app; only the app's verifier lets it through.
func complete(w http.ResponseWriter, r *http.Request) {
	var in struct{ Code, State, Verifier string }
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "bad request"})
		return
	}
	pd := take(in.State)
	if pd == nil || pd.Design != "C" || s256(in.Verifier) != pd.AppChallenge {
		log.Printf("complete refused")
		writeJSON(w, 400, map[string]string{"error": "refused"})
		return
	}
	fp, err := pd.exchange(in.Code)
	if err != nil {
		log.Printf("complete provider=%s exchange failed: %v", pd.Provider, err)
		writeJSON(w, 502, map[string]string{"error": "exchange_failed"})
		return
	}
	log.Printf("complete ok provider=%s design=C fp=%s", pd.Provider, fp)
	writeJSON(w, 200, map[string]string{"session": randToken(16), "provider": pd.Provider, "fp": fp})
}

func redirectURIs() map[string][]string {
	a := []string{"http://10.0.2.2:" + port + callbackPath}
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, ad := range addrs {
			if ip, ok := ad.(*net.IPNet); ok && ip.IP.To4() != nil && !ip.IP.IsLoopback() {
				a = append(a, "http://"+ip.IP.String()+":"+port+callbackPath)
			}
		}
	}
	return map[string][]string{"A": a, "B": {loopbackBase + callbackPath}, "C": {relayURL}}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/start", start)
	mux.HandleFunc("GET "+callbackPath, callback)
	mux.HandleFunc("POST /auth/exchange", exchange)
	mux.HandleFunc("POST /auth/complete", complete)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "PROTOTYPE, throwaway: OIDC return to the Android app")
		for _, k := range []string{"A", "B", "C"} {
			fmt.Fprintf(w, "design %s redirect URIs: %s\n", k, strings.Join(redirectURIs()[k], "  "))
		}
	})
	for _, p := range providers {
		log.Printf("provider %-6s client id set: %t, secret set: %t", p.name, os.Getenv(p.idEnv) != "", os.Getenv(p.secretEnv) != "")
	}
	uris := redirectURIs()
	for _, k := range []string{"A", "B", "C"} {
		log.Printf("design %s redirect URIs: %s", k, strings.Join(uris[k], "  "))
	}
	log.Printf("listening on 0.0.0.0:%s", port)
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, mux))
}
