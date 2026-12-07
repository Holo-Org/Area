"""Writes advisories.md from the collected groups. Imported by collect.py."""
import statistics
from collections import OrderedDict, defaultdict
from pathlib import Path

HERE = Path(__file__).resolve().parent
SEV = ["critical", "high", "medium", "low", "unrated"]
RANK = {s: i for i, s in enumerate(SEV)}

CASE_TITLES = {
    "1 API contract": "Case 1: API contract (GraphQL vs REST described with OpenAPI)",
    "2 Server": "Case 2: Server (Go, TypeScript, Java, Python)",
    "3 Build and deployment": "Case 3: Build and deployment (Nix vs Docker)",
}


def sevcount(cs):
    d = {s: 0 for s in SEV}
    for c in cs:
        d[c["severity"] or "unrated"] += 1
    return d


def ids_short(cs, n=4):
    xs = [c["id"] for c in cs]
    return ", ".join(xs[:n]) + (f" (+{len(xs) - n})" if len(xs) > n else "")


def days_cell(cs):
    ds = [c["days"] for c in cs if c["days"] is not None]
    if not ds:
        return "n/a"
    gt0 = sum(1 for d in ds if d > 0)
    return f"{statistics.median(ds):g} / {max(ds)} ({len(ds)} measured, {gt0} above 0)"


def lead_cell(cs):
    raw = [c["raw_delta"] for c in cs if c.get("raw_delta") is not None and c["raw_delta"] < 0]
    if not raw:
        return "0"
    return f"{len(raw)} ({-min(raw)})"


def group_row(g):
    cs = g["win"]
    s = sevcount(cs)
    nofix = [c for c in cs if c["fix_state"] == "no_fix_recorded"]
    part = [c for c in cs if c["fix_state"] == "partial"]
    unf = [c for c in cs if c["unfixed"]]
    notable = ids_short(unf, 3) if unf else ""
    crit = [c for c in cs if c["severity"] == "critical"]
    if crit:
        notable = (notable + "; " if notable else "") + "critical: " + ids_short(crit, 3)
    return (f"| {g['label']} | {len(cs)} | {s['critical']} | {s['high']} | {s['medium']} | {s['low']} | "
            f"{s['unrated']} | {len(nofix)} | {len(part)} | {len(unf)} | {days_cell(cs)} | {lead_cell(cs)} | "
            f"{sum(1 for c in cs if c['fix_pre_window'])} | {notable} |")


# Hand-written notes, each checked against the advisory text or the vendor post named in it.
CURATED = {
    "GHSA-jm6c-h95p-6qhj": "Advisory text: fixed on master (range is < 2.35) and not backported, so stable branches "
                           "2.28 to 2.34 stay vulnerable. Only the experimental ca-derivations feature is affected.",
    "LIX-2026-10-13-1": "Lix 2.95.4 (the team's version) is the first fixed 2.95 release. The Lix post assigns no "
                        "CVE or severity. CppNix published a same-day advisory on the same subject: GHSA-25vp-6h23-hj3g "
                        "(medium); the Lix post does not link it.",
    "LIX-2026-10-13-2": "Fixed in Lix 2.94.3 and 2.95.4. The Lix post assigns no CVE or severity. CppNix "
                        "published a same-day advisory on the same subject: GHSA-jwvx-xq5j-gc56 (high); the Lix "
                        "post does not link it.",
    "LIX-2026-10-13-3": "Fixed in Lix 2.94.3 and 2.95.4. macOS only. The Lix post assigns no CVE or severity. "
                        "CppNix published a same-day advisory on the same subject: GHSA-m4vq-qf6v-82pj (medium); "
                        "the Lix post does not link it.",
    "CVE-2026-44028": "The Lix post says the CVE record carries CppNix text by mistake. Severity here is the CVSS "
                      "6.3 the Lix team states in its post.",
    "GHSA-9c2f-gr95-7wqw": "The advisory gives the range HEAD on the legacy module path and records no fix. Whether "
                           "v2.8.x fixes it: unknown. Needs an untrusted OpenAPI document as input.",
}

HEAD = ("| Package | In window | Critical | High | Medium | Low | Unrated | No fix recorded | Partly unfixed | "
        "Unfixed now | Days to fix: median / max | Fix released before the advisory: count (longest lead, days) | "
        "Fix released before the window starts | Unfixed and critical IDs |\n"
        "|---|---|---|---|---|---|---|---|---|---|---|---|---|---|")


