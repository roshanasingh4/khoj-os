#!/usr/bin/env python3
"""Copy a YAML file that uses Go templates (debos recipes) to OUT, with the template parts neutralised.

Lines that are only a template action ({{- $x := ... }}) become comments, and inline {{ ... }} become a
plain scalar of the same width, so yamllint's line and column numbers still match the original file.
Usage: yaml_detemplate.py SRC OUT
"""
import re
import sys

ACTION_LINE = re.compile(r"^(\s*)\{\{-?.*?-?\}\}\s*$")
INLINE = re.compile(r"\{\{-?.*?-?\}\}")

src, out = sys.argv[1], sys.argv[2]
with open(src, encoding="utf-8") as f:
    lines = f.read().split("\n")
res = []
for line in lines:
    m = ACTION_LINE.match(line)
    if m:
        res.append(m.group(1) + "# " + "t" * max(0, len(line) - len(m.group(1)) - 2))
    else:
        res.append(INLINE.sub(lambda mm: "t" * len(mm.group(0)), line))
with open(out, "w", encoding="utf-8") as f:
    f.write("\n".join(res))
