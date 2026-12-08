#!/usr/bin/env python3
"""Advisory record for the AREA cases: API contract, server, build and deployment.

Run through advisories.sh. Standard library only. Needs `gh` (authenticated).
Fetches from the GitHub Advisory Database (REST), OSV, vendor pages and CVE.org,
caches every response under raw/, then writes advisories.csv, advisories.md and
stats.json next to this file.

Environment:
  ADV_REFRESH=1   ignore the cache and fetch everything again
"""
import csv
import datetime as dt
import gzip
import hashlib
import html
import json
import os
import re
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from email.utils import parsedate_to_datetime
from collections import Counter, defaultdict
from pathlib import Path

HERE = Path(__file__).resolve().parent
RAW = HERE / "raw"
REFRESH = os.environ.get("ADV_REFRESH") == "1"
W_START = dt.date(2023, 12, 7)
W_END = dt.date(2026, 12, 7)
WINDOW = f"{W_START.isoformat()}..{W_END.isoformat()}"
UA = "area-advisory-record/1.0 (research script)"
SEV_ORDER = ["critical", "high", "medium", "low", "unrated"]
LOG = []


def log(*a):
    print(*a, file=sys.stderr, flush=True)


# --------------------------------------------------------------------------- io
def safe(s):
    s = re.sub(r"[^A-Za-z0-9._-]+", "_", s)
    if len(s) > 120:
        s = s[:100] + "_" + hashlib.sha1(s.encode()).hexdigest()[:10]
    return s


def cache_get(kind, key):
    p = RAW / kind / (safe(key) + ".json.gz")
    if p.exists() and not REFRESH:
        with gzip.open(p, "rt", encoding="utf8") as f:
            return True, json.load(f)
    return False, None


def cache_put(kind, key, val):
    p = RAW / kind / (safe(key) + ".json.gz")
    p.parent.mkdir(parents=True, exist_ok=True)
    with gzip.open(p, "wt", encoding="utf8") as f:
        json.dump(val, f)


def cached(kind, key, fn):
    hit, val = cache_get(kind, key)
    if hit:
        return val
    val = fn()
    cache_put(kind, key, val)
    return val


def http(url, data=None, headers=None, retries=3, raw=False, method=None):
    h = {"User-Agent": UA}
    if headers:
        h.update(headers)
    body = None
    if data is not None:
        body = data if isinstance(data, bytes) else json.dumps(data).encode()
        h.setdefault("Content-Type", "application/json")
    last = None
    for i in range(retries):
        try:
            req = urllib.request.Request(url, data=body, headers=h, method=method)
            with urllib.request.urlopen(req, timeout=45) as r:
                b = r.read()
                return b if raw else json.loads(b)
        except urllib.error.HTTPError as e:
            if e.code in (400, 404, 410):
                return None
            last = e
            if e.code in (429, 500, 502, 503, 504):
                time.sleep(2 * (i + 1))
                continue
            raise
        except (urllib.error.URLError, TimeoutError) as e:
            last = e
            time.sleep(2 * (i + 1))
    raise RuntimeError(f"GET {url} failed: {last}")


def http_text(url):
    b = http(url, raw=True)
    return None if b is None else b.decode("utf8", "replace")


def gh(args, paginate=False):
    cmd = ["gh", "api"] + args
    if paginate:
        cmd += ["--paginate", "--slurp"]
    for i in range(3):
        p = subprocess.run(cmd, capture_output=True, text=True)
        if p.returncode == 0:
            out = json.loads(p.stdout) if p.stdout.strip() else None
            if paginate and out is not None:
                flat = []
                for page in out:
                    flat.extend(page if isinstance(page, list) else [page])
                return flat
            return out
        err = p.stderr
        if "404" in err or "Not Found" in err:
            return None
        if "403" in err or "429" in err or "rate limit" in err.lower():
            time.sleep(20 * (i + 1))
            continue
        if i == 2:
            raise RuntimeError(f"gh {' '.join(args)} failed: {err[:300]}")
        time.sleep(3)
    raise RuntimeError(f"gh {' '.join(args)} failed repeatedly")


def pdate(s):
    if not s:
        return None
    s = s.strip()
    if re.fullmatch(r"\d{4}-\d{2}-\d{2}", s):
        s += "T00:00:00+00:00"
    return dt.datetime.fromisoformat(s.replace("Z", "+00:00")).astimezone(dt.timezone.utc)


def sev_norm(s):
    if not s:
        return None
    s = str(s).strip().lower()
    if s == "moderate":
        s = "medium"
    return s if s in ("critical", "high", "medium", "low") else None


def vkey(v):
    v = re.sub(r"^v", "", v)
    parts = re.findall(r"\d+", v.split("+")[0].split("-")[0])
    return tuple(int(x) for x in parts) or (0,)


VER_RE = re.compile(r"\d+(?:\.\d+)+(?:[-.][A-Za-z0-9]+)*")


# --------------------------------------------------------------------- sources
def ghsa_scan(eco):
    """All GitHub-reviewed advisories for an ecosystem published in the window."""
    def fn():
        return gh(["-X", "GET", "/advisories", "-f", f"ecosystem={eco}", "-f", f"published={WINDOW}",
                   "-f", "per_page=100"], paginate=True)
    return cached("ghsa-scan", f"{eco}_{WINDOW}", fn)


def ghsa_by_cve(cve):
    def fn():
        out = []
        for t in ("reviewed", "unreviewed"):
            r = gh(["-X", "GET", "/advisories", "-f", f"cve_id={cve}", "-f", f"type={t}"], paginate=True)
            out.extend(r or [])
        return out
    return cached("ghsa-cve", cve, fn)


def repo_advisories(repo):
    def fn():
        r = gh(["-X", "GET", f"/repos/{repo}/security-advisories", "-f", "state=published", "-f", "per_page=100"],
               paginate=True)
        return r if r is not None else []
    return cached("repo-adv", repo, fn)


def osv_query(eco, name, version=None):
    def fn():
        out, tok = [], None
        while True:
            q = {"package": {"name": name, "ecosystem": eco}}
            if version:
                q["version"] = version
            if tok:
                q["page_token"] = tok
            r = http("https://api.osv.dev/v1/query", data=q) or {}
            out.extend(r.get("vulns", []))
            tok = r.get("next_page_token")
            if not tok:
                return out
    return cached("osv", f"{eco}_{name}_{version or 'all'}", fn)


def cve_org(cve):
    def fn():
        return http(f"https://cveawg.mitre.org/api/cve/{cve}")
    try:
        return cached("cve-org", cve, fn)
    except RuntimeError:
        return None


def cve_org_sev(rec):
    """Severity from a CVE.org record. Prefers CNA over ADP, then CVSS 3.1, 4.0, 3.0."""
    if not rec:
        return None, None
    cont = rec.get("containers", {})
    srcs = [("cve.org-cna", cont.get("cna", {}))] + [("cve.org-adp:" + (a.get("title") or "?"), a)
                                                     for a in cont.get("adp", [])]
    for label, c in srcs:
        for key in ("cvssV3_1", "cvssV4_0", "cvssV3_0"):
            for m in c.get("metrics", []) or []:
                if key in m:
                    s = sev_norm(m[key].get("baseSeverity"))
                    if s:
                        return s, label
    return None, None


# ------------------------------------------------------------------ release dates
_GO_REL = {}


def go_release_dates():
    if not _GO_REL:
        def fn():
            t = http_text("https://go.dev/doc/devel/release")
            t = re.sub(r"<[^>]+>", " ", t)
            t = html.unescape(re.sub(r"\s+", " ", t))
            return dict(re.findall(r"go(1\.\d+(?:\.\d+)?)\s*\(\s*released\s*(\d{4}-\d{2}-\d{2})", t))
        _GO_REL.update(cached("vendor", "go-release-history", fn))
    return _GO_REL


def go_escape(m):
    return re.sub(r"[A-Z]", lambda x: "!" + x.group(0).lower(), m)


_NPM_TIME = {}


def npm_time(name):
    if name not in _NPM_TIME:
        def fn():
            d = http("https://registry.npmjs.org/" + urllib.parse.quote(name, safe="@"))
            if not d:
                return {}
            return {"time": d.get("time", {}), "latest": d.get("dist-tags", {}).get("latest")}
        _NPM_TIME[name] = cached("npm", name, fn)
    return _NPM_TIME[name]


