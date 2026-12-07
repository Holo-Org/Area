# The cases

- Status: Drafts, for each lead's grilling
- Date: 2026-12-07
- Map: [Map: every decision defended against its alternatives](https://github.com/Holo-Org/Area/issues/31)

Each file argues one decision against its real alternatives, in the format fixed by
[Which decisions need a written defence, and what does a defence contain?](https://github.com/Holo-Org/Area/issues/32),
against the criteria in [`criteria.md`](../plan/criteria.md). A case proposes a verdict; the lead grills it on
its ticket, and the ticket's resolution is the decision.

How to read a proposed verdict:

- **Keep** means no alternative does better on a decisive criterion in a way that would pay for switching
  before the Final.
- **Keep, on conditions** means the same, provided the listed work lands by the task or date the case names.
  A condition is often the one thing the strongest alternative does better, adopted without switching.
- **Open** means an alternative does better on one decisive criterion and worse on another, and switching
  would fit. Under the [verdict rule](../plan/criteria.md#the-verdict) the lead weighs the split and writes
  down why one side wins; without that, the decision stands. The case lists what the weighing rests on.

## Stack and architecture

| Case | Ticket | Lead | Ready by | Proposed verdict |
| --- | --- | --- | --- | --- |
| [1. API contract](01-api-contract.md) | [#51](https://github.com/Holo-Org/Area/issues/51) | P3 | MVP | **Keep**: REST reopens more than two decisions, and the bounds decided for T08 close the measured attacks |
| [2. Web client](02-web-client.md) | [#52](https://github.com/Holo-Org/Area/issues/52) | P3 | MVP | **Keep**, on three conditions |
| [3. Android client](03-android-client.md) | [#55](https://github.com/Holo-Org/Area/issues/55) | P2 | MVP | **Keep**, on two conditions |
| [4. Server](04-server.md) | [#53](https://github.com/Holo-Org/Area/issues/53) | P1 | MVP | **Keep**, on two conditions |
| [5. Database](05-database.md) | [#54](https://github.com/Holo-Org/Area/issues/54) | P1 | MVP | **Keep**, on one condition |
| [6. Build and deployment](06-build-and-deployment.md) | [#56](https://github.com/Holo-Org/Area/issues/56) | P4 | MVP | **Keep**, on two conditions |
| [7. Process split](07-process-split.md) | [#57](https://github.com/Holo-Org/Area/issues/57) | P4 | MVP | **Keep**, on two conditions |
| [8. Repository layout](08-repository-layout.md) | [#58](https://github.com/Holo-Org/Area/issues/58) | Anyone | MVP | **Keep**, on two conditions |

## Method and tools

| Case | Ticket | Lead | Ready by | Proposed verdict |
| --- | --- | --- | --- | --- |
| [9. Method](09-method.md) | [#60](https://github.com/Holo-Org/Area/issues/60) | P1 | Final | **Keep**, on three conditions |
| [10. Decision-making](10-decision-making.md) | [#61](https://github.com/Holo-Org/Area/issues/61) | P1 | Final | **Keep**, on two conditions |
| [11. Forge](11-forge.md) | [#62](https://github.com/Holo-Org/Area/issues/62) | P2 | Final | **Keep** |
| [12. Planning tracker](12-planning-tracker.md) | [#63](https://github.com/Holo-Org/Area/issues/63) | P2 | Final | **Keep**, on one condition |
| [13. Version control](13-version-control.md) | [#64](https://github.com/Holo-Org/Area/issues/64) | P2 | Final | **Keep** |
| [14. Team communication](14-team-communication.md) | [#65](https://github.com/Holo-Org/Area/issues/65) | P4 | Final | **Keep**, on two conditions |
| [15. Versioning](15-versioning.md) | [#66](https://github.com/Holo-Org/Area/issues/66) | P4 | Final | **Keep**, on four conditions |
| [16. Checks](16-checks.md) | [#67](https://github.com/Holo-Org/Area/issues/67) | P4 | Final, best before T20 | **Keep**, on one condition, the lead (jj-vet's author) weighing the split against `nix flake check` |
| [17. Conventions](17-conventions.md) | [#68](https://github.com/Holo-Org/Area/issues/68) | P4 | Final | **Keep**, on three conditions |
| [18. Coding agents](18-coding-agents.md) | [#70](https://github.com/Holo-Org/Area/issues/70) | Everyone | Final | **Keep**: each member's own agent, subscription and responsibility; the rules are trusted, not enforced |

MVP is the defence of Mon 14 Dec 2026; Final, Mon 18 Jan 2027.

## How the decisions fit together

The stack is one chain: the clients and the server meet at `schema.graphql` (case 1), the server is Go with
gqlgen (case 4) over PostgreSQL (case 5), run as an API and a worker from one codebase (case 7), and one
repository (case 8) holds it all, with one flake that builds, checks and deploys every part (case 6). The web
client is Vue (case 2), and the Android client is that same build packaged with Capacitor (case 3). The
choices lean on each other: case 3's parity depends on case 2's codebase; case 8's one-pull-request contract
change on case 1's generated clients; case 7's split on case 5's concurrent writers.

Three questions run across several cases:

- **Security conditions.** Most Keep verdicts carry one: masking errors (case 4), the role boundary (case 5),
  the host's trust (case 6), the worker's socket (case 7), the CI's reach (case 8), a private channel for
  vulnerability reports (case 12). The cases name the task each belongs to.
- **The GraphQL endpoint's CPU cost** (case 1) is the one measured weakness with no fix released upstream.
  The bounds ADR-0001 now sets for T08 close it in the prototype; it stays open until T08 builds them.
- **Who answers for the coding agents** (case 18): each member, for their own; nothing in the repository
  enforces the rules an agent must follow.

## Evidence

- [`evidence/`](evidence/): the scripts that measure the project's own process, its pull requests and the
  jj-vet scenario, and the advisory records in [`evidence/advisories/`](evidence/advisories/), each with the
  script that rebuilds it.
- The prototypes, on `prototype/*` bookmarks never merged, each with a `README.md` that says how to rerun it.
  Every case links the ones it uses.
- [`cross-check.md`](cross-check.md): what writing the cases found wrong elsewhere, what was fixed, and what
  a member must decide.
