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
```

## Server

In development the client calls the API on its own origin, and Vite forwards `/graphql` to the Go
server at `http://127.0.0.1:8080`. Set `AREA_SERVER_URL`, in the shell or in `.env.local`, to point
it somewhere else. The server needs no CORS for this.

## Layout

- `src/router/`: routes. Unknown paths show the not-found page, and `/profile` needs a session.
- `src/i18n/`: locale setup. Every key in `locales/en.json` must exist in each other locale file, and
  a test checks this.
- `src/views/`: one component per route.
- `src/components/`: shared components.
- `src/security/`: `safeUrl`, the one way to bind a URL that comes from a user or a service, and the
  rules a new password must meet.
- `src/session/`: a stand-in session that accepts any email and password and keeps only the email in
  `sessionStorage`. The real log-in replaces it.
- `src/theme/`: the light or dark theme. It follows the system until one is chosen on the options page.
- `src/utils/`: small helpers shared by the folders above.

## Language

The first visit uses the browser's preferred language if it is English or French, else English. A choice
made in the language selector is kept in `localStorage` (`area.locale`) and sets `<html lang>`.

## Routing

The router uses HTML5 history, so whatever serves `dist/` must answer unknown paths with `index.html`.

## Rules the lint and tests hold

These are the conditions under which Vue was chosen, in
[case 2](../docs/cases/02-web-client.md#verdict).

- `vue/no-v-html` is an error: no template renders raw HTML.
- `eslint-plugin-vuejs-accessibility` runs its recommended rules. A label may wrap its control or point
  to it with `for`.
- Translations are plain text, and a test fails if a message contains `<` or `>`. Do not use
  `vue-i18n`'s HTML helpers, and keep `vue-i18n` at 11.4.26 or later.
- A URL that comes from a user or a service is bound as `:href="safeUrl(url)"`. It keeps only absolute
  `http:` and `https:` URLs, so `javascript:` and `data:` links never reach the page.
