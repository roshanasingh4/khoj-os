# Khoj OS identity: Abhrak

**Abhrak** (अभ्रक, mica) is the desktop identity of Khoj OS. Its layout is calm and familiar: a centred
taskbar, a launcher, quick settings and material surfaces. Its details are Khoj's own: the Khoj compass logo,
a folded notebook corner, Neel and Sui teal, and wallpapers of the Sahyadri hills.

This file is the spec for everyone who builds Khoj OS screens:

- the desktop shell (labwc, the panel, the launcher, the lock screen and the time-over screen)
- the dashboard and every web screen under `web/www/`
- the setup, guardian and Books screens

Mockups of every screen are in `design/desktop/2-abhrak/`, in English and Hindi, light and dark. CI renders
them. Treat the mockups and this file as the spec: where a screen and this file disagree, this file wins.

## 1. Rules from the owner

These apply everywhere and nothing overrides them.

1. **No coloured side stripes.** Never put a coloured left or right border, or an inset bar, on a notification,
   card, toast, row, menu item, callout or quote.
   - To show state, use a filled container (the selected nav item), a tinted fill (a warning toast), an icon,
     or the words.
   - To show "now", use a small teal diamond or dot next to the text.
   - Neutral 1 px dividers *between* parts of a control, such as the chevron split on a quick tile, are allowed.
2. **Use the real Khoj logo, and only it.** The logo is the Khoj browser's mark: a Neel disc, a white compass ring
   with four ticks, and a needle with a teal north half turned 35 degrees.
   - **Two forms, two jobs.**
     - **Start** (the launcher button) uses the one-colour compass symbol, `icons.svg#khoj`, in Neel (`--k-primary`).
       It has the same ring, ticks and needle as the logo, with heavier strokes so it holds at 16 to 24 px.
     - **The Browser** keeps the full-colour logo (`khoj-logo.svg`, `apps.svg#app-browser`).
     - The full-colour logo is also the setup and boot mark.
   - **Source:** the Khoj browser brand, `khoj/branding/logo/khoj-logo.svg`, copied unchanged to
     `web/www/shared/khoj-logo.svg`. `apps.svg#app-browser` and `#app-khoj` hold the same paths. Only the gradient
     ids are renamed, to `kl-bg` and `kl-north`.
   - **It is a disc.** Never put it in a tile or fold it. Never redraw, recolour, crop or stretch it. Never show the
     bare needle on its own.
3. **Typography must look premium.**
   - Use Noto Sans and Noto Sans Devanagari, with real font files (`fonts-noto-core`) and no synthetic bold.
   - Use the tuned ramp and tracking below, with kerning and ligatures on, and tabular figures for numbers.

## 2. What makes it Khoj, not Windows

Keep these traits when you build a screen. They are what the critic checks.

| Trait | What it looks like | Where |
|---|---|---|
| The folded corner (dog-ear) | The top-right corner is cut at 45 degrees and the fold shows as a small triangle, like a notebook page with its corner turned down | App tiles, the selected nav item, on quick tiles, the citation card, the launcher search field |
| The compass | The one-colour compass symbol in Neel is Start. The full-colour logo disc is the Browser, setup and boot (rule 2) | Taskbar, setup, boot |
| The needle colour | Sui teal means "time and now": time-left rings, the today dot, running markers on the hours chart | Everywhere time is shown |
| Time left is always visible | A ring around an hourglass, next to the clock: `1:20` | Taskbar tray, Start "Today", quick settings (first card), lock screen |
| Running indicators | A 5 px grey diamond for a running app, a 16×3 Neel pill for the focused app, 2 px above the bottom edge | Taskbar |
| Caption buttons | 32 px round hover plates spaced 4 px apart. Only close tints, with sindoor at about 14% | Every window |
| Start is two panes | Left, "Today": the computer-time arc, continue reading (cover and page), homework from Notes. Right: a 4-column app grid with 40 px tiles, a plain "All apps" link, and recent files | Launcher |
| Today panel | A single panel: the date as the title, a week strip with school days and festivals, the agenda, then notifications | Clock flyout |
| Book-first content | A citation card with the book cover, page-accurate "From your book" labels, and the paper page on a desk | Ask, Books |
| Wallpapers | Sahyadri (layered Western Ghats ridges with flat Deccan-trap tops, a sun, birds; at night a moon and village lamps) with grain. The only wallpaper | Desktop, lock, setup |

