# Option 2: Abhrak (अभ्रक), the chosen identity

**Pitch:** a calm, familiar desktop (centred taskbar, launcher, quick settings, material surfaces) that is clearly
Khoj's own: the Khoj logo as the launcher, folded-corner app tiles, Neel and Sui teal, and the Sahyadri hills as
the wallpaper.

The full spec is `design/IDENTITY.md`: tokens, the owner's rules, the distinguishing traits, motion and the shell
layout. This page lists the mockups.

## Assets

The mockups draw nothing of their own. They load the shipped files through `shared/`, a link to `web/www/shared/`:

| File | What it is |
|---|---|
| `icons.svg` | The glyphs |
| `apps.svg` | The app tiles |
| `khoj-logo.svg` | The Khoj logo, the launcher and the Khoj OS symbol, never redrawn |
| `wallpapers/*.svg` | The wallpapers |

The desktop shell and branding read the same files as text.

## Screens

Every screen is in English and Hindi (`-hi-`), light and dark. CI renders them at 1366 x 768; `desktop-*` also at
1024 x 600.

| File | What it shows |
|---|---|
| `desktop-*` | Books open at Science, Class 7, page 45, searching "conduct"; Ask in front, citing the same page. `desktop-abhrak-*` uses the Abhrak wallpaper |
| `start-*` | A two-pane launcher. Left, "Today": computer time, continue reading, homework. Right: apps and recent files. `start-solid-*` is solid mode (no blur) |
| `quick-settings-*` | The computer-time card, six tiles (on tiles filled, with the dog-ear), labelled brightness and volume sliders, and Lock, Restart and Shut down |
| `notifications-*` | The Today panel: the date, a week strip, school agenda and festivals, then notifications |
| `settings-parental-*` | Settings in guardian mode: run hours, the daily limit, install lock, SafeSearch and exam mode, allowed apps, the week |
| `lock-*` | The lock screen: clock, user, PIN and time left, with faint compass rings over the scrim |
| `time-over-*` | Computer time is over: what was saved, and when the computer opens again |
| `setup-*` | First boot, step 1: choose the language |
| `books-*` | The Books library for Class 7 |
| `ask-*` | Ask, full window: history, a worked maths answer, and the source page |
| `sheet-components-*` | Colour, type ramp, every control state, the logo, app icons at 16 to 48 px, glyphs, wallpapers |
| `sheet-states-*` | Empty, loading and error states for each flyout |
