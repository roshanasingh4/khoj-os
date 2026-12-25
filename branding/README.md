# Khoj OS brand and boot (`branding/`)

The Khoj OS logo, app icon, boot splash, GRUB theme, sounds, wallpapers and pointer. Everything follows the Abhrak
identity (`design/IDENTITY.md`, mockups in `design/desktop/2-abhrak/`) and uses the Khoj browser's logo unchanged.

![Logo sheet](sheet/logo-sheet.png)

## The logo

Khoj OS uses **the Khoj logo**, the Khoj browser's compass, unchanged: a Neel disc, a white ring with four ticks, and a
needle with a teal north half turned 35 degrees. This is the owner's rule 2 in `design/IDENTITY.md`: the logo is never
redrawn, recoloured, cropped into a tile or given the folded corner. `logo/khoj-logo.svg` is the browser brand's
`khoj-logo.svg` byte for byte (as is `web/www/shared/khoj-logo.svg`); the one-colour versions use the drawing in
`web/www/shared/icons.svg#khoj` (same ring, ticks and needle, with heavier strokes so it holds at 16 px).

The wordmark is the logo with the Latin word "Khoj" next to it. The product name is "Khoj OS", always in Latin script,
in every language, Hindi included: a Hindi sentence writes "Khoj OS शुरू करें", never a transliteration. The folded
corner stays on the app tiles, where the identity puts it.

## Files

All SVGs have their text as outlines, so they need no fonts. Pick by the background they sit on.

