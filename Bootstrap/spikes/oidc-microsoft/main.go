// PROTOTYPE, throwaway: can one server accept personal, work and school Microsoft
// accounts through /common while checking that the issuer matches the tenant?
//
//	MS_CLIENT_ID=... MS_CLIENT_SECRET=... go run .
//
// Nothing is stored. Tokens and the secret are never printed or logged.
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	listen      = "127.0.0.1:8765"
	redirectURI = "http://localhost:8765/callback"
	base        = "https://login.microsoftonline.com/common"
)

type attempt struct {
	nonce, verifier string
	expires         time.Time
}

var (
	mu       sync.Mutex
	attempts = map[string]attempt{} // keyed by state, single use
	client   = &http.Client{Timeout: 10 * time.Second}
)

func random() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func login(clientID string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		state, a := random(), attempt{random(), random(), time.Now().Add(10 * time.Minute)}
		mu.Lock()
		attempts[state] = a
		mu.Unlock()
		// Binds the attempt to this browser, so a callback cannot be planted in another one.
		http.SetCookie(w, &http.Cookie{Name: "state", Value: state, Path: "/", MaxAge: 600,
			HttpOnly: true, SameSite: http.SameSiteLaxMode})
		sum := sha256.Sum256([]byte(a.verifier))
		q := url.Values{
			"client_id": {clientID}, "response_type": {"code"}, "redirect_uri": {redirectURI},
			"scope": {"openid profile email"}, "state": {state}, "nonce": {a.nonce},
			"code_challenge":        {base64.RawURLEncoding.EncodeToString(sum[:])},
			"code_challenge_method": {"S256"}, "prompt": {"select_account"},
		}
		http.Redirect(w, r, base+"/oauth2/v2.0/authorize?"+q.Encode(), http.StatusFound)
	}
}

func getJSON(res *http.Response, err error, v any) error {
	if err != nil {
		return err
	}
	defer res.Body.Close()
	return json.NewDecoder(res.Body).Decode(v)
}

func exchange(clientID, secret, code, verifier string) (string, error) {
	var out struct {
		IDToken string `json:"id_token"`
		Error   string `json:"error"`
		Desc    string `json:"error_description"`
	}
	res, err := client.PostForm(base+"/oauth2/v2.0/token", url.Values{
		"client_id": {clientID}, "client_secret": {secret}, "grant_type": {"authorization_code"},
		"code": {code}, "redirect_uri": {redirectURI}, "code_verifier": {verifier},
	})
	if err := getJSON(res, err, &out); err != nil {
		return "", err
	}
	if out.IDToken == "" {
		return "", fmt.Errorf("token endpoint: %s: %s", out.Error, out.Desc)
	}
	return out.IDToken, nil
}

type report struct {
	Verdict string
	Checks  []check
	Facts   [][2]string
}

var page = template.Must(template.New("r").Parse(`<!doctype html><meta charset="utf-8">
<title>PROTOTYPE OIDC Microsoft</title><h1>PROTOTYPE</h1><p><strong>{{.Verdict}}</strong></p>
<ul>{{range .Checks}}<li>{{if .OK}}OK{{else}}FAILED{{end}} : {{.Name}} ({{.Detail}})</li>{{end}}</ul>
<table>{{range .Facts}}<tr><th align="left">{{index . 0}}</th><td>{{index . 1}}</td></tr>{{end}}</table>
<p><a href="/login">Sign in with another account</a></p>`))

func show(w http.ResponseWriter, r report) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	// The terminal gets the same non-secret summary, so results can be copied.
	log.Println(r.Verdict)
	for _, f := range r.Facts {
		log.Printf("  %s: %s", f[0], f[1])
	}
	if err := page.Execute(w, r); err != nil {
		log.Println(err)
	}
}

// short identifies a value across runs without printing it.
func short(s string) string {
	sum := sha256.Sum256([]byte(s))
	return fmt.Sprintf("sha256:%x", sum[:6])
}

func facts(c claims) [][2]string {
	kind := "work or school"
	if c.Tid == personalTenant {
		kind = "personal"
	}
	verified := "claim absent"
	if c.EmailVerified != nil {
		verified = fmt.Sprint(*c.EmailVerified)
	}
	return [][2]string{
		{"account type", kind},
		{"fingerprint of (iss, sub), stable if you sign in again", short(c.Iss + "\x00" + c.Sub)},
		{"email present", fmt.Sprint(c.Email != "")},
		{"email_verified", verified},
		{"preferred_username present", fmt.Sprint(c.PreferredUsername != "")},
	}
}

func callback(clientID, secret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		state := r.URL.Query().Get("state")
		cookie, err := r.Cookie("state")
		mu.Lock()
		a, known := attempts[state]
		bound := err == nil && state != "" && cookie.Value == state
		if known && bound {
			delete(attempts, state)
		}
		mu.Unlock()
		if !known || !bound || time.Now().After(a.expires) {
			show(w, report{Verdict: "REJECTED: unknown, replayed, expired or foreign state"})
			return
		}
		if e := r.URL.Query().Get("error"); e != "" {
			show(w, report{Verdict: "Microsoft refused: " + e + ": " + r.URL.Query().Get("error_description")})
			return
		}
		token, err := exchange(clientID, secret, r.URL.Query().Get("code"), a.verifier)
		if err != nil {
			show(w, report{Verdict: err.Error()})
			return
		}
		var set struct {
			Keys []jwk `json:"keys"`
		}
		res, err := client.Get(base + "/discovery/v2.0/keys")
		if err := getJSON(res, err, &set); err != nil || len(set.Keys) == 0 {
			show(w, report{Verdict: fmt.Sprint("could not read Microsoft's keys: ", err)})
			return
		}
		c, checks, err := verify(token, set.Keys, clientID, a.nonce, time.Now())
		if err != nil {
			show(w, report{Verdict: err.Error(), Checks: checks})
			return
		}
		show(w, report{Verdict: "ACCEPTED", Checks: checks, Facts: facts(c)})
	}
}

func main() {
	clientID, secret := os.Getenv("MS_CLIENT_ID"), strings.TrimSpace(os.Getenv("MS_CLIENT_SECRET"))
	if clientID == "" || secret == "" {
		log.Fatal("set MS_CLIENT_ID and MS_CLIENT_SECRET (see README.md)")
	}
	http.HandleFunc("/login", login(clientID))
	http.HandleFunc("/callback", callback(clientID, secret))
	http.Handle("/", http.RedirectHandler("/login", http.StatusFound))
	log.Println("PROTOTYPE: open http://localhost:8765/login")
	log.Fatal(http.ListenAndServe(listen, nil))
}