Fluent traits that we do **not** copy:

- the Fluent icon glyphs or the Windows logo
- square caption buttons, or a red close plate that fills the button
- a full-width accent bar on the selected item
- Segoe
- an acrylic tint on everything
- a widget board

## 3. Colour

All values are tokens in `web/www/shared/khoj-os.css`. Use tokens, never raw values. Dark is a separate,
tuned palette. It is not light inverted.

| Role | Token | Light | Dark |
|---|---|---|---|
| Khoj Neel (primary, focus, selection) | `--k-primary`, `--k-on-primary`, `--k-primary-soft` | #1446A0, #FFFFFF, #E3EBFA | #8DB2FF, #0A1A3F, Neel 16% |
| Sui teal (time, now, running) | `--k-needle`, `--k-needle-ink` | #0D9488, #0B7A6F | #2DD4BF, #5EE3D0 |
| Haldi (highlight, warning; never text on light) | `--k-accent` | #E9A21F | #F5B841 |
| Sindoor (danger, close hover) | `--k-danger` | #C4314B | #FF8A9B |
| Window material (Mica, opaque) | `--k-mica` | #EDF1F7 | #1B2132 |
| Surfaces | `--k-surface`, `-2`, `-3` | #FFFFFF, #E9EDF3, #DDE3EC | #1E2433, #262D3E, #303849 |
| Ink | `--k-ink`, `--k-ink-2`, `--k-ink-3` (icons only) | #141820, #465063, #6E7788 | #EEF1F6, #B5BDCB, #8A93A5 |
| Lines | `--k-line`, `--k-line-strong`, `--k-hairline`, `--k-edge` | #D5DBE5, #858D9C, 9% ink, 75% white | #343C4F, #7A8396, 7.5% white, 9% white |
| Lock and time over | `--k-lock-bg`, `--k-lock-ink` | #0D1838, #FFFFFF | same |

Contrast:

- Body text is at least 7:1 on its surface.
- Secondary text and icons are at least 4.5:1.
- Field borders and focus rings are at least 3:1.
- Text over a wallpaper always sits on a scrim. On the lock screen the scrim is #0B1F4A, 58% at the top and
  fading to 0 by 55% of the height, so the clock reaches 4.5:1 on the light dawn wallpaper.

## 4. Type

The fonts are **Noto Sans** and **Noto Sans Devanagari**, at weights 400 and 600. Weight 300 is used only for
the lock clock and display numbers.

Two densities share one ramp. Web screens (`--k-t-*`, used by children and parents) start at 14 px. The
desktop chrome (taskbar, flyouts, title bars) is the denser column, read at arm's length on a laptop. No text in
either is smaller than 12 px, and no Hindi text is smaller than 13 px.

| Step | Web, English | Web, Hindi | Desktop chrome, English / Hindi | Weight | Tracking | Use |
|---|---|---|---|---|---|---|
| Caption | 14 / 20 | 15 / 26 | 12 / 16, 13 / 20 | 400 | +0.01em | Hints, status lines, meta |
| Secondary | 15 / 22 | 16 / 27 | 13 / 18, 14 / 22 | 400, 600 | 0 | Lists, menus, buttons |
| Body | 16 / 24 | 17 / 29 | 14 / 20, 15 / 24 | 400, 600 | 0 | Default |
| Reading | 17 / 26 | 18 / 30 | 15 / 24, 16 / 26 | 400 | 0 | Book pages, answers |
| Subtitle | 20 / 28 | 20 / 32 | same | 600 | -0.006em | Panel titles |
| Title | 28 / 36 | 28 / 44 | same | 600 | -0.014em | Page titles |
| Display | 40 / 48 | 40 / 56 | same | 300, 600 | -0.02em | Big numbers |
| Lock clock | 128 / 128 | same | same | 300 | -0.03em | Lock screen only |

