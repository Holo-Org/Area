# Decisions

Every decision the project rests on, one line each, with a link to where its answer is written.

- Decisions in the subject's categories (stack, methods, tools), and every divergence from the subject,
  also get a **case**: the written argument against their alternatives. Its ticket is named after each
  line. The format is fixed in
  [Which decisions need a written defence, and what does a defence contain?](https://github.com/Holo-Org/Area/issues/32).
- Smaller decisions get no case, but their answer is written somewhere, and linked here.
- A decision with no written answer gets a grilling ticket on
  [Map: every decision defended against its alternatives](https://github.com/Holo-Org/Area/issues/31),
  and its line here once the ticket is resolved.
- Decisions still open are not listed. They are tickets of
  [Map: decisions the MVP depends on](https://github.com/Holo-Org/Area/issues/6).

The Plan documents, the decision records and the glossary are on `main`. The research notes and prototypes
are on their own `research/` and `prototype/` branches, which never merge and hold their files at their
root, and the groundwork of the Bootstrap is on `extras/Bootstrap`. Links to them point at those branches.

## Stack and architecture

- **The client/server contract is a committed GraphQL schema, not OpenAPI**, with GraphiQL and a
  mismatch test; callbacks, webhooks and health stay plain HTTP routes, listed in `docs/http-routes.md`.
  [ADR-0001](https://github.com/Holo-Org/Area/blob/main/docs/adr/0001-graphql-instead-of-openapi.md).
  Case: [Do we keep GraphQL instead of OpenAPI as the client/server contract?](https://github.com/Holo-Org/Area/issues/51)
- **The server is Go with gqlgen.**
  [Which backend framework do we build the server with?](https://github.com/Holo-Org/Area/issues/7);
  [`selection-backend.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/selection-backend.md).
  Case: [Do we keep Go with gqlgen for the server?](https://github.com/Holo-Org/Area/issues/53)
- **The server is backend-only, and the hooks run in a separate worker process.**
  [`selection-backend.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/selection-backend.md),
  [ADR-0002](https://github.com/Holo-Org/Area/blob/main/docs/adr/0002-nix-instead-of-docker-compose.md).
  Case: [Do we keep one codebase, run as an API process and a hook-worker process?](https://github.com/Holo-Org/Area/issues/57)
- **The database is PostgreSQL 18.**
  [Do we keep PostgreSQL as the database?](https://github.com/Holo-Org/Area/issues/9), on the evidence of
  [Does PostgreSQL hold when the hooks prototype's store runs on it?](https://github.com/Holo-Org/Area/issues/8);
  [`selection-persistence.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/selection-persistence.md).
  Case: [Do we keep PostgreSQL 18 as the database?](https://github.com/Holo-Org/Area/issues/54)
- **The database listens on a Unix socket with `peer` authentication on NixOS; an owner role migrates, one
  application role reads and writes.**
  [Do we keep PostgreSQL as the database?](https://github.com/Holo-Org/Area/issues/9)
- **Backups are our own systemd timer running `pg_dump -Fc`, keeping the last N.**
  [Do we keep PostgreSQL as the database?](https://github.com/Holo-Org/Area/issues/9)
- **One hook worker instance at the MVP.**
  [Do we keep PostgreSQL as the database?](https://github.com/Holo-Org/Area/issues/9)
- **The data-access layer is sqlc on pgx 5.13 or later, with goose migrations and per-request
  dataloaders.**
  [Which data-access layer do we use: an ORM or a query builder?](https://github.com/Holo-Org/Area/issues/10)
- **The web client is Vue 3, in TypeScript.**
  [`selection-frontend.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/selection-frontend.md),
  and for TypeScript, the mobile record below.
  Case: [Do we keep Vue for the web client?](https://github.com/Holo-Org/Area/issues/52)
- **The web client starts with Vue Router and `vue-i18n`.** Task T09 in
  [`task-breakdown.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/task-breakdown.md).
- **The Android client is the Vue webapp, packaged with Capacitor.**
  [Which technology should the mobile client use?](https://github.com/Holo-Org/Area/issues/4);
  [`Decision-mobile.md`](https://github.com/Holo-Org/Area/blob/extras/Bootstrap/decision/Decision-mobile.md).
  Case: [Do we keep the Vue webapp, packaged with Capacitor, as the Android client?](https://github.com/Holo-Org/Area/issues/55)
- **The Android app stays on Capacitor 8.**
  [Which Keystore-backed plugin stores the mobile session token?](https://github.com/Holo-Org/Area/issues/18)
- **The APK calls the server through `CapacitorHttp` behind one `apiFetch` adapter; the web client is
  served from the server's origin, with no CORS, and no GraphQL subscriptions at the MVP.**
  [How does the Android app talk to the server: CapacitorHttp or fetch with CORS?](https://github.com/Holo-Org/Area/issues/17)
- **An nginx edge serves the built web client and forwards the server's routes, so both share one
  origin. It sends the client's CSP, report-only at first, and the server logs the reports.**
  [Web client package, served from the server's origin](https://github.com/Holo-Org/Area/issues/148)
- **Nix builds, runs and deploys everything, with Docker Compose as a secondary path.**
  [ADR-0002](https://github.com/Holo-Org/Area/blob/main/docs/adr/0002-nix-instead-of-docker-compose.md).
  Case: [Do we keep Nix instead of Docker Compose to build, run and deploy?](https://github.com/Holo-Org/Area/issues/56)
- **The APK builds inside the Nix sandbox, with Gradle dependencies from `gradle.fetchDeps` and npm
  dependencies from `package-lock.json`, and is signed outside the build.**
  [Does the Android APK build through Nix from a clean checkout?](https://github.com/Holo-Org/Area/issues/16)
- **The product's version is written once, in `nix/version.nix`; the server, the web client and the
  APK take it from there, and the APK's `versionCode` is derived from it.**
  [Android APK built by Nix](https://github.com/Holo-Org/Area/issues/128)
- **One repository holds the server, the clients and the infrastructure.**
  Case: [Do we keep one repository for the server, the clients and the infrastructure?](https://github.com/Holo-Org/Area/issues/58)
- **The stack's novelty is budgeted as a whole.**
  Case: [Can the team afford GraphQL, Nix, Capacitor and jj-vet at once?](https://github.com/Holo-Org/Area/issues/69)
- **Every stack case argues its alternatives against shared criteria, security included, and scores
  nothing**, replacing the Bootstrap's `CRITERIA.md`.
  [Which criteria does every stack case score its candidates against?](https://github.com/Holo-Org/Area/issues/50);
  [`criteria.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/criteria.md).

## Product

- **Three personas, one use case each**, hypotheses from public automation catalogues.
  [Who uses the product, and which real use cases do they bring?](https://github.com/Holo-Org/Area/issues/22);
  [`personas.md`](persona/personas.md), [`use-cases.md`](persona/use-cases/use-cases.md).
- **Both clients speak English and French** on the whole main flow.
  [Which two languages do both clients support?](https://github.com/Holo-Org/Area/issues/21)
- **The additional features total 15 points, with a lead for each.**
  [`features.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/features.md).
  Its revision at the MVP is open.
- **Hooks detect events with a persisted cursor per hook and an occurrence key, a webhook only triggers a
  poll, and the MVP polls only.**
  [Do we adopt the hooks prototype's hybrid detection model?](https://github.com/Holo-Org/Area/issues/13)
- **The workflow engine is our own, and the `runs` table is its queue.**
  [ADR-0003](https://github.com/Holo-Org/Area/blob/main/docs/adr/0003-workflow-engine-of-our-own.md).
- **A missing value stops the run unless the reference is optional, and a branch may be empty.**
  [What happens to a run when a key-path value is missing, and is an empty branch valid?](https://github.com/Holo-Org/Area/issues/14)
- **The MVP workflow uses services that grant OAuth 2.0 apps without a long review.**
  [Which services give students OAuth2 apps without long review delays?](https://github.com/Holo-Org/Area/issues/11);
  [`oauth-services.md`](https://github.com/Holo-Org/Area/blob/research/oauth-services/oauth-services.md).
- **AREA posts to Discord through one AREA-owned bot making REST calls, and mentions the Owner by user
  id.**
  [How does AREA post to Discord and mention the workflow's Owner?](https://github.com/Holo-Org/Area/issues/38);
  [`discord-posting.md`](https://github.com/Holo-Org/Area/blob/research/discord-posting/discord-posting.md).
- **The project's terms** (Owner, Connection, Hook, Occurrence, Run and the rest).
  [`CONTEXT.md`](https://github.com/Holo-Org/Area/blob/main/CONTEXT.md).

## Accounts and security

- **A new local account confirms its address with a 6-digit code sent by SMTP; Mailpit serves locally.**
  [How does a user confirm a new local account?](https://github.com/Holo-Org/Area/issues/27)
- **Sign-in through Google, GitLab.com and Microsoft; the server is the only OIDC client, and an identity
  never links by matching e-mail.**
  [Which OIDC providers do we accept, and how does an external identity link to a local user?](https://github.com/Holo-Org/Area/issues/28)
- **The Android app gets the OIDC code back through a fixed HTTPS relay page.**
  [How does the OIDC sign-in return to the Android app when the user configures the server address?](https://github.com/Holo-Org/Area/issues/35)
- **The relay is the organisation's GitHub Pages site, and the MVP signs in with local accounts only.**
  [Where is the OIDC relay page hosted for the MVP, and who keeps it up?](https://github.com/Holo-Org/Area/issues/44)
- **Delegated tokens: one Connection per provider, encrypted with AES-GCM in the server, refreshed just
  before use, and the workflows suspended when a grant dies.**
  [How are delegated credentials stored, refreshed and revoked?](https://github.com/Holo-Org/Area/issues/29)
- **The web client keeps an opaque session token in `sessionStorage`; a web session lasts 30 minutes idle
  and 2 hours at most.**
  [Where does the web client keep its session token?](https://github.com/Holo-Org/Area/issues/39)
- **The Android app keeps its token in Keystore-backed storage through `@capgo/capacitor-native-biometric`;
  a session lasts 30 days idle and 90 days at most.**
  [How long does a session last in the Android app?](https://github.com/Holo-Org/Area/issues/46),
  [Which Keystore-backed plugin stores the mobile session token?](https://github.com/Holo-Org/Area/issues/18);
  [`mobile-token-storage.md`](https://github.com/Holo-Org/Area/blob/research/mobile-token-storage/mobile-token-storage.md).
- **Local passwords are hashed with Argon2id at OWASP's minimum; sign-in is throttled per account and per
  IP, and a fresh e-mail code unlocks an account after 100 consecutive failures.**
  [How are local account passwords hashed, and how is sign-in limited?](https://github.com/Holo-Org/Area/issues/74);
  [`password-hashing.md`](https://github.com/Holo-Org/Area/blob/research/password-hashing/password-hashing.md).

## Release and deployment

- **SYS-RELEASE, Nix variant: images per merge to GHCR, releases on a version tag, deployment of Nix
  closures.**
  [What does the SYS-RELEASE Nix variant keep, and where does it diverge?](https://github.com/Holo-Org/Area/issues/19);
  [`features.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/features.md).
- **SYS-K8S, Nix variant: NixOS services instead of Kubernetes, with three adapted criteria.**
  [`features.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/features.md).
  Case: [Do we keep Nix instead of Docker Compose to build, run and deploy?](https://github.com/Holo-Org/Area/issues/56)
- **Release closures are signed by CI into an S3-compatible bucket, and the host pulls them.**
  [Where are release closures published, and does the host fetch them by push or pull?](https://github.com/Holo-Org/Area/issues/41);
  [`release-closures.md`](https://github.com/Holo-Org/Area/blob/research/release-closures/release-closures.md).
- **A failed post-deployment check switches the host back to the store path it recorded before
  switching.**
  [Does a failed post-deployment check bring back the previous NixOS generation without human action?](https://github.com/Holo-Org/Area/issues/42)
- **At the MVP, "reproducibly deployable" means `nix run .#vm` boots the whole NixOS system from a clean
  checkout.**
  [What does "reproducibly deployable" mean at the MVP, before the server exists?](https://github.com/Holo-Org/Area/issues/43)
- **Versions are semantic, bumped by the `release:` labels of merged pull requests.** The organisation's
  [`docs/labels.md`](https://github.com/Holo-Org/.github/blob/main/docs/labels.md).
  Case: [Do we keep semantic versioning, bumped by the release labels of merged pull requests?](https://github.com/Holo-Org/Area/issues/66)

## Tests and checks

- **What the tests cover, the three test levels, the contract proofs, the linters and the required
  checks.**
  [What does the test strategy cover, and which checks gate a contribution?](https://github.com/Holo-Org/Area/issues/26)
- **jj-vet declares the checks and runs them before a push and in CI.**
  [What does the test strategy cover, and which checks gate a contribution?](https://github.com/Holo-Org/Area/issues/26).
  Case: [Do we keep jj-vet to run the checks locally and in CI?](https://github.com/Holo-Org/Area/issues/67)
- **Until the release bucket exists, CI caches its outputs in the GitHub Actions cache, at no cost.**
  [Which provider holds the release bucket and the CI binary cache?](https://github.com/Holo-Org/Area/issues/76);
  [`nix-cache-hosting.md`](https://github.com/Holo-Org/Area/blob/research/nix-cache-hosting/nix-cache-hosting.md).
- **Dependabot alerts are on, and its security-update pull requests are off.**
  [Do we keep Dependabot security updates on this repository?](https://github.com/Holo-Org/Area/issues/71)

## Method and tools

- **Kanban with work-in-progress limits, and a weekly rhythm from Monday to Wednesday.**
  [`method-and-tools.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/method-and-tools.md).
  Case: [Do we keep Kanban with work-in-progress limits and the weekly rhythm?](https://github.com/Holo-Org/Area/issues/60)
- **Open decisions are made through wayfinder maps.**
  [`method-and-tools.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/method-and-tools.md).
  Case: [Do we keep wayfinder maps as the way open decisions are made?](https://github.com/Holo-Org/Area/issues/61)
- **GitHub is the forge: hosting, pull requests and Actions.**
  Case: [Do we keep GitHub as the forge: hosting, pull requests and Actions?](https://github.com/Holo-Org/Area/issues/62)
- **GitHub Issues and Projects hold the planning and the tickets.**
  [`method-and-tools.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/method-and-tools.md),
  the organisation's [`docs/planning.md`](https://github.com/Holo-Org/.github/blob/main/docs/planning.md).
  Case: [Do we keep GitHub Issues and Projects for planning and tickets?](https://github.com/Holo-Org/Area/issues/63)
- **Git is the version-control system.**
  Case: [Do we keep Git as the version-control system and protocol?](https://github.com/Holo-Org/Area/issues/64)
- **The team talks on Discord.**
  Case: [Do we keep Discord for the team's communication?](https://github.com/Holo-Org/Area/issues/65)
- **The organisation's conventions apply, with their CI lint and the `/merge` bot.** The organisation's
  [`CONTRIBUTING.md`](https://github.com/Holo-Org/.github/blob/main/CONTRIBUTING.md).
  Case: [Do we keep the organisation's conventions and their CI lint?](https://github.com/Holo-Org/Area/issues/68)
- **Nobody's share of the work is planned as a split: pinned tasks, feature partners, and P4 alone on the
  Nix files.**
  [How do we count each member's share of the work?](https://github.com/Holo-Org/Area/issues/25);
  [`task-breakdown.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/task-breakdown.md).
- **Each member defends one architectural question.**
  [`architectural-questions.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/architectural-questions.md).
- **The task breakdown, its schedule and its critical path.**
  [`task-breakdown.md`](https://github.com/Holo-Org/Area/blob/main/docs/plan/task-breakdown.md).
- **Which decisions get a case, and what a case contains.**
  [Which decisions need a written defence, and what does a defence contain?](https://github.com/Holo-Org/Area/issues/32)
- **Issues and documents are written in English.**
  [Map: every decision defended against its alternatives](https://github.com/Holo-Org/Area/issues/31), Notes.
- **Coding agents take tickets and draft changes; the member who pushes a change is its author, and agents
  never merge.** The points settled so far are in the case's grilling comment.
  Case: [Do we keep coding agents working tickets, guided by the shared skills?](https://github.com/Holo-Org/Area/issues/70)
- **The repository is public, with no licence on purpose.**
  [Does the repository stay public, and under which licence?](https://github.com/Holo-Org/Area/issues/72)
