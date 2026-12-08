#!/usr/bin/env python3
"""AREA process metrics: fetch (read-only) and compute.

Usage:
    python3 process-metrics.py fetch      # GitHub (gh api graphql) + jj -> data/*.json
    python3 process-metrics.py analyse    # data/*.json -> tables.md, results.json
    python3 process-metrics.py all        # both

Requirements: Python >= 3.9 (zoneinfo), `gh` authenticated with read access to
Holo-Org/Area and its organisation project, `jj` for the commit counts.
Nothing is written to GitHub or to the jj repository: GraphQL queries only, and
`jj --ignore-working-copy log` (no snapshot of the working copy).
Author e-mails are used in memory to map jj authors to GitHub logins and are
never written to disk.
"""
import json
import os
import subprocess
import sys
from collections import Counter, defaultdict
from datetime import datetime, timedelta, timezone
from statistics import median
from zoneinfo import ZoneInfo

HERE = os.path.dirname(os.path.abspath(__file__))
DATA = os.path.join(HERE, "data")
OWNER, REPO = "Holo-Org", "Area"
PROJECT_NUMBER = 9  # "AREA" board of the organisation
MAPS = (6, 31)  # wayfinder maps
JJ_DIR = os.environ.get("AREA_CHECKOUT", os.getcwd())
PARIS = ZoneInfo("Europe/Paris")
FEATURES = "GraphQL-Features: issue_fields,issue_types,sub_issues,issue_dependencies"
ISSUE_WIP_LIMIT = 2
PR_WIP_LIMIT = 3

# --------------------------------------------------------------------------- fetch


def gql(query, **variables):
    cmd = ["gh", "api", "graphql", "-H", FEATURES, "-f", f"query={query}"]
    for k, v in variables.items():
        if v is None:
            continue
        flag = "-F" if isinstance(v, int) else "-f"
        cmd += [flag, f"{k}={v}"]
    out = subprocess.run(cmd, capture_output=True, text=True)
    if out.returncode != 0:
        sys.exit(f"gh failed: {out.stderr.strip()[:500]}\nquery: {query[:200]}")
    res = json.loads(out.stdout)
    if res.get("errors"):
        sys.exit(f"GraphQL errors: {json.dumps(res['errors'])[:800]}")
    return res["data"]


ACTOR = "actor{__typename login}"
LOGIN = "{__typename login}"
ASSIGNEE = "{__typename ... on User{login} ... on Bot{login} ... on Mannequin{login}}"
FIELD_VALUES = """issueFieldValues(first:20){nodes{__typename
  ... on IssueFieldSingleSelectValue{name field{... on IssueFieldSingleSelect{name}}}
  ... on IssueFieldDateValue{value field{... on IssueFieldDate{name}}}
  ... on IssueFieldTextValue{value field{... on IssueFieldText{name}}}
  ... on IssueFieldNumberValue{value field{... on IssueFieldNumber{name}}}}}"""

COMMON_EVENTS = f"""__typename
  ... on AssignedEvent{{createdAt {ACTOR} assignee{ASSIGNEE}}}
  ... on UnassignedEvent{{createdAt {ACTOR} assignee{ASSIGNEE}}}
  ... on ClosedEvent{{createdAt {ACTOR} stateReason}}
  ... on ReopenedEvent{{createdAt {ACTOR}}}
  ... on LabeledEvent{{createdAt {ACTOR} label{{name}}}}
  ... on UnlabeledEvent{{createdAt {ACTOR} label{{name}}}}
  ... on IssueComment{{createdAt author{{__typename login}} body}}
  ... on ProjectV2ItemStatusChangedEvent{{createdAt {ACTOR} previousStatus status wasAutomated}}
  ... on SubIssueAddedEvent{{createdAt {ACTOR}}}
  ... on ParentIssueAddedEvent{{createdAt {ACTOR}}}
  ... on BlockedByAddedEvent{{createdAt {ACTOR}}}
  ... on BlockedByRemovedEvent{{createdAt {ACTOR}}}"""

PR_EVENTS = f"""
  ... on ReadyForReviewEvent{{createdAt {ACTOR}}}
  ... on ConvertToDraftEvent{{createdAt {ACTOR}}}
  ... on ReviewRequestedEvent{{createdAt {ACTOR} requestedReviewer{{__typename ... on User{{login}} ... on Team{{name}}}}}}
  ... on ReviewRequestRemovedEvent{{createdAt {ACTOR}}}
  ... on MergedEvent{{createdAt {ACTOR}}}
  ... on AutoMergeEnabledEvent{{createdAt {ACTOR}}}
  ... on PullRequestReview{{createdAt submittedAt state author{{__typename login}} comments{{totalCount}} body}}
"""

ISSUE_Q = (
    """query($cursor:String){repository(owner:"%s",name:"%s"){
 issues(first:20,after:$cursor,orderBy:{field:CREATED_AT,direction:ASC}){
  pageInfo{hasNextPage endCursor}
  nodes{number title state stateReason createdAt closedAt updatedAt author%s
   issueType{name} assignees(first:10){nodes{login}} labels(first:30){nodes{name}}
   milestone{title dueOn} parent{number}
   subIssues(first:100){totalCount nodes{number}}
   blockedBy(first:20){nodes{number state}}
   %s
   comments(first:100){totalCount}
   timelineItems(first:100){totalCount pageInfo{hasNextPage endCursor} nodes{%s}}}}}}"""
    % (OWNER, REPO, LOGIN, FIELD_VALUES, COMMON_EVENTS)
)

ISSUE_TL_Q = (
    """query($n:Int!,$cursor:String){repository(owner:"%s",name:"%s"){issue(number:$n){
 timelineItems(first:100,after:$cursor){pageInfo{hasNextPage endCursor} nodes{%s}}}}}"""
    % (OWNER, REPO, COMMON_EVENTS)
)

PR_Q = (
    """query($cursor:String){repository(owner:"%s",name:"%s"){
 pullRequests(first:10,after:$cursor,orderBy:{field:CREATED_AT,direction:ASC}){
  pageInfo{hasNextPage endCursor}
  nodes{number title state isDraft merged createdAt closedAt mergedAt updatedAt author%s
   mergedBy%s baseRefName headRefName additions deletions changedFiles
   assignees(first:10){nodes{login}} labels(first:30){nodes{name}}
   closingIssuesReferences(first:10){nodes{number}}
   reviewRequests(first:10){nodes{requestedReviewer{__typename ... on User{login}}}}
   commits(first:100){totalCount nodes{commit{oid committedDate authoredDate author{user{login}}}}}
   comments(first:100){totalCount}
   timelineItems(first:100){totalCount pageInfo{hasNextPage endCursor} nodes{%s %s}}}}}}"""
    % (OWNER, REPO, LOGIN, LOGIN, COMMON_EVENTS, PR_EVENTS)
)

