#!/usr/bin/env python3
"""Writes the integration results as a Markdown table (for $GITHUB_STEP_SUMMARY)."""
import json, sys

rows = []
for p in sys.argv[1:]:
    try:
        rows += json.load(open(p))
    except OSError:
        pass
print("## Tutor integration (CPU limited to 2 threads)\n")
print("| run | case | result | model | prompt tok | prompt tok/s | answer tok | answer tok/s | first token s | load ms |")
print("|---|---|---|---|---|---|---|---|---|---|")
for r in rows:
    t = r.get("timings") or {}
    res = "pass" if r["ok"] else ("soft fail" if r.get("soft") else "FAIL")
    if r.get("reason"):
        res += f" (refused: {r['reason']})"
    if r.get("notes"):
        res += " (" + "; ".join(r["notes"]) + ")"
    ft = r.get("first_token_s")
    print(f"| {r['label']} | {r['name']} | {res} | {r.get('model') or ''} | {t.get('prompt_tokens', '')} | "
          f"{t.get('prompt_tokens_per_second', 0):.1f} | {t.get('tokens', '')} | {t.get('tokens_per_second', 0):.1f} | "
          f"{'' if ft is None else f'{ft:.1f}'} | {t.get('load_ms', 0):.0f} |")
gen = {}
for r in rows:
    t = r.get("timings") or {}
    if t.get("tokens", 0) > 0:
        gen.setdefault(r["label"], []).append((t["tokens_per_second"], t.get("prompt_tokens_per_second", 0)))
if gen:
    print("\n| run | mean answer tok/s | mean prompt tok/s |\n|---|---|---|")
    for k, v in gen.items():
        print(f"| {k} | {sum(a for a, _ in v) / len(v):.1f} | {sum(b for _, b in v) / len(v):.1f} |")
print("\n<details><summary>Answers</summary>\n")
for r in rows:
    if r.get("answer"):
        print(f"- **{r['label']} / {r['name']}** {r.get('citations')}: {r['answer']}")
        if r.get("streamed") and r["streamed"].strip() != r["answer"].strip():
            print(f"  - streamed before checks: {r['streamed']}")
print("\n</details>")
