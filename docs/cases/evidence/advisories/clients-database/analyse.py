#!/usr/bin/env python3
"""Helper for advisories.sh.  Usage: OUT=<dir> python3 -I analyse.py <deps|osv|vendor|build>

deps   : read packages.tsv, fetch npm/pub registry metadata, add direct dependencies.
osv    : POST https://api.osv.dev/v1/query for every package (follows next_page_token).
vendor : fetch the PostgreSQL, SQLite and MongoDB vendor pages, NVD data, MongoDB Jira.
build  : parse everything under raw/ and write the CSVs and the generated markdown.
Standard library only.
"""
import collections, csv, datetime, email.utils, gzip, html, json, os, re, statistics, subprocess, sys, time
import urllib.error, urllib.parse, urllib.request

OUT = os.environ["OUT"]
RAW = os.path.join(OUT, "raw")
START, END = os.environ.get("WINDOW_START", "2023-12-07"), os.environ.get("WINDOW_END", "2026-12-07")
KEEP = os.environ.get("KEEP_RAW") == "1"
UA = "area-advisory-research/1.0"
OSV_ECO = {"npm": "npm", "go": "Go", "maven": "Maven", "pub": "Pub"}
SEVS = ["critical", "high", "medium", "low", "unknown"]


# ---------------------------------------------------------------- helpers
def safe(s):
    return re.sub(r"[^A-Za-z0-9._-]", "_", s)


def http(url, data=None, method=None, headers=None, retries=5, timeout=120):
    """Return (status, headers, body). 404 and other 4xx are returned, not raised."""
    h = {"User-Agent": UA, "Accept-Encoding": "gzip"}
    h.update(headers or {})
    last = None
    for i in range(retries):
        try:
            req = urllib.request.Request(url, data=data, headers=h, method=method)
            with urllib.request.urlopen(req, timeout=timeout) as r:
                body = r.read()
                if r.headers.get("Content-Encoding") == "gzip":
                    body = gzip.decompress(body)
                return r.status, dict(r.headers), body
        except urllib.error.HTTPError as e:
            body = e.read()
            if e.code in (403, 429, 502, 503, 504):
                time.sleep(35 if "nvd.nist.gov" in url else 4 * (i + 1))
                last = e
                continue
            return e.code, dict(e.headers), body
        except Exception as e:  # network error: retry
            last = e
            time.sleep(4 * (i + 1))
    raise RuntimeError(f"giving up on {url}: {last}")


def wjson(path, obj):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w") as f:
        json.dump(obj, f)


def rjson(path):
    with open(path) as f:
        return json.load(f)


def wbytes(path, b):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "wb") as f:
        f.write(b)


def cached(path):
    return KEEP and os.path.exists(path) and os.path.getsize(path) > 0


def read_tsv(path):
    with open(path) as f:
        return list(csv.DictReader(f, delimiter="\t"))


def qual(score):
    """CVSS v3 qualitative rating (FIRST specification): 0.1-3.9 low, 4-6.9 medium, 7-8.9 high, 9-10 critical."""
    if not isinstance(score, (int, float)):  # the MongoDB page sometimes carries an empty list instead of a score
        return "unknown"
    s = float(score)
    if s >= 9.0:
        return "critical"
    if s >= 7.0:
        return "high"
    if s >= 4.0:
        return "medium"
    if s > 0:
        return "low"
    return "unknown"


def norm_sev(s):
    s = (s or "").lower()
    return {"moderate": "medium"}.get(s, s) if s in ("critical", "high", "medium", "moderate", "low") else "unknown"


def day(s):
    return s[:10] if s else None


def in_window(d):
    return d is not None and START <= d <= END


# ---------------------------------------------------------------- registries
def npm_doc(pkg):
    path = os.path.join(RAW, "npm", safe(pkg) + ".json")
    if os.path.exists(path):
        return rjson(path)
    st, _, body = http("https://registry.npmjs.org/" + pkg.replace("/", "%2F"))
    if st != 200:
        doc = {"name": pkg, "error": st, "time": {}, "dependencies": {}, "optionalDependencies": {}}
    else:
        d = json.loads(body)
        latest = d.get("dist-tags", {}).get("latest")
        v = d.get("versions", {}).get(latest, {})
        doc = {"name": pkg, "latest": latest, "latest_date": day(d.get("time", {}).get(latest)),
               "time": d.get("time", {}), "dependencies": v.get("dependencies", {}),
               "optionalDependencies": v.get("optionalDependencies", {})}
    wjson(path, doc)
    return doc


def pub_doc(pkg):
    path = os.path.join(RAW, "pub", safe(pkg) + ".json")
    if os.path.exists(path):
        return rjson(path)
    st, _, body = http("https://pub.dev/api/packages/" + urllib.parse.quote(pkg))
    if st != 200:
        doc = {"name": pkg, "error": st, "versions": {}, "dependencies": {}}
    else:
        d = json.loads(body)
        deps = d["latest"]["pubspec"].get("dependencies", {}) or {}
        keep = {k: v for k, v in deps.items() if k != "flutter" and not (isinstance(v, dict) and "sdk" in v)}
        doc = {"name": pkg, "latest": d["latest"]["version"], "latest_date": day(d["latest"].get("published")),
               "versions": {x["version"]: day(x.get("published")) for x in d["versions"]}, "dependencies": keep}
    wjson(path, doc)
    return doc


def maven_deps(pkg):
    """Compile/runtime dependencies of the latest release, read from the POMs on Maven Central.
    Kotlin Multiplatform roots have thin POMs, so the -jvm and -android variants are read too."""
    g, a = pkg.split(":")
    base = f"https://repo1.maven.org/maven2/{g.replace('.', '/')}"
    st, _, b = http(f"{base}/{a}/maven-metadata.xml")
    m = re.search(r"<release>([^<]+)</release>", b.decode()) if st == 200 else None
    if not m:
        return {"name": pkg, "error": st, "dependencies": {}}
    ver, deps = m.group(1), {}
    for art in (a, a + "-jvm", a + "-android"):
        st, _, b = http(f"{base}/{art}/{ver}/{art}-{ver}.pom")
        if st != 200:
            continue
        s = re.sub(r"<dependencyManagement>.*?</dependencyManagement>", "", b.decode(), flags=re.S)
        for blk in re.findall(r"<dependency>(.*?)</dependency>", s, flags=re.S):
            gid, aid = re.search(r"<groupId>([^<]+)", blk), re.search(r"<artifactId>([^<]+)", blk)
            sc = re.search(r"<scope>([^<]+)", blk)
            if gid and aid and (not sc or sc.group(1) in ("compile", "runtime")) and "<optional>true" not in blk:
                if f"{gid.group(1)}:{aid.group(1)}" != pkg:
                    deps[f"{gid.group(1)}:{aid.group(1)}"] = 1
    return {"name": pkg, "latest": ver, "latest_date": None, "dependencies": deps}


def go_deps(mod):
    """Direct requirements (no '// indirect') in go.mod of the latest release, via proxy.golang.org.
    These include test-only modules such as testify; go.mod does not say which."""
    st, _, b = http(f"https://proxy.golang.org/{go_escape(mod)}/@latest")
    if st != 200:
        return {"name": mod, "error": st, "dependencies": {}}
    j = json.loads(b)
    st, _, b = http(f"https://proxy.golang.org/{go_escape(mod)}/@v/{j['Version']}.mod")
    deps = {}
    if st == 200:
        block = False
        for ln in b.decode().splitlines():
            ln = ln.strip()
            if ln.startswith("require ("):
                block = True
                continue
            if block and ln == ")":
                block = False
                continue
            body = ln[len("require "):] if ln.startswith("require ") else (ln if block else None)
            if body and "// indirect" not in body and body.split()[0] != mod:
                deps[body.split()[0]] = body.split()[1] if len(body.split()) > 1 else ""
    return {"name": mod, "latest": j["Version"], "latest_date": day(j["Time"]), "dependencies": deps}