def distinct(groups):
    """Distinct advisories across several groups (same CVE or GHSA counted once)."""
    parent = {}

    def f(x):
        parent.setdefault(x, x)
        while parent[x] != x:
            parent[x] = parent[parent[x]]
            x = parent[x]
        return x
    items = []
    for g in groups:
        for c in g["win"]:
            items.append(c)
            for i in c["ids"]:
                parent[f(i)] = f(c["id"])
    comp = defaultdict(list)
    for c in items:
        comp[f(c["id"])].append(c)
    out = []
    for cs in comp.values():
        sev = sorted((c["severity"] or "unrated" for c in cs), key=lambda x: RANK[x])[0]
        out.append({"severity": sev, "unfixed": any(c["unfixed"] for c in cs), "id": cs[0]["id"]})
    return out


def line(g, c, extra=""):
    p = c["published"].date().isoformat()
    sev = c["severity"] or "unrated"
    fix = f"patched {c['patched_str']}" if c["patched_str"] else "no patched version recorded"
    if c["fix_date"]:
        fix += f" (first release {c['fix_date'].date()}, {c['days']} d after publication)"
    al = f" ({' '.join(c['aliases'][:2])})" if c["aliases"] else ""
    s = c["summary"].replace("\n", " ").strip()
    s = s if len(s) <= 140 else s[:137] + "..."
    unf = " **UNFIXED NOW**" if c["unfixed"] else ""
    rd = c.get("raw_delta")
    if rd is not None and rd < -30:
        unf += f" (fix was released {-rd} days before the advisory was published)"
    cur = f" Note: {CURATED[c['id']]}" if c["id"] in CURATED else ""
    return f"- `{c['id']}`{al} [{sev}] {p}: {s}. {fix}.{unf}{extra}{cur}"


INFO_NODE_OVERRIDE = {}


