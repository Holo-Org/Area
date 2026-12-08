# Do we keep jj-vet to run the checks locally and in CI?

| | |
| --- | --- |
| Ticket | [Do we keep jj-vet to run the checks locally and in CI?](https://github.com/Holo-Org/Area/issues/67) |
| Lead | P4 |
| Ready by | Defence: Final, Mon 18 Jan 2027; best settled before T20 (Wed 9 Dec), which sets the gate up |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/67#issuecomment-7498363543) |
| Verdict | **Keep**: the lead weighed the split for jj-vet, the only measured difference being in its favour |
| Evidence taken | 7 December 2026 |
| Criteria | [16. Checks](../plan/criteria.md#16-checks) |

## The need

The subject expects that "on every contribution, automations run the linter, the tests and the build, and a
failure is visible on that contribution". [What does the test strategy cover, and which checks gate a contribution?](https://github.com/Holo-Org/Area/issues/26)
decided how:

- `jj-vet.toml` is the one list of checks. Its `push` stage runs before `jj push` (`gitleaks` over the pushed
  commits, formatters, linters, the schema regeneration diff, unit tests); its `ci` stage runs everything in
  GitHub Actions, one job and one status per check, on every pull request, with no path filter.
- Tests and builds are Nix derivations with filtered sources, so an unchanged check comes from the cache.
- Every `ci` check is a required status; a check skipped because no path matched passes, so nothing stays
  pending.

The members use Jujutsu or Git, and Jujutsu has no hooks: an open request since 30 June 2022
([jj#405](https://github.com/jj-vcs/jj/issues/405)). Nothing runs before a plain `jj git push`.

Area's `main` has no `jj-vet.toml` yet: T20 adds it, planned for Wednesday 9 December.

## The alternatives

Gate item of this case: it runs with the members' version-control clients, Jujutsu and Git alike.

| Alternative | Gate: free | Gate: maintained | Gate: Jujutsu and Git | Argued |
| --- | --- | --- | --- | --- |
| [jj-vet](https://github.com/renman-ymd/jj-vet) | MIT | v2.1.0, 2 December 2026 | Yes: `jj push` and `jj vet` aliases for Jujutsu; `pre-push` and `commit-msg` hooks for Git. Needs jj 0.44+ and Nushell 0.115+ installed, even for Git users | Yes |
| Plain GitHub Actions workflows | Yes | Yes | Yes, since it runs only in CI | Yes |
| [`pre-commit`](https://pre-commit.com/) | MIT | v4.7.0 | **No**: it installs Git hooks and needs a Git repository; Jujutsu runs no hook, and a non-colocated Jujutsu repository has no `.git`. Third-party wrappers exist | One line, below |
| `nix flake check`, with [git-hooks.nix](https://github.com/cachix/git-hooks.nix) for the linters | Apache-2.0 | Yes | Yes: Nix reads either; in a non-colocated repository, through the `git+file` wrapper #26 already requires | Yes |

**`pre-commit`** fails the gate for the Jujutsu users. So does lefthook (v2.3.2), which supports no Jujutsu
either. prek (v0.6.1), a reimplementation of `pre-commit`, has the same model.

Ticket #26 weighed jj-vet's own variants (its action alone, its flake export alone) and path filters. It did not
weigh `pre-commit`, lefthook, prek, git-hooks.nix or treefmt-nix.

## The criteria and the evidence

### One declaration of the checks, run before a push and in CI (decisive)

| | One declaration | Before a push | In CI |
| --- | --- | --- | --- |
| jj-vet | `jj-vet.toml` | Jujutsu: only through the `jj push` alias; a plain `jj git push` skips it. Git: a `pre-push` hook | The jj-vet action, from the same file |
| Plain workflows | The workflow files | Nothing | Yes |
| `nix flake check` with git-hooks.nix | The flake's `checks`, linters included as derivations | Jujutsu: only through an alias the team writes, exactly as with jj-vet. Git: git-hooks.nix installs hooks from the dev shell | `nix flake check`, or one job per check |

Plain workflows fail this criterion: there is no local stage. Between jj-vet and the flake, the difference is
small for Jujutsu users, who depend on an alias either way, and for Git users, who get a hook either way.

### One required status per check, and none left pending on a pull request that changes no matching path (decisive)

jj-vet's action builds a matrix from the policy, one job and one status per check, and reports a check
skipped by its paths as passed (its policy reference: a skipped check "is not a failure, even under
`--strict`"). This is designed, not yet observed on Area.

Plain workflows give one status per job. A workflow skipped by a path filter leaves its required check
pending for ever (GitHub's documentation), so either every check runs on every pull request or the workflow
decides inside a job, which reports success.

`nix flake check` in one job is one status for everything. One status per check needs a matrix built from the
flake's checks, which tools such as `nix-community/nix-github-actions` generate; not tried here. Since the
checks are cached derivations, running all of them on every pull request costs only the ones whose sources
changed.

### Time to a full result on a pull request (supporting)

Threshold: under 10 minutes with a warm cache. Not measured for any alternative: T20 sets up the first CI
and measures the APK build, cold and warm. jj-vet adds a checkout of each revision; Nix adds evaluation of the
flake. Neither cost is known for this repository.

### Who can fix it when it breaks (supporting)

jj-vet has one author: 74 of its 74 commits, 47 of them on 2 December 2026. That author is a member of this
team, so a fix can be quick, and only that member knows the code, which is Nushell. The repository has no
issues, pull requests, stars or forks from anyone else. It is built on `jj run`, added in jj 0.43.0 (1 July
2026) and changed in every release since; jj-vet tests itself against jj 0.44 to 0.46 and the latest. Its
v1.2.1, v2.0.0 and v2.1.0 all came out on 2 December 2026, and v2.0.0 renamed the tool (formerly jj-ci), its
policy file, its alias and its action.

git-hooks.nix belongs to Cachix, with outside contributors; Nix is maintained by its community. Every member
must learn Nix anyway (case 6).

### Security cost (decisive)

Advisory record: none for jj-vet, which has existed since 14 September 2026 and has no users outside this
team, so the absence says little. It has no `SECURITY.md`, and private vulnerability reporting is off on its
repository: nobody outside could report a flaw privately. Its documented use in CI is `@v2`, a tag its owner
can move; a pin by commit removes that. The flake's checks run in Nix's sandbox; Nix's own record is in case 6.

What each reaches: in CI, the job's token, the same for every alternative. Locally, jj-vet copies each
revision with its tracked files only, so an ignored `.env` never enters a check, and the `git+file` wrapper
does the same for Nix (#26).

Scenario: a commit holding a secret is stopped before the push, and again in CI when the local stage was
skipped.

**Reproduced** with [`evidence/jj-vet-secret.sh`](evidence/jj-vet-secret.sh), on 7 December 2026, jj 0.47.1,
gitleaks 8.30.1, Nushell 0.117.0, jj-vet at `db38990`. A throwaway repository whose second commit adds a random
token in GitHub's format, and a policy whose one check is `gitleaks`:

| Step | Result |
| --- | --- |
| `jj-vet vet --stage push` | `gitleaks ✗`, exit 1: stopped |
| A plain `jj git push` | Exit 0: the commit reached the remote, since no stage ran |
| `jj-vet vet --stage ci` on what was pushed | `gitleaks ✗`, exit 1: stopped again |

On GitHub, push protection would have refused the push in step 2 (case 11). One more finding: an earlier run,
with a token typed by hand in the same format (`ghp_aBcDeFg…0123456789`), passed `gitleaks` without a finding;
a random one was caught. Why was not established. The scanner is a heuristic, which is why #26 keeps push
protection behind it.

The flake alternative gives the same result: `gitleaks` as a check, run before the push by whoever uses the
alias, and in CI regardless.

### Learning cost (decisive)

Nobody but its author has used jj-vet: Area has no policy file yet. Every member would learn its policy
format, its stages and its aliases or hooks, and install jj and Nushell if they use Git. With the flake
alternative, what they learn is Nix's `checks`, which the project needs anyway for its tests and builds (#26:
"`nix flake check` builds the same derivations locally"), plus git-hooks.nix's module for the linters. This
is reasoned, not measured.

## Verdict

**Keep**, on one condition: **pin jj-vet's CI action by commit** in T20, `renman-ymd/jj-vet@<commit>` with its
version in a comment, rather than the moving `v2` tag.

On the decisive criteria the evidence is mixed:

- jj-vet does better on one status per check, by design, where the flake needs a generated matrix;
- `nix flake check` with git-hooks.nix may do better on learning cost, since the team learns Nix anyway, and
  does better on who can fix it;
- both stop a secret the same way, and both rely on an alias for Jujutsu users.

Switching would fit: no policy file exists yet. Under the [verdict rule](../plan/criteria.md#the-verdict) the
lead weighs such a split, and P4 did so on 7 December 2026, for jj-vet. Its advantage, one status per check,
follows from its design and is measured; the flake's, on learning cost, is a guess nobody measured, and the
timed comparison that would settle it costs time the plan does not have. Security is equal. P4 leads this
case and wrote jj-vet, so this weighing is the author's; the record says so, and who can fix it when it
breaks stays the cost accepted below.

jj-vet has a `SECURITY.md` and private vulnerability reporting since the same day.

## Negative consequences accepted

- **The local stage is a convention for Jujutsu users.** Until Jujutsu has hooks, a plain `jj git push` skips
  it; CI and push protection catch what slips through.
- **The scanner misses some secrets**, as the hand-typed token showed.
- **Only P4 knows jj-vet's code.** When it breaks, the fix waits for P4, and jj-vet depends on `jj run`,
  which has changed in every jj release since it appeared.

## The product under `nix flake check` with git-hooks.nix

The flake's `checks` hold every test and build, as #26 already makes them, and the linters, formatters and
`gitleaks` as git-hooks.nix derivations. A Git user's dev shell installs a `pre-push` hook that runs them; a
Jujutsu user runs `nix flake check`, or a `jj push` alias that runs it and then pushes. CI runs one job per
check, from a matrix generated from the flake, each a required status that never stays pending since no path
filter exists. `jj-vet.toml`, the jj-vet action and Nushell disappear from the project.

## Review trigger

- T20: whichever is set up, if it takes more than half a day or a CI run takes more than 10 minutes warm.
- A jj release that breaks `jj run`, or jj gains hooks.
- A member other than its author has to fix jj-vet.

## Sources

- Ticket [#26](https://github.com/Holo-Org/Area/issues/26), its resolution and evidence.
- jj-vet: <https://github.com/renman-ymd/jj-vet>, README, `docs/reference/commands.md` and `policy.md`;
  commits, releases and repository settings read through the GitHub API on 7 December 2026.
- Jujutsu, hooks: <https://github.com/jj-vcs/jj/issues/405>; Git compatibility,
  <https://docs.jj-vcs.dev/latest/git-compatibility/>.
- pre-commit, <https://pre-commit.com/>; lefthook, <https://github.com/evilmartians/lefthook>; prek,
  <https://github.com/j178/prek>; git-hooks.nix, <https://github.com/cachix/git-hooks.nix>; treefmt-nix,
  <https://github.com/numtide/treefmt-nix>.
- GitHub, required checks and skipped workflows,
  <https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/troubleshooting-required-status-checks>.
- Scenario: [`evidence/jj-vet-secret.sh`](evidence/jj-vet-secret.sh).