def cmd_deps():
    rows = read_tsv(os.path.join(OUT, "packages.tsv"))
    out, seen = [], {}
    meta = {}
    for r in rows:
        out.append({**r, "parents": ""})
        seen[(r["candidate"], r["ecosystem"], r["package"])] = out[-1]
    for r in rows:
        eco, pkg = r["ecosystem"], r["package"]
        if eco == "npm":
            doc = npm_doc(pkg)
            deps = {**doc["dependencies"], **doc["optionalDependencies"]}
        elif eco == "pub":
            doc = pub_doc(pkg)
            deps = doc["dependencies"]
        elif eco == "maven":
            doc = maven_deps(pkg)
            deps = doc["dependencies"]
        elif eco == "go":
            doc = go_deps(pkg)
            deps = doc["dependencies"]
        else:
            continue
        meta[f"{eco}:{pkg}"] = {"latest": doc.get("latest"), "latest_date": doc.get("latest_date"),
                                "deps": sorted(deps), "error": doc.get("error")}
        for d in sorted(deps):
            key = (r["candidate"], eco, d)
            if key in seen:
                if seen[key]["scope"] == "dep":
                    seen[key]["parents"] += "," + pkg
                continue
            scope = "derived" if (pkg == "vue-i18n" and d.startswith("@intlify/")) else "dep"
            row = {"case": r["case"], "candidate": r["candidate"], "ecosystem": eco, "package": d,
                   "scope": scope, "parents": pkg}
            out.append(row)
            seen[key] = row
    # @intlify/* is followed transitively (vue-i18n -> @intlify/core-base -> @intlify/message-compiler ...).
    queue = [r for r in out if r["scope"] == "derived"]
    while queue:
        r = queue.pop()
        deps = {**npm_doc(r["package"])["dependencies"], **npm_doc(r["package"])["optionalDependencies"]}
        for d in sorted(deps):
            key = (r["candidate"], "npm", d)
            if key in seen:
                continue
            row = {"case": r["case"], "candidate": r["candidate"], "ecosystem": "npm", "package": d,
                   "scope": "derived" if d.startswith("@intlify/") else "dep", "parents": r["package"]}
            out.append(row)
            seen[key] = row
            if row["scope"] == "derived":
                queue.append(row)
    # Hand-picked extras (extras.tsv), each with the reason it is there.
    for e in read_tsv(os.path.join(OUT, "extras.tsv")):
        key = (e["candidate"], e["ecosystem"], e["package"])
        if key not in seen:
            row = {"case": e["case"], "candidate": e["candidate"], "ecosystem": e["ecosystem"], "package": e["package"],
                   "scope": "dep", "parents": e["parents"]}
            out.append(row)
            seen[key] = row
    # Flutter and Dart SDK come from repository advisories, not from a registry.
    out.append({"case": "android", "candidate": "flutter", "ecosystem": "other", "package": "Flutter SDK",
                "scope": "requested", "parents": ""})
    out.append({"case": "android", "candidate": "flutter", "ecosystem": "other", "package": "Dart SDK",
                "scope": "dep", "parents": "Flutter SDK"})
    with open(os.path.join(RAW, "packages_all.tsv"), "w") as f:
        f.write("case\tcandidate\tecosystem\tpackage\tscope\tparents\n")
        for r in out:
            f.write("\t".join([r["case"], r["candidate"], r["ecosystem"], r["package"], r["scope"], r["parents"]]) + "\n")
    wjson(os.path.join(RAW, "deps_meta.json"), meta)
    print(f"deps: {len(rows)} requested, {len(out)} rows with dependencies", file=sys.stderr)


# ---------------------------------------------------------------- OSV
def cmd_osv():
    pk = sorted({(r["ecosystem"], r["package"]) for r in read_tsv(os.path.join(RAW, "packages_all.tsv"))
                 if r["ecosystem"] in OSV_ECO})
    for eco, pkg in pk:
        path = os.path.join(RAW, "osv", f"{eco}__{safe(pkg)}.json")
        if cached(path):
            continue
        vulns, token = [], None
        while True:
            body = {"package": {"name": pkg, "ecosystem": OSV_ECO[eco]}}
            if token:
                body["page_token"] = token
            st, _, b = http("https://api.osv.dev/v1/query", data=json.dumps(body).encode(),
                            headers={"Content-Type": "application/json"}, method="POST")
            if st != 200:
                raise RuntimeError(f"OSV {st} for {pkg}: {b[:200]}")
            d = json.loads(b)
            vulns += d.get("vulns", [])
            token = d.get("next_page_token")
            if not token:
                break
        wjson(path, {"package": pkg, "ecosystem": OSV_ECO[eco], "vulns": vulns})
    print(f"osv: {len(pk)} packages", file=sys.stderr)


# ---------------------------------------------------------------- vendor pages
def parse_pg(s):
    tb = s[s.find("<tbody>"):s.find("</tbody>")]
    out = []
    for r in re.findall(r"<tr>(.*?)</tr>", tb, flags=re.S):
        tds = re.findall(r"<td>(.*?)</td>", r, flags=re.S)
        text = lambda x: re.sub(r"\s+", " ", html.unescape(re.sub(r"<[^>]+>", " ", x))).strip()
        score = re.search(r">\s*([\d.]+)\s*</a>", tds[3])
        out.append({"id": re.search(r"(CVE-\d+-\d+)", tds[0]).group(1),
                    "ann": (re.search(r'href="(/about/news[^"]+)"', tds[0]) or [None, None])[1],
                    "affected": text(tds[1]), "fixed": text(tds[2]), "component": text(tds[3].split("<br")[0]),
                    "score": float(score.group(1)) if score else None,
                    "vector": (re.search(r'cvssvector">([^<]+)', tds[3]) or [None, ""])[1],
                    "desc": text(tds[4].split("<br")[0])})
    return out


def parse_sqlite(s):
    t = s[s.find('id="status_of_recent'):]
    out = []
    for blk in re.split(r"(?=<tr>)", t)[1:]:
        ids = re.findall(r"<a id='(CVE-[\d-]+)'", blk)
        tds = re.findall(r"<td[^>]*>(.*?)</td>", blk, flags=re.S)
        if not ids or len(tds) != 3:
            continue
        text = lambda x: re.sub(r"\s+", " ", html.unescape(re.sub(r"<[^>]+>", " ", x))).strip()
        fix = text(tds[1])
        ver = re.search(r"\d+\.\d+\.\d+(?:\.\d+)?", fix)
        dt = re.search(r"\((\d{4}-\d\d-\d\d)\)", fix)
        for i in ids:
            out.append({"id": i, "fix_text": fix, "fix_version": ver.group(0) if ver else None,
                        "fix_date": dt.group(1) if dt else None, "comment": text(tds[2])})
    return out


def parse_mongo(s):
    dec, objs = json.JSONDecoder(), {}
    for m in re.finditer(r'\{"webteam_meta":', s):
        try:
            o, _ = dec.raw_decode(s[m.start():])
        except ValueError:
            continue
        meta = o.get("webteam_meta") or {}  # alertId, score, affects, href, versions, date, title all live in here
        if meta.get("alertId"):  # notices without an alert id are skipped
            objs[meta["alertId"]] = meta
    return objs