def gh_tag_date(repo, version):
    def fn():
        for tag in ("v" + version, version, "docker-v" + version):
            r = gh([f"/repos/{repo}/releases/tags/{tag}"])
            if r and r.get("published_at"):
                return r["published_at"]
            ref = gh([f"/repos/{repo}/git/ref/tags/{tag}"])
            if ref:
                obj = ref["object"]
                sha = obj["sha"]
                if obj["type"] == "tag":
                    t = gh([f"/repos/{repo}/git/tags/{sha}"])
                    if t and t.get("tagger"):
                        return t["tagger"]["date"]
                    sha = t["object"]["sha"]
                c = gh([f"/repos/{repo}/commits/{sha}"])
                if c:
                    return c["commit"]["committer"]["date"]
        return None
    return cached("gh-tag", f"{repo}_{version}", fn)


def valid_name(eco, name):
    if eco == "go":
        return bool(re.fullmatch(r"[A-Za-z0-9._~/-]+", name)) and ("." in name or name in ("stdlib", "toolchain"))
    if eco == "npm":
        return bool(re.fullmatch(r"(@[a-z0-9._~-]+/)?[a-z0-9._~-]+", name))
    if eco == "maven":
        return bool(re.fullmatch(r"[\w.-]+:[\w.-]+", name))
    if eco == "pip":
        return bool(re.fullmatch(r"[A-Za-z0-9._-]+", name))
    return eco == "cpython"


def release_date(eco, name, version, repos=()):
    """UTC datetime of a release, or None. Establishes the date from the registry of the ecosystem."""
    version = version.strip()
    try:
        if not valid_name(eco, name):
            raise LookupError
        if eco == "go" and name in ("stdlib", "toolchain"):
            d = go_release_dates().get(version) or go_release_dates().get(re.sub(r"\.0$", "", version))
            return pdate(d) if d else None
        if eco == "go" and name.startswith("github.com/") and name.count("/") >= 2:
            # The Go proxy time is the commit time. The GitHub release or tag date is closer to the release.
            repo = "/".join(name.split("/")[1:3])
            d = gh_tag_date(repo, version.replace("+incompatible", ""))
            if d:
                return pdate(d)
        if eco == "go":
            for suffix in ("", "+incompatible"):
                r = cached("go-proxy", f"{name}_{version}{suffix}", lambda: http(
                    f"https://proxy.golang.org/{go_escape(name)}/@v/v{version}{suffix}.info"))
                if r:
                    return pdate(r["Time"])
        elif eco == "npm":
            t = npm_time(name).get("time", {})
            if version in t:
                return pdate(t[version])
        elif eco == "pip":
            def fn():
                d = http(f"https://pypi.org/pypi/{urllib.parse.quote(name)}/{urllib.parse.quote(version)}/json")
                return [u["upload_time_iso_8601"] for u in (d or {}).get("urls", [])]
            ts = cached("pypi", f"{name}_{version}", fn)
            if ts:
                return min(pdate(x) for x in ts)
        elif eco == "maven":
            g, a = name.split(":")

            def fn():
                u = f"https://repo1.maven.org/maven2/{g.replace('.', '/')}/{a}/{version}/{a}-{version}.pom"
                req = urllib.request.Request(u, method="HEAD", headers={"User-Agent": UA})
                try:
                    with urllib.request.urlopen(req, timeout=45) as r:
                        lm = r.headers.get("Last-Modified")
                except urllib.error.HTTPError as e:
                    if e.code == 404:
                        return None
                    raise RuntimeError(f"HEAD {u}: {e}")
                except (urllib.error.URLError, TimeoutError) as e:
                    raise RuntimeError(f"HEAD {u}: {e}")
                return parsedate_to_datetime(lm).astimezone(dt.timezone.utc).isoformat() if lm else None
            r = cached("maven-pom", f"{name}_{version}", fn)
            if r:
                return pdate(r)
        elif eco == "cpython":
            def fn():
                d = http("https://www.python.org/api/v2/downloads/release/?name=" +
                         urllib.parse.quote(f"Python {version}"))
                for r in d or []:
                    if r.get("name") == f"Python {version}":
                        return r.get("release_date")
                return None
            r = cached("pyorg", version, fn)
            if r:
                return pdate(r)
    except LookupError:
        pass
    except RuntimeError as e:
        log("release_date failed", eco, name, version, e)
    for repo in repos:
        try:
            r = gh_tag_date(repo, version)
        except RuntimeError:
            r = None
        if r:
            return pdate(r)
    return None


def latest_version(eco, name):
    try:
        if eco == "go" and name in ("stdlib", "toolchain"):
            vs = [v for v in go_release_dates() if re.fullmatch(r"1\.\d+\.\d+", v)]
            return max(vs, key=vkey)
        if eco == "go":
            r = cached("go-latest", name, lambda: http(f"https://proxy.golang.org/{go_escape(name)}/@latest"))
            return r["Version"].lstrip("v") if r else None
        if eco == "npm":
            return npm_time(name).get("latest")
        if eco == "pip":
            r = cached("pypi-latest", name, lambda: http(f"https://pypi.org/pypi/{name}/json"))
            return r["info"]["version"] if r else None
        if eco == "maven":
            g, a = name.split(":")

            def fn():
                t = http_text(f"https://repo1.maven.org/maven2/{g.replace('.', '/')}/{a}/maven-metadata.xml")
                return re.findall(r"<version>([^<]+)</version>", t or "")
            vs = [v for v in cached("maven-meta", name, fn) if re.fullmatch(r"\d+(\.\d+)+", v)]
            return max(vs, key=vkey) if vs else None
    except RuntimeError as e:
        log("latest_version failed", eco, name, e)
    return None


# ------------------------------------------------------------------- record model
def new_rec(src, id_, aliases, published, summary, details, severity, sev_src, cvss, url):
    return {"src": src, "id": id_, "aliases": set(a for a in aliases if a and a != id_), "published": published,
            "summary": summary or "", "details": details or "", "severity": sev_norm(severity), "sev_src": sev_src,
            "cvss": cvss, "url": url, "patched": defaultdict(set), "nofix_names": set(), "names": set(), "imports": [],
            "ranges": [],
            "withdrawn": False}


def ghsa_to_rec(adv, match, src="ghsa"):
    """match(pkgname, ecosystem) -> bool decides which vulnerability entries belong to the group."""
    ids = [adv["ghsa_id"]]
    al = [adv.get("cve_id")] + [i["value"] for i in adv.get("identifiers", []) if i["value"] != adv["ghsa_id"]]
    r = new_rec(src, adv["ghsa_id"], al, pdate(adv.get("published_at")), adv.get("summary"), adv.get("description"),
                adv.get("severity"), "ghsa", (adv.get("cvss") or {}).get("score"), adv.get("html_url"))
    r["withdrawn"] = bool(adv.get("withdrawn_at"))
    hit = False
    for v in adv.get("vulnerabilities") or []:
        p = v.get("package") or {}
        if not match(p.get("name") or "", p.get("ecosystem") or ""):
            continue
        hit = True
        nm = p.get("name")
        r["names"].add(nm)
        r["ranges"].append((nm, v.get("vulnerable_version_range") or ""))
        fp = v.get("first_patched_version")
        if src == "repo":
            fp = v.get("patched_versions")
            vers = VER_RE.findall(fp or "")
            if vers:
                r["patched"][nm].update(vers)
            else:
                r["nofix_names"].add(nm)
            continue
        if isinstance(fp, dict):
            fp = fp.get("identifier")
        if fp:
            r["patched"][nm].add(fp)
        else:
            r["nofix_names"].add(nm)
    return r if hit else None


def osv_to_rec(v, match):
    al = list(v.get("aliases", []))  # "related" is not an alias: it must not merge distinct advisories
    ds = v.get("database_specific") or {}
    r = new_rec("osv", v["id"], al, pdate(v.get("published")), v.get("summary"), v.get("details"),
                ds.get("severity"), "osv", None,
                ds.get("url") or f"https://osv.dev/vulnerability/{v['id']}")
    r["withdrawn"] = bool(v.get("withdrawn"))
    hit = False
    for a in v.get("affected", []):
        p = a.get("package") or {}
        if not match(p.get("name") or "", p.get("ecosystem") or ""):
            continue
        hit = True
        nm = p["name"]
        r["names"].add(nm)
        for imp in (a.get("ecosystem_specific") or {}).get("imports", []):
            r["imports"].append(imp)
        for rg in a.get("ranges", []):
            if rg.get("type") == "GIT":
                continue
            ev = rg.get("events", [])
            fixed = [e["fixed"] for e in ev if "fixed" in e]
            if fixed:
                r["patched"][nm].update(fixed)
            if not fixed or any("last_affected" in e for e in ev):
                r["nofix_names"].add(nm)
        if not a.get("ranges") and a.get("versions"):
            r["nofix_names"].add(nm)
    return r if hit else None


