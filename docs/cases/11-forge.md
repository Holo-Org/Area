# Do we keep GitHub as the forge: hosting, pull requests and Actions?

| | |
| --- | --- |
| Ticket | [Do we keep GitHub as the forge: hosting, pull requests and Actions?](https://github.com/Holo-Org/Area/issues/62) |
| Lead | P2 |
| Ready by | Defence: Final, Mon 18 Jan 2027 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/62#issuecomment-7498359007) |
| Verdict | **Keep** |
| Evidence taken | 7 December 2026 |
| Criteria | [11. Forge](../plan/criteria.md#11-forge) |

## The need

The forge hosts the repository, its pull requests and its CI. What the project asks of it:

- CI that runs the flake's checks and the NixOS VM test of the release and rollback
  ([Does a failed post-deployment check bring back the previous NixOS generation without human action?](https://github.com/Holo-Org/Area/issues/42))
  on every pull request, which needs `/dev/kvm` on the runner;
- a protected `main`: required checks, approvals, and a merge that refuses a red or pending check;
- secret scanning, since SYS-SECRETS is selected;
- a container registry for the Docker Compose images, and static pages for the OIDC relay
  ([Where is the OIDC relay page hosted for the MVP, and who keeps it up?](https://github.com/Holo-Org/Area/issues/44));
- no cost: the organisation is on GitHub's free plan, and Area is public.

[Does the repository stay public, and under which licence?](https://github.com/Holo-Org/Area/issues/72)
decided that Area stays public with no licence, on purpose.

What exists on GitHub today: three rulesets on Area, secret scanning and push protection on, eleven
reusable workflows and four composite actions in `Holo-Org/.github`, the `/merge` bot, and board
automation.

## The alternatives

| Alternative | Gate: free | Gate: maintained | Argued |
| --- | --- | --- | --- |
| GitHub | Yes: standard runners are free for public repositories | Yes | Yes |
| GitLab.com | Yes, with 400 CI minutes a month per top-level group on the Free tier | Yes | Yes |
| Codeberg | Only for a project under a licence: its terms of use require public repository content to be "made available under a copyright licence". Area has none by decision. Read second-hand; the official text did not load | Yes (Forgejo) | One line, below |
| A self-hosted Forgejo | Software free; the host is not, and needs `/dev/kvm` for the VM test. Its cost is unknown | Yes: Forgejo 17.0 released 15 October 2026; 15.0 is supported until 15 July 2027 | Yes |

**Codeberg** fails the gate as long as Area has no licence. Its CI also falls short of the first criterion:
Woodpecker CI is granted on application, runs `linux/amd64` only and is "provided as-is and might break at
any time"; hosted Forgejo Actions is an open alpha. It offers no secret scanning.

## The criteria and the evidence

### CI runs the flake's checks and the NixOS VM test on every pull request, free for a public repository (decisive)

| | Minutes for a public repository | KVM for the VM test |
| --- | --- | --- |
| GitHub | Free on standard runners; 20 concurrent jobs; 6 hours per job; `ubuntu-24.04` with 4 vCPUs and 16 GB, an arm64 runner too | Works, unofficially: "nested virtualization is technically possible while using runners, it is not officially supported. Any use of nested VMs is experimental and done at your own risk." A 2024 changelog added a `udev` rule exposing `/dev/kvm` for Android emulators |
| GitLab.com | 400 minutes a month per group, then $10 per 1,000 | Unknown: an old issue reports `/dev/kvm` missing on shared runners |
| Self-hosted Forgejo | No limit but the host | Yes, if the host has it; a shared cloud vCPU often does not |

Measured: the VM test passed on GitHub's `ubuntu-24.04` runner in
[run 47645233921](https://github.com/Holo-Org/playground/actions/runs/47645233921), on 6 December 2026, in
4 minutes 9 seconds. At that length, GitLab's 400 minutes cover about 96 runs of the VM test alone in a
month, before the flake's other checks; the team opened eleven pull requests in its first two weeks, each run
again on every push.

GitHub's reliability is the weak point. Its status page lists 50 incidents between 22 October and 4 December
2026: 9 critical, 8 major, 32 minor, 12 of them naming Actions. On 2 December, a critical incident on
webhooks and Actions lasted 4 hours 25 minutes; on 2 February 2026, hosted runners were unavailable in every
region for 5 hours 53 minutes.

### Protects `main`: required checks and a merge that refuses a red or pending check (decisive)

GitHub's rulesets are available on the free plan for a public repository (organisation-wide rulesets need
Enterprise, so each repository carries its own). Area's `review` ruleset requires an approval from a member
other than the last pusher and the `lint` check. One trap: a workflow skipped by a path filter leaves its
required check pending forever, which
[What does the test strategy cover, and which checks gate a contribution?](https://github.com/Holo-Org/Area/issues/26)
avoids by not filtering on paths.

GitLab.com and Forgejo both protect branches; what each enforces on approvals and pending pipelines, on the
tiers available here, was not compared.

### Secret scanning and push protection (supporting)

GitHub: free on public repositories, both on for Area. GitLab.com: secret push protection is on the Ultimate
tier only; the Free tier detects secrets in a pipeline job, after the push. Forgejo: none built in.

### A container registry and static pages (supporting)

GitHub: the Container registry is "currently free"; Pages gives 1 GB, with a soft limit of 100 GB of
traffic a month, and already serves the relay. GitLab.com: registry and Pages free. Forgejo: a package
registry; pages need an extra service.

### Security cost (decisive)

The vendor's record over three years: in May 2026 GitHub reported unauthorised access to about 3,800 of its
own internal repositories, from a compromised employee device. Customers of GitHub Enterprise Server had to
rotate a signing key; GitHub said customers of its cloud service needed to take no action (Canadian Centre for
Cyber Security, alert AL26-013; GitHub's blog). The incidents of GitLab.com over the same period were not
compiled for this case.

What the forge reaches is everything: the code, the CI and its secrets, the board, the merge bot's key, the
relay page. Where those secrets can travel is the repository case's scenario (case 8).

Scenario: a secret pushed by mistake is blocked before it reaches the repository.

GitHub's push protection refuses a push containing a token in a format it supports; it is on for Area. **Not reproduced**: a convincing test needs a real token of a supported
provider, created and revoked for the purpose, which is a member's action. It is a task for whoever leads the
case. On GitLab.com's Free tier the same push would land, and be reported by a pipeline afterwards; on
Forgejo, nothing would catch it.

### Learning cost (decisive)

Every member has worked on GitHub since the start: all four have opened issues, commented and reviewed, and
three have opened pull requests (`e_contrib` in [the metrics snapshot](evidence/process-metrics-2026-12-07.md)).
A move would mean rewriting the eleven reusable workflows, four composite actions, the merge bot and the
board's automation, and migrating 69 issues and 11 pull requests, with 42 days left before the Final.
On GitLab's Free tier, blocking links between issues and epics are paid features.

## Verdict

**Keep.** No alternative does better on a decisive criterion. GitLab.com's Free tier caps CI minutes and
keeps push protection for its top tier; a self-hosted Forgejo could give official KVM support, on a host
whose cost and upkeep nobody has measured, and gives up secret scanning; Codeberg fails the gate.

## Negative consequences accepted

- **The VM test runs on a feature GitHub does not support.** If nested virtualisation goes away, the release
  test moves to a self-hosted runner or stops running in CI.
- **One vendor holds everything.** An outage stops CI, merges and the board at once: 17 critical or major
  incidents in six weeks this autumn.
- **Rulesets are kept by hand in every repository**, since organisation-wide rulesets are not on the free
  plan.

## The product under GitLab.com

The repository and its merge requests move to a GitLab group. CI is a `.gitlab-ci.yml` with the flake's checks
on shared runners, within 400 minutes a month; whether the VM test runs there depends on `/dev/kvm`, untested.
Secrets pushed by mistake are found by a pipeline after the push. Planning moves too, or stays on GitHub
with no link to the merge requests (case 12). The relay page moves to GitLab Pages, which changes its
address, a breaking change for every installation. The merge bot, the lint and the board's automation are
rewritten.

## Review trigger

- GitHub ends nested virtualisation on its hosted runners, or the VM test fails on it twice for that reason.
- A GitHub outage that stops a defence's release.
- The team gives Area a licence: Codeberg then passes the gate and gets argued.

## Sources

- GitHub: Actions billing and limits, hosted runners (nested virtualisation),
  <https://docs.github.com/en/actions/reference/runners/github-hosted-runners>; rulesets; secret scanning and
  push protection; Packages billing; Pages limits. Read 7 December 2026.
- GitHub status history, <https://www.githubstatus.com/>, 50 incidents from 22 October to 4 December 2026.
- Canadian Centre for Cyber Security, alert AL26-013,
  <https://cyber.gc.ca/en/alerts-advisories/al26-013-security-incident-impacting-github-internal-repositories>;
  GitHub, <https://github.blog/security/investigating-unauthorized-access-to-githubs-internal-repositories/>.
- GitLab.com pricing and feature tiers, <https://about.gitlab.com/pricing/>; secret push protection docs.
- Codeberg: terms of use, §2, read second-hand; <https://docs.codeberg.org/getting-started/licensing/>;
  Woodpecker CI on Codeberg, <https://docs.codeberg.org/ci/>.
- Forgejo releases, <https://forgejo.org/releases/>.
- VM test run: <https://github.com/Holo-Org/playground/actions/runs/47645233921>.
