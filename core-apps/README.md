# core-apps: the everyday apps and Khoj Settings

The apps a student uses every day on the Khoj desktop. Linux already has good ones, so Khoj OS ships Debian's
GNOME/GTK 4 apps and makes them look like part of Khoj OS (Abhrak). The only app built here is **Khoj Settings**.

| Khoj name | Debian package | Notes |
|---|---|---|
| Files | nautilus | no network shares (gvfs-backends is not installed), no scripts |
| Calculator | gnome-calculator | basic mode, rupees, no exchange-rate downloads |
| Notes | gnome-text-editor | Noto Sans 12 |
| Documents | papers | PDF viewer |
| Photos | loupe | image viewer |
| Camera | gnome-snapshot | photos and videos to ~/Pictures/Camera; off in exam mode |
| Music | amberol | local files only |
| Videos | showtime | through `khoj-videos`: VA-API hardware decoding first |
| Screenshot | grim + slurp | `khoj-screenshot`, Print and Windows+Shift+S |
| Settings | khoj-settings (here) | GTK 4 + libadwaita, C |

- `packages.txt`: what is installed, offline, without Recommends.
- `theme/`: `gen-gtk-css.py` (libadwaita colours from the shared tokens, light and dark live), GSettings defaults,
  the GTK settings and a polkit rule.
- `icons/gen-icons.py`: the Khoj icon theme (app tiles in Abhrak's dog-ear squircle, Neel folders) and the shell tiles.
- `apps/`: `core-apps.json` (Start and taskbar entries in 8 languages, read by khoj-shell from desktop.d),
  `gen-desktop.py` (plain-named .desktop files), `khoj-videos`.
- `settings/`: Khoj Settings. Pages: Wi-Fi & Bluetooth, Display, Sound, Language & typing, Accessibility, Software
  updates, Parental controls or School, Profiles, About. `khoj-settings --page=<id> [--lang=<code>]`.
- `session/50-core-apps.sh`: sourced by the desktop session (stylesheet link, home folders).
- `ci/`: the trixie build, and the headless screenshots of every app and Settings page (core-apps.yml).

Contracts: docs/contracts.md, "Core apps and Settings". Never build or test on a developer machine: CI only.