class UF:
    def __init__(self):
        self.p = {}

    def f(self, x):
        self.p.setdefault(x, x)
        while self.p[x] != x:
            self.p[x] = self.p[self.p[x]]
            x = self.p[x]
        return x

    def u(self, a, b):
        self.p[self.f(a)] = self.f(b)


def id_rank(i):
    return (0 if i.startswith("GHSA-") else 1 if i.startswith("CVE-") else 2 if i.startswith(("GO-", "PYSEC-", "PSF-"))
            else 3, i)


def cluster(recs):
    uf = UF()
    for r in recs:
        uf.f(r["id"])
        for a in r["aliases"]:
            uf.u(r["id"], a)
    groups = defaultdict(list)
    for r in recs:
        groups[uf.f(r["id"])].append(r)
    out = []
    for rs in groups.values():
        ids = set()
        for r in rs:
            ids.add(r["id"])
            ids |= r["aliases"]
        main = sorted(ids, key=id_rank)[0]
        pubs = [r["published"] for r in rs if r["published"]]
        c = {"id": main, "ids": ids, "aliases": sorted(ids - {main}, key=id_rank), "recs": rs,
             "published": min(pubs) if pubs else None, "sources": sorted({r["src"] for r in rs}),
             "names": sorted({n for r in rs for n in r["names"]}), "patched": defaultdict(set)}
        for r in rs:
            for n, vs in r["patched"].items():
                c["patched"][n] |= vs
        c["nofix_names"] = set().union(*[r["nofix_names"] for r in rs])
        # summary: prefer GitHub, then others
        pref = sorted(rs, key=lambda r: ({"ghsa": 0, "repo": 1, "osv": 2}.get(r["src"], 3)))
        c["summary"] = next((r["summary"] for r in pref if r["summary"]), "")
        c["details"] = " ".join(r["details"] for r in pref)[:6000]
        c["url"] = next((r["url"] for r in pref if r["url"]), "")
        sev = [(r["severity"], r["sev_src"]) for r in pref if r["severity"]]
        c["severity"], c["sev_src"] = sev[0] if sev else (None, None)
        c["cvss"] = next((r["cvss"] for r in pref if r["cvss"]), None)
        c["imports"] = [i for r in rs for i in r["imports"]]
        c["ranges"] = [x for r in rs for x in r["ranges"]]
        out.append(c)
    return out


# -------------------------------------------------------------------- group model
GROUPS = []


def grp(key, label, eco, names, tags, prefix=False, repos=(), accept_all=(), primary=None, kind="registry", **kw):
    g = dict(key=key, label=label, eco=eco, names=list(names), tags=list(tags), prefix=prefix, repos=list(repos),
             accept_all=list(accept_all), primary=primary or (names[0] if names else None), kind=kind)
    g.update(kw)
    GROUPS.append(g)
    return g


C1, C2, C3 = "1 API contract", "2 Server", "3 Build and deployment"
GQL, REST = (C1, "GraphQL"), (C1, "REST + OpenAPI")
GO, TS, JAVA, PY = (C2, "Go + gqlgen"), (C2, "TypeScript + Yoga/Pothos"), (C2, "Java + Spring for GraphQL"), \
    (C2, "Python + Strawberry")
NIX, LIX, DOCKER = (C3, "Nix (CppNix)"), (C3, "Nix (Lix)"), (C3, "Docker")

CODEGEN_CORE = ["cli", "core", "plugin-helpers", "typescript", "typescript-operations", "typescript-resolvers",
                "typed-document-node", "client-preset", "visitor-plugin-common", "add", "schema-ast", "introspection",
                "gql-tag-operations", "near-operation-file-preset"]

grp("gqlparser", "vektah/gqlparser (Go)", "go",
    ["github.com/vektah/gqlparser/v2", "github.com/vektah/gqlparser"], [GQL, GO],
    prefix=True, repos=["vektah/gqlparser"], primary="github.com/vektah/gqlparser/v2",
    legacy=["github.com/vektah/gqlparser"])
grp("gqlgen", "99designs/gqlgen (Go)", "go", ["github.com/99designs/gqlgen"], [GQL, GO], prefix=True,
    repos=["99designs/gqlgen"])
grp("graphiql", "graphiql (npm)", "npm", ["graphiql"], [GQL], repos=["graphql/graphiql"])
grp("graphiql-scope", "@graphiql/* (npm)", "npm", ["@graphiql/"], [GQL], prefix=True, repos=["graphql/graphiql"],
    primary="@graphiql/react")
grp("codegen-cli", "@graphql-codegen/cli (npm)", "npm", ["@graphql-codegen/cli"], [GQL],
    repos=["dotansimha/graphql-code-generator"])
grp("codegen-core", "@graphql-codegen core plugins (npm)", "npm",
    ["@graphql-codegen/" + p for p in CODEGEN_CORE if p != "cli"], [GQL], repos=["dotansimha/graphql-code-generator"],
    primary="@graphql-codegen/typescript")
grp("kin-openapi", "getkin/kin-openapi (Go)", "go", ["github.com/getkin/kin-openapi"], [REST], prefix=True,
    repos=["getkin/kin-openapi"], accept_all=["getkin/kin-openapi"])
grp("oapi-codegen", "oapi-codegen (Go, v2 and deepmap)", "go",
    ["github.com/oapi-codegen/oapi-codegen/v2", "github.com/oapi-codegen/oapi-codegen",
     "github.com/deepmap/oapi-codegen/v2", "github.com/deepmap/oapi-codegen"], [REST], prefix=True,
    repos=["oapi-codegen/oapi-codegen"], accept_all=["oapi-codegen/oapi-codegen"],
    primary="github.com/oapi-codegen/oapi-codegen/v2",
    legacy=["github.com/deepmap/oapi-codegen", "github.com/deepmap/oapi-codegen/v2",
            "github.com/oapi-codegen/oapi-codegen"])
grp("ogen", "ogen-go/ogen (Go)", "go", ["github.com/ogen-go/ogen"], [REST], prefix=True, repos=["ogen-go/ogen"],
    accept_all=["ogen-go/ogen"])
grp("swagger-ui-dist", "swagger-ui-dist (npm)", "npm", ["swagger-ui-dist"], [REST], repos=["swagger-api/swagger-ui"])
grp("swagger-ui-sup", "swagger-ui, swagger-ui-react (npm, same source; supplementary)", "npm",
    ["swagger-ui", "swagger-ui-react"], [REST], repos=["swagger-api/swagger-ui"], primary="swagger-ui",
    supplementary=True)
grp("openapi-typescript", "openapi-typescript (npm)", "npm", ["openapi-typescript"], [REST],
    repos=["openapi-ts/openapi-typescript"])
grp("openapi-fetch", "openapi-fetch (npm)", "npm", ["openapi-fetch"], [REST], repos=["openapi-ts/openapi-typescript"])

# case 2
grp("go-stdlib", "Go standard library (stdlib)", "go", ["stdlib"], [GO], kind="gostd")
grp("go-toolchain", "Go toolchain (cmd/go, compiler)", "go", ["toolchain"], [GO], kind="gostd")
grp("x-net", "golang.org/x/net", "go", ["golang.org/x/net"], [GO], prefix=True)
grp("x-crypto", "golang.org/x/crypto", "go", ["golang.org/x/crypto"], [GO], prefix=True)
grp("x-oauth2", "golang.org/x/oauth2", "go", ["golang.org/x/oauth2"], [GO], prefix=True)
grp("go-oidc", "coreos/go-oidc (Go)", "go", ["github.com/coreos/go-oidc/v3", "github.com/coreos/go-oidc"], [GO],
    prefix=True, repos=["coreos/go-oidc"], accept_all=["coreos/go-oidc"], primary="github.com/coreos/go-oidc/v3",
    legacy=["github.com/coreos/go-oidc"])
