#!/usr/bin/env python3
"""What the organisation's pull request lint and the /merge bot cost, per pull request.

    python3 lint-outcomes.py

Reads, through `gh api`, every run of the Conventions workflow (the `lint`
check) and of the Merge workflow (the `/merge` comment) on Holo-Org/Area, and
every pull request. For each pull request it reports how many lint runs
failed and passed, how long it took from the first failed run to the next
passing one, and how its merges went. Read-only: nothing is written to GitHub.

A lint run is tied to a pull request through the run's own `pull_requests`
field, which GitHub fills for pull requests from the same repository; the
head branch is the fallback. Runs on a pull request from a fork would be
missed, and there are none so far.
"""

import json
import subprocess
import sys
from collections import defaultdict
from datetime import datetime, timezone
from statistics import median

REPO = "Holo-Org/Area"
LINT = "conventions.yml"
MERGE = "merge.yml"


def gh(path):
    out = subprocess.run(["gh", "api", "--paginate", "--slurp", path],
                         capture_output=True, text=True)
    if out.returncode != 0:
        sys.exit(out.stderr)
    return json.loads(out.stdout)


def runs(workflow):
    pages = gh(f"repos/{REPO}/actions/workflows/{workflow}/runs?per_page=100")
    return [r for page in pages for r in page["workflow_runs"]]


def when(stamp):
    return datetime.fromisoformat(stamp.replace("Z", "+00:00"))


def minutes(delta):
    return delta.total_seconds() / 60


def main():
    pulls = [p for page in gh(f"repos/{REPO}/pulls?state=all&per_page=100") for p in page]
    by_branch = {p["head"]["ref"]: p["number"] for p in pulls}
    lint = defaultdict(list)
    for r in runs(LINT):
        if r["status"] != "completed":
            continue
        numbers = [p["number"] for p in r["pull_requests"]]
        if not numbers and r["head_branch"] in by_branch:
            numbers = [by_branch[r["head_branch"]]]
        for n in numbers:
            lint[n].append((when(r["created_at"]), r["conclusion"]))
    merges = defaultdict(list)
    for r in runs(MERGE):
        if r["event"] == "issue_comment" and r["status"] == "completed":
            merges[r["display_title"]].append(r["conclusion"])

    taken = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%MZ")
    print(f"Taken {taken}. Lint runs of {LINT} on {REPO}, by pull request.\n")
    print("| Pull request | Author | State | Lint runs | Failed | Passed | Red to green |")
    print("|---|---|---|---|---|---|---|")
    fixes, failed_prs, total = [], 0, 0
    for p in sorted(pulls, key=lambda p: p["number"]):
        rs = sorted(lint.get(p["number"], []))
        failed = sum(1 for _, c in rs if c == "failure")
        passed = sum(1 for _, c in rs if c == "success")
        fix = ""
        first_red = next((t for t, c in rs if c == "failure"), None)
        if first_red:
            green = next((t for t, c in rs if c == "success" and t > first_red), None)
            if green:
                fixes.append(minutes(green - first_red))
                fix = f"{minutes(green - first_red):.0f} min"
            else:
                fix = "never green"
        state = "merged" if p["merged_at"] else p["state"]
        total += 1
        failed_prs += bool(failed)
        print(f"| #{p['number']} | {p['user']['login']} | {state} | {len(rs)} | "
              f"{failed} | {passed} | {fix} |")
    print()
    print(f"- Pull requests: {total}; with at least one failed lint run: {failed_prs}")
    if fixes:
        print(f"- Red to green: n={len(fixes)}, median {median(fixes):.0f} min, "
              f"max {max(fixes):.0f} min (wall-clock)")
    print(f"- Merge workflow runs started by a comment (skipped: not a /merge comment): "
          f"{sum(len(v) for v in merges.values())}, by conclusion: "
          + ", ".join(f"{c} {sum(v.count(c) for v in merges.values())}"
                      for c in sorted({c for v in merges.values() for c in v})))


if __name__ == "__main__":
    main()
