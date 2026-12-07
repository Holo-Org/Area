# PROTOTYPE: what Vue 3, Solid and Svelte 5 do with hostile user content

Throwaway code for the case "Do we keep Vue for the web client?", security
scenario: where the session token lives, and what the framework escapes for us
when it renders user content. The token decision is made
([Where does the web client keep its session token?](https://github.com/Holo-Org/Area/issues/39):
an opaque token in `sessionStorage`, sent as Bearer, with a required CSP). This
spike asks what is left to decide: how much of the rendering side each
framework covers. It is not the web client. The verdict is in the case's
resolution comment; this file only says what is here and how to run it again.

The hostile workflow is `name = '<img src=x onerror="window.__pwned=1">'` and
`link = 'javascript:window.__pwned=2'`. One tiny component per framework
renders it four ways: default text interpolation, an attribute (`title`, reusing
`name`), a URL (`href` on an `<a>`), and the raw-HTML escape hatch (`v-html`,
Solid's `innerHTML`, Svelte's `{@html}`).

- `src/WorkflowVue.vue`, `src/WorkflowSolid.tsx`, `src/WorkflowSvelte.svelte`:
  the same component three times. `src/hostile.ts`: the strings, and the fake
  token.
- `test/client.test.ts`: client render in jsdom, then each binding is probed:
  the DOM it produced, and whether a handler ran (`window.__pwned`). The link is
  really clicked (jsdom evaluates `javascript:` URLs, `lib/jsdom/living/window/navigation.js`);
  the `<img>` gets an `error` event fired by the test, see "Caveats".
- `test/ssr.test.ts`: server render with each framework's own entry
  (`vue/server-renderer`, `solid-js/web`, `svelte/server`), then the string is
  parsed by a fresh jsdom to see what a browser would build from it.
- `test/compile.test.ts`: does the Svelte or Vue compiler warn about a
  `javascript:` href?
- `test/token.test.ts`: with a fake token in `sessionStorage`, what a script
  reaching the page by each route reads.
- `eslint.config.js`, `lint-extra/`: ESLint 10 with each framework's
  recommended flat config, run on the three components and on files with a
  static `javascript:` URL.
- `browser-check/`, `vite.browser.config.ts`: the same components in a real
  browser (Vite dev server), with and without a CSP header. Manual.
- `evidence/`: the output of the run. `versions.txt`, `client.txt`, `ssr.txt`,
  `compile.txt`, `token.txt`, `lint.txt`, `vitest-*.txt` come from `run.sh`;
  `browser.txt` from `npm run browser-check`. `$REPO` stands for the
  repository's root where the run printed its own path.
- `package-lock.json`: every version pinned exactly. Solid is `1.9.20`, the
  `v1-latest` tag: npm's `latest` for `solid-js` is `2.0.5` on 7 Dec 2026, which
  `vite-plugin-solid` 2.11.17 does not list as a peer (`^1.7.2`).

## What was observed

`ran` means the script ran in jsdom; `real` means the same in Chromium 156
(`evidence/browser.txt`). Lint is the rule in each plugin's recommended config.

| Binding | Vue 3.5.47 | Solid 1.9.20 | Svelte 5.60.2 |
| --- | --- | --- | --- |
| Text `{{ name }}` / `{name}` | escaped; 0 child elements; not ran | same | same |
| Attribute `title` | escaped, attribute holds the string; not ran | same | same |
| URL `href` | not rewritten, no warning; ran; real | same | same |
| Raw HTML | `<img onerror>` in the DOM; ran; real; `vue/no-v-html` (warn) | same; `solid/no-innerhtml` (error) | same; `svelte/no-at-html-tags` (error) |
| Lint on `href={link}` | none | none | none |

The three frameworks escape text and attributes, do not touch URLs, and hand
the raw HTML to the browser as is. Server-side, they escape different
characters (Vue also `>` and `"` in text, Solid and Svelte leave them) but the
parsed result is identical (`evidence/ssr.txt`). No framework printed a
console warning at any point (`evidence/client.txt`, `evidence/ssr.txt`).

Lint on a static `javascript:` URL, in `lint-extra/`: Solid's
`solid/jsx-no-script-url` flags both the attribute and a string literal
expression; Svelte flags only the static attribute, and only through
`svelte/valid-compile` (compiler warning `a11y_invalid_attribute`), which is
not in the recommended config; Vue flags nothing, and ESLint core
`no-script-url` does not look inside templates. None of them can see a bound
value.

Token (`evidence/token.txt`, same for the three): a payload through text
interpolation reads nothing; through the raw-HTML hatch, or a clicked
`javascript:` href, it reads `sessionStorage['area.token']`; so does a script
appended by code of the origin. In Chromium with
`default-src 'self'; script-src 'self'` on the document, the inline `onerror`
and the `javascript:` URL were blocked in all three (`script-src-attr` and
`script-src-elem` violations), while bundled code of the origin still reads the
token (`evidence/browser.txt`).

Other things seen: `vue/no-v-html` is `warn` in `flat/recommended`, the other
two are `error`; `svelte/valid-compile` is not in eslint-plugin-svelte's
recommended set (3.24.1); `typescript` 7.0.2 is npm's `latest` but
`@typescript-eslint/parser` 8.75.0 needs `<6.1.0`, so TypeScript is 6.0.3.

## Caveats

- jsdom neither loads images nor fires `error` by itself, so for the raw-HTML
  case the test fires `error` on the `<img>`: what a browser does when
  `src=x` fails. `browser-check/` shows the browser doing it unprompted.
- jsdom compiles an inline handler when the attribute is set, and only if the
  element's document has a window. Solid builds its tree from a cloned
  `<template>`, so after `innerHTML` the `<img>` has the attribute but
  `img.onerror === null`, and the first `error` does nothing. Re-setting the
  attribute to its own value fixes it (`test/probe.ts`, `fireError`). This is a
  jsdom artefact: in Chromium Solid ran it unprompted. Without that
  workaround the table would have shown a false "Solid is safe".
- Under Vitest's jsdom environment `window` is Node's `globalThis`; scripts run
  in jsdom's own window, `globalThis.jsdom.window`. `win()` in `test/probe.ts`.
- jsdom has no CSP: `test/token.test.ts` (e) puts a `script-src 'none'` meta
  in the page and the script still runs. Only `browser-check/` says anything
  about a CSP, on a Vite dev server with `default-src 'self'; script-src 'self'`,
  which is not the policy the team will ship and not a production build.
- Vitest and the Vite dev server, not a production build. Svelte is compiled
  with `dev: true`. I did not check whether Vue's or Solid's dev warnings were
  active; none was printed.
- Not run: Solid 2.x, hydration, `v-bind="obj"` / spread props with attacker-controlled
  keys, `<script>` through the raw-HTML hatch in a real browser (jsdom: did not
  run; MDN's `innerHTML` page says scripts inserted that way do not run),
  Svelte's `{@html}` inside a `<svelte:head>`, `happy-dom`.

## Run

```sh
./run.sh
```

It needs Nix and a network for `npm ci`; Node 22 comes from `nixpkgs#nodejs_22`
(v22.23.5 when this was run). It writes `evidence/*.txt`. ESLint exits non-zero
on its errors, which is the expected outcome, so `run.sh` carries on.

The real-browser check, in two terminals or one background job:

```sh
nix shell nixpkgs#nodejs_22 -c npm run browser-check
# then open, one at a time, with and without &csp=1:
#   http://localhost:5199/?fw=vue   ?fw=solid   ?fw=svelte
```

Each page measures itself, prints the result and POSTs it to the dev server,
which appends it to `evidence/browser.txt` (reset when the server starts).
`evidence/browser.txt` here comes from the Claude desktop app's browser pane,
Chromium 156.0.8078.129.

## Sources

- Vue security guide: <https://vuejs.org/guide/best-practices/security.html>
  (templates escape; `v-html` is raw; a bound `href` can run `javascript:`, so
  sanitise, ideally on the backend). Confirmed by running.
- Svelte `{@html}`: <https://svelte.dev/docs/svelte/@html> (XSS warning, never
  render unsanitised content).
- MDN `innerHTML`: <https://developer.mozilla.org/en-US/docs/Web/API/Element/innerHTML>
  (`<script>` inserted this way does not run; `<img onerror>` does).
- Solid's page on `innerHTML` was not found at the two URLs tried
  (`docs.solidjs.com/reference/jsx-attributes/innerhtml`, `.../inner-html`),
  so nothing here relies on it: the Solid facts above were run.
- jsdom: `javascript:` URLs run only with `runScripts: "dangerously"`, which
  Vitest's jsdom environment sets by default (read in
  `node_modules/vitest/dist/chunks/index.*.js` and `node_modules/jsdom/lib/jsdom/living/window/navigation.js`).