def nvd_window_chunks():
    a = datetime.date.fromisoformat(START)
    b = datetime.date.fromisoformat(END)
    while a <= b:
        e = min(a + datetime.timedelta(days=118), b)
        yield a.isoformat() + "T00:00:00.000", e.isoformat() + "T23:59:59.999"
        a = e + datetime.timedelta(days=1)


def nvd(params):
    url = "https://services.nvd.nist.gov/rest/json/cves/2.0?" + urllib.parse.urlencode(params)
    time.sleep(6.5)  # unauthenticated limit: 5 requests per rolling 30 seconds
    st, _, b = http(url)
    if st != 200:
        raise RuntimeError(f"NVD {st} for {url}: {b[:200]}")
    return json.loads(b)


def cmd_vendor():
    v = os.path.join(RAW, "vendor")
    pages = {"postgresql_security.html": "https://www.postgresql.org/support/security/",
             "sqlite_cves.html": "https://www.sqlite.org/cves.html",
             "mongodb_alerts.html": "https://www.mongodb.com/resources/products/alerts"}
    for fn, url in pages.items():
        p = os.path.join(v, fn)
        if not cached(p):
            st, _, b = http(url)
            if st != 200:
                raise RuntimeError(f"{url}: {st}")
            wbytes(p, b)
    # PostgreSQL announcement dates
    pg = parse_pg(open(os.path.join(v, "postgresql_security.html")).read())
    for ann in sorted({r["ann"] for r in pg if r["ann"]}):
        p = os.path.join(v, "pg_ann", safe(ann) + ".html")
        if not cached(p):
            st, _, b = http("https://www.postgresql.org" + ann)
            wbytes(p, b if st == 200 else b"")
    # NVD: windowed CPE queries (cross-check and dates) for SQLite and MongoDB
    for name, cpe in (("sqlite", "cpe:2.3:a:sqlite:sqlite"), ("mongodb", "cpe:2.3:a:mongodb:mongodb")):
        for i, (a, b) in enumerate(nvd_window_chunks()):
            p = os.path.join(v, "nvd", f"{name}_win{i:02d}.json")
            if cached(p):
                continue
            vulns, idx = [], 0
            while True:
                d = nvd({"virtualMatchString": cpe, "pubStartDate": a, "pubEndDate": b, "startIndex": idx})
                vulns += d["vulnerabilities"]
                idx += d["resultsPerPage"]
                if idx >= d["totalResults"] or d["resultsPerPage"] == 0:
                    break
            wjson(p, {"cpe": cpe, "start": a, "end": b, "vulnerabilities": vulns})
    # NVD per-CVE for SQLite page CVEs that the windowed query did not return
    have = set()
    for fn in os.listdir(os.path.join(v, "nvd")):
        if fn.startswith("sqlite_win"):
            have |= {x["cve"]["id"] for x in rjson(os.path.join(v, "nvd", fn))["vulnerabilities"]}
    for r in parse_sqlite(open(os.path.join(v, "sqlite_cves.html")).read()):
        p = os.path.join(v, "nvd_cve", r["id"] + ".json")
        if r["id"] in have or cached(p):
            continue
        wjson(p, nvd({"cveId": r["id"]}))
    # MongoDB Jira: fix versions for the server alerts in the window
    mg = parse_mongo(open(os.path.join(v, "mongodb_alerts.html")).read())
    for cid, o in mg.items():
        if not mongo_kind(o) or not in_window(day(o["date"])):
            continue
        m = re.search(r"jira\.mongodb\.org/browse/(%s-\d+)" % JIRA_PROJECT[mongo_kind(o)], o.get("href") or "")
        if not m:  # the link points at another project (a driver, Compass...): its fix versions are not the server's
            continue
        p = os.path.join(v, "jira", m.group(1) + ".json")
        if cached(p):
            continue
        st, _, b = http(f"https://jira.mongodb.org/rest/api/2/issue/{m.group(1)}?fields=fixVersions,resolutiondate,created")
        wjson(p, {"status": st, "body": json.loads(b) if st == 200 else None})
    print("vendor: done", file=sys.stderr)


def mongo_kind(o):
    a = o.get("affects", "").strip().lower()
    if a in ("mongodb server", "mongodb", "server"):
        return "server"
    if a in ("go driver", "mongodb go driver"):
        return "godriver"
    return None


JIRA_PROJECT = {"server": "SERVER", "godriver": "GODRIVER"}
MONGO_PKG = {"server": "MongoDB server", "godriver": "MongoDB Go driver (vendor page)"}


# ---------------------------------------------------------------- release dates
def go_escape(m):
    return re.sub(r"[A-Z]", lambda x: "!" + x.group(0).lower(), m)


def release_date(eco, pkg, ver):
    """Date (YYYY-MM-DD) on which `ver` of `pkg` was published, or None. Cached under raw/releases."""
    p = os.path.join(RAW, "releases", f"{eco}__{safe(pkg)}__{safe(ver)}.json")
    if os.path.exists(p):
        return rjson(p)["date"]
    d = None
    try:
        if eco == "npm":
            d = day(npm_doc(pkg)["time"].get(ver))
        elif eco == "pub":
            d = pub_doc(pkg)["versions"].get(ver)
        elif eco == "go":
            v = ver if ver.startswith("v") else "v" + ver
            st, _, b = http(f"https://proxy.golang.org/{go_escape(pkg)}/@v/{v}.info")
            d = day(json.loads(b)["Time"]) if st == 200 else None
        elif eco == "maven":
            g, a = pkg.split(":")
            url = f"https://repo1.maven.org/maven2/{g.replace('.', '/')}/{a}/{ver}/{a}-{ver}.pom"
            st, h, _ = http(url, method="HEAD")
            lm = {k.lower(): x for k, x in h.items()}.get("last-modified")
            d = email.utils.parsedate_to_datetime(lm).date().isoformat() if st == 200 and lm else None
        elif eco == "other":  # Flutter SDK tag on GitHub
            r = subprocess.run(["gh", "api", f"/repos/flutter/flutter/git/ref/tags/{ver}"], capture_output=True, text=True)
            if r.returncode == 0:
                o = json.loads(r.stdout)["object"]
                path = "tags" if o["type"] == "tag" else "commits"
                r2 = subprocess.run(["gh", "api", f"/repos/flutter/flutter/git/{path}/{o['sha']}"], capture_output=True, text=True)
                if r2.returncode == 0:
                    j = json.loads(r2.stdout)
                    d = day((j.get("tagger") or j.get("committer"))["date"])
    except Exception as e:  # keep going; unknown is reported as unknown
        print(f"release lookup failed {eco} {pkg} {ver}: {e}", file=sys.stderr)
    wjson(p, {"date": d})
    return d


# ---------------------------------------------------------------- build
def ddiff(a, b):
    return (datetime.date.fromisoformat(a) - datetime.date.fromisoformat(b)).days


def make_row(**kw):
    base = dict(package="", ecosystem="", id="", ids=set(), aliases="", severity="unknown", published=None,
                patched=[], status="unknown", first_fix_date=None, first_fix_version=None, raw_days=None,
                days_to_fix=None, source="", severity_note="", summary="", url="", notes="", in_window=False,
                ranges=[], latest="", hits_latest_line="n/a")
    base.update(kw)
    return base


