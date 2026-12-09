# Architectural questions, one per member

The subject asks each member to name, at the Plan milestone, one significant technical question to
investigate, and to defend at the Final one decision they materially contributed to: the need, the
alternatives, the evidence, the decision, the trade-offs and the observed result.

## P1 · The engine: how do hooks detect events without missing or repeating one?

**Question.** How does the server detect events in third-party services reliably, with no duplicate and no
loss, including across a restart and without a public URL?

**Evidence so far.** P1's prototype (`hooks-poc`, committed unchanged under
[`prototype/pg-hooks-store`](https://github.com/Holo-Org/Area/tree/prototype/pg-hooks-store/hooks-poc))
compares polling, webhooks and a hybrid on a simulated service, in three experiments:

- **A, latency and cost:** webhooks detect in milliseconds at no API cost; polling trades latency for API
  calls, made even when nothing happens.
- **B, duplicates:** with 30 % of webhooks delivered twice, a naive engine starts 38 workflows for 30
  events; a unique key on hook and event brings it to 30.
- **C, restart:** with 4 events during downtime, webhooks alone lose all four, and an in-memory cursor
  either replays 3 or skips 4. Only the persisted cursor and the hybrid process all 9 exactly once.

The simulated service gave a perfect cursor: dense ids, in commit order, read oldest first. A second
prototype ([`prototype/github-polling`](https://github.com/Holo-Org/Area/tree/prototype/github-polling/hooks-poc/github),
Go and PostgreSQL) polled the MVP's "review requested" Action on real GitHub. Experiment C processed 7
of 7 exactly once across a SIGKILL, idle polls answered 304 without touching the quota, and its first run
caught a new hook starting workflows on review requests from before it existed.

**Where it stands.** Decided in
[Do we adopt the hooks prototype's hybrid detection model?](https://github.com/Holo-Org/Area/issues/13):
a persisted cursor per hook, opaque to the runner, with a floor at the hook's creation and an overlap
window; the occurrence key `(hook, occurrence)`, always on, each Action defining its occurrences; a webhook
is only a signal to poll, and its body is never trusted. The MVP polls only; webhooks are a Could.

**Observed result planned for the Final.** Rerun experiment C on the real product with a real service.

## P2 · The mobile client: can one Vue codebase serve both clients?

**Question.** Can the web client, packaged with Capacitor, be the Android client without losing parity,
login security or delivery speed?

**Evidence so far.** The mobile decision record: a webapp spike and a second Flutter spike on the same
machine, up to a login with PKCE. See [selection-frontend.md](selection-frontend.md).

**Where it stands.** Decided: the webapp. Its follow-ups are decided too:
[How does the Android app talk to the server: CapacitorHttp or fetch with CORS?](https://github.com/Holo-Org/Area/issues/17)
(`CapacitorHttp` behind one `apiFetch` adapter, no CORS),
[Which Keystore-backed plugin stores the mobile session token?](https://github.com/Holo-Org/Area/issues/18)
(`@capgo/capacitor-native-biometric`), and
[How does the OIDC sign-in return to the Android app when the user configures the server address?](https://github.com/Holo-Org/Area/issues/35)
(a fixed HTTPS relay page, the code redeemed only with the app's PKCE verifier). The case is
[Do we keep the Vue webapp, packaged with Capacitor, as the Android client?](https://github.com/Holo-Org/Area/issues/55)

## P3 · The API: can a GraphQL schema replace OpenAPI as the enforced contract?

**Question.** Can a committed GraphQL schema, GraphiQL and a schema-versus-code test meet what the subject
asks of OpenAPI: a contract between members working in parallel, a browsable interface, and a test that
fails on mismatch?

**Evidence so far.** [ADR-0001](../adr/0001-graphql-instead-of-openapi.md), the
[GraphQL research note](https://github.com/Holo-Org/Area/blob/extras/Bootstrap/docs/backend/GraphQL.research.md), and the same three snippets
run in five stacks ([`spikes/backend-graphql/`](https://github.com/Holo-Org/Area/tree/extras/Bootstrap/spikes/backend-graphql)).

**Where it stands.** Decided: the API style by ADR-0001, the framework (Go with gqlgen) by
[Which backend framework do we build the server with?](https://github.com/Holo-Org/Area/issues/7), the
proofs that the schema matches the code by
[What does the test strategy cover, and which checks gate a contribution?](https://github.com/Holo-Org/Area/issues/26),
and the endpoint's limits by
[Which limits harden the GraphQL endpoint in production?](https://github.com/Holo-Org/Area/issues/75). The
case is [Do we keep GraphQL instead of OpenAPI as the client/server contract?](https://github.com/Holo-Org/Area/issues/51)

**Observed result planned for the Final.** A CI run where the schema test fails after a deliberate
mismatch.

## P4 · The infrastructure: can Nix replace Docker Compose end to end?

**Question.** Can one Nix flake build, run and deploy the whole product reproducibly, the Android APK
included, and orchestrate the server without Docker or Kubernetes?

**Evidence so far.** [ADR-0002](../adr/0002-nix-instead-of-docker-compose.md) and the
[research note, §7](https://github.com/Holo-Org/Area/blob/extras/Bootstrap/docs/backend/GraphQL.research.md#7-nix-friendliness-nixpkgs-unstable)
on how each ecosystem builds under Nix. The argument against a registry and image pulls on the target
follows the one made in Dreams of Code's video "Why I'm no longer using Docker (on a VPS)" (3 Nov 2026):

- images are state managed outside the configuration;
- an image that cannot be pulled fails only at activation, leaving the host half configured;
- a flake package builds the whole system before activating it, and generations allow a rollback.

The industry is moving the same way at another scale. Anthropic presented at SCALE 22x how it replaced
container image pulls in production with native Nix fetches, while staying on Kubernetes ("Docker Was Too
Slow, So We Replaced It: Nix in Production"). Our images will not reach its 25 GB problem, so this is
context, not our reason.

**Where it stands.** The riskiest parts are proven by prototypes:
[Does the Android APK build through Nix from a clean checkout?](https://github.com/Holo-Org/Area/issues/16)
(yes, bit-for-bit, on `x86_64-linux` and `aarch64-darwin`) and
[Does a failed post-deployment check bring back the previous NixOS generation without human action?](https://github.com/Holo-Org/Area/issues/42)
(yes, by the store path recorded before switching). The case is
[Do we keep Nix instead of Docker Compose to build, run and deploy?](https://github.com/Holo-Org/Area/issues/56)

**Observed result planned for the Final.** The evaluator builds and runs the product from a fresh clone
with Nix, then with Docker only, and kills a server instance while it keeps answering.
