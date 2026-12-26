# Khoj OS design system (`/shared/`)

Every Khoj OS screen uses these files, so the whole OS looks and behaves as one system:

| File | What it is |
|---|---|
| `khoj-os.css` | Design tokens (colour, type, space, shape, motion), the base styles that remove browser tells, and the components |
| `khoj-os.js` | System bar, language, dialogs, toasts, lock screen, time warnings, and suppression of browser shortcuts and menus |
| `icons.svg` | The icon set (24×24 symbols, `currentColor`) |
| `apps.svg` | App tiles: folded-corner squircles, `app-<name>` (48 grid) and `app-<name>-s` (24 grid). Insert inline once per page, because the gradients are inside it |
| `khoj-logo.svg` | The Khoj logo, copied unchanged from the Khoj browser brand. Never redraw it. `apps.svg#app-khoj` and `icons.svg#khoj` (mono) carry the same drawing |
| `wallpapers/*.svg` | The Sahyadri wallpaper (dawn and night, with grain, under 14 KB each) and the lock screen rings (`lock-rings.svg`, `lock-rings-dark.svg`) |

The identity is **Abhrak** (spec: `design/IDENTITY.md`). Every colour, font, radius, shadow, material and motion
value is a token (`--k-*`) at the top of `khoj-os.css`. Use tokens, never raw values, in your own CSS.

Two rules from the owner apply to every screen: **no coloured side stripes** on cards, toasts, rows or menu items (show
state with a fill, an icon or words), and **the real Khoj logo only** (`khoj-logo.svg`).

## Tokens

| Group | Tokens | Light | Dark |
|---|---|---|---|
| Background | `--k-bg` | #EDF1F7 | #131826 |
| Surfaces | `--k-surface`, `--k-surface-2`, `--k-surface-3` | #FFFFFF, #E9EDF3, #DDE3EC | #1E2433, #262D3E, #303849 |
| Text | `--k-ink`, `--k-ink-2` (secondary, 7:1), `--k-ink-3` (icons only) | #141820, #465063, #6E7788 | #EEF1F6, #B5BDCB, #8A93A5 |
| Lines | `--k-line`, `--k-line-strong` (field borders, 3:1), `--k-hairline` (1 px inner edge of every surface), `--k-edge` (top highlight) | #D5DBE5, #858D9C | #343C4F, #7A8396 |
| Khoj Neel | `--k-primary`, `--k-on-primary`, `--k-primary-soft`, `--k-focus` | #1446A0, #FFFFFF, #E3EBFA | #8DB2FF, #0A1A3F, 16% Neel |
| Haldi | `--k-accent`, `--k-on-accent`: highlights, warnings. Never text on light | #E9A21F | #F5B841 |
| Sui teal | `--k-needle` (time left, running and "now" markers), `--k-needle-ink` (teal text) | #0D9488, #0B7A6F | #2DD4BF, #5EE3D0 |
| Status | `--k-danger`, `--k-ok`, `--k-mark` (search hits) | #C4314B, #0B7A4B, #FFE7A3 | #FF8A9B, #6FD3A0, #6B4E12 |
| Taskbar | `--k-bar-bg`, `--k-bar-solid`, `--k-bar-ink`, `--k-bar-hover`, `--k-bar-press` | 86% #ECF1F9 | 84% #121725 |
| Lock, time over | `--k-lock-bg`, `--k-lock-ink` | #0D1838, #FFFFFF | same |
| Materials | `--k-mica` (windows, opaque), `--k-sheet` / `--k-sheet-solid` (flyouts), `--k-blur`, `--k-noise` | | |
| Elevation | `--k-shadow-1` control, `-2` card, `-3` flyout and dialog, `-4` window; `--k-shadow` = `-3` | | |
| Type | `--k-t-xs` 14 caption, `--k-t-s` 15, `--k-t-m` 16 body, `--k-t-body-l` 17, `--k-t-l` 20, `--k-t-xl` 28, `--k-t-2xl` 32, `--k-t-3xl` = `--k-t-display` 40; `--k-w-regular` 400, `--k-w-bold` 600, `--k-w-light` 300 (lock clock only). Hindi (`lang="hi"`) bumps xs/s/m/body-l to 15/16/17/18 and line height to 1.7. Tracking `--k-ls-xs` +.01em, `-m` 0, `-l` -.006em, `-xl` -.014em, `-display` -.02em, `-huge` -.03em; Devanagari is never tracked | | |
| Shape | `--k-r-s` 4 controls, `--k-r-m` 6 buttons and fields, `--k-r-l` 8 cards, windows, dialogs, `--k-r-xl` 14 flyouts, `--k-r-pill`; `--k-target` 44 px (buttons, rows, fields), `--k-target-s` 40 px (chips, segments) | | |
| Motion | `--k-ease` (0,0,0,1) in, `--k-ease-in` (.3,0,1,1) out; `--k-fast` 100, `--k-med` 167, `--k-slow` 250, `--k-flyout` 200 (slide 12 px + fade), `--k-window` 250 ms | | |

