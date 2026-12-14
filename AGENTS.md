# AREA

The conventions for this repository are shared across the `Holo-Org` organisation
and live in [`Holo-Org/.github`](https://github.com/Holo-Org/.github). Read its
[`AGENTS.md`](https://github.com/Holo-Org/.github/blob/main/AGENTS.md) before
changing anything here. It leads to:

- [`CONTRIBUTING.md`](https://github.com/Holo-Org/.github/blob/main/CONTRIBUTING.md):
  commits, branches, pull requests and issues.
- [`docs/planning.md`](https://github.com/Holo-Org/.github/blob/main/docs/planning.md):
  issue types, their fields and how work is scheduled.
- [`docs/labels.md`](https://github.com/Holo-Org/.github/blob/main/docs/labels.md):
  the label namespaces.

This repository departs from them in a few places, listed in
[`HOWTOCONTRIBUTE.md`](HOWTOCONTRIBUTE.md): the `prototype/*`, `research/*` and
`extras/Bootstrap` branches never merge and skip those rules.

The workflows in [`.github/workflows`](.github/workflows) call the organisation's
reusable workflows, which check those conventions on every pull request.

When `gh` cannot infer the repository, give it `--repo Holo-Org/Area`.

## Opening a pull request

A pull request that skips any of these fails the `lint` check.

- Open or pick the issue first when the change was reported, planned or needs
  discussing. A small fix found in passing needs none: say why in the pull
  request, and do not open an issue only to have a number.
- Write the body from the organisation's
  [pull request template](https://github.com/Holo-Org/.github/blob/main/.github/PULL_REQUEST_TEMPLATE.md),
  keeping its headings. `Summary` becomes the squash commit body, so it is never
  empty. `Related issue` reads `Closes #123`, `Part of #123` or
  `No issue: <reason>`.
- Give it exactly one `component:` label, taken from
  [`.github/labels.yml`](.github/labels.yml).
- Name the branch `<kind>/<component>/<slug>`, with the kinds from the
  organisation's `planning/conventions.yml`.
- After pushing, read the lint comment the bot leaves on the pull request and
  fix everything it lists. It is edited in place on every push.

## Agent skills

The skills in [`.claude/skills`](.claude/skills) cover planning, tickets, labels
and writing. They read the organisation's issue tracker and triage label docs in
`Holo-Org/.github`, under `docs/agents/`. `.claude/` is hidden by a common global
gitignore, so add a new skill with `jj file track --include-ignored`.