| File | Use |
| --- | --- |
| `logo/khoj-os-symbol.svg` | The Khoj logo, in colour (the browser brand's `khoj-logo.svg`, byte for byte) |
| `logo/khoj-os-symbol-small.svg` | The same file, for components that ask for a 24 px and smaller version (there is no separate small drawing) |
| `logo/khoj-os-symbol-black.svg`, `-white.svg` | One colour: print, stamps, engraving, single-colour screens, photos |
| `logo/khoj-os-lockup-<bg>.svg` | The wordmark: the logo and "Khoj". The default |
| `logo/khoj-os-lockup-name-<bg>.svg` | The logo and the product name "Khoj OS": boot, installer, about, website header |
| `logo/khoj-os-wordmark-<bg>.svg`, `logo/khoj-os-wordmark-name-<bg>.svg` | "Khoj" or "Khoj OS" alone, where the logo is already on screen |
| `icons/hicolor/<size>/apps/khoj-os.png`, `scalable/apps/khoj-os.svg` | The OS icon (`Icon=khoj-os`), 16 to 512 px |
| `icons/hicolor/symbolic/apps/khoj-os-symbolic.svg` | One-colour icon for panels and menus (GTK recolours it) |
| `icons/favicon.svg`, `favicon.ico` (16, 32, 48), `apple-touch-icon.png` (180) | Web pages |

`<bg>` is `on-light` (ink text, colour logo), `on-dark` (white text, colour logo), `black` or `white` (one colour).

### Rules

- **Clear space:** a quarter of the logo's diameter on every side, more is better.
- **Smallest size:** the logo 16 px; the lockup 20 px tall on screen, 8 mm in print. Below that, use the logo alone.
- **The name** is "Khoj OS", in Latin script in every language, Hindi included. In the wordmark "Khoj" is Noto Sans
  Semibold; in the product name "OS" is Regular. Both are tracked in by 1.2%. The disc is 1.95 capital heights tall,
  the gap is half a capital height, and the capitals are centred on the disc. Never retype the wordmark in a font; use
  the files. In running text, write "Khoj OS" in the text's own font.
- **Colours:** the logo's own, from the browser brand: Khoj Neel `#1446A0` to `#0B2A66`, teal `#2DD4BF` to `#0D9488`,
  paper `#E6EEF9`. The name is ink `#141820` on light backgrounds and white on dark.
- **Backgrounds:** the colour logo works on white, mica (`#EDF1F7`), night (`#0D1838`) and the wallpapers. On a photo or
  a busy or Neel background, use the white one-colour version.
- **Don't** recolour, rotate, flip or redraw the logo, move the needle, put it in a tile or another container, add the
  fold, stretch it, add effects, or set "Khoj OS" in another typeface.

## Boot

### Splash (Plymouth)

`plymouth/khoj` (dark, the default) and `plymouth/khoj-light`, one script made from `plymouth/src/khoj.script.in`.

- **Start-up:** the logo a little above the centre, a hairline under it with the needle's tip (a small teal diamond)
  showing progress, and the name at the bottom. The logo fades in over a third of a second. The line appears only after
  0.8 s, so a quick start never flashes it. Plymouth's progress estimate comes from earlier start-ups, so the line also
  creeps on with time (never past 90%), whichever is further.
- **Shutdown and restart:** the same screen; the tip sweeps the line, with "Shutting down / बंद हो रहा है" or
  "Restarting / फिर से शुरू हो रहा है" under it.
- **Updates** (`plymouth change-mode --updates`, `system-update --progress`): the line fills, with "Installing an update.
  Keep the computer on." in English and Hindi.
- **Disk password** (only if a disk is ever encrypted; nothing asks for one today): "Enter the password to start
  Khoj OS" in English and Hindi ("Khoj OS शुरू करने के लिए पासवर्ड डालें"), a field in the focus colour, and a diamond for each character typed.
- **Light and dark:** dark is the default, because the firmware screen before it is black. The light splash is chosen with
  the kernel argument `plymouth.splash=khoj-light`, for example when the student picks the light appearance:
  `ostree admin kargs edit-in-place --append-if-missing=plymouth.splash=khoj-light`. Both are in the initramfs.
- **Sizes:** every image is pre-rendered at seven scales (0.75 to 3, picked from the screen height, 768 px = 1), so no
  fonts are needed in the initramfs and nothing is resampled at boot. Tested at 1024 x 600, 1366 x 768 and 1920 x 1080 in
  CI (see below).
- **When it appears:** as soon as the screen is ready (`ShowDelay=0`). Plymouth 24 opens a graphics card the moment
  udev reports it; if the kernel is still probing the screen, the open fails and Plymouth either keeps a black screen
  until `DeviceTimeout` or settles on its own text screen (three dots, an English passphrase prompt) for the whole
  boot. `plymouth/khoj-wait-display`, run before `plymouth-start.service` (drop-in `plymouth-start-khoj.conf`, both in
  the initramfs), waits at most 3 s for a real graphics driver to report a connected screen with its modes.
  `DeviceTimeout=3` (`plymouth/plymouthd.defaults`, Debian has 8) keeps any remaining gap short. boot-shots checks the
  background of every boot and fails if a splash was not shown.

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

`grub/khoj/theme.txt`: the night background, the logo and name, a 520 px menu with a Khoj Neel selection, and two hint
lines in the menu's own 16 px font and `#B5BDCB` (about 9:1 on the night background; they were 14 px `#8A93A5`).
English only: GRUB draws PF2 bitmap glyphs one at a time with no shaping, so Devanagari conjuncts and vowel signs
would come out wrong. The menu stays hidden: `grub/grub-theme.cfg` (installed as
`/usr/share/khoj-os/branding/grub-theme.cfg`) sets `timeout_style=hidden` and `timeout=0`, and `updates/`'s
`khoj-grub-cfg` turns that into a 1-second hidden wait, so Esc (or F4, F8) at start-up shows it even on UEFI firmware
that never reports Shift. GRUB reads its theme from `/boot`, so the bootloader step copies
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

The identity's own wallpapers, packaged, not redrawn: `tools/build_assets.py` copies `web/www/shared/wallpapers/*.svg`
(design/IDENTITY.md section 8) as they are. Sahyadri (dawn and night ridges with flat Deccan-trap tops) is the one
wallpaper, a light and dark pair, plus `lock-rings.svg` and `lock-rings-dark.svg`, the compass rings the lock screen
draws over it. Installed in `/usr/share/backgrounds/khoj-os/` as SVG and as 1920 x 1080 and 2560 x 1440 JPEG, with
`/usr/share/gnome-background-properties/khoj-os.xml` pairing light and dark. A change to the shared files reaches the
OS at the next asset build.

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

The Khoj logo is the Khoj browser brand's. The wordmarks, splash, sounds and wallpapers are part of Khoj OS (see `LICENSE`). The wordmarks are outlines of
Noto Sans and Noto Sans Devanagari (SIL Open Font License 1.1, `design/desktop/fonts/`); the GRUB fonts are made from the
same files. The Adwaita pointer theme is the GNOME Project's, under its own licence.