Tokens: `--k-t-xs` 14, `--k-t-s` 15, `--k-t-m` 16, `--k-t-body-l` 17. Under `:lang(hi)` they are 15, 16, 17 and 18,
with a line height of 1.7. Then `--k-t-l` 20, `--k-t-xl` 28, `--k-t-2xl` 32, `--k-t-display` 40. Tracking tokens are
`--k-ls-xs`, `-m`, `-l`, `-xl`, `-display` and `-huge`.

Rendering rules:

- **Devanagari is never tracked.** Letter spacing breaks the shirorekha and the conjuncts. The shared CSS
  resets `letter-spacing` to 0 under `:lang(hi)`.
- **Hindi needs taller lines.** It sits one size step up, with line heights about 1.6 times the size, because
  of its matras and conjuncts.
- **Turn on the font features.** Use `font-kerning: normal`, the `kern`, `liga` and `calt` features, and
  `font-synthesis: none`. Use greyscale antialiasing on light-on-dark text.
- **Use tabular figures** for clocks, timers, percentages, counts and steppers (`.k-num`).
- **Write in sentence case.** Never use all caps, including on small labels. Use digits for numbers.
- **Put a space around the ratio colon** in maths ("2 : 3"). Write times as 4:35 pm, and शाम 4:35 in Hindi.

## 5. Space, shape and elevation

**Grid.** Everything is on a 4 px grid. Spacing tokens `--k-s1` to `--k-s7` are 4, 8, 12, 16, 20, 24 and 32 px.
Every button, icon button, row and field is at least 44 px (`--k-target`). Chips and segmented buttons are at
least 40 px (`--k-target-s`). Taskbar buttons are 40 px and the taskbar is 48 px.

**Radii:**

| Radius | Use |
|---|---|
| 4 (`--k-r-s`) | Controls |
| 6 (`--k-r-m`) | Buttons and fields |
| 8 (`--k-r-l`) | Cards, windows and dialogs. A maximised window has 0 |
| 14 (`--k-r-xl`) | Flyouts |
| 16 | Lock and setup cards |
| Pill | Chips and the PIN field |

**Hairlines.** Every surface has a 1 px inner hairline (`inset 0 0 0 1px --k-hairline`). Sheets and windows
also have a 1 px top edge highlight (`inset 0 1px 0 --k-edge`). The hairline is the same colour all round,
never coloured on one side (rule 1).

**Elevation.** Each level pairs an ambient shadow with a key shadow:

| Level | Token | Use |
|---|---|---|
| 1 | `--k-shadow-1` | Controls |
| 2 | `--k-shadow-2` | Cards |
| 3 | `--k-shadow-3` | Flyouts and dialogs |
| 4 | `--k-shadow-4` | Focused window |

A background window uses a lighter shadow and an inactive Mica (`#F2F4F8` light, `#191D28` dark). Its title
text is `--k-ink-3`.

**The dog-ear.**

```css
clip-path: polygon(0 0, calc(100% - 12px) 0, 100% 12px, 100% 100%, 0 100%);
```

`::after` adds a 12 px triangle that shows the fold: `linear-gradient(225deg, transparent 50%, <fold colour> 50%)`.

| Size | Use |
|---|---|
| 10 px | Nav items |
| 12 px | Tiles and fields |
| 14 px | Cards |

## 6. Materials

| Material | Recipe | Use |
|---|---|---|
| Mica | Opaque `--k-mica`. The shell may tint it 4% with the wallpaper's average colour | Window backgrounds |
| Sheet | `--k-noise` over `--k-sheet` (92% opacity), `backdrop-filter: blur(30px) saturate(1.5)`, plus the hairline, edge and shadow-3 | Flyouts: Start, quick settings, Today panel, menus |
| Taskbar | The same as a sheet at 90% opacity, with a top hairline and edge | Taskbar |
| Noise | A 128 px feTurbulence tile at 4.5% alpha. It stops banding and makes the glass read as material | Over every sheet and wallpaper |
| Solid (fallback) | `html.k-solid`: an opaque `--k-sheet-solid` and `--k-bar-solid`, no blur, motion cut to an 83 ms fade | Default on 4 GB machines. Also with `prefers-reduced-transparency`, forced colours, or no `backdrop-filter` |

