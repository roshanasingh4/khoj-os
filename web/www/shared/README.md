# Khoj OS design system (`/shared/`)

Every Khoj OS screen uses these files, so the whole OS looks and behaves as one system:

| File | What it is |
|---|---|
| `khoj-os.css` | Design tokens (colour, type, space, shape, motion), the base styles that remove browser tells, and the components |
| `khoj-os.js` | System bar, language, dialogs, toasts, lock screen, time warnings, and suppression of browser shortcuts and menus |
| `icons.svg` | The icon set (24×24 symbols, `currentColor`) |

The visual identity is not final. Every colour, font, radius and motion value is a token (`--k-*`) at the top of
`khoj-os.css`, so a new identity is a new token block. Use tokens, never raw values, in your own CSS.

## Using it on a screen

```html
<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1, user-scalable=no">
<style>html{background:#F3F5F4}</style>            <!-- no white flash before the CSS loads -->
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
| `addStrings({ en: {...}, hi: {...} })` | Add your screen's strings. Every label needs a Hindi string. |
| `t(key, vars)` | Translate, filling `{placeholders}`. |
| `getLang()`, `setLang('hi')`, `onLang(fn)` | The current language (`en` or `hi`). It is remembered on the computer (`localStorage['khoj.lang']`); until someone picks one, policyd's `language` is used. |
| `applyI18n(root)` | Fill `data-i18n="key"` (text) and `data-i18n-attr="placeholder:key,aria-label:key2"`. Runs on load and on every language change. |
| `dialog({ title, body, iconName, danger, fields, actions })` | A modal dialog. `fields: [{ id, label, type, hint, minlength }]`, `actions: [{ id, label, kind: 'primary'\|'danger' }]`. Resolves `{ action, values }`; `action` is `null` for Esc. |
| `confirm({ title, body, ok, cancel, danger, iconName })` | Yes/no. Resolves `true` or `false`. |
| `toast({ title, body, kind: 'info'\|'warn'\|'error', timeout, iconName })` | A notification at the top right. Returns a function that removes it. |
| `lock({ title, body, iconName })`, `unlock()` | The full-screen lock screen. |
| `onState(fn)`, `getState()` | khoj-policyd's `/v1/state`, polled every 30 s (`null` when policyd is down). |
| `minutesLeft(state)` | Minutes of computer time left now, or `null` if there is no limit. |
| `api(path, { method, body, timeout })` | JSON `fetch` for the local APIs. Throws an error with `.status` and `.code`. |
| `icon(name, cls)` | `<svg>` markup for an icon from `icons.svg`. |
| `formatTime(d)`, `formatDate(d, opts)`, `formatDuration(min)` | Times and durations in the current language. |
| `go(path)` | Go to a screen (switches views when inside the shell). |
| `esc(s)` | HTML-escape. |

Time warnings (10, 5 and 1 minutes left) are shown as toasts on every screen that loads `khoj-os.js`.

## Components (CSS classes)

| Class | Use |
|---|---|
| `k-btn`, `k-btn--primary`, `k-btn--danger`, `k-btn--quiet`, `k-btn--icon` | Buttons (44 px or taller) |
| `k-seg` with `button[aria-checked]` or `button[aria-pressed]` | Segmented choice (language, class) |
| `k-chip` with `aria-pressed` | Filter chips |
| `k-field`, `k-field-label`, `k-input`, `k-field-hint`, `k-field-error`, `k-check`, `k-range` | Form fields |
| `k-progress` (`> span` with `--k-fill: 40%`), `k-progress is-indeterminate` | Progress bar |
| `k-card`, `k-page`, `k-screen`, `k-h1`, `k-h2`, `k-lede` | Page scaffolding |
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
