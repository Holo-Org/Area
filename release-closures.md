# Where are release closures published, and does the host fetch them by push or pull?

Answers Holo-Org/Area issue #41. Researched on 2026-12-06 from official documentation, project READMEs and, where a README was silent, the project's own source code (read locally, not run). "Not documented" means the page I read says nothing on the point; it does not mean the answer is "no". Anything I could not establish is marked **unverified** and collected in "What I could not verify".

How to read this file: facts are quoted or paraphrased from the cited page. Every section marked **Judgement** is my opinion, not a documented fact.

## Scope and method

Already decided, so not reopened here:

- the deployment runs published, signed Nix closures from a cache that outlives the host;
- the host (a single NixOS VPS or server) has local builds disabled (`max-jobs = 0`) and trusts only the cache's public key (`trusted-public-keys`, `require-sigs` on);
- a GitHub Release for tag `vX.Y.Z` records the store paths;
- after a switch, a post-deployment check must pass (expected commit reported by a GraphQL field, plus one read-only GraphQL query against PostgreSQL), otherwise the host switches back to the previous NixOS generation without human action;
- redeploying any earlier release is one command, also exposed as a GitHub Actions `workflow_dispatch`;
- rejected: `nix copy` straight from CI to the host with no cache, and a CI runner on the host.

Two questions remain. **Where** do the closures live (the cache)? **How** does the host receive a deployment (push or pull)? For each candidate I record cost and limits for a four-person student project, retention, signing model, what the host must trust and expose, and setup effort (for WHERE); and credentials, where the check and rollback run, how a redeploy of a tag is triggered, and maintenance status (for HOW).

Facts about this repository, read with `gh`: `Holo-Org/Area` is **public** and the `Holo-Org` organisation is on the `free` plan. This matters for hosted-cache free tiers and for GitHub Environments (see below).

Tool versions: I took the versions in `nixpkgs-unstable` as of today, by running `nix eval nixpkgs#<tool>.version`: Nix 2.35.6, deploy-rs 1.0.0, colmena 0.5.0 (upstream tagged 0.6.0 yesterday), harmonia 3.3.0, cachix 1.15.0. `comin` is not packaged in that nixpkgs revision under that name; I used upstream release v0.14.0. I did not run any of the deployment tools against a real host; everything about their behaviour comes from documentation and source.

## Summary: WHERE

| Candidate | Cost for 4 students | Retention of old closures | Who signs | Host reads | Effort |
|---|---|---|---|---|---|
| Cachix (hosted) | Free: 5 GB, "for open source projects"; paid plans not priced on the page | LRU eviction at the storage limit; protected only if pinned | Cachix (managed) or CI (self-signed) | `https://<cache>.cachix.org`, anonymous if public | Low |
| FlakeHub Cache | Paid plans only | Not documented | Not documented | JWT via `determinate-nixd`, not a plain public key | Not a fit |
| Attic (self-hosted) | Server + S3-compatible storage + database | Kept unless GC is enabled (time-based GC is off by default) | The Attic server, on the fly | Attic server over HTTPS | High |
| Harmonia, nix-serve (self-hosted) | A machine whose own store is the cache | Whatever stays in that machine's store | The server | The server over HTTP(S) | Medium; not a durable store by itself |
| S3-compatible bucket (R2, B2, Hetzner, others) | Cents to about EUR 6.49/month; free tiers cover 10 GB | Forever unless a lifecycle rule or a person deletes | CI, with a key held as a secret | Public HTTPS URL, anonymous | Medium |
| GitHub Releases as the cache | Free, no stated bandwidth or total-size limit | As long as the release exists | CI | Needs a layout Nix cannot use as-is | Not a fit |
| GHCR / OCI | Free (currently, per GitHub) | As long as the image exists | CI | Needs a third-party translating proxy | Not a fit |
| GitHub Actions cache | Free, 10 GB per repository | Unused entries removed after 7 days | n/a | Not reachable from the host | Not a fit |

## Summary: HOW

