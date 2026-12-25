# Dashboard design

The parent dashboard is the one Khoj screen that parents use on their own phones. Most of them are on a low-to-middle
income Android phone, many are not confident with apps, and they read English, Hindi or both. So the bar is: calm,
obvious, fast on a cheap phone, and equal in both languages.

The style is minimal in the way the best developer dashboards are. The colour, type and icons come from the Khoj OS
identity (Abhrak, `design/desktop/2-abhrak/`), so the dashboard and the computer feel like one product.

## What we took from the research

Sources: Vercel's Geist design system (colours, typography, grid, materials and components) and its Web Interface
Guidelines, Linear's posts on redesigning its interface, and Stripe's dashboard and Stripe Apps patterns. These are for
inspiration only: the dashboard uses none of their names, marks or assets.

### A monochrome base and one accent

- Geist builds every screen from one grey scale with fixed jobs: 100 to 300 for backgrounds at rest, hover and press,
  400 to 600 for borders, 900 for secondary text and 1000 for primary text. Colour appears only where it means something.
- Linear's refresh went further: a neutral base set by three values (base, accent, contrast), a dimmed sidebar, fewer
  and lower-contrast separators, no coloured icon plates.
- **Here:** a cool grey scale (tinted towards Abhrak's mica, not pure grey) and **one accent, Khoj Neel** (`#1446A0`
  light, `#8DB2FF` dark, the same hue made lighter). Neel is used for the primary button, selection, focus, the allowed
  hours and time bars. Nothing else is blue.
- Status colours are not accents: Sui teal (`#0D9488`) marks "can be used now" and the "now" line, red marks over the
  limit and danger, Haldi amber marks unsaved changes. Each always comes with words, never colour alone.

### Generous whitespace, on an 8px grid

- Geist spaces in 4px steps and lays pages out on an 8px rhythm: 8, 12, 16, 24, 32, 40, 64.
- **Here:** every gap and padding is a multiple of 4, almost all of 8. Pages have a 40px head, 24px between cards, 24px
  inside cards on desktop and 16px on phones. Content is capped (1120px page, 760px for the rules form) so lines stay
  readable at 1366px.

### Hairlines, not shadows

- Geist separates surfaces with a 1px border (in its newer materials, a border drawn as a shadow) and keeps real shadows
  for things that float: menus, popovers, modals. Linear made borders rounder and quieter.
- **Here:** cards, rows, the header and footer are separated by 1px hairlines (`#E4E7EC` light, `#222834` dark). The
  only drop shadow is on the sticky save bar, because it floats over the page. The canvas behind cards is one step off white
  (`#F7F8FA`), the way Geist uses background-200 sparingly for separation.

### A tight type scale

- Geist has a small named scale: headings 32, 24, 20, 16, 14 at weight 600 with tight tracking; labels and copy at 13
  to 16 with fixed line heights; numbers in tabular figures.
- Abhrak uses Noto Sans with Noto Sans Devanagari (designed as a pair, shipped on Khoj OS), Regular 400 and Semibold
  600 only. Hindi body is 15px, nothing under 13, with line height 1.55 to 1.7 so matras clear the line above.
- **Here:** Noto Sans and Noto Sans Devanagari, then the phone's own sans. Two weights. Desktop: page title 26/32, card
  title 16/24, body 14/20, captions 13/20. Phones: body 15/22 and inputs 16 (so iOS does not zoom). Hindi is one step
  larger with taller lines everywhere, and loses the negative tracking. Device names, times and site lists are in Noto
  Sans Mono, like Geist Mono for identifiers. Numbers use tabular figures.
- We do not send web fonts. A cheap phone on mobile data should not download 2.7 MB of fonts to read a few lines; the
  OS fonts are on Khoj OS and CI, and Android's own fonts are close.

### Calm empty states

- Geist: an icon, a title, one sentence that adds information, and one action. Stripe: the title says what is missing,
  the line says when it will appear, and a filtered list offers to clear the filter instead of creating something. A
  section-level empty state is a dashed box.
- **Here:** "No computers linked yet", one line saying it takes a minute from the computer's own screen, and the three
  steps, in a dashed box with a quiet monitor icon. Errors use the same shape with one way back. No illustrations, no
  exclamation marks.

### Keyboard and focus

