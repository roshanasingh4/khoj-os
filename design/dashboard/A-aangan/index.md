# Direction A: Aangan (आँगन)

**Pitch:** the parent app that feels like the UPI app they already trust: your child's face at the centre, one sentence
that says if they can use the computer and how long is left, and three big buttons that do what they say.

Aangan is the courtyard of an Indian home, where the family sees each other through the day. Here it is the one screen
where a parent sees each child's day on the computer.

The research behind it is in `../research.md`.

## The idea in one screen

```
 Namaste               [English] [bell]
 Sharma family
 +----------------------------------+
 | (o) On the computer now  [Listen] |   card tinted by state:
 |            ( photo )             |   green  can use now
 |              Riya                |   amber  almost over
 |      Class 7, Home computer      |   grey   time over
 |  Riya can use the computer now   |   red    locked
 |        1 h 10 min left today     |
 | [Lock now] [Add time] [Pause net]|   same three, same order, always
 +----------------------------------+
 | (photo) Aman  Time over today  > |
 +----------------------------------+
 [Home]   [Rules]   [Report]   [Help]
```

- **The halo.** The child's photo sits inside a ring that is today's time: the coloured arc is what is left. The whole
  card takes the colour of the state, always with words. This is the one bold element; everything else is quiet.
- **The photo.** The parent adds a photo of the child (the mockups use illustrated stand-ins). The small badge on the
  photo is the symbol the child picked on the computer's profile screen (kite, sun, ...), so the parent and the child
  are looking at the same mark.
- **Three actions** in the shape of the UPI quick-action row: Lock now, Add time, Pause internet. When the computer is
  locked, the first one becomes Unlock in the same place.

## Screens

Every screen exists in Hindi and English, light and dark: `<screen>-<hi|en>-<light|dark>.html`. Hindi is the default.
CI renders each at 360x800 and 390x844 (`wide-*` at 1366x768). The HTML files are written by `build.mjs` (plain
string templates, one place for the English and Hindi copy); edit it and run `node build.mjs`, never the HTML.

| Screen | What it shows |
|---|---|
| `welcome` | Language first (हिंदी, English), three promises, "Link a computer" |
| `scan` | Camera with a QR frame; how to find the code on the computer; type the code instead |
| `approve` | "Is this your computer?" with the name the computer shows, who uses it, "Yes, link it" or "This is not my computer" |
| `home` | Each child: Riya on the computer (the halo card), Aman whose time is over, and the weekly report notice |
| `child` | Riya today: the halo, time per app, the allowed hours with a "now" line, and what the app can and cannot see |
| `rules` | Routines (School days, Exam week, Holidays) as big choices, then the routine's contents as plain toggles and a stepper |
| `apps` | Every app with its dog-eared Khoj tile, today's minutes and its limit |
| `app-limit` | The sheet for one app: time per day as chips, when as chips, Save |
| `confirm-lock` | "Lock the home computer now?", what Riya will see, that her work is kept, how to undo |
| `confirm-time` | Add 15, 30 or 60 minutes as three big numbers, with the new time left |
| `confirm-net` | "Pause the internet?", what keeps working (books, tutor, Wikipedia are on the computer) |
| `done` | The receipt: full-screen colour, a big mark, "Home computer is locked", when, and the computer's answer |
| `waiting` | The receipt when the computer is off: it will lock when it comes on in the next 10 minutes |
| `locked` | Home after locking: the card turns red and the first button becomes Unlock |
| `report` | The week: total time with a trend, bars per day split into study and internet, a "tonight, 15 minutes" idea, Listen, Send to family |
| `help` | "Listen: how this app works", short videos, add someone from the family to help, what the app can see, 1930 and 14416 |
| `empty` | No computer yet: three steps and "Scan the code" |
| `offline` | No internet on the phone: last known state, greyed, with "Try again" and what still works |
| `wide-home` | The same home on a laptop or tablet: a navigation rail, the halo card, today's apps and the other child |

## Tokens

The Khoj OS identity (Abhrak): Khoj Neel for actions and selection, Sui teal for "can use", Haldi for "almost over" and the
internet, a red for locked and danger, on a cool mica canvas (not white, not cream).

| Token | Light | Dark | Use |
|---|---|---|---|
| `--canvas` | `#EEF2F8` | `#0D111B` | Behind cards |
| `--surface` | `#FFFFFF` | `#171D2A` | Cards, sheets, tab bar |
| `--accent` | `#1446A0` | `#8DB2FF` | Primary buttons, selected tab, switches |
| `--go-fill`, `--go-wash` | `#0D9488`, `#DDF3EF` | `#2DD4BF`, `#10302F` | Can use now, Add time |
| `--warn-fill`, `--warn-wash` | `#E9A21F`, `#FCEFD2` | `#F5B841`, `#3A2C10` | Almost over, internet time |
| `--stop-fill`, `--stop-wash` | `#C4314B`, `#FBE3E7` | `#FF8A9B`, `#3B1A22` | Locked, Lock now |
| `--ink`, `--ink-2`, `--ink-3` | `#141820`, `#4A5366`, `#6B7487` | `#EEF1F6`, `#B4BCCA`, `#8C95A7` | Text |

- **Type:** Noto Sans and Noto Sans Devanagari (the Khoj OS pair; on a phone the system sans). Body 16, nothing under
  12 (scale labels) or 13 (text). The time left is 32 to 34 px bold, because the number is the answer. Hindi line height
  1.7, headings 1.45.
- **Shapes:** the child card 28 px, lists and cards 22, action tiles 20, buttons are full pills 56 px tall, sheets 28 at
  the top. Larger things are rounder.
- **Icons:** the Khoj OS stroke set on a coloured disc on every row. App icons are the OS's dog-eared tiles.
- **Touch:** every target is at least 44 px; primary buttons 56 px; the three actions 104 px tall.

## Rules for the build (when this direction is picked)

- Hindi first: the first screen asks for the language; the toggle is on every tab's app bar.
- Every consequential action is a bottom sheet (what, who, what the child sees, how to undo) and ends on a receipt that
  shows the computer's own answer (`done`, `waiting`), from the command states in `docs/contracts.md`.
- "Listen" reads the status card and the weekly report with the phone's own speech engine. No audio is downloaded.
- No web fonts on the phone, no images except the child's photo, which stays on the dashboard server.
