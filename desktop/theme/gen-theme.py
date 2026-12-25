#!/usr/bin/env python3
"""Build the desktop theme from the identity's design tokens (CI only, run by desktop/ci-prebuild.sh).

    gen-theme.py <tokens.css> <out dir>

The tokens are CSS custom properties: the top-level ":root { --k-ink: ...; }" block for the light theme and the
':root[data-theme="dark"] { ... }' block for the dark one, as in web/www/shared/khoj-os.css (the shared design
system). The --k- prefix is dropped and ALIAS maps a few template names onto the shared ones. Nothing here holds a colour of
its own: every template in desktop/theme/ refers to tokens as {{name}} (the value), {{name|over:base}} (an rgba
token flattened over an opaque one, for labwc, which needs opaque colours), {{name|hex}}, or {{light:name}} /
{{dark:name}} for a value that is the same in both themes (the lock screen and avatars).

Writes, for light and dark:
  shell-<theme>.css                       GTK stylesheet for khoj-shell
  themes/Khoj-<Theme>/labwc/themerc       labwc window decorations (+ button SVGs)
and tokens.json (both token sets).
"""
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))


# The shared design system names its tokens --k-*; the templates use the short names below. A template name that is
# not listed is the --k- token of the same name (ink, ink-2, needle, mica, surface, ...).
ALIAS = {
    "accent": "primary",           # Khoj Neel: selection, main actions, the "on" tiles
    "accent-soft": "primary-soft",
    "on-accent": "on-primary",
    "haldi": "accent",
    "line-2": "hairline",
    "sheet-line": "hairline",
    "sheet-edge": "edge",
    "field": "surface",
    "field-line": "line-strong",
    "task": "bar-bg",
    "task-solid": "bar-solid",
    "hover": "bar-hover",
    "press": "bar-press",
    "mica-inactive": "bg",
}


def top_blocks(css):
    """(selector, body) of the top-level rules only: anything inside @media or @supports is a conditional override
    (system dark preference, reduced motion, solid mode) that the desktop sets explicitly instead."""
    out, depth, sel_start, body_start, sel = [], 0, 0, 0, ""
    for i, ch in enumerate(css):
        if ch == "{":
            if depth == 0:
                sel, body_start = css[sel_start:i].strip(), i + 1
            depth += 1
        elif ch == "}":
            depth -= 1
            if depth == 0:
                out.append((sel, css[body_start:i]))
                sel_start = i + 1
        elif ch == ";" and depth == 0:
            sel_start = i + 1
    return out


def commas(v):
    """rgb(20 30 60 / .09) -> rgba(20, 30, 60, 0.09): GTK's CSS and gdk_rgba_parse take the comma form."""
    def one(m):
        p = [x for x in re.split(r"[\s,/]+", m.group(1).strip()) if x]
        if len(p) < 3:
            return m.group(0)
        a = p[3] if len(p) > 3 else "1"
        a = str(float(a[:-1]) / 100) if a.endswith("%") else str(float(a))
        return f"rgba({p[0]}, {p[1]}, {p[2]}, {a})"
    return re.sub(r"rgba?\(([^()]*)\)", one, v)


def blocks(css):
    css = re.sub(r"/\*.*?\*/", "", css, flags=re.S)
    raw = {"light": {}, "dark": {}, "hi": {}}
    for sel, body in top_blocks(css):
        if sel == ":root":
            key = "light"
        elif re.fullmatch(r':root\[data-theme="?dark"?\]|\[data-theme="?dark"?\]|html\[data-theme="?dark"?\]', sel):
            key = "dark"
        elif sel == ":root:lang(hi)":
            key = "hi"   # Hindi: larger small sizes and a taller line
        else:
            continue
        if "{" in body:
            continue
        for name, val in re.findall(r"--([a-z0-9-]+)\s*:\s*([^;]+);", body):
            raw[key][name] = " ".join(val.split())
    if not raw["light"]:
        sys.exit("no :root token block")
    out = {}
    for theme in ("light", "dark", "light-hi", "dark-hi"):
        base = theme.split("-")[0]
        t = {**raw["light"], **raw[base], **(raw["hi"] if theme.endswith("-hi") else {})}

        def resolve(v, depth=0):
            if depth > 10:
                sys.exit(f"token loop in {v}")
            return re.sub(r"var\(--([a-z0-9-]+)\)", lambda m: resolve(t.get(m.group(1), m.group(0)), depth + 1), v)
        t = {k: commas(resolve(v)) for k, v in t.items()}
        short = {}
        for k, v in t.items():
            short[k[2:] if k.startswith("k-") else k] = v
        for a, target in ALIAS.items():
            if a not in raw["light"] and target in short:
                short[a] = short[target]
        out[theme] = short
    return out