def write_md(results, info, FLAGS):
    INFO_NODE_OVERRIDE.update(info.get('node_override', {}))
    gs = list(results.values())
    by_case = OrderedDict()
    for g in gs:
        for case, cand in g["tags"]:
            by_case.setdefault(case, OrderedDict()).setdefault(cand, []).append(g)
    o = []
    w = o.append
    w("# Advisory record for the AREA stack cases\n")
    w(f"Generated by `advisories.sh` (collect.py), rendered {info['rendered_at_utc']} UTC from responses cached in "
      f"`raw/`, fetched between {info.get('data_fetched_from_utc', '?')} and {info.get('data_fetched_to_utc', '?')} UTC. "
      f"Window: advisories published from {info['window'].replace('..', ' to ')} inclusive (UTC dates). "
      "Every number below is computed from `advisories.csv` data produced by the same run.\n")
    w("## How to read this file\n")
    w("- **In window**: distinct advisories (de-duplicated by aliases) whose earliest public record, in the GitHub "
      "Advisory Database, OSV, a repository advisory or the vendor page, falls in the window.")
    w("- **Severity**: the GitHub Advisory Database value when there is one. Otherwise the severity of the same CVE "
      "in GitHub (NVD-derived, including unreviewed records), then the CVE.org record (CNA, then ADP). "
      "Otherwise **unrated**. The `severity_source` column in the CSV says which. NVD-derived values for Go "
      "standard library CVEs are often higher than the Go team's own view.")
    w("- **No fix recorded**: no patched version in any source. **Partly unfixed**: at least one affected range of a "
      "current package path has no fix (for example a release line that was never patched). Superseded module "
      "paths (for example `github.com/vektah/gqlparser` without `/v2`) are ignored for this when a current path "
      "is affected too.")
    w("- **Unfixed now**: OSV says the latest release of the package's current path is still affected. Where OSV "
      "cannot say (vendor pages, repository-only advisories), it is true when no fix is recorded or a range is "
      "unpatched. See `affects_latest_release` and `fix_state` in the CSV.")
    w("- **Days to fix**: days from the advisory's earliest publication date to the release date of the first "
      "patched version, floored at 0. Release dates come from the registry (Go proxy, npm, Maven Central, PyPI, "
      "go.dev release history, python.org, GitHub releases or tags). A fix released before the advisory gives 0. "
      "It does not measure time since the private report, which is not public. Vendor pages that publish the "
      "advisory together with the release (Node.js, Lix) give 0 by construction. The raw signed difference is "
      "in the CSV (`days_fix_minus_published`).")
    w("- **Fix released before the window starts**: advisories whose database record is in the window but whose "
      "first patched release is older than 2023-12-07. These are mostly old issues that GitHub or OSV imported "
      "late. They count in the tables. Subtract them for a view by fix date; the CSV column `fix_before_window` "
      "marks them.")
    w("- Counts are per package or group. The candidate tables count each distinct advisory once, so shared "
      "packages are not double counted.\n")

    for case, cands in by_case.items():
        w(f"## {CASE_TITLES[case]}\n")
        # candidate totals
        w("### Totals per candidate (distinct advisories)\n")
        w("| Candidate | Packages | Distinct advisories | Critical | High | Medium | Low | Unrated | Unfixed now |")
        w("|---|---|---|---|---|---|---|---|---|")
        for cand, grs in cands.items():
            d = distinct([g for g in grs if not g.get("supplementary")])
            s = {k: 0 for k in SEV}
            for x in d:
                s[x["severity"]] += 1
            w(f"| {cand} | {len([g for g in grs if not g.get('supplementary')])} | {len(d)} | {s['critical']} | "
              f"{s['high']} | {s['medium']} | {s['low']} | {s['unrated']} | {sum(1 for x in d if x['unfixed'])} |")
        w("")
        for cand, grs in cands.items():
            w(f"### {cand}\n")
            w(HEAD)
            for g in grs:
                w(group_row(g))
            w("")
            for g in grs:
                extra = group_extra(g)
                if extra:
                    w(extra)
        w("")

    w("## Notable advisories\n")
    w("Per package: everything unfixed now, every critical, every advisory flagged for AREA's use, and every fix "
      "that took more than 14 days after publication. Capped at 30 lines per package (rest in the CSV).\n")
    for g in gs:
        cs = g["win"]
        pick = [c for c in cs if c["unfixed"] or c["severity"] == "critical" or c["flags"] or
                (c["days"] is not None and c["days"] > 14)]
        if not pick:
            continue
        w(f"### {g['label']}\n")
        for c in pick[:30]:
            tags = []
            if c["flags"]:
                tags.append("flags: " + ", ".join(c["flags"]))
            if c["days"] is not None and c["days"] > 14:
                tags.append(f"slow fix {c['days']} d")
            w(line(g, c, (" [" + "; ".join(tags) + "]") if tags else ""))
        if len(pick) > 30:
            w(f"- ... {len(pick) - 30} more in the CSV")
        w("")

    w("## Flags: advisories touching how AREA would use a package\n")
    w("Automatic keyword matches on the advisory summary and the start of its description, listed per flag. "
      "A match is a candidate, not a finding: read the line.\n")
    for key, label, _keys, _rx in FLAGS:
        hits = [(g, c) for g in gs for c in g["win"] if key in c["flags"]]
        w(f"### {label} (`{key}`)\n")
        if not hits:
            w("- none matched in the window\n")
            continue
        for g, c in hits[:60]:
            w(line(g, c, f" Package: {g['label']}."))
        if len(hits) > 60:
            w(f"- ... {len(hits) - 60} more in the CSV")
        w("")

    w("## Window edge check: HTTP/2 rapid reset (CVE-2023-44487)\n")
    w("Window start is 2023-12-07. Every record found for this CVE:\n")
    w("| Source | ID | Published | Packages | In window |")
    w("|---|---|---|---|---|")
    for src, i, d, pk in info.get("edge", []):
        w(f"| {src} | {i} | {d} | {pk} | {'yes' if '2023-12-07' <= d <= '2026-12-07' else 'no'} |")
    inwin = [(g["label"], i, d) for g in gs for i, d in g.get("edge", []) if "2023-12-07" <= d <= "2026-12-07"]
    w("")
    w(f"Clusters carrying this CVE that fall in the window, across all packages in this study: {len(inwin)}. "
      "The follow-up HTTP/2 advisories in the window are in the flag list above (`http2`).\n")
    w("## Coverage audit\n")
    w("Records before de-duplication, per source, so that a zero can be checked. GitHub (scan) is the whole "
      "GitHub-reviewed ecosystem list for the window, filtered by package name. Repository advisories are "
      "published advisories of the project's own repositories. OSV counts are all-time for the package names "
      "queried.\n")
    w("| Package | GitHub scan hits | Repo advisory hits | OSV records (all time) | Names queried in OSV | "
      "Distinct in window |")
    w("|---|---|---|---|---|---|")
    for g in gs:
        sc = g.get("src_counts")
        if sc is None and g["kind"] in ("registry", "gostd"):
            sc = {}
        sc = sc or {}
        names = ", ".join(g.get("osv_names", [])[:6]) + (" ..." if len(g.get("osv_names", [])) > 6 else "")
        dflt = 0 if g["kind"] in ("registry", "gostd") else "n/a"
        if g["kind"] == "gostd":
            sc = {"osv": "see note", "ghsa": "n/a", "repo": "n/a"}
        w(f"| {g['label']} | {sc.get('ghsa', dflt)} | {sc.get('repo', dflt)} | {sc.get('osv', dflt)} | "
          f"{names or 'n/a'} | {len(g['win'])} |")
    w("")
    w("## Sources\n")
    for s in SOURCES:
        w(f"- {s}")
    w("")
    (HERE / "advisories.md").write_text("\n".join(o), encoding="utf8")