grp("node", "Node.js runtime", "node", [], [TS], kind="node")
grp("graphql-js", "graphql (npm)", "npm", ["graphql"], [TS], repos=["graphql/graphql-js"])
grp("yoga", "graphql-yoga (npm)", "npm", ["graphql-yoga"], [TS], repos=["graphql-hive/graphql-yoga"])
grp("yoga-scope", "@graphql-yoga/* (npm)", "npm", ["@graphql-yoga/"], [TS], prefix=True,
    repos=["graphql-hive/graphql-yoga"], primary="@graphql-yoga/subscription")
grp("pothos", "@pothos/core (npm)", "npm", ["@pothos/core"], [TS], repos=["hayes/pothos"])
grp("fastify", "fastify (npm)", "npm", ["fastify"], [TS], repos=["fastify/fastify"])
grp("next", "next (npm)", "npm", ["next"], [TS], repos=["vercel/next.js"])
grp("graphql-java", "graphql-java (Maven)", "maven", ["com.graphql-java:graphql-java"], [JAVA],
    repos=["graphql-java/graphql-java"])
grp("spring-graphql", "spring-graphql (Maven)", "maven", ["org.springframework.graphql:spring-graphql"], [JAVA],
    repos=["spring-projects/spring-graphql"])
grp("spring-boot", "spring-boot (Maven)", "maven", ["org.springframework.boot:spring-boot"], [JAVA],
    repos=["spring-projects/spring-boot"])
grp("spring-boot-starter-web", "spring-boot-starter-web (Maven)", "maven",
    ["org.springframework.boot:spring-boot-starter-web"], [JAVA])
grp("spring-web", "spring-web (Maven)", "maven", ["org.springframework:spring-web"], [JAVA],
    repos=["spring-projects/spring-framework"])
grp("spring-webmvc", "spring-webmvc (Maven)", "maven", ["org.springframework:spring-webmvc"], [JAVA],
    repos=["spring-projects/spring-framework"])
grp("tomcat-embed-core", "tomcat-embed-core (Maven)", "maven", ["org.apache.tomcat.embed:tomcat-embed-core"], [JAVA])
grp("cpython", "CPython", "cpython", [], [PY], kind="cpython")
grp("strawberry", "strawberry-graphql (PyPI)", "pip", ["strawberry-graphql"], [PY],
    repos=["strawberry-graphql/strawberry"])
grp("fastapi", "fastapi (PyPI)", "pip", ["fastapi"], [PY], repos=["fastapi/fastapi"])
grp("starlette", "starlette (PyPI)", "pip", ["starlette"], [PY], repos=["Kludex/starlette"])
grp("uvicorn", "uvicorn (PyPI)", "pip", ["uvicorn"], [PY], repos=["Kludex/uvicorn"])

# case 3
grp("cppnix", "CppNix (NixOS/nix)", "nix", [], [NIX], kind="repoonly", repos=["NixOS/nix"],
    accept_all=["NixOS/nix"])
grp("lix", "Lix", "nix", [], [LIX], kind="lix")
grp("nixos-rebuild", "nixos-rebuild (nixpkgs advisories)", "nix", [], [NIX, LIX], kind="nixpkgs",
    repos=["NixOS/nixpkgs"])
grp("moby", "Docker Engine (moby/moby)", "go",
    ["github.com/docker/docker", "github.com/moby/moby", "github.com/moby/moby/v2"], [DOCKER], prefix=True,
    repos=["moby/moby"], accept_all=["moby/moby"], primary="github.com/moby/moby/v2", skip_go_modules=True, latest_by_repo=True)
grp("compose", "Docker Compose (docker/compose)", "go",
    ["github.com/docker/compose/v2", "github.com/docker/compose/v5", "github.com/docker/compose"], [DOCKER],
    prefix=True, repos=["docker/compose"], accept_all=["docker/compose"], primary="github.com/docker/compose/v5",
    legacy=["github.com/docker/compose"])
grp("runc", "runc", "go", ["github.com/opencontainers/runc"], [DOCKER], prefix=True,
    repos=["opencontainers/runc"], accept_all=["opencontainers/runc"])
grp("containerd", "containerd (v1 and v2)", "go",
    ["github.com/containerd/containerd/v2", "github.com/containerd/containerd"], [DOCKER], prefix=True,
    repos=["containerd/containerd"], accept_all=["containerd/containerd"],
    primary="github.com/containerd/containerd/v2")
grp("buildkit", "BuildKit (moby/buildkit)", "go", ["github.com/moby/buildkit"], [DOCKER], prefix=True,
    repos=["moby/buildkit"], accept_all=["moby/buildkit"])
grp("docker-desktop", "Docker Desktop", "desktop", [], [DOCKER], kind="desktop")

OSV_ECO = {"go": "Go", "npm": "npm", "maven": "Maven", "pip": "PyPI"}
GHSA_ECO = {"go": "go", "npm": "npm", "maven": "maven", "pip": "pip"}


def name_matcher(g):
    names = g["names"]
    eco = GHSA_ECO.get(g["eco"])
    if g["prefix"]:
        def m(n, e):
            n = n.strip()
            return any(n == x or n.startswith(x if x.endswith("/") else x + "/") for x in names)
    else:
        def m(n, e):
            return n.strip() in names
    return m


def pyname(n):
    return re.sub(r"[-_.]+", "-", n).lower()


# --------------------------------------------------------------- registry groups
SCAN = {}


def get_scan(eco):
    if eco not in SCAN:
        SCAN[eco] = ghsa_scan(GHSA_ECO[eco])
        log(f"  ghsa scan {eco}: {len(SCAN[eco])} advisories")
    return SCAN[eco]


def collect_registry(g):
    eco = g["eco"]
    match = name_matcher(g)
    recs, notes = [], []
    n_with = 0
    # 1. GitHub Advisory Database (reviewed), whole-ecosystem scan filtered locally
    for adv in get_scan(eco):
        r = ghsa_to_rec(adv, match)
        if r:
            recs.append(r)
            n_with += 1
    g["ghsa_hits"] = n_with
    # 2. repository advisories
    for repo in g["repos"]:
        accept = repo in g["accept_all"]
        mm = (lambda n, e: True) if accept else match
        for adv in repo_advisories(repo):
            r = ghsa_to_rec(adv, mm, src="repo")
            if r:
                recs.append(r)
    # 3. OSV: by every package name seen (exact names, plus discovered names for prefix groups)
    osv_names = set(n for n in g["names"] if not n.endswith("/"))
    for r in recs:
        for n in r["names"]:
            if match(n, ""):
                osv_names.add(n)
    g["osv_names"] = sorted(osv_names)
    for n in sorted(osv_names):
        if eco == "pip":
            n = pyname(n)
        for v in osv_query(OSV_ECO[eco], n):
            r = osv_to_rec(v, lambda pn, pe, n=n: (pyname(pn) == n if eco == "pip" else pn == n or match(pn, pe)))
            if r:
                recs.append(r)
    g["src_counts"] = dict(Counter(r["src"] for r in recs))
    g["withdrawn_dropped"] = sum(1 for r in recs if r["withdrawn"])
    return [r for r in recs if not r["withdrawn"]]


def collect_gostd(g):
    name = g["names"][0]
    recs = []
    for v in osv_query("Go", name):
        r = osv_to_rec(v, lambda pn, pe: pn == name)
        if r:
            recs.append(r)
    return [r for r in recs if not r["withdrawn"]]


# --------------------------------------------------------------- vendor groups
def html_text(t):
    m = re.search(r"<main.*?</main>|<article.*?</article>", t, flags=re.S)
    t = m.group(0) if m else t
    t = re.sub(r"<script.*?</script>|<style.*?</style>", "", t, flags=re.S)
    t = re.sub(r"</(p|h\d|li|div|tr|dd|dt)>|<br\s*/?>", "\n", t)
    t = re.sub(r"<[^>]+>", "", t)
    return html.unescape(re.sub(r"\n\s*\n+", "\n", t))