| Candidate | Direction | Inbound credential on host | Where the check and rollback run | Redeploy of tag `vX.Y.Z` | Status |
|---|---|---|---|---|---|
| deploy-rs | Push | SSH key held by CI, host exposes sshd | Rollback on host, but triggered only by lost SSH confirmation; app check not supported | Run `deploy` from the tag's checkout | 1.0.0 on 2026-10-19; active |
| colmena | Push | SSH key held by CI, host exposes sshd | No rollback documented | Run `colmena apply` from the tag's checkout | 0.6.0 on 2026-12-05 after 0.5.0 on 2026-09-22 |
| `nixos-rebuild --target-host` / plain ssh | Push | SSH key held by CI, host exposes sshd | Whatever the team scripts, from CI | Re-run with the tag's store path | Part of NixOS |
| comin | Pull (git) | None (public repository) or a read token | Post-deployment command runs, but its failure does not roll back | Not supported as designed (see below) | v0.14.0 on 2026-07-19; active |
| Cachix Deploy | Pull (agent, websocket) | None inbound; an agent token on the host | `rollbackScript` runs on the host; non-zero exit rolls back | `cachix deploy activate` with the old store path | Hosted service; agent open source |
| Own systemd service + `nixos-rebuild --store-path` or `switch-to-configuration` | Pull | None | Whatever the team writes, on the host | Move the "desired release" pointer | Team-owned code |

## WHERE: candidates

### What the host needs from any cache

Sources: <https://nix.dev/manual/nix/latest/command-ref/conf-file>, <https://nix.dev/manual/nix/latest/command-ref/nix-store/generate-binary-cache-key>, <https://nix.dev/manual/nix/latest/command-ref/nix-store/realise>, <https://nix.dev/manual/nix/latest/protocols/binary-cache>

- Settings on the host: `substituters` (URLs of stores to fetch from), `trusted-public-keys` (keys that verify signed store objects), `require-sigs` (default `true`: non-content-addressed paths added or copied to the store must carry a trusted signature), and `max-jobs` (the manual says to use `0` "to disable local builds").
- `nix-store --generate-binary-cache-key` produces an Ed25519 key pair; the key name is used by clients to look up keys when verifying.
- `nix-store --realise <store path>` on a path that is not yet valid tries "to fetch the associated store objects in the path's closure from substituters". So a store path named in a release is enough to ask the host to fetch it, provided a configured substituter has it.
- A binary cache is a root `nix-cache-info` file plus one `.narinfo` per store object, pointing by a "usually relative" URL to a compressed NAR.
- Gotcha: `narinfo-cache-negative-ttl` defaults to 3600 seconds. If the host looked a path up before CI published it, it may keep answering "not found" for up to an hour. `narinfo-cache-positive-ttl` defaults to about a month.
- Every option below ends in the same host configuration: one URL in `substituters`, one public key in `trusted-public-keys`.

### Cachix (hosted)

Sources: <https://www.cachix.org/pricing>, <https://docs.cachix.org/garbage-collection.html>, <https://docs.cachix.org/pins.html>, <https://docs.cachix.org/security.html>, <https://docs.cachix.org/using-a-cache.html>, <https://github.com/cachix/cachix-action>, <https://docs.cachix.org/faq.html>

- **Cost and limits**:
  - Free plan: $0, 5 GB, "for open source projects", unlimited bandwidth behind a Cloudflare CDN, 20 Cachix Deploy agents.
  - Starter, Standard, Pro: 50, 250 and 1500 GiB with a 14-day trial; their prices are not shown ("Please contact").
  - Entries are compressed (the page says "up to 90%" saved).
  - Whether a student project qualifies as "open source", and whether the cache must then be public: **not documented** on the page. The repository is public.
- **Retention**:
  - Garbage collection runs when the account reaches its storage limit and selects least recently accessed paths first (paths never accessed use their creation date). A warning email goes out near the limit; the pricing page says 85%, the garbage-collection page says 80%.
  - "Recent access affects order but doesn't guarantee retention, so pin any paths you need to keep."
  - A pin gives a name to a store path; `cachix pin MY_CACHE <name> ./result` protects the root and its runtime closure. Without `--keep-revisions` or `--keep-days` a pin keeps all revisions indefinitely. Build-only dependencies are not protected. Pinned storage counts towards the plan.
  - So a release closure from months ago can still be fetched only if CI pinned it, and only while the pinned total stays within the plan.
- **Signing**: a cache is "managed" by default, meaning Cachix creates and holds the signing key and signs paths after they are pushed. The alternative is a "self-signed" cache, with the key created and held by you and signing done on the pushing machine. `cachix-action` takes `signingKey` for this.
- **Credentials**: pushing to any cache needs a token. "Cachix tokens and signing keys provide full read and/or write access to your caches." Whether a push-only token exists: not documented on the pages read. Reading a public cache needs none; a private cache needs a read token on the host.
- **What the host trusts and exposes**: the substituter `https://<cache>.cachix.org` and the cache's public key. With a managed key, the host trusts Cachix to sign only what the team pushed; the docs say that using a cache means trusting that the binaries "were built by the user with write access". Nothing inbound is exposed.
- **Setup effort**: low. A token as a repository secret, `cachix-action` in the workflow, plus a pin step in the release job.

