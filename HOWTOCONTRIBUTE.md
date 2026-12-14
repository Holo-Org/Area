# How to contribute

AREA follows the organisation's contribution rules, in
[`Holo-Org/.github`](https://github.com/Holo-Org/.github/blob/main/CONTRIBUTING.md):
issues, branch names, commit titles, pull requests and `/merge`. They apply to
everything that reaches `main`, and this file does not change them.

This file lists the few places where the repository departs from them.

## Branches that never merge

Some branches answer a question or keep material aside. They are never merged
into `main`, so the rules that exist to merge cleanly do not apply to them.

| Branch | What it holds |
|---|---|
| `prototype/<slug>` | A throw-away experiment that answers one question |
| `research/<slug>` | The notes of one investigation, sometimes with the code that measured it |
| `extras/Bootstrap` | The groundwork the project started from: decision matrices, criteria and spikes |
| `private/<slug>` | A prototype that cannot be pushed because it holds sensitive data |

On these branches:

- The branch name is `<kind>/<slug>`, not `<kind>/<component>/<slug>`.
- Nothing from the organisation's `CONTRIBUTING.md` is required inside them:
  no issue, no pull request, no `component:` label, no commit title or body
  limits. A pull request opened from one is closed, not merged.
- The branch is based on `root()`, the empty commit under every history, and
  never on a commit of `main`. A prototype may be based on another prototype.
- Files sit at the root of the branch, not under `Bootstrap/`, `spikes/` or
  `docs/`, since there is no tree to fit into.
- The branch runs and builds by itself. A file it needs from elsewhere is copied
  in, not referenced.

To start one:

```nu
jj new 'root()'
jj bookmark create prototype/my-question
```

Once a prototype's question is decided, its branch stays as the evidence. Only a
decision, written as a case or an ADR, goes through the normal flow to `main`.

## Finding what used to be in `Bootstrap/`

`main` no longer has a `Bootstrap/` folder. The documents link to what they cite:

- A decision, a criteria sheet or a spike write-up lives on `extras/Bootstrap`,
  at the path it had without the leading `Bootstrap/`.
- A spike that answered a question of the decision map is a prototype or research
  branch of its own. Its files are at the root of that branch.

An older commit of `main` still has the folder, if a path from the history is needed.
