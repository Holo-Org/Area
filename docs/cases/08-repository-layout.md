# Do we keep one repository for the server, the clients and the infrastructure?

| | |
| --- | --- |
| Ticket | [Do we keep one repository for the server, the clients and the infrastructure?](https://github.com/Holo-Org/Area/issues/58) |
| Lead | Anyone |
| Ready by | Defence: MVP, Tue 15 Dec 2026 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/58#issuecomment-7498356262) |
| Verdict | **Keep**, on two conditions |
| Evidence taken | 7 December 2026 |
| Criteria | [8. Repository layout](../plan/criteria.md#8-repository-layout) |

## The need

`Holo-Org/Area` holds the server, the web client, the Android client (the web client packaged with Capacitor,
case 3) and the infrastructure. Both clients generate their API code from the committed `schema.graphql`,
and one flake builds every part.

The subject speaks of "the repository", which contains a `README.md` and a `HOWTOCONTRIBUTE.md`. It also
warns against full-stack frameworks, "because a single codebase blurs the boundary this project requires
between clients and server, and makes splitting the work between members much harder". One repository is not
one codebase: the server and the clients are separate programs, and the boundary between them is
`schema.graphql`.

## The alternatives

| Alternative | Gate | Argued |
| --- | --- | --- |
| One repository | Passes: free on GitHub, nothing to maintain | Yes |
| One repository per component: server, web and Android client, infrastructure | Passes | Yes |

Splitting the web client from its Android packaging would put one codebase in two repositories, which case 3
rules out; the per-component alternative keeps them together.

## The criteria and the evidence

### A change to the contract lands in one pull request, with the server and both clients (decisive)

In one repository, a pull request that changes `schema.graphql` also carries the regenerated server code and
both clients' generated code, and the checks of
[What does the test strategy cover, and which checks gate a contribution?](https://github.com/Holo-Org/Area/issues/26)
refuse it unless gqlgen's regeneration leaves no diff and both clients generate and build. The server and the
clients can never disagree on `main`.

Across repositories, the schema has to travel:

| Way | What it costs |
| --- | --- |
| A package on GitHub's npm registry | A token on every machine and CI run that installs it, even for a public package |
| Git submodules | Jujutsu does not support them: they "will not show up in the working copy" |
| A flake input pinned to the server's commit | Each client bumps its lock in its own pull request, after the server's has merged |

Each makes a contract change at least two pull requests, merged in order, with a window in which `main` of
one repository builds against an older schema than the other's. This criterion is met only by one repository.

### One flake and one CI (supporting)

One repository: one `flake.lock` pins one nixpkgs for every part, and one set of checks. Per component: four
flakes, each with its own lock, unless the infrastructure's flake takes the others as inputs, and four
repositories whose rulesets are copied by hand, since organisation-wide rulesets need a paid plan.

### Review boundaries between the parts (supporting)

One repository puts every part in front of every reviewer. On GitHub's free plan for a public repository, the
only control by path is a `CODEOWNERS` file, which requires a named reviewer's approval for the paths it
lists; push rules restricted by path are not available. No `CODEOWNERS` file exists in Area. The task
breakdown pins "every change to the Nix files" to P4 by convention only.

Separate repositories draw the boundary by access: a member can be given write on one and read on another.
With four members who all work on every part, the same four would hold write everywhere.

### Security cost (decisive)

Scenario: which secrets a CI run can reach, and how far a compromised workflow could go.

Observed on a throwaway repository, and documented by GitHub: a workflow that exists only on a branch, pushed
by anyone with write access, runs with every secret the repository can see and with the token permissions the
repository grants by default. A workflow on a fork receives no secrets and a read-only token. So a CI run's
reach is set by three things: which secrets the repository can see, the default permissions of its token, and
who may write to it.

- **In one repository**, every member with write access reaches every secret the repository can see,
  including those meant for the release.
- **Split per component**, a member's reach shrinks only if each repository has different writers or
  different secrets. The same four members would write everywhere; secrets shared at the organisation level
  reach every repository allowed to see them, so four repositories means four places they reach; and the
  release key in the infrastructure repository would need a token that other repositories use to trigger a
  release, a new secret within reach of whoever writes to them.

What limits the reach is the same in either layout: keep the release key in a deployment environment that only
`main` may use, with a required reviewer; give the default token read access only; pin every action and
reusable workflow by commit; and let each organisation secret reach only the repositories that use it. The
detailed audit of Area's current settings, and the experiment behind the observation above, are on the
unpublished `private/ci-reach-never-push` bookmark, held back until the team decides what to publish.

Splitting adds no protection that these settings do not give in one repository, and adds places to forget them.

### Learning cost (decisive)

None for one repository: it is how the team works today. Per component, every member would learn the
cross-repository flow (versioned schema packages or lock bumps, ordered merges), and every workflow and
ruleset would be kept four times.

## Verdict

**Keep**, on two conditions, before the MVP:

1. **Apply the reach limits listed above**, starting with where the release key will live: as a repository
   secret it would be readable from any branch, so it goes into an environment restricted to `main` with a
   required reviewer.
2. **Add a `CODEOWNERS` file** for the paths the team wants a named reviewer on, at least the Nix files and
   the workflows, so the convention that only P4 changes the Nix files gets a review behind it.

The per-component alternative does worse on the decisive criterion this layout exists for, and no better on
security.

Where the conditions stand, as P4, the organisation's owner, decided on 7 December 2026:

1. The release key does not exist yet; it goes into an environment of its own when T68 creates it. The
   merge app's key is in Area's `merge` environment, which only `main` may use, and the shared merge job
   reads it there ([Holo-Org/.github#46](https://github.com/Holo-Org/.github/issues/46)). Area is out of the
   app's organisation secret and variables. Since
   [Holo-Org/Area#82](https://github.com/Holo-Org/Area/pull/82), each workflow grants only what it needs,
   the default token is read-only, and Actions cannot approve pull requests. The reusable workflows stay
   called at `@main` (case 17). The mirror key reaches only the three repositories that mirror, Area among
   them; the planning key stays organisation-wide, a risk accepted before these cases.
2. Set aside: without a `CODEOWNERS` file the ruleset's code-owner review does nothing, which P4 judges
   harmless for now.

## Negative consequences accepted

- **Every member can reach every part**, and every secret the repository sees, through a workflow on a branch.
- **One repository's history mixes every part.** Reading one component's history needs a path filter.
- **A break on `main` in one part blocks pull requests on every part**, since the checks run together.

## The product under one repository per component

`Holo-Org/area-server`, `Holo-Org/area-client` (web and Android) and `Holo-Org/area-infra`. The server
publishes `schema.graphql` with each release; the client pins it as a flake input and regenerates in its own
pull request, merged after the server's. During the gap, the client's `main` builds against the previous
schema. The infrastructure's flake takes both as inputs and builds the release, with the release key in its
own repository and a cross-repository trigger. Each repository carries its own rulesets, workflows and labels.

## Review trigger

- A member who should not reach the release key joins, or the team grows past the four.
- A contract change that has to be split across pull requests for another reason.

## Sources

- Subject: `area-project.txt`, the documentation requirement and the warning on full-stack frameworks.
- Ticket [#26](https://github.com/Holo-Org/Area/issues/26); [task-breakdown.md](../plan/task-breakdown.md).
- GitHub documentation: events that trigger workflows (secrets and forks), the `GITHUB_TOKEN`'s permissions,
  deployment environments, `CODEOWNERS`, rulesets and push rulesets by plan, npm registry authentication.
  Read 7 December 2026.
- GitHub Security Lab, "Keeping your GitHub Actions and workflows secure: Preventing pwn requests",
  <https://securitylab.github.com/resources/github-actions-preventing-pwn-requests/>.
- Jujutsu, Git compatibility, submodules, <https://docs.jj-vcs.dev/latest/git-compatibility/>.
