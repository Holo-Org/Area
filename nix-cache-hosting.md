# Which provider holds the release bucket and the CI binary cache?

Answers Holo-Org/Area issue #76. Researched on 2026-12-07 from the providers' own pricing and documentation pages, GitHub's documentation, the Nix and nixpkgs manuals, and a few commands run against `cache.nixos.org` and `dl.google.com` (shown where used). "Not documented" means the page I read says nothing on the point; it does not mean the answer is "no". Anything I could not establish is marked **not verified** and collected at the end. Nothing was signed up for.

Sections marked **Judgement** are my opinion, not a documented fact.

## Scope

Already decided, so not reopened:

- #41: release closures go to an S3-compatible bucket with public HTTPS reads, signed by a team key; the host holds no credential for the bucket. Releases (T68) come after the MVP (Mon 14 Dec 2026).
- #26: CI builds are Nix derivations that "come from the CI cache when nothing they read changed"; the CI cache is a prefix next to the release bucket, signed by a CI-only key, written only by runs on `main`, read by pull requests and members. CI (T20) is needed on Wed 9 Dec 2026.
- `Holo-Org/Area` is public; the `Holo-Org` organisation is on the `free` plan (read with `gh`).

The questions: can the team pay nothing and keep a payment card off file (1); if not, what the GitHub Student Developer Pack offers (2); can the decision move after the MVP (3).

## Summary

| | Free allowance | Card needed to activate | Past the allowance | Usable as a Nix cache with our own key |
|---|---|---|---|---|
| Cloudflare R2 | 10 GB-month, 1 M Class A, 10 M Class B, free egress | Needs an "R2 subscription" through a "checkout flow"; card **not documented** | Billed ($0.015/GB-month); no hard stop documented | Yes, S3 API for writes; production public reads need a custom domain |
| Backblaze B2 | First 10 GB; egress free up to 3x stored; Class A/B/C calls free | Not for an account; **yes in effect for a public bucket** (see below) | Billed ($6.95/TB-month, $0.01/GB egress); optional daily spend caps | Yes, S3-compatible |
| Hetzner Object Storage | None | Not documented | Not applicable: EUR 6.49/month from creation | Yes, S3-compatible, public-read buckets |
| Cachix free plan | 5 GB, "for open source projects", unlimited bandwidth | Not documented | Least-recently-used paths deleted; uploads not rejected | Yes (self-signed cache possible), but #26 and #41 already rejected it |
| garnix | Was 1,500 CI minutes/month and a cache | n/a | Service shut down 15 July 2026, data deleted | No |
| FlakeHub Cache | None | n/a | "Available only on paid plans" | No: JWT login, no public key cache |
| GitHub Actions cache | 10 GB per repository, free | No | Idle 7 days: removed; over 10 GB: oldest removed; raising the limit needs a payment method | Not a substituter; reachable only from CI, through an action |
| GHCR | "Currently free" | No | Not applicable | Not by Nix itself; needs a translating proxy and may breach GitHub's terms |
| Self-hosted Attic or Harmonia on a free VM | Oracle Always Free; Azure for Students | Oracle: yes. Azure for Students: no | Oracle: idle VMs reclaimed. Azure: VM free for 12 months | Yes, at the cost of running a server |

## Question 1: can the team pay nothing and avoid a card?

**Short answer.** For the CI cache, yes, with no team bucket at all: `cache.nixos.org` plus the GitHub Actions cache. For the release bucket, I found no S3-compatible provider that is documented as both free and card-free. That bucket is not needed before T68.

### What cache.nixos.org already covers, and what it does not

Sources: <https://nixos.org/manual/nixpkgs/unstable/#sec-allow-unfree>, <https://raw.githubusercontent.com/NixOS/nixpkgs/master/doc/languages-frameworks/android.section.md>, and a check I ran.

- The nixpkgs manual: "Unfree software is not tested or built in Nixpkgs continuous integration, and therefore not cached." Hydra's binaries are served from `cache.nixos.org`.
- I evaluated `nixpkgs-unstable` (revision `9166c1c574e359658c018c4a8a852ded7e553a18`) for `x86_64-linux` with `allowUnfree` and `android_sdk.accept_license`. `androidenv.androidPkgs.platform-tools` reports `meta.license.shortName = "unfree"`; without the flag, evaluation refuses it.
- I then asked `https://cache.nixos.org/<hash>.narinfo` for the store paths. Result:

