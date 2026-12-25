#!/usr/bin/env python3
"""Catalog strings must not mix Indic scripts (a Tamil vowel sign inside a Telugu word, a Devanagari letter in Bengali).

Usage: ci/i18n-script-mix.py [--report-only] [files...]
With no files: every */i18n/<locale>.json in git, and compliance/CONSENT*.md and compliance/PRIVACY-NOTICE*.md.

Two rules:
  locale  In a file for one locale (i18n/ta.json, CONSENT.ta.md), every Indic letter is from that locale's block:
          hi, mr Devanagari; gu Gujarati; bn Bengali; ta Tamil; te Telugu; kn Kannada. Latin, digits and punctuation
          are always fine. A language picker's names in their own scripts are allowed by key (see NAME_KEY), and
          strings listed in ci/i18n-script-mix-allow.txt (whole words in another script, such as typing examples).
  word    In every file (also the many-language CONSENT.md and PRIVACY-NOTICE.md, and en.json), one word never mixes
          two Indic blocks.
The dandas (U+0964, U+0965) are shared by the North Indian scripts and are not counted as Devanagari.
"""
import fnmatch
import json
import os
import re
import subprocess
import sys
import unicodedata

BLOCKS = [
    ("Devanagari", 0x0900, 0x097F), ("Bengali", 0x0980, 0x09FF), ("Gurmukhi", 0x0A00, 0x0A7F),
    ("Gujarati", 0x0A80, 0x0AFF), ("Oriya", 0x0B00, 0x0B7F), ("Tamil", 0x0B80, 0x0BFF),
    ("Telugu", 0x0C00, 0x0C7F), ("Kannada", 0x0C80, 0x0CFF), ("Malayalam", 0x0D00, 0x0D7F),
    ("Sinhala", 0x0D80, 0x0DFF), ("Vedic", 0x1CD0, 0x1CFF), ("Devanagari", 0xA8E0, 0xA8FF),
]
SHARED = {0x0964, 0x0965}
LOCALE_SCRIPT = {"hi": "Devanagari", "mr": "Devanagari", "gu": "Gujarati", "bn": "Bengali",
                 "ta": "Tamil", "te": "Telugu", "kn": "Kannada"}
# Keys whose value is a language's own name (a language picker): any one script is fine there.
NAME_KEY = re.compile(r"(^|[._-])(lang|language|languages|locale|native|endonym)([._-]|$)", re.I)
ALLOW_FILE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "i18n-script-mix-allow.txt")


def load_allow():
    out = []
    for line in open(ALLOW_FILE, encoding="utf-8"):
        line = line.split("#", 1)[0].strip()
        if line:
            glob, key = line.split()
            out.append((glob, key))
    return out


ALLOW = load_allow()
WORD = re.compile(r"[^\s\"'`.,;:!?()\[\]{}<>/\\|=+*&%$#@^~0-9A-Za-z-]+")


def script(ch):
    o = ord(ch)
    if o in SHARED:
        return None
    for name, lo, hi in BLOCKS:
        if lo <= o <= hi:
            return name
    return None


def locale_of(path):
    m = re.search(r"/i18n/([a-z]{2})\.json$", path) or re.search(r"(?:CONSENT|PRIVACY-NOTICE)\.([a-z]{2})\.md$", path)
    return m.group(1) if m else None


def check_text(path, where, text, loc, name_ok, out):
    want = LOCALE_SCRIPT.get(loc)
    for w in WORD.finditer(text):
        word = w.group(0)
        seen = {s for s in map(script, word) if s}
        if len(seen) > 1:
            main_s = max(seen, key=lambda s: sum(script(c) == s for c in word))
            odd = sorted({"U+%04X %s" % (ord(c), unicodedata.name(c, "?")) for c in word if script(c) not in (None, main_s)})
            out.append(f"{path}:{where}: word {word!r} mixes {', '.join(sorted(seen))} ({', '.join(odd)})")
        elif want and seen and seen != {want} and not name_ok:
            c = next(c for c in word if script(c))
            out.append(f"{path}:{where}: {script(c)} in a {loc} text: {word!r} (U+{ord(c):04X} {unicodedata.name(c, chr(63))})")


def walk(path, key, v, loc, out):
    if isinstance(v, dict):
        for k, x in v.items():
            walk(path, f"{key}.{k}" if key else k, x, loc, out)
    elif isinstance(v, list):
        for i, x in enumerate(v):
            walk(path, f"{key}[{i}]", x, loc, out)
    elif isinstance(v, str):
        ok = bool(NAME_KEY.search(key)) or any(fnmatch.fnmatchcase(path, g) and key == k for g, k in ALLOW)
        check_text(path, key, v, loc, ok, out)


def main(argv):
    report_only = "--report-only" in argv
    files = [a for a in argv if not a.startswith("--")]
    if not files:
        ls = subprocess.run(["git", "ls-files", "*/i18n/*.json", "compliance/CONSENT*.md", "compliance/PRIVACY-NOTICE*.md"],
                            capture_output=True, text=True, check=True).stdout.split()
        files = [f for f in ls if f.endswith(".md") or re.search(r"/i18n/[a-z]{2}\.json$", f)]
    out = []
    for f in files:
        loc = locale_of(f)
        text = open(f, encoding="utf-8").read()
        if f.endswith(".json"):
            walk(f, "", json.loads(text), loc, out)
        else:
            for n, line in enumerate(text.splitlines(), 1):
                check_text(f, n, line, loc, False, out)
    for line in out:
        print(("::warning::" if report_only else "::error::") + line)
    print(f"i18n script mix: {len(files)} files, {len(out)} findings{' (report only)' if report_only else ''}")
    return 1 if out and not report_only else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
