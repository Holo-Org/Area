# PROTOTYPE: Microsoft sign-in with personal, work and school accounts

Throwaway code for [Which OIDC providers do we accept, and how does an external identity link to a local
user?](https://github.com/Holo-Org/Area/issues/28). Not for production.

## Question

Through the `/common` endpoint, can one server accept personal, work and school accounts while rejecting a
token whose issuer does not match its tenant?

## What it checks

`verify.go` stops at the first failure: RS256 only, signature by a published key, `tid` shaped as a GUID, `iss`
equal to `https://login.microsoftonline.com/<tid>/v2.0`, signing key allowed for that issuer, audience, validity
period, nonce, and a `sub`. The login also uses PKCE and a single-use `state` bound to the browser.

The key check matters: Microsoft publishes an `issuer` on each signing key. On 2026-12-01 the `/common` key set
held keys with the `{tenantid}` template and keys restricted to the personal-account tenant.

## 1. Offline tests

```bash
go test -v ./...
```

They use tokens signed with a local key. They test our rules, **not** Microsoft's behaviour.

## 2. Real sign-in

Register an application in the Microsoft Entra admin center (menu names may differ):

- supported accounts: any organisational directory **and** personal Microsoft accounts;
- platform **Web**, redirect URI `http://localhost:8765/callback`;
- create a client secret. Never commit it or paste it in a chat or an issue.

Then, in your own terminal, from this directory (the second command asks for the secret without showing it):

```bash
export MS_CLIENT_ID='<application (client) id>'
```

```bash
read -rs "MS_CLIENT_SECRET?Client secret: " && export MS_CLIENT_SECRET
```

```bash
go run .
```

The `read` syntax above is for zsh. Open <http://localhost:8765/login>.

## Results

All cases were run by hand. The page shows no token, address or raw identifier.

| Case | Expected | Observed |
| --- | --- | --- |
| Personal account | ACCEPTED, type `personal` | 2026-12-01: passed (reported by the tester) |
| School account | ACCEPTED, type `work or school`, unless the school requires admin consent | 2026-12-01, one account: type `work or school`, email and `preferred_username` present |
| Same account twice | Same fingerprint of `(iss, sub)` | 2026-12-01: passed (reported by the tester) |
| Cancel on Microsoft's page | Refusal shown, nothing accepted | 2026-12-01: passed (reported by the tester) |
| `email_verified` for both account types | Record what the page shows | School: claim absent. Personal: value not reported |

A refusal by the school is a valid result: record the `AADSTS` error code.

## Limits

- Standard library only, to download nothing. `coreos/go-oidc`, named in the Go spike, was **not** tested: check how
  it handles the templated issuer of `/common` and the per-key issuer before relying on it.
- Keys are fetched at each login, with no cache or rotation handling.
- It does not cover the Android deep link, account creation or linking, or the other two providers.
- The real sign-in cannot show a rejected issuer: only the offline tests do.