Old names still work: `--k-shadow`, `--k-accent` (now Haldi), `--k-bar-*` (now the light taskbar sheet, so a
screen that wants a dark OS state uses `--k-lock-*`).

## Theme and solid mode

- **Theme:** light by default. `html[data-theme="dark"]` or, with no `data-theme`, `prefers-color-scheme: dark`
  picks the dark palette. `khoj-os.js` sets `data-theme` from `localStorage['khoj.theme']`; call `KhojOS.setTheme('dark' | 'light' | null)`.
- **Solid mode:** `html.k-solid` turns every sheet and the taskbar into an opaque fill, removes live blur and
  shortens motion to an 83 ms fade. `khoj-os.js` sets it on machines with 4 GB of memory or less, or when
  `localStorage['khoj.effects']` is `'solid'` (`'full'` forces blur on); call `KhojOS.setEffects('solid' | 'full' | null)`.
  Reduced transparency, forced colours and a missing `backdrop-filter` also get solid fills.
- Paint material with `--k-sheet-fill`, `--k-bar-fill` and `--k-blur-fill` (or the `.k-sheet` and `.k-mica`
  classes), never `--k-sheet` directly, so solid mode applies.

## Using it on a screen

```html
<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1, user-scalable=no">
<style>html{background:#EDF1F7}@media (prefers-color-scheme:dark){html:not([data-theme=light]){background:#131826}}</style>  <!-- no flash before the CSS loads -->
<link rel="stylesheet" href="/shared/khoj-os.css">
<script type="module" src="/shared/khoj-os.js"></script>
<script type="module" src="./my-screen.js"></script>
</head>
<body>
  <main class="k-screen"><div class="k-page">
    <h1 class="k-h1" data-i18n="my.title"></h1>
  </div></main>
</body>
</html>
```

- `khoj-os.js` puts the system bar at the top of `<body>`. To leave it out (for example on a full-screen first-boot
  step), add `data-khoj-no-bar` to `<html>`.
- When khoj-policyd says computer time is over, `khoj-os.js` covers the screen with the lock screen. The `/blocked/`
  screen should add `data-khoj-no-lock` to `<html>` and draw its own content (it can call `KhojOS.lock()` itself).
- khoj-web sends a strict Content-Security-Policy: **no inline scripts** and no remote resources. Inline `style`
  attributes and `<style>` are allowed.
- Navigating between screens is a normal link (`<a href="/guardian/">`). Same-origin page changes use a
  cross-document view transition, so there's no white flash. Inside the shell, links with `data-route` switch views.

## JavaScript API

```js
import { KhojOS, t, addStrings, dialog, confirm, toast } from '/shared/khoj-os.js';
// or window.KhojOS in a plain script
```

| Call | What it does |
|---|---|
| `await addCatalog('/<screen>/i18n/')` | Load your screen's catalog (`<code>.json`, docs/i18n.md); reloaded when the language changes. Messages are ICU (`{n, plural, ...}`). |
| `addStrings({ en: {...}, hi: {...} })` | Strings from code, for screens not yet moved to catalogs. |
| `setLang(code)`, `getLang()`, `LANGUAGES` | Any of the eight languages; the bar's language button lists them, each in its own script. |
| `t(key, vars)` | Translate, filling `{placeholders}`. |
| `getLang()`, `setLang('hi')`, `onLang(fn)` | The current language (`en` or `hi`). It is remembered on the computer (`localStorage['khoj.lang']`); until someone picks one, policyd's `language` is used. |
| `applyI18n(root)` | Fill `data-i18n="key"` (text) and `data-i18n-attr="placeholder:key,aria-label:key2"`. Runs on load and on every language change. |
| `dialog({ title, body, iconName, danger, fields, actions })` | A modal dialog. `fields: [{ id, label, type, hint, minlength }]`, `actions: [{ id, label, kind: 'primary'\|'danger' }]`. Resolves `{ action, values }`; `action` is `null` for Esc. |
| `confirm({ title, body, ok, cancel, danger, iconName })` | Yes/no. Resolves `true` or `false`. |
| `toast({ title, body, kind: 'info'\|'warn'\|'error', timeout, iconName })` | A notification at the top right. Returns a function that removes it. |
| System notices | Not called: the top-level page polls `GET /api/system/notifications` every 2 s and shows lab notices (UPS, USB copies, disk checks) as toasts, once per `id` and `created`, and posts `{ type: 'khoj:save' }` to itself and its frames on `saving-work`. Framed pages and the desktop session leave it out; `<html data-khoj-no-notices>` turns it off. An app server on its own port passes that GET through to khoj-web (see docs/contracts.md). |
| `lock({ title, body, iconName })`, `unlock()` | The full-screen lock screen. |
| `onState(fn)`, `getState()` | khoj-policyd's `/v1/state`, polled every 30 s (`null` when policyd is down). |
| `minutesLeft(state)` | Minutes of computer time left now, or `null` if there is no limit. |
| `api(path, { method, body, timeout })` | JSON `fetch` for the local APIs. Throws an error with `.status` and `.code`. |
| `icon(name, cls)` | `<svg>` markup for an icon from `icons.svg`. |
| `formatTime(d)`, `formatDate(d, opts)`, `formatDuration(min)` | Times and durations in the current language. |
| `go(path)` | Go to a screen (switches views when inside the shell). |
| `setTheme(t)`, `setEffects(fx)` | Theme (`'light'`, `'dark'`, `null` to follow the system) and effects (`'solid'`, `'full'`, `null` for automatic). Remembered on the computer. |
| `esc(s)` | HTML-escape. |