def fill_fix(row, dates):
    """dates: list of (date, version) for patched versions. first patched release = earliest date."""
    dates = [x for x in dates if x[0]]
    if dates and row["published"]:
        d, v = min(dates)
        row["first_fix_date"], row["first_fix_version"] = d, v
        row["raw_days"] = ddiff(d, row["published"])
        row["days_to_fix"] = max(0, row["raw_days"])


def ghsa_rows(eco, pkg):
    path = os.path.join(RAW, "ghsa", f"{eco}__{safe(pkg)}.json")
    pages = rjson(path)
    adv = [a for p in pages for a in p]
    rows, withdrawn = [], 0
    for a in adv:
        if a.get("withdrawn_at"):
            withdrawn += 1
            continue
        vs = [x for x in a["vulnerabilities"] if x.get("package") and x["package"]["name"] == pkg
              and x["package"]["ecosystem"].lower() == eco]
        if not vs:
            continue
        patched = [x["first_patched_version"] for x in vs if x.get("first_patched_version")]
        status = "fixed" if len(patched) == len(vs) else ("partial" if patched else "unfixed")
        ids = {a["ghsa_id"]} | {i["value"] for i in a.get("identifiers", [])} | ({a["cve_id"]} if a.get("cve_id") else set())
        r = make_row(package=pkg, ecosystem=eco, id=a["ghsa_id"], ids=ids, severity=norm_sev(a.get("severity")),
                     published=day(a["published_at"]), patched=sorted(set(patched)), status=status,
                     source="ghsa", summary=a["summary"], url=a["html_url"],
                     notes="ranges: " + " | ".join(f"{x['vulnerable_version_range']}->{x.get('first_patched_version') or 'none'}" for x in vs))
        r["_cwes"] = [c["cwe_id"] for c in a.get("cwes", [])]
        r["ranges"] = [x["vulnerable_version_range"] for x in vs]
        rows.append(r)
    return rows, withdrawn


def osv_rows(eco, pkg, ghsa):
    path = os.path.join(RAW, "osv", f"{eco}__{safe(pkg)}.json")
    if not os.path.exists(path):
        return [], 0, 0
    vulns = rjson(path)["vulns"]
    only, matched, skipped = [], 0, 0
    for v in vulns:
        if v["id"].startswith("MAL-") or v.get("withdrawn"):
            skipped += 1
            continue
        ids = {v["id"]} | set(v.get("aliases", []))
        hit = [g for g in ghsa if g["ids"] & ids]
        if hit:
            matched += 1
            for g in hit:
                g["ids"] |= ids
                g["osv"] = True
            continue
        aff = [a for a in v.get("affected", []) if a.get("package", {}).get("name") == pkg]
        fixed, open_ranges, ranges = [], 0, []
        for a in aff:
            for rg in a.get("ranges", []):
                fx = [e["fixed"] for e in rg.get("events", []) if "fixed" in e]
                fixed += fx
                if not fx:
                    open_ranges += 1
                lo = None
                for e in rg.get("events", []):  # OSV events -> "a, < b" style ranges
                    if "introduced" in e:
                        lo = e["introduced"]
                    elif lo is not None and ("fixed" in e or "last_affected" in e):
                        op, hi = ("<", e["fixed"]) if "fixed" in e else ("<=", e["last_affected"])
                        ranges.append((f">= {lo}, " if lo != "0" else "") + f"{op} {hi}")
                        lo = None
                if lo is not None:
                    ranges.append(f">= {lo}" if lo != "0" else ">= 0")
        status = "fixed" if fixed and not open_ranges else ("partial" if fixed else "unfixed")
        sev = norm_sev((v.get("database_specific") or {}).get("severity"))
        only.append(make_row(package=pkg, ecosystem=eco, id=v["id"], ids=ids, severity=sev, published=day(v.get("published")),
                             patched=sorted(set(fixed)), status=status, source="osv-only",
                             summary=v.get("summary") or (v.get("details") or "")[:160],
                             url="https://osv.dev/vulnerability/" + v["id"],
                             severity_note="" if sev != "unknown" else "no severity in OSV record"))
        only[-1]["ranges"] = ranges
        only[-1]["notes"] = "ranges: " + " | ".join(ranges)
    return only, matched, skipped


# ---- does an advisory touch the latest release line (major, or minor for 0.x)?
def vkey(v):
    m = re.match(r"^[vV]?(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:\.\d+)*(?:-([0-9A-Za-z.-]+))?(?:\+.*)?$", v.strip())
    if not m:
        return None
    pre = m.group(4)
    return (int(m.group(1)), int(m.group(2) or 0), int(m.group(3) or 0), 0 if pre else 1,
            tuple((0, int(x), "") if x.isdigit() else (1, 0, x) for x in pre.split(".")) if pre else ())


def parse_range(s):
    lo, loi, hi, hii = None, True, None, True
    for tok in s.split(","):
        m = re.match(r"^(>=|<=|>|<|=)?\s*(\S+)$", tok.strip())
        k = vkey(m.group(2)) if m else None
        if k is None:
            return None
        op = m.group(1) or "="
        if op == "=":
            lo, loi, hi, hii = k, True, k, True
        elif op in (">", ">="):
            lo, loi = k, op == ">="
        else:
            hi, hii = k, op == "<="
    return lo, loi, hi, hii


def line_bounds(latest):
    k = vkey(latest) if latest else None
    if not k:
        return None
    # The line starts at its first stable release (so 3.0.0-alpha.0 belongs to no line) and ends before the
    # first pre-release of the next one.
    if k[0] == 0:
        return (0, k[1], 0, 1, ()), (0, k[1] + 1, 0, 0, ())
    return (k[0], 0, 0, 1, ()), (k[0] + 1, 0, 0, 0, ())


def latest_of(eco, pkg):
    p = os.path.join(RAW, "latest", f"{eco}__{safe(pkg)}.json")
    if os.path.exists(p):
        return rjson(p)["latest"]
    v = None
    try:
        if eco == "npm":
            v = npm_doc(pkg).get("latest")
        elif eco == "pub":
            v = pub_doc(pkg).get("latest")
        elif eco == "go":
            st, _, b = http(f"https://proxy.golang.org/{go_escape(pkg)}/@latest")
            v = json.loads(b)["Version"] if st == 200 else None
        elif eco == "maven":
            g, a = pkg.split(":")
            st, _, b = http(f"https://repo1.maven.org/maven2/{g.replace('.', '/')}/{a}/maven-metadata.xml")
            m = re.search(r"<release>([^<]+)</release>", b.decode()) if st == 200 else None
            v = m.group(1) if m else None
    except Exception as e:
        print(f"latest lookup failed {eco} {pkg}: {e}", file=sys.stderr)
    wjson(p, {"latest": v})
    return v


def finish_applies(r):
    """hits_latest_line: yes / no / unknown. 'yes' when a vulnerable range overlaps the latest major line."""
    r["latest"] = latest_of(r["ecosystem"], r["package"])
    lb = line_bounds(r["latest"])
    rs = [parse_range(x) for x in r.get("ranges", [])] if r.get("ranges") else []
    if not lb or not rs or any(x is None for x in rs):
        r["hits_latest_line"] = "unknown"
        return
    lo_l, hi_l = lb
    hit = any((x[0] is None or x[0] < hi_l) and (x[2] is None or x[2] > lo_l or (x[2] == lo_l and x[3])) for x in rs)
    r["hits_latest_line"] = "yes" if hit else "no"


