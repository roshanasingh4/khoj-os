# Khoj OS brand and boot (`branding/`)

The Khoj OS logo, app icon, boot splash, GRUB theme, sounds, wallpapers and pointer. Everything follows the Abhrak
identity (`design/desktop/2-abhrak/index.md`) and sits next to the Khoj browser's round compass mark.

![Logo sheet](sheet/logo-sheet.png)

## The symbol

The Khoj OS symbol is the Abhrak app tile, a rounded square with its top-right corner folded like a page in a notebook,
carrying the Khoj browser's compass needle: teal north, paper south, turned 35 degrees so it points into the fold.

- The tile is the same path every Abhrak app icon uses, so the OS mark reads as the first of its own apps.
- The needle is the browser mark's needle, so the OS and the browser read as one family. The browser keeps its round
  compass; the OS is the square page that the needle sits on.
- Drawn on a 48 unit grid: the tile spans 3 to 45, the needle is 29.2 units long and 9.8 wide, the hub has a radius of 2.3.
  `logo/khoj-os-symbol-small.svg` is the drawing for 24 px and below: no sheen, a wider needle, a larger hub.

## Files

All SVGs have their text as outlines, so they need no fonts. Pick by the background they sit on.

| File | Use |
| --- | --- |
| `logo/khoj-os-symbol.svg` | The symbol, in colour |
| `logo/khoj-os-symbol-small.svg` | The symbol at 24 px and below |
| `logo/khoj-os-symbol-black.svg`, `-white.svg` | One colour: print, stamps, engraving, single-colour screens |
| `logo/khoj-os-lockup-<bg>.svg` | Symbol and "Khoj OS". The default logo |
| `logo/khoj-os-lockup-hi-<bg>.svg` | Symbol and "खोज ओएस", for Hindi pages |
| `logo/khoj-os-lockup-bilingual-<bg>.svg` | Symbol with both names, English above Hindi: covers, posters, the website header |
| `logo/khoj-os-wordmark-<bg>.svg`, `logo/khoj-os-wordmark-hi-<bg>.svg` | The name alone, where the symbol is already on screen |
| `icons/hicolor/<size>/apps/khoj-os.png`, `scalable/apps/khoj-os.svg` | The app icon (with its soft shadow), 16 to 512 px |
| `icons/hicolor/symbolic/apps/khoj-os-symbolic.svg` | One-colour icon for panels and menus (GTK recolours it) |
| `icons/favicon.svg`, `favicon.ico` (16, 32, 48), `apple-touch-icon.png` (180) | Web pages |

`<bg>` is `on-light` (ink text, colour symbol), `on-dark` (white text, colour symbol), `black` or `white` (one colour).

### Rules

- **Clear space:** a quarter of the symbol's height on every side, more is better.
- **Smallest size:** the symbol 16 px; the lockup 20 px tall on screen, 8 mm in print. Below that, use the symbol alone.
- **The name** is "Khoj OS" in English and "खोज ओएस" in Hindi. In the logo "Khoj" is Noto Sans Semibold and "OS" Regular,
  tracked in by 1.2%; the Hindi is Noto Sans Devanagari at the same weights, sized so its headline sits level with the
  Latin capitals. Never retype the logo in a font; use the files.
- **Colours:** Khoj Neel `#1446A0` to deep Neel `#0B2A66` on the tile, Sui teal `#5EEAD4` to `#0D9488` on the north
  needle, paper `#E6EEF9` on the south. Ink `#141820` for the name on light backgrounds, white on dark.
- **Backgrounds:** the colour symbol works on white, mica (`#EDF1F7`), night (`#0D1838`) and the wallpapers. On a
  photo or a busy or blue background, use the white one-colour version.
- **Don't** recolour the tile, rotate or flip the symbol, point the needle anywhere else, add the browser's round ring,
  put the symbol in another container, stretch it, add effects, or set "Khoj OS" in another typeface.
- **Next to the browser:** the browser's round compass is the browser. Use the Khoj OS symbol for the operating system,
  its updates and its settings, never for the browser.

## Boot

### Splash (Plymouth)

`plymouth/khoj` (dark, the default) and `plymouth/khoj-light`, one script made from `plymouth/src/khoj.script.in`.

- **Start-up:** the symbol a little above the centre, a hairline under it with the needle's tip (a small teal diamond)
  showing progress, and the name at the bottom. The symbol fades in over a third of a second. The line appears only after
  0.8 s, so a quick start never flashes it.
- **Shutdown and restart:** the same screen; the tip sweeps the line, with "Shutting down / बंद हो रहा है" or
  "Restarting / फिर से शुरू हो रहा है" under it.
- **Updates** (`plymouth change-mode --updates`, `system-update --progress`): the line fills, with "Installing an update.
  Keep the computer on." in English and Hindi.
- **Disk password** (only if a disk is ever encrypted; nothing asks for one today): "Enter the password to start
  Khoj OS" in both languages, a field in the focus colour, and a diamond for each character typed.
- **Light and dark:** dark is the default, because the firmware screen before it is black. The light splash is chosen with
  the kernel argument `plymouth.splash=khoj-light`, for example when the student picks the light appearance:
  `ostree admin kargs edit-in-place --append-if-missing=plymouth.splash=khoj-light`. Both are in the initramfs.
- **Sizes:** every image is pre-rendered at seven scales (0.75 to 3, picked from the screen height, 768 px = 1), so no
  fonts are needed in the initramfs and nothing is resampled at boot. Tested at 1024 x 600, 1366 x 768 and 1920 x 1080 in
  CI (see below).