| Path | cache.nixos.org |
|---|---|
| `android-sdk-platform-tools-37.0.3` | 404 |
| `android-sdk-build-tools-35.0.0` | 404 |
| `android-sdk-platforms-35` | 404 |
| the composed `androidsdk` | 404 |
| `openjdk-17.0.21.1+2`, `gradle-8.14.8`, `nodejs-24.22.3`, `go-1.27.4`, `glibc-2.44-57` | 200 (JDK: 337 MB compressed) |
| source zip `build-tools_r35_linux.zip`, `platform-35_r02.zip` | 200 |
| source zip `platform-tools_r37.0.3-linux.zip` | 404 |

- So the toolchains are substituted, and the Android SDK outputs are not. Why two of the three source zips are present, I did not establish; I would not rely on them. The sources come from `dl.google.com`.
- Size of what a cold build downloads for the prototype's SDK configuration (platform 36, build-tools 35.0.0, no emulator, NDK, CMake or system images, from the evaluated derivation closure): `commandlinetools-linux-16111833_latest.zip` 181 MB, `sdk-tools-linux-4333796.zip` 155 MB, `platform-36_r02.zip` 66 MB, `build-tools_r35_linux.zip` 62 MB, `platform-tools_r37.0.3-linux.zip` 9.6 MB, from `HEAD` requests to `https://dl.google.com/android/repository/`: about 0.47 GB compressed. The unpacked size is **not measured**. The ticket's "several GB" does not hold for this configuration; it would for system images or the emulator.
- The team's own measurement in #16 agrees: on a cold runner, 701 store paths came from `cache.nixos.org` and 198 were fetched or built there; Gradle dependencies are 575 files, 223 MB.
- **Implication.** A team cache would hold only our own outputs: the SDK (unfree, so no one else caches it), the Gradle and npm fixed-output fetches, the Go, web and APK builds, and the test derivations. I expect the total in the low gigabytes; **not measured**.

### Cloudflare R2

Sources: <https://developers.cloudflare.com/r2/pricing/>, <https://developers.cloudflare.com/r2/get-started/>, <https://developers.cloudflare.com/r2/buckets/public-buckets/>, <https://developers.cloudflare.com/r2/llms-full.txt>

- Free each month, Standard storage only: 10 GB-month, 1 million Class A operations, 10 million Class B operations. Egress is free. Beyond it: $0.015/GB-month, $4.50 per million Class A, $0.36 per million Class B. `PutObject` and `ListObjects` are Class A; `GetObject` and `HeadObject` are Class B; `DeleteObject` is free.
- Activation: "You need a Cloudflare account with an R2 subscription", obtained by completing "the checkout flow". "R2 is free to get started with included free monthly usage. You are billed for your usage on a monthly basis." Whether the checkout asks for a card: **not documented** on the pages I read. A Cloudflare product page says nothing on it either.
- Past the free tier: usage is billed. I found no documented hard stop and no spending cap.
- Public reads: `r2.dev` URLs are "not intended for production usage" and are throttled (hundreds of requests per second); production needs a custom domain whose DNS zone is in the same Cloudflare account.
- Nix: S3-compatible API for writes, with tokens scoped to a bucket.

### Backblaze B2

Sources: <https://www.backblaze.com/cloud-storage/pricing>, <https://www.backblaze.com/sign-up/cloud-storage-v2>, <https://www.backblaze.com/blog/free-isnt-always-free-a-guide-to-free-cloud-tiers/>, <https://www.backblaze.com/docs/cloud-storage-create-and-manage-buckets>, <https://www.backblaze.com/docs/cloud-storage-developer-quick-start-guide>, <https://www.backblaze.com/docs/cloud-storage-data-caps-and-alerts>

