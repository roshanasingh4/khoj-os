#!/usr/bin/env python3
"""The Back/Home bar (safety/extension/nav.js) runs on outside pages, where khoj-web's /shared/ is not loaded, so it
carries the few Abhrak tokens it uses. This checks that each one still equals web/www/shared/khoj-os.css: light ones
against :root, dark ones against :root[data-theme="dark"]. Run from the repo root."""
import re
import sys

TOKEN = re.compile(r"(--k-[a-z0-9-]+)\s*:\s*([^;]+);")


def block(css, opener, start=0):
    i = css.index(opener, start) + len(opener)
    depth, j = 1, i
    while depth:
        depth += {"{": 1, "}": -1}.get(css[j], 0)
        j += 1
    return css[i:j - 1], j


def tokens(text):
    text = re.sub(r"/\*.*?\*/", "", text, flags=re.S)
    return {k: " ".join(v.split()) for k, v in TOKEN.findall(text)}


shared = open("web/www/shared/khoj-os.css", encoding="utf-8").read()
light = tokens(block(shared, "\n:root {")[0])
dark = {**light, **tokens(block(shared, ':root[data-theme="dark"] {')[0])}

nav = open("safety/extension/nav.js", encoding="utf-8").read()
nav_light, end = block(nav, ":host {")
media, _ = block(nav, "@media (prefers-color-scheme: dark) {", end)
nav_dark, _ = block(media, ":host {")

bad = 0
for name, mine, theirs in (("light", tokens(nav_light), light), ("dark", tokens(nav_dark), dark)):
    if not mine:
        print(f"no {name} tokens found in nav.js")
        bad += 1
    for k, v in mine.items():
        if theirs.get(k) != v:
            print(f"::error file=safety/extension/nav.js::{name} {k} is {v!r}; khoj-os.css has {theirs.get(k)!r}")
            bad += 1
print(f"{len(tokens(nav_light))} light and {len(tokens(nav_dark))} dark tokens checked, {bad} differ")
sys.exit(1 if bad else 0)
