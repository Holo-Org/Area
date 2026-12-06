# PROTOTYPE: how the OIDC sign-in returns to the Android app

Throwaway code for the wayfinder ticket [How does the OIDC sign-in return to the Android app when the user
configures the server address?](https://github.com/Holo-Org/Area/issues/35). Not for production, not the mobile
client. The verdict and the evidence are in the ticket's resolution comment; this file says how to run it again.

## Question

The server is the only OIDC client ([decided](https://github.com/Holo-Org/Area/issues/28)), and the app receives a
single-use code through a deep link. The provider redirects the **browser** to a registered URI, and the user types
the server address in the app. Which redirect URI do we register, and does the sign-in return to the app?

## The three designs

| | The provider redirects the browser to | Needs |
| --- | --- | --- |
| **A** | `<typed server address>/auth/oidc/callback` | every possible address registered |
| **B** | `http://localhost:8080/auth/oidc/callback` | `adb reverse tcp:8080 tcp:8080`: the phone's loopback reaches the Mac |
| **C** | a fixed HTTPS relay page, which forwards `code` and `state` to the app by deep link; the app hands them to the server | one registered HTTPS address, a public page |

In **A** and **B** the server exchanges the provider's code, then returns a single-use code to the app by deep link,
bound to the app's PKCE. In **C** the provider's code travels through the page and the app; the server accepts it
only with the app's PKCE verifier. The client secret and the provider tokens never leave the server.

## What is here

- `app/`: the Capacitor app of the [Nix APK prototype](https://github.com/Holo-Org/Area/tree/prototype/nix-apk), which this branch is based on, with one test page (`app/www/index.html`), a
  `eu.holo.area.oidc://` intent filter, cleartext traffic allowed, and a `MainActivity` that hands the deep link to
  the page. Requests go through `CapacitorHttp`, as [decided](https://github.com/Holo-Org/Area/issues/17).
- `server/`: standard library Go, about 380 lines. `POST /auth/start`, `GET /auth/oidc/callback`,
  `POST /auth/exchange`, `POST /auth/complete`. It prints the redirect URIs to register when it starts.
- `relay/oidc-relay/index.html`: the relay page of design C, served by GitHub Pages from `Holo-Org/playground`.

## Run

```sh
nix build .#apk-debug
adb install -r result/app-debug.apk
adb reverse tcp:8080 tcp:8080          # design B
```

Register an application at Google and one at GitLab.com (below), then, from `server/`, with the secrets in the
environment of your own terminal only (never in a chat, an issue or a file):

```sh
GOOGLE_CLIENT_ID=... GOOGLE_CLIENT_SECRET=... GITLAB_CLIENT_ID=... GITLAB_CLIENT_SECRET=... go run .
```

Nushell users: `nu run.nu` from this directory asks for the four values (the secrets are not echoed) and runs the
server with them in its environment only.

In the app, type the server address, pick a provider and a design, and press "Sign in".

## 1. Registration test

Add each URI to each application and write down whether the provider accepts it, with its exact message.

- Google: Cloud Console, APIs and Services, Credentials, OAuth client ID, type **Web application**. The consent
  screen is External, in Testing, with your account as a test user. Scopes: `openid`, `email`, `profile`.
- GitLab.com: User settings, Applications. Confidential, scopes `openid`, `profile`, `email`.

Run on 6 Dec 2026. Google's console was in French; its messages are quoted as shown, with a translation.

| URI | Design | Google | GitLab.com |
| --- | --- | --- | --- |
| `http://192.168.1.17:8080/auth/oidc/callback` (the Mac on the LAN) | A | **rejected**, twice (see below) | accepted |
| `http://10.0.2.2:8080/auth/oidc/callback` (the emulator's alias) | A | **rejected**, the same two messages | accepted |
| `http://localhost:8080/auth/oidc/callback` | B | accepted | accepted |
| `https://holo-org.github.io/playground/oidc-relay/` | C | accepted | accepted |

Google's two messages: "Redirection non valide : l'URI doit se terminer par une extension de domaine public de
premier niveau, telle que .com ou .org." (the URI must end in a public top-level domain such as .com or .org) and
"Redirection non valide : vous devez utiliser un principal domaine privé valide." (you must use a valid private
top-level domain).

## 2. Sign-in cases

Phone: Android 16, Chrome, on the Mac's Wi-Fi for design A. The person signing in did every provider sign-in and
consent tap. "No tap" below means no tap on the relay page or on an "open in app" prompt.

| Case | Expected | Observed |
| --- | --- | --- |
| A, LAN address, Google | refused at registration | refused at sign-in too: "Error 400: invalid_request", "device_id and device_name are required for private IP: http://192.168.1.17:8080/auth/oidc/callback" |
| A, LAN address, GitLab.com | unknown | the provider redirects to the plain-HTTP LAN address and the app gets its code, with the server's 302 and with the "page with a link" variant. The first attempt did not return to the app; going back to the app and pressing "Sign in" again did. The cause is not established |
| B, Google | signs in, returns to the app | returns to the app |
| B, GitLab.com | signs in, returns to the app | returns to the app, but only after another app of the phone was removed (see below) |
| C, Google (the page forwards, no 302 possible) | returns to the app, perhaps with a tap | returns to the app, no tap on the relay page |
| C, GitLab.com | returns to the app, perhaps with a tap | returns to the app, no tap on the relay page |
| A or B, "page with a link" instead of 302 | same result | A on GitLab.com: same result. B: not run |
| C with a wrong app verifier | server refuses | refused, the provider is not contacted, and the state is burnt: the right verifier then fails too (one guess) |
| C with an invented code and the right verifier | server refuses | 502 `exchange_failed`: the provider refused the code |
| C with an unknown or expired state | server refuses | refused. The first real attempt, which took the person about an hour (a meal), hit the server's 10-minute state lifetime |

The identity the server derives (a fingerprint of `iss` and `sub`, printed in the app) was the same through every
design for a given provider: `9205a76a46de` for GitLab.com, `a7ea26c72e0a` for Google.

Observations that were not planned:

- B on the phone: a Chrome WebAPK installed by another project (it claimed `http://localhost`, any port) took the
  callback, loaded it twice, and burnt the single-use state ("unknown or expired state"). B worked once that app
  was removed. Any app or installed web page that claims `localhost` breaks B.
- Stopping Chrome (`am force-stop`) cleared the GitLab.com session cookie, so the next sign-in asked for the
  password again.
- Google's callback carries `iss`, `scope`, `authuser` and `prompt` besides `code` and `state`. The relay forwards
  the whole query string.

## Limits

- The ID token's signature is not checked (it comes from the token endpoint over TLS); [the Microsoft
  prototype](https://github.com/Holo-Org/Area/tree/prototype/oidc-microsoft) tests
  our signature rules.
- Design A trusts the `Host` header to build the redirect URI. A provider only accepts registered URIs, so a forged
  header cannot send a code elsewhere, but a real server would not derive its address from it.
- Only the warm start is handled: the app must be alive when the browser returns. A real client would use
  `@capacitor/app` and `@capacitor/browser`. The cold start was not tested.
- Not tested: a typed public hostname with HTTPS on Google, the `127.0.0.1` loopback form, and a phone that never
  opened Chrome before (a first-time "open in app?" prompt for the custom scheme).
- The relay was served from `Holo-Org/playground` (GitHub Pages) for the tests only, then removed: the repository was
  public for 63 minutes, 12:30 to 13:34 UTC on 6 Dec 2026, and is private again.
- The two provider applications (a Google project in Testing, a GitLab.com application) are throwaway; their secrets
  were typed into the server's terminal and are in no file of this directory.
- Android App Links (HTTPS) are not tested: they need a file at the root of a domain, and GitHub Pages of one
  repository does not give that.
- Microsoft is not tested for real: nobody here has its application registration. Its documented rules are cited
  in the resolution.
