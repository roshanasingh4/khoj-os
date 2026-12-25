#!/usr/bin/env python3
"""Plain-named .desktop files for the core apps, in all 8 languages (CI only, core-apps/ci/trixie-prebuild.sh).

    gen-desktop.py <core-apps.json> <dir with Debian's .desktop files> <out dir>

For each app in core-apps.json with a Debian .desktop file, the file is copied with its names replaced: Name,
GenericName, X-GNOME-FullName and Comment (and their translations) go, and the app's own names from core-apps.json
come in, so "Text Editor" is "Notes" and "Image Viewer" is "Photos" everywhere. The icon is the app id (the Khoj icon
theme has every one). Everything else (Exec, MimeType, Actions) stays Debian's, except where core-apps.json's exec
points at a Khoj wrapper. Apps with no Debian file (Settings, Screenshot) get a new one.
install-into-rootfs.sh puts these in /usr/share/applications with dpkg-divert, so Debian's originals are kept."""
import json
import os
import re
import sys

LANGS = ["en", "hi", "mr", "bn", "ta", "te", "gu", "kn"]
DROP = re.compile(r"^(Name|GenericName|X-GNOME-FullName|Comment)(\[[^]]+\])?=")


def names(app):
    out = [f"Name={app['name']['en']}"]
    for lang in LANGS[1:]:
        if lang in app["name"]:
            out.append(f"Name[{lang}]={app['name'][lang]}")
    out.append(f"Comment={app['comment']['en']}")
    for lang, text in app["comment"].items():
        if lang != "en":
            out.append(f"Comment[{lang}]={text}")
    return out


def rewrite(src, app):
    out, group = [], None
    for line in src.splitlines():
        m = re.match(r"^\[(.+)\]$", line)
        if m:
            group = m.group(1)
            out.append(line)
            if group == "Desktop Entry":
                out.extend(names(app))
            continue
        if group == "Desktop Entry":
            if DROP.match(line):
                continue
            if line.startswith("Icon="):
                line = f"Icon={app['desktop']}"
            if line.startswith("Exec=") and app["exec"][0].startswith("/usr/lib/khoj-os/"):
                rest = line[5:].split(" ", 1)
                line = "Exec=" + " ".join(app["exec"] + rest[1:])
            if line.startswith("DBusActivatable=") and app["exec"][0].startswith("/usr/lib/khoj-os/"):
                line = "DBusActivatable=false"   # the wrapper must run, so no D-Bus activation
        out.append(line)
    return "\n".join(out) + "\n"


def fresh(app):
    exec_line = " ".join(app["exec"])
    lines = ["[Desktop Entry]", "Type=Application", *names(app), f"Icon={app['desktop']}", f"Exec={exec_line}",
             "Terminal=false", "StartupNotify=true", "Categories=Utility;"]
    if app["id"] == "settings":
        lines += ["Categories=Settings;", "Keywords=wifi;bluetooth;display;sound;language;update;parental;"]
        lines = [x for x in lines if x != "Categories=Utility;"]
    return "\n".join(lines) + "\n"


def main():
    spec, debian, out = sys.argv[1:4]
    apps = json.load(open(spec, encoding="utf-8"))["apps"]
    os.makedirs(out, exist_ok=True)
    for app in apps:
        if not app.get("desktop"):
            continue
        src = os.path.join(debian, f"{app['desktop']}.desktop")
        if os.path.exists(src):
            text = rewrite(open(src, encoding="utf-8").read(), app)
            how = "renamed"
        elif app["id"] in ("settings", "screenshot"):
            text, how = fresh(app), "new"
        else:
            sys.exit(f"gen-desktop: no {src} (is the package in core-apps/packages.txt?)")
        with open(os.path.join(out, f"{app['desktop']}.desktop"), "w", encoding="utf-8") as f:
            f.write(text)
        print(f"desktop: {app['desktop']}.desktop {how}: {app['name']['en']} / {app['name']['hi']}")


if __name__ == "__main__":
    main()
