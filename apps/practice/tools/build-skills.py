#!/usr/bin/env python3
"""Checks the skill graph (skills/*.json) and writes www/data/skills.json for the app.

Checks: unique ids, known prerequisites, no prerequisite in a later class, no cycles, every generator exists in
www/js/engine/gen*.js, English and Hindi titles, the placement screen's skills exist. Usage: build-skills.py <app dir>
"""
import glob
import json
import os
import re
import sys

ORDER = ["number", "addsub", "muldiv", "factors", "fractions", "decimals", "percent", "integers", "algebra",
         "geometry", "measure", "data"]
SCREEN = ["N1.READ9", "N1.READ99", "A2.SUB2D", "M4.DIV3BY1"]


def main(app):
    gens = set()
    for f in glob.glob(os.path.join(app, "www/js/engine/gen*.js")):
        with open(f, encoding="utf-8") as fh:
            gens |= set(re.findall(r"^GEN\.([a-z0-9]+) = ", fh.read(), re.M))
    files = sorted(glob.glob(os.path.join(app, "skills/*.json")),
                   key=lambda p: (ORDER.index(os.path.basename(p)[:-5]) if os.path.basename(p)[:-5] in ORDER else 99, p))
    errors, strands, by_id = [], [], {}
    for f in files:
        with open(f, encoding="utf-8") as fh:
            doc = json.load(fh)
        st = {"id": doc["strand"], "name": doc["name"], "home": doc["home"], "skills": []}
        for k in doc["skills"]:
            sid = k["id"]
            if sid in by_id:
                errors.append(f"{sid}: duplicate id")
            if not re.fullmatch(r"[A-Z][1-8]\.[A-Z0-9_]+", sid):
                errors.append(f"{sid}: id must look like F5.EQUIV")
            if k["gen"] not in gens:
                errors.append(f"{sid}: unknown generator {k['gen']}")
            for lang in ("en", "hi"):
                if not k.get("title", {}).get(lang):
                    errors.append(f"{sid}: no {lang} title")
            if not 1 <= k["grade"] <= 8 or int(sid[1]) != k["grade"]:
                errors.append(f"{sid}: class {k['grade']} does not match the id")
            by_id[sid] = k
            st["skills"].append({x: k[x] for x in ("id", "grade", "title", "gen", "p", "prereqs", "ncert") if x in k})
        strands.append(st)
    for sid, k in by_id.items():
        for p in k.get("prereqs", []):
            if p not in by_id:
                errors.append(f"{sid}: unknown prerequisite {p}")
            elif by_id[p]["grade"] > k["grade"]:
                errors.append(f"{sid}: prerequisite {p} is in a later class")
    # Cycles
    state = {}

    def visit(s, path):
        if state.get(s) == 1:
            errors.append("cycle: " + " -> ".join(path + [s]))
            return
        if state.get(s) == 2 or s not in by_id:
            return
        state[s] = 1
        for p in by_id[s].get("prereqs", []):
            visit(p, path + [s])
        state[s] = 2
    for s in by_id:
        visit(s, [])
    for s in SCREEN:
        if s not in by_id:
            errors.append(f"placement screen skill {s} is missing")
    if errors:
        for e in errors:
            print("error:", e, file=sys.stderr)
        return 1
    out = os.path.join(app, "www/data/skills.json")
    os.makedirs(os.path.dirname(out), exist_ok=True)
    with open(out, "w", encoding="utf-8") as fh:
        json.dump({"licence": "CC BY-SA 4.0", "strands": strands}, fh, ensure_ascii=False, separators=(",", ":"))
    counts = {}
    for k in by_id.values():
        counts[k["grade"]] = counts.get(k["grade"], 0) + 1
    print(f"{len(by_id)} skills in {len(strands)} strands; by class: {dict(sorted(counts.items()))}; {os.path.getsize(out)} bytes")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1] if len(sys.argv) > 1 else os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
