# Public API

Area's version numbers follow [Semantic Versioning](https://semver.org/), whose first rule is that software
using it "MUST declare a public API". This is that declaration. A release's bump says what it does to the
four parts below, and to nothing else: the database schema, the Go packages, the web client's own URLs and
the log format may change in any release.

| Part | Defined in | Who breaks when it changes |
| --- | --- | --- |
| The GraphQL schema | `schema.graphql` ([ADR-0001](adr/0001-graphql-instead-of-openapi.md)) | The web client and the Android application, including APKs installed before the server was upgraded |
| The plain HTTP routes | `docs/http-routes.md` ([ADR-0001](adr/0001-graphql-instead-of-openapi.md)) | Identity providers and services, which call the OAuth 2.0 callbacks and the webhooks, and whatever polls the health checks |
| The catalogue's identifiers | The catalogue query ([#30](https://github.com/Holo-Org/Area/issues/30)): every Service, Action, REAction, parameter and published key | Saved workflows, which reference them |
| The OIDC relay | `https://holo-org.github.io/oidc-relay/`, forwarding to `eu.holo.area.oidc://cb` ([#44](https://github.com/Holo-Org/Area/issues/44)) | Every installation's registrations with the identity providers, and installed APKs |

## What counts as breaking

A breaking change takes the `release: major` label. A deprecation, or anything added, takes
`release: minor` (SemVer rule 7). A fix that changes none of the rules below takes `release: patch`.

**The GraphQL schema.** Breaking:

- removing or renaming a type, a field, an argument, an enum value or a union member, deprecated or not;
- changing the type of a field or an argument;
- an output field that could be null where it could not before;
- an argument or an input field that becomes required, or a new one that is required.

Adding an enum value or a union member that the server returns is minor only if both clients already show an
unknown one instead of failing; otherwise it is breaking.

**The plain HTTP routes.** Breaking: removing a route, or changing its method, its path, the parameters it
requires, the authentication it expects, or the status and body of its success.

**The catalogue's identifiers.** Breaking: removing an identifier, or changing what one means or the kind of
value it takes. An incompatible change gets a new identifier instead, as #30 decided, so the old one stays.

**The OIDC relay.** Breaking: any change to its address or to the scheme it forwards to. Each one means
registering again with every provider, for every installation.

## Before 1.0.0

SemVer's rule 4 says anything may change in a 0.y.z version, so until 1.0.0 the number promises nothing. The
labels keep their meaning all the same, so that a breaking change is always marked `release: major` and the
reviewer's question never changes; only the number they move does:

| Label | Before 1.0.0 | From 1.0.0 |
| --- | --- | --- |
| `release: major` | 0.**y**.0 | **x**.0.0 |
| `release: minor` | 0.y.**z** | x.**y**.0 |
| `release: patch` | 0.y.**z** | x.y.**z** |

The MVP is 0.1.0. Each candidate for the Final is tagged 1.0.0-rc.N, and the version the evaluators install
at the Final is 1.0.0: the first one whose number makes a promise.

## Branches and releases

Every tag gets a GitHub Release with the Android APK attached. The first tag of a minor version, 0.N.0, also
creates the branch `release/0.N`. A fix for a released version lands on `main` first, then on that branch,
where it is tagged 0.N.1, 0.N.2 and so on. `main` stays the development line.

## How it is checked

| Part | Check |
| --- | --- |
| The GraphQL schema | `graphql-inspector diff` against `main` reports on each pull request, blocking nothing (T11). A breaking result under a label below `major` gets a reviewer's look |
| The plain HTTP routes | A test fails when the router's routes differ from `docs/http-routes.md` ([#26](https://github.com/Holo-Org/Area/issues/26)) |
| The catalogue's identifiers | The reviewer. Identifiers are data, so no schema diff sees one disappear |
| The OIDC relay | The reviewer of `Holo-Org/holo-org.github.io`, and a daily check that the page has not changed ([#44](https://github.com/Holo-Org/Area/issues/44)) |
