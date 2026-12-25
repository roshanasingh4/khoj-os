#!/usr/bin/env python3
"""Desktop entries for the apps' windows (CI only, run by desktop/ci-prebuild.sh).

    gen-desktop-entries.py <apps.json> <icons dir> <out dir>

labwc finds a window's title-bar icon through the desktop entry whose StartupWMClass is the window's app id
(Chromium --app windows: chrome-<host>__<path>-Default). One entry per app id in "wmclass", Icon= the app's tile,
installed into the hicolor theme as khoj-tile-<name>.svg. NoDisplay: they are not launchers (Start is).
labwc draws the icon as large as a caption button (26 px in a 32 px button), so the installed icon is the tile's
small drawing (app-<name>-s) inset in a 32 unit square: 20 units, 16 px in the title bar, as in the mockups.
"""
import json
import re
import os
import sys

apps_json, icons, out = sys.argv[1:4]
apps = json.load(open(apps_json, encoding="utf-8"))["apps"]
app_dir = os.path.join(out, "applications")
icon_dir = os.path.join(out, "icons", "hicolor", "scalable", "apps")
os.makedirs(app_dir, exist_ok=True)
os.makedirs(icon_dir, exist_ok=True)
n = 0
for a in apps:
    tile = os.path.join(icons, f"tile-{a['icon']}.svg")
    if not os.path.exists(tile):
        sys.exit(f"{a['id']}: no tile {tile}")
    small = os.path.join(icons, f"tile-{a['icon']}-s.svg")
    src = open(small if os.path.exists(small) else tile, encoding="utf-8").read()
    src = re.sub(r"<\?xml[^>]*\?>\s*", "", src)
    m = re.search(r"<svg\b[^>]*>", src)
    root = re.sub(r'\s(?:width|height|x|y)="[^"]*"', "", m.group(0))
    root = root.replace("<svg", '<svg x="6" y="6" width="20" height="20"', 1)
    with open(os.path.join(icon_dir, f"khoj-tile-{a['icon']}.svg"), "w", encoding="utf-8") as f:
        f.write('<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" '
                'width="32" height="32" viewBox="0 0 32 32">' + root + src[m.end():] + "</svg>\n")
    for i, wm in enumerate(a.get("wmclass", [])):
        name = f"khoj-{a['id']}" + (f"-{i}" if i else "")
        with open(os.path.join(app_dir, f"{name}.desktop"), "w", encoding="utf-8") as f:
            f.write("[Desktop Entry]\nType=Application\n"
                    f"Name={a['name']['en']}\nName[hi]={a['name']['hi']}\n"
                    f"Exec=khoj-shell --cmd launch:{a['id']}\n"
                    f"Icon=khoj-tile-{a['icon']}\nStartupWMClass={wm}\nNoDisplay=true\nTerminal=false\n")
        n += 1
print(f"desktop entries: {n} for {len(apps)} apps")
