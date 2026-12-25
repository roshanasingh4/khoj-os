# Option 3: Kaanch (काँच)

**Pitch:** a calm, premium desktop of tinted glass over painted Sahyadri hills, with a floating shelf, Control Centre-style quick settings and the Khoj compass in every shape.

Kaanch means glass. The option takes its materials and finish from macOS Sonoma and HarmonyOS PC, but the layout is a Khoj one: a centred shelf with the launcher at its start, and a separate tray at the trailing end. There is no top menu bar.

## Identity

- **Wallpaper:** the Western Ghats in layers, with flat-topped Deccan plateaus, mist between the ridges and a river. Light mode is late afternoon, with the sun low over the hills. Dark mode is night, with a crescent moon, stars and the lamps of a village on the hillside. Both are drawn in SVG, so they stay sharp at any size and weigh a few kilobytes.
- **Accent:** Khoj blue (#1446A0 light, #3D6FD1 dark) for selection and primary buttons. The teal of the compass needle (#0D9488 light, #2DD4BF dark) marks "on": the front app on the shelf, toggles, the time-left ring. Haldi (#E59A1A light, #F2B544 dark) marks attention: unread notifications, search hits, the last minutes of computer time.
- **Shapes:** app icons sit on a soft squircle with a light top sheen. The launcher button is four tiles, with the top right one round and teal, as the needle points north. Window controls sit together in one pill on the right, so they read as neither Mac traffic lights nor Windows caption buttons.
- **Type:** Noto Sans with Noto Sans Devanagari, Regular and Semibold. Body is 14 px in English and 15 px in Hindi, and captions are 12.5 px and 13 px. The lock clock is Noto Sans Light at 124 px.
- **Icons:** ten app icons of our own (Browser, Books, Ask, Wikipedia, Python, Blocks, Files, Notes, Calculator, Settings) and four more in the launcher. None has letters in it, so the same icon works in both languages.

## Materials and the cheap fallback

No surface uses a live blur. The shelf, tray, launcher, quick settings, notifications and lock card draw a copy of the wallpaper that is blurred once, when the wallpaper changes, under a tint (a fake Mica). This costs one texture and no per-frame work, and the text always sits on a steady surface. With 4 GB or less, software rendering or "Reduce transparency", the picture is dropped and the same tint is drawn solid: see `desktop-en-light-noblur`.

## Screens

Every screen is rendered in English and Hindi, light and dark: `<screen>-<en|hi>-<light|dark>.html`. The desktop screens also render at 1024x600, where the shelf moves to the left so the tray keeps its room.

| Screen | Files |
| --- | --- |
| Desktop: Books open at an NCERT page with search hits, Ask with an answer that cites the book | `desktop-*` |
| Launcher: search, all apps, continue where you left off | `launcher-*` |
| Quick settings | `quick-*` |
| Notification centre with the calendar | `notifications-*` |
| Lock screen with "Computer time left" | `lock-*` |
| Settings, Parental controls, unlocked with the parent PIN | `parental-*` |

All the pages are built by `kaanch.js` from one string table, so English and Hindi always show the same thing.
