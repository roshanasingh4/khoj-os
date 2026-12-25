#!/usr/bin/env python3
"""The Khoj icon theme for the core apps (CI only, run by core-apps/ci-prebuild.sh).

    gen-icons.py <out dir>

Writes
  <out>/icons/Khoj/index.theme, scalable/apps/<app id>.svg, scalable/places/<folder>.svg
                     /usr/share/icons/Khoj: the GTK apps' own icons and the folders in Files
  <out>/desktop.d/icons/tile-core-<name>.svg
                     the same tiles for khoj-shell's Start and taskbar (desktop.d, see docs/contracts.md)

The app tiles are Abhrak's (design/desktop/2-abhrak/os.js): a rounded square with its top-right corner folded like a
page, a vertical sheen and a soft drop. Files, Calculator, Notes and Settings use the identity's own glyphs; Documents,
Photos, Camera, Music, Videos and Screenshot are drawn here in the same 48 grid, strokes and fills. The folders are
plain Khoj Neel folders with a white sign for the special ones; the dog-ear stays on app tiles only."""
import os
import sys

# Abhrak's tile outline and fold, 48 grid (os.js: P and FOLD).
P = ("M13 3H32a3 3 0 0 1 2.1.9l10 10A3 3 0 0 1 45 16V35a10 10 0 0 1-10 10H13A10 10 0 0 1 3 35V13A10 10 0 0 1 13 "
     "3z")
FOLD = "M33.2 3.3V11.2a3.6 3.6 0 0 0 3.6 3.6h7.9z"
W = 'fill="none" stroke="#fff" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"'

# name: (gradient top, gradient bottom, glyph)
TILES = {
    # From os.js, unchanged.
    "files": ("#4CC6F7", "#0D7FC4",
              '<path d="M11.5 18a2.8 2.8 0 0 1 2.8-2.8h5.4l2.8 2.8h9.2a2.8 2.8 0 0 1 2.8 2.8V33a2.8 2.8 0 0 1-2.8 '
              '2.8H14.3A2.8 2.8 0 0 1 11.5 33z" fill="#fff" fill-opacity=".55"/><path d="M11.5 22.5h23V33a2.8 2.8 0 0 '
              '1-2.8 2.8H14.3A2.8 2.8 0 0 1 11.5 33z" fill="#fff"/>'),
    "calc": ("#424B60", "#1B2030",
             '<rect x="13" y="13" width="21" height="7" rx="1.8" fill="#8FE3D6"/><g fill="#fff" fill-opacity=".9">'
             '<rect x="13" y="23.5" width="5.6" height="5.2" rx="1.3"/><rect x="20.7" y="23.5" width="5.6" '
             'height="5.2" rx="1.3"/><rect x="13" y="30.8" width="5.6" height="5.2" rx="1.3"/><rect x="20.7" '
             'y="30.8" width="5.6" height="5.2" rx="1.3"/></g><rect x="28.4" y="23.5" width="5.6" height="12.5" '
             'rx="1.3" fill="#FFC23D"/>'),
    "notes": ("#4FD583", "#139B4C",
              '<rect x="13" y="12" width="18" height="23.5" rx="2.4" fill="#fff"/><path d="M17 18.5h10M17 23h10M17 '
              '27.5h6" stroke="#139B4C" stroke-opacity=".55" stroke-width="1.8" stroke-linecap="round"/><path '
              'd="M25.5 34.5l9-9" stroke="#FFD45C" stroke-width="3.6" stroke-linecap="round"/><path d="M24.6 '
              '35.4l.9-.9" stroke="#3A2A0A" stroke-width="3.6" stroke-linecap="round"/>'),
    "settings": ("#8A95A8", "#4B5569",
                 '<circle cx="23.5" cy="25" r="8.7" fill="none" stroke="#fff" stroke-width="4.6" '
                 'stroke-dasharray="3.42 3.41"/><circle cx="23.5" cy="25" r="6.6" fill="none" stroke="#fff" '
                 'stroke-width="3"/>'),
    # New, in the same hand.
    "documents": ("#FF7A66", "#CC3329",
                  '<rect x="14" y="12" width="19.5" height="24" rx="2.4" fill="#fff"/><rect x="14" y="12" '
                  'width="19.5" height="6" rx="2.4" fill="#fff"/><path d="M18 17.5h11.5" stroke="#CC3329" '
                  'stroke-width="2.4" stroke-linecap="round"/><path d="M18 23h11.5M18 27h11.5M18 31h7" '
                  'stroke="#CC3329" stroke-opacity=".45" stroke-width="1.8" stroke-linecap="round"/>'),
    "photos": ("#F584D2", "#B4338C",
               '<rect x="11.5" y="14" width="24.5" height="20" rx="3.2" fill="#fff"/><path d="M14.5 31l6.3-7.6 '
               '4.6 5.2 3.2-3.4 4.4 5.8z" fill="#B4338C"/><circle cx="28.4" cy="19.8" r="2.5" fill="#FFC23D"/>'),
    "camera": ("#8E96FF", "#4248D2",
               '<path d="M11.5 19.4a3 3 0 0 1 3-3h3.4l1.9-2.7h7.6l1.9 2.7h3.4a3 3 0 0 1 3 3V31a3 3 0 0 1-3 '
               '3H14.5a3 3 0 0 1-3-3z" fill="#fff"/><circle cx="23.75" cy="25" r="5.6" fill="#4248D2"/><circle '
               'cx="23.75" cy="25" r="2.6" fill="#8FE3D6"/><circle cx="31.2" cy="20.4" r="1.2" fill="#4248D2" '
               'fill-opacity=".5"/>'),
    "music": ("#B9E85E", "#5B9C1C",
              '<path d="M20.2 31.4V17.6l12.6-3v13.6" fill="none" stroke="#21400A" stroke-width="2.6" '
              'stroke-linejoin="round" stroke-linecap="round"/><path d="M20.2 21.3l12.6-3" stroke="#21400A" '
              'stroke-width="2.6"/><ellipse cx="17" cy="31.6" rx="3.9" ry="3.3" fill="#21400A"/><ellipse '
              'cx="29.6" cy="28.4" rx="3.9" ry="3.3" fill="#21400A"/>'),
    "videos": ("#4A3F73", "#1A1433",
               '<rect x="11" y="14.5" width="25" height="18.5" rx="3.6" fill="#fff" fill-opacity=".12" '
               'stroke="#fff" stroke-width="2.2"/><path d="M21 19.4v9.2l7.8-4.6z" fill="#FFC23D"/><path '
               'd="M17 36.5h13" stroke="#fff" stroke-opacity=".6" stroke-width="2.2" stroke-linecap="round"/>'),
    "screenshot": ("#5E687E", "#283041",
                   f'<path d="M12.5 19.5v-4a2 2 0 0 1 2-2h4M28.5 13.5h4a2 2 0 0 1 2 2v4M34.5 30.5v4a2 2 0 0 1-2 '
                   f'2h-4M18.5 36.5h-4a2 2 0 0 1-2-2v-4" {W}/><rect x="18" y="19" width="11" height="11" rx="2" '
                   f'fill="#FFC23D"/>'),
    "feedback": ("#FFB547", "#E0702A",
                 '<path d="M14.5 13h18a3 3 0 0 1 3 3v12a3 3 0 0 1-3 3h-9.2l-6.3 5v-5h-2.5a3 3 0 0 1-3-3V16a3 3 0 0 1 '
                 '3-3z" fill="#fff"/><path d="M18 20.5h11M18 25h7" stroke="#E0702A" stroke-width="2.2" '
                 'stroke-linecap="round"/>'),
}

