# Technology selection: front-end

- Status: Decided. Each half is argued against its alternatives in its case:
  [Do we keep Vue for the web client?](https://github.com/Holo-Org/Area/issues/52) and
  [Do we keep the Vue webapp, packaged with Capacitor, as the Android client?](https://github.com/Holo-Org/Area/issues/55),
  on [the cases' criteria](criteria.md)
- Date: 2026-11-30
- Owners: P2 (mobile and web), P3 (web)

## Decision

**Vue 3** for the web client, and the **same Vue application packaged as an Android app with
Capacitor** for the mobile client. One codebase, two clients.

## The need

The subject asks for two clients that only handle presentation and talk to the application server:

- a web client for common browsers, holding the **workflow builder**, which is web only;
- an Android client that lists workflows, enables and disables them, shows what they did, and lets
  the user set the server's address;
- both at **WCAG AA**, both usable in **two languages** on the whole main flow;
- features are counted on **the less complete client**, so the two must stay at parity.

## Web: Solid, Svelte, Vue

The three were spiked (notes in [`Spikes-frontend/`](https://github.com/Holo-Org/Area/tree/extras/Bootstrap/Spikes-frontend)), then
scored with the Bootstrap's weighted matrix, which was never validated, had no security criterion, and
is now replaced by [the cases' criteria](criteria.md). The notes are qualitative: they record no time
and no shared target. They describe Solid 1: Solid 2.0 came out on 17 November 2026, after the spikes,
and its router, i18n and flow libraries now need it while its form libraries and Vite plugin still
target Solid 1 ([web client case](../cases/02-web-client.md)).

| | Solid 1 | Svelte 5 | Vue 3 |
| --- | --- | --- | --- |
| Reactivity | Fine-grained signals; easy to break by destructuring props | Runes; simple, but tutorials still mix Svelte 4 syntax | Proxy-based, Composition API; virtual DOM |
| Ecosystem | Smallest; more to build by hand | Growing | Largest: Vue Router, Pinia, VueUse, `vue-i18n`, UI kits |
| Tooling | Vite, DevTools less polished | Vite, `svelte-check`, a11y warnings at build | Vite, Vue DevTools, official VS Code extension |
| Documentation | Fewer examples | Clear, but split across two syntaxes | Very clear, with an interactive tutorial |

**The web matrix picked Vue**, 72 / 85 against 69 for Svelte and 50 for Solid
([scored sheets](https://github.com/Holo-Org/Area/blob/extras/Bootstrap/decision/web-matrix.md)). The 3-point gap with Svelte is under the
tiebreak threshold, and Vue wins the tiebreak on the weight-3 criteria, learning and builder support,
27 to 24. The spike notes explain the result: the largest ecosystem, the clearest documentation, and a
speed gap with Solid that does not show at AREA's scale.

**Security criteria.** The front-end holds no business rules and no third-party tokens: the server keeps
the delegated credentials. What remains on the client is the session token, its storage (the Android
Keystore, [#18](https://github.com/Holo-Org/Area/issues/18)), and the login flow, which the mobile spike
already protects with PKCE.

## Mobile: Flutter, React Native, Kotlin Multiplatform, and the Vue webapp

Recorded in full in the
[mobile decision record](https://github.com/Holo-Org/Area/blob/extras/Bootstrap/decision/Decision-mobile.md),
on `extras/Bootstrap`. Its "CORS on the server for the web" is superseded: the web client is served from the server's
origin and needs no CORS ([#17](https://github.com/Holo-Org/Area/issues/17)). In short:

- The webapp was added after the criteria were locked, because nobody had listed it. The criteria and
  the decision rule were applied unchanged.
- Flutter scored 69 / 90 and the webapp 67 / 90, which is inside the 5 % tiebreak band. The tiebreak
  (weight-3 criteria: learning and APK build) gave **27 to 21 for the webapp**.
- The measured evidence: APK build in 2 min 55 against 7 min 03, 3.3 MB against 48.0 MB, and Flutter
  crashed the emulator three times in its default GPU mode. These are the tools' times, not a member's
  learning: the first round's notes say an assistant wrote the code
  ([KMP spike](https://github.com/Holo-Org/Area/blob/extras/Bootstrap/spikes/mobile/kmp/SPIKE.md), "Biais à
  garder en tête"), and the record does not say who ran the webapp and second Flutter spikes.
- **The login protection works on mobile**: system browser, deep link, and a one-time code bound to the
  app's PKCE. Forged deep links and replayed codes are rejected.
- **The main reason beyond the rule**: one codebase keeps the two clients at parity. With Flutter, every
  mobile screen would be written twice, in two languages.

## Accepted costs

| Cost | How we live with it |
| --- | --- |
| `fetch` behaves differently in the browser and in the APK (CORS, then Mixed Content) | The API client takes an `apiFetch` adapter from the platform module: `CapacitorHttp` in the APK, the browser's `fetch` on the web, which is served from the server's origin so the server needs no CORS ([decided](https://github.com/Holo-Org/Area/issues/17)) |
| The APK must reach a server address typed by the user, often plain HTTP | Cleartext traffic is allowed; the setting warns when the address is `http://` outside loopback and private networks. HTTPS comes with App Links, once we have a public domain |
| Rendering depends on the device's WebView | Test on an old Android version; keep CSS to widely supported features |
| Mobile views live in the web codebase | A separate route group; `isNativePlatform()` checks kept in one module |
| Evaluators may call it "the website in an APK" | Defend it with the decision record; every member can describe the Flutter alternative |

The API client of both clients is generated from the committed `schema.graphql`
([ADR-0001](../adr/0001-graphql-instead-of-openapi.md)), not from OpenAPI as the mobile record still
says.

## Review trigger

Revisit if the mobile scope grows beyond lists, toggles and history, or if WebView problems on real devices
cost more than writing the screens twice would have.