PR_TL_Q = (
    """query($n:Int!,$cursor:String){repository(owner:"%s",name:"%s"){pullRequest(number:$n){
 timelineItems(first:100,after:$cursor){pageInfo{hasNextPage endCursor} nodes{%s %s}}}}}"""
    % (OWNER, REPO, COMMON_EVENTS, PR_EVENTS)
)

PROJECT_Q = (
    """query($cursor:String){organization(login:"%s"){projectV2(number:%d){
 title url createdAt
 items(first:50,after:$cursor){pageInfo{hasNextPage endCursor} totalCount nodes{
  id type createdAt updatedAt
  content{__typename ... on Issue{number title state createdAt closedAt}
                     ... on PullRequest{number title state createdAt closedAt mergedAt}}
  fieldValues(first:30){nodes{__typename
   ... on ProjectV2ItemFieldSingleSelectValue{name field{... on ProjectV2FieldCommon{name}}}
   ... on ProjectV2ItemFieldDateValue{date field{... on ProjectV2FieldCommon{name}}}
   ... on ProjectV2ItemFieldTextValue{text field{... on ProjectV2FieldCommon{name}}}
   ... on ProjectV2ItemFieldNumberValue{number field{... on ProjectV2FieldCommon{name}}}}}}}}}}"""
    % (OWNER, PROJECT_NUMBER)
)

# Used only to map jj author e-mails to GitHub logins (in memory, never saved).
IDENTITY_Q = (
    """query{repository(owner:"%s",name:"%s"){
 refs(refPrefix:"refs/heads/",first:100){nodes{name target{... on Commit{
  history(first:100){nodes{oid author{email user{login}}}}}}}}}}"""
    % (OWNER, REPO)
)


def paginate_top(query, path):
    nodes, cursor = [], None
    while True:
        d = gql(query, cursor=cursor)
        for p in path:
            d = d[p]
        nodes += d["nodes"]
        if not d["pageInfo"]["hasNextPage"]:
            return nodes
        cursor = d["pageInfo"]["endCursor"]


def complete_timelines(nodes, query, path):
    for n in nodes:
        tl = n["timelineItems"]
        cursor = tl["pageInfo"]["endCursor"]
        while tl["pageInfo"]["hasNextPage"]:
            d = gql(query, n=n["number"], cursor=cursor)
            for p in path:
                d = d[p]
            page = d["timelineItems"]
            tl["nodes"] += page["nodes"]
            tl["pageInfo"] = page["pageInfo"]
            cursor = page["pageInfo"]["endCursor"]
        tl["nodes"] = [e for e in tl["nodes"] if len(e) > 1]  # drop unrequested types


def dump(name, obj):
    with open(os.path.join(DATA, name), "w") as f:
        json.dump(obj, f, indent=1, sort_keys=True, ensure_ascii=False)
        f.write("\n")


def fetch_jj():
    """Commits of every visible revision, authors reduced to GitHub logins."""
    ident = gql(IDENTITY_Q)["repository"]["refs"]["nodes"]
    by_email, by_oid = {}, {}
    for ref in ident:
        for c in (ref["target"] or {}).get("history", {}).get("nodes", []):
            login = (c["author"]["user"] or {}).get("login")
            if login:
                by_email[c["author"]["email"].lower()] = login
                by_oid[c["oid"]] = login
    tmpl = (
        'commit_id ++ "\\t" ++ author.email() ++ "\\t" ++ author.timestamp().utc().format("%Y-%m-%dT%H:%M:%SZ")'
        ' ++ "\\t" ++ if(empty,"empty","nonempty") ++ "\\t" ++ parents.len() ++ "\\t"'
        ' ++ bookmarks.map(|b| b.name() ++ if(b.remote(), "@" ++ b.remote(), "")).join(",")'
        ' ++ "\\t" ++ description.first_line() ++ "\\n"'
    )
    out = subprocess.run(
        ["jj", "--ignore-working-copy", "log", "-r", "all()", "--no-graph", "-T", tmpl],
        cwd=JJ_DIR, capture_output=True, text=True,
    )
    if out.returncode != 0:
        sys.exit(f"jj failed: {out.stderr}")
    rows, unknown = [], {}
    for line in out.stdout.splitlines():
        oid, email, ts, empty, npar, books, desc = line.split("\t", 6)
        if oid == "0" * 40:
            continue  # the root commit
        email = email.lower()
        login = by_oid.get(oid) or by_email.get(email)
        if not login:
            if "dependabot" in email:
                login = "dependabot[bot]"
            else:
                unknown.setdefault(email, "unmapped-" + chr(ord("A") + len(unknown)))
                login = unknown[email]
        rows.append(dict(oid=oid, author=login, authored_at=ts, empty=empty == "empty",
                         parents=int(npar), bookmarks=books, title=desc))
    dump("jj_commits.json", rows)


def fetch():
    os.makedirs(DATA, exist_ok=True)
    meta = {"fetched_at": datetime.now(timezone.utc).isoformat(timespec="seconds"),
            "repo": f"{OWNER}/{REPO}", "project": PROJECT_NUMBER, "maps": list(MAPS)}
    repo = gql('{repository(owner:"%s",name:"%s"){createdAt}}' % (OWNER, REPO))
    meta["repo_created_at"] = repo["repository"]["createdAt"]
    dump("meta.json", meta)

    issues = paginate_top(ISSUE_Q, ("repository", "issues"))
    complete_timelines(issues, ISSUE_TL_Q, ("repository", "issue"))
    dump("issues.json", issues)

    prs = paginate_top(PR_Q, ("repository", "pullRequests"))
    complete_timelines(prs, PR_TL_Q, ("repository", "pullRequest"))
    dump("prs.json", prs)

    items = paginate_top(PROJECT_Q, ("organization", "projectV2", "items"))
    dump("project_items.json", items)

    fetch_jj()
    print(f"fetched: {len(issues)} issues, {len(prs)} PRs, {len(items)} board items")


# ------------------------------------------------------------------------ analyse


def load(name):
    with open(os.path.join(DATA, name)) as f:
        return json.load(f)


def ts(s):
    return datetime.fromisoformat(s.replace("Z", "+00:00")) if s else None


def paris(dt):
    return dt.astimezone(PARIS)


def pct(xs, p):
    xs = sorted(xs)
    if not xs:
        return None
    k = (len(xs) - 1) * p
    lo = int(k)
    hi = min(lo + 1, len(xs) - 1)
    return xs[lo] + (xs[hi] - xs[lo]) * (k - lo)


def dur(seconds):
    if seconds is None:
        return "n/a"
    s = abs(seconds)
    if s < 90:
        return f"{s:.0f} s"
    if s < 3600 * 1.5:
        return f"{s / 60:.0f} min"
    if s < 86400 * 2:
        return f"{s / 3600:.1f} h"
    return f"{s / 86400:.1f} d"


