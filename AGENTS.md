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

## Work inside the dev shell

Run every command inside one of the flake's dev shells. Entering one puts on
`PATH` the tools the checks of [`jj-vet.toml`](jj-vet.toml) run, and sets up the
gate that runs its `push` stage before each push. Those checks are the ones every
pull request must pass in CI. The members use jj or Git, so first see which the
clone is: a jj repository has a `.jj` directory, colocated when it also has a
`.git` one.

With direnv, [`.envrc`](.envrc) loads the default shell, which holds every
toolchain, in either kind of clone. Otherwise, run each command through a shell
as below. The `checks` shell holds what the checks need and no Android SDK.

### In a Git clone, or a colocated jj repository

- Enter the shell with `nix develop .#checks --command <command>`. Nix reads the
  work tree through Git, so it copies only the files Git tracks.
- In a Git clone, entering the shell writes Git's `pre-push` and `commit-msg`
  hooks, so `git push` runs the `push` stage first. `git push --no-verify` skips
  it: do not use it. Run the `ci` stage with `jj-vet vet --stage ci`.
- In a colocated jj repository, the shell sets the `jj vet` and `jj push`
  aliases instead, as below.

### In a jj repository that is not colocated

- Enter the shell through jj's git store:

  ```bash
  nix develop "git+file://$(jj git root)?rev=$(jj log -r @ --no-graph -T commit_id)&allRefs=1#checks" --command <command>
  ```

  Never `nix develop .` here: with no `.git`, Nix reads the repository as a plain
  directory and copies untracked files, `.env` included, into the world-readable
  store.
- The shell sets the `jj vet` and `jj push` aliases for this repository. Push
  with `jj push`, which runs the `push` stage first; `jj git push` skips it. Run
  the `ci` stage with `jj vet --stage ci`.

Whichever the clone, run the `ci` stage before asking for a review, and fix what
it reports.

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
gitignore, so add a new skill with `jj file track --include-ignored`, or
`git add --force` in a Git clone.