The solid fallback must look designed, not broken. The `start-solid-*` mockups are the reference. Never put
text directly on blur: text sits on a surface or a near-opaque sheet.

## 7. Icons

- **App tiles** (`web/www/shared/apps.svg`, inline once per page).
  - Each tile is a folded-corner squircle with a 120 degree gradient, a top-left sheen, a white glyph and a
    contact shadow.
  - `app-<name>` is the 48 grid, for 32 px and larger. `app-<name>-s` is the 24 grid, for 16 to 24 px.
  - The Browser is the exception. Its icon is the Khoj logo disc, with no tile and no fold (rule 2).
  - Every glyph must be recognisable at 16 px without its colour. Python, for example, is two interlocking
    snakes, a blue one and a yellow one, each with an eye. It is not a letter.
- **System glyphs** (`web/www/shared/icons.svg`, linked as `/shared/icons.svg#name`).
  - One monoline set on a 24 grid with a 1.6 px stroke and round caps and joins, in `currentColor`.
  - Draw them at 16, 20 or 24 px. Tray glyphs come from the same set at 16 px.
  - Existing ids are kept stable.

## 8. Wallpapers

The wallpapers are in `web/www/shared/wallpapers/`. They are SVG, under 12 KB each, and scale to any screen.

| File | Description |
|---|---|
| `sahyadri-light.svg` | Dawn over six ridges with flat tops, a haldi sun with a glow, and birds. The default |
| `sahyadri-dark.svg` | The same ridges at night, with a moon, stars, rim light and village lamps |
| `lock-rings.svg`, `lock-rings-dark.svg` | The lock screen's four compass rings round the sun or moon: 25% white by day, 10% at night |

The Sahyadri hills are the only wallpaper: desktop, lock and setup all open on them. Both scenes have
soft-light grain.

Two rules keep the art clean:
- **No straight bands.** Each haze band is painted inside its own ridge path, so there is no straight edge across
  the hills.
- **Lamps are uneven.** Village lamps are uneven clusters of single warm dots of different sizes, with no halos.
  Paired dots with halos read as eyes. These files, `icons.svg`, `apps.svg` and `khoj-logo.svg` are the export the shell and
branding read (as text) through `design/desktop/2-abhrak/shared/`, a link to `web/www/shared/`. The mockups load the
same files, so the OS and the mockups cannot drift. `os.js` has no `__assets` object any more. The lock screen alone adds the rings (`lock-rings*.svg`). The desktop has no rings.

## 9. Motion

Motion is decelerate-only and short, so nothing bounces or overshoots. It should feel as if a page is turned:
quick, settled and quiet.

| Event | Duration | Curve | Movement |
|---|---|---|---|
| Hover and press fill | 100 ms (`--k-fast`) | linear | Colour only |
| Toggle, check, tab | 167 ms (`--k-med`) | `--k-ease` (0,0,0,1) | Knob slides |
| Flyout open | 200 ms (`--k-flyout`) | `--k-ease` | Rises 12 px and fades from 0 |
| Flyout close | 150 ms | `--k-ease-in` (.3,0,1,1) | Falls 8 px and fades |
| Window open | 250 ms (`--k-window`) | `--k-ease` | Scales from 0.96 and fades |
| Window close | 167 ms | `--k-ease-in` | Scales to 0.98 and fades |
| Dog-ear on select | 167 ms | `--k-ease` | The fold grows from 0 to 12 px, the one signature moment |
| Time-left ring | 400 ms when the value changes | `--k-ease` | The arc sweeps |
| Reduced motion or solid mode | 83 ms | linear | Opacity only |

## 10. Shell spec

### Taskbar

- 48 px tall, with the centre group centred.
- The centre group holds Start (the one-colour compass in Neel, 24 px; pressed, a soft Neel plate) and then the pinned apps (28 px tiles in 40 px buttons,
  4 px apart).
- The right side holds, in order:
  - the time-left ring with the hourglass and `1:20`
  - the language pill, `EN` or `हि` (a single 24 px pill)
  - Wi-Fi, volume and battery in one 16 px button
  - a two-line clock: `4:35 pm` over `Tue, 14 Jul 2026`. Drop the year below 1200 px
  - the bell, with a count badge
- The taskbar never shows a fake system tray or a search box.