Time warnings (10, 5 and 1 minutes left) are shown as toasts on every screen that loads `khoj-os.js`.

## Components (CSS classes)

| Class | Use |
|---|---|
| `k-btn`, `k-btn--primary`, `k-btn--danger`, `k-btn--quiet`, `k-btn--icon` | Buttons (36 px or taller) |
| `k-seg` with `button[aria-checked]` or `button[aria-pressed]` | Segmented choice (language, class) |
| `k-chip` with `aria-pressed` | Filter chips |
| `k-field`, `k-field-label`, `k-input`, `k-field-hint`, `k-field-error`, `k-check`, `k-range` | Form fields |
| `k-progress` (`> span` with `--k-fill: 40%`), `k-progress is-indeterminate` | Progress bar |
| `k-card`, `k-page`, `k-screen`, `k-h1`, `k-h2`, `k-lede` | Page scaffolding |
| `k-sheet`, `k-mica`, `k-num` | Flyout material (blur, or solid), window material, tabular numerals |
| `k-menu`, `k-menu-item`, `k-pop` | Menus and panels |
| `k-icon` | Icons: `<svg class="k-icon"><use href="/shared/icons.svg#books"/></svg>` |
| `k-visually-hidden` | Text for screen readers only |

## Icons

`khoj home books ask wiki code settings wifi-0 wifi-1 wifi-2 wifi-3 wifi-off ethernet lock volume volume-low
volume-mute battery bolt power restart search back chevron-left chevron-right chevron-down close check clock alert info
language eye zoom-in zoom-out`

## What the base styles and `khoj-os.js` take away

No text selection on chrome (fields and `.k-selectable` stay selectable), no image dragging, no pinch or Ctrl zoom,
no overscroll bounce, styled scrollbars, OS-style focus rings, no browser context menu (fields get Cut, Copy, Select
all), and the shortcuts that expose the browser (Ctrl+P, S, U, L, O, F, R, J, H, D, F5, F12, Ctrl+Shift+I and so on)
do nothing. Links never open new windows.

## Help, desktop session and titles

- `openHelp()` opens `/safety/help/`; the power menu has a Help item and Alt+Shift+H works on every page.
- `session()` is `'desktop'` in an app window of the desktop shell (opened with `?khoj-session=desktop`, kept for the
  window), else `'kiosk'`. In the desktop session the system bar is left out and the theme follows the OS (or
  `?khoj-theme=light|dark`), not `localStorage['khoj.theme']`. `<html data-session="desktop">` is set for CSS.
- `setTitle(name)` sets the window title to the app's name ("Books"); the desktop's taskbar shows it.
- `setScreenReader(on)` switches the screen reader (Orca) through `/api/a11y/`. Ctrl+Alt+N (on) and Super+Alt+S (toggle)
  work on every page; the power menu has the same switch.
- Every page imports `/classroom/hook.js` (the classroom lock, pushed pages and quizzes; empty without classroom).

## Times and durations (`/shared/i18n/i18n.js`)

One formatter for every screen, so "1 घंटा", "2 घंटे" and "सुबह 6:00" read the same everywhere. The words come from the
screen's own catalog through its `t(key, vars)`; digits stay Latin.
- `clockText(t, h, m)` or `clockText(t, "21:00")`: "9:00 PM" / "रात 9:00", from the five `time.<part>` keys
  (`dayPart(h)` names the part: lateNight 0-3, morning 4-11, afternoon 12-15, evening 16-19, night 20-23).
- `durationText(t, minutes, prefix = "dur.")`: "45 minutes", "1 hour", "2 hours", "1 hour 20 minutes"; zero minutes are
  dropped. Keys `<prefix>m`, `<prefix>h` and `<prefix>hm` are plural messages (setup uses `rule.`).
- `countdownText(seconds)`: "4:05".
- `dateText(locale, date, { year })`: full month names, "25 December" / "25 दिसंबर".