- From the Web Interface Guidelines: every flow works by keyboard; use `:focus-visible`; sticky bars must never cover
  the focused element; navigation uses real links; destructive actions are confirmed; labels on every control; Enter
  submits; never disable typing or paste; inline errors; the right `autocomplete`, `inputmode` and spellcheck; touch
  targets at least 44px on phones; `touch-action: manipulation`; respect reduced motion; animate only colour, opacity
  and transform; never `transition: all`.
- **Here:** a skip link; a 2px Neel focus ring with a 2px gap on links and buttons, and a soft ring on fields; native
  radios and checkboxes under the segmented controls, chips and switches, so arrows, Space and screen readers work;
  `scroll-padding-bottom` keeps the save bar off the focused field; the unlink button needs a confirming checkbox;
  every tap target on phones is at least 44px (CI checks this). Everything works without JavaScript.

### Light and dark

- The guidelines: set `color-scheme`, set `theme-color` to the page background, and give hover, press and focus more
  contrast in dark, not less.
- Abhrak's dark theme keeps the accent's hue and only raises its lightness, and puts dark ink on it.
- **Here:** the dashboard follows the device by default. A three-way switch in the footer (same as this device, light,
  dark) stores a cookie, so the server draws the right theme from the first byte, with no flash and no script. Dark is
  a blue-black (`#0E1118`, close to Abhrak's night), not pure black.

### Settings pages

- Stripe: one form with one explicit Save and its status next to it ("Saving", "Saved", or the error). Vercel: settings
  as a column of cards, each a title, a line of description, the controls, and a footer strip; a section index on the
  left; the destructive card last, in red.
- **Here:** the rules are one calm page: hours per weekday, daily limit, websites, apps (with the install lock), exam
  mode, then usage and unlinking. One form, one sticky save bar that says when there are unsaved changes, a section
  index on wide screens, and the unlink card last with a red hairline.

### Lists and status

- Geist's status dot pulses only while something is in progress, and its label is the bare state ("Ready"). Badges are
  short, not clickable, and colour carries meaning.
- **Here:** each computer is one row: name and family, a dot and its state in words ("Can be used until 20:30"), time
  used today with a thin bar against the limit, and the last check-in. The whole row is the link.

### Words

- Geist and Stripe: say what happened ("Saved"), never "successfully"; errors say what to do next; numerals for counts;
  sentence case.
- **Here:** short sentences a parent can act on, the same meaning in English and Hindi (माता-पिता, never अभिभावक; a legal guardian is कानूनी संरक्षक), no
  em dashes. A label never repeats its heading: the exam section is "Exam mode", its switch is "Turn on exam mode".
  The footer says exactly what the dashboard keeps: each computer's total time per day, and nothing about websites,
  the screen, messages or questions.

## Tokens

All in `internal/web/static/style.css`, light first, then dark twice (for the device setting and for the choice).

| Token | Light | Dark | Use |
|---|---|---|---|
| `--bg` | `#FFFFFF` | `#0E1118` | Header, page head, footer |
| `--bg-2` | `#F7F8FA` | `#0A0C12` | Canvas behind cards, card footers |
| `--surface` | `#FFFFFF` | `#11151D` | Cards, fields |
| `--fill`, `--fill-2` | `#F1F3F6`, `#E7EBF1` | `#191E28`, `#232A36` | Hover, tracks, segmented trays |
| `--ink`, `--ink-2`, `--ink-3` | `#141820`, `#4E5768`, `#6E7788` | `#EEF1F6`, `#B1B9C7`, `#8A93A5` | Text, secondary, captions |
| `--line`, `--line-2` | `#E4E7EC`, `#C9CFD9` | `#222834`, `#3A4252` | Hairlines, field borders |
| `--accent` | `#1446A0` | `#8DB2FF` (ink `#0A1A3F` on it) | The one accent |
| `--needle` | `#0D9488` | `#2DD4BF` | "Now" and "can be used" |
| `--danger` | `#C4314B` | `#FF8A9B` | Over the limit, unlinking |
| `--warn` | `#E9A21F` | `#F5B841` | Unsaved changes |

Radii: 6px controls, 8px cards (Abhrak windows), pills for chips and switches. Controls are 40px tall on desktop and 44
to 48px on phones. Icons are the Khoj OS set: 24px grid, 1.6px round strokes in `currentColor`, drawn at 16px.

## Checking it

Screenshots come only from CI (`.github/workflows/dashboard.yml`, artifact `dashboard-screenshots`): every page in
English and Hindi, at 390 and 1366 pixels, light and dark. The run fails on console or CSP errors, sideways scrolling
on phones, tap targets under 44px, and a theme switch that does not work.
