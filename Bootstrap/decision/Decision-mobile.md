# Decision record: mobile client technology

| | |
| --- | --- |
| **Status** | Accepted |
| **Date** | 2026-11-30 |
| **Decision** | The mobile client is the Vue web client, packaged as an Android app with Capacitor (the "webapp"). |
| **Rejected** | Flutter, React Native (Expo), Kotlin Multiplatform |
| **Supersedes** | The first mobile matrix, where Flutter ranked first against React Native and KMP |

## In short

- Scored side by side on the same machine: **Flutter 69 / 90, webapp 67 / 90**.
- The 2-point gap is under the **4.5-point tiebreak threshold**, so the tiebreak decides. On the weight-3
  criteria, the **webapp has 27 and Flutter 21**.
- Beyond the score, there are three other reasons:
  - one codebase for two clients that must stay at parity;
  - a mobile scope (lists, toggles, history) that suits a webapp;
  - an APK that builds twice as fast and is 15 times smaller.

## Context

What the subject ([area-project.pdf](../../docs/subject/area-project.pdf)) asks of the mobile client:

- **Android** only, with a configurable server address, delivered as an **installable app**. No native UI
  is required.
- **The workflow builder is web only.** On mobile, users list workflows, turn them on and off, and see what
  they did.
- Features are counted on **the less complete client**, so web and mobile must stay at parity.
- The login protections against authorization code interception must also work **on mobile**.

The web matrix picked **Vue**. The first mobile matrix ranked Flutter first (77 / 90), but it never
considered reusing the web client. So a webapp spike was run, then Flutter was spiked again **on the same
machine**, to compare the two directly.