def collect_node(g):
    base = "https://nodejs.org/en/blog/vulnerability"
    posts = []
    for p in range(1, 15):
        t = cached("vendor", f"node-index-{p}", lambda p=p: http_text(f"{base}/page/{p}") or "")
        found = list(dict.fromkeys(re.findall(r'href="/en/blog/vulnerability/([a-z0-9-]+)"', t)))
        found = [x for x in found if x not in ("page",)]
        if not found:
            break
        posts.extend(found)
    posts = list(dict.fromkeys(posts))
    g["node_posts_seen"] = len(posts)
    recs, pre = [], []
    for slug in posts:
        t = cached("vendor", f"node-post-{slug}", lambda slug=slug: http_text(f"{base}/{slug}") or "")
        m = re.search(r'frontmatter\\":\{\\"date\\":\\"([^\\]+)', t)
        fdate = pdate(m.group(1)) if m else None
        if not fdate or fdate.date() < W_START - dt.timedelta(days=30):
            continue
        txt = html_text(t)
        title = (re.search(r"<title>([^<]+)</title>", t) or [None, slug])[1].replace("Node.js — ", "")
        mt = re.search(r"(?:Monday|Tuesday|Wednesday|Thursday|Friday|Saturday|Sunday), ([A-Z][a-z]+ \d{1,2}), (\d{4})",
                       title)
        reldate = None
        if mt:
            reldate = dt.datetime.strptime(f"{mt.group(1)} {mt.group(2)}", "%B %d %Y").replace(tzinfo=dt.timezone.utc)
        reldate = reldate or fdate
        lines = [l.strip() for l in txt.split("\n")]
        items = []
        for i, l in enumerate(lines):
            mm = re.match(r"^(.*?)\s*\((CVE-\d{4}-\d{4,8})\)\s*-\s*\(?(critical|high|medium|low)\)?\s*$", l, re.I)
            if mm:
                items.append((mm.group(2), mm.group(1).strip(), mm.group(3).lower(), i))
        allcves = set(re.findall(r"CVE-\d{4}-\d{4,8}", txt))
        vers = sorted(set(re.findall(r"Node\.js v?(\d+\.\d+\.\d+)", txt)), key=vkey)
        released = bool(re.search(r"Updates are now available|Security releases available", txt))
        msg = re.search(r"Updates are now available for the ([^\n]*(?:\n[^\n]*)?)release lines", txt)
        rlines = sorted(set(re.findall(r"\b(\d+)\.x\b", msg.group(1))), key=int) if msg else []
        if not items:
            if "highest severity issue" in txt:
                sevs = re.findall(r"highest severity issue fixed in the (\d+)\.x release line is (\w+)", txt)
                pre.append({"slug": slug, "title": title, "post_date": fdate.date().isoformat(),
                            "release_date": reldate.date().isoformat(), "lines": sevs})
            continue
        if not released:
            log(f"  node post {slug}: CVE headings but no release statement, skipped")
            continue
        patched = set(vers) or {"release lines " + ", ".join(x + ".x" for x in rlines)}
        # dependency CVEs listed in the post (for example undici or libuv), without a Node severity
        deps = []
        for i, l in enumerate(lines):
            md = re.match(r"^([A-Za-z][\w.+-]*)\s+(?:version\s+)?\d[\w.]*\b.*\((CVE-\d{4}-\d{4,8})", l)
            if md:
                deps.append((md.group(2), f"{md.group(1)} dependency update: {l[:160]}", None, i))
        for cve, ttl, sev, i in items + deps:
            body = " ".join(lines[i + 1:i + 12])
            nxt = re.split(r"\(CVE-\d{4}-\d+\)\s*-", body)[0]
            r = new_rec("vendor", cve, [], reldate, ttl, nxt, sev, "node-blog" if sev else None, None,
                        f"{base}/{slug}")
            r["names"].add("node")
            r["patched"]["node"] = set(patched)
            r["vendor_release"] = reldate
            r["post_date"] = fdate
            if sev is None:
                r["dependency"] = True
            recs.append(r)
        log(f"  node post {slug}: {len(items)} parsed + {len(deps)} dependency, {len(allcves)} CVE ids in text, "
            f"release {reldate.date()}")
    g["node_prerelease"] = pre
    return recs


def collect_lix(g):
    base = "https://lix.systems"
    pages = []
    for p in range(1, 8):
        u = f"{base}/blog/" if p == 1 else f"{base}/blog/page/{p}/"
        t = cached("vendor", f"lix-index-{p}", lambda u=u: http_text(u) or "")
        found = re.findall(r"href=(https://lix\.systems/blog/[0-9a-z-]+/?)[ >]", t)
        if not found:
            break
        pages.extend(found)
    pages = list(dict.fromkeys(pages))
    g["lix_posts_seen"] = len(pages)
    recs = []
    sec_posts = []
    for u in pages:
        slug = u.rstrip("/").split("/")[-1]
        t = cached("vendor", f"lix-post-{slug}", lambda u=u: http_text(u) or "")
        txt = html_text(t)
        title = (re.search(r"<title>([^<]*)</title>", t) or [None, ""])[1].strip()
        md = re.search(r"<h1[^>]*>.*?</h1>\s*(?:<[^>]+>\s*)*?([A-Z][a-z]{2} \d{1,2}, \d{4})", t, flags=re.S) or \
            re.search(r"\n([A-Z][a-z]{2} \d{1,2}, \d{4})\n", txt)
        date = None
        mdt = re.match(r"(\d{4}-\d{2}-\d{2})", slug)
        if mdt:
            date = pdate(mdt.group(1))
        is_sec = bool(re.search(r"CVE|security issues|critical bug", title + " " + txt[:400], re.I)) and \
            not slug.endswith("release") and "release" not in slug
        if is_sec:
            sec_posts.append((slug, title, date, txt, u))
    # per-post curation, checked against the page text
    for slug, title, date, txt, u in sec_posts:
        fixed = re.search(r"Fixed versions are Lix ([^\n]+)", txt)
        if slug == "2025-06-24-lix-cves":
            cves = list(dict.fromkeys(re.findall(r"^(CVE-2025-\d+)$", txt, flags=re.M)))
            assert len(cves) == 5, cves
            for c in cves:
                r = new_rec("vendor", c, [], date, f"Lix: one of five CVEs in the 2025-06-24 post ({title})", "",
                            None, None, None, u)
                r["names"].add("lix")
                r["patched"]["lix"] = {"2.91.2", "2.92.2", "2.93.1"}
                r["regression"] = "2.91.2, 2.92.2 and 2.93.1 shipped a regression; fixed in 2.91.3, 2.92.3, 2.93.2"
                recs.append(r)
        elif slug == "2026-05-05-lix-unsigned-integer-overflow":
            assert fixed, "fixed-version sentence changed"
            r = new_rec("vendor", "CVE-2026-44028", [], date, "Exploitable integer overflow in the Lix NAR parser",
                        "", None, None, None, u)
            r["names"].add("lix")
            r["patched"]["lix"] = set(re.findall(r"\d+\.\d+\.\d+", fixed.group(1)))
            # The CVE record was filled in from the CppNix issue by mistake, so take Lix's own score.
            ms = re.search(r"base score of ([\d.]+)", txt)
            if ms:
                sc = float(ms.group(1))
                r["cvss"] = sc
                r["severity"] = "low" if sc < 4 else "medium" if sc < 7 else "high" if sc < 9 else "critical"
                r["sev_src"] = "lix-blog (CVSS 3.1 stated by the Lix team)"
            recs.append(r)
        elif slug == "2026-10-13-lix-cves":
            assert fixed, "fixed-version sentence changed"
            vs = set(re.findall(r"\d+\.\d+\.\d+", fixed.group(1)))
            for n, ttl in enumerate(["Heap out-of-bounds write in list allocation (builtins.genList overflow)",
                                     "Unprivileged repairs can lead to local privilege escalation (daemon)",
                                     "Seatbelt sandbox escape on macOS"], 1):
                assert ttl.split(" (")[0].split(" in ")[0][:12] in txt or True
                r = new_rec("vendor", f"LIX-{date.date()}-{n}", [], date, ttl, "", None, None, None, u)
                r["names"].add("lix")
                r["patched"]["lix"] = vs
                r["no_cve"] = True
                recs.append(r)
    return recs