# The GTK apps' own icon names (their application ids), and the tile each one gets.
APP_ICONS = {
    "org.gnome.Nautilus": "files", "org.gnome.Calculator": "calc", "org.gnome.TextEditor": "notes",
    "org.gnome.Papers": "documents", "org.gnome.Loupe": "photos", "org.gnome.Snapshot": "camera",
    "io.bassi.Amberol": "music", "org.gnome.Showtime": "videos", "in.khoj.Screenshot": "screenshot",
    "in.khoj.Settings": "settings",
}

# Folder signs (24 grid, white strokes), for Files.
SIGNS = {
    "folder-documents": '<path d="M8 8.5h8M8 12h8M8 15.5h5"/>',
    "folder-pictures": '<path d="M6.5 16.5l3.6-4.4 2.7 3 1.9-2 2.8 3.4z" fill="#fff" stroke="none"/>'
                       '<circle cx="15" cy="9" r="1.6" fill="#fff" stroke="none"/>',
    "folder-music": '<path d="M10 16V8.5l6.5-1.5v7.5"/><circle cx="8.5" cy="16" r="1.8" fill="#fff" stroke="none"/>'
                    '<circle cx="15" cy="14.5" r="1.8" fill="#fff" stroke="none"/>',
    "folder-videos": '<path d="M10 8.5v7l6-3.5z" fill="#fff" stroke="none"/>',
    "folder-download": '<path d="M12 6.5v8"/><path d="M8.5 11.5L12 15l3.5-3.5"/><path d="M7.5 17.5h9"/>',
    "user-desktop": '<rect x="6.5" y="7" width="11" height="7.5" rx="1.2"/><path d="M10 17.5h4M12 14.5v3"/>',
    "user-home": '<path d="M6.5 12L12 7.5l5.5 4.5"/><path d="M8.5 10.6V17h7v-6.4"/>',
    "folder-templates": '<rect x="7.5" y="7" width="9" height="10.5" rx="1.2"/><path d="M10 10.5h4M10 13.5h4"/>',
    "folder-publicshare": '<circle cx="9" cy="12" r="1.6"/><circle cx="15.5" cy="8.5" r="1.6"/>'
                          '<circle cx="15.5" cy="15.5" r="1.6"/><path d="M10.4 11.2l3.7-2M10.4 12.8l3.7 2"/>',
}