### FlakeHub Cache

Source: <https://docs.determinate.systems/flakehub/cache/>

- "Available only on paid plans" (prices not on the page). Authentication is by JWTs issued by the CI provider, not by a plain public key; pulling outside CI uses `determinate-nixd login`. Only trusted builders can push.
- Storage limits, retention and signing are not documented on that page. **Unverified**: pricing page (a fetch returned 404).
- **Judgement**: this changes the host's trust model (a login agent and JWTs rather than `trusted-public-keys` alone), which the decided design does not allow for. Not a fit.

### garnix

Source: <https://garnix.io/docs/caching> (read via a search summary only)

- garnix builds your flake itself and serves the result from `https://cache.garnix.io`; a private cache needs a GitHub token in a netrc file. Pricing and free-tier terms: **unverified**, not found. Since the team's CI is GitHub Actions and garnix would replace the build step, I did not pursue it.

### Attic (self-hosted)

Sources: <https://github.com/zhaofengli/attic>, <https://docs.attic.rs/>, <https://docs.attic.rs/admin-guide/deployment/nixos.html>, `server/src/config-template.toml` and `server/src/config.rs` in the repository

- **Description**: "a self-hostable Nix Binary Cache server backed by an S3-compatible storage provider", with global deduplication. The README says "Attic is an early prototype." The last commit on the default branch is dated 2026-07-06 and the repository has no tagged releases (the `releases/latest` API call returned 404). nixpkgs-unstable carries `0-unstable-2026-07-06`.
- **Signing**: "Signing is done on-the-fly by the server when store paths are fetched." Pushers never hold the signing key; they hold a JWT. The signing key therefore lives on the Attic server.
- **Retention**: unused paths can be garbage-collected least-recently-used. In the shipped config template, time-based GC is off by default (`default-retention-period` is zero; it can be set per cache), so closures stay unless configured otherwise.
- **Storage**: README says S3-compatible; the config template offers `type = "local"` or `"s3"`. The NixOS deployment page lists S3 as optional (MinIO, Backblaze B2, Cloudflare R2 as examples) and PostgreSQL as optional. The server needs a secret `ATTIC_SERVER_TOKEN_RS256_SECRET_BASE64`.
- **What the host trusts and exposes**: the Attic server's URL and public key. The Attic server must be reachable from the host and from CI, and must not die with the host. Running it on the same VPS defeats "a cache that outlives the host", unless its storage and database are external.
- **Cost and effort**: one more service to run (server, database, bucket, TLS, secrets, upgrades). **Judgement**: highest effort of the options here for no gain over a plain bucket at this scale; the "early prototype" label and the cadence of commits are further reasons for caution.

### Harmonia and nix-serve (self-hosted)

Sources: <https://github.com/nix-community/harmonia>, <https://github.com/edolstra/nix-serve>

- Both serve a machine's own `/nix/store` over HTTP as a binary cache. Harmonia: "serves your /nix/store as a binary cache over http", signing off unless `sign_key_paths` is set. nix-serve: "a small utility to serve a Nix store as a binary cache"; signing via `NIX_SECRET_KEY_FILE`. Harmonia v3.3.0 was released 2026-09-18; nix-serve's last commit is 2025-09-09; nix-serve-ng (an Arista fork) had a commit on 2026-04-30. None of the READMEs states a maturity level.
- They are not durable stores in themselves: the cache is whatever sits in that machine's store, so an ephemeral CI runner cannot be the server. You would need a dedicated always-on machine that CI copies closures to, and that machine's disk becomes the retention policy. It would also be a second server to secure.
- **Judgement**: only sensible if the team already has such a machine. Not researched further.

### S3-compatible bucket (`s3://` or plain HTTPS), self-signed in CI

Sources: <https://nix.dev/manual/nix/latest/store/types/s3-binary-cache-store>, <https://nix.dev/manual/nix/latest/store/types/http-binary-cache-store>, <https://nix.dev/manual/nix/latest/command-ref/new-cli/nix3-store-sign>, <https://developers.cloudflare.com/r2/pricing/>, <https://developers.cloudflare.com/r2/buckets/public-buckets/>, <https://developers.cloudflare.com/r2/api/tokens/>, <https://www.backblaze.com/cloud-storage/pricing>, <https://www.backblaze.com/docs/cloud-storage-application-keys>, <https://www.hetzner.com/storage/object-storage/>

