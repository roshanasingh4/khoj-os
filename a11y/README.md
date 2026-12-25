# Screen reader (`a11y/`)

Orca, with eSpeak NG speaking English and Hindi, for the Khoj OS desktop (labwc) and the kiosk. Contract:
`docs/contracts.md`, "Screen reader (`a11y/`)".

| Keys | What it does |
|---|---|
| Ctrl+Alt+N | Start the screen reader, or start it again (as in NVDA) |
| Super+Alt+S | Screen reader on or off (as in GNOME) |
| Insert | The screen reader key (Insert twice: a normal Insert) |

The key list for students is `www/keys/index.html` (English and Hindi), served at `/a11y/keys/`.

## The problem: Orca's keys on Wayland

On X11, Orca grabs its keys itself. On Wayland only the compositor sees the keyboard, so Orca 48 and later (through
at-spi2-core 2.56's `AtspiDeviceA11yManager`) asks the compositor over D-Bus: the interface
`org.freedesktop.a11y.KeyboardMonitor` on the name `org.freedesktop.a11y.Manager`. GNOME (mutter), KDE (KWin) and
niri (since July 2025) offer it. labwc does not, in 0.8.3 (Debian trixie) or in its main branch as of December 2026
(`907c695a`), and no other wlroots compositor does. Without it Orca still speaks focus and text, but none of its own
commands work (Insert+T, say all, browse mode on web pages, structural navigation). This was checked against the
sources:

- at-spi2-core `atspi/atspi-device-a11y-manager.c` (2.56.2 in trixie): requests `<app>.KeyboardMonitor`, calls
  `WatchKeyboard` and `SetKeyGrabs`, and is used by `atspi_device_new_full` when `WAYLAND_DISPLAY` is set.
- Orca 48.1 `input_event_manager.py`: `Atspi.Device.new_full("org.gnome.Orca")` when at-spi is 2.55.90 or newer.
- mutter `data/dbus-interfaces/org.freedesktop.a11y.xml` and `src/core/meta-a11y-manager.c` (the interface, and
  access only for the owner of `org.gnome.Orca.KeyboardMonitor`); niri `src/dbus/freedesktop_a11y.rs` (first in
  commit `672bf3e1`, 2025-07-16; modifier tracking fixed in `f46338c1`).

## The choice: a labwc patch, not an evdev helper

Two ways to offer the interface were weighed: a patch to labwc, or a separate privileged helper that reads
`/dev/input/event*` with libevdev, grabs the keyboards (`EVIOCGRAB`) and passes the keys it doesn't want back through
`uinput`. **The patch was chosen** because:

- **It sees the keys as the session does.** The compositor already has the xkb state: the layout (English, Hindi
  InScript through Fcitx5), the modifiers and the keysym. A helper would have to rebuild that from raw scan codes and
  could get it wrong whenever the layout changes.
- **Nothing new runs as root or in the `input` group.** A helper that reads every keyboard is a keylogger with root
  rights by design. In the patch the keys never leave the compositor, except to the screen reader, and only the
  process that owns `org.gnome.Orca.KeyboardMonitor` on the user's own session bus may ask (as in mutter).
- **No re-injected keyboard.** With `EVIOCGRAB` and `uinput`, every key goes through one more process. If the helper
  hangs, the whole keyboard is gone; the virtual keyboard has its own repeat and layout, and adds latency.
- **It is the design everyone else uses** (GNOME, KDE, niri), so Orca behaves as upstream tests it.
- **It is small**: about 800 lines in one new file, and five hooks (one `if` in the key handler, init and finish,
  the build option). It uses sd-bus (libsystemd), which trixie's labwc already links through its dependencies.

The cost: labwc must be rebuilt for each Debian update of it. `a11y.yml` fails when trixie's labwc moves past the
version in `labwc/pin.env`, so the rebuild is noticed, and the patch is also built against labwc's main branch.

## What is here

| Path | What it is |
|---|---|
| `labwc/src/a11y-keyboard-monitor.c`, `labwc/include/a11y-keyboard-monitor.h` | The KeyboardMonitor, in labwc's code style (GPL-2.0-only, as labwc) |
| `labwc/hooks-0.8.3.patch`, `labwc/hooks-master.patch` | The hooks, for trixie's 0.8.3 and for labwc's main branch |
| `labwc/make-patch.sh` | Prints the whole patch (hooks and new files) for one of the two |
| `labwc/build-deb.sh`, `labwc/pin.env` | Rebuilds trixie's labwc source package with the patch: `labwc_0.8.3-1+khoj1` |
| `packages.txt`, `ci-prebuild.sh`, `ci/trixie-prebuild.sh` | The patched labwc, Orca, speech-dispatcher, eSpeak NG and at-spi as an offline apt repository (`dist/debs`) |
| `install-into-rootfs.sh` | Installs those packages and our files into the image |
| `bin/khoj-screen-reader` | On, off, toggle, status, the login check and the quick settings switch (`127.0.0.1:8751`) |
| `systemd/` | User units: `khoj-orca.service`, `khoj-screen-reader-session.service`, `khoj-a11y-ctl.socket` |
| `orca/user-settings.conf` | Orca defaults: Insert as the Orca key, NVDA-like keys, English and Hindi profiles, eSpeak NG |
| `env/session.env`, `env/browser-flags` | `ACCESSIBILITY_ENABLED=1` for the session, `--force-renderer-accessibility` for Chromium |
| `env/90_khoj-a11y.gschema.override` | GSettings `toolkit-accessibility=true`, so GTK apps and Chromium always load their at-spi bridge |
| `labwc-config/keybinds.xml` | Ctrl+Alt+N and Super+Alt+S for labwc's `rc.xml` |
| `www/keys/` | The key list, English and Hindi |
| `tests/e2e.sh`, `tests/kbmon_client.py` | The end-to-end test in headless labwc |

## How the interface behaves

- Methods: `GrabKeyboard`, `UngrabKeyboard`, `WatchKeyboard`, `UnwatchKeyboard`, `SetKeyGrabs(au modifiers,
  a(uu) keystrokes)`. Signal: `KeyEvent(b released, u state, u keysym, u unichar, q keycode)`, sent only to clients
  that watch or grab (unicast). `keycode` is the xkb keycode (evdev + 8), which Orca matches with GDK's keymap.
- A grabbed modifier (Orca's Insert) is kept from the focused window, and so is every key pressed while it is held.
  Pressed twice within the keyboard's repeat delay, the second press goes through, so Insert still works.
- Keystroke grabs ignore Caps Lock and Num Lock. VT switching (Ctrl+Alt+F1 to F12) is never kept.
- Only the owner of `org.gnome.Orca.KeyboardMonitor` may call the methods; others get `AccessDenied`. When that
  owner changes or leaves the bus, its watches and grabs end. If labwc loses the bus it tries again every 2 seconds.
- `LABWC_A11Y_KEYBOARD_MONITOR=0` in labwc's environment turns it off.

## Upstream

The patch is ready to send to labwc in form (labwc's style, `scripts/check`, gcc and clang with `--werror`, an
option to build without it; `a11y.yml` checks all of this and keeps the patch for labwc's main branch as an
artifact). **It has not been sent, and must not be sent as it is**: labwc's `CONTRIBUTING.md` does not accept
contributions that contain AI-generated content. Read that policy first. A person who wants this in labwc should open
an issue to discuss the feature and write the upstream change themselves, using the description above and the niri
and mutter sources as references.

## Limits

- **The kiosk (Cage) has no KeyboardMonitor.** There Orca speaks focus changes and what is typed, and Tab and the
  arrow keys work, but Orca's own commands do not. Ctrl+Alt+N and Super+Alt+S reach the page, so khoj-web's pages turn
  the screen reader on through the switch (see the contract). Moving the kiosk to labwc fixes this.
- No `PointerLocator` (Orca's mouse review).
- Caps Lock as the Orca key would still toggle Caps Lock (wlroots updates the lock state before the compositor sees
  the key), so the Orca key is Insert, as in NVDA's desktop layout.
- If Orca grabs the whole keyboard (`GrabKeyboard`, used by Orca's learn mode) and then hangs without leaving the
  bus, the keyboard stays with it until Orca is stopped. Ctrl+Alt+F1 to F12 still switch VTs.
- `--force-renderer-accessibility` builds the accessibility tree in every Chromium renderer, which costs some memory
  and CPU on 4 GB PCs even when no screen reader runs. It is on always, so that pages opened before Orca started can
  be read too; `perf/` can measure it.
- Orca says its own "Screen reader on." as well as ours, so English is heard twice.
