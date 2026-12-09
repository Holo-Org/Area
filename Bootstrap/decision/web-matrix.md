# Web decision matrix: Solid.js, Svelte, Vue

Scorer: Loïs. Criteria, weights and anchors from the Bootstrap's [CRITERIA.md](https://github.com/Holo-Org/Area/blob/03550dce1583f6a4ed01f452eb4df9e1c7532f3c/Bootstrap/decision/CRITERIA.md) (locked),
since replaced by [the cases' criteria](../../docs/plan/criteria.md).
Scores are based on the spikes in [`Spikes-frontend/`](../Spikes-frontend/).

## Gate

| Gate item                                   | Solid | Svelte | Vue  |
| ------------------------------------------- | :---: | :----: | :--: |
| Reproducible build and run with Docker Compose | Pass | Pass  | Pass |

All three produce a static production build served from a container, so all are scored.

## Solid.js

| Criterion                      | Weight | Score | Weighted | Reason |
| ------------------------------ | :----: | :---: | :------: | ------ |
| Ease of learning               | 3 | 3 | 9  | JSX is familiar, but "components run once" and the control-flow components need a second pass. |
| Documentation clarity          | 2 | 3 | 6  | Core docs are good; router and SolidStart have fewer examples. |
| Ecosystem                      | 2 | 2 | 4  | Smallest of the three, few ready-made UI kits, several things to build by hand. |
| Maintainability                | 2 | 3 | 6  | Destructuring props or reading signals outside a tracking scope silently breaks reactivity. |
| Performance (naive use)        | 1 | 5 | 5  | Best of three (provisional, see note). |
| Reactivity pattern             | 2 | 4 | 8  | Fine-grained signals are clean and predictable once understood. |
| Builder-UI support             | 3 | 2 | 6  | Drag and drop exists (solid-dnd), no mature node-graph editor. |
| Accessibility and i18n tooling | 2 | 3 | 6  | Kobalte and `@solid-primitives/i18n`, less complete than the others. |
| **Total**                      | **17** |  | **50 / 85** | |

## Svelte

| Criterion                      | Weight | Score | Weighted | Reason |
| ------------------------------ | :----: | :---: | :------: | ------ |
| Ease of learning               | 3 | 4 | 12 | HTML-first, little boilerplate, runes are simple. |
| Documentation clarity          | 2 | 4 | 8  | Official docs and tutorial are clear; many online answers still use Svelte 4 syntax. |
| Ecosystem                      | 2 | 4 | 8  | Good and growing (shadcn-svelte, Skeleton, Flowbite-Svelte), smaller than Vue's. |
| Maintainability                | 2 | 4 | 8  | Strong conventions, file-based routing, `svelte-check` and compiler warnings catch mistakes. |
| Performance (naive use)        | 1 | 3 | 3  | Middle of three (provisional, see note). |
| Reactivity pattern             | 2 | 5 | 10 | `$state` values behave like plain variables and update in real time. |
| Builder-UI support             | 3 | 4 | 12 | Svelte Flow (xyflow team) and `svelte-dnd-action`; younger than Vue Flow. |
| Accessibility and i18n tooling | 2 | 4 | 8  | a11y warnings built into the compiler; Paraglide JS for i18n. |
| **Total**                      | **17** |  | **69 / 85** | |

## Vue

| Criterion                      | Weight | Score | Weighted | Reason |
| ------------------------------ | :----: | :---: | :------: | ------ |
| Ease of learning               | 3 | 4 | 12 | HTML templates and single file components; `.value` on refs needs getting used to. |
| Documentation clarity          | 2 | 5 | 10 | Very clear official docs, API-style toggle, interactive tutorial. |
| Ecosystem                      | 2 | 5 | 10 | Largest and most mature: Vuetify, PrimeVue, Quasar, VueUse, Pinia. |
| Maintainability                | 2 | 4 | 8  | Official router and store, strong SFC conventions; small traps (destructuring `reactive`). |
| Performance (naive use)        | 1 | 1 | 1  | Worst of three, virtual DOM (provisional, see note). |
| Reactivity pattern             | 2 | 4 | 8  | Proxy-based refs are easy, slightly more verbose than runes. |
| Builder-UI support             | 3 | 5 | 15 | Vue Flow is mature for node-based editors, plus `vue-draggable-plus`. |
| Accessibility and i18n tooling | 2 | 4 | 8  | `vue-i18n` is the standard; a11y through Reka UI and the ESLint a11y plugin. |
| **Total**                      | **17** |  | **72 / 85** | |

## Result

| Rank | Candidate | Weighted total | Weight-3 sum (learning + builder) |
| :--: | --------- | :------------: | :-------------------------------: |
| 1    | Vue       | 72 / 85        | 27 |
| 2    | Svelte    | 69 / 85        | 24 |
| 3    | Solid.js  | 50 / 85        | 15 |

Gap between first and second: 3 points, under the 4.25-point tiebreak threshold (5% of 85), so the tiebreak
applies. On the weight-3 criteria, Vue has 27 and Svelte 24: **Vue wins**.

**Distance**: the three spikes went about as far as each other, and each added extra routes.

**Performance note**: the scores use the expected ranking (Solid > Svelte > Vue) from public
benchmarks, not the measured protocol of [CRITERIA.md §5.1](https://github.com/Holo-Org/Area/blob/03550dce1583f6a4ed01f452eb4df9e1c7532f3c/Bootstrap/decision/CRITERIA.md#51-measured-criteria-relative-ranking)
(image size, idle memory, time to first response). Those measurements were not run. They cannot change
the result: Performance weighs 1, so at worst for Vue (Vue last, Svelte first) the totals are 72 and 71,
still within the tiebreak, which Vue wins 27 to 24.