- **Mechanism**: Nix can write to `s3://bucket` with an `endpoint` setting for non-AWS providers, and the S3 store has `secret-key` / `secret-keys` settings to sign what is uploaded (`nix store sign --key-file` signs existing paths, and is marked experimental). For reads, the manual recommends the plain HTTP binary cache store when the cache is public, so the host needs only an `https://` URL in `substituters`, with no credential on the host. For writes, Nix uses the AWS SDK credential chain and the IAM actions include `s3:PutObject` and multipart upload.
- **Cost** (as shown on each page today):
  - Cloudflare R2, Standard class: 10 GB-month, 1 million Class A and 10 million Class B operations free; then $0.015 per GB-month; egress free. Whether a payment method is needed to sign up: not stated.
  - Backblaze B2: from $6.95 per TB per month; first 10 GB always free; free egress up to 3x stored data, then $0.01/GB; "S3 compatible". Whether a trial exists: not stated.
  - Hetzner Object Storage: base price EUR 6.49 per month excluding VAT, which includes 1 TB of storage and 1 TB of egress; S3-compatible; locations Falkenstein, Helsinki, Nuremberg. I did not read the overage prices reliably.
- **Public read path**: R2's `r2.dev` URLs are "rate-limited and should only be used for development purposes"; production use needs a custom domain, whose DNS zone must be in the same Cloudflare account (a partial CNAME setup is allowed). B2 public-bucket and Hetzner public-read options: **unverified**, not read.
- **Scoped write credentials**: R2 API tokens can be "Object Read & Write" scoped to chosen buckets. B2 application keys can be limited to one bucket and to Read and Write, Read Only or Write Only. So the CI credential can be limited to this one bucket.
- **Retention**: nothing garbage-collects a bucket by itself; objects stay until someone deletes them or a lifecycle rule does. That is the one option here where "a closure from months ago" is kept by default. The cost of that is unbounded growth; sizes are unmeasured (see unverified).
- **Signing model**: the key pair is made by the team and the secret key lives in CI (a GitHub secret) because CI signs while uploading. Whoever can read that secret, or change the workflow that uses it, can get the host to run anything. The host holds only the public key.
- **Setup effort**: medium. A bucket and a scoped key, a signing key, a public read URL, and a few workflow lines: `nix copy --to 's3://bucket?endpoint=...&secret-key=...'` (settings names verified; I did not run the command).

### GitHub as the cache: Releases, GHCR, Actions cache

Sources: <https://docs.github.com/en/repositories/releasing-projects-on-github/about-releases>, <https://docs.github.com/en/billing/concepts/product-billing/github-packages>, <https://docs.github.com/en/site-policy/github-terms/github-terms-for-additional-products-and-features>, <https://docs.github.com/en/actions/reference/workflows-and-actions/dependency-caching>, <https://github.com/linyinfeng/oranc>

- **Release assets**: each file must be under 2 GiB, a release can hold up to 1000 assets, and the page states "There is no limit on the total size of a release, nor bandwidth usage." Retention is not stated; assets live as long as the release. The problem is not cost but shape: a binary cache is one `.narinfo` plus one NAR per store path under a common base URL, and a NixOS closure has many paths, which can exceed 1000 assets per release for a closure of a few hundred paths, with one narinfo and one NAR each. I did not test whether a flat layout of release assets would satisfy Nix's HTTP store (the binary-cache protocol page says the NAR URL is "usually relative" and does not address flat layouts). The alternative of attaching one `nix-store --export` bundle per release and running `nix-store --import` on the host is documented as a pair, but the `--import` page says nothing about signature checking, so I cannot say whether `require-sigs` would apply. **Unverified.**
- **GHCR / OCI**: GitHub's Packages billing page says container image storage and bandwidth are "currently free" and gives a month's notice before that changes. Nix cannot use an OCI registry as a substituter directly. `oranc` (a translating server) exists, but its README says pushing to ghcr.io "may violate the terms of service of GitHub", marks its repository schema "still unstable", and says the repository must be public. GitHub's additional-products terms say Packages bandwidth is limited by the Acceptable Use Policies, and, for Actions, "don't use Actions as a content delivery network". A translating proxy would also be a service the host depends on. Not a fit.
- **GitHub Actions cache**: default 10 GB per repository, entries not accessed for over 7 days are removed, and caches are scoped by branch. It is designed to speed up CI, not to serve a host; not a fit.
- **Judgement**: GitHub is the right place for the release record (tag, notes, store paths), not for the cache bytes.

## HOW: candidates

### Push: deploy-rs

Sources: <https://github.com/serokell/deploy-rs> (README, `CHANGELOG.md`, `src/cli.rs`, `src/push.rs`, `src/deploy.rs`, `src/bin/activate.rs` read locally at the default branch)