def finish_dates(r):
    pk = r["ecosystem"], r["package"]
    # only look up release dates when the row could matter: always for in-window rows, also for all rows of small ecosystems
    if r["patched"] and (r["in_window"] or pk[0] in ("go", "maven", "pub", "npm")):
        fill_fix(r, [(release_date(pk[0], pk[1], v), v) for v in r["patched"]])


def build_vendor(rows):
    v = os.path.join(RAW, "vendor")
    # PostgreSQL
    pg = parse_pg(open(os.path.join(v, "postgresql_security.html")).read())
    for x in pg:
        ap = os.path.join(v, "pg_ann", safe(x["ann"]) + ".html") if x["ann"] else None
        m = re.search(r"Posted on <strong>(\d{4}-\d\d-\d\d)", open(ap).read()) if ap and os.path.exists(ap) else None
        pub = m.group(1) if m else None
        r = make_row(package="PostgreSQL server", ecosystem="vendor-page", id=x["id"], ids={x["id"]},
                     severity=qual(x["score"]), published=pub, patched=[s.strip() for s in x["fixed"].split(",") if s.strip()],
                     source="postgresql.org/support/security", summary=x["desc"],
                     url=f"https://www.postgresql.org/support/security/{x['id']}/",
                     severity_note=f"CVSS v3 base score {x['score']} on the vendor page, mapped with the FIRST scale",
                     notes=f"component: {x['component']}; affected majors: {x['affected']}")
        r["status"] = "fixed" if r["patched"] else "unfixed"
        if pub:  # security fixes ship in the minor release announced on that date
            r["first_fix_date"], r["first_fix_version"], r["raw_days"], r["days_to_fix"] = pub, "same announcement", 0, 0
        r["_component"] = x["component"]
        rows.append(r)
    # SQLite
    sq = parse_sqlite(open(os.path.join(v, "sqlite_cves.html")).read())
    nvd_by = {}
    for fn in sorted(os.listdir(os.path.join(v, "nvd"))):
        for x in rjson(os.path.join(v, "nvd", fn))["vulnerabilities"]:
            nvd_by.setdefault(x["cve"]["id"], x["cve"])
    for fn in sorted(os.listdir(os.path.join(v, "nvd_cve"))) if os.path.isdir(os.path.join(v, "nvd_cve")) else []:
        for x in rjson(os.path.join(v, "nvd_cve", fn))["vulnerabilities"]:
            nvd_by.setdefault(x["cve"]["id"], x["cve"])
    for x in sq:
        c = nvd_by.get(x["id"])
        if not c:
            rows.append(make_row(package="SQLite", ecosystem="vendor-page", id=x["id"], ids={x["id"]}, source="sqlite.org/cves",
                                 notes="not found in NVD; published date unknown", summary=x["comment"][:200]))
            continue
        if c.get("vulnStatus") == "Rejected":
            continue
        sev, score, src = nvd_sev(c)
        r = make_row(package="SQLite", ecosystem="vendor-page", id=x["id"], ids={x["id"]}, severity=sev,
                     published=day(c["published"]), patched=[x["fix_version"]] if x["fix_version"] else [],
                     source="sqlite.org/cves + NVD", summary=x["comment"][:200], url="https://nvd.nist.gov/vuln/detail/" + x["id"],
                     severity_note=f"{src} {score}", notes=("disputed in NVD; " if "disputed" in c.get("cveTags", []) else "") +
                     f"NVD status {c.get('vulnStatus')}; fix text: {x['fix_text']}")
        r["status"] = "fixed" if x["fix_version"] else "unfixed"
        fill_fix(r, [(x["fix_date"], x["fix_version"])])
        rows.append(r)
    # MongoDB server
    mg = parse_mongo(open(os.path.join(v, "mongodb_alerts.html")).read())
    for cid, o in mg.items():
        if not cid.startswith("CVE-") or not mongo_kind(o):
            continue
        pub = day(o["date"])
        r = make_row(package=MONGO_PKG[mongo_kind(o)], ecosystem="vendor-page", id=cid, ids={cid}, severity=qual(o.get("score")),
                     published=pub, source="mongodb.com/resources/products/alerts + Jira", summary=o["title"].strip(),
                     url=o.get("href") or "", severity_note=f"score {o.get('score')} on the vendor page (CVSS version not stated), mapped with the FIRST scale",
                     notes="affected: " + "; ".join(o.get("versions", [])))
        m = re.search(r"browse/(%s-\d+)" % JIRA_PROJECT[mongo_kind(o)], o.get("href") or "")
        jp = os.path.join(v, "jira", (m.group(1) if m else "x") + ".json")
        if in_window(pub) and m and os.path.exists(jp):
            j = rjson(jp)
            fvs = [] if j["status"] != 200 else [f for f in j["body"]["fields"]["fixVersions"] if not re.search(r"rc|alpha|beta", f["name"], re.I)]
            fvs = [f for f in fvs if f.get("releaseDate")]
            if fvs:
                r["patched"] = [f["name"] for f in fvs]
                r["status"] = "fixed"
                fill_fix(r, [(f["releaseDate"], f["name"]) for f in fvs])
                r["notes"] += f"; fix versions from Jira {m.group(1)} (release candidates excluded)"
            else:
                r["notes"] += f"; no usable Jira fix versions ({m.group(1)}, HTTP {j['status']})"
        elif in_window(pub):
            r["notes"] += f"; the page links no {JIRA_PROJECT[mongo_kind(o)]} Jira ticket ({o.get('href') or 'no link'}), so the fix release is unknown"
        rows.append(r)
    return pg, sq, mg, nvd_by


def nvd_sev(c):
    m = c.get("metrics", {})
    for key, label in (("cvssMetricV31", "CVSS 3.1"), ("cvssMetricV30", "CVSS 3.0"), ("cvssMetricV40", "CVSS 4.0"), ("cvssMetricV2", "CVSS 2.0")):
        L = m.get(key)
        if L:
            x = ([y for y in L if y.get("type") == "Primary"] or L)[0]
            d = x["cvssData"]
            sev = norm_sev(d.get("baseSeverity") or x.get("baseSeverity"))
            return sev, d["baseScore"], f"NVD {label} ({x['type']}, {x['source']})"
    return "unknown", None, "no CVSS metric in NVD"


def flutter_rows():
    rows = []
    for repo in ("flutter/flutter", "dart-lang/sdk"):
        p = os.path.join(RAW, "repo_advisories", repo.replace("/", "__") + ".json")
        for a in [x for pg in rjson(p) for x in pg]:
            for name in ("Flutter SDK", "Dart SDK"):
                vs = [x for x in a["vulnerabilities"] if (x.get("package") or {}).get("name") == name]
                if not vs:
                    continue
                patched = [s.strip() for x in vs for s in (x.get("patched_versions") or "").split(",") if s.strip()]
                status = "fixed" if patched and all(x.get("patched_versions") for x in vs) else ("partial" if patched else "unfixed")
                r = make_row(package=name, ecosystem="other", id=a["ghsa_id"], ids={a["ghsa_id"]} | ({a["cve_id"]} if a.get("cve_id") else set()),
                             severity=norm_sev(a.get("severity")), published=day(a["published_at"]), patched=patched, status=status,
                             source=f"repo advisory {repo}", summary=a["summary"], url=a["html_url"],
                             notes="ranges: " + " | ".join(f"{x['vulnerable_version_range']}->{x.get('patched_versions') or 'none'}" for x in vs))
                if name == "Flutter SDK" and in_window(r["published"]):
                    fill_fix(r, [(release_date("other", name, v), v) for v in patched if re.match(r"^\d+\.\d+\.\d+", v)])
                rows.append(r)
    return rows