def group_extra(g):
    k = g["key"]
    o = []
    if k == "go-stdlib":
        cs = g["win"]
        r = [c for c in cs if c["subset"] is True]
        u = [c for c in cs if c["subset"] is None]
        s = sevcount(r)
        o.append("\nGo standard library, subset reachable by an HTTP/GraphQL server on Linux. Filter: the Go "
                 "vulnerability database lists the affected import paths of each entry. An advisory is kept when "
                 "one path is `net`, `net/http*`, `net/textproto`, `net/url`, `net/netip`, `mime*`, `crypto*`, "
                 "`encoding/*` or `compress/*`, and the entry is not limited to non-Linux operating systems. "
                 "`html/template`, `os`, `archive/*`, `cmd/*` and the rest are left out. "
                 f"Result: **{len(r)} of {len(cs)}** (critical {s['critical']}, high {s['high']}, medium "
                 f"{s['medium']}, low {s['low']}, unrated {s['unrated']}); {len(u)} entries without import data; "
                 f"unfixed now in the subset: {sum(1 for c in r if c['unfixed'])}.\n")
    if k == "node":
        cs = g["win"]
        r = [c for c in cs if c["subset"]]
        s = sevcount(r)
        o.append("\nNode.js, subset reachable by an HTTP/GraphQL server. Filter: a keyword match on the advisory "
                 "title for HTTP, HTTP/2, HTTPS, TLS, llhttp, nghttp2, undici, fetch, net, socket, zlib, crypto, "
                 "Buffer, streams, URL, headers, async_hooks, OpenSSL, DNS or V8, and none of: permission model, "
                 "child_process, fs, symlink, Windows, inspector, REPL, npm, corepack, test runner, Unix domain "
                 f"sockets. Result: **{len(r)} of {len(cs)}** (critical {s['critical']}, high {s['high']}, "
                 f"medium {s['medium']}, low {s['low']}). The filter is a heuristic (it also matches SNI, mTLS, Brotli, "
                 "resolver, hostname, certificate and agent, and excludes path traversal, network imports, SQLite, "
                 "snapshots, capabilities and proxy credentials). Overrides by hand: "
                 + ", ".join(f"{k} = {'yes' if v else 'no'}" for k, v in sorted(INFO_NODE_OVERRIDE.items()))
                 + ". Read the lines in the CSV column `subset_reachable`. Two CVEs in the count are dependency "
                 "CVEs listed in the February 2024 post (undici, libuv). CVE-2025-23087, CVE-2025-23088 and "
                 "CVE-2025-23089 are blanket CVEs for end-of-life release lines ('unsupported when assigned'), "
                 "not flaws, and are not counted. OpenSSL fixes shipped in regular Node.js releases "
                 "are listed in separate posts and not counted.\n")
        pre = g.get("node_prerelease") or []
        for p in pre:
            lines = ", ".join(f"{a}.x: {b}" for a, b in p["lines"])
            o.append(f"Announced and not yet released: `{p['slug']}` (post {p['post_date']}, release planned "
                     f"{p['release_date']}). Highest severity per line: {lines}. No CVE IDs published yet, so "
                     "these are not counted above.\n")
    if k == "go-toolchain":
        o.append("\nThe Go toolchain advisories concern `cmd/go`, the compiler and linker. They matter to the "
                 "build, not to the running server.\n")
    if k == "nixos-rebuild":
        ins = g.get("nixpkgs_inspected", [])
        o.append(f"\nnixpkgs repository advisories inspected: {len(ins)}. Matched on the title or package names "
                 "`nixos-rebuild` or `switch-to-configuration`: "
                 f"{sum(1 for i in ins if i[3])}. Mentioning it only in the description: "
                 f"{sum(1 for i in ins if (not i[3]) and i[4])}. No CVE.org or OSV record names nixos-rebuild.\n")
    if k == "docker-desktop":
        cs = g["win"]
        own = [c for c in cs if any((r.get("assigner") or "").lower() == "docker" for r in c["recs"])]
        o.append(f"\nDocker Desktop: {len(own)} of {len(cs)} CVEs were assigned by Docker's own CNA (the others are "
                 "components bundled in Docker Desktop, such as the Linux kernel). Publication date is the CVE.org "
                 "date; fix date is the Docker Desktop release that lists the fix.\n")
    return "\n".join(o)