- **Flow**: `deploy` is run on a deployer (here, CI) against a flake with a `deploy.nodes` attribute. By default it builds the profile on the deployer, then copies the closure to the node (`nix copy`, with `--substitute-on-destination` unless `fastConnection` is set, so the node may fetch from its own substituters what they have). `remoteBuild` builds on the node instead, which cannot work with `max-jobs = 0` unless every path is substitutable. The README does not mention taking a literal store path as input; the source has a legacy branch for a literal store path in the `deploy` attribute, which I did not exercise.
  - **Judgement**: deploy-rs does not enforce "the host fetches from the cache"; anything the cache lacks would be pushed from CI. That is the shape of the rejected direct-copy option, so pushing everything to the cache first would be a discipline, not a guarantee.
- **Credentials**: an SSH connection to `sshUser` (default your local user), with sudo if the profile user differs. CI therefore holds a private key that opens a root-capable session on the host, and the host exposes sshd. GitHub documents that the Actions IP ranges "are not dedicated to GitHub Actions" and advises against adding them to an allowlist (<https://docs.github.com/en/actions/reference/runners/github-hosted-runners>), so restricting sshd by source address is not practical on GitHub-hosted runners.
- **Magic rollback** (default on): after activation, deploy-rs opens a second SSH connection and removes a canary file under `tempPath` (default `/tmp`); the activating process on the host watches for that removal with inotify and, if it does not happen within `confirmTimeout` (default 30 seconds), rolls back. `autoRollback` (default `true`) separately reactivates the previous profile if activation itself fails, and `activationTimeout` defaults to 240 seconds.
- **How magic rollback relates to the application check**: it does not. Magic rollback proves that, after activation, the deployer can still reach the host over SSH and run a command. It is not extensible with a user-supplied probe in the options and source I read, and it knows nothing about GraphQL, the commit, or PostgreSQL. A broken app behind a working sshd is "confirmed". To get the required behaviour with deploy-rs, CI would run the app check after `deploy` returns and, on failure, either run a second deploy of the previous tag or SSH in and roll back by hand. In that arrangement the rollback is triggered by CI, which means it depends on CI still being able to reach the host.
- **Redeploy of `vX.Y.Z`**: a workflow_dispatch that checks out the tag and runs `deploy`.
- **Status**: first versioned release 1.0.0 on 2026-10-19, commits as recent as 2026-12-04. The changelog's "Unreleased" section records two fixes that matter here: since 1.0.0, auto rollback after a failed activation with magic rollback enabled could return before the rollback finished, leaving the target on the failed generation while `deploy` reported that it had rolled back (#411); and a timed-out deployment left its canary file behind (#415). Both fixes are not in a tagged release as of the changelog I read.

### Push: colmena

Sources: <https://colmena.cli.rs/unstable/reference/cli.html>, <https://github.com/nix-community/colmena> (release list via the API)

- `colmena apply` builds on the machine running it unless `--build-on-target` is given, copies the closure over SSH (`--no-substitute` stops the remote host from using substituters during the copy, so by default it may), and activates. Goals are `build`, `push`, `switch`, `boot`, `test`, `dry-activate`, `upload-keys`.
- The CLI reference I read lists no rollback option, no pre-built store path input and no health-check option. Credentials: SSH, as for deploy-rs.
- Releases: 0.4.0 in 2023-05, 0.5.0 on 2026-09-22, 0.6.0 on 2026-12-05. Long gap, active now.
- **Judgement**: same inbound-SSH exposure as deploy-rs and, from what I read, fewer safeguards.

### Push: `nixos-rebuild --target-host` and plain ssh

Sources: `nixos-rebuild --help` man page from `nixos-rebuild-ng` in nixpkgs-unstable (run locally), <https://nix.dev/manual/nix/latest/command-ref/nix-store/realise>

- `--target-host` activates on an SSH-reachable host, needing root access for `switch`, `boot`, `test`. `--use-substitutes` makes the copy use substitutes. `--rollback` rolls back to the previous generation of the system profile.
- `--store-path path` ("Use a pre-built NixOS system store path at path instead of evaluating and building") exists in this nixos-rebuild-ng; it "skips the evaluation and build phases entirely", works with `switch`, `boot`, `test`, `dry-activate`, and is mutually exclusive with `--rollback` and `--flake`. This is the closest existing match to "the release names a store path". Which stable NixOS release first shipped `--store-path`: **unverified**. Whether the command fetches a missing path from substituters itself: **unverified**; running `nix-store --realise <path>` first does that per the Nix manual.
- It has no health check and no automatic rollback; those are scripts the team would write. If used from CI, it needs the same inbound SSH key as the other push tools.
- Plain ssh from CI is the same thing with the team's own commands.

### Pull: comin

Sources: <https://github.com/nlewo/comin> (README, `docs/features.md`, `docs/design.md`, `docs/generated-module-options.md`, `docs/howtos.md`, `internal/deployer/deployer.go`)

- **Model**: on the host, a daemon polls Git remotes (the quick start says a new commit on `main` is deployed within 60 seconds), evaluates the flake **on the host**, builds it (substituting where the host's substituters have the paths), and runs `switch-to-configuration`. Authentication to Git is by access token or SSH; a public repository needs none. It can verify GPG and SSH commit signatures. State is kept in `/var/lib/comin`.
- **Fit with the decided design**: it deploys a Git commit, not a store path named in a release. Evaluation on the host means fetching flake inputs and evaluating a NixOS configuration on a small VPS; I did not measure the cost. The feature list has an unticked item, "No local evaluation mode with Niks3/Cachix pinning support" (pull request 207), which is the mode that would match the design here and is not yet available.
- **Redeploying an older release**: `design.md` says comin refuses commits pushed-forced to `main` and ensures commits are "not behind the last `main` deployed commit". An older tag therefore cannot be redeployed by moving a branch back; only a new commit on top could (for example a commit with the old tree). I did not test it.
- **Check and rollback**: `services.comin.postDeploymentCommand` runs after each deployment with `COMIN_STATUS` (`init`, `running`, `done`, `failed`) and the commit in its environment. In `deployer.go`, a failure of that command is only logged; nothing rolls the generation back. comin keeps previous generations as profiles (retention policies), but the documentation does not describe an automatic rollback. A rollback on failed check would have to be written by the team inside the post-deployment script (**Judgement**: workable in principle, since the script runs on the host, but it is the team's code, and I did not check which user the script runs as).
- **Status**: v0.14.0 on 2026-07-19, with v0.10.0 to v0.14.0 released between 2026-01-01 and 2026-07-19 (the five most recent releases I listed), last push 2026-12-03, MIT. The README makes no maturity claim.

### Pull: Cachix Deploy

Sources: <https://docs.cachix.org/deploy/>, <https://docs.cachix.org/deploy/running-an-agent/>, <https://docs.cachix.org/deploy/running-an-agent/nixos.html>, <https://docs.cachix.org/deploy/deploying-to-agents/index.html>, <https://docs.cachix.org/deploy/reference.html>

- **Model**: "using a pull model". An agent daemon on the host connects to the Cachix backend over websockets and waits for a deployment. "The agent does no Nix evaluation or building"; it pulls binaries from your binary cache and activates them. The NixOS module is `services.cachix-agent`; the agent token goes in `/etc/cachix-agent.token`. Nothing listens inbound.
- **Triggering**: `cachix deploy activate <spec>` from CI "starts a deployment for the agents listed in your deployment specification". It needs a `CACHIX_ACTIVATE_TOKEN` (generated in the workspace) and, to push the closure, a `CACHIX_AUTH_TOKEN`. Whether `activate` waits for the result, and how to read the status, is **not documented** on the page I read.
- **Check and rollback**: the deploy specification can carry an optional `rollbackScript` per system: "Use it to perform tests, validate the deployment, and, if necessary, trigger a rollback", and "If it returns with a non-zero exit code, the deployment is rolled back." The script is a store path that the host runs after activation, so the GraphQL commit check and the PostgreSQL query can live there, built into the release. What "rolled back" restores (the previous generation, presumably) is not spelled out on that page; a search surfaced the agent's Haskell source on Hackage, which runs the rollback and then raises an error, but I did not read it myself and it may differ from today's behaviour. **Unverified.**
- **Redeploy**: write a specification whose agent entry is the old release's store path and run `cachix deploy activate`. That is a one-line workflow_dispatch.
- **Cache coupling**: the agent "needs a binary cache to download the closure it activates. A Cachix-hosted cache is used automatically. You can also run your own, but the page says some features won't be available." So the cleanest path is Cachix for both cache and deployment.
- **Security consequences**: the host takes orders from a third-party control plane. The agent token and the activate token are the credentials. A holder of the activate token, or Cachix itself, can instruct the host to activate any closure the host can fetch and verify. The signature check still applies: with a managed cache the signing key is held by Cachix, so Cachix is trusted for both what is signed and what is activated; with a self-signed cache the signing key is in CI. The pricing page lists 20 agents on the free plan; whether Cachix Deploy has other free-tier limits is not stated.
- **Status**: hosted service with an open-source CLI (`cachix` repository pushed 2026-12-02). The agent code is open source; the service is not self-hostable except via Enterprise ("Self-hosting and custom deployment" is listed there).

### Pull: a small service written by the team

Sources: <https://nix.dev/manual/nix/latest/command-ref/nix-store/realise>, `nixos-rebuild --help` (as above), <https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api>, <https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api>

- **Shape** (my design, not a documented product): a systemd timer on the host reads a "desired release" pointer, then `nix-store --realise <store path>` (fetches and verifies against `trusted-public-keys`), then `nixos-rebuild switch --store-path <path>` (or setting the system profile and running `switch-to-configuration switch`), runs the check, and on failure switches back to the previous generation with `nixos-rebuild switch --rollback`.
- **Credentials**: none inbound. If the pointer is a public GitHub Release or file, none outbound either. Polling the unauthenticated API is limited to 60 requests per hour per IP (<https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api>), so a one-minute poll sits exactly on the limit; poll every few minutes, or use an authenticated read-only token. Per the best-practices page, 304 responses to conditional requests are free of the primary limit only "when correctly authorized with an `Authorization` header".
- **Where the pointer lives**: options are the latest GitHub Release, a file in the repository or a file in the bucket. A pointer on the bucket would be read without touching GitHub's API at all. It is not signed unless the team signs it, so the integrity of "which release is current" rests on TLS and on whoever can write the pointer. In every design, someone with write access to the pointer can select any earlier signed closure, so old and vulnerable releases stay installable. That is true of the push options too.
- **Redeploy**: `gh workflow run` (or the Actions UI) for a workflow that writes the pointer to `vX.Y.Z`; the host converges within one poll interval. `workflow_dispatch` only runs if the workflow file is on the default branch, and `gh workflow run` can pass inputs (<https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows>).
- **Reporting the result without a credential on the host**: CI can poll the application's own GraphQL "commit" field until it shows the expected commit, or time out and report failure, so the workflow's outcome reflects whether the host ended up on the release. This needs no token on the host. (**Judgement**.)
- **Maturity**: it is the team's own code, running as root, and the rollback path is the critical part. It is also the most flexible: it works with any cache from the list above.

### Other approaches seen and set aside

- `nixos-anywhere` (<https://github.com/nix-community/nixos-anywhere>) installs NixOS over SSH; it is an installer, not a deploy loop. Not researched further.
- A `system.autoUpgrade`-style pull from a flake URL would evaluate on the host like comin. Not researched; **unverified**.

## Where the check and the rollback run (summary)

| Option | Runs the application check | Performs the rollback | Needs the host reachable from CI after the switch |
|---|---|---|---|
| deploy-rs | CI (nothing built in) | deploy-rs on the host, for lost SSH only; the app check needs CI to trigger a second deploy | Yes |
| colmena, nixos-rebuild, ssh | CI | CI over SSH | Yes |
| comin | Team's `postDeploymentCommand` on the host | Team's script on the host | No |
| Cachix Deploy | `rollbackScript` on the host | The agent, on a non-zero exit | No |
| Own pull service | The service on the host | The service on the host | No |

## What I could not verify

- Closure size. I could not build a NixOS system on this machine, so storage per release and the share that changes between releases are unmeasured. That decides whether Cachix's 5 GB fits; measure with `nix path-info -Sh` on the first CI build.
- Whether a student project counts as "open source" for the Cachix free plan, whether that plan needs a public cache, the prices of Starter, Standard and Pro, and any limit on private caches.
- Cachix: whether a push-only token exists; exactly what "rolled back" restores in Cachix Deploy and whether `cachix deploy activate` waits for the result.
- FlakeHub Cache prices; garnix prices and free tier.
- Whether Backblaze B2 and Hetzner offer an anonymous-read URL suitable for a Nix substituter, Hetzner's overage prices, and whether R2 needs a payment method.
- Whether a flat layout of release assets would satisfy Nix's HTTP binary cache; whether `nix-store --import` enforces `require-sigs`.
- Which stable NixOS release first included `nixos-rebuild --store-path`; whether it fetches missing paths from substituters on its own.
- deploy-rs: whether any option lets it take a literal store path from the command line, and any extension point for a custom confirmation probe (I found none in the README or the source I read).
- Attic: whether the maintainers consider it production-ready beyond the README's "early prototype" line.
- I did not run any tool against a real host; resource use of host-side evaluation (comin) on a small VPS is unmeasured.
- Which storage the team already uses (cloud credits, an existing S3 account, a server that stays up): not stated in the ticket.
- Database migrations: switching the NixOS generation back does not undo a schema change. Whether releases need backward-compatible migrations is outside this question.

## Recommendation (**Judgement**, not documented fact)

**Where: an S3-compatible bucket with a public HTTPS read URL, signed by CI with a team-owned Ed25519 key.** The host trusts one URL and one public key and has no credential for it. Retention is "forever" by default, which is the requirement that matters most to "a closure from months ago", and cost is within free tiers at first. I would choose R2, B2 or Hetzner on price, account and DNS convenience (R2 needs a domain in a Cloudflare zone for production reads). Cachix is the alternative if the team prefers a hosted cache (see option 2 below).

**How: pull.** The host has no inbound SSH key and no credentials in CI that open a session on it, the post-deployment check and the rollback run on the host itself, and a redeploy is a pointer change that `gh workflow run` can make.

Two ways to get there, in order of preference:

1. **Own small pull service** on the host, as sketched above, using `nixos-rebuild switch --store-path` and `--rollback`, the check written once and run on the host, and CI reporting the outcome by polling the GraphQL commit field. It keeps the trust surface to the public key and GitHub, and works with the bucket. The price is code the team must write and test: the rollback path is root-run code that has to work on the day the release is bad.
2. **Cachix cache plus Cachix Deploy**, if the team would rather not write that service. It provides the agent, the host-side `rollbackScript` and a one-line redeploy. The price is a third-party control plane that can instruct the host, a managed signing key (unless self-signed), a 5 GB limit that only pins protect, and unverified free-tier terms for this use.

**Alternatives weighed and rejected**:

- **deploy-rs, colmena, `nixos-rebuild --target-host`, plain ssh (push)**: need sshd reachable from GitHub-hosted runners, whose address ranges GitHub advises not to allowlist, and a CI-held key that opens a root-capable session. deploy-rs's magic rollback confirms SSH reachability, not the application, so the GraphQL and PostgreSQL check would have to run in CI, and the rollback would then depend on CI still reaching the host. deploy-rs also copies from CI whatever the host cannot substitute, which blurs the rejected direct-copy design. Reasonable only if the team accepts that exposure; deploy-rs is the most maintained of these (1.0.0 in October), but a rollback fix is still unreleased.
- **comin**: pull, but it deploys a Git commit evaluated on the host rather than a store path from a release, cannot move back to an older tag by branch (it refuses commits behind the last deployed `main`), and a failing post-deployment command does not roll back. Its "no local evaluation" mode is not available yet.
- **Attic, Harmonia, nix-serve**: another server to run and keep alive beyond the host; Attic is labelled an early prototype; Harmonia and nix-serve do not store anything beyond their machine's store.
- **GitHub Releases, GHCR, Actions cache as the cache**: Releases do not offer the directory-style layout a Nix cache needs (and cap a release at 1000 assets), GHCR needs a third-party proxy whose author warns of terms-of-service risk, the Actions cache drops entries after 7 days. GitHub stays the place for the release record and the workflows.
- **FlakeHub Cache, garnix**: paid or build-coupled, and FlakeHub changes the host's trust model.

**Security consequences of the recommendation**:

- The signing key is the crown jewel: anyone who can read it or change the workflow that uses it can make the host run arbitrary code as root. Keep it in a GitHub Environment secret limited to release tags and with required reviewers. Environments are available on the Free plan for public repositories only, and Area is public (<https://docs.github.com/en/actions/managing-workflow-runs-and-deployments/managing-deployments/managing-environments-for-deployment>). Secrets are not passed to workflows triggered from forks (<https://docs.github.com/en/actions/security-for-github-actions/security-guides/using-secrets-in-github-actions>).
- The bucket write credential is separate from the signing key and is scoped to one bucket. A stolen write credential alone cannot get code onto the host, because paths still need the signature; it can delete or corrupt objects (availability, not integrity).
- A public cache publishes every closure. Nothing secret may be built into a closure (keep secrets in files outside the store). This is a general Nix property I did not verify against a primary page here.
- Pointer integrity: whoever can write the "desired release" pointer can select any earlier signed release, including a vulnerable one. Restrict write access with the same Environment, and keep the pointer history in Git.
- Pull removes the inbound attack surface of SSH from the host; the new surface is the host's outbound read of the pointer and the cache, both over TLS and both verified by signature for the code path.
- Rollback target: the automatic rollback needs the previous generation to still be on the host, so do not let garbage collection on the host remove it before the post-deployment check passes. (This follows from how the rollback works; I did not find it stated in one place.)

**Questions for the team** (I cannot answer these from the sources):

1. Which storage or hosting accounts does the team already have (an S3 account, credits, a server that stays up)?
2. Is a third party able to order deployments (Cachix Deploy) acceptable, or must only GitHub and the team's own cache be trusted?
3. What is the size of one release closure (first CI build will tell)?