**Deviation from the locked process.** [CRITERIA.md](https://github.com/Holo-Org/Area/blob/03550dce1583f6a4ed01f452eb4df9e1c7532f3c/Bootstrap/decision/CRITERIA.md) locks the candidates to Flutter, React
Native and KMP. The webapp was added after the lock, because it was a real option that nobody had listed.
The criteria, weights, anchors and decision rule did not change.

## Key measurements

Both spikes ran on 2026-11-30, with the same machine, emulator (Android 16, WebView 133) and servers. They
followed the protocol in [spikes/mobile/README.md](../spikes/mobile/README.md), plus a login milestone (J7).

| Measure | Webapp | Flutter |
| --- | --- | --- |
| Time to a tested release APK (J1 to J6) | 10 min | ≈ 26 min, including ≈ 13 min of emulator crashes |
| Docker build, `--no-cache` | **2 min 55**, first attempt | 7 min 03, first attempt |
| Release APK size | **3.3 MB** | 48.0 MB |
| Login through the system browser (J7) | 5 min 39 | 5 min 19 |
| Network on Android | Blocked twice (Mixed Content, then CORS); fixed with `CapacitorHttp` | **Worked first time** |
| Emulator on default settings | **Ran fine** | Crashed 3 times; needs `-gpu swiftshader_indirect` |

Both candidates **pass the gate**: the release APK was built in Docker on the first attempt, then installed
and tested on the emulator.

## Scores

Criteria, weights and anchors come from [CRITERIA.md](https://github.com/Holo-Org/Area/blob/03550dce1583f6a4ed01f452eb4df9e1c7532f3c/Bootstrap/decision/CRITERIA.md),
removed since and replaced by [`criteria.md`](../../docs/plan/criteria.md). Scorer: Loïs.

| Criterion | Weight | Webapp | Flutter |
| --- | :---: | :---: | :---: |
| Ease of learning | 3 | 4 | 4 |
| Documentation clarity | 2 | 3 | 4 |
| Ecosystem | 2 | 3 | 4 |
| Maintainability | 2 | 3 | 4 |
| Accessibility and i18n tooling | 2 | 4 | 5 |
| Cross-device and cross-platform | 2 | 3 | 3 |
| Responsive layout and styling | 2 | 4 | 4 |
| Reproducible APK build in Docker | 3 | **5** | 3 |
| **Weighted total** | **18** | **67 / 90** | **69 / 90** |

### Where the scores differ

- **Documentation (3 against 4).** The Vue and Capacitor docs are clear. But WebView errors point the
  wrong way: the CORS message suggests `no-cors`. Flutter's docs are good; only tutorials lag behind.
- **Ecosystem (3 against 4).** The webapp's login used official plugins, but secure storage and
  notifications rely on community plugins. On pub.dev, `flutter_web_auth_2` does the whole login in one call.
- **Maintainability (3 against 4).** The webapp shares code with the web client. But `fetch` behaves
  differently in the browser and in the APK, and the `android/` folder is edited by hand. Flutter is one
  language and one tool.
- **Accessibility and i18n (4 against 5).** Both expose labels to TalkBack and test them without an
  emulator. Flutter also has `gen-l10n` built in; the webapp reuses `vue-i18n` from the web client.
- **APK build in Docker (5 against 3).** This criterion is ranked across all measured candidates:
  1. webapp, 2 min 55 (best);
  2. KMP, 3 min 47, and Flutter, 7 min 36, both on the first machine;
  3. React Native, which took three attempts.

  Flutter is slower than the webapp and KMP, so it takes the middle rank.

### Same score, different reasons

- **Ease of learning (4 each).** The webapp uses the team's Vue and TypeScript, but its network traps only
  show up in `adb logcat`. Dart is new, but simple.
- **Cross-device (3 each).** The webapp's rendering depends on the phone's WebView. Flutter made the
  emulator crash three times, and its debug APK did not start (`Could not prepare isolate`).
- **Responsive layout (4 each).** Plain CSS for the webapp; `LayoutBuilder` and `MediaQuery` for Flutter.

## Applying the decision rule

1. Both candidates pass the gate.
2. Flutter leads by **2 points** (69 against 67).
3. That is under the tiebreak threshold of **4.5 points** (5% of 90), so the tiebreak applies.
4. The tiebreak sums the weight-3 criteria (learning and APK build): **webapp 27, Flutter 21**.

**The webapp wins.**

The result depends on one score, the APK build ranking:

| If Flutter's score were… | Flutter total | Gap | Winner |
| --- | :---: | :---: | --- |
| as above | 69 | 2 | webapp, on the tiebreak |
| 4 on cross-device (crashes blamed on the emulator alone) | 71 | 4 | webapp, on the tiebreak |
| 5 on APK build (ranked on attempts only, ignoring time) | 75 | 8 | Flutter |

That ranking is measured: Flutter's Docker build was more than twice as slow as the webapp's on the same
machine.

## Why the webapp, beyond the score

- **One codebase for two clients.** Features are counted on the less complete client. With the webapp, a
  mobile screen is a Vue view next to its web version, with the same API client, translations and tests.
  With Flutter, every feature is written twice, in two languages. A one-screen spike cannot measure this,
  but over three months it is the largest cost.
- **The mobile scope suits a webapp.** Mobile is lists, toggles and history; the builder stays on the web.
  Flutter's strengths, its own rendering and native transitions, matter little for these screens.
- **Faster, lighter, steadier delivery.** The APK builds twice as fast and is 15 times smaller. It ran on the
  emulator's default settings, which matters for CI and for the defense.
- **The mobile login requirement is met.** The login opens in the system browser. The backend does the
  OAuth exchange, and the app receives a one-time code bound to its own PKCE. Forged, replayed and
  intercepted codes are all rejected.
- **The whole team can work on it.** It uses the web stack (TypeScript, Vue, Vitest), with no second
  language to learn.

## Rejected alternatives

They are rejected for this project, not declared bad in general.

- **Flutter (69 / 90), the strongest alternative.** It has cleaner networking, a simpler login API, and
  rendering that does not depend on the phone's WebView.
  *With Flutter, the product would be* a separate Dart app with its own screens and a `dart-dio` API client,
  maintained alongside the Vue client. The defense emulator would need `-gpu swiftshader_indirect`.
- **React Native (62 / 90).** Its Docker build took three attempts and ran out of memory, and Expo breaks
  its API with every SDK release. Its "same language as the web" advantage is gone, since the web client uses
  Vue.
- **Kotlin Multiplatform (55 / 90, provisional).** Its spike is done (Docker build in 3 min 47, 10.2 MB
  APK) but not scored yet. Even with a better score, it is a second codebase in a third language.
- **Plain PWA or Trusted Web Activity.** A PWA is not an installable APK, so it fails the gate. A TWA needs
  a public HTTPS domain and gives no access to native plugins.

## Consequences we accept

| Consequence | What we do about it |
| --- | --- |
| `fetch` behaves differently in the browser and in the APK. | Settle it before writing the API client: `CapacitorHttp` in the APK, CORS on the server for the web. |
| Rendering depends on the phone's WebView version. | Test on an old Android version; stick to widely supported CSS. |
| Mobile screens live in the web codebase. | Put them under their own routes; keep platform checks in one module. |
| A forged deep link overwrites the session display. | Ignore deep links when no login is in progress. |
| The session token is only kept in memory. | Pick and test a secure storage plugin backed by the Android Keystore. |
| Docker and developer machines sign with different debug keys. | Share one release signing key, kept out of the repository. |
| On a fresh emulator, Chrome's welcome screen hides the login page. | Open Chrome once on the defense emulator beforehand. |
| Another app could claim our custom URL scheme. | PKCE already makes a stolen code useless; switch to HTTPS App Links if we get a public domain. |
| The login is untested with real providers. | Repeat the login spike with Google or GitHub. |
| Evaluators may call it "the website in an APK". | Answer with this record; every member can describe the Flutter alternative. |

## When to revisit

Revisit this decision if mobile grows beyond lists, toggles and history. Revisit it too if WebView problems
on real phones cost more than writing the screens twice would have.
