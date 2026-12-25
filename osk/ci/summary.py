#!/usr/bin/python3
"""The test's results.json as a table in the job summary (osk.yml)."""
import json
import os
import sys

r = json.load(open(sys.argv[1], encoding="utf-8"))
ok = sum(1 for x in r if x["ok"])
lines = [f"## On-screen keyboard: {ok} of {len(r)} checks passed", "", "| | Check | Detail |", "|---|---|---|"]
for x in r:
    detail = x["detail"].replace("|", "/")
    lines.append(f"| {'pass' if x['ok'] else '**FAIL**'} | {x['name']} | {detail} |")
with open(os.environ.get("GITHUB_STEP_SUMMARY", "/dev/stdout"), "a", encoding="utf-8") as f:
    f.write("\n".join(lines) + "\n")
