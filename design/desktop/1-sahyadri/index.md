# Option 1: Sahyadri

**Pitch:** The Khoj browser's family look grown into a ChromeOS-style desktop. It has calm Material tonal surfaces in Khoj blue, round app icons that echo the compass logo, and paired morning and night wallpapers of the Western Ghats.

Inspired by ChromeOS and Material You (see `../../research.md`). Every screen is in light and dark. The Hindi screens are `desktop-hi-dark`, `launcher-hi-light`, `settings-hi-light` and `lock-hi-dark`.

## Plan

**Palette.** Tonal roles are generated from the Khoj blue hue.

| Role | Light | Dark |
|---|---|---|
| Accent (Khoj blue) | #1446A0 | #B1C5FF |
| Accent container | #DAE2FF | #1D4699 |
| North teal (time left, linked status) | #00796B on #9EF2E4 | #5FDBC8 on #005047 |
| Surface | #F8F9FF | #111319 |
| Container high | #E6E8EF | #272A31 |
| Text | #191C21 | #E2E2EA |
| Outline variant | #C3C6D2 | #434751 |

**Type.**
- Noto Sans with Noto Sans Devanagari. They were designed as a pair and ship in Debian `fonts-noto-core`.
- Body is 14/20 in English and 15/22 in Hindi. Captions are 12 px in English and 13 px in Hindi. Titles are 13 to 22 px Semibold. The only large type is the lock clock.

**Layout.**

```
+---------------------------------------------------------------+
|  wallpaper: layered hills, mist, river, sun or moon            |
|   +--Books (inactive)----------+                               |
|   | search "conduction" 1 of 5 |   +--Ask (focused)---------+  |
|   | results |  book page 46     |   | question / answer       |  |
|   |         |  highlight, figure|   | citation: page 46 [Open]|  |
|   +----------------------------+   +-------------------------+  |
+---------------------------------------------------------------+
| (compass)      [browser books* ask* wiki py blocks files ...]  [1h20 left][EN][bell 3][wifi vol 72% | date 4:35] |
+---------------------------------------------------------------+
```

- **Shelf:** 48 px with centred pinned apps, a dot under running apps and a wider accent bar under the focused one.
- **Bubbles:** the launcher, Quick Settings and notifications are 20 px rounded bubbles that rise from the shelf.
- **Windows:** 14 px radius, a 40 px title bar with app icon, title, and minimise/maximise/close. The inactive window has a flatter title bar and a lighter shadow.

**Motion.**
- Bubbles slide up 8 px and fade over 200 ms with `cubic-bezier(.2,0,0,1)`.
- Windows scale from 0.98 over 150 ms.
- Reduce motion turns both into an 83 ms fade.

**Materials.**
- The shelf and bubbles are wallpaper-tinted and 74 to 95% opaque, with a blur on capable PCs.
- In solid mode (4 GB or less, or a software renderer) the blur is dropped and the same tint becomes opaque. Because the surfaces are nearly opaque already, they look almost the same.
- Text never sits on a translucent fill.

**The one memorable element.** The compass. The launcher button and the browser icon are the Khoj compass, and the north teal from the logo is used only for time: the time-left pill, the Quick Settings time card and the lock screen pill. On this OS, teal always means time.

## Critique against generic defaults

- **SaaS card kit (equal rounded cards, one radius, grey shadows).** Radii follow a hierarchy instead: 8 px controls, 14 px windows, 18 px tiles, 20 px bubbles. Depth comes from Material tonal steps, and shadows are reserved for windows and bubbles.
- **Gradient washes as decoration.** The only gradients are the wallpaper, a real illustrated landscape, and the 1 px highlight on the app icons.
- **Cream and terracotta, or near-black with one acid accent.** The palette is the Khoj browser's blue and teal. Dark mode is tonal blue-grey (#111319), not #0B0B0B.
- **Eyebrow labels, middle-dot meta strings, monospace data, arrows on buttons.** None. Labels are sentence case and buttons say what they do ("Open page 46").
- **Generic stock-Linux look.** This is the main risk of a ChromeOS-like shell. The answer is a Khoj-specific identity: round compass icons, the paired Sahyadri wallpapers, teal used only for time, and the computer-time pill as a permanent tray item, which no other OS has.