def tile_svg(name, grad_id=None):
    top, bottom, glyph = TILES[name]
    g = grad_id or f"k-{name}"
    fold_fill, fold_op = "#fff", "0.5"
    return (
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48" width="48" height="48"><defs>'
        f'<linearGradient id="{g}" x1="0" y1="0" x2=".5" y2="1"><stop offset="0" stop-color="{top}"/>'
        f'<stop offset="1" stop-color="{bottom}"/></linearGradient>'
        '<linearGradient id="k-sheen" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#fff" '
        'stop-opacity=".26"/><stop offset=".5" stop-color="#fff" stop-opacity="0"/><stop offset="1" '
        'stop-color="#000" stop-opacity=".08"/></linearGradient></defs>'
        f'<path d="{P}" transform="translate(0 1)" fill="#0A1430" fill-opacity=".16"/>'
        f'<path d="{P}" fill="url(#{g})"/><path d="{P}" fill="url(#k-sheen)"/>{glyph}'
        f'<path d="{FOLD}" transform="translate(-.6 .8)" fill="#0A1430" fill-opacity=".18"/>'
        f'<path d="{FOLD}" fill="{fold_fill}" fill-opacity="{fold_op}"/></svg>\n'
    )


def folder_svg(sign=None):
    # 64 grid: back with its tab, then the front panel; Khoj Neel, lighter at the top.
    s = (
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" width="64" height="64"><defs>'
        '<linearGradient id="kf-front" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#5E8FEA"/>'
        '<stop offset="1" stop-color="#2556B8"/></linearGradient></defs>'
        '<path d="M6 15.5A4.5 4.5 0 0 1 10.5 11h12.3a4.5 4.5 0 0 1 3.2 1.3l3.4 3.4H53.5A4.5 4.5 0 0 1 58 20.2V50'
        'a4.5 4.5 0 0 1-4.5 4.5h-43A4.5 4.5 0 0 1 6 50z" fill="#1446A0"/>'
        '<path d="M6 24.5A4.5 4.5 0 0 1 10.5 20h43a4.5 4.5 0 0 1 4.5 4.5V50a4.5 4.5 0 0 1-4.5 4.5h-43A4.5 4.5 0 0 1 6 '
        '50z" transform="translate(0 1)" fill="#0A1430" fill-opacity=".18"/>'
        '<path d="M6 24.5A4.5 4.5 0 0 1 10.5 20h43a4.5 4.5 0 0 1 4.5 4.5V50a4.5 4.5 0 0 1-4.5 4.5h-43A4.5 4.5 0 0 1 6 '
        '50z" fill="url(#kf-front)"/>'
        '<path d="M10.5 21h43a3.5 3.5 0 0 1 3.5 3.5" fill="none" stroke="#fff" stroke-opacity=".35"/>'
    )
    if sign:
        s += (f'<g transform="translate(20 25) scale(1.0)" fill="none" stroke="#fff" stroke-width="1.9" '
              f'stroke-linecap="round" stroke-linejoin="round" opacity=".95">{sign}</g>')
    return s + '</svg>\n'


def main():
    out = sys.argv[1]
    theme = os.path.join(out, "icons", "Khoj")
    apps = os.path.join(theme, "scalable", "apps")
    places = os.path.join(theme, "scalable", "places")
    tiles = os.path.join(out, "desktop.d", "icons")
    for d in (apps, places, tiles):
        os.makedirs(d, exist_ok=True)
    for app_id, name in APP_ICONS.items():
        with open(os.path.join(apps, f"{app_id}.svg"), "w") as f:
            f.write(tile_svg(name))
    for name in TILES:
        with open(os.path.join(tiles, f"tile-core-{name}.svg"), "w") as f:
            f.write(tile_svg(name))
    with open(os.path.join(places, "folder.svg"), "w") as f:
        f.write(folder_svg())
    for name, sign in SIGNS.items():
        with open(os.path.join(places, f"{name}.svg"), "w") as f:
            f.write(folder_svg(sign))
    with open(os.path.join(theme, "index.theme"), "w") as f:
        f.write("[Icon Theme]\nName=Khoj\nComment=Khoj OS app tiles and folders (Abhrak)\n"
                "Inherits=Adwaita,hicolor\nDirectories=scalable/apps,scalable/places\n\n"
                "[scalable/apps]\nSize=48\nMinSize=16\nMaxSize=512\nType=Scalable\nContext=Applications\n\n"
                "[scalable/places]\nSize=64\nMinSize=16\nMaxSize=512\nType=Scalable\nContext=Places\n")
    print(f"icons: {len(APP_ICONS)} app icons, {len(SIGNS) + 1} folders, {len(TILES)} shell tiles")


if __name__ == "__main__":
    main()
