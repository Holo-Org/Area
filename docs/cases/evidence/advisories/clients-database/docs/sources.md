
## Sources

Every source below was read or queried on 2026-12-07 (UTC). The data sources are fetched live by `advisories.sh` and cached in `raw/`. The documentation pages were read to establish each interface and are not fetched by the script.

### Advisory data

| Source | Used for | URL |
|---|---|---|
| GitHub Advisory Database, REST global advisories | Per-package advisories for npm, Go, Maven, Pub (`gh api -X GET /advisories`), with and without the server-side `published` filter | https://docs.github.com/en/rest/security-advisories/global-advisories |
| GitHub repository security advisories, REST | Advisories without a package mapping (Flutter SDK, Dart SDK, and the 27 repositories in `repos.tsv`) | https://docs.github.com/en/rest/security-advisories/repository-advisories |
| OSV API | Second source per package (`POST /v1/query`, with `next_page_token` paging) | https://google.github.io/osv.dev/post-v1-query/ and https://api.osv.dev/v1/query |
| NVD CVE API 2.0 | SQLite scores and dates, cross-check for MongoDB (`virtualMatchString`, `pubStartDate`, `pubEndDate`, `cveId`) | https://nvd.nist.gov/developers/vulnerabilities and https://services.nvd.nist.gov/rest/json/cves/2.0 |
| PostgreSQL security page | PostgreSQL server CVEs, scores, fixed versions | https://www.postgresql.org/support/security/ |
| PostgreSQL per-CVE and announcement pages | Publication date ("Posted on") for each CVE | https://www.postgresql.org/support/security/CVE-2026-6478/ (pattern; one page per CVE, listed in `raw/vendor/`) |
| SQLite known CVEs | SQLite CVE list, fix version and date per row | https://www.sqlite.org/cves.html |
| MongoDB security alerts | MongoDB server and Go driver CVEs (embedded JSON on the page) | https://www.mongodb.com/resources/products/alerts |
| MongoDB Jira REST | Fix versions and release dates for the `SERVER-` and `GODRIVER-` tickets named on the alerts page | https://jira.mongodb.org/rest/api/2/issue/ (pattern; one call per ticket, cached in `raw/vendor/jira/`) |
| FIRST CVSS v3.1 specification | Mapping from base score to low / medium / high / critical for the vendor pages | https://www.first.org/cvss/v3.1/specification-document |

### Release dates and dependencies

| Source | Used for | URL |
|---|---|---|
| npm registry | Release dates (`time`) and direct dependencies | https://registry.npmjs.org/ (pattern: `/<package>`) |
| pub.dev API | Release dates and direct dependencies for Pub packages | https://pub.dev/api/packages/ (pattern: `/<package>`) |
| Go module proxy | Release dates (`@v/<version>.info`, `@latest`) and `go.mod` for Go modules | https://proxy.golang.org/ (pattern: `/<module>/@v/<version>.info`) |
| Maven Central | POM `Last-Modified` header as release date, `maven-metadata.xml` for versions, POM for dependencies | https://repo1.maven.org/maven2/ (example: https://repo1.maven.org/maven2/net/openid/appauth/0.11.1/appauth-0.11.1.pom) |
| GitHub tags | Flutter SDK release dates | https://github.com/flutter/flutter/tags |

### Android WebView and Chromium (paragraph in the notable advisories)

- Capacitor on Android: https://capacitorjs.com/docs/android
- Android System WebView: https://developer.android.com/develop/ui/views/layout/webapps/webview
- WebView release channels and how Chromium security fixes reach it: https://chromium.googlesource.com/chromium/src/+/HEAD/android_webview/docs/channels.md
- Flutter does not use the WebView for its own rendering: https://docs.flutter.dev/resources/architectural-overview
- Jetpack Compose: https://developer.android.com/develop/ui/compose/documentation
- `react-native-webview`, which is a separate package from `react-native`: https://github.com/react-native-webview/react-native-webview
- AppAuth for Android (used by `flutter_appauth` and `react-native-app-auth`; sign-in runs in a Custom Tab): https://github.com/openid/AppAuth-Android, https://pub.dev/packages/flutter_appauth, https://www.npmjs.com/package/react-native-app-auth

### Individual advisories cited

GitHub advisories are at `https://github.com/advisories/<GHSA id>`. NVD pages are at `https://nvd.nist.gov/vuln/detail/<CVE id>`. PostgreSQL pages are at `https://www.postgresql.org/support/security/<CVE id>/`. The full list with one URL per advisory is the `url` column of `advisories.csv`. The ones named in the notable advisories are:

- Vue and Vue I18n: GHSA-g2v6-rqmx-r4w6, GHSA-4vq7-jqv7-j374, GHSA-5j4c-8p2g-v4jx, GHSA-c5hr-7299-fgvf, GHSA-jrxq-gc2q-9357
- Solid and seroval: GHSA-3qxh-p7jc-5xh6 and the seroval entries in `advisories.csv`
- Vite: GHSA-p4f5-76q4-ffq7
- Capacitor and plugins: GHSA-rvm3-566m-v7fv, GHSA-jjx3-p5hf-mvvc, GHSA-2wpp-cw6c-mj9q, GHSA-vx5f-vmr6-32wf
- Flutter and Dart: GHSA-frr6-h895-5pxp, GHSA-q739-79rh-vmvp
- Ktor: GHSA-8qv4-773j-c979
- pgx: GHSA-j38q-h3ph-jjpq, GHSA-j88v-2chj-qfwx
- PostgreSQL: CVE-2026-116311, CVE-2026-120153, CVE-2026-120154, CVE-2026-14666, CVE-2026-14672, CVE-2026-15741, CVE-2026-6478
- SQLite: CVE-2024-0232, CVE-2025-3277, CVE-2025-7458, CVE-2025-7709
- MongoDB: CVE-2026-11822, CVE-2026-11824, CVE-2026-119372, CVE-2026-119373, CVE-2026-119374, CVE-2026-119586

### Files of the AREA checkout read for context (not modified)

- `docs/plan/selection-backend.md`
- `docs/plan/selection-persistence.md`
- `docs/plan/architectural-questions.md`
- `docs/plan/task-breakdown.md`
- `docs/plan/criteria.md`