### Kernel command line

For the image owner (`recipes/khoj-os.yaml`, `append-kernel-cmdline`). The splash needs:

```
quiet splash loglevel=3 rd.udev.log_level=3 vt.global_cursor_default=0
```

The same line is in `boot/cmdline.txt` and installed as `/usr/share/khoj-os/branding/cmdline.txt`.

- While the image also has `console=ttyS0,115200` for the boot test, add `plymouth.ignore-serial-consoles`, or Plymouth
  shows its text mode on the serial console instead of the splash. Release images can drop `console=ttyS0` instead.
- `plymouth.splash=khoj-light` picks the light splash (above).
- For a seamless hand-over, the kiosk can take over the screen from the splash with `plymouth quit --retain-splash`
  (or `plymouth deactivate`) instead of waiting for `plymouth-quit.service`.

### GRUB

`grub/khoj/theme.txt`: the night background, the symbol and name, a 520 px menu with a Khoj Neel selection, and one hint
line. English only, because GRUB cannot shape Devanagari. The menu stays hidden: `grub/grub-theme.cfg` (installed as
`/usr/share/khoj-os/branding/grub-theme.cfg`) sets `timeout_style=hidden` and `timeout=0`; Esc at start-up (or Shift
on BIOS PCs) shows it. GRUB reads its theme from `/boot`, so the bootloader step copies
`/usr/share/grub/themes/khoj` to `/boot/grub/themes/khoj` and adds the lines of `grub-theme.cfg` to `grub.cfg` (see
`docs/contracts.md`, "Branding and boot"). This keeps the security review's GRUB lock (superusers, `--unrestricted`
entries) as it is.

## Sounds

`sounds/khoj/` is a freedesktop sound theme called `khoj`, synthesised by `sounds/build-sounds.sh` from sox's own
oscillators and noise: no samples, nothing recorded. Each tone is a soft struck note tuned to Sa, Pa and upper Sa.

| File | When |
| --- | --- |
| `desktop-login.oga` | Start-up: Sa, Pa, upper Sa over a quiet low Sa, 2 s |
| `message-new-instant.oga` (also `message`, `dialog-information`) | A notification: two light notes going up |
| `dialog-error.oga` (also `dialog-warning`) | Something went wrong: two low soft notes going down |
| `device-added.oga`, `device-removed.oga` | A USB stick or charger plugged in or out: rising and falling pair |
| `screen-capture.oga` (also `camera-shutter`) | A screenshot: a soft two-blade shutter |

All are mono, 48 kHz Ogg Vorbis, and normalised to the same level: the loudest 50 ms window at -24 dBFS RMS, with the
peak under -1.5 dBFS. `sounds/levels.txt` has the measured levels. The desktop picks the theme with the sound theme name
`khoj` (`org.gnome.desktop.sound theme-name`, or `XDG` sound theme lookups through libcanberra).

## Wallpapers

The Abhrak design's "Sahyadri" pair: basalt ridges with flat Deccan-trap tops, a dawn sun ringed like a compass dial in
light, and a moon with village lights in dark. They are not redrawn here: `tools/extract-wallpapers.mjs` takes them
from the designers' export, `design/desktop/2-abhrak/shared/wallpapers/` (the same files as `web/www/shared/wallpapers/`),
so a change to the design changes the OS. Installed in
`/usr/share/backgrounds/khoj-os/` as SVG and as 1920 x 1080 and 2560 x 1440 JPEG, with
`/usr/share/gnome-background-properties/khoj-os.xml` pairing light and dark.

## Cursor

Adwaita, the GNOME pointer theme, which the image already has (`adwaita-icon-theme`, CC BY-SA 3.0 or LGPL 3,
by the GNOME Project). It is drawn for every scale and its arrow, hand and text beam are plain and neutral, which suits
Abhrak's quiet surfaces better than a custom set we would have to keep for every size. `cursors.conf` sets
`XCURSOR_THEME=Adwaita` and `XCURSOR_SIZE=24` for user sessions (installed as `/usr/lib/environment.d/60-khoj-cursor.conf`).
A compositor started outside the user manager (the kiosk unit) should set the same two variables.

## Building

Nothing is built on developer machines. `.github/workflows/branding.yml` does it all:

1. **assets** runs `tools/build-all.sh` in Debian trixie: the wallpapers, `tools/build_assets.py` (logo, icons, splash
   images and script, GRUB theme and fonts, logo sheet) and `sounds/build-sounds.sh`. Then `tools/check-sync.py` compares
   the result with the committed files and warns if they differ. The `branding-assets` artifact is the whole folder: copy
   it over `branding/` and commit.
2. **boot-shots** builds a Debian kernel and a dracut initramfs with the splash installed by `install-into-rootfs.sh`
   and a test driver (`ci/khojshot`), boots it in QEMU at each size, light and dark, and takes a screenshot of each
   state (`ci/boot-shots.py`): early and late start-up, the password prompt empty and typed, shutdown, restart and
   updates. It also boots a GRUB ISO with the theme. The `boot-shots` artifact has every screenshot and a contact sheet.

`install-into-rootfs.sh` only copies the committed files into `/usr` (see `docs/contracts.md`).

## Licence

The symbol, wordmarks, splash, sounds and wallpapers are part of Khoj OS (see `LICENSE`). The wordmarks are outlines of
Noto Sans and Noto Sans Devanagari (SIL Open Font License 1.1, `design/desktop/fonts/`); the GRUB fonts are made from the
same files. The Adwaita pointer theme is the GNOME Project's, under its own licence.