def stats_row(xs):
    """n, median, p90, max as formatted durations from a list of seconds."""
    if not xs:
        return ["0", "n/a", "n/a", "n/a"]
    return [str(len(xs)), dur(median(xs)), dur(pct(xs, 0.9)), dur(max(xs))]


def md(headers, rows):
    out = ["| " + " | ".join(headers) + " |", "|" + "|".join("---" for _ in headers) + "|"]
    for r in rows:
        out.append("| " + " | ".join(str(c) for c in r) + " |")
    return "\n".join(out)


def field_values(issue):
    out = {}
    for n in issue["issueFieldValues"]["nodes"]:
        if n.get("field"):
            out[n["field"]["name"]] = n.get("name") or n.get("value")
    return out


def is_bot(actor):
    return bool(actor) and actor.get("__typename") == "Bot"


def login_of(actor):
    return (actor or {}).get("login") or "ghost"


WEEKDAYS = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"]


def week_label(d):
    monday = d - timedelta(days=d.weekday())
    sunday = monday + timedelta(days=6)
    return f"W{monday.isocalendar()[1]} ({monday:%d %b}-{sunday:%d %b})"


def step_segments(deltas, start, end):
    """deltas: list of (time, +1/-1). Returns [(t0, t1, count)] covering [start, end)."""
    deltas = sorted(deltas, key=lambda x: (x[0], x[1]))  # -1 before +1 at the same instant
    segs, count, cur = [], 0, start
    for t, d in deltas:
        t = max(t, start)
        if t > cur:
            segs.append((cur, t, count))
            cur = t
        count += d
    if end > cur:
        segs.append((cur, end, count))
    return segs


def per_day_max(segs, days):
    """For each Paris date: (max count at any instant, count at end of day)."""
    out = {}
    for d in days:
        d0 = datetime(d.year, d.month, d.day, tzinfo=PARIS)
        d1 = datetime.combine(d + timedelta(days=1), datetime.min.time(), tzinfo=PARIS)
        mx, last = 0, 0
        for a, b, c in segs:
            if a < d1 and b > d0:
                mx = max(mx, c)
                last = c  # segments are chronological: the last overlap is end of day
        out[d] = (mx, last)
    return out


def window_seconds(t0, t1):
    """Seconds of [t0, t1] that fall inside the planned work window: Mon-Wed, 09:00-17:00 Paris."""
    if t1 <= t0:
        return 0.0
    total = 0.0
    d = paris(t0).date()
    while d <= paris(t1).date():
        if d.weekday() <= 2:
            a = datetime(d.year, d.month, d.day, 9, tzinfo=PARIS)
            b = datetime(d.year, d.month, d.day, 17, tzinfo=PARIS)
            total += max(0.0, (min(b, t1) - max(a, t0)).total_seconds())
        d += timedelta(days=1)
    return total


