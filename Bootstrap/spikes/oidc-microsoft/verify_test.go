package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"strings"
	"testing"
	"time"
)

const workTenant = "11111111-2222-3333-4444-555555555555"

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func newKey(t *testing.T) *rsa.PrivateKey {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func sign(k *rsa.PrivateKey, alg string, payload map[string]any) string {
	h, _ := json.Marshal(map[string]string{"alg": alg, "kid": "k1"})
	p, _ := json.Marshal(payload)
	body := b64(h) + "." + b64(p)
	sum := sha256.Sum256([]byte(body))
	sig, _ := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, sum[:])
	return body + "." + b64(sig)
}

// Forged tokens signed with a local key: this exercises our rules, not Microsoft.
func TestVerify(t *testing.T) {
	key, other := newKey(t), newKey(t)
	now := time.Now()
	iss := func(tid string) string { return strings.Replace(issuerTemplate, "{tenantid}", tid, 1) }

	cases := []struct {
		name      string
		change    func(map[string]any)
		alg       string
		signer    *rsa.PrivateKey
		keyIssuer string
		rejectAt  string // empty means accepted
	}{
		{name: "work or school account"},
		{name: "personal account", change: func(m map[string]any) {
			m["tid"], m["iss"] = personalTenant, iss(personalTenant)
		}, keyIssuer: iss(personalTenant)},
		{name: "issuer of another tenant", change: func(m map[string]any) { m["iss"] = iss(personalTenant) },
			rejectAt: "issuer matches tenant"},
		{name: "foreign issuer host", change: func(m map[string]any) {
			m["iss"] = "https://evil.example/" + workTenant + "/v2.0"
		}, rejectAt: "issuer matches tenant"},
		{name: "tid is not a GUID", change: func(m map[string]any) { m["tid"], m["iss"] = "common", iss("common") },
			rejectAt: "tenant id shape"},
		{name: "no tid", change: func(m map[string]any) { delete(m, "tid") }, rejectAt: "tenant id shape"},
		{name: "personal-only key signs a work token", keyIssuer: iss(personalTenant),
			rejectAt: "key allowed for issuer"},
		{name: "token for another application", change: func(m map[string]any) { m["aud"] = "someone-else" },
			rejectAt: "audience"},
		{name: "expired", change: func(m map[string]any) { m["exp"] = now.Add(-time.Hour).Unix() },
			rejectAt: "validity period"},
		{name: "not yet valid", change: func(m map[string]any) { m["nbf"] = now.Add(time.Hour).Unix() },
			rejectAt: "validity period"},
		{name: "nonce of another attempt", change: func(m map[string]any) { m["nonce"] = "other" },
			rejectAt: "nonce"},
		{name: "no sub", change: func(m map[string]any) { delete(m, "sub") }, rejectAt: "subject"},
		{name: "alg none", alg: "none", rejectAt: "algorithm"},
		{name: "signed by another key", signer: other, rejectAt: "signature"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := map[string]any{"iss": iss(workTenant), "tid": workTenant, "sub": "s", "aud": "app",
				"nonce": "n", "nbf": now.Unix(), "exp": now.Add(time.Hour).Unix()}
			if tc.change != nil {
				tc.change(m)
			}
			alg, signer, keyIssuer := tc.alg, tc.signer, tc.keyIssuer
			if alg == "" {
				alg = "RS256"
			}
			if signer == nil {
				signer = key
			}
			if keyIssuer == "" {
				keyIssuer = issuerTemplate
			}
			keys := []jwk{{Kid: "k1", Kty: "RSA", N: b64(key.N.Bytes()),
				E: b64(big.NewInt(int64(key.E)).Bytes()), Issuer: keyIssuer}}
			_, checks, err := verify(sign(signer, alg, m), keys, "app", "n", now)
			last := checks[len(checks)-1]
			if tc.rejectAt == "" && err != nil {
				t.Fatalf("should be accepted: %v", err)
			}
			if tc.rejectAt != "" && (err == nil || last.Name != tc.rejectAt) {
				t.Fatalf("want rejection at %q, got %q (err=%v)", tc.rejectAt, last.Name, err)
			}
		})
	}
}
