# Do we keep Nix instead of Docker Compose to build, run and deploy?

| | |
| --- | --- |
| Ticket | [Do we keep Nix instead of Docker Compose to build, run and deploy?](https://github.com/Holo-Org/Area/issues/56) |
| Lead | P4 |
| Ready by | Defence: MVP, Mon 14 Dec 2026 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/56#issuecomment-7498354299) |
| Verdict | **Keep**, on two conditions |
| Evidence taken | 7 December 2026 |
| Criteria | [6. Build and deployment](../plan/criteria.md#6-build-and-deployment) |

## The need

The subject requires the product to be built and run reproducibly with Docker Compose, from a clean checkout,
with documented commands; SYS-RELEASE adds images per integration, releases on a version tag, a deployment
that runs published artifacts and never builds on the target, and a rollback when the post-deployment check
fails.

[ADR-0002](../adr/0002-nix-instead-of-docker-compose.md) diverges: the repository is a flake, NixOS runs the
server and the worker as `systemd` services, and CI publishes signed release closures to a binary cache that
the host pulls from, with local builds disabled
([#19](https://github.com/Holo-Org/Area/issues/19), [#41](https://github.com/Holo-Org/Area/issues/41),
[#42](https://github.com/Holo-Org/Area/issues/42)). Docker Compose stays as a secondary path, driven by the
flake. The teaching staff agreed to the divergence ([#20](https://github.com/Holo-Org/Area/issues/20)).

## The alternatives

| Alternative | Gate | Argued |
| --- | --- | --- |
| Nix, with Docker Compose as a secondary path | Nix 2.36.0 (LGPL-2.1) or Lix 2.96.0; nixpkgs-unstable | Yes |
| Docker Compose, as the subject describes | Compose v5.8.1 (Apache-2.0, 27 November 2026), Docker Engine | Yes |

Flakes are still marked experimental in Nix 2.36 and in Lix; Determinate Nix 3.24.5 ships them as stable. The
README states the version and how to enable them (ADR-0002).

## The criteria and the evidence

### Pinned all the way down, dependencies of dependencies included (decisive)

**Nix**: `flake.lock` pins nixpkgs and every input, transitively, and each language's dependencies are pinned
by their lock file and a hash or a recorded dependency list (`vendorHash`, the npm lock, Gradle's
`deps.json`). Measured in [#16](https://github.com/Holo-Org/Area/issues/16): the unsigned release APK was
bit-for-bit identical from a GitHub runner (three times), a Linux VM and a Mac.

**Docker Compose**: an image is pinned by its digest, or not at all: a tag can move. What a Dockerfile installs
with `apt` or `npm` is pinned only as far as each step pins it, and base images drift between builds unless
pinned by digest. BuildKit makes timestamps reproducible (`SOURCE_DATE_EPOCH` since 0.11, rewriting them in
layers since 0.13), not the content that steps fetch.

Nix does better, measured.

### A failed post-deployment check brings the previous release back with no human action (decisive)

**Nix**: measured in [`prototype/release-rollback`](https://github.com/Holo-Org/Area/tree/prototype/release-rollback/Bootstrap/spikes/release/rollback-vm)
(#42): a NixOS VM test in which the host pulls each release from a signed cache, switches, runs the check, and
switches back by itself when the check fails, for a release reporting the wrong commit and for one whose
database query fails, on `x86_64-linux` and `aarch64-darwin`. It works when the host returns to the system path
it recorded before switching, not to "the previous generation".

**Docker Compose**: nothing built in. Compose ignores `deploy.update_config` and `deploy.rollback_config`,
which "only applies to rolling updates in Swarm mode" (its source, `unsupported_attributes.go`). A rollback is a
script the team writes: record the running image digests, start the new ones, check, and start the recorded
ones again. The tools around it do not do it either: deploy-rs's "magic rollback" reverts when the SSH
confirmation does not come back within 30 s, not when the application fails a check; Kamal's rollback is a
command a person runs; Kubernetes "takes no action on a stalled Deployment".

Nix does better: measured, where Compose's would be written and unmeasured.

### One description for development, CI and the host (supporting)

Nix: one flake holds the development shell, the checks CI runs (#26) and the NixOS module the host runs.
Compose: one file for running, with the development toolchains and CI's steps described elsewhere. Nix does
better.

### Someone without Nix can still build and run the product (supporting)

Compose does better: Docker is what most people have. Nix keeps a Compose path for them, in two forms driven by
the flake (a `nixos/nix` container that runs the flake's targets, and images built by `dockerTools`), but no
check starts it until T74 (Tue 12 Jan), so it can break unnoticed until then.

### Security cost (decisive)

Advisory record, 7 December 2023 to 7 December 2026, from the GitHub Advisory Database, OSV, the projects'
repositories and Docker's release notes:

| | Advisories | What they reach |
| --- | --- | --- |
| Nix (CppNix) | 16: 2 critical, 3 high | The daemon and the build sandbox, on every machine that runs Nix: unsafe NAR unpacking (critical, fixed 2.24.6), a file write out of a fixed-output derivation's sandbox (critical, April 2026), store paths corrupted by unprivileged clients (high, October 2026). One, the poisoning of content-addressed realisations by an unprivileged local user (medium, August 2026), has no fix recorded |
| Lix | 9: none rated critical or high, 3 unrated | The daemon's repair escalation and a macOS sandbox escape, fixed in 2.95.4 (October 2026) |
| Docker: Engine, Compose, runc, containerd, BuildKit | 74: 3 critical, 28 high | Container escapes in runc (four high since November 2025), containerd and BuildKit; in Compose, a path traversal through OCI artifact annotations (high) and a Windows plugin search path |
| Docker Desktop | 41: 12 critical | Developer machines only |

Both fix on the day they publish. Nix has fewer. None of them is about the signature check the scenario relies
on, but three are in the NAR parser, which the host runs on what its cache sends: whether the signature is
checked before any of that parsing was not established.

Scenario: the host refuses a release closure that the binary cache's key did not sign, and never builds
anything itself.

**Reproduced** in [`prototype/signed-closures`](https://github.com/Holo-Org/Area/tree/prototype/signed-closures/Bootstrap/spikes/release/signed-closures),
stacked on the rollback prototype, on 7 December 2026 with Lix 2.95.4: CI signs one release with the team's
key, publishes one unsigned and one signed by another key, and leaves one unbuilt; a host with
`require-sigs = true`, the team's key only, the cache as its only substituter and `max-jobs = 0` pulls each by
store path. Rerun with `./run.sh` in that directory, a few seconds, only `nix` needed.

| Closure | Result |
| --- | --- |
| Signed by the team's key | Fetched |
| Unsigned, by `nix-store --realise` or by `nix copy` | Refused |
| Signed by another key | Refused |
| Unsigned, with the team's signature line pasted into its metadata | Refused |
| Not in the cache: the host would have to build it | Refused: `unable to start any build` |

Both settings are needed: the signature check stops the fetch, and `max-jobs = 0` stops the host from building
the unsigned release itself. Three ways round them, found in the prototype and in Nix's documentation and
source:

- **A trusted user** of the daemon can add keys and push unsigned paths in (`nix copy --no-check-sigs`), as
  root can. The account that runs the pull service must not be in `trusted-users`.
- **NixOS adds `cache.nixos.org` and its key by default**, so a host configured by adding the team's cache
  and key trusts both, unless the lists are forced (`lib.mkForce`).
- **A derivation marked `preferLocalBuild`** is built locally even with `max-jobs = 0`; #19 already requires
  showing that none is built on the host.

Docker Compose verifies no signature. Docker Content Trust, the signature check of `docker pull`, is off by
default and is being retired: its Notary service shuts down on 8 December 2026. A digest pins the content but
says nothing of who built it; verifying origin would take another tool (such as cosign) and a script the team
writes.

### Learning cost (decisive)

The team's infrastructure already runs on Nix (ADR-0002), and the task breakdown gives every change to the Nix
files to P4. Every member still has to read the flake to add a dependency or a check, and update a hash when a
dependency changes. Docker Compose is more widely known, by the members and by the evaluators. Compose does
better on learning; how much better was not measured.

## Verdict

**Keep**, on two conditions, in the NixOS module and its VM test:

1. **The host trusts only the team's cache and key, and nobody can widen that**: `substituters` and
   `trusted-public-keys` set with `lib.mkForce`, `trusted-users` holding only `root`, the pull service running as
   another user; a subtest in the release VM test that an unsigned and a foreign-signed closure are refused.
2. **The host builds nothing**: the same VM test realises a release with an empty local store and fails if any
   derivation, `preferLocalBuild` ones included, is built there.

Nix does better on both decisive criteria that set the two apart, measured, and on the security scenario,
where Compose has no built-in check left. Compose does better on learning and for people without Nix, which the
secondary path answers.

P4, who leads #56, accepted both conditions on 7 December 2026. They are part of T68 (SYS-RELEASE, Mon 4
Jan) in the [task breakdown](../plan/task-breakdown.md).

## Negative consequences accepted

- **Nix with flakes, still experimental**, for every member and evaluator, or Docker for the secondary path.
- **A Compose path nobody checks until T74.**
- **A hash or a recorded dependency list to update** with every dependency change, in Go, npm and Gradle.
- **The cache's signing key is the root of trust** of every deployment: a CI secret, which case 8 keeps in an
  environment only `main` may use.

## The product under Docker Compose

A `compose.yaml` with the server, the worker, PostgreSQL and a web server for the client, each image built by a
Dockerfile with every base image pinned by digest and every package step pinned by version. CI builds and pushes
the images on each merge, tagged by commit; a release names their digests. The host runs a script the team
writes: pull the new digests, `docker compose up`, run the check, and start the recorded digests again if it
fails. Signatures, if any, come from cosign, verified by the same script. The APK builds in a container with the
Android SDK, without the bit-for-bit guarantee #16 measured.

## Review trigger

- The release VM test fails one of the two subtests.
- The bucket's provider (#79) cannot serve the cache.
- A member cannot add a dependency without P4's help, after the MVP.

## Sources

- Subject, "Reproducible construction" and SYS-RELEASE; [ADR-0002](../adr/0002-nix-instead-of-docker-compose.md);
  tickets [#16](https://github.com/Holo-Org/Area/issues/16), [#19](https://github.com/Holo-Org/Area/issues/19),
  [#20](https://github.com/Holo-Org/Area/issues/20), [#26](https://github.com/Holo-Org/Area/issues/26),
  [#41](https://github.com/Holo-Org/Area/issues/41), [#42](https://github.com/Holo-Org/Area/issues/42),
  [#79](https://github.com/Holo-Org/Area/issues/79).
- Nix manual: `nix flake`, `require-sigs`, `trusted-users`, `max-jobs`; Nix source, the daemon's handling of an
  untrusted client's `dontCheckSigs`; nixpkgs, `nixos/modules/config/nix.nix` (the default substituter).
- Docker Compose v5.8.1, `unsupported_attributes.go`; Docker, "Docker Content Trust: retirement and migration
  guidance"; BuildKit, reproducible builds (`SOURCE_DATE_EPOCH`, `rewrite-timestamp`).
- deploy-rs v1.0.0, README (magic rollback); Kamal 2.12.0, `kamal rollback`; Kubernetes, Deployments
  (progress deadline).
- Advisory record: [`evidence/advisories/server-contract-build/`](evidence/advisories/server-contract-build/),
  `advisories.md` and the script that rebuilds it.
- Prototypes: [`prototype/release-rollback`](https://github.com/Holo-Org/Area/tree/prototype/release-rollback/Bootstrap/spikes/release/rollback-vm),
  [`prototype/signed-closures`](https://github.com/Holo-Org/Area/tree/prototype/signed-closures/Bootstrap/spikes/release/signed-closures),
  [`prototype/nix-apk`](https://github.com/Holo-Org/Area/tree/prototype/nix-apk/Bootstrap/spikes/mobile/nix-apk).