def analyse():
    meta = load("meta.json")
    issues = load("issues.json")
    prs = load("prs.json")
    items = load("project_items.json")
    jj = load("jj_commits.json")
    now = ts(meta["fetched_at"])
    by_num = {i["number"]: i for i in issues}
    R = {"fetched_at": meta["fetched_at"]}
    T = {}  # table name -> markdown

    first_day = paris(ts(meta["repo_created_at"])).date()
    last_day = paris(now).date()
    days = [first_day + timedelta(days=k) for k in range((last_day - first_day).days + 1)]

    def events(issue, *kinds):
        return [e for e in issue["timelineItems"]["nodes"] if e["__typename"] in kinds]

    # ---------------------------------------------------------------- (a) wayfinder
    wf_field = lambda i: field_values(i).get("Wayfinder")
    tickets = {}  # number -> map number
    for m in MAPS:
        for s in by_num[m]["subIssues"]["nodes"]:
            tickets[s["number"]] = m
    orphans = [i["number"] for i in issues
               if i["issueType"]["name"] == "Question" and i["number"] not in tickets
               and i["number"] not in MAPS]
    # first assignment time and who assigned
    def first_assign(i):
        a = events(i, "AssignedEvent")
        return min((ts(e["createdAt"]) for e in a), default=None)

    def resolution_comment(i):
        """(has any comment within 5 min of closing, formatted as Resolution/Answer/Resolved)."""
        closed = ts(i["closedAt"])
        near = [e for e in events(i, "IssueComment")
                if abs((ts(e["createdAt"]) - closed).total_seconds()) <= 300 and not is_bot(e["author"])]
        formatted = [e for e in near if e["body"].lstrip().lower().startswith(("## resolution", "## answer", "resolved"))]
        anyc = [e for e in events(i, "IssueComment") if not is_bot(e["author"])]
        return bool(near), bool(formatted), bool(anyc)

    rows_a1, rows_a2, rows_a3, rows_a4 = [], [], [], []
    wf = {}
    for m in MAPS:
        nums = sorted(n for n, mm in tickets.items() if mm == m)
        types = Counter(wf_field(by_num[n]) or "(unset)" for n in nums)
        for t in sorted(types):
            sel = [n for n in nums if (wf_field(by_num[n]) or "(unset)") == t]
            cl = [n for n in sel if by_num[n]["state"] == "CLOSED"]
            rows_a1.append([f"#{m}", t, len(sel), len(cl), len(sel) - len(cl)])
        cl = [n for n in nums if by_num[n]["state"] == "CLOSED"]
        rows_a1.append([f"**#{m} total**", "", f"**{len(nums)}**", f"**{len(cl)}**", f"**{len(nums) - len(cl)}**"])
        lead = [(ts(by_num[n]["closedAt"]) - ts(by_num[n]["createdAt"])).total_seconds() for n in cl]
        # a ticket assigned only after it was closed (#4, #21) has no claim-to-close interval
        claim = [(ts(by_num[n]["closedAt"]) - first_assign(by_num[n])).total_seconds()
                 for n in cl if first_assign(by_num[n]) and first_assign(by_num[n]) <= ts(by_num[n]["closedAt"])]
        lag = [(first_assign(by_num[n]) - ts(by_num[n]["createdAt"])).total_seconds()
               for n in nums if first_assign(by_num[n]) and first_assign(by_num[n]) <= (
                   ts(by_num[n]["closedAt"]) if by_num[n]["closedAt"] else now)]
        inwin = [window_seconds(ts(by_num[n]["createdAt"]), ts(by_num[n]["closedAt"])) for n in cl]
        rows_a2.append([f"#{m}", "created to closed"] + stats_row(lead))
        rows_a2.append([f"#{m}", "created to closed, planned-window time only (Mon-Wed 09-17)"] + stats_row(inwin))
        rows_a2.append([f"#{m}", "first assigned to closed"] + stats_row(claim))
        rows_a2.append([f"#{m}", "created to first assigned"] + stats_row(lag))
        wf[m] = dict(n=len(nums), closed=len(cl), lead_seconds=lead)
    # all tickets together and by type
    cl_all = [n for n in tickets if by_num[n]["state"] == "CLOSED"]
    lead_all = [(ts(by_num[n]["closedAt"]) - ts(by_num[n]["createdAt"])).total_seconds() for n in cl_all]
    rows_a2.append(["both", "created to closed"] + stats_row(lead_all))
    for t in ("research", "grilling", "prototype", "task"):
        xs = [(ts(by_num[n]["closedAt"]) - ts(by_num[n]["createdAt"])).total_seconds()
              for n in cl_all if wf_field(by_num[n]) == t]
        rows_a2.append(["both", f"created to closed, `{t}`"] + stats_row(xs))
    # creation bursts: tickets created within 5 minutes of the previous one
    ct = sorted((ts(by_num[n]["createdAt"]), n) for n in tickets)
    bursts, cur = [], [ct[0]]
    for a in ct[1:]:
        if (a[0] - cur[-1][0]).total_seconds() <= 300:
            cur.append(a)
        else:
            bursts.append(cur)
            cur = [a]
    bursts.append(cur)
    R["wayfinder_creation_bursts"] = [
        dict(start=paris(b[0][0]).isoformat(timespec="minutes"), n=len(b)) for b in bursts if len(b) >= 3]
    # resolution comments
    res_rows = []
    for m in MAPS:
        cl = [n for n, mm in tickets.items() if mm == m and by_num[n]["state"] == "CLOSED"]
        near = fmt = anyc = 0
        for n in cl:
            a, b, c = resolution_comment(by_num[n])
            near += a
            fmt += b
            anyc += c
        res_rows.append([f"#{m}", len(cl), f"{near}", f"{fmt}", f"{anyc}"])
        rows_a3.append(res_rows[-1])
    late = [n for n in cl_all if not resolution_comment(by_num[n])[0]]
    R["wayfinder_no_comment_at_close"] = late
    # open tickets
    for n in sorted(n for n in tickets if by_num[n]["state"] == "OPEN"):
        i = by_num[n]
        blockers = [b["number"] for b in i["blockedBy"]["nodes"] if b["state"] == "OPEN"]
        rows_a4.append([f"#{n}", f"#{tickets[n]}", wf_field(i), dur((now - ts(i["createdAt"])).total_seconds()),
                        ", ".join(a["login"] for a in i["assignees"]["nodes"]) or "none",
                        ", ".join(f"#{b}" for b in blockers) or "none", i["comments"]["totalCount"]])
    open_age = defaultdict(list)
    for n in tickets:
        if by_num[n]["state"] == "OPEN":
            open_age[tickets[n]].append((now - ts(by_num[n]["createdAt"])).total_seconds())
    rows_a4s = [[f"#{m}", len(v), dur(median(v)), dur(max(v)),
                 sum(1 for n in tickets if tickets[n] == m and by_num[n]["state"] == "OPEN" and by_num[n]["assignees"]["nodes"])]
                for m, v in sorted(open_age.items())]
    wd = Counter(paris(ts(by_num[n]["closedAt"])).weekday() for n in cl_all)
    closers = Counter(login_of(next((e["actor"] for e in events(by_num[n], "ClosedEvent")), None)) for n in cl_all)
    T["a_weekday"] = md(["Weekday"] + WEEKDAYS, [["Tickets closed (both maps)"] + [wd[k] for k in range(7)]])
    T["a_closers"] = md(["Closed by"] + sorted(closers), [["Tickets (both maps)"] + [closers[k] for k in sorted(closers)]])
    T["a_counts"] = md(["Map", "Wayfinder type", "Tickets", "Closed", "Open"], rows_a1)
    T["a_times"] = md(["Map", "Interval", "n", "Median", "p90", "Max"], rows_a2)
    T["a_resolution"] = md(["Map", "Closed tickets", "Comment within 5 min of closing",
                            "...of which headed Resolution/Answer/Resolved", "Any comment at all"], rows_a3)
    T["a_open_summary"] = md(["Map", "Open tickets", "Median age", "Oldest", "Assigned"], rows_a4s)
    T["a_open"] = md(["Ticket", "Map", "Type", "Age", "Assignee", "Open blockers", "Comments"], rows_a4)
    R["wayfinder"] = {str(m): dict(n=v["n"], closed=v["closed"]) for m, v in wf.items()}
    R["wayfinder_orphan_questions"] = orphans

    # ---------------------------------------------------------------- (b) board
    kinds = Counter()
    for it in items:
        st = {(n.get("field") or {}).get("name"): n.get("name") or n.get("date") for n in it["fieldValues"]["nodes"]
              if n.get("field")}
        kinds[(it["type"], st.get("Status"))] += 1
    T["b_board"] = md(["Item type", "Board Status", "Items"], [[a, b, c] for (a, b), c in sorted(kinds.items())])
    agile = [i for i in issues if i["issueType"]["name"] == "Agile"]
    item_by_num = {it["content"]["number"]: it for it in items if it["type"] == "ISSUE"}
    rows_b = []
    for i in agile:
        it = item_by_num.get(i["number"])
        st = {(n.get("field") or {}).get("name"): n.get("name") or n.get("date") for n in it["fieldValues"]["nodes"]
              if n.get("field")} if it else {}
        prefix = i["title"].split("]")[0].lstrip("[") if i["title"].startswith("[") else "none"
        lead = (ts(i["closedAt"]) - ts(i["createdAt"])).total_seconds() if i["closedAt"] else None
        cyc = None
        if st.get("Start date") and st.get("End date"):
            cyc = (datetime.fromisoformat(st["End date"]) - datetime.fromisoformat(st["Start date"])).days
        trans = [(e["status"]) for e in events(i, "ProjectV2ItemStatusChangedEvent")]
        rows_b.append([f"#{i['number']}", prefix, field_values(i).get("Hierarchy", "unset"),
                       "yes" if it else "no", i["state"].lower(),
                       paris(ts(i["createdAt"])).strftime("%d %b %H:%M"),
                       dur(lead), st.get("Start date", "unset"), st.get("End date", "unset"),
                       "n/a" if cyc is None else f"{cyc} d", " > ".join(trans) or "none",
                       len(i["assignees"]["nodes"])])
    T["b_agile"] = md(["Issue", "Title prefix", "Hierarchy field", "On board", "State", "Created (Paris)",
                       "Lead time", "Start date", "End date", "Cycle time", "Status changes seen", "Assignees"], rows_b)
    R["agile"] = dict(n=len(agile), with_start_date=sum(1 for r in rows_b if r[7] != "unset"),
                      with_end_date=sum(1 for r in rows_b if r[8] != "unset"),
                      with_hierarchy=sum(1 for r in rows_b if r[2] != "unset"))
    # all issues lead time, per type
    rows_lt = []
    for t in ("Question", "Agile"):
        xs = [(ts(i["closedAt"]) - ts(i["createdAt"])).total_seconds() for i in issues
              if i["issueType"]["name"] == t and i["closedAt"]]
        rows_lt.append([t] + stats_row(xs))
    T["b_lead_all"] = md(["Issue type", "Closed n", "Median", "p90", "Max"], rows_lt)

    # throughput per ISO week (Monday start, Paris)
    weeks = defaultdict(Counter)
    for i in issues:
        t = i["issueType"]["name"]
        weeks[week_label(paris(ts(i["createdAt"])).date())]["issues opened"] += 1
        if i["closedAt"]:
            w = week_label(paris(ts(i["closedAt"])).date())
            weeks[w]["issues closed"] += 1
            if t == "Agile":
                weeks[w]["Agile closed"] += 1
            if i["number"] in tickets:
                weeks[w]["wayfinder tickets closed"] += 1
    for p in prs:
        weeks[week_label(paris(ts(p["createdAt"])).date())]["PRs opened"] += 1
        if p["mergedAt"]:
            weeks[week_label(paris(ts(p["mergedAt"])).date())]["PRs merged"] += 1
        elif p["closedAt"]:
            weeks[week_label(paris(ts(p["closedAt"])).date())]["PRs closed unmerged"] += 1
    cols = ["issues opened", "issues closed", "wayfinder tickets closed", "Agile closed",
            "PRs opened", "PRs merged", "PRs closed unmerged"]
    T["b_throughput"] = md(["Week (Paris)"] + cols, [[w] + [weeks[w][c] for c in cols] for w in sorted(weeks)])
    R["throughput_weeks"] = {w: dict(weeks[w]) for w in weeks}

    # ---------------------------------------------------------------- (c) WIP
    # issues: open and assigned, per person
    segs_by_person, ever_assigned, assign_info = defaultdict(list), defaultdict(set), []
    for i in issues:
        ev = sorted(events(i, "AssignedEvent", "UnassignedEvent", "ClosedEvent", "ReopenedEvent"),
                    key=lambda e: e["createdAt"])
        assigned, is_open, active = set(), True, {}
        t_created = ts(i["createdAt"])
        for e in ev:
            t = ts(e["createdAt"])
            k = e["__typename"]
            if k == "AssignedEvent":
                who = e["assignee"].get("login")
                assigned.add(who)
                ever_assigned[who].add(i["number"])
                assign_info.append(dict(issue=i["number"], who=who, by=login_of(e["actor"]),
                                        lag=(t - t_created).total_seconds()))
            elif k == "UnassignedEvent":
                assigned.discard(e["assignee"].get("login"))
            elif k == "ClosedEvent":
                is_open = False
            elif k == "ReopenedEvent":
                is_open = True
            want = assigned if is_open else set()
            for p in list(active):
                if p not in want:
                    segs_by_person[p].append((active.pop(p), t, i["number"]))
            for p in want:
                if p not in active:
                    active[p] = t
        for p, t0 in active.items():
            segs_by_person[p].append((t0, now + timedelta(days=3650), i["number"]))
    start = datetime(first_day.year, first_day.month, first_day.day, tzinfo=PARIS)
    end = now  # open intervals are cut at the moment of the fetch
    people = sorted(segs_by_person)
    wip_days, rows_c1 = {}, []
    for p in people:
        deltas = []
        for a, b, n in segs_by_person[p]:
            deltas += [(a, 1), (min(b, end), -1)]
        sg = step_segments(deltas, start, end)
        pdm = per_day_max(sg, days)
        wip_days[p] = pdm
        mx = max(c for _, _, c in sg)
        t_first = next((paris(a) for a, b, c in sg if c == mx), None)
        over = [d for d, (m, _) in pdm.items() if m > ISSUE_WIP_LIMIT]
        over_end = [d for d, (_, l) in pdm.items() if l > ISSUE_WIP_LIMIT]
        over_mw = [d for d in over if d.weekday() <= 2]
        with_any = [d for d, (m, _) in pdm.items() if m >= 1]
        rows_c1.append([p, len(ever_assigned[p]), mx, t_first.strftime("%a %d %b %H:%M"),
                        f"{len(over)} of {len(with_any)}", f"{len(over_mw)}", f"{len(over_end)}",
                        dur(sum((b - a).total_seconds() for a, b, c in sg if c > ISSUE_WIP_LIMIT and b <= end + timedelta(seconds=1)))])
    T["c_issue_wip"] = md(["Person", "Issues ever assigned", "Max open assigned at once", "First reached max (Paris)",
                           f"Days with > {ISSUE_WIP_LIMIT} at any instant, of days with 1+ assigned", "...of which Mon-Wed",
                           f"Days ending with > {ISSUE_WIP_LIMIT}", f"Time spent above {ISSUE_WIP_LIMIT}"], rows_c1)
    rows_c2 = []
    for d in days:
        rows_c2.append([f"{WEEKDAYS[d.weekday()]} {d:%d %b}"] + [
            f"{wip_days[p][d][0]} / {wip_days[p][d][1]}" for p in people])
    T["c_issue_wip_days"] = md(["Day (Paris)"] + [f"{p} (max / end)" for p in people], rows_c2)
    # who assigned whom
    ai = assign_info
    self_a = sum(1 for a in ai if a["who"] == a["by"])
    by_other = [a for a in ai if a["who"] != a["by"]]
    lags = [a["lag"] for a in ai]
    rows_ai = [["assignments (events)", len(ai)],
               ["self-assigned", self_a],
               ["assigned by someone else", len(by_other)],
               ["assigned within 60 s of the issue's creation", sum(1 for a in ai if a["lag"] <= 60)],
               ["assigned more than 1 h after creation", sum(1 for a in ai if a["lag"] > 3600)],
               ["unassignments", sum(len(events(i, "UnassignedEvent")) for i in issues)]]
    closed_assigned = [i for i in issues if i["closedAt"] and first_assign(i)]
    retro = [i["number"] for i in closed_assigned
             if 0 <= (ts(i["closedAt"]) - first_assign(i)).total_seconds() <= 600]
    after = [i["number"] for i in closed_assigned if first_assign(i) > ts(i["closedAt"])]
    rows_ai += [["closed issues that were ever assigned", len(closed_assigned)],
                ["...first assigned 0-10 min before being closed (claim made at the end)", len(retro)],
                ["...first assigned after being closed", f"{len(after)} ({', '.join('#' + str(n) for n in after)})"]]
    R["retroactive_claims"] = dict(closed_assigned=len(closed_assigned), within_10min=retro, after_close=after)
    T["c_assign"] = md(["Assignment facts", "Count"], rows_ai)
    R["wip_issue"] = {p: dict(max=int(r[2]), days_over=r[4], mon_wed_days_over=r[5], days_ending_over=r[6])
                      for p, r in zip(people, rows_c1)}
    R["assignments"] = dict(total=len(ai), self=self_a, by_other=len(by_other))
    agile_assigned = sum(len(i["assignees"]["nodes"]) for i in agile)
    R["agile_ever_assigned"] = sum(1 for i in agile if events(i, "AssignedEvent"))

    # pull requests in review: open and not draft
    def pr_state(p):
        ev = sorted(events(p, "ReadyForReviewEvent", "ConvertToDraftEvent", "ClosedEvent", "ReopenedEvent"),
                    key=lambda e: e["createdAt"])
        first_draft = next((e["__typename"] for e in ev if e["__typename"] in
                            ("ReadyForReviewEvent", "ConvertToDraftEvent")), None)
        draft = (first_draft == "ReadyForReviewEvent") if first_draft else p["isDraft"]
        t0 = ts(p["createdAt"])
        is_open, ready_at, segs = True, None, []
        if not draft:
            ready_at = t0
        initially_draft = draft
        cur = t0 if not draft else None
        for e in ev:
            t = ts(e["createdAt"])
            k = e["__typename"]
            if k == "ReadyForReviewEvent":
                draft = False
            elif k == "ConvertToDraftEvent":
                draft = True
            elif k == "ClosedEvent":
                is_open = False
            elif k == "ReopenedEvent":
                is_open = True
            should = is_open and not draft
            if should and cur is None:
                cur = t
            elif not should and cur is not None:
                segs.append((cur, t))
                cur = None
        if cur is not None:
            segs.append((cur, now + timedelta(days=3650)))
        ready = next((ts(e["createdAt"]) for e in ev if e["__typename"] == "ReadyForReviewEvent"), None)
        return segs, (t0 if not initially_draft else ready), initially_draft

    pr_segs = {p["number"]: pr_state(p) for p in prs}

    def team_pr_wip(include_bots):
        d = []
        for p in prs:
            if not include_bots and is_bot(p["author"]):
                continue
            for a, b in pr_segs[p["number"]][0]:
                d += [(a, 1), (min(b, end), -1)]
        return step_segments(d, start, end)

    rows_c3 = []
    for label, inc in (("all pull requests", True), ("excluding Dependabot", False)):
        sg = team_pr_wip(inc)
        pdm = per_day_max(sg, days)
        mx = max(c for _, _, c in sg)
        over = [d for d, (m, _) in pdm.items() if m > PR_WIP_LIMIT]
        over_end = [d for d, (_, l) in pdm.items() if l > PR_WIP_LIMIT]
        t_first = next((paris(a) for a, b, c in sg if c == mx), None)
        rows_c3.append([label, mx, t_first.strftime("%a %d %b %H:%M"), len(over), len(over_end),
                        len(sg) and f"{sum((b - a).total_seconds() * c for a, b, c in sg) / 3600:.0f} PR-hours"])
        if inc:
            pr_days = pdm
            R["wip_pr"] = dict(max=mx, days_over=len(over))
    T["c_pr_wip"] = md(["Scope", "Max in review at once", "First reached max (Paris)",
                        f"Days with > {PR_WIP_LIMIT} at any instant", f"Days ending with > {PR_WIP_LIMIT}",
                        "Total time in review"], rows_c3)
    T["c_pr_wip_days"] = md(["Day (Paris)", "PRs in review (max / end)"],
                            [[f"{WEEKDAYS[d.weekday()]} {d:%d %b}", f"{pr_days[d][0]} / {pr_days[d][1]}"] for d in days])

    # ---------------------------------------------------------------- (d) pull requests
    rows_d, lat_first, lat_end, lat_merge, lat_first_w, lat_end_w = [], [], [], [], [], []
    merged_via_cmd, cmd_attempts = [], 0
    reviews_per_pr = []
    for p in prs:
        author = login_of(p["author"])
        segs, ready, init_draft = pr_segs[p["number"]]
        t0 = ready  # the moment the PR first asked for review
        evs = sorted(p["timelineItems"]["nodes"], key=lambda e: e["createdAt"])
        revs = [e for e in evs if e["__typename"] == "PullRequestReview" and not is_bot(e["author"])
                and login_of(e["author"]) != author and e["state"] != "PENDING"]
        cmts = [e for e in evs if e["__typename"] == "IssueComment" and not is_bot(e["author"])
                and login_of(e["author"]) != author]
        feedback = sorted([ts(e["submittedAt"] or e["createdAt"]) for e in revs] + [ts(e["createdAt"]) for e in cmts])
        first_rev = min((ts(e["submittedAt"] or e["createdAt"]) for e in revs), default=None)
        end_t = ts(p["mergedAt"] or p["closedAt"])
        cmd_c = [e for e in evs if e["__typename"] == "IssueComment" and not is_bot(e["author"])
                 and e["body"].strip().startswith("/merge")]
        cmd_attempts += len(cmd_c)
        via = bool(p["mergedAt"]) and any(0 <= (ts(p["mergedAt"]) - ts(c["createdAt"])).total_seconds() <= 600
                                          and is_bot(next((e["actor"] for e in evs if e["__typename"] == "MergedEvent"), None))
                                          for c in cmd_c)
        if via:
            merged_via_cmd.append(p["number"])
        if t0 and first_rev:
            lat_first.append((first_rev - t0).total_seconds())
            lat_first_w.append(window_seconds(t0, first_rev))
        if end_t and t0:
            lat_end.append((end_t - ts(p["createdAt"])).total_seconds())
            lat_end_w.append(window_seconds(ts(p["createdAt"]), end_t))
            if p["mergedAt"]:
                lat_merge.append((end_t - ts(p["createdAt"])).total_seconds())
        reviews_per_pr.append(len(revs))
        fin = "merged" if p["mergedAt"] else p["state"].lower()
        rows_d.append([f"#{p['number']}", author, "bot" if is_bot(p["author"]) else "human", fin,
                       "draft at start" if init_draft else "ready at start",
                       paris(ts(p["createdAt"])).strftime("%a %d %b %H:%M"),
                       dur((first_rev - t0).total_seconds()) if (t0 and first_rev) else ("no review" if not revs else "n/a"),
                       dur(window_seconds(t0, first_rev)) if (t0 and first_rev) else "n/a",
                       dur((end_t - ts(p["createdAt"])).total_seconds()) if end_t else f"open {dur((now - ts(p['createdAt'])).total_seconds())}",
                       len(revs), ",".join(sorted({login_of(e['author']) for e in revs})) or "none",
                       "yes" if via else ("refused" if cmd_c else "no")])
    T["d_prs"] = md(["PR", "Author", "Kind", "Outcome", "Start state", "Opened (Paris)", "To first review",
                     "...planned-window time only", "Open to merge/close", "Reviews", "Reviewers", "`/merge`"], rows_d)
    merged = [p for p in prs if p["mergedAt"]]
    cmd_lat = []
    for p in prs:
        if p["number"] in merged_via_cmd:
            cs = [ts(e["createdAt"]) for e in p["timelineItems"]["nodes"]
                  if e["__typename"] == "IssueComment" and e["body"].strip().startswith("/merge") and not is_bot(e["author"])]
            cmd_lat.append((ts(p["mergedAt"]) - max(cs)).total_seconds())
    rows_ds = [["PRs opened", len(prs)], ["merged", len(merged)],
               ["closed without merging", sum(1 for p in prs if p["state"] == "CLOSED" and not p["mergedAt"])],
               ["still open", sum(1 for p in prs if p["state"] == "OPEN")],
               ["merged through a `/merge` comment", f"{len(merged_via_cmd)} ({', '.join('#' + str(n) for n in merged_via_cmd)})"],
               ["`/merge` comments by humans (incl. refused)", cmd_attempts],
               ["`/merge` comment to merge, per PR", ", ".join(dur(x) for x in cmd_lat) or "n/a"],
               ["merged without any review by someone else",
                sum(1 for k, p in zip(reviews_per_pr, prs) if p["mergedAt"] and k == 0)]]
    ts_first = stats_row(lat_first)
    ts_end = stats_row(lat_end)
    rows_dl = [["opened (or ready) to first review", *ts_first],
               ["...counting only planned-window time (Mon-Wed 09-17)", *stats_row(lat_first_w)],
               ["opened to merge or close", *ts_end],
               ["...counting only planned-window time", *stats_row(lat_end_w)],
               ["opened to merge (merged only)", *stats_row(lat_merge)],
               ["reviews per PR (non-author, humans): median / max",
                str(len(reviews_per_pr)), f"{median(reviews_per_pr):g}", "n/a", f"{max(reviews_per_pr)}"]]
    T["d_pr_summary"] = md(["Measure", "n", "Median", "p90", "Max"], rows_dl)
    T["d_pr_counts"] = md(["PR outcome", "Count"], rows_ds)
    R["prs"] = dict(n=len(prs), merged=len(merged), via_merge_cmd=merged_via_cmd)

    # ---------------------------------------------------------------- (e) contributions
    commits = [j for j in jj if not j["empty"]]
    squash = [j for j in commits if j["title"].rstrip().endswith(")") and "(#" in j["title"][-8:]]
    sq_oids = {j["oid"] for j in squash}
    work = [j for j in commits if j["oid"] not in sq_oids]
    cnt = defaultdict(Counter)
    for j in jj:
        cnt[j["author"]]["revisions (all)"] += 1
        if j["empty"]:
            cnt[j["author"]]["empty revisions"] += 1
        elif j["oid"] in sq_oids:
            cnt[j["author"]]["squash commits on main"] += 1
        else:
            cnt[j["author"]]["non-empty work commits"] += 1
    issue_cr, pr_cr = Counter(), Counter()
    comments, reviews_c, closes, assigns, merges = Counter(), Counter(), Counter(), Counter(), Counter()
    for i in issues:
        issue_cr[login_of(i["author"])] += 1
        for e in i["timelineItems"]["nodes"]:
            k = e["__typename"]
            if k == "IssueComment" and not is_bot(e["author"]):
                comments[login_of(e["author"])] += 1
            elif k == "ClosedEvent" and not is_bot(e["actor"]):
                closes[login_of(e["actor"])] += 1
            elif k == "AssignedEvent" and not is_bot(e["actor"]):
                assigns[login_of(e["actor"])] += 1
    for p in prs:
        pr_cr[login_of(p["author"])] += 1
        for e in p["timelineItems"]["nodes"]:
            k = e["__typename"]
            if k == "IssueComment" and not is_bot(e["author"]):
                comments[login_of(e["author"])] += 1
            elif k == "PullRequestReview" and not is_bot(e["author"]) and login_of(e["author"]) != login_of(p["author"]):
                reviews_c[login_of(e["author"])] += 1
    humans = sorted({*cnt, *issue_cr, *pr_cr, *comments, *reviews_c} - {"dependabot[bot]", "dependabot"})
    rows_e = [[h, cnt[h]["non-empty work commits"], cnt[h]["squash commits on main"], cnt[h]["empty revisions"],
               cnt[h]["revisions (all)"], issue_cr[h], pr_cr[h], comments[h], reviews_c[h], closes[h], assigns[h]]
              for h in humans]
    rows_e.append(["(total humans)"] + [sum(r[k] for r in rows_e) for k in range(1, 11)])
    T["e_contrib"] = md(["Login", "Work commits", "Squash commits on main", "Empty revisions", "All revisions",
                         "Issues opened", "PRs opened", "Comments", "Reviews given", "Issues closed (as actor)",
                         "Assignments made"], rows_e)
    bots = Counter(j["author"] for j in jj if j["author"].endswith("[bot]"))
    R["contrib"] = {h: dict(work_commits=cnt[h]["non-empty work commits"], issues=issue_cr[h], prs=pr_cr[h],
                            comments=comments[h], reviews=reviews_c[h]) for h in humans}
    R["revisions_total"] = len(jj)
    R["bot_revisions"] = dict(bots)
    R["jj_range"] = [min(j["authored_at"] for j in jj), max(j["authored_at"] for j in jj)]

    # ---------------------------------------------------------------- (f) rhythm
    act = []  # (time, kind, login)
    for j in work:
        if not j["author"].endswith("[bot]"):
            act.append((ts(j["authored_at"]), "commit", j["author"]))
    for i in issues:
        if not is_bot(i["author"]):
            act.append((ts(i["createdAt"]), "issue opened", login_of(i["author"])))
        for e in i["timelineItems"]["nodes"]:
            k = e["__typename"]
            if k == "IssueComment" and not is_bot(e["author"]):
                act.append((ts(e["createdAt"]), "comment", login_of(e["author"])))
            elif k in ("ClosedEvent", "ReopenedEvent", "AssignedEvent", "UnassignedEvent") and not is_bot(e["actor"]):
                act.append((ts(e["createdAt"]), "issue state/assignment", login_of(e["actor"])))
    for p in prs:
        if not is_bot(p["author"]):
            act.append((ts(p["createdAt"]), "PR opened", login_of(p["author"])))
        merged_by_human = False
        for e in p["timelineItems"]["nodes"]:
            k = e["__typename"]
            if k == "IssueComment" and not is_bot(e["author"]):
                act.append((ts(e["createdAt"]), "comment", login_of(e["author"])))
            elif k == "PullRequestReview" and not is_bot(e["author"]):
                act.append((ts(e["submittedAt"] or e["createdAt"]), "review", login_of(e["author"])))
            elif k == "MergedEvent" and not is_bot(e["actor"]):
                act.append((ts(e["createdAt"]), "PR merge/close", login_of(e["actor"])))
                merged_by_human = True
            elif k == "ClosedEvent" and not is_bot(e["actor"]) and not p["mergedAt"]:
                act.append((ts(e["createdAt"]), "PR merge/close", login_of(e["actor"])))
    R["activity_events"] = len(act)
    kinds_c = Counter(k for _, k, _ in act)
    T["f_kinds"] = md(["Activity kind", "Events"], [[k, v] for k, v in sorted(kinds_c.items(), key=lambda x: -x[1])]
                      + [["**total**", len(act)]])

    def bucket(h):
        for lo, hi, name in ((0, 9, "00-09"), (9, 12, "09-12"), (12, 14, "12-14"), (14, 17, "14-17"),
                             (17, 19, "17-19"), (19, 24, "19-24")):
            if lo <= h < hi:
                return name
    bks = ["00-09", "09-12", "12-14", "14-17", "17-19", "19-24"]
    ev_wd, ph_wd = Counter(), set()
    ev_hr = Counter()
    mat_ev, mat_ph = Counter(), set()
    for t, k, who in act:
        lt = paris(t)
        ev_wd[lt.weekday()] += 1
        ev_hr[lt.hour] += 1
        mat_ev[(lt.weekday(), bucket(lt.hour))] += 1
        ph_wd.add((lt.weekday(), lt.date(), lt.hour, who))
        mat_ph.add((lt.weekday(), bucket(lt.hour), lt.date(), lt.hour, who))
    ph_by_wd = Counter(w for w, *_ in ph_wd)
    # number of each weekday present in the observation window
    present = Counter(d.weekday() for d in days)
    active_days = defaultdict(set)
    for t, k, who in act:
        active_days[paris(t).weekday()].add(paris(t).date())
    tot_ev, tot_ph = len(act), len(ph_wd)
    rows_f1 = [[WEEKDAYS[w], present[w], len(active_days[w]), ev_wd[w], f"{100 * ev_wd[w] / tot_ev:.0f}%",
                ph_by_wd[w], f"{100 * ph_by_wd[w] / tot_ph:.0f}%"] for w in range(7)]
    T["f_weekday"] = md(["Weekday", "Days in window", "Days with activity", "Events", "Share", "Person-hours", "Share"],
                        rows_f1)
    rows_f2 = []
    for w in range(7):
        rows_f2.append([WEEKDAYS[w]] + [f"{mat_ev[(w, b)]} / {sum(1 for x in mat_ph if x[0] == w and x[1] == b)}" for b in bks])
    T["f_matrix"] = md(["Weekday (events / person-hours)"] + bks, rows_f2)
    planned = sum(1 for t, *_ in act if paris(t).weekday() <= 2 and 9 <= paris(t).hour < 17)
    mw = sum(1 for t, *_ in act if paris(t).weekday() <= 2)
    weekend = sum(1 for t, *_ in act if paris(t).weekday() >= 5)
    thu_fri = sum(1 for t, *_ in act if paris(t).weekday() in (3, 4))
    evening = sum(1 for t, *_ in act if paris(t).hour >= 19 or paris(t).hour < 7)
    ph_planned = sum(1 for w, d, h, who in ph_wd if w <= 2 and 9 <= h < 17)
    ph_mw = sum(1 for w, d, h, who in ph_wd if w <= 2)
    ph_we = sum(1 for w, d, h, who in ph_wd if w >= 5)
    ph_ev = sum(1 for w, d, h, who in ph_wd if h >= 19 or h < 7)
    rows_f3 = [["Mon-Wed, 09:00-17:00 (the planned window)", planned, f"{100 * planned / tot_ev:.0f}%", ph_planned,
                f"{100 * ph_planned / tot_ph:.0f}%"],
               ["Mon-Wed, any hour", mw, f"{100 * mw / tot_ev:.0f}%", ph_mw, f"{100 * ph_mw / tot_ph:.0f}%"],
               ["Thu-Fri", thu_fri, f"{100 * thu_fri / tot_ev:.0f}%",
                sum(1 for w, *_ in ph_wd if w in (3, 4)), f"{100 * sum(1 for w, *_ in ph_wd if w in (3, 4)) / tot_ph:.0f}%"],
               ["Sat-Sun", weekend, f"{100 * weekend / tot_ev:.0f}%", ph_we, f"{100 * ph_we / tot_ph:.0f}%"],
               ["Any day, 19:00-07:00", evening, f"{100 * evening / tot_ev:.0f}%", ph_ev, f"{100 * ph_ev / tot_ph:.0f}%"]]
    T["f_windows"] = md(["Window (Europe/Paris)", "Events", "Share", "Person-hours", "Share"], rows_f3)
    R["rhythm"] = dict(events=tot_ev, person_hours=tot_ph, planned_window_events=planned, mon_wed_events=mw,
                       weekend_events=weekend, evening_events=evening, planned_window_ph=ph_planned,
                       mon_wed_ph=ph_mw, weekend_ph=ph_we, evening_ph=ph_ev)
    rows_f4 = [[f"{h:02d}h", ev_hr[h], len({(d, who) for w, d, hh, who in ph_wd if hh == h})] for h in range(24) if ev_hr[h]]
    T["f_hours"] = md(["Hour (Paris)", "Events", "Person-hours"], rows_f4)

    # per-day activity
    day = defaultdict(Counter)
    for t, k, who in act:
        d = paris(t).date()
        day[d][k] += 1
        day[d]["events"] += 1
        day[d]["who:" + who] += 1
    for i in issues:
        day[paris(ts(i["createdAt"])).date()]["issues created (all actors)"] += 1
        if i["closedAt"]:
            day[paris(ts(i["closedAt"])).date()]["issues closed (all actors)"] += 1
    rows_f5 = []
    for d in days:
        c = day[d]
        who = sorted(k[4:] for k in c if k.startswith("who:"))
        rows_f5.append([f"{WEEKDAYS[d.weekday()]} {d:%d %b}", c["commit"], c["comment"] + c["review"],
                        c["issues created (all actors)"], c["issues closed (all actors)"],
                        c["PR opened"], c["PR merge/close"], c["events"], len(who)])
    T["f_days"] = md(["Day (Paris)", "Commits", "Comments + reviews", "Issues opened", "Issues closed",
                      "PRs opened", "PR merges/closes (human)", "Human events", "Active people"], rows_f5)
    # same-second commit bursts (author timestamps shared by several commits)
    same = Counter(j["authored_at"] for j in work)
    R["commit_timestamp_bursts"] = sum(1 for v in same.values() if v >= 3)
    R["commits_in_bursts_of_3plus"] = sum(v for v in same.values() if v >= 3)

    # ---------------------------------------------------------------- output
    with open(os.path.join(HERE, "results.json"), "w") as f:
        json.dump(R, f, indent=1, sort_keys=True, default=str)
    body = "\n\n".join(f"<!-- {k} -->\n{v}" for k, v in T.items())
    with open(os.path.join(HERE, "tables.md"), "w") as f:
        f.write(f"Tables computed at {meta['fetched_at']} (data fetched at that time).\n\n" + body + "\n")
    print("analysed: tables.md, results.json")


if __name__ == "__main__":
    cmd = sys.argv[1] if len(sys.argv) > 1 else "all"
    if cmd in ("fetch", "all"):
        fetch()
    if cmd in ("analyse", "all"):
        analyse()

