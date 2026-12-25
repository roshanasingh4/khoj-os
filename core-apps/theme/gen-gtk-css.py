#!/usr/bin/env python3
"""The Khoj look for the GTK 4 / libadwaita apps, from the shared design tokens (CI only, core-apps/ci-prebuild.sh).

    gen-gtk-css.py <web/www/shared/khoj-os.css> <out dir>

Writes, in <out>:
  gtk.css         for every GTK 4 app (linked as ~/.config/gtk-4.0/gtk.css by the session hook): the colours that
                  are right in light and dark alike (Khoj Neel for the accent, the danger red), shape and type.
                  libadwaita keeps its own neutrals, so an app follows light and dark live.
  khoj-light.css  the full Khoj palette for one theme (libadwaita's colour variables and the --k-* colours),
  khoj-dark.css   for Khoj Settings, which swaps them when libadwaita's theme changes.
  tokens.json

A single stylesheet cannot pick a colour by theme in GTK 4.18: there is no @media (prefers-color-scheme), and in
relative colours a channel keyword inside calc() or min() is read as 0 (core-apps CI, ci/css-probe.py), so
"rgb(from var(--window-fg-color) calc(...r...))" gives the light value in dark too."""
import json
import os
import re
import sys

# libadwaita variable -> Khoj token (the --k- name without the prefix).
COLOURS = {
    "accent-bg-color": "primary",
    "accent-fg-color": "on-primary",
    "accent-color": "primary",
    "window-bg-color": "mica",
    "view-bg-color": "surface",
    "headerbar-bg-color": "mica",
    "headerbar-backdrop-color": "mica",
    "headerbar-shade-color": "hairline",
    "headerbar-darker-shade-color": "line",
    "sidebar-bg-color": "mica",
    "sidebar-backdrop-color": "mica",
    "sidebar-shade-color": "hairline",
    "sidebar-border-color": "line",
    "secondary-sidebar-bg-color": "bg",
    "secondary-sidebar-backdrop-color": "bg",
    "card-bg-color": "surface",
    "card-shade-color": "hairline",
    "thumbnail-bg-color": "surface",
    "dialog-bg-color": "mica",
    "popover-bg-color": "sheet-solid",
    "popover-shade-color": "hairline",
    "destructive-bg-color": "danger",
    "destructive-fg-color": "on-danger",
    "destructive-color": "danger",
    "error-bg-color": "danger",
    "error-fg-color": "on-danger",
    "error-color": "danger",
    "success-bg-color": "ok",
    "success-color": "ok",
    "warning-bg-color": "accent",
    "warning-fg-color": "on-accent",
}

STATIC = """
/* Shape (khoj-os.css): controls 6 px, cards and windows 8 px, flyouts 14 px. */
:root { --window-radius: 8px; }
button, entry, spinbutton, dropdown > button, combobox > button, splitbutton > button,
splitbutton > menubutton > button, menubutton > button { border-radius: 6px; }
.card, list.boxed-list, .boxed-list, list.content, .content > row:first-child { border-radius: 8px; }
popover > contents, popover.menu > contents, popover > arrow { border-radius: 14px; }
popover.menu modelbutton, popover.menu > contents > * > modelbutton { border-radius: 6px; min-height: 36px; }
dialog.floating sheet, window.dialog.floating, .dialog-sheet { border-radius: 8px; }
toast { border-radius: 14px; }
/* Type: Noto Sans, Regular 400 and Semibold 600 only (Abhrak). */
.title-1 { font-size: 26px; font-weight: 600; }
.title-2 { font-size: 20px; font-weight: 600; }
.title-3 { font-size: 17px; font-weight: 600; }
.title-4 { font-size: 15px; font-weight: 600; }
.heading, .large-title, windowtitle > .title, headerbar .title, .title, button.suggested-action,
button.destructive-action, row .title, preferencesgroup .heading { font-weight: 600; }
/* 40 px header bars, like labwc's title bars on the Khoj windows. */
headerbar { min-height: 40px; }
/* Focus: the Khoj focus ring, 2 px, always visible on keyboard focus. */
:focus-visible { outline-width: 2px; outline-color: var(--k-focus-ring); }
/* Nothing sits on a coloured side stripe: selected rows are a neutral fill (libadwaita's) and bold. */
.navigation-sidebar > row:selected { font-weight: 600; }
"""