SOURCES = [
    "GitHub Advisory Database REST API, list global advisories (parameters `ecosystem`, `published`, `type`): "
    "https://docs.github.com/en/rest/security-advisories/global-advisories",
    "GitHub repository security advisories API: "
    "https://docs.github.com/en/rest/security-advisories/repository-advisories",
    "OSV API (`/v1/query` with package and optional version): https://google.github.io/osv.dev/api/ , "
    "https://api.osv.dev/v1/query",
    "Go vulnerability database (also served through OSV, ecosystem Go, packages `stdlib` and `toolchain`): "
    "https://vuln.go.dev , https://pkg.go.dev/vuln/",
    "Go release history (dates of Go releases): https://go.dev/doc/devel/release",
    "Go module proxy (release dates of modules): https://proxy.golang.org",
    "npm registry (release times, latest version): https://registry.npmjs.org",
    "Maven Central (release timestamps, versions): https://search.maven.org/solrsearch/select , "
    "https://repo1.maven.org/maven2/",
    "PyPI JSON API: https://pypi.org/pypi/<name>/json",
    "Node.js vulnerability blog (security releases): https://nodejs.org/en/blog/vulnerability",
    "Node.js security policy: https://nodejs.org/en/security/",
    "Python security page: https://www.python.org/dev/security/",
    "PSF advisory database (CPython, OSV format): https://github.com/psf/advisory-database",
    "python.org release API: https://www.python.org/api/v2/downloads/release/",
    "CVE.org CVE Services records (CNA data, CVSS, affected versions): https://cveawg.mitre.org/api/cve/<CVE-ID>",
    "CppNix repository advisories: https://github.com/NixOS/nix/security/advisories",
    "nixpkgs repository advisories: https://github.com/NixOS/nixpkgs/security/advisories",
    "Lix blog (security announcements; Lix has no advisory index page): https://lix.systems/blog/",
    "Docker repository advisories: https://github.com/moby/moby/security/advisories , "
    "https://github.com/docker/compose/security/advisories , "
    "https://github.com/opencontainers/runc/security/advisories , "
    "https://github.com/containerd/containerd/security/advisories , "
    "https://github.com/moby/buildkit/security/advisories",
    "Docker security announcements: https://docs.docker.com/security/security-announcements/",
    "Docker Desktop release notes (fix versions and dates): https://docs.docker.com/desktop/release-notes/",
    "Project repositories checked for repository advisories: vektah/gqlparser, 99designs/gqlgen, graphql/graphiql, "
    "dotansimha/graphql-code-generator, getkin/kin-openapi, oapi-codegen/oapi-codegen, ogen-go/ogen, "
    "swagger-api/swagger-ui, openapi-ts/openapi-typescript, coreos/go-oidc, graphql/graphql-js, "
    "graphql-hive/graphql-yoga, hayes/pothos, fastify/fastify, vercel/next.js, graphql-java/graphql-java, "
    "spring-projects/spring-graphql, spring-projects/spring-boot, spring-projects/spring-framework, "
    "strawberry-graphql/strawberry, fastapi/fastapi, Kludex/starlette, Kludex/uvicorn.",
]