- "First 10GB storage is always free." Egress is free up to 3x the average monthly storage, then $0.01/GB. Class A, B and C API calls are free for pay-as-you-go; Class D calls cost $0.004 per 10,000, the first 2,500 per day free. Storage beyond 10 GB: $6.95/TB-month.
- Account: the sign-up page says "No credit card required"; the blog says "you don't need to give us a credit card to create an account".
- **Public bucket: a card in effect.** The bucket guide says that for a first public bucket you must "Verify your email address" and "Have a payment history on file, or use the credit card form to pay a small fee that is credited to your account balance." The host in #41 reads anonymously, so it needs a public bucket.
- Caps: daily dollar limits per category (storage, download bandwidth, Class B and C), alerts at 75% and 100%; "Without data caps, account usage is unlimited". What happens when a cap is hit: **not documented** on the pages I read.
- Nix: S3-compatible, application keys limited to one bucket.

### Hetzner Object Storage

Sources: <https://www.hetzner.com/storage/object-storage/>, <https://docs.hetzner.com/storage/object-storage/faq/buckets-objects/>, <https://docs.hetzner.com/storage/object-storage/getting-started/creating-a-bucket/>

- EUR 6.49/month excluding VAT, including 1 TB of storage and 1 TB of egress, billed per hour for each hour with at least one bucket, "even if it's empty". No free tier or trial is mentioned.
- Public visibility: "you don't even need to provide access keys and secret keys for read access"; listing stays denied. Writes need keys.
- **Judgement.** It meets the technical need and cannot meet "pay nothing". About EUR 1.62/month per student.

### Cachix

Sources: <https://www.cachix.org/pricing>, <https://docs.cachix.org/garbage-collection.html>

- Free plan: 5 GB "for open source projects", unlimited bandwidth, 20 Cachix Deploy agents. How eligibility is checked, and whether a card is asked: not documented. Paid plans show no price on the page.
- At the limit: "Uploads and downloads continue as normal, even if you're over the limit"; the least recently used paths are deleted. A pin protects a path and its runtime closure; build-only dependencies are not protected.
- Already rejected by #26 and #41.

### garnix

Sources: <https://garnix.io/blog/shutting-down/>, <https://garnix.io/pricing/>

- "the hosted garnix service will shut down on July 15th 2026" and "all user data" is deleted, "This includes build artifacts". Today is after that date. Not an option. I did not check whether the service actually stopped.

### FlakeHub Cache

Sources: <https://docs.determinate.systems/flakehub/cache/>, <https://determinate.systems/blog/magic-nix-cache-free-tier-eol/>

- "FlakeHub Cache is available only on paid plans." Authentication is by JSON Web Tokens; users outside CI run `determinate-nixd login`. A Determinate release note says it "requires authentication and offers no public, authentication-free caching".
- A January 2025 post offers open-source maintainers a free account by email to `support@flakehub.com`. Whether that still stands: **not verified**. Current prices: **not verified** (the pricing pages did not render for my fetcher).
- Not a fit for a host that trusts one URL and one public key.

### GitHub Actions cache, through a Nix action

Sources: <https://docs.github.com/en/actions/reference/workflows-and-actions/dependency-caching>, <https://docs.github.com/en/billing/concepts/product-billing/github-actions>, <https://docs.github.com/en/actions/reference/limits>, <https://github.com/nix-community/cache-nix-action>, <https://github.com/DeterminateSystems/magic-nix-cache>

