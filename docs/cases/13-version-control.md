# Do we keep Git as the version-control system and protocol?

| | |
| --- | --- |
| Ticket | [Do we keep Git as the version-control system and protocol?](https://github.com/Holo-Org/Area/issues/64) |
| Lead | P2 |
| Ready by | Defence: Final, Mon 18 Jan 2027 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/64#issuecomment-7498360898) |
| Verdict | **Keep** |
| Evidence taken | 7 December 2026 |
| Criteria | [13. Version control](../plan/criteria.md#13-version-control) |

## The need

The repository's format and protocol are what every other tool reads: the forge, CI, the Nix flake's inputs,
the members' clients, and the evaluators who check that "the repository history supports" each member's
explanation. SYS-RELEASE adds one demand: a pushed version tag produces a release, so a tag must stay where
it was pushed.

Members use Git or Jujutsu (`jj`) as their client. Jujutsu stores its history in a Git repository and
pushes Git, so it is a client of this decision, not an alternative to it
([Which decisions need a written defence, and what does a defence contain?](https://github.com/Holo-Org/Area/issues/32)).

## The alternatives

| Alternative | Gate: free | Gate: maintained | Argued |
| --- | --- | --- | --- |
| Git | Yes, free software | 2.56.1, 23 October 2026 | Yes |
| Mercurial | Yes, free software | 7.2.6, 3 December 2026 | Yes |
| Fossil | Yes, free software | 2.28, 11 March 2026 | Yes |
| Pijul | Yes, GPL-2.0-or-later | 1.0.0-beta.26, 30 October 2026, still a beta | Yes |

## The criteria and the evidence

### Supported by the forge, CI, Nix flake inputs and every member's tools (decisive)

| | GitHub (case 11) | Flake inputs | Jujutsu |
| --- | --- | --- | --- |
| Git | Yes | `git`, `github`, `gitlab`, `sourcehut` | Its only production backend |
| Mercurial | No. Bitbucket, the last large host, dropped it in 2020; Heptapod, a GitLab fork, hosts it | `hg` | No |
| Fossil | No; it is its own forge | No | No |
| Pijul | No; it has its own host, the Nest | No | No |

Sources: the Nix manual's list of flake input types (`indirect`, `path`, `git`, `mercurial`, `tarball`,
`file`, `github`, `gitlab`, `sourcehut`); Jujutsu's documentation, whose second backend is "just a proof of
concept".

Every alternative fails this criterion while the forge is GitHub. Fossil and Pijul also fail the flake.

### The history supports each member's explanation of their own contribution (supporting)

Every merged change on `main` is one squash commit per pull request, titled for its area, with the Summary as
body, the issue as `Closes #n` and a `Co-authored-by` trailer for each other author (case 17). `git blame` or
`jj file annotate` leads from a line to that commit, and its `(#n)` to the pull request and its review. The
branches keep the intermediate commits.

Counted by account ([the metrics snapshot](evidence/process-metrics-2026-12-07.md), `e_contrib`), the four
members authored 66, 8, 6 and 2 work commits. Agents commit under their member's account (case 18), so the
history shows who answers for a change, not who typed it.

Mercurial, Fossil and Pijul keep authorship too. None changes what the history can show.

### Tags and commits can be signed and verified (supporting)

Git signs commits and tags with GPG, SSH or X.509 keys, and GitHub marks them verified; Jujutsu can sign the
commits it writes. Area's `review` ruleset does not require signed commits, although the organisation's
template for it (`rulesets/review.json` in `Holo-Org/.github`) does. How Mercurial, Fossil and Pijul sign was
not compared, since none passes the first criterion.

### Security cost (decisive)

Git's advisory record is long: it is decades old and everywhere. Over the last three years the GitHub
Advisory Database and the Git project's own announcements were not compiled for this case. What matters more
here is that every hardening the project relies on (push protection, rulesets, signed commits, Dependabot)
is built for Git on GitHub and exists for no alternative there.

Scenario: a release tag cannot be moved or deleted once pushed.

Area's `release tags` ruleset, read with `gh api repos/Holo-Org/Area/rulesets` on 7 December 2026, targets
`refs/tags/v*` and blocks deletion, updates and non-fast-forward changes. Its bypass list holds one
organisation team, whose members can still move or delete a release tag.

**Not reproduced.** On the free plan, rulesets exist only on public repositories, and the only throwaway
repository, `Holo-Org/playground`, is private: the API refuses rulesets there ("Upgrade to GitHub Pro or make
this repository public"). Reproducing it needs a temporary public repository, which a member creates.

The rule belongs to GitHub, not to Git: a Git server with no such rule accepts a forced tag update from anyone
with write access. Under Mercurial, tags are a versioned file (`.hgtags`), so "moving" a tag is a new commit
that history keeps.

### Learning cost (decisive)

Every member already works with Git or Jujutsu; nothing else would be learnt on top. The other three would be
new to all of them, with none of the forge's tooling.

## Verdict

**Keep.** Every alternative fails the decisive criterion of support by the forge, and Fossil and Pijul fail
the flake too.

## Negative consequences accepted

- **Tag protection depends on GitHub's rulesets**, and on whoever holds the bypass.
- **Squash merges keep one commit per pull request on `main`.** Finer history stays on the branches, which can
  be deleted.
- **Signed commits are not required**, though the organisation's template requires them.

## The product under Mercurial

The repository moves to Heptapod or a self-hosted Mercurial server, since GitHub does not host it. CI moves
with it (case 11). The flake reads it through `hg` inputs. Members using Jujutsu go back to a Mercurial
client. Tags are lines in `.hgtags`, so every tag is itself a commit. Release automation, rulesets, push
protection and the board's links to commits are rebuilt for the new host or lost.

## Review trigger

- The forge changes (case 11).
- A release tag found moved or deleted.

## Sources

- Git, <https://git-scm.com/>; Mercurial, <https://www.mercurial-scm.org/>; Fossil, <https://fossil-scm.org/>;
  Pijul, <https://pijul.org/>; release dates read 7 December 2026.
- Nix manual, `nix3-flake`, flake input types, <https://nix.dev/manual/nix/latest/command-ref/new-cli/nix3-flake>.
- Jujutsu documentation, architecture and Git compatibility, <https://docs.jj-vcs.dev/latest/>, v0.48.0.
- Bitbucket's end of Mercurial support, 2020; Heptapod, <https://heptapod.net/>.
- Area's rulesets, read with `gh api repos/Holo-Org/Area/rulesets`; the playground's refusal, with
  `gh api repos/Holo-Org/playground/rulesets`, 7 December 2026.
- Project data: [`evidence/process-metrics.py`](evidence/process-metrics.py) and its snapshot.
