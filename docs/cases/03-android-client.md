# Do we keep the Vue webapp, packaged with Capacitor, as the Android client?

| | |
| --- | --- |
| Ticket | [Do we keep the Vue webapp, packaged with Capacitor, as the Android client?](https://github.com/Holo-Org/Area/issues/55) |
| Lead | P2 |
| Ready by | Defence: MVP, Tue 15 Dec 2026 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/55#issuecomment-7498353377) |
| Verdict | **Keep**, on two conditions |
| Evidence taken | 7 December 2026 |
| Criteria | [3. Android client](../plan/criteria.md#3-android-client) |

## The need

The Android client lists workflows, enables and disables them, shows what they did, signs the user in and
lets them set the server's address. The builder stays on the web. Features are counted on the less complete
client, so the two must stay at parity. Sign-in goes through the system browser and returns to the app by a
deep link, with PKCE.

[Which technology should the mobile client use?](https://github.com/Holo-Org/Area/issues/4) chose the web
client packaged with Capacitor (`decision/Decision-mobile.md` on `extras/Bootstrap`): Flutter scored 69 of 90 and the
webapp 67, inside the tiebreak band, and the weight-3 criteria gave 27 to 21 for the webapp. Since then:
the APK builds through Nix ([#16](https://github.com/Holo-Org/Area/issues/16)), the sign-in returns through a
fixed HTTPS relay ([#35](https://github.com/Holo-Org/Area/issues/35), hosted per
[#44](https://github.com/Holo-Org/Area/issues/44)), requests go through `CapacitorHttp`
([#17](https://github.com/Holo-Org/Area/issues/17)), and the session token is kept by a Keystore-backed plugin
([#18](https://github.com/Holo-Org/Area/issues/18)).

## The alternatives

Gate item of this case: it produces an installable Android application.

| Alternative | Gate | Argued |
| --- | --- | --- |
| The Vue webapp with Capacitor | Capacitor 8.6.3 (MIT, 25 November 2026); APK built and installed (#16) | Yes |
| Flutter | APK built and installed in the Bootstrap spike | Yes |
| React Native | APK built in the Bootstrap spike, on the third attempt | Yes |
| Kotlin Multiplatform, with Compose | APK built in the Bootstrap spike (3 min 47, 10.2 MB); scored provisionally, 55 of 90 | Yes |

A plain PWA fails the gate: it is not an installable APK. A Trusted Web Activity needs a public HTTPS domain
for each server address a user types, and reaches no native plugin; it is not argued.

Capacitor 9 came out on 30 November 2026 (minimum SDK 26, target 37). #18 kept the team on 8 that day, since
no Keystore plugin documented 9 yet; the chosen plugin has since released 9.0.0, for Capacitor 9 only (1
December). When Capacitor 8 stops receiving fixes is not published.

## The criteria and the evidence

### Parity with the web client, since features are counted on the less complete client (decisive)

With Capacitor, a mobile screen is a Vue view of the web client, with the same generated API client, the same
translations and the same tests; parity holds by construction, except for the builder, which is web only. With
Flutter, React Native or Kotlin Multiplatform, every mobile feature is written a second time, in Dart,
TypeScript with React, or Kotlin, against its own generated client. React Native no longer shares the web's
language either, since the web client is Vue.

Capacitor does better, and the gap grows with every feature.

### Reproducible APK build from a clean checkout, in a CI run under 10 minutes (decisive)

| | Builds through Nix | Time |
| --- | --- | --- |
| Capacitor | Yes, measured (#16, [`prototype/nix-apk`](https://github.com/Holo-Org/Area/tree/prototype/nix-apk/Bootstrap/spikes/mobile/nix-apk)): Gradle's dependencies from a recorded lock (`gradle.fetchDeps`), the SDK from `androidenv`, no network in the sandbox. The unsigned release APK is bit-for-bit identical on three machines | GitHub runner, 2 vCPU, empty store: 468, 343 and 467 s; Mac, warm: 41 to 88 s |
| Flutter | No Nix builder for an APK: nixpkgs' `buildFlutterApplication` targets Linux and the web only (read at nixpkgs `1b837ec`) | 7 min 03 in Docker, Bootstrap |
| React Native | No Nix builder; would go through the same Gradle route as Capacitor, untried | Three attempts in Docker, out of memory |
| Kotlin Multiplatform | Gradle, through the same `gradle.fetchDeps` route as Capacitor; untried | 3 min 47 in Docker, Bootstrap |

Capacitor meets the threshold, cold, on CI's smallest runner; the warm CI time is T20's to measure. The others
would each need the work #16 did, with Flutter's toolchain not packaged for it at all.

### Sign-in on the device: system browser, deep link back to the app, PKCE (supporting)

Done with Capacitor in [`prototype/oidc-android-return`](https://github.com/Holo-Org/Area/tree/prototype/oidc-android-return/Bootstrap/spikes/mobile/oidc-return),
on an Android 16 phone with Chrome, against Google and GitLab.com (#35). The relay design is the server's and
the browser's; Flutter (`flutter_appauth`), React Native (`react-native-app-auth`) and Kotlin (AppAuth for
Android) reach the same flow, since all three wrap AppAuth, which uses Custom Tabs. No difference that the
evidence shows.

### Consistent behaviour across Android versions and their WebViews (supporting)

Capacitor 8 supports Android 7 and later (minimum SDK 24), and refuses to start on a WebView older than
Chrome 60 (`minWebViewVersion`, default 60). Vite's default build targets Chrome 111, so on a WebView from 60 to
110 the app starts and its bundle may not run: a gap neither tool warns about. The WebView is updated through
the Play Store, outside the team's control. Flutter draws with its own engine and does not depend on the
WebView; in the Bootstrap it crashed the emulator three times in its default GPU mode. Kotlin's Compose is
Android's own toolkit.

Flutter and Kotlin do better here; Capacitor's gap is closed by setting the build target to the WebView floor.

### Security cost (decisive)

Advisory record, 7 December 2023 to 7 December 2026, from the GitHub Advisory Database, OSV and each
project's repository listing:

| | Advisories | What applies |
| --- | --- | --- |
| Capacitor | 4: 1 critical, 1 high, 2 medium | The critical one ([GHSA-rvm3-566m-v7fv](https://github.com/advisories/GHSA-rvm3-566m-v7fv), 5 October 2026) let a link load remote content at the app's origin, with every plugin; on the 8 line it lists 8.0.0 to 8.3.4 with no patched version, 8.3.5 to 8.4.2 fixed in 8.4.3, 8.5.0 fixed in 8.5.1. Two more on 25 November 2026 (high: file and content routes, path traversal; medium: a crash) are fixed in exactly 8.6.3, the version the team uses. None affects Capacitor 9 |
| The Keystore plugin | 1 medium, fixed 8.3.6 | Authentication bypass in `@capgo/capacitor-native-biometric` |
| Flutter | 2: 1 high, 1 low | TLS interception on Android through a compromised certificate authority, fixed in 3.47.8 the same day |
| React Native | 0 in its four packages | Its CLI had a critical command injection (November 2025), developer machines only |
| Kotlin Multiplatform | 1 medium, in Ktor's client | Fixed 33 days after publication |

And beneath Capacitor, the WebView: every Chromium flaw reachable from page content is a flaw in the app, fixed
when the phone updates its WebView, not when the team releases. Chromium advisories were not counted.

Capacitor's record is the heaviest of the four on the line the team uses, and its pace (three in two months)
means following every patch release.

Scenario: a forged deep link and a replayed sign-in code are both rejected.

**Reproduced** in `prototype/oidc-android-return`, 6 December 2026, through the relay design #35 chose:

| Case | Result |
| --- | --- |
| A deep link with the right code and state but the wrong PKCE verifier | Refused without contacting the provider; the state is then spent, so the right verifier fails too |
| An invented code with the right verifier | Refused: the provider rejected the code |
| An unknown or expired state | Refused |
| The same callback delivered twice (another app on the phone claimed `localhost` and loaded it twice) | The second was refused: the state is single-use |

Rerun: the prototype's README, with a Google and a GitLab.com application registered by the member running it.
The checks are the server's and PKCE's, so the result does not depend on the client technology. One limit holds
for all four: a custom scheme (`eu.holo.area.oidc://`) can be claimed by another app (RFC 8252, §8.1), which can
then see the code but not redeem it without the verifier; App Links, which #44 prepares for, would remove that.

### Learning cost (decisive)

In the Bootstrap, "ease of learning" scored 4 of 5 for both the webapp and Flutter. Since then, every member
learns Vue and TypeScript for the web client anyway; Flutter adds Dart, React Native adds React, Kotlin adds
Kotlin and Gradle builds. What the webapp adds is Capacitor's own traps: the network blocked twice in its spike
(mixed content, then CORS), solved with `CapacitorHttp`, and the Android project generated under
`node_modules`.

Capacitor does better: one stack for both clients.

## Verdict

**Keep**, on two conditions, in T14 (Capacitor wrap) and T26 (APK built by Nix):

1. **Make the bundle and the WebView floor agree**: raise Capacitor's `minWebViewVersion` to the Chrome version
   Vite's `build.target` produces for (111 by default), or lower the target to the floor, so that no phone
   starts an app it cannot run.
2. **Follow Capacitor 8's patch releases**: a check that fails when `@capacitor/android` is below the newest
   8.x, and links built from user content go through the same `http:`/`https:` filter as the web client (case
   2), since the critical advisory was reached through a link.

Flutter and Kotlin do better on a supporting criterion, independence from the WebView, and Flutter's record is
lighter. Capacitor does better on two decisive criteria, parity and the reproducible build, and on learning;
the security gap is closed by staying patched.

## Negative consequences accepted

- **The phone's WebView is part of the app**: its flaws and its version are outside the team's control.
- **Capacitor's advisory pace**, three in two months on the line the team uses.
- **Mobile screens live in the web codebase**, under their own routes, with platform checks in one module.

## The product under Flutter

A Dart application with its own screens and an API client generated from `schema.graphql` for Dart, written
again for each feature the web client gets. Sign-in through `flutter_appauth` and the same relay. Rendering by
Flutter's engine, independent of the WebView; the defence emulator runs with `-gpu swiftshader_indirect`. The
APK is 48 MB, and builds in Docker or through a Nix derivation the team writes, since nixpkgs has none for an
APK. The whole team learns Dart.

## Review trigger

- Capacitor 8 stops receiving fixes: moving to 9 means the plugin's 9.0.0 and a minimum of Android 8.
- A screen that the WebView cannot render as the web client does.
- Another critical Capacitor advisory with no fix on the 8 line.

## Sources

- Tickets [#4](https://github.com/Holo-Org/Area/issues/4), [#16](https://github.com/Holo-Org/Area/issues/16),
  [#17](https://github.com/Holo-Org/Area/issues/17), [#18](https://github.com/Holo-Org/Area/issues/18),
  [#35](https://github.com/Holo-Org/Area/issues/35), [#44](https://github.com/Holo-Org/Area/issues/44);
  `decision/Decision-mobile.md` and the mobile spikes, on `extras/Bootstrap`.
- Capacitor: Android documentation, `variables.gradle` of 8.6.3, `minWebViewVersion`; npm release dates read 7
  December 2026. Vite 8.4.1, `build.target`.
- nixpkgs at `1b837ec`: `buildFlutterApplication`, `gradle.fetchDeps`, `androidenv`.
- RFC 8252, OAuth 2.0 for Native Apps, §7.2 and §8.1; RFC 7636, PKCE; AppAuth for Android, README.
- Advisory record: [`evidence/advisories/clients-database/`](evidence/advisories/clients-database/),
  `advisories.md` and the script that rebuilds it, from the GitHub Advisory Database, OSV and repository
  listings for `@capacitor/*`,
  `@capgo/capacitor-native-biometric`, the Dart SDK, `react-native`, `expo`, `react-native-app-auth`,
  `react-native-keychain`, Ktor and AppAuth; window 7 December 2023 to 7 December 2026. GHSA-rvm3-566m-v7fv,
  GHSA-jjx3-p5hf-mvvc, GHSA-2wpp-cw6c-mj9q, GHSA-vx5f-vmr6-32wf, GHSA-frr6-h895-5pxp.
- Prototypes: [`prototype/nix-apk`](https://github.com/Holo-Org/Area/tree/prototype/nix-apk/Bootstrap/spikes/mobile/nix-apk),
  [`prototype/oidc-android-return`](https://github.com/Holo-Org/Area/tree/prototype/oidc-android-return/Bootstrap/spikes/mobile/oidc-return).
