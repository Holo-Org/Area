#!/usr/bin/env python3
"""What the resolutions of the wayfinder maps' tickets contain.

    python3 resolution-contents.py

Reads, through `gh api graphql`, every ticket under the two wayfinder maps of
Holo-Org/Area (sub-issues of #6 and #31) and the comments on each closed one.
For each closed ticket it reports whether its comments hold a resolution, and
whether that text names alternatives, security consequences and evidence.
Map #6 asks for all three in every resolution made since the Plan defence
(1 December 2026). Read-only: nothing is written to GitHub.

A section counts when a Markdown heading or a bold lead-in contains the word,
case ignored: "Resolution" or "Answer"; "Alternative"; "Security"; "Evidence",
"Prototype", "Benchmark", "Research" or "Proof". This is a reading aid, not a
judgement of quality: a resolution that discusses security in prose without
such a heading counts as missing it.
"""

import json
import re
import subprocess
import sys
from datetime import datetime, timezone

OWNER, REPO = "Holo-Org", "Area"
MAPS = (6, 31)
SINCE = "2026-12-01"

QUERY = """
query($owner: String!, $repo: String!, $number: Int!, $after: String) {
  repository(owner: $owner, name: $repo) {
    issue(number: $number) {
      subIssues(first: 50, after: $after) {
        pageInfo { hasNextPage endCursor }
        nodes {
          number title state closedAt
          comments(first: 50) { nodes { author { login } body } }
        }
      }
    }
  }
}
"""

PATTERNS = {
    "resolution": r"resolution|answer",
    "alternatives": r"alternative",
    "security": r"security",
    "evidence": r"evidence|prototype|benchmark|research|proof",
}


def gh(number, after):
    cmd = ["gh", "api", "graphql", "-f", f"query={QUERY}",
           "-f", f"owner={OWNER}", "-f", f"repo={REPO}", "-F", f"number={number}"]
    if after:
        cmd += ["-f", f"after={after}"]
    out = subprocess.run(cmd, capture_output=True, text=True)
    if out.returncode != 0:
        sys.exit(out.stderr)
    return json.loads(out.stdout)["data"]["repository"]["issue"]["subIssues"]


def tickets(map_number):
    after = None
    while True:
        page = gh(map_number, after)
        yield from page["nodes"]
        if not page["pageInfo"]["hasNextPage"]:
            return
        after = page["pageInfo"]["endCursor"]


def headed(text, word):
    heading = re.search(rf"^#+ [^\n]*({word})", text, re.M | re.I)
    bold = re.search(rf"\*\*[^*\n]*({word})[^*\n]*\*\*", text, re.I)
    return bool(heading or bold)


def main():
    rows = []
    for map_number in MAPS:
        for t in tickets(map_number):
            if t["state"] != "CLOSED":
                continue
            humans = [c["body"] for c in t["comments"]["nodes"]
                      if c["author"] and not c["author"]["login"].endswith("[bot]")]
            text = "\n".join(humans)
            found = {k: headed(text, p) for k, p in PATTERNS.items()}
            rows.append((t["closedAt"][:10], map_number, t["number"], found))
    rows.sort()
    taken = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%MZ")
    print(f"Taken {taken}. Closed tickets under maps {MAPS}.\n")
    print("| Closed | Map | Ticket | " + " | ".join(PATTERNS) + " |")
    print("|---|---|---|" + "---|" * len(PATTERNS))
    for closed, m, n, f in rows:
        cells = " | ".join("yes" if f[k] else "no" for k in PATTERNS)
        print(f"| {closed} | #{m} | #{n} | {cells} |")
    print()
    for label, group in (("before " + SINCE, [r for r in rows if r[0] < SINCE]),
                         ("from " + SINCE, [r for r in rows if r[0] >= SINCE])):
        counts = ", ".join(f"{k} {sum(r[3][k] for r in group)}" for k in PATTERNS)
        print(f"- Closed {label}: {len(group)}; with {counts}")


if __name__ == "__main__":
    main()
