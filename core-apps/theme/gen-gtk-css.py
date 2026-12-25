#!/usr/bin/env python3
"""The Khoj look for the GTK 4 / libadwaita apps, from the shared design tokens (CI only, core-apps/ci-prebuild.sh).

    gen-gtk-css.py <web/www/shared/khoj-os.css> <out dir>

Writes <out>/gtk.css (linked as ~/.config/gtk-4.0/gtk.css by the session hook) and <out>/tokens.json.

libadwaita 1.7 (trixie) draws every app from CSS variables (--accent-bg-color, --window-bg-color, ...), which this
file sets at user priority. GTK 4.18 has no @media (prefers-color-scheme), and a user stylesheet is read once, so
each colour carries both palettes and picks one from the theme libadwaita is showing right now: its own
--window-fg-color is black in light (r = 0) and white in dark (r = 255), so

    rgb(from var(--window-fg-color) calc(L + (D - L) * r / 255) ...)

is the light token L in light (r = 0) and the dark token D in dark (r = 255), live, without restarting the app. The foreground
colours stay libadwaita's (near-black and white), which is what makes this work. Radii, title weights and the
header bar height come from the same tokens (Shape, Type)."""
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


def both(light, dark):
    """One CSS colour: the light value in light, the dark value in dark (see the module comment)."""
    f = "r / 255"   # not min(r, 1): GTK 4.18 gives 0 for min() of a channel (core-apps CI, css-probe.py)
    ch = [f"calc({lc} + {dc - lc} * {f})" for lc, dc in zip(light[:3], dark[:3])]
    la, da = round(light[3], 3), round(dark[3], 3)
    alpha = f"{la}" if la == da else f"calc({la} + {round(da - la, 3)} * {f})"
    return f"rgb(from var(--window-fg-color) {ch[0]} {ch[1]} {ch[2]} / {alpha})"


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
    lines = ["/* Khoj OS look for GTK 4 and libadwaita apps. Generated by core-apps/theme/gen-gtk-css.py from",
             f"   {os.path.basename(src)}; do not edit. */", ":root {"]
    for var, tok in list(COLOURS.items()) + [(k, v) for k, v in TOKENS_EXTRA.items()]:
        lv = rgba(light[tok])
        dv = rgba(dark.get(tok, light[tok]))
        lines.append(f"  --{var}: {both(lv, dv)};")
    lines.append("}")
    os.makedirs(out, exist_ok=True)
    with open(os.path.join(out, "gtk.css"), "w", encoding="utf-8") as f:
        f.write("\n".join(lines) + "\n" + STATIC)
    with open(os.path.join(out, "tokens.json"), "w", encoding="utf-8") as f:
        json.dump({"light": light, "dark": {**light, **dark}}, f, indent=1, sort_keys=True)
    print(f"gtk.css: {len(COLOURS) + len(TOKENS_EXTRA)} colours from {src}")


if __name__ == "__main__":
    main()