- Limits: 10 GB per repository on all plans; entries "not accessed in over 7 days" are removed; when the repository is full, the oldest by last access go first. Raising the limit "is only available to users with a payment method on file who opt in"; beyond 10 GB the billing page prices it at $0.07 per GB-month. So with no payment method and no opt-in, the cost stays at nothing and the limit stays at 10 GB.
- Scope: a run can restore caches from its own branch and from the default branch; a pull request run writes caches scoped to its merge ref, which `main` cannot read. This is close to #26's "written by `main`, read by pull requests", except that pull requests can also write their own.
- Rates: 200 uploads and 1,500 downloads per minute per repository.
- Two actions:
  - `DeterminateSystems/magic-nix-cache-action` (v15, 2026-09-09; the binary repository's last commit 2026-11-30) runs a local proxy and uploads each built path to the Actions cache. Its README: "Totally free", "No secrets: Forks and pull requests benefit from the cache, too", and "doesn't offer a publicly available cache. This means the cache is only usable in CI." The January 2025 end-of-life post said the old backing API would stop on 1 February 2025; release v0.1.5 (2025-06-11) added "Support for GitHub Actions Cache v2", so it works again. Nothing in the README says it needs FlakeHub.
  - `nix-community/cache-nix-action` (v7.0.2, 2026-01-30; last push 2026-12-07) saves and restores `/nix` as one Actions cache entry, with a `gc-max-store-size` input. It warns that garbage collection "by default evicts flake inputs". The README states GitHub's 10 GB limit and 7-day idle removal.
- **What it does not give.** No signing: nothing here is a substituter that a host or a member can read. #26's "members only read it" does not hold; a member builds locally and takes what `cache.nixos.org` has.
- The runner's disk: 14 GB SSD on standard Linux runners (docs table). #16 measured that a runner leaves about 12 GB free next to the SDK.

### GitHub Packages and GHCR as a Nix cache

Sources: <https://docs.github.com/en/billing/concepts/product-billing/github-packages>, <https://docs.github.com/en/site-policy/github-terms/github-terms-for-additional-products-and-features>, <https://github.com/linyinfeng/oranc>

- Free plan Packages: 500 MB storage, 1 GB transfer a month. "Container image storage and bandwidth for the Container registry is currently free."
- The Nix manual's store types are local, SSH, HTTP binary cache and S3 binary cache (<https://nix.dev/manual/nix/latest/store/types/>); none reads an OCI registry. `oranc` bridges it, but its README says "Pushing to ghcr.io may violate the terms of service of GitHub", that its schema "is still unstable", and that reads go through a server. GitHub's terms limit Packages bandwidth by the Acceptable Use Policies.
- Not a fit.

### Self-hosting on a free VM

Sources: <https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier.htm>, <https://docs.oracle.com/en-us/iaas/Content/FreeTier/freetier_topic-Always_Free_Resources.htm>, <https://azure.microsoft.com/en-us/free/students>, <https://docs.attic.rs/>

- Oracle Cloud: "most users need a mobile phone number and a credit card to create an account. Your credit card will not be charged unless you upgrade your account." Always Free: Arm A1 with 2 OCPUs and 12 GB, 200 GB of block volume, 10 TB of outbound transfer a month; idle instances (7-day 95th percentile CPU and network below 20%) are reclaimed. Needs a card: fails the question.
- Azure for Students: see question 2. No card, but 12 months.
- Attic's own page: "still an early prototype". Harmonia and nix-serve serve a machine's own store, so they would need an always-on machine that outlives CI and the host.
- **Judgement.** A server to patch and secure, for a gain over a bucket that does not matter at this size. A last resort.

## Question 2: the GitHub Student Developer Pack

Source: <https://education.github.com/pack> (read on 2026-12-07; DigitalOcean, Cloudflare, Backblaze, Hetzner, AWS and Google Cloud do not appear on it).

| Offer | Terms on the page | Use here |
|---|---|---|
| Microsoft Azure | "25+ cloud services plus $100 in Azure credit", "no credit card required", ages 18+ | A VM |
| Microsoft Visual Studio Dev Essentials | "1 free year of Azure services with $200 credit for the 1st month" | A VM, briefly |
| Heroku | "$13 USD per month for 24 months" | None that I know of; I did not read Heroku's terms (**not verified**) |
| MongoDB | $50 in Atlas credits | None |
| Microsoft 365 | 1 TB of cloud storage | None (not an S3 or HTTP cache) |

Azure for Students (<https://azure.microsoft.com/en-us/free/students>): "$100 credit to use on Azure services within 12 months"; no credit card; full-time university students only, one account per person, signup with a school email, renewable each year while enrolled. 750 hours each of B1s, B2pts v2 and B2ats v2 burstable VMs for 12 months. When the credit is used up: Microsoft emails you to decide on pay-as-you-go; "If you don't, your subscription and products are disabled." Blob storage: not listed. Azure Blob is not an S3 store, and Nix's manual lists no Azure store type.

- **Judgement.** The pack gives no object storage and no S3-compatible service. It gives one card-free VM per student for a year, which could run Attic or Harmonia with local storage. That moves the problem from a bucket to a server with a 12-month life, tied to one student's account. I would not choose it.
- Whether Epitech students are accepted by GitHub Education or Azure for Students: **not verified**.

## Question 3: can the decision move after the MVP?

**Yes, and the MVP does not need a team cache.**

- Public repositories: "Standard GitHub-hosted runners in public repositories" are free and "don't reduce the included compute usage" (<https://docs.github.com/en/billing/concepts/product-billing/github-actions>). "Larger runners are billed for public repositories." On the Free plan, 20 concurrent jobs on standard runners (<https://docs.github.com/en/actions/reference/limits>); a job runs for up to 6 hours. Hardware for `ubuntu-latest` in a public repository: 4 vCPU, 16 GB RAM, 14 GB SSD; in a private one, 2 vCPU, 8 GB (<https://docs.github.com/en/actions/reference/runners/github-hosted-runners>).
- Cost of no team cache, from #16: the prototype APK build on an empty store took 468 s, 343 s and 467 s on a 2-vCPU, 7 GB runner (the private `Holo-Org/playground`; I confirmed with `gh` that it is private and `Area` is public). `Area` gets the 4-vCPU runner, so I expect no worse, but this is **not measured**. The prototype is a one-page app; the real server, web and test derivations add time I cannot estimate.
- With the Actions cache in front, a warm run saves the Gradle and npm fetches and the SDK download; how much is **not measured**. Idle for 7 days it empties and the run is cold again; that costs minutes, not money.
- **Extra work to add the team cache later** (estimate, not measured, nothing run):
  1. Generate the CI-only key (`nix-store --generate-binary-cache-key`) and keep the secret half in a GitHub Environment limited to `main`.
  2. Open the bucket, create a bucket-scoped write key, store it in the same Environment.
  3. Add a `main`-only step that copies the built outputs with `nix copy --to 's3://…?endpoint=…'` and signs them; I did not run that command.
  4. Add the bucket's URL and the public key to the CI's Nix configuration and to the README for members.
  5. Remove the Actions cache step.
  I put it at half a day to a day for someone who has not done it. It depends on: the provider chosen; whether reads need a custom domain (R2); whether the release bucket exists yet, since T68 needs steps 1, 2 and 4 anyway, so the CI cache then costs only step 3 and a prefix; and which outputs get pushed (all checks, or only the server, web and APK builds).
- **What is lost in the meantime**: members do not read a CI cache (the Actions cache is not usable outside CI), and nothing is signed. Neither blocks the MVP.

## Recommendation (judgement)

1. **CI cache now: the GitHub Actions cache through `magic-nix-cache-action`.** Free, no account, no secret, no card, and it fits before Wed 9 Dec. Runner-up: `nix-community/cache-nix-action`, which saves the whole store and is less selective.
2. **Release bucket, after the MVP: Backblaze B2.** Documented 10 GB free, free API calls, daily spend caps, S3-compatible with bucket-scoped keys, and public buckets need no custom domain. It costs a card (or the small credited fee) for the first public bucket, and past 10 GB about $0.007 per GB-month. Runner-up: Cloudflare R2, with free egress, but a custom domain for production reads, no documented spend cap and an undocumented card requirement.
3. Whichever provider, the team owner decides whose card it is. Hetzner is the only one that is certain to cost money.

## What I could not verify

- Whether R2's checkout requires a payment card; whether Cachix's free plan does.
- What happens when a B2 cap is reached.
- Current FlakeHub Cache prices and whether its open-source free account is still offered.
- Whether Epitech students qualify for the Student Developer Pack or Azure for Students.
- The unpacked size of the Android SDK, the size of our own outputs, and the CI time on a public 4-vCPU runner.
- Whether fork pull requests can read the Actions cache; the real build time with a warm Actions cache.
- Whether `nix copy` to R2 or B2 works with the exact settings above (nothing run).
- Why `cache.nixos.org` holds two of the three source zips.