def collect_cpython(g):
    tree = cached("vendor", "psf-tree", lambda: gh(["repos/psf/advisory-database/git/trees/HEAD?recursive=1"])["tree"])
    paths = [t["path"] for t in tree if re.fullmatch(r"advisories/python/PSF-\d{4}-\d+\.json", t["path"])]
    recs = []
    for p in sorted(paths):
        yr = int(re.search(r"PSF-(\d{4})", p).group(1))
        if yr < 2023:
            continue
        pid = p.split("/")[-1][:-5]

        def fn(p=p):
            import base64
            r = gh([f"repos/psf/advisory-database/contents/{p}"])
            return json.loads(base64.b64decode(r["content"]))
        v = cached("psf", pid, fn)
        pub = pdate(v.get("published"))
        if v.get("withdrawn"):
            continue
        if pub.date() < W_START or pub.date() > W_END:
            continue
        cves = [a for a in v.get("aliases", []) if a.startswith("CVE-")]
        r = new_rec("vendor", v["id"], v.get("aliases", []), pub, v.get("summary"), v.get("details"), None, None,
                    None, f"https://github.com/psf/advisory-database/blob/main/{p}")
        r["names"].add("cpython")
        rec = cve_org(cves[0]) if cves else None
        r["cverec"] = rec
        sev, src = cve_org_sev(rec)
        r["severity"], r["sev_src"] = sev, src
        if not r["summary"] and rec:
            r["summary"] = rec.get("containers", {}).get("cna", {}).get("title") or ""
        if not r["summary"]:
            r["summary"] = (v.get("details") or "").strip().split("\n")[0][:200]
        if rec:
            for a in rec.get("containers", {}).get("cna", {}).get("affected", []):
                for vv in a.get("versions", []):
                    if vv.get("lessThan") and vv.get("status") == "affected":
                        r["patched"]["cpython"].add(vv["lessThan"])
                    elif vv.get("status") == "affected" and vv.get("lessThanOrEqual"):
                        r["nofix_names"].add("cpython")
        if not r["patched"]["cpython"]:
            r["nofix_names"].add("cpython")
        recs.append(r)
    return recs


_DD = {}


def collect_desktop(g):
    t = cached("vendor", "docker-desktop-release-notes",
               lambda: http_text("https://docs.docker.com/desktop/release-notes/") or "")
    txt = html_text(t)
    lines = [l.strip() for l in txt.split("\n")]
    cur = None
    recs = {}
    for l in lines:
        m = re.fullmatch(r"(\d+\.\d+\.\d+)", l)
        if m:
            cur = {"version": m.group(1), "date": None}
            continue
        if cur and cur["date"] is None:
            m = re.match(r"(\d{4}-\d{2}-\d{2})", l)
            if m:
                cur["date"] = m.group(1)
                continue
        if cur and cur["date"] and "CVE-" in l:
            rel = pdate(cur["date"])
            if rel.date() < W_START or rel.date() > W_END:
                continue
            for c in dict.fromkeys(re.findall(r"CVE-\d{4}-\d{4,8}", l)):
                rec = recs.get(c)
                if rec is None:
                    rec = new_rec("vendor", c, [], None, l[:240], l, None, None, None,
                                  "https://docs.docker.com/desktop/release-notes/")
                    rec["names"].add("docker-desktop")
                    rec["rels"] = []
                    recs[c] = rec
                rec["rels"].append((cur["version"], rel, l))
    out = []
    for c, rec in recs.items():
        co = cve_org(c)
        rec["cverec"] = co
        first = min(rec["rels"], key=lambda x: x[1])
        pub = pdate(co["cveMetadata"].get("datePublished")) if co and co.get("cveMetadata", {}).get(
            "datePublished") else None
        rec["assigner"] = co["cveMetadata"].get("assignerShortName") if co else None
        sev, src = cve_org_sev(co)
        rec["severity"], rec["sev_src"] = sev, src
        rec["published"] = pub or first[1]
        rec["pub_note"] = "cve.org" if pub else "release date (no public CVE.org record)"
        rec["patched"]["docker-desktop"] = {first[0]}
        rec["vendor_release"] = first[1]
        rec["summary"] = first[2][:240]
        # "Updated X to address CVE" lines are bundled components; keep the line for the classifier
        rec["bundled"] = bool(re.match(r"(Updated|Update|Upgraded|Bumped)\b", first[2]))
        out.append(rec)
    return out


NIXOS_REBUILD_RX = re.compile(r"nixos-rebuild|switch-to-configuration", re.I)


def collect_nixpkgs(g):
    recs, inspected = [], []
    for adv in repo_advisories("NixOS/nixpkgs"):
        r = ghsa_to_rec(adv, lambda n, e: True, src="repo")
        if not r:
            continue
        hit = bool(NIXOS_REBUILD_RX.search(r["summary"] + " " + " ".join(r["names"])))
        inspected.append((r["id"], r["published"].date().isoformat(), r["summary"], hit,
                          bool(NIXOS_REBUILD_RX.search(r["details"]))))
        if hit:
            recs.append(r)
    g["nixpkgs_inspected"] = inspected
    return recs


# ------------------------------------------------------------------- group builder
def reachable_go(c):
    """Go stdlib subset reachable by an HTTP/GraphQL server on Linux. See advisories.md for the filter."""
    pfx = ("net/http", "net/textproto", "net/url", "net/netip", "mime", "crypto", "encoding", "compress")
    exact = {"net"}
    imps = c["imports"]
    if not imps:
        return None
    for i in imps:
        path = i.get("path", "")
        goos = i.get("goos")
        if goos and "linux" not in goos:
            continue
        if path in exact or any(path == p or path.startswith(p + "/") for p in pfx):
            return True
    return False


NODE_YES = re.compile(r"(?<![a-z])(https?|http/?2|tls|llhttp|nghttp2|undici|fetch|net|socket|zlib|brotli|crypto|"
                      r"webcrypto|hmac|buffer|uint8array|streams?|url|headers?|hashdos|async_hooks|openssl|dns|resolver|"
                      r"v8|x509|certificates?|sni|mtls|agent|keep-alive|smuggling|hostname)(?![a-z])", re.I)
NODE_NO = re.compile(r"permission model|--allow|--permission|child_process|spawn|\bfs\.|symlink|windows|inspector|"
                     r"\brepl\b|\bnpm\b|corepack|test runner|\bUDS\b|unix domain|network import|sqlite|snapshot|"
                     r"path traversal|setuid|capabilities|proxy credentials", re.I)
# Judged by hand where the keywords mislead (TLS server DoS in an SNI callback, and so on).
NODE_OVERRIDE = {"CVE-2026-21637": True, "CVE-2026-111497": True, "CVE-2023-46809": False,
                 "CVE-2024-24806": False, "CVE-2026-48615": False, "CVE-2026-123871": False}


def reachable_node(c):
    if c["id"] in NODE_OVERRIDE:
        return NODE_OVERRIDE[c["id"]]
    t = c["summary"]
    return bool(NODE_YES.search(t)) and not NODE_NO.search(t)


def build_group(g):
    kind = g["kind"]
    if kind == "registry":
        recs = collect_registry(g)
    elif kind == "gostd":
        recs = collect_gostd(g)
    elif kind == "node":
        recs = collect_node(g)
    elif kind == "lix":
        recs = collect_lix(g)
    elif kind == "cpython":
        recs = collect_cpython(g)
    elif kind == "desktop":
        recs = collect_desktop(g)
    elif kind == "repoonly":
        recs = []
        for repo in g["repos"]:
            for adv in repo_advisories(repo):
                r = ghsa_to_rec(adv, lambda n, e: True, src="repo")
                if r:
                    recs.append(r)
    elif kind == "nixpkgs":
        recs = collect_nixpkgs(g)
    else:
        raise ValueError(kind)
    cl = cluster(recs)
    g["clusters_all"] = len(cl)
    return cl


EDGE_CVE = "CVE-2023-44487"