def pkg_match(eco, name, pkg):
    """Does an advisory's package name denote our package? Go: also its sub-packages, but not another /vN module."""
    if not name:
        return False
    name = name.strip()  # some advisories carry a leading space in the package name
    if name == pkg:
        return True
    return eco == "go" and name.startswith(pkg + "/") and not re.match(r"^v\d+(/|$)", name[len(pkg) + 1:])


def repo_rows(rows, packages):
    """Repository security advisories (repos.tsv) that no package query found. Added to `rows`; returns a log."""
    known = set()
    for r in rows:
        known |= r["ids"]
    log = []
    for e in read_tsv(os.path.join(OUT, "repos.tsv")):
        p = os.path.join(RAW, "repo_advisories", e["repo"].replace("/", "__") + ".json")
        advs = [a for pg_ in rjson(p) for a in pg_] if os.path.exists(p) else []
        advs = [a for a in advs if not a.get("withdrawn_at")]
        win = [a for a in advs if in_window(day(a["published_at"]))]
        added = []
        for a in win:
            ids = {a["ghsa_id"]} | ({a["cve_id"]} if a.get("cve_id") else set())
            if ids & known:
                continue
            vs = a.get("vulnerabilities") or []
            # One row per requested package that the advisory names; otherwise the repository's main package.
            groups = [(pk, [v for v in vs if pkg_match(e["ecosystem"], (v.get("package") or {}).get("name"), pk)])
                      for (eco, pk) in sorted(packages) if eco == e["ecosystem"]]
            groups = [(pk, g) for pk, g in groups if g] or [(e["package"], vs)]
            for pk, g in groups:
                patched = [x.strip() for v in g for x in (v.get("patched_versions") or "").split(",") if x.strip()]
                status = "unknown" if not g else ("fixed" if patched and all(v.get("patched_versions") for v in g) else ("partial" if patched else "unfixed"))
                r = make_row(package=pk, ecosystem=e["ecosystem"], id=a["ghsa_id"], ids=set(ids), severity=norm_sev(a.get("severity")),
                             published=day(a["published_at"]), patched=sorted(set(patched)), status=status,
                             source=f"repo advisory {e['repo']} (no package mapping)", summary=a["summary"], url=a["html_url"],
                             notes=("advisory fields: " + "; ".join(f"{(v.get('package') or {}).get('name')} {v.get('vulnerable_version_range')} -> {v.get('patched_versions') or 'none'}" for v in g)) if g else "the advisory lists no package or version")
                r["ranges"] = [v["vulnerable_version_range"] for v in g if v.get("vulnerable_version_range")]
                r["in_window"] = True
                ok = [v for v in patched if re.match(r"^\d+\.\d+\.\d+", v)]
                if ok:
                    fill_fix(r, [(release_date(e["ecosystem"], pk, v), v) for v in ok])
                finish_applies(r)
                rows.append(r)
            known |= ids
            added.append(a["ghsa_id"])
        log.append((e["repo"], e["package"], len(advs), len(win), len(win) - len(added), added))
    return log


def cmd_build():
    pk = read_tsv(os.path.join(RAW, "packages_all.tsv"))
    cand_of = collections.defaultdict(list)  # (eco,pkg) -> [(case,cand,scope,parents)]
    for r in pk:
        cand_of[(r["ecosystem"], r["package"])].append((r["case"], r["candidate"], r["scope"], r["parents"]))
    rows, log = [], collections.defaultdict(dict)
    for (eco, pkg) in sorted(cand_of):
        if eco == "other":
            continue
        g, wd = ghsa_rows(eco, pkg)
        o, matched, skipped = osv_rows(eco, pkg, g)
        log[(eco, pkg)] = {"ghsa_total": len(g), "withdrawn": wd, "osv_only": len(o), "osv_matched": matched, "osv_skipped": skipped}
        for r in g + o:
            r["in_window"] = in_window(r["published"])
            finish_dates(r)
            finish_applies(r)
        rows += g + o
    repo_log = repo_rows(rows, set(cand_of))
    fr = flutter_rows()
    for r in fr:
        r["in_window"] = in_window(r["published"])
    rows += fr
    cand_of[("other", "Flutter SDK")] = [("android", "flutter", "requested", "")]
    cand_of[("other", "Dart SDK")] = [("android", "flutter", "dep", "Flutter SDK")]
    first_vendor = len(rows)
    pg, sq, mg, nvd_by = build_vendor(rows)
    for r in rows[first_vendor:]:
        r["in_window"] = in_window(r["published"])
    for p, c in (("PostgreSQL server", "postgresql"), ("SQLite", "sqlite"), ("MongoDB server", "mongodb"),
                 ("MongoDB Go driver (vendor page)", "mongodb")):
        cand_of[("vendor-page", p)] = [("db", c, "requested", "")]

    # clusters of aliases
    parent = {}
    def find(x):
        parent.setdefault(x, x)
        while parent[x] != x:
            parent[x] = parent[parent[x]]
            x = parent[x]
        return x
    for r in rows:
        for i in r["ids"]:
            parent[find(i)] = find(next(iter(r["ids"])))
    for r in rows:
        r["cluster"] = find(next(iter(r["ids"])))
    # severity inheritance inside a cluster (OSV-only records that alias a rated GHSA)
    best = {}
    for r in rows:
        if r["severity"] != "unknown":
            best.setdefault(r["cluster"], r["severity"])
    for r in rows:
        if r["severity"] == "unknown" and r["cluster"] in best:
            r["severity"] = best[r["cluster"]]
            r["severity_note"] = "inherited from an aliased record"
    # aliases text
    for r in rows:
        r["aliases"] = ";".join(sorted(r["ids"] - {r["id"]}))
        c = cand_of[(r["ecosystem"], r["package"])]
        r["case"] = ";".join(sorted({x[0] for x in c}))
        r["candidates"] = ";".join(sorted({x[1] for x in c}))
        r["scope"] = ";".join(sorted({x[2] for x in c}))
    rows.sort(key=lambda r: (r["case"], r["candidates"], r["package"], r["published"] or "", r["id"]))

    cols = ["package", "ecosystem", "id", "aliases", "severity", "published", "patched_versions", "days_to_fix", "status",
            "first_fix_date", "first_fix_version", "days_fix_minus_published", "case", "candidates", "scope", "source",
            "latest_release", "hits_latest_line", "severity_note", "summary", "url", "notes"]
    def line(r):
        return [r["package"], r["ecosystem"], r["id"], r["aliases"], r["severity"], r["published"] or "",
                ";".join(r["patched"]), "" if r["days_to_fix"] is None else r["days_to_fix"], r["status"],
                r["first_fix_date"] or "", r["first_fix_version"] or "", "" if r["raw_days"] is None else r["raw_days"],
                r["case"], r["candidates"], r["scope"], r["source"], r["latest"] or "", r["hits_latest_line"],
                r["severity_note"], r["summary"], r["url"], r["notes"]]
    for fn, sel in (("advisories.csv", [r for r in rows if r["in_window"]]), ("advisories_all_time.csv", rows)):
        with open(os.path.join(OUT, fn), "w", newline="") as f:
            w = csv.writer(f)
            w.writerow(cols)
            for r in sel:
                w.writerow(line(r))

    write_tables(rows, pk, cand_of, log, pg, sq, mg, nvd_by, repo_log)


def cnt(rs):
    c = collections.Counter(r["severity"] for r in rs)
    return [c.get(s, 0) for s in SEVS]


