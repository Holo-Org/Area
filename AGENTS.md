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

The workflows in [`.github/workflows`](.github/workflows) call the organisation's
reusable workflows, which check those conventions on every pull request.

When `gh` cannot infer the repository, give it `--repo Holo-Org/Area`.
