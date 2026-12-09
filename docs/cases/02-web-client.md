# Do we keep Vue for the web client?

| | |
| --- | --- |
| Ticket | [Do we keep Vue for the web client?](https://github.com/Holo-Org/Area/issues/52) |
| Lead | P3 |
| Ready by | Defence: MVP, Tue 15 Dec 2026 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/52#issuecomment-7498350294) |
| Verdict | **Keep**, on three conditions |
| Evidence taken | 7 December 2026 |
| Criteria | [2. Web client](../plan/criteria.md#2-web-client) |

## The need

The web client holds the workflow builder, which is web only, and the main flow that the Android client
shares (case 3). Both clients must reach WCAG AA and be usable in two languages on the whole main flow, and
features are counted on the less complete one. The client holds no business rule and no third-party token:
it keeps an opaque session token in `sessionStorage`, sent as a bearer token, behind a required CSP
([Where does the web client keep its session token?](https://github.com/Holo-Org/Area/issues/39)).

Vue 3 was chosen in the Bootstrap, from three qualitative spike notes and a weighted matrix
([scored sheets](https://github.com/Holo-Org/Area/blob/extras/Bootstrap/decision/web-matrix.md)): Vue 72 / 85, Svelte 69, Solid 50, with Vue
ahead of Svelte only on the tiebreak. The builder is a list of steps:
[Which form does the workflow builder take?](https://github.com/Holo-Org/Area/issues/15) chose it on
8 December 2026 over a canvas, a wizard and a sentence, after the team tried all four on a prototype. No web
client code is on `main` yet.

## The alternatives

| Alternative | Gate | Argued |
| --- | --- | --- |
| Vue 3 | Vue 3.5.47 (MIT) | Yes |
| Svelte 5 | Svelte 5.60.2 (MIT) | Yes |
| Solid | Solid 2.0.5 (MIT), released as 2.0 on 17 November 2026; Solid 1.9.20 on the `v1-latest` tag | Yes |

Solid 2.0 came out after the spike, and its ecosystem has split: `vite-plugin-solid` 2.11.17 lists only Solid
1 as its peer, so this case's escaping prototype ran Solid 1.9.20; its router, i18n and flow libraries need
Solid 2, while the common form libraries still target Solid 1. The spike's notes describe Solid 1.

## The criteria and the evidence

### A maintained library for the builder's form: a node-graph editor for a canvas, form tooling for a list of steps or a wizard (decisive)

| | Canvas | List of steps or wizard |
| --- | --- | --- |
| Vue | `@xyflow/vue` 2.0.3 (MIT, 23 November 2026), from the xyflow team | FormKit 2.10.0 (24 November 2026); `@tanstack/vue-form` 1.33.6 |
| Svelte | `@xyflow/svelte` 2.0.3 (MIT, 23 November 2026), same monorepo | `@tanstack/svelte-form` 1.33.6; Superforms 3.1.0 expects SvelteKit |
| Solid | `@dschz/solid-flow` 1.0.1 (24 November 2026): one maintainer, needs Solid 2 | `@tanstack/solid-form` 1.33.6, for Solid 1 only |

Vue's canvas library changed hands this autumn: `@vue-flow/core`, the one most Vue tutorials use (1.1 million
weekly downloads), is deprecated on npm in favour of `@xyflow/vue`, and its repository is archived.
`@xyflow/vue` 2.0 is a rewrite with breaking changes (no `v-model` on elements, immutable updates, renamed
APIs), three weeks old. Failing the gate: VeeValidate (last release 7 June 2025), Felte for Svelte (2024),
Modular Forms for Solid (March 2025).

Vue and Svelte both meet the criterion for every form #15 could have picked. Solid meets it only with a
one-maintainer canvas library and form tooling on the line it just left. Since #15 chose a list of steps, only
the form tooling column counts: FormKit or `@tanstack/vue-form` for Vue, and the canvas libraries drop out.

### Tooling for WCAG AA and for two languages on the whole main flow (decisive)

| | Accessibility, at build time | Two languages |
| --- | --- | --- |
| Vue | `eslint-plugin-vuejs-accessibility` 2.6.3 (MIT, 21 October 2026), 23 rules, added to the lint. Run: it caught a missing `alt`, a click without a key handler and a static element with a handler; `label-has-for` needs configuring | `vue-i18n` 11.4.26; Paraglide 3.5.0 |
| Svelte | 42 `a11y_*` warnings built into the compiler; `svelte-check --fail-on-warnings` fails the build on them | Paraglide 3.5.0. `svelte-i18n` 4.0.1 fails the gate (last release October 2024) |
| Solid | `eslint-plugin-jsx-a11y` 6.10.2: last release October 2024, ESLint 9 at most, and a false positive on `<label for>` | `@solid-primitives/i18n` 3.0.1, Solid 2 only; Paraglide 3.5.0 |

At run time, axe-core 4.14.1 (MPL-2.0) and `@axe-core/playwright` test any of the three; axe-core's own figure
is that it finds "on average 57% of WCAG issues automatically". The rest is manual testing, whatever the
framework.

Svelte does better by default: its checks are in the compiler, with nothing to add. Vue reaches the same kind
of check by adding one plugin to the lint, with fewer rules. Solid does worse. Paraglide, which compiles
messages through Vite, serves all three.

### Ecosystem: routing, state, forms, testing (supporting)

Vue has an official router (Vue Router), store (Pinia) and test library (`@vue/test-utils` 2.6.0, 15
November 2026). Svelte has `@testing-library/svelte` 5.4.2 (June 2026); its official router is SvelteKit's,
which brings a server the project does not want. Solid's `@solidjs/testing-library` was last released in
September 2024, with 1.0 a release candidate. Vue does best here.

### Code shared with the Android client (supporting)

The Android client is this web client packaged with Capacitor (case 3), which any of the three can be. No
difference.

### Security cost (decisive)

Advisory record, from the GitHub Advisory Database and OSV, 7 December 2023 to 7 December 2026, rebuilt by
the script in [`evidence/advisories/clients-database/`](evidence/advisories/clients-database/):

| Package set | Advisories | What applies to a client-side app like this one |
| --- | --- | --- |
| Vue core, compiler, router, Pinia | 3 | None: two high ones are in server-side rendering, which the project does not use; one low is Vue 2 only |
| `vue-i18n` and `@intlify/*` | 14 (7 high), 10 of them since 28 October 2026 | Only if translations or interpolated values reach HTML (`v-html`, HTML in messages, `escapeParameter`, `sanitizeTranslatedHtml`) or untrusted locale names are merged. The newest, 6 December 2026, bypasses an earlier fix and is fixed in 11.4.26 |
| Svelte 5 | 15 (1 high, Svelte 3 only) | Two on Svelte 5's client side: DOM clobbering (medium, fixed 5.55.7) and spread attributes (low, fixed 5.59.2). Its dependency `devalue` has 16 |
| Solid | 1 high, Solid 1 before 1.9.4 | None on the current lines. Its dependency `seroval` has 13 (2 critical), which matter if untrusted JSON reaches `seroval.fromJSON`; whether that applies was not established |
| Vite, shared by all three | 28 (1 critical) | Nearly all in the development server, and only when it is exposed to the network (`--host`); none in the shipped bundle on Vite 6 and later |

Scenario: where the session token lives, and what the framework escapes for us when it renders user content.

**Reproduced** in [`prototype/web-escaping`](https://github.com/Holo-Org/Area/tree/prototype/web-escaping/Bootstrap/spikes/web/escaping),
on 7 December 2026, with Vue 3.5.47, Svelte 5.60.2 and Solid 1.9.20, in jsdom and in Chromium 156. A workflow
named `<img src=x onerror=…>` with the link `javascript:…`, rendered four ways. Rerun with `./run.sh` in that
directory.

| Binding | Vue | Svelte | Solid |
| --- | --- | --- | --- |
| Text | Escaped | Escaped | Escaped |
| Attribute | Escaped | Escaped | Escaped |
| A bound `href` | **Not rewritten: the `javascript:` URL ran on click**, no warning | The same | The same |
| The raw-HTML escape hatch | The handler ran; lint `vue/no-v-html` only warns | The handler ran; lint errors | The handler ran; lint errors |
| A static `javascript:` URL | No lint rule flags it | Only through a compiler warning outside the recommended lint | `solid/jsx-no-script-url` flags it |

The token is the same for all three: a script that runs through the raw-HTML hatch or a `javascript:` link
reads `sessionStorage`. In Chromium, a CSP of `default-src 'self'; script-src 'self'` blocked both routes in all
three, while the application's own bundled code still read the token.

So the three escape the same things, leave the same two holes, and the CSP closes them alike. Vue's
recommended lint is the weakest on both holes, and its i18n library has the worst recent record, in helpers
the project need not use.

### Learning cost (decisive)

No time was recorded in the spikes. Their notes: Vue's documentation "very clear, with an interactive
tutorial", "the most learning resources"; Svelte's learning curve "gentle", with the risk that "many
tutorials and answers online still use the Svelte 4 syntax"; Solid's reactivity "easy to misuse when you are
learning", with "fewer examples", and since 17 November its notes describe the previous major version.

Vue and Svelte are close; Solid does worse, now more than when it was spiked.

## Verdict

**Keep**, on three conditions, met in T09 (web skeleton) and the client's first checks:

1. **The lint covers what Svelte gives by default**: `eslint-plugin-vuejs-accessibility` in its recommended
   configuration with `label-has-for` set up, and `vue/no-v-html` raised to an error. Bound URLs that come from
   users or services go through one function that allows only `http:` and `https:`, since no framework does it.
2. **axe-core runs in the functional tests** over every screen of the main flow, in both languages.
3. **Translations stay plain text**: no HTML in messages, none of `vue-i18n`'s HTML helpers, and a version at
   or above 11.4.26; or Paraglide instead, before T09 lands.

The builder, a list of steps since #15, needs no node-graph editor; T33 picks its form tooling, FormKit or
`@tanstack/vue-form`.

Svelte does better on one part of a decisive criterion, accessibility checks by default. The first condition
brings Vue to the same kind of check without switching; on the builder's libraries, the ecosystem and the
learning notes, Vue does as well or better.

## Negative consequences accepted

- **Accessibility checks are configured, not built in**: a rule left out of the lint is a check nobody runs.
- **`vue-i18n`'s advisory pace**: ten in six weeks, so the team watches it or moves to Paraglide.

## The product under Svelte 5

A Svelte 5 application built with Vite, without SvelteKit, with a community or hand-written router and
`svelte-check --fail-on-warnings` in the checks, so the compiler's accessibility warnings stop a pull request.
Paraglide holds the two languages. The builder, a list of steps, uses `@tanstack/svelte-form`.
Members learn runes, and filter out tutorials written for Svelte 4. Capacitor packages the same build for
Android.

## Review trigger

- FormKit and `@tanstack/vue-form` both unmaintained, or both unable to hold a card with two branches.
- `vue-i18n` publishes another advisory in a helper the project uses.
- axe-core or a manual audit finds a failure the lint should have caught.

## Sources

- Tickets [#15](https://github.com/Holo-Org/Area/issues/15), [#39](https://github.com/Holo-Org/Area/issues/39);
  [selection-frontend.md](../plan/selection-frontend.md); the spike notes in `Spikes-frontend/` on `extras/Bootstrap`.
- npm registry, versions and dates read 7 December 2026: `vue`, `svelte`, `solid-js`, `@xyflow/vue`,
  `@xyflow/svelte`, `@vue-flow/core` (its deprecation notice), `@dschz/solid-flow`, FormKit, TanStack Form,
  VeeValidate, Superforms, Felte, Modular Forms, `vue-i18n`, `svelte-i18n`, `@solid-primitives/i18n`,
  `@inlang/paraglide-js`, `@vue/test-utils`, `@testing-library/svelte`, `@solidjs/testing-library`.
- Vue Flow, "Migrate to v2", <https://vueflow.dev/learn/troubleshooting/migrate-to-v2>; xyflow, "Vue Flow joins
  xyflow", <https://xyflow.com/blog/vue-flow-joins-xyflow>.
- `eslint-plugin-vuejs-accessibility` 2.6.3, its rules; Svelte's compiler warnings; `eslint-plugin-jsx-a11y`
  6.10.2; axe-core 4.14.1, <https://github.com/dequelabs/axe-core>.
- Advisory record: [`evidence/advisories/clients-database/`](evidence/advisories/clients-database/),
  `advisories.md` and the script that rebuilds it, from the GitHub Advisory Database and OSV, by package and by
  repository listing; for example GHSA-c5hr-7299-fgvf, GHSA-rcqx-6q8c-2c42, GHSA-3qxh-p7jc-5xh6,
  GHSA-p4f5-76q4-ffq7.
- Vue, security best practices, <https://vuejs.org/guide/best-practices/security.html>; Svelte, `{@html}`,
  <https://svelte.dev/docs/svelte/@html>; MDN, `innerHTML`.
- [`prototype/web-escaping`](https://github.com/Holo-Org/Area/tree/prototype/web-escaping/Bootstrap/spikes/web/escaping),
  its `evidence/` directory.