def dist(rs):
    """Distinct advisories (alias clusters). Status: unfixed if all unfixed, fixed if all fixed, else partial."""
    cl = collections.defaultdict(list)
    for r in rs:
        cl[r["cluster"]].append(r)
    out = []
    for k, g in cl.items():
        sevs = [r["severity"] for r in g]
        sev = next((s for s in SEVS if s in sevs), "unknown")
        st = {r["status"] for r in g}
        status = st.pop() if len(st) == 1 else "partial"
        hs = {r["hits_latest_line"] for r in g}
        hits = "yes" if "yes" in hs else ("unknown" if "unknown" in hs else ("no" if "no" in hs else "n/a"))
        out.append({"severity": sev, "status": status, "hits": hits, "id": sorted(g, key=lambda r: not r["id"].startswith("GHSA"))[0]["id"],
                    "cluster": k})
    return out


def notable_cell(w):
    ch = [r for r in w if r["severity"] in ("critical", "high")]
    crit = [r["id"] for r in w if r["severity"] == "critical"]
    if not ch:
        return "none critical or high"
    return f"{len(ch)} critical or high" + (f"; critical: {', '.join(crit[:5])}{' ...' if len(crit) > 5 else ''}" if crit else "")


def hitstat(items, key="hits_latest_line"):
    c = collections.Counter(x[key] for x in items)
    if set(c) <= {"n/a"}:
        return "n/a"
    return f"{c.get('yes', 0)} / {c.get('no', 0)} / {c.get('unknown', 0)}"


def daystat(rs):
    d = [r["days_to_fix"] for r in rs if r["days_to_fix"] is not None]
    if not d:
        return "n/a"
    late = sum(1 for x in d if x > 0)
    return f"{statistics.median(d):g} / {max(d)} (n={len(d)}, {late} fixed after publication)"


