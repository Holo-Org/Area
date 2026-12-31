# AREA

An automation product in which a user connects services so that an event in one triggers tasks in others.
It is built by four members in three milestones: the Plan, the MVP and the Final.

## Where it stands

| Milestone | Defence | State |
| --- | --- | --- |
| Plan | Tue 1 December 2026 | Delivered: see [the Plan](docs/plan/README.md) |
| MVP | Tue 15 December 2026, 9:00 | In progress: see [the MVP](docs/mvp.md) |
| Final | Mon 18 January 2027 | After the MVP |

## What it is made of

The stack is decided and each choice is argued against its alternatives in [the cases](docs/cases/README.md):

- a server in Go with gqlgen, over PostgreSQL 18, run as an API process and a hook-worker process from one
  codebase;
- a web client in Vue 3, and an Android client that is the same application packaged with Capacitor;
- one GraphQL schema as the contract between them, instead of OpenAPI ([ADR-0001](docs/adr/0001-graphql-instead-of-openapi.md));
- Nix to build, run and deploy, instead of Docker Compose ([ADR-0002](docs/adr/0002-nix-instead-of-docker-compose.md)).

The code is not on `main` yet: it arrives pull request by pull request, each closing an issue of the
[tracker](https://github.com/Holo-Org/Area/issues).

## Setup and operation

How to build and run the product with Nix is written once the dev shell and the server are on `main`, by
[README: build and run with Nix](https://github.com/Holo-Org/Area/issues/156). Nothing here describes a
command that does not exist yet.

## Public API

What counts as the public API, and what a version number promises about it, is in
[docs/public-api.md](docs/public-api.md).

## Reading further

- [The glossary](CONTEXT.md): what each word of the project means.
- [Workflows and runs](docs/workflows.md): what starts a workflow, and what happens when something goes wrong.
- [Persistence and accounts](docs/persistence-and-accounts.md): what is stored, sign-up and sessions.
- [The decisions](docs/decisions.md): every decision, with a link to where its answer is written.
- [The personas and their use cases](docs/persona/personas.md).
- [How to contribute](HOWTOCONTRIBUTE.md), which follows [the organisation's rules](https://github.com/Holo-Org/.github/blob/main/CONTRIBUTING.md).
- [Security policy](SECURITY.md).
