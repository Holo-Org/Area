# AREA web client

Vue 3, Vue Router and `vue-i18n` (English and French), built with Vite and tested with Vitest.

```sh
npm ci              # install the locked dependencies
npm run dev         # development server, http://localhost:5173
npm test            # unit tests, once
npm run test:unit   # unit tests, in watch mode
npm run build       # type-check, then build into dist/
npm run lint        # ESLint, accessibility rules included
npm run format      # rewrite every file with Prettier
npm run check       # what a pull request must pass: format, lint, types and tests
npm run codegen     # regenerate src/api/generated/ from ../server/schema.graphql and the operations
npm run check:capacitor  # fails when Capacitor is behind the newest 8.x
```

## Server

In development the client calls the API on its own origin, and Vite forwards `/graphql` to the Go
server at `http://127.0.0.1:8080`. Set `AREA_SERVER_URL`, in the shell or in `.env.local`, to point
it somewhere else. The server needs no CORS for this.

### Calling the API

The typed client is generated from `../server/schema.graphql` by GraphQL Code Generator. Write an
operation with `graphql()` from `@/api`, in a `.ts` or `.vue` file under `src/`, run `npm run codegen`,
and commit `src/api/generated/`. A test fails when that folder no longer matches the schema and the
operations, and the generator refuses an operation the schema does not allow.

```ts
const api = useApi()
const { me } = await api.request(meQuery)
```

Every object in a result carries its `__typename`, so a result union, such as `SignInResult`, is
narrowed with a `switch` on it. `request` throws an `ApiError` only for what the schema does not
describe; its `kind` is `no-server`, `network`, `unauthenticated` (a 401 or the `UNAUTHENTICATED`
code), `graphql` (any other error, with its `code`) or `http`.

## Android

The Android app is this client packaged with Capacitor 8. `android/` is the Gradle project; the web
build is copied into it by `cap sync` and never committed.

```sh
npm run android:sync   # build dist/, then copy it into android/
npm run android:run    # the same, then install and start it on an emulator or a phone
```

Both need a JDK 21 and the Android SDK (`ANDROID_HOME`). Android Studio opens `android/` as is.

- The app asks for the server's address on the options page and keeps it in `localStorage`
  (`area.server`). An emulator reaches the host machine at `http://10.0.2.2:8080`.
