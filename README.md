# Bootstrap

The groundwork AREA started from, kept aside from the product.

This branch is based on `root()` and is never merged into `main`. It holds what the
team produced for the school's Bootstrap, the sandbox of exercises that comes before the
project: spikes, decision matrices and a planning exercise. The product neither builds
nor imports any of it.

It was the `Bootstrap/` folder of `main` until that folder moved here. The history is
the folder's own, with the `Bootstrap/` prefix removed, so `jj file annotate` and
`git blame` still name who wrote what.

## What is here

| Path | What it holds |
|---|---|
| `docs/subject/` | The Bootstrap subject, as a PDF |
| `spikes/mobile/` | The timeboxed mobile spikes: Flutter, Kotlin Multiplatform and React Native, with a ping server and the time log |
| `spikes/backend-graphql/` | The same snippets run in eight GraphQL backend stacks |
| `docs/backend/` | The notes of the Go, Laravel and Next.js backend spikes, and the GraphQL research they fed |
| `Spikes-frontend/` | The notes of the Solid, Svelte and Vue front-end spikes |
| `decision/` | The mobile client's decision and the scored sheets of the web client's matrix |
| `planning/` | The "Thirty tasks to move out" work breakdown |

## Where the rest is

The decisions that came out of this work are written on `main`: the Plan documents in
`docs/plan/`, the records in `docs/adr/` and the cases in `docs/cases/`. The prototypes
and research notes that came later are branches of their own, `prototype/<slug>` and
`research/<slug>`. How these branches differ from the contribution rules is in
[`HOWTOCONTRIBUTE.md`](https://github.com/Holo-Org/Area/blob/main/HOWTOCONTRIBUTE.md)
on `main`.
