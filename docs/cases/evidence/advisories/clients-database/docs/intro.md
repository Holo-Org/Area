# Advisory record: web client, Android client, database

Window: advisories published from 2023-12-07 to 2026-12-07 inclusive, by each advisory's own publication date.
Everything below comes from `advisories.sh`. The tables are generated (`tables.md`) and pasted in unchanged.
The notable advisories and the source list are written by hand from the run of 2026-12-07.

How to read the tables:

- One advisory counts once per package it names. The bold row of each candidate counts distinct advisories, after merging aliases (GHSA, CVE, GO, OSV ids).
- Severity is the advisory's own rating (GitHub Advisory Database, or OSV). For the three vendor pages it is the CVSS base score on the page (PostgreSQL, MongoDB) or in NVD (SQLite), mapped with the FIRST CVSS v3.1 scale: 0.1 to 3.9 low, 4.0 to 6.9 medium, 7.0 to 8.9 high, 9.0 to 10.0 critical. "Unknown" means no score was available.
- "No patch" means no vulnerable range lists a patched version. "Part patched" means some do and some do not, usually old branches. It is not the same as "still exploitable on the latest release".
- "Latest line" tests whether a vulnerable range overlaps the major line of today's latest release. It separates advisories about Vue 2, Svelte 3 or Capacitor 6 from advisories about the line a new project would install. The latest release is listed near the end of the tables.
- "Days to fix" is the gap between advisory publication and the release date of the earliest patched version, floored at 0. It is nearly always 0 because maintainers publish the advisory with, or after, the fix. It is a floor on the real exposure, not a measure of it.
- "Extra, direct runtime dependencies" lists what the latest release of each requested package declares as dependencies (npm `dependencies` and `optionalDependencies`, pub `dependencies`, Maven compile and runtime POM dependencies, Go `go.mod` requirements without `// indirect`). The count is per package, not per reachable code path. It is extra context and is not in the candidate totals.
- Go and Maven dependency lists are best effort. Go lists include test-only modules (for example `testify`) because `go.mod` does not say which they are.

