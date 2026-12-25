#!/usr/bin/env python3
"""Re-check the reading content against a pb-source checkout.

Usage: python3 -I verify.py /path/to/pb-source [content-dir]

The pb-source checkout (github.com/global-asp/pb-source) should be at the
commit named in index.json. The script checks that:

  * every file listed in SOURCES.tsv exists and has the recorded sha256;
  * every listed file says "License: [CC-BY]" in its metadata, and its row in
    the language README says CC-BY with a link to the CC BY 4.0 licence;
  * every derived text (word, sentence, paragraph, story page) appears verbatim
    in one of its source files, after Unicode NFC and whitespace normalisation;
    story pages must match the source pages one for one;
  * index.json and the item files agree.

Python 3 standard library only. Exit status 0 when everything passes.
"""
import hashlib
import json
import os
import re
import subprocess
import sys
import unicodedata

LEVELS = ["letters", "words", "sentences", "paragraph", "story"]
DERIVED = {"words", "sentences", "paragraph", "story"}


def flat(s):
    return re.sub(r"\s+", " ", unicodedata.normalize("NFC", s)).strip()


def parse_story(text):
    parts = re.split(r"^##[ \t]*$", text, flags=re.M)
    pages, meta = [], ""
    for part in parts[1:]:
        s = part.strip()
        if s.startswith("* License"):
            meta = s
        elif s:
            pages.append(flat(s))
    return pages, meta


def main():
    if len(sys.argv) < 2:
        print(__doc__)
        return 2
    src = os.path.abspath(sys.argv[1])
    content = os.path.abspath(sys.argv[2]) if len(sys.argv) > 2 else os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    errors = []

    def err(msg):
        errors.append(msg)
        print("FAIL", msg)

    index = json.load(open(os.path.join(content, "index.json"), encoding="utf-8"))
    commit = index.get("source_commit", "")
    if os.path.isdir(os.path.join(src, ".git")):
        try:
            head = subprocess.run(["git", "-C", src, "rev-parse", "HEAD"], capture_output=True, text=True).stdout.strip()
            if head and head != commit:
                err(f"pb-source checkout is at {head}, expected {commit}")
        except OSError:
            print("note: git not available, commit not checked")

    # SOURCES.tsv
    rows = []
    with open(os.path.join(content, "SOURCES.tsv"), encoding="utf-8") as f:
        header = f.readline().rstrip("\n").split("\t")
        for line in f:
            if line.strip():
                rows.append(dict(zip(header, line.rstrip("\n").split("\t"))))
    readmes = {}
    files = {}
    by_item = {}
    for r in rows:
        path = r["pb_source_path"]
        by_item.setdefault(r["item_id"], []).append(path)
        if path in files:
            continue
        full = os.path.join(src, path)
        if not os.path.isfile(full):
            err(f"{path}: missing in pb-source checkout")
            continue
        raw = open(full, "rb").read()
        if hashlib.sha256(raw).hexdigest() != r["sha256"]:
            err(f"{path}: sha256 mismatch")
        pages, meta = parse_story(raw.decode("utf-8"))
        files[path] = pages
        lic = re.search(r"^\* License: (.*)$", meta, re.M)
        if not lic or lic.group(1).strip() != "[CC-BY]":
            err(f"{path}: licence line is {lic.group(1) if lic else 'missing'}, not [CC-BY]")
        if r["licence"] != "CC-BY-4.0":
            err(f"{path}: SOURCES.tsv licence is {r['licence']}")
        lang, fn = path.split("/", 1)
        if lang not in readmes:
            readmes[lang] = open(os.path.join(src, lang, "README.md"), encoding="utf-8").read()
        sid = fn[:4]
        m = re.search(r"^" + sid + r" \| \[.*?\]\(https://storyweaver\.org\.in/stories/([^)\s]+)\) \| \[([^\]]+)\]\(([^)]*)\)", readmes[lang], re.M)
        if not m:
            err(f"{path}: no README row")
        else:
            if m.group(2) != "CC-BY" or "creativecommons.org/licenses/by/4.0" not in m.group(3):
                err(f"{path}: README licence is {m.group(2)} {m.group(3)}")
            if m.group(1) != r["storyweaver_slug"]:
                err(f"{path}: README slug {m.group(1)} differs from SOURCES.tsv {r['storyweaver_slug']}")

    # items
    seen = set()
    for lang, levels in index["languages"].items():
        for level in LEVELS:
            for iid in levels.get(level, []):
                seen.add((lang, iid))
                p = os.path.join(content, lang, iid + ".json")
                if not os.path.isfile(p):
                    err(f"{iid}: listed in index.json but file missing")
                    continue
                raw = open(p, encoding="utf-8").read()
                if unicodedata.normalize("NFC", raw) != raw:
                    err(f"{iid}: file is not NFC")
                item = json.loads(raw)
                if item.get("id") != iid or item.get("lang") != lang or item.get("level") != level:
                    err(f"{iid}: id, lang or level field does not match index.json")
                if level not in DERIVED:
                    continue
                paths = by_item.get(iid, [])
                if not paths:
                    err(f"{iid}: no SOURCES.tsv row")
                    continue
                srcpages = [files.get(x, []) for x in paths]
                joined = [" ".join(pg) for pg in srcpages]
                if level == "story":
                    mine = [flat(pg["text"]) for pg in item["pages"]]
                    if mine not in srcpages:
                        err(f"{iid}: story pages differ from the source pages")
                    continue
                for n, pg in enumerate(item["pages"], 1):
                    texts = pg["text"].split() if level == "words" else [pg["text"]]
                    for t in texts:
                        t = flat(t)
                        if not any(t in j for j in joined):
                            err(f"{iid} page {n}: not found verbatim in its sources: {t[:60]}")
    for lang in index["languages"]:
        d = os.path.join(content, lang)
        if os.path.isdir(d):
            for fn in os.listdir(d):
                if fn.endswith(".json") and (lang, fn[:-5]) not in seen:
                    err(f"{lang}/{fn}: file not listed in index.json")

    print(f"checked {len(files)} source files, {len(seen)} items: {'OK' if not errors else str(len(errors)) + ' failure(s)'}")
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