def rgba(v):
    v = v.strip()
    m = re.fullmatch(r"#([0-9a-fA-F]{6})", v)
    if m:
        h = m.group(1)
        return [int(h[i:i + 2], 16) for i in (0, 2, 4)] + [1.0]
    m = re.fullmatch(r"rgba?\(([^)]*)\)", v)
    if m:
        p = [x for x in re.split(r"[\s,/]+", m.group(1).strip()) if x]
        a = float(p[3]) if len(p) > 3 else 1.0
        return [int(float(p[0])), int(float(p[1])), int(float(p[2])), a]
    raise ValueError(f"not a colour: {v}")


def hexc(c, alpha=False):
    s = "#%02x%02x%02x" % tuple(c[:3])
    return s + ("%02x" % round(c[3] * 255) if alpha else "")


def over(top, base):
    t, b = rgba(top), rgba(base)
    a = t[3]
    return hexc([round(t[i] * a + b[i] * (1 - a)) for i in range(3)] + [1.0])


def render(text, tok, where, fixed=None):
    def sub(m):
        name, _, flt = m.group(1).partition("|")
        name = name.strip()
        t = tok
        pre, colon, rest = name.partition(":")
        if colon and fixed and pre in fixed:
            name, t = rest, fixed[pre]
        if name not in t:
            sys.exit(f"{where}: unknown token {name}")
        val = t[name]
        if flt.startswith("over:"):
            return over(val, t[flt[5:].strip()])
        if flt == "px":   # 0.8125rem -> 13px (the shared tokens are rem at a 16 px root)
            m = re.fullmatch(r"([0-9.]+)(rem|px)", val)
            if not m:
                sys.exit(f"{where}: {name} is not a length: {val}")
            v = float(m.group(1)) * (16 if m.group(2) == "rem" else 1)
            return f"{v:g}px"
        if flt == "hex":
            return hexc(rgba(val))
        if flt == "hexa":
            return hexc(rgba(val), alpha=True)
        return val
    return re.sub(r"\{\{([^}]+)\}\}", sub, text)


def main():
    src, out = sys.argv[1:3]
    tokens = blocks(open(src, encoding="utf-8").read())
    os.makedirs(out, exist_ok=True)
    with open(os.path.join(out, "tokens.json"), "w") as f:
        json.dump(tokens, f, indent=1, sort_keys=True)
    css_t = open(os.path.join(HERE, "shell.css.in"), encoding="utf-8").read()
    rc_t = open(os.path.join(HERE, "themerc.in"), encoding="utf-8").read()
    for theme in ("light", "dark", "light-hi", "dark-hi"):
        with open(os.path.join(out, f"shell-{theme}.css"), "w", encoding="utf-8") as f:
            f.write(f"/* Generated by desktop/theme/gen-theme.py from {os.path.basename(src)} ({theme}). */\n")
            f.write(render(css_t, tokens[theme], "shell.css.in", tokens))
    for theme in ("light", "dark"):
        tok = tokens[theme]
        tdir = os.path.join(out, "themes", f"Khoj-{theme.capitalize()}", "labwc")
        os.makedirs(tdir, exist_ok=True)
        with open(os.path.join(tdir, "themerc"), "w") as f:
            f.write(render(rc_t, tok, "themerc.in"))
        for fn in sorted(os.listdir(os.path.join(HERE, "buttons"))):
            if fn.endswith(".svg.in"):
                text = open(os.path.join(HERE, "buttons", fn), encoding="utf-8").read()
                # labwc 0.8 reads <button>-active.svg and <button>-inactive.svg (a plain <button>.svg is ignored,
                # and it falls back to its own 6 px bitmaps); the inactive glyphs are a step lighter.
                name = fn[:-len(".svg.in")]
                for state, t in (("active", text), ("inactive", text.replace("{{ink-2|hex}}", "{{ink-3|hex}}"))):
                    with open(os.path.join(tdir, f"{name}-{state}.svg"), "w") as f:
                        f.write(render(t, tok, fn))
    print(f"theme: {len(tokens['light'])} tokens from {src}")


if __name__ == "__main__":
    main()