def write_tables(rows, pk, cand_of, log, pg, sq, mg, nvd_by, repo_log):
    md = []
    P = md.append
    P(f"<!-- generated by advisories.sh on {os.environ.get('RUN_DATE', '?')}; window {START}..{END} -->\n")
    P("Column guide. Counts are advisories published inside the window, by the advisory's own publication date (UTC). "
      "**No patch**: no vulnerable range has a patched version. **Part patched**: some ranges have one, some do not (usually old branches). "
      "**Fix unknown**: the vendor page does not let us tell. **Latest line**: how many advisories (yes / no / unknown) have a vulnerable range that overlaps the major line of the latest release "
      "(minor line for 0.x); 'n/a' for vendor pages. **Days to fix**: advisory publication to the release date of the earliest patched version, "
      "floored at 0 (the fix usually came first); median / max, n = advisories with a measurable date. "
      "**All time**: the same package, no window.\n")
    cases = [("web", "Case 1: web client", ["vue3", "solid", "svelte5", "common"]),
             ("android", "Case 2: Android client", ["capacitor", "flutter", "react-native", "kmp"]),
             ("db", "Case 3: database", ["postgresql", "sqlite", "mongodb"])]
    summary = {}
    hdr = "| Package | Critical | High | Medium | Low | Unknown | Total | No patch | Part patched | Fix unknown | Latest line: yes / no / unknown | Days to fix: median / max | All time | Notable |\n|---|--:|--:|--:|--:|--:|--:|--:|--:|--:|--|--|--:|--|"
    for case, title, cands in cases:
        P(f"## {title}\n")
        for cand in cands:
            members = [(e, p, sc, par) for (e, p), L in cand_of.items() for (c, cd, sc, par) in L if c == case and cd == cand]
            req = sorted([m for m in members if m[2] in ("requested", "derived")], key=lambda m: (m[2] != "requested", m[1]))
            deps = sorted([m for m in members if m[2] == "dep"], key=lambda m: m[1])
            P(f"### {cand}\n")
            P(hdr)
            allw = []
            for e, p, sc, par in req:
                rs = [r for r in rows if r["ecosystem"] == e and r["package"] == p]
                w = [r for r in rs if r["in_window"]]
                allw += w
                c = cnt(w)
                P(f"| `{p}` ({e}{', pulled in' if sc == 'derived' else ''}) | " + " | ".join(map(str, c)) +
                  f" | {len(w)} | {sum(r['status'] == 'unfixed' for r in w)} | {sum(r['status'] == 'partial' for r in w)} | {sum(r['status'] == 'unknown' for r in w)} | {hitstat(w)} | {daystat(w)} | {len(rs)} | {notable_cell(w)} |")
            def summ(label, w):
                d = dist(w)
                dc = collections.Counter(x["severity"] for x in d)
                P(f"| **{label}** | " + " | ".join(str(dc.get(s, 0)) for s in SEVS) +
                  f" | **{len(d)}** | {sum(x['status'] == 'unfixed' for x in d)} | {sum(x['status'] == 'partial' for x in d)} | {sum(x['status'] == 'unknown' for x in d)} | {hitstat(d, 'hits')} | {daystat(w)} | | |")
                return {"distinct": len(d), "by_severity": {s: dc.get(s, 0) for s in SEVS},
                        "no_patch": sum(x["status"] == "unfixed" for x in d),
                        "part_patched": sum(x["status"] == "partial" for x in d),
                        "fix_unknown": sum(x["status"] == "unknown" for x in d),
                        "hits_latest_line": sum(x["hits"] in ("yes", "unknown") for x in d),
                        "hits_latest_line_crit_high": sum(x["hits"] in ("yes", "unknown") and x["severity"] in ("critical", "high") for x in d)}
            if case == "db":  # server and Go drivers are different things: show them apart, then together
                servers = [r for r in allw if r["ecosystem"] == "vendor-page" and "Go driver" not in r["package"]]
                drivers = [r for r in allw if r not in servers]
                summary[f"{case}/{cand}/server"] = summ(f"{cand}: server only", servers)
                summary[f"{case}/{cand}/drivers"] = summ(f"{cand}: Go drivers only (module queries, repository listing, vendor page)", drivers)
            summary[f"{case}/{cand}"] = summ(f"{cand}: distinct advisories, listed packages", allw)
            ids = []
            for e, p, sc, par in req:
                w = [r for r in rows if r["ecosystem"] == e and r["package"] == p and r["in_window"]]
                if w:
                    ids.append(f"- `{p}`: " + ", ".join(f"{r['id']} ({r['severity']}{'' if r['status']=='fixed' else ', '+r['status']}{', older line only' if r['hits_latest_line']=='no' else ''})" for r in w))
            P("\nIDs in the window:\n" + ("\n".join(ids) if ids else "- none") + "\n")
            if deps:
                dw = [r for r in rows if r["in_window"] and any((r["ecosystem"], r["package"]) == (e, p) for e, p, sc, par in deps)]
                dd = dist(dw)
                dcn = collections.Counter(x["severity"] for x in dd)
                P(f"Extra, direct runtime dependencies of the latest releases ({len(deps)} packages): {len(dd)} distinct advisories in the window "
                  f"(critical {dcn.get('critical',0)}, high {dcn.get('high',0)}, medium {dcn.get('medium',0)}, low {dcn.get('low',0)}, unknown {dcn.get('unknown',0)}; "
                  f"no patch {sum(x['status']=='unfixed' for x in dd)}, part patched {sum(x['status']=='partial' for x in dd)}).\n")
                summary[f"{case}/{cand}"]["deps_distinct"] = len(dd)
                summary[f"{case}/{cand}"]["deps_packages"] = len(deps)
                byp = collections.defaultdict(list)
                for r in dw:
                    byp[r["package"]].append(r)
                if byp:
                    P("| Dependency | Pulled in by | Advisories in the window (severity, status) |\n|---|---|---|")
                    for p in sorted(byp):
                        par = next(m[3] for m in deps if m[1] == p)
                        P(f"| `{p}` | {', '.join(sorted(set(par.strip(',').split(','))))} | " +
                          ", ".join(f"{r['id']} ({r['severity']}{'' if r['status']=='fixed' else ', '+r['status']})" for r in byp[p]) + " |")
                    P("")
        P("")

    P("## Latest releases used for the 'latest line' test\n")
    P("| Package | Latest release seen | Source |\n|---|---|---|")
    for (e, p) in sorted(cand_of):
        if e in ("npm", "pub", "go", "maven") and any(sc in ("requested", "derived") for (_, _, sc, _) in cand_of[(e, p)]):
            P(f"| `{p}` ({e}) | {latest_of(e, p) or 'unknown'} | {({'npm': 'registry.npmjs.org dist-tag latest', 'pub': 'pub.dev API latest', 'go': 'proxy.golang.org @latest', 'maven': 'Maven Central maven-metadata.xml release'})[e]} |")
    P("")
    # vendor cross-checks
    P("## Vendor-page cross-checks\n")
    def nvd_window_ids(prefix):
        s = {}
        for fn in sorted(os.listdir(os.path.join(RAW, "vendor", "nvd"))):
            if fn.startswith(prefix):
                for x in rjson(os.path.join(RAW, "vendor", "nvd", fn))["vulnerabilities"]:
                    s[x["cve"]["id"]] = x["cve"]
        return s
    for name, prefix, vendor_ids in (("SQLite", "sqlite_win", {r["id"] for r in rows if r["package"] == "SQLite" and r["in_window"]}),
                                      ("MongoDB server", "mongodb_win", {r["id"] for r in rows if r["package"] == "MongoDB server" and r["in_window"]})):
        n = nvd_window_ids(prefix)
        n_ok = {k: v for k, v in n.items() if v.get("vulnStatus") != "Rejected"}
        extra = sorted(set(n_ok) - vendor_ids)
        P(f"- {name}: vendor page lists {len(vendor_ids)} CVEs published in the window; NVD CPE search (`{prefix[:-4]}`) returns {len(n_ok)} non-rejected CVEs "
          f"({len(n) - len(n_ok)} rejected). In NVD but not on the vendor page: {len(extra)}" + (f" ({', '.join(extra)})" if extra else "") +
          f". On the vendor page but not in NVD's CPE result: {len(vendor_ids - set(n_ok))}.")
    gm = [r for r in rows if r["package"] == MONGO_PKG["godriver"] and r["in_window"]]
    other = {r["cluster"] for r in rows if r["ecosystem"] == "go" and r["package"].startswith("go.mongodb.org/") and r["in_window"]}
    gm_in = [r["id"] for r in gm if r["cluster"] in other]
    gm_out = [r["id"] for r in gm if r["cluster"] not in other]
    P(f"- MongoDB vendor page, Go driver entries published in the window: {len(gm)}. Also present in GHSA/OSV for the Go modules: {len(gm_in)} ({', '.join(gm_in)}). "
      f"On the vendor page only: {len(gm_out)} ({', '.join(gm_out)}).")
    P(f"- PostgreSQL vendor page: {len(pg)} CVEs listed in total (supported versions only); "
      f"{sum(1 for r in rows if r['package']=='PostgreSQL server' and r['in_window'])} published in the window; "
      f"{sum(1 for r in pg if not r['fixed'])} without a fixed version.")
    P("")
    # PostgreSQL by component
    comp = collections.Counter(r.get("_component", "?") for r in rows if r["package"] == "PostgreSQL server" and r["in_window"])
    P("PostgreSQL, in-window CVEs by component: " + ", ".join(f"{k} {v}" for k, v in sorted(comp.items())) + ".\n")

    # checks
    P("## Data checks\n")
    P("Repository advisories (published, not withdrawn) against the package queries:\n")
    P("| Repository | Attributed to | Advisories, all time | In window | Already found by the package queries | Added from the repository listing |\n|---|---|--:|--:|--:|---|")
    for repo, pkg_, n_all, n_win, n_found, added in repo_log:
        P(f"| {repo} | `{pkg_}` | {n_all} | {n_win} | {n_found} | {len(added)}{': ' + ', '.join(added) if added else ''} |")
    P("")
    P("| Package | GHSA advisories (all time, not withdrawn) | Withdrawn (dropped) | OSV records merged into GHSA | OSV-only records | OSV skipped (MAL-, withdrawn) |\n|---|--:|--:|--:|--:|--:|")
    for (e, p), l in sorted(log.items()):
        P(f"| `{p}` ({e}) | {l['ghsa_total']} | {l['withdrawn']} | {l['osv_matched']} | {l['osv_only']} | {l['osv_skipped']} |")
    P("")
    # published-filter comparison
    P("Server-side `published` filter against my client-side filter (packages from packages.tsv and @intlify):\n")
    diffs, n_ok = [], 0
    wdir = os.path.join(RAW, "ghsa_window")
    if os.path.isdir(wdir):
        for fn in sorted(os.listdir(wdir)):
            eco, _, rest = fn.partition("__")
            pkgname = next((p for (e, p) in cand_of if e == eco and safe(p) + ".json" == rest), None)
            if not pkgname:
                continue
            api = {a["ghsa_id"] for pg_ in rjson(os.path.join(wdir, fn)) for a in pg_ if not a.get("withdrawn_at") and
                   any((x.get("package") or {}).get("name") == pkgname for x in a["vulnerabilities"])}
            mine = {r["id"] for r in rows if r["package"] == pkgname and r["ecosystem"] == eco and r["in_window"] and r["source"] == "ghsa"}
            if api == mine:
                n_ok += 1
            else:
                diffs.append(f"`{pkgname}`: API-only {sorted(api - mine)}, mine-only {sorted(mine - api)}")
        P(f"- {n_ok} packages agree exactly; {len(diffs)} differ." + ("" if not diffs else "\n" + "\n".join("  - " + d for d in diffs)))
    P("")
    open(os.path.join(OUT, "tables.md"), "w").write("\n".join(md) + "\n")
    wjson(os.path.join(OUT, "summary.json"), summary)

    # notable candidates
    kw = re.compile(r"xss|cross-site|prototype pollution|sql injection|v-html|template|compiler|authentication bypass|auth bypass|bypass|path traversal|ssrf|redirect|fts|json|certificate|tls", re.I)
    nm = ["# Notable candidates (generated): critical/high, or keyword hit; in the window\n",
          "| Package | ID | Severity | Status | Published | Summary |", "|---|---|---|---|---|---|"]
    for r in rows:
        if r["in_window"] and r["scope"].split(";")[0] in ("requested", "derived") and (r["severity"] in ("critical", "high") or kw.search(r["summary"])):
            nm.append(f"| {r['package']} | {r['id']} | {r['severity']} | {r['status']} | {r['published']} | {r['summary'][:140].replace('|', '/')} |")
    open(os.path.join(OUT, "notable_candidates.md"), "w").write("\n".join(nm) + "\n")
    print("build: done", file=sys.stderr)


if __name__ == "__main__":
    {"deps": cmd_deps, "osv": cmd_osv, "vendor": cmd_vendor, "build": cmd_build}[sys.argv[1]]()
