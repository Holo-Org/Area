// PROTOTYPE, throwaway. Production code should rely on a maintained OIDC library.
package main

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"
)

const (
	issuerTemplate = "https://login.microsoftonline.com/{tenantid}/v2.0"
	// Tenant that Microsoft uses for every personal account.
	personalTenant = "9188040d-6c67-4c5b-b112-36a304b66dad"
	clockSkew      = 2 * time.Minute
)

var guid = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type jwk struct {
	Kid    string `json:"kid"`
	Kty    string `json:"kty"`
	N      string `json:"n"`
	E      string `json:"e"`
	Issuer string `json:"issuer"` // Microsoft extension: who this key may sign for.
}

type claims struct {
	Iss               string `json:"iss"`
	Sub               string `json:"sub"`
	Tid               string `json:"tid"`
	Aud               string `json:"aud"`
	Exp               int64  `json:"exp"`
	Nbf               int64  `json:"nbf"`
	Nonce             string `json:"nonce"`
	Email             string `json:"email"`
	EmailVerified     *bool  `json:"email_verified"`
	PreferredUsername string `json:"preferred_username"`
}

type check struct {
	Name   string
	OK     bool
	Detail string
}

func decodeSegment(s string, v any) error {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

func publicKey(k jwk) (*rsa.PublicKey, error) {
	n, err := base64.RawURLEncoding.DecodeString(k.N)
	if err != nil {
		return nil, err
	}
	e, err := base64.RawURLEncoding.DecodeString(k.E)
	if err != nil {
		return nil, err
	}
	if k.Kty != "RSA" || len(n) == 0 || len(e) == 0 {
		return nil, errors.New("not a usable RSA key")
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}, nil
}

// verify runs the checks in order and stops at the first failure. Claims are only
// trustworthy when the returned error is nil.
func verify(token string, keys []jwk, clientID, nonce string, now time.Time) (claims, []check, error) {
	var c claims
	var done []check
	step := func(name string, ok bool, detail string) error {
		done = append(done, check{name, ok, detail})
		if !ok {
			return fmt.Errorf("rejected at %q: %s", name, detail)
		}
		return nil
	}

	parts := strings.Split(token, ".")
	var header struct{ Alg, Kid string }
	ok := len(parts) == 3 && decodeSegment(parts[0], &header) == nil
	if err := step("token format", ok, "three base64url parts"); err != nil {
		return c, done, err
	}
	if err := step("algorithm", header.Alg == "RS256", "alg="+header.Alg+", only RS256"); err != nil {
		return c, done, err
	}

	var key *jwk
	for i := range keys {
		if keys[i].Kid == header.Kid && header.Kid != "" {
			key = &keys[i]
		}
	}
	if err := step("known signing key", key != nil, "kid found in Microsoft's key set"); err != nil {
		return c, done, err
	}

	pub, keyErr := publicKey(*key)
	sig, sigErr := base64.RawURLEncoding.DecodeString(parts[2])
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	ok = keyErr == nil && sigErr == nil && rsa.VerifyPKCS1v15(pub, crypto.SHA256, digest[:], sig) == nil
	if err := step("signature", ok, "RS256 over header and payload"); err != nil {
		return c, done, err
	}
	if err := step("claims readable", decodeSegment(parts[1], &c) == nil, "JSON payload, single audience"); err != nil {
		return c, done, err
	}
	if err := step("tenant id shape", guid.MatchString(c.Tid), "tid is a GUID"); err != nil {
		return c, done, err
	}

	// The central check: the issuer must be the one of the token's own tenant.
	want := strings.Replace(issuerTemplate, "{tenantid}", c.Tid, 1)
	if err := step("issuer matches tenant", c.Iss == want, "iss must equal the template filled with tid"); err != nil {
		return c, done, err
	}
	// Some keys are restricted to one tenant: the key must be allowed for this issuer.
	keyIssuer := strings.Replace(key.Issuer, "{tenantid}", c.Tid, 1)
	if err := step("key allowed for issuer", keyIssuer == c.Iss, "the key's own issuer covers this tenant"); err != nil {
		return c, done, err
	}
	if err := step("audience", c.Aud == clientID, "aud is our application"); err != nil {
		return c, done, err
	}
	ok = c.Exp != 0 && now.Before(time.Unix(c.Exp, 0).Add(clockSkew)) &&
		!now.Add(clockSkew).Before(time.Unix(c.Nbf, 0))
	if err := step("validity period", ok, "not expired, already valid"); err != nil {
		return c, done, err
	}
	if err := step("nonce", nonce != "" && c.Nonce == nonce, "nonce of this login attempt"); err != nil {
		return c, done, err
	}
	if err := step("subject", c.Sub != "", "sub is present"); err != nil {
		return c, done, err
	}
	return c, done, nil
}