### Start (launcher)

- 720 × 584 px, sitting 8 px above the taskbar and centred.
- The search field is at the top, with the dog-ear.
- Left pane (272 px, "Today"):
  - the computer-time arc (88 px)
  - continue reading
  - homework, as check rows taken from Notes
- Right pane:
  - "Apps" with a plain "All apps" link
  - a 4 × 3 grid of 40 px tiles
  - "Recent"
- The footer holds the user (avatar, name, class), lock and power.

### Quick settings

- 368 px wide, at the right, 8 px above the taskbar.
- The order inside:
  1. The computer-time card: the ring, then "1 h 20 min left today" and "Ends at 5:55 pm, set by your guardian".
  2. A 2 × 3 grid of tiles: Wi-Fi, Bluetooth, Language (pressing it switches between English and हिंदी), Night light, Dark theme and Study mode.
  3. Brightness and volume sliders, each labelled in words.
  4. Lock, Restart and Shut down as labelled buttons.
- Sliders always carry a word label ("Brightness" / "चमक", "Volume" / "आवाज़") and their value.
- A tile that is on is filled with Neel and gets the dog-ear. A tile that leads somewhere has a chevron split
  off by a 1 px neutral divider.
- Tile text never cuts off mid-word.
  - The main text may wrap to two lines (`-webkit-line-clamp: 2`). Only the small second line may end in "…".
  - The main text wraps only between words. It is never broken inside a word.
  - The Language tile's main text is the current language in its own script ("English" / "हिंदी"). Its small line is
    "Language" / "भाषा". There is no inline switch, because at 164 px it squeezed the label. The EN/हि pill on the
    taskbar is the quick switch.

### Today panel

- 384 px wide and full height.
- Title: "Today, Tuesday 14 July". Under it: the Hindu month and the school week.
- A week strip. Today is filled with Neel, a holiday is in sindoor ink, and an event gets a teal diamond.
- Agenda cards: tests and festivals. A festival card is tinted haldi.
- Notifications follow in the same panel. Every card is the same plain card, with no stripes. Tone comes from
  the app tile and the words.

### Windows

- Title bar: 40 px, with a 16 px tile, the title in Semibold 13 and a breadcrumb.
- Three round caption buttons on the right.
- A maximised window touches the taskbar with no gap.

### Lock screen

- The wallpaper, then the rings (at 25%), then the scrim.
- The clock: 128 px Light, with tabular figures, and the date in 20 px.
- The user, a PIN pill, and the time left.
- The other account (Guardian) at bottom left. The tray at bottom right: language, network, battery,
  accessibility and power.

### Time over

- A blurred, darkened wallpaper behind a 560 px card on the lock colour.
- On the card:
  - the full haldi ring
  - the title, "Computer time is over for today"
  - when the computer opens again
  - "Your work is saved", with a list of the work
  - two buttons: "Ask guardian for 15 minutes" and "Shut down"

### Setup

- A 760 × 520 card on the Sahyadri wallpaper.
- On the left: a Neel side panel with the logo, the welcome, the steps (numbered, because they are a sequence)
  and a ridge line. There are no progress dots, because the step count and the list already show progress.
- On the right: the step content, with large choice cards and the footer actions.

### Settings

- A 280 px nav on the left. In guardian mode, a "Guardian mode" banner replaces the profile header. It says how long
  until it locks, in words, with no unlabelled bar.
- The selected nav item is a filled `--k-primary-soft` container with the dog-ear. It never gets a side bar.

## 11. Copy

- **Be plain and specific.** Write "Ends at 5:55 pm, set by your guardian" and "Version 1.3 is ready.
  Installs tonight at 9:00 pm".
- **Name things the way a student or parent would**: Books, Ask, Computer time, Guardian.
- **Say what the data is.** Time on the computer is "used the computer" / "कंप्यूटर चलाया", never "studied".
- **Write errors that say what happened and what to do next.** The state sheets are the reference.
- **Loading is flat.** Skeletons are flat rounded bars in `--k-surface-3`, with a soft shimmer and no blur.
- **Hindi is written natively, not translated word for word.** Check the gender of every noun: चम्मच is
  masculine, ऊष्मा is feminine.
