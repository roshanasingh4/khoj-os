# Option 2: Abhrak (अभ्रक)

**Pitch:** a Windows 11 style desktop that is clearly Khoj's own: Indian mica as the material, Sahyadri ridges at dawn and at night as the wallpaper, dog-eared app icons, and a compass needle for the launcher.

Abhrak is the Hindi word for mica, the mineral India mines in Jharkhand, Bihar and Andhra Pradesh. Fluent named its window material after the same stone. Here the name is literal: every surface is a thin sheet tinted by the hills behind it.

## What it takes from Windows 11, and what it changes

| Windows 11 | Abhrak |
| --- | --- |
| Centred taskbar, Start, quick settings, notification centre with calendar | Kept: people who have used a school or cyber-cafe PC already know where things are |
| Mica on windows, Acrylic on flyouts | Kept as two materials, but solid first (see Materials) |
| Windows logo Start button | A compass needle, teal north and Khoj blue south, from the Khoj browser mark |
| Running indicator: a short pill | A small diamond, the needle's tip. Teal when the app has focus |
| Fluent app icons without plates | Every app sits on a rounded tile with its top-right corner folded like a page in a notebook. The browser keeps the round Khoj compass |
| Bloom wallpaper | "Sahyadri": layered basalt ridges with the flat Deccan-trap tops, a sun or moon ringed like a compass dial, village lights at night |
| Widgets board on the left of the taskbar | The time-left ring: "1 h 20 min left today", always visible, set by the guardian |
| Segoe UI Variable | Noto Sans with Noto Sans Devanagari, Regular and Semibold |

## Palette

| Name | Light | Dark | Use |
| --- | --- | --- | --- |
| Khoj Neel | `#1446A0` | `#8DB2FF` (dark text on it: `#0A1A3F`) | Primary buttons, selection, focus, the launcher's south needle |
| Sui (needle) teal | `#0D9488` | `#2DD4BF` | Time left, running and "now" markers, offline badges. Never body text on light |
| Haldi | `#E9A21F` | `#F5B841` | Search matches in Books, the sun, village lights |
| Abhrak (mica) | `#EDF1F7` | `#1B2132` | Window base, tinted by the wallpaper |
| Surface | `#FFFFFF` | `#232A3A` | Content inside windows; rises lighter in dark |
| Ink | `#141820` / `#4E5768` | `#EEF1F6` / `#B1B9C7` | Text and secondary text |

The dark accent is the same hue as Khoj Neel with only the lightness raised, so contrast holds in both themes.

## Type

- Noto Sans and Noto Sans Devanagari, shipped in Debian, designed as a pair. Regular 400 and Semibold 600 only. The one exception is the lock-screen clock at 124 px, set Light.
- English: caption 12, body 13.5 to 14, titles 14 (semibold), page titles 26.
- Hindi: body 15, nothing under 13, line height 1.55 to 1.7 so matras clear the line above.

## Shapes

- Windows 8 px, 0 px maximised. Flyouts 14 px. Controls 4 to 6 px. Chips are pills.
- The dog-ear: app tiles, and the book citation card in Ask. Nowhere else, so it stays a signature, not a texture.

## Materials and old PCs

- **Abhrak (windows):** opaque. A blurred copy of the wallpaper is made once, when the wallpaper changes, and windows take its average tint. No live blur ever, so it costs nothing per frame.
- **Patal (taskbar and flyouts):** 86 to 88 % opaque fill over a 28 px backdrop blur on machines that can afford it. Text sits on that near-solid fill, never on clear glass.
- **Solid mode** is the default on 4 GB machines, software rendering, battery saver or "Reduce transparency". It is the same tint as a flat fill: `start-solid-light` and `start-solid-dark` show it. Nothing else changes, so the two modes look like one design.

## Screens

Every screen has a light and a dark file.

- `desktop-*`: Books open at Science, Class 7, page 45, with a search for "conduct" and 5 results; Ask in front, answering with a citation to the same page. `desktop-hi-*` is the same desktop in Hindi.
- `start-*`: the launcher with search, 12 pinned apps and "Pick up where you left off".
- `quick-settings-*`: Wi-Fi, night light, study mode, dark theme, Hindi typing, large text, two sliders, the time-left card and battery.
- `notifications-*`: guardian, update, Notes and Books notifications above the July calendar.
- `lock-*`: clock, avatar and name, PIN field and "Computer time left today".
- `parental-*`: Settings, Parental controls, unlocked with the guardian PIN: run hours per weekday on a 6 am to 10 pm lane, daily limits, install lock, allowed apps.

## Words

Plain and short, written for a Class 7 student and a parent. The content (heat, conduction, page 45) is the same across Books, Ask, Start and the lock screen so the screens read as one afternoon on one computer.
