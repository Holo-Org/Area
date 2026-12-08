# Do we keep semantic versioning, bumped by the release labels of merged pull requests?

| | |
| --- | --- |
| Ticket | [Do we keep semantic versioning, bumped by the release labels of merged pull requests?](https://github.com/Holo-Org/Area/issues/66) |
| Lead | P4 |
| Ready by | Defence: Final, Mon 18 Jan 2027 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/66#issuecomment-7498362715) |
| Verdict | **Keep**, on four conditions; the scheme has not been used yet |
| Evidence taken | 7 December 2026 |
| Criteria | [15. Versioning](../plan/criteria.md#15-versioning) |

## The need

The subject asks that "pushing a version tag produces a release by automation" and that the evaluator
"matches the version reported by the running product to a release and its commit". It asks for a version
tag, not for a particular scheme.

Two decisions build on it. [What does the SYS-RELEASE Nix variant keep, and where does it diverge?](https://github.com/Holo-Org/Area/issues/19)
turns a pushed `vX.Y.Z` tag into a GitHub Release with a changelog and the APK, which the host then deploys.
[Does a failed post-deployment check bring back the previous NixOS generation without human action?](https://github.com/Holo-Org/Area/issues/42)
has the running product report `{ version { tag commit storePath } }`.

The product has two kinds of consumer: the web client, deployed with the server, and the Android APK,
installed on phones and updated later, if at all. A change that breaks a client built against the previous
contract breaks every APK already installed.

The decision, from the organisation's `docs/labels.md`: `release: major`, `release: minor` and
`release: patch` are labels "on pull requests only". "The release workflow reads it from the merged pull
request, takes the largest where several apply, and tags. No label, no release."

## The alternatives

| Alternative | Gate: free | Gate: maintained | Argued |
| --- | --- | --- | --- |
| Semantic versions bumped by pull request labels | Yes | [SemVer 2.0.0](https://semver.org/spec/v2.0.0.html); the workflow is the team's own | Yes |
| Semantic versions bumped from Conventional Commits | Yes | [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/); release-please 17.12.0 and semantic-release 26.0.2, both released in the last year | Yes |
| Calendar versions | Yes | [CalVer](https://calver.org/), spec 26.0 | Yes |
| No version but the commit | Yes | Nothing to maintain | Yes |

Changesets (`@changesets/cli` 3.1.0), a file per pull request that declares its bump, is a variant of the
first: the bump is still declared by a person at review, in the tree rather than on the pull request. It is
built "with a focus on monorepos" of npm packages, and whether it runs for a Go server with no
`package.json` is not known. It is not argued further.

## The criteria and the evidence

### The version says whether a client built against the previous `schema.graphql` still works (decisive)

SemVer says so by definition, with two conditions the project has not met.

- **The public API has to be declared.** SemVer's first rule: software using it "MUST declare a public
  API". Nothing in the repository declares Area's. It is more than `schema.graphql`: the plain HTTP routes
  in `docs/http-routes.md`, the catalogue's identifiers, which
  [What schema does the service-discovery description follow, and how is it versioned?](https://github.com/Holo-Org/Area/issues/30)
  makes data ("an incompatible change gets a new identifier"), and the OIDC relay page's address and the
  app scheme it forwards to, whose change
  [Where is the OIDC relay page hosted for the MVP, and who keeps it up?](https://github.com/Holo-Org/Area/issues/44)
  calls "a breaking change for every installation".
- **Below 1.0.0, the number says nothing.** SemVer, rule 4: "Major version zero (0.y.z) is for initial
  development. Anything MAY change at any time." The organisation's other product, R-Type, stays on 0.x
  "until the final defense". If Area does the same, this criterion fails whatever the labels say.

A person choosing the label can get it wrong, and nothing checks it. A tool can check half of it.
`graphql-inspector diff` (CLI 7.0.11, MIT) exits with an error on a breaking change: run on a removed field,
it reported "Detected 1 breaking change" and exited 1. Its classes are not SemVer's, though. Its source rates
a new `@deprecated` as non-breaking, where SemVer rule 7 requires a minor bump for a deprecation, and a new
enum value as "dangerous", which is neither. It also cannot see the catalogue: identifiers are data, so "a
schema diff never sees one disappear" (ticket 30).

Conventional Commits carries the same information through the commit type, so it meets this criterion
exactly as well as labels. Calendar versions do not try: CalVer "deliberately does not attempt to
communicate breaking changes". A commit hash says nothing about compatibility.

### The bump is decided once, by a person, at review (decisive)

| | Where the bump is decided | Kept in the history |
| --- | --- | --- |
| Labels | A label on the pull request, visible at review | No: labels do not enter the commit, which the `/merge` bot composes from the title and the Summary |
| Conventional Commits | The type in the pull request's title, which becomes the commit's title | Yes |
| CalVer, commit | Nothing to decide | n/a |

Both SemVer variants meet the criterion. Conventional Commits does not fit the organisation's conventions as
they stand. Running the lint's own `check_title` from `Holo-Org/.github` (commit `ad1b3f5`):

| Title | Lint |
| --- | --- |
| `feat: add the hook runner` | accepted |
| `feat(engine): add the hook runner` | refused: scope |
| `feat!: drop the v1 field` | refused: `!` |
| `chore(main): release 0.2.0`, release-please's default | refused |
| `engine: walk the nodes`, the team's style | accepted, but not a type any release tool reads |

The `/merge` bot's footer holds the issue reference and co-authors only, so it cannot carry a `BREAKING
CHANGE:` footer either. Switching means changing the organisation's title convention (case 17).

### A tag produces the release that SYS-RELEASE deploys (supporting)

No release workflow exists in Area or in `Holo-Org/.github`. R-Type has one: it reads the labels of the
merged pull request, takes the largest, computes the next version with a script and tags. Area's is part of
T68 (SYS-RELEASE, Nix variant), planned for Mon 4 Jan. release-please and semantic-release would do this
off the shelf; CalVer needs only a date; a commit alone fails the subject's "version tag".

The organisation's documents disagree with its lint: `docs/labels.md` says the workflow "takes the largest
where several apply", while the lint refuses a pull request with two `release:` labels, "a merge causes one
bump". The lint does not require a label, and cannot judge whether a label is right.

### Security cost (decisive)

Advisory record, GitHub Advisory Database, 7 December 2026: none in the last three years for
`semantic-release` (two older ones, 2020 and 2022, both on disclosing secrets), `release-please`, its
GitHub Action, or `@changesets/cli`. The label scheme runs no third-party code: its workflow is the team's.

Reach: every scheme ends in a workflow that pushes a tag and creates a release, so it holds `contents:
write`; release-please and semantic-release also open pull requests or publish with their token. Who may
create a release tag is a property of the repository's rules, the same for every scheme (case 8).

Scenario: a running host's reported version leads back to one commit and one store path.

This is reproduced, independently of the scheme, by
[`prototype/release-rollback`](https://github.com/Holo-Org/Area/tree/prototype/release-rollback/Bootstrap/spikes/release/rollback-vm).
Its stub server answers `{ version { tag commit storePath } }`; release v2 is built from a stale checkout
and reports v1's commit, so the post-deployment check fails on the commit and the host goes back to v1. Rerun
on x86_64-linux or aarch64-linux with KVM: `nix build -L .#checks.x86_64-linux.rollback` from that
directory. Once pushed, a `v*` tag cannot be moved or deleted: the `release tags` ruleset forbids it, so a
tag keeps pointing at one commit.

A commit hash alone would make the chain shorter (no tag to resolve) but fails the subject. CalVer and SemVer
are equal here.

### Learning cost (decisive)

None of the five merged pull requests carries a `release:` label (the pull requests that
[`evidence/process-metrics.py`](evidence/process-metrics.py) fetches): the convention has not been used once, which is consistent with nothing having been released. Whether the
members who built R-Type's release workflow are on this team is not recorded. Conventional Commits would
mean learning a second title grammar and dropping the one the lint enforces; CalVer and commits need nothing.

## Verdict

**Keep**, on four conditions, before the first release (T68, Mon 4 Jan):

1. **Declare the public API** in the repository: `schema.graphql`, the routes in `docs/http-routes.md`, the
   catalogue's identifiers and the OIDC relay's address and scheme, with what counts as breaking for each.
2. **Decide when 1.0.0 is cut.** Until then the version says nothing about compatibility (SemVer rule 4),
   and the decisive criterion fails. The MVP's first deployed release is the natural point; a deprecation
   window then follows from installed APKs lagging the server.
3. **Make the organisation's documents and its lint agree** on one label per pull request.
4. **Report, on each pull request, `graphql-inspector diff` against `main` next to the label**, as a report
   that blocks nothing, like the schema diff in
   [What does the test strategy cover, and which checks gate a contribution?](https://github.com/Holo-Org/Area/issues/26).
   A breaking result under a label below `major` gets a reviewer's look.

No alternative does better on a decisive criterion. Conventional Commits is as good on both, keeps the bump
in the history, and has off-the-shelf tooling, but costs a change of the organisation's title convention
and of the merge bot. CalVer and the commit alone fail the first criterion.

Where the conditions stand, as P4, who leads #66, decided on 7 December 2026:

1. Declared in [`docs/public-api.md`](../public-api.md), with what counts as breaking for each part.
2. 1.0.0 is the version installed at the Final, after candidates tagged 1.0.0-rc.N; the MVP is 0.1.0.
   Until then a `release: major` label moves the minor number, so the label means the same before and after
   1.0.0 ([public API](../public-api.md#before-100)). Each minor version gets a `release/0.N` branch for its
   fixes, and every tag a GitHub Release with the APK.
3. Done: [Holo-Org/.github#45](https://github.com/Holo-Org/.github/pull/45) made `docs/labels.md` say one
   label per pull request, as the lint enforces, and that no release workflow exists yet.
4. Part of T11 in the [task breakdown](../plan/task-breakdown.md), as a report that blocks nothing.

## Negative consequences accepted

- **The bump is not in the history.** A label lives on GitHub; reading why a version was major means
  opening the pull request.
- **A wrong label is caught only by a reviewer.** The schema report helps for `schema.graphql`, not for the
  catalogue or the routes.
- **The workflow is the team's to write and keep**, where release-please would bring one.

## The product under Conventional Commits

Pull request titles become `feat: …` and `fix: …`, with no scope and no `!`, because the lint refuses both;
the `<area>:` prefix the team uses today disappears. A breaking change needs a `BREAKING CHANGE:` footer,
which means changing the `/merge` bot, since its footer holds only the issue and the co-authors.
release-please keeps a Release pull request open; merging it tags and publishes. That pull request has to pass
the organisation's lint (Summary, Related issue, one `component:` label), which is untested and would need
configuration. The changelog is generated from the commit titles. The version numbers themselves would be the
same.

## Review trigger

- At T68 (Mon 4 Jan), when the release workflow is written: the four conditions above are not met.
- The first release whose label the schema report contradicts.
- An installed APK broken by a release not marked major.

## Sources

- Subject: `area-project.txt`, SYS-RELEASE and the evaluator's version check.
- `Holo-Org/.github` at `ad1b3f5`: `docs/labels.md`, `docs/merging.md`, `actions/lint-pr/lib.sh`
  (`check_title`, `check_release`); `Holo-Org/R-Type`, `.github/workflows/release.yml`.
- SemVer 2.0.0, <https://semver.org/spec/v2.0.0.html>; CalVer, <https://calver.org/>; Conventional Commits
  1.0.0, <https://www.conventionalcommits.org/en/v1.0.0/>; release-please,
  <https://github.com/googleapis/release-please>; semantic-release,
  <https://semantic-release.gitbook.io/semantic-release/>; changesets, <https://github.com/changesets/changesets>.
- graphql-inspector, <https://github.com/graphql-hive/graphql-inspector>, CLI 7.0.11, `packages/core/src/diff/changes/`.
- GitHub Advisory Database, queried 7 December 2026: `gh api /advisories -f ecosystem=npm -f affects=<package>`.
- [`prototype/release-rollback`](https://github.com/Holo-Org/Area/tree/prototype/release-rollback/Bootstrap/spikes/release/rollback-vm).
- Tickets [19](https://github.com/Holo-Org/Area/issues/19), [26](https://github.com/Holo-Org/Area/issues/26),
  [30](https://github.com/Holo-Org/Area/issues/30), [42](https://github.com/Holo-Org/Area/issues/42),
  [44](https://github.com/Holo-Org/Area/issues/44).
