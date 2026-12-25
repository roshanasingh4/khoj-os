#!/usr/bin/env python3
"""One Markdown row from `khoj-reading coverage` (JSON lines on stdin): python3 -I coverage-table.py <model> <lang>"""
import collections
import json
import sys

rows = [json.loads(line) for line in sys.stdin if line.strip()]
words = sum(r["words"] for r in rows)
oov = sum(r["oov"] for r in rows)
common = collections.Counter(w for r in rows for w in r["oov_words"]).most_common(8)
print(f"| {sys.argv[1]} | {sys.argv[2]} | {len(rows)} | {words} | {oov} | {oov / max(1, words):.1%} | "
      f"{', '.join(w for w, _ in common)} |")