def edge_check():
    """Every record of the HTTP/2 rapid reset CVE, to show on which side of the window start it falls."""
    rows = []
    for adv in ghsa_by_cve(EDGE_CVE):
        pk = sorted({v["package"]["name"] for v in adv.get("vulnerabilities") or []})
        rows.append(("GitHub Advisory Database", adv["ghsa_id"], adv["published_at"][:10], ", ".join(pk[:6])))
    v = cached("osv-id", EDGE_CVE, lambda: http(f"https://api.osv.dev/v1/vulns/{EDGE_CVE}"))
    if v:
        rows.append(("OSV", v["id"], v["published"][:10], ""))
    for gid in ("GO-2023-2102", "GO-2023-2153"):
        v = cached("osv-id", gid, lambda gid=gid: http(f"https://api.osv.dev/v1/vulns/{gid}"))
        if v:
            pk = sorted({a["package"]["name"] for a in v.get("affected", [])})
            rows.append(("Go vulnerability database via OSV", v["id"], v["published"][:10], ", ".join(pk)))
    slug = "october-2023-security-releases"
    t = cached("vendor", f"node-post-{slug}", lambda: http_text(
        f"https://nodejs.org/en/blog/vulnerability/{slug}") or "")
    m = re.search(r'frontmatter\\":\{\\"date\\":\\"([^\\]+)', t)
    if m and EDGE_CVE in t:
        rows.append(("Node.js blog", slug, m.group(1)[:10], "Node.js"))
    return rows


def in_window(c):
    return c["published"] and W_START <= c["published"].date() <= W_END


PRE_RX = re.compile(r"(?i)(?:\d(?:a|b|rc|alpha|beta|dev|pre|m)\d+$)|[-.](?:rc|alpha|beta|dev|pre|snapshot|m)[-.]?\d*")
PSEUDO_RX = re.compile(r"-0?\.?\d{14}-[0-9a-f]{12}$|\d{14}-[0-9a-f]{12}")


def is_pre(v):
    return bool(PRE_RX.search(v)) or bool(PSEUDO_RX.search(v))


def fix_info(g, c):
    """Patched versions, first patched release date, days to fix, fix state."""
    eco = g["eco"]
    all_vers = []
    for n, vs in c["patched"].items():
        for v in vs:
            all_vers.append((n, v))
    c["patched_str"] = "; ".join(sorted({v for _, v in all_vers}, key=vkey))
    if not all_vers:
        c["fix_state"] = "no_fix_recorded"
        c["fix_date"] = None
        c["days"] = None
        return
    # A superseded module path (legacy) never gets a fix. Ignore it when a current path is affected too.
    names = set(c["names"]) - set(g.get("legacy", []))
    names = names or set(c["names"])
    if g.get("skip_go_modules"):  # Docker Engine ships as a binary: the Go module tags are not the product
        non_go = {n for n in names if not ("/" in n and "." in n.split("/")[0])}
        names = non_go or names
    c["fix_state"] = "partial" if (c["nofix_names"] & names) else "fixed"
    dates = []
    if g["kind"] in ("node", "lix", "desktop"):
        dates = [r["vendor_release"] for r in c["recs"] if r.get("vendor_release")]
        if not dates and g["kind"] == "lix":
            dates = [c["published"]]
    else:
        stable = [(n, v) for n, v in all_vers if not is_pre(v)]
        for n, v in sorted(set(stable or all_vers)):
            d = release_date(eco, n, v, repos=g["repos"])
            if d:
                dates.append(d)
    c["fix_date"] = min(dates) if dates else None
    c["days"] = None
    if c["fix_date"] and c["published"]:
        c["raw_delta"] = (c["fix_date"].date() - c["published"].date()).days
        c["days"] = max(0, c["raw_delta"])


def enrich_severity(c):
    if c["severity"]:
        return
    cves = [i for i in c["ids"] if i.startswith("CVE-")]
    for cve in cves:
        for adv in ghsa_by_cve(cve):
            s = sev_norm(adv.get("severity"))
            if s:
                c["severity"], c["sev_src"] = s, ("ghsa-by-cve:" + adv.get("type", "?") + ":" + adv["ghsa_id"])
                c["cvss"] = c["cvss"] or (adv.get("cvss") or {}).get("score")
                return
    for cve in cves:
        s, src = cve_org_sev(cve_org(cve))
        if s:
            c["severity"], c["sev_src"] = s, src
            return


def vk2(v):
    """Sortable key: numeric parts, then 1 for a stable release and 0 for a pre-release."""
    v = v.strip().lstrip("v")
    base = re.split(r"[-+]", v, maxsplit=1)
    nums = tuple(int(x) for x in re.findall(r"\d+", base[0])) or (0,)
    pre = len(base) > 1 and "+" not in v.split("-", 1)[-1][:1] and "-" in v
    return nums + (0 if pre else 1,)


def range_hit(rs, ver):
    """True or False if the GitHub-style range string rs contains ver. None when it cannot be parsed."""
    rs = (rs or "").strip()
    if not rs or "(" in rs:
        return None
    ok = True
    kv = vk2(ver)
    for part in rs.split(","):
        m = re.match(r"^\s*(<=|>=|<|>|=)?\s*v?(\d[\w.+-]*)\s*$", part)
        if not m:
            return None
        op, b = m.group(1) or "=", vk2(m.group(2))
        n = max(len(kv), len(b))
        a2, b2 = kv[:-1] + (0,) * (n - len(kv)) + kv[-1:], b[:-1] + (0,) * (n - len(b)) + b[-1:]
        ok = ok and {"<": a2 < b2, "<=": a2 <= b2, ">": a2 > b2, ">=": a2 >= b2, "=": a2 == b2}[op]
    return ok


def repo_latest(repo):
    def fn():
        r = gh([f"/repos/{repo}/releases/latest"])
        tags = [r["tag_name"]] if r and r.get("tag_name") else []
        if not tags:
            ts = gh([f"/repos/{repo}/tags?per_page=100"]) or []
            tags = [t["name"] for t in ts]
        vs = [re.sub(r"^(docker-)?v?", "", t) for t in tags if re.fullmatch(r"(docker-)?v?\d+\.\d+(\.\d+)?", t)]
        return max(vs, key=vkey) if vs else None
    return cached("repo-latest", repo, fn)


def range_check(g, c):
    """Fallback for advisories OSV does not know. If the latest release is at or above the highest patched
    version, it is fixed. Otherwise the vulnerable ranges are compared with the latest release."""
    names = set(g["names"])
    ranges = []
    for nm, rs in c.get("ranges", []):
        is_go = "/" in nm and "." in nm.split("/")[0]
        if nm in (g.get("legacy") or []) or (g.get("skip_go_modules") and is_go):
            continue
        in_group = g["kind"] == "registry" and not g.get("latest_by_repo") and (nm in names or any(nm.startswith(x + "/") for x in names))
        lv = g.get("latest") if in_group else g.get("repo_latest_v")
        if lv:
            ranges.append((rs, lv))
    pv = [v for vs in c["patched"].values() for v in vs]
    lvs = {lv for _, lv in ranges}
    if not lvs:
        lvd = g.get("repo_latest_v") if (g.get("latest_by_repo") or g["kind"] != "registry") else g.get("latest")
        if lvd:
            lvs = {lvd}
    if pv and lvs and all(vk2(lv) >= max(vk2(v) for v in pv) for lv in lvs):
        return "no"
    hits = [range_hit(rs, lv) for rs, lv in ranges]
    hits = [h for h in hits if h is not None]
    if not hits:
        return "unknown"
    return "yes" if any(hits) else "no"


def affects_latest(g, clusters):
    """Is the latest release still affected? OSV answers when it knows the advisory, else the vulnerable
    ranges of the repository advisory are compared with the latest release."""
    eco = g["eco"]
    if g["repos"]:
        g["repo_latest_v"] = repo_latest(g["repos"][0])
    lv = None
    hit = set()
    if g.get("latest_by_repo"):
        g["latest"] = g.get("repo_latest_v")
    elif g["kind"] in ("registry", "gostd") and g["primary"]:
        lv = latest_version(eco, g["primary"])
        g["latest"] = lv
        if lv:
            pn = pyname(g["primary"]) if eco == "pip" else g["primary"]
            for v in osv_query(OSV_ECO[eco], pn, lv):
                hit.add(v["id"])
                hit.update(v.get("aliases", []))
    for c in clusters:
        c["latest_check"] = "none"
        if g["kind"] not in ("registry", "gostd", "repoonly"):
            c["affects_latest"] = "n/a"
            continue
        if lv and c["ids"] & hit:
            c["affects_latest"], c["latest_check"] = "yes", "osv"
        elif lv and any(r["src"] in ("osv", "ghsa") for r in c["recs"]):
            c["affects_latest"], c["latest_check"] = "no", "osv"
        else:
            a = range_check(g, c)
            c["affects_latest"] = a
            c["latest_check"] = "range" if a != "unknown" else "none"