- An `http://` address outside loopback and private networks shows a warning: the password and the
  session would cross the internet unencrypted. The APK still allows cleartext, since a server's
  address cannot be listed in advance (#17).
- The session token and the account are encrypted by a key of the Android Keystore, through
  `@capgo/capacitor-native-biometric`, and asked for without a fingerprint. The plugin's file is
  left out of Android's backups and device transfers, since the key never leaves the phone.
- The app lists workflows, turns them on and off and shows their runs. It does not build them.
- API requests go through `apiFetch`, which calls `CapacitorHttp.request()` and returns a `Response`,
  so the server needs no CORS for the app (#17). Capacitor's global `fetch` patch stays off: nothing
  else, such as translations or assets, leaves the WebView's own `fetch`.
- `minWebViewVersion` is 111, the Chrome version Vite builds for. On a phone whose WebView is older,
  Capacitor loads `public/startup-error.html`, which asks for a WebView update, instead of a bundle
  that would show a blank page (case 3). Without `server.errorPath` it would only log the problem.
- `src/platform/` is the one place that asks whether the code runs in the app.

### Built by Nix

```sh
nix build .#apk   # result/area-unsigned.apk, the release build, unsigned
```

The flake builds the APK in the sandbox, with no network, from `.#web`, the same build the edge
serves. `nix flake check` builds it too. It builds on `x86_64-linux` and `aarch64-darwin`, not on
`aarch64-linux`, whose Android build tools nixpkgs ships for x86_64 only (#16).

The APK is unsigned so that it is reproducible, and so that the key never enters the Nix store,
which any user of the machine can read. Sign it outside the build:

```sh
AREA_APK_KEYSTORE=release.jks AREA_APK_KEYSTORE_PASSWORD=… nix run .#sign-apk -- area.apk
```

Set `AREA_APK_KEY_ALIAS` too if the keystore holds several keys. Every release must be signed by
the same key: Android refuses an update signed by another one.

The version comes from `nix/version.nix`, like the server's. The APK's `versionName` is that
version, and its `versionCode` grows with it: X.Y.Z gives X·10⁶ + Y·10⁴ + Z·10² + 99, and
X.Y.Z-rc.N ends in N instead of 99, so a release candidate sits below its release (0.1.0 is 10099).
Y and Z stay below 100, and N below 99. A Gradle build outside Nix is `dev`, code 1.

Gradle's dependencies are pinned, each by its hash, in `android/deps.json`. After a change to them
(a Capacitor plugin, AGP, `variables.gradle`), record it again from the repository's root:

```sh
nix build .#apk.mitmCache.updateScript && ./result
```

It runs Gradle once with network access, so review the change to `deps.json` as you would a lock
file's.

## Layout

- `src/router/`: routes. Unknown paths show the not-found page. A page that needs a session sends a
  signed-out visitor to log in and back afterwards, and the builder needs a confirmed address.
- `src/i18n/`: locale setup. Every key in `locales/en.json` must exist in each other locale file, and
  a test checks this.
- `src/views/`: one component per route.
- `src/components/`: shared components. `form/` holds the fields and the error summary. A text field
  is tied to its label, hint, error and warning, a select field to its label and error, a checkbox
  or a radio group to its label. The summary lists what to fix and takes the focus on a failed
  submit. Build forms from them rather than from bare inputs.
- `src/api/`: the GraphQL client. `createAppApi` asks `/graphql` on the page's own origin, or the saved
  server's in the app, and sends the session token as `Authorization: Bearer`. `generated/` is
  written by `npm run codegen` and never edited.
- `src/builder/`: the workflow builder. `model.ts` mirrors `server/workflow` (a trigger, its reactions
  and at most one condition ending in two branches), plus an id per step so a card keeps its place as
  the list changes. Nodes are named as in a key path: `trigger`, then `node_2`, `node_3`; a condition
  is not numbered, so both branches carry on from the same number. Removing the condition moves the
  "If true" steps to the end of the main list and drops the "Otherwise" ones. Each card has its own
  TanStack form, which reports every edit to the draft, the single source of truth.
  - The services come from the server's `catalogue` query, in the page's language, fetched once per
    language by `useCatalogue`. Each parameter gets the field its kind needs; a kind the client does
    not know, and `FILE`, show as unsupported, and a comparison whose right side it cannot fill in
    is not offered. A looked-up choice, such as a Discord channel, is searched with
    `parameterOptions` and saved with the label it was shown with, which the server requires.
    Whether a service is connected is not known yet, so every card says it is not.
  - A field that takes earlier values offers them per step before it (`upstreamOf`); a branch sees
    the main list but not the other branch. A button inserts `{{ node.key }}` at the caret.
    `keyPath.ts` reads and renames these. When a step is added or removed, `useBuilder` renames the
    key paths of each branch separately, and a path to a removed step becomes `node_0`, which no
    step publishes, so the card says what to fix instead of pointing at the wrong step.
  - The checks are the server's save-time rules: no key path in a destination, nothing that is not
    published upstream, no `?` in a required field, at most 20 steps with the trigger and condition.
    A value that may be missing and is used without `?` only gets a warning, since the run then
    stops there rather than failing to save.
  - A condition holds 1 to 10 comparisons joined by all or any. Each one compares a single upstream
    value, written without `?`; the comparisons offered depend on its kind, and only contains,
    starts with, ends with and their negations refuse an empty value. A "does not" comparison on a
    value that may be missing gets a warning, since it holds when the value is absent.
- `src/workflows/`: the account's workflows and their runs, read from the server every 10 seconds
  while the list or a history is open. The list asks for an overview without the settings, a few
  workflows at a time, because the server refuses an operation whose cost is over its limit; the
  editor and the history read one whole workflow. Turning a workflow on or off shows at once, and
  goes back when the server does not take it. `keptDraft.ts` keeps the unsaved changes of the
  builder in `sessionStorage`, so that they are still there after the session ends.
- `src/platform/`: whether the code runs in the Android app, and `apiFetch`: the browser's `fetch` on
  the web, `CapacitorHttp` in the app. `keystore.ts` keeps the app's session.
- `src/security/`: `safeUrl`, the one way to bind a URL that comes from a user or a service, and the
  rules a new password must meet.
- `src/server/`: the server's address in the Android app, its checks and the cleartext warning.
- `src/session/`: sign-up, log-in, confirmation of the address and sign-out against the server, with
  the operations in `operations.ts`. The session builds the API client, so that it can give it the
  token and end when the client meets an HTTP 401 or an `UNAUTHENTICATED` code. The token and the
  account stay in `sessionStorage` on the web. When the server no longer accepts the token, the
  session ends and the log-in page returns to the interrupted page afterwards, where a workflow
  that was being turned on or off shows as unchanged. After a sign-up the
  client logs in with the new username, since the server answers the same whether or not the
  address was already taken. The server cannot change an unconfirmed address yet, so the
  confirmation page offers to log out and sign up again instead.
- `src/theme/`: the light or dark theme. It follows the system until one is chosen on the options page.
- `src/utils/`: small helpers shared by the folders above.

## Language

The first visit uses the browser's preferred language if it is English or French, else English. A choice
made in the language selector is kept in `localStorage` (`area.locale`) and sets `<html lang>`.

## Routing

The router uses HTML5 history, so whatever serves `dist/` must answer unknown paths with `index.html`.

## Built and served

The flake builds `dist/` as `.#web`, running the tests on the way, and `nix run` serves it with the API on
`http://localhost:8080`. The page gets a Content-Security-Policy that allows no inline script or style and
no `eval`. It is report-only for now, and the server logs each violation as `csp violation`.

## Rules the lint and tests hold

These are the conditions under which Vue was chosen, in
[case 2](../docs/cases/02-web-client.md#verdict).

- `vue/no-v-html` is an error: no template renders raw HTML.
- `eslint-plugin-vuejs-accessibility` runs its recommended rules. A label may wrap its control or point
  to it with `for`.
- `axe-core` runs in `src/__tests__/a11y.test.ts` over every screen, in English and in French. A new
  screen gets a line there. Colour contrast is left out, since jsdom has no layout.
- A skip link leads to the main content, and each navigation moves the focus to the new page's `h1`
  and names the tab after it.
- Translations are plain text, and a test fails if a message contains `<` or `>`. Do not use
  `vue-i18n`'s HTML helpers, and keep `vue-i18n` at 11.4.26 or later.
- A URL that comes from a user or a service is bound as `:href="safeUrl(url)"`. It keeps only absolute
  `http:` and `https:` URLs, so `javascript:` and `data:` links never reach the page.
