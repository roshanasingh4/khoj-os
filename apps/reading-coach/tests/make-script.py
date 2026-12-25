#!/usr/bin/env python3
"""The script engine's reading for the screenshot run: for the first story in English and Hindi, the page with the
most words among its first six, read with one word left out and one word misread.
  python3 -I make-script.py <content> <out dir>  ->  script.json (for -script-engine) and meta.json (for ui.mjs)"""
import json
import os
import sys
import unicodedata


def key(w):
    return "".join(ch for ch in w if unicodedata.category(ch)[0] in "LMN" or ch == "'").lower()


content, out = sys.argv[1], sys.argv[2]
idx = json.load(open(os.path.join(content, "index.json"), encoding="utf-8"))["languages"]
script, meta = {}, {}
for lang, wrong in (("en", "dog"), ("hi", "पानी")):
    item_id = idx[lang]["story"][0]
    item = json.load(open(os.path.join(content, lang, item_id + ".json"), encoding="utf-8"))
    n = max(range(min(6, len(item["pages"]))), key=lambda i: len(item["pages"][i]["text"].split()))
    words = [key(w) for w in item["pages"][n]["text"].split() if key(w)]
    heard = words[:2] + words[3:5] + [wrong] + words[6:]  # leaves out word 3, misreads word 6
    script[lang] = heard
    meta[lang] = {"item": item_id, "page": n + 1, "words": len(words)}
os.makedirs(out, exist_ok=True)
json.dump(script, open(os.path.join(out, "script.json"), "w", encoding="utf-8"), ensure_ascii=False)
json.dump(meta, open(os.path.join(out, "meta.json"), "w", encoding="utf-8"), ensure_ascii=False)
print(json.dumps(meta, ensure_ascii=False))
