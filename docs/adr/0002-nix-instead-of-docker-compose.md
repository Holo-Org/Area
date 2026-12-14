# ADR-0002: Nix instead of Docker Compose for reproducible builds

- Status: Accepted, once the teaching staff agreed to the divergence in
  [Get the teaching staff's written agreement on our divergences from the subject](https://github.com/Holo-Org/Area/issues/20)
- Date: 2026-11-30, accepted 2026-12-07
- Argued against its alternatives in its case,
  [Do we keep Nix instead of Docker Compose to build, run and deploy?](https://github.com/Holo-Org/Area/issues/56),
  on [the cases' criteria](../plan/criteria.md)
- Related: [ADR-0001](0001-graphql-instead-of-openapi.md),
  [GraphQL backend research, §7](https://github.com/Holo-Org/Area/blob/extras/Bootstrap/docs/backend/GraphQL.research.md#7-nix-friendliness-nixpkgs-unstable)

## Context

The subject requires the whole product to be reproducibly buildable and
runnable with Docker Compose. The delivered stack must make the server and web
client reachable locally and produce an installable Android application. The
documentation must state the commands and the resulting endpoints and artifacts
([subject](../subject/area-project.pdf), "Reproducible construction").

Our infrastructure is built on Nix, so we diverge from the Docker Compose
requirement. The requirement behind it still stands: anyone must be able to
build and run the product from a clean checkout, with pinned dependencies and
documented commands. The subject allows the divergence when the change, its
reason and its consequences are documented.

## Decision

The repository is a Nix flake, and every build and run goes through it:

- `flake.lock` pins nixpkgs and every other input. Nix writes this lock file
  itself, and it locks direct and indirect inputs transitively, so the same
  commit builds with the same toolchains
  ([`nix flake` manual](https://nix.dev/manual/nix/latest/command-ref/new-cli/nix3-flake)).
  The `nix flake` command is still marked experimental in the Nix manual
  ([same page](https://nix.dev/manual/nix/latest/command-ref/new-cli/nix3-flake)),
  so the README states the Nix version we use and how to enable flakes.
- **Packages:** one package for the server, one for the web client, and one
  for the Android APK. Each language's dependencies are pinned through its
  lockfile and the matching nixpkgs builder (research note §7.2).
- **Running locally:** `nix run` targets start the server, the hook worker and
  the database, and serve the web client. The README lists the commands, ports
  and resulting artifacts, as the subject asks for Docker Compose.
- **Deployment:** a NixOS module declares the server and the worker as
  `systemd.services` (research note §7.2). CI builds each release once and
  publishes its closures, signed, to a binary cache that outlives the host
  ([#41](https://github.com/Holo-Org/Area/issues/41); its provider is still
  open in [#79](https://github.com/Holo-Org/Area/issues/79)).
  The host only fetches them, by the store paths the release names, and has
  local builds disabled; derivations marked `preferLocalBuild` still build
  locally, so the release must show none is built there (#19). It trusts only
  the team's cache and key once its module forces both lists: NixOS adds
  `cache.nixos.org` and its key by default. When the post-deployment check
  fails, the host switches back to the NixOS system it ran before, by the
  store path it recorded before switching, as
  [Does a failed post-deployment check bring back the previous NixOS generation without human action?](https://github.com/Holo-Org/Area/issues/42)
  showed. How this adapts SYS-RELEASE is settled in
  [What does the SYS-RELEASE Nix variant keep, and where does it diverge?](https://github.com/Holo-Org/Area/issues/19).
- **Android:** the SDK comes from `androidenv.composeAndroidPackages`, with
  `accept_license = true` set explicitly in the flake. nixpkgs has no Gradle
  build function for Android. It documents how to point Gradle at the
  Nix-provided SDK (`ANDROID_HOME`, aapt2)
  ([nixpkgs android section](https://github.com/NixOS/nixpkgs/blob/master/doc/languages-frameworks/android.section.md)),
  and Gradle dependencies are pinned through `gradle.fetchDeps` (research
  note §7.2).
- **Development:** a `devShells.default` provides every toolchain.
- **CI:** `jj-vet.toml` lists every check, run before each push and in
  GitHub Actions. Tests and builds are Nix derivations, sandboxed and without
  network; linters run in the devShell; `nix flake check` builds the same
  derivations locally. The schema contract test of
  [ADR-0001](0001-graphql-instead-of-openapi.md) is among them
  ([#26](https://github.com/Holo-Org/Area/issues/26)).

## Alternatives considered

- **Docker Compose, as the subject describes.** Familiar to evaluators, and the
  usual answer. Rejected because it would duplicate infrastructure the team
  already runs on Nix, and container images only pin what their Dockerfiles
  pin. Base image tags and `apt`/`npm` steps drift unless they are pinned
  separately. Compose verifies no image signature, and Docker Content Trust,
  the check `docker pull` offered, is being retired: its Notary service shuts
  down on 8 December 2026.
- **Docker Compose as the only way in.** Rejected for the reasons above, but
  Docker Compose stays as a **secondary path** for anyone who has Docker and
  not Nix, a team member included. It comes in two forms, both driven by the
  flake so that nothing is described twice:
  - *build from source*: a Compose file whose containers start from the
    official `nixos/nix` image and run the flake's own build and run targets;
  - *run released images*: Nix builds OCI images with `dockerTools`, CI
    publishes them, and a Compose file pulls them by tag.

  Neither form is the deployment path, which stays NixOS and `systemd`.
- **Copying closures straight from CI to the host, with no cache.** Simpler,
  and the host would trust only an SSH key. Rejected because a store path
  that a release names could no longer be fetched once garbage-collected,
  and because CI would hold a key that Nix treats as root on the host
  ([`trusted-users`](https://nix.dev/manual/nix/latest/command-ref/conf-file.html#conf-trusted-users)).
- **A CI runner on the host.** Rejected: it builds on the production machine
  and runs every pull request's code there.

## Consequences

- Evaluators and new contributors need Nix with flakes enabled, or Docker for
  the secondary Compose path. The README gives the exact install and enable
  steps and the commands to build and run everything, for both.
- The Compose path must be kept working, yet no check starts it:
  [#26](https://github.com/Holo-Org/Area/issues/26)'s gate leaves it out, and
  T74 builds both forms on Tue 12 Jan. Until then a change can break it
  unnoticed, a gap accepted since only members without Nix use it. From T74 a
  nightly check builds both forms; it is not required, since an image build is
  too slow for every pull request, and a break shows within a day.
- Every dependency change in an ecosystem that uses a fixed-output hash or a
  generated deps file needs one more step in the same contribution (for
  example Go's `vendorHash`, or Gradle's `deps.json`). CI's `nix build`
  catches a stale hash. How costly this is for each stack is weighed in the
  backend research note.
- The Android build depends on Gradle running against the Nix-provided SDK, a
  path nixpkgs documents but does not wrap.
  [Does the Android APK build through Nix from a clean checkout?](https://github.com/Holo-Org/Area/issues/16)
  proved it, bit for bit, on `x86_64-linux` and `aarch64-darwin`; it fails
  on `aarch64-linux`, whose Android build tools nixpkgs ships for x86_64 only.
- The binary cache's signing key becomes the root of trust of every
  deployment. It is a CI secret. The host trusts only its public key as long
  as `trusted-users` holds nothing but `root`: a trusted user of the Nix
  daemon can add keys and copy unsigned paths in.
- Since any earlier release can be put back, migrations follow
  expand/contract with one release of compatibility, and ship
  down-migrations for redeploys further back.