# Khoj colours that libadwaita has no variable for, for the Settings stylesheet (settings/settings.css).
TOKENS_EXTRA = {"k-focus-ring": "focus", "k-primary": "primary", "k-primary-soft": "primary-soft",
                "k-on-primary": "on-primary", "k-accent": "accent", "k-surface": "surface",
                "k-surface-2": "surface-2", "k-mica": "mica", "k-line": "line", "k-hairline": "hairline",
                "k-ink-2": "ink-2", "k-ink-3": "ink-3", "k-danger": "danger", "k-ok": "ok", "k-bg": "bg"}


def top_blocks(css):
    out, depth, start, body, sel = [], 0, 0, 0, ""
    for i, ch in enumerate(css):
        if ch == "{":
            if depth == 0:
                sel, body = css[start:i].strip(), i + 1
            depth += 1
        elif ch == "}":
            depth -= 1
            if depth == 0:
                out.append((sel, css[body:i]))
                start = i + 1
        elif ch == ";" and depth == 0:
            start = i + 1
    return out


def props(body):
    return {m.group(1): m.group(2).strip() for m in re.finditer(r"--k-([a-z0-9-]+)\s*:\s*([^;]+);", body)}


def rgba(v):
    v = v.strip()
    m = re.fullmatch(r"#([0-9a-fA-F]{6})([0-9a-fA-F]{2})?", v)
    if m:
        h = m.group(1)
        a = int(m.group(2), 16) / 255 if m.group(2) else 1.0
        return (int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16), a)
    m = re.fullmatch(r"rgba?\(([^)]*)\)", v)
    if m:
        p = [x for x in re.split(r"[\s,/]+", m.group(1).strip()) if x]
        a = p[3] if len(p) > 3 else "1"
        a = float(a[:-1]) / 100 if a.endswith("%") else float(a)
        return (int(float(p[0])), int(float(p[1])), int(float(p[2])), a)
    raise ValueError(f"not a colour: {v}")


# Right on light and dark windows alike (white or near-black text on them, as in the tokens).
SAFE = ["accent-bg-color", "accent-fg-color", "destructive-bg-color", "destructive-fg-color", "error-bg-color",
        "error-fg-color", "success-bg-color", "warning-bg-color", "warning-fg-color"]


def css_colour(v):
    r, g, b, a = v
    return f"rgb({r} {g} {b})" if a >= 0.999 else f"rgb({r} {g} {b} / {round(a, 3)})"


def main():
    src, out = sys.argv[1], sys.argv[2]
    css = re.sub(r"/\*.*?\*/", "", open(src, encoding="utf-8").read(), flags=re.S)
    light, dark = {}, {}
    for sel, body in top_blocks(css):
        s = re.sub(r"\s+", "", sel)
        if s == ":root":
            light.update(props(body))
        elif s == ':root[data-theme="dark"]':
            dark.update(props(body))
    missing = [t for t in list(COLOURS.values()) + list(TOKENS_EXTRA.values()) if t not in light]
    if missing:
        sys.exit(f"gen-gtk-css: tokens missing from {src}: {', '.join(sorted(set(missing)))}")
    head = f"Generated by core-apps/theme/gen-gtk-css.py from {os.path.basename(src)}; do not edit."
    os.makedirs(out, exist_ok=True)
    lines = [f"/* Khoj OS look for GTK 4 and libadwaita apps. {head} */", ":root {"]
    for var in SAFE:
        lines.append(f"  --{var}: {css_colour(rgba(light[COLOURS[var]]))};")
    lines.append(f"  --k-focus-ring: {css_colour(rgba(light['focus']))};")
    lines.append("}")
    with open(os.path.join(out, "gtk.css"), "w", encoding="utf-8") as f:
        f.write("\n".join(lines) + "\n" + STATIC)
    for name, pal in (("light", light), ("dark", {**light, **dark})):
        lines = [f"/* The Khoj palette, {name} (Khoj Settings). {head} */", ":root {"]
        for var, tok in list(COLOURS.items()) + list(TOKENS_EXTRA.items()):
            lines.append(f"  --{var}: {css_colour(rgba(pal[tok]))};")
        lines.append("}")
        with open(os.path.join(out, f"khoj-{name}.css"), "w", encoding="utf-8") as f:
            f.write("\n".join(lines) + "\n")
    with open(os.path.join(out, "tokens.json"), "w", encoding="utf-8") as f:
        json.dump({"light": light, "dark": {**light, **dark}}, f, indent=1, sort_keys=True)
    print(f"gtk.css: {len(SAFE)} colours; khoj-light.css, khoj-dark.css: {len(COLOURS) + len(TOKENS_EXTRA)} from {src}")


if __name__ == "__main__":
    main()