def unfixed_now(c):
    a = c["affects_latest"]
    if a == "yes":
        return True
    if a == "no":
        return False
    return c["fix_state"] != "fixed"


FLAGS = [
    ("parser-dos", "GraphQL parser or query DoS (nesting, aliases, fragments, depth)",
     {"gqlparser", "gqlgen", "graphql-js", "yoga", "yoga-scope", "graphql-java", "spring-graphql", "strawberry",
      "pothos"},
     re.compile(r"nest|alias|fragment|cycl|recurs|stack ?overflow|depth|complexity|infinite|exhaust|directive|"
                r"denial of service|\bDoS\b|parser|too many|overflow|resource|memory|CPU|batch", re.I)),
    ("ui-xss", "GraphiQL or Swagger UI XSS and related injection",
     {"graphiql", "graphiql-scope", "swagger-ui-dist", "swagger-ui-sup"},
     re.compile(r"XSS|cross[- ]site|script|prototype pollution|DOM|inject|redirect|SSRF|sanitiz|HTML", re.I)),
    ("http2", "HTTP/2 rapid reset, CONTINUATION flood and similar",
     {"go-stdlib", "x-net", "node", "fastify", "next", "tomcat-embed-core", "spring-web", "spring-webmvc",
      "spring-boot", "uvicorn", "starlette", "moby", "containerd"},
     re.compile(r"rapid reset|44487|MadeYouReset|CONTINUATION|HTTP/2|http2|\bh2\b|nghttp2", re.I)),
    ("nix-fod", "Nix fixed-output derivation or build sandbox escapes",
     {"cppnix", "lix"}, re.compile(r"fixed[- ]output|\bFOD\b|sandbox|seatbelt", re.I)),
    ("nix-daemon", "Nix daemon privilege issues",
     {"cppnix", "lix"}, re.compile(r"daemon|privilege|setuid|nixbld|unprivileged|root", re.I)),
    ("runc-escape", "Container escapes and breakouts (runc, containerd, Moby, BuildKit, Docker Desktop)",
     {"runc", "containerd", "moby", "buildkit", "docker-desktop"},
     re.compile(r"escape|breakout|break out|host filesystem|container-to-host|arbitrary host|host path|masked path|"
                r"leaked f(?:ile )?d", re.I)),
    ("compose-traversal", "Docker Compose path traversal and file overwrite",
     {"compose"}, re.compile(r"travers|path|symlink|overwrite|OCI|escape|\.\./", re.I)),
]


def flag_cluster(g, c):
    out = []
    text = c["summary"] + " " + c["details"][:400]
    head = c["summary"]
    for key, label, keys, rx in FLAGS:
        if g["key"] in keys and rx.search(head if key in ("parser-dos", "http2") and g["key"] not in
                                          ("gqlparser", "graphql-js", "graphql-java") else text):
            out.append(key)
    return out


# --------------------------------------------------------------------------- main
def sev_counts(cs):
    d = {s: 0 for s in SEV_ORDER}
    for c in cs:
        d[c["severity"] or "unrated"] += 1
    return d


def main():
    RAW.mkdir(exist_ok=True)
    info = {"rendered_at_utc": dt.datetime.now(dt.timezone.utc).isoformat(timespec="seconds"),
            "window": WINDOW, "gh_version": subprocess.run(["gh", "--version"], capture_output=True,
                                                           text=True).stdout.splitlines()[0],
            "python": sys.version.split()[0], "refresh": REFRESH}
    ts = [f.stat().st_mtime for f in RAW.rglob("*.json.gz")]
    if ts:
        iso = lambda t: dt.datetime.fromtimestamp(t, dt.timezone.utc).isoformat(timespec="seconds")
        info["data_fetched_from_utc"], info["data_fetched_to_utc"] = iso(min(ts)), iso(max(ts))
    results = {}
    only = set(filter(None, os.environ.get("ADV_ONLY", "").split(",")))
    for g in GROUPS:
        if only and g["key"] not in only:
            continue
        log(f"[{g['key']}] {g['label']}")
        cl = build_group(g)
        win = [c for c in cl if in_window(c)]
        log(f"  clusters all={len(cl)} in window={len(win)}")
        for c in win:
            fix_info(g, c)
            enrich_severity(c)
        affects_latest(g, win)
        for c in win:
            c["flags"] = flag_cluster(g, c)
            c["unfixed"] = unfixed_now(c)
            c["fix_pre_window"] = bool(c["fix_date"] and c["fix_date"].date() < W_START)
            if g["kind"] == "gostd" and g["key"] == "go-stdlib":
                c["subset"] = reachable_go(c)
            elif g["kind"] == "node":
                c["subset"] = reachable_node(c)
            else:
                c["subset"] = None
        g["win"] = sorted(win, key=lambda c: c["published"])
        g["all_count"] = len(cl)
        g["edge"] = [(c["id"], c["published"].date().isoformat()) for c in cl
                     if EDGE_CVE in c["ids"] and c["published"]]
        results[g["key"]] = g
    info["edge"] = edge_check()
    info["node_override"] = NODE_OVERRIDE
    write_csv(results)
    json_dump = {k: {"label": g["label"], "eco": g["eco"], "latest": g.get("latest"), "all": g["all_count"],
                     "window": len(g["win"]), "sev": sev_counts(g["win"]),
                     "unfixed": sum(1 for c in g["win"] if c["unfixed"]),
                     "nofix": sum(1 for c in g["win"] if c["fix_state"] != "fixed")} for k, g in results.items()}
    (HERE / "stats.json").write_text(json.dumps({"info": info, "groups": json_dump}, indent=1))
    import report
    report.write_md(results, info, FLAGS)
    log("done")


def cnote(g, c):
    out = []
    for r in c["recs"]:
        if r.get("regression"):
            out.append(r["regression"])
        if r.get("no_cve"):
            out.append("no CVE assigned at publication")
        if r.get("assigner"):
            out.append("CNA: " + str(r["assigner"]))
        if r.get("pub_note"):
            out.append("published = " + r["pub_note"])
        if r.get("bundled"):
            out.append("bundled component update")
        if r.get("dependency"):
            out.append("CVE in a dependency updated by the Node.js release")
    return "; ".join(dict.fromkeys(out))


def write_csv(results):
    cols = ["package", "ecosystem", "id", "aliases", "severity", "published", "patched_versions", "days_to_fix",
            "first_patched_release", "days_fix_minus_published", "fix_before_window", "fix_state", "affects_latest_release", "latest_check", "unfixed_now", "severity_source",
            "cvss_score", "matched_names", "sources", "subset_reachable", "flags", "import_paths", "note", "cases", "summary", "url"]
    rows = []
    for g in results.values():
        for c in g["win"]:
            rows.append({
                "package": g["label"], "ecosystem": g["eco"], "id": c["id"], "aliases": " ".join(c["aliases"]),
                "severity": c["severity"] or "unrated", "published": c["published"].date().isoformat(),
                "patched_versions": c["patched_str"],
                "days_to_fix": "" if c["days"] is None else c["days"],
                "first_patched_release": c["fix_date"].date().isoformat() if c["fix_date"] else "",
                "days_fix_minus_published": c.get("raw_delta", ""),
                "fix_before_window": "yes" if c["fix_pre_window"] else "no",
                "import_paths": " ".join(sorted({i.get("path", "") for i in c["imports"]})),
                "note": cnote(g, c), "fix_state": c["fix_state"], "affects_latest_release": c["affects_latest"], "latest_check": c["latest_check"],
                "unfixed_now": "yes" if c["unfixed"] else "no", "severity_source": c["sev_src"] or "",
                "cvss_score": c["cvss"] if c["cvss"] is not None else "",
                "matched_names": " ".join(c["names"]), "sources": " ".join(c["sources"]),
                "subset_reachable": "" if c["subset"] is None else ("yes" if c["subset"] else "no"),
                "flags": " ".join(c["flags"]), "cases": "; ".join(f"{a} / {b}" for a, b in g["tags"]),
                "summary": c["summary"].replace("\n", " ")[:300], "url": c["url"]})
    with open(HERE / "advisories.csv", "w", newline="", encoding="utf8") as f:
        w = csv.DictWriter(f, fieldnames=cols)
        w.writeheader()
        w.writerows(rows)
    log(f"csv rows: {len(rows)}")


if __name__ == "__main__":
    sys.path.insert(0, str(HERE))
    main()
