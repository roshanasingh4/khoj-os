#!/usr/bin/env python3
"""Copies the Abhrak design tokens from web/www/shared/khoj-os.css into dashboard/internal/web/static/tokens.css.

The parent dashboard runs online, where khoj-web's /shared/ is not there, so it carries its own copy of the
token blocks (light, the Indian-script size step, dark by choice and by system setting) and nothing else. Run it
after the shared tokens change; with --check (CI) it fails if the copy is out of date.
"""
import os
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
SRC = os.path.join(ROOT, "web", "www", "shared", "khoj-os.css")
DST = os.path.join(ROOT, "dashboard", "internal", "web", "static", "tokens.css")


def block_end(s, start):
    """Index just past the brace that closes the first block opened at or after start."""
    i = s.index("{", start)
    depth = 0
    while True:
        if s[i] == "{":
            depth += 1
        elif s[i] == "}":
            depth -= 1
            if depth == 0:
                return i + 1
        i += 1


def tokens(css):
    start = css.index("\n:root {") + 1
    dark = css.index(':root[data-theme="dark"] {', start)
    media = css.index("@media (prefers-color-scheme: dark)", dark)
    end = block_end(css, media)
    return css[start:end]


def main():
    css = open(SRC, encoding="utf-8").read()
    out = ("/* Generated from web/www/shared/khoj-os.css by dashboard/ci/sync-tokens.py. Do not edit: change the shared\n"
           "   tokens and run the script. */\n\n" + tokens(css) + "\n")
    if "--check" in sys.argv:
        have = open(DST, encoding="utf-8").read() if os.path.exists(DST) else ""
        if have != out:
            print("dashboard/internal/web/static/tokens.css is out of date: run dashboard/ci/sync-tokens.py", file=sys.stderr)
            sys.exit(1)
        print("ok: tokens.css matches web/www/shared/khoj-os.css")
        return
    open(DST, "w", encoding="utf-8").write(out)
    print("wrote", os.path.relpath(DST, ROOT))


if __name__ == "__main__":
    main()
