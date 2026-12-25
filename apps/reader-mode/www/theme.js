// OS-wide high contrast and large text (docs/contracts.md, "Reading layer"). The choice is kept in three places:
//   - Khoj's own pages (khoj-web): <html data-k-contrast> and <html data-k-text="large">, which switch the tokens in
//     /reader-mode/theme/tokens.css. This module sets them on load from localStorage['khoj.a11y'].
//   - Every other page: the "Khoj OS contrast and text size" browser extension (force-installed by Chromium policy).
//     It keeps the same choice in its own storage and adds its style sheet to every page.
//   - The system: khoj-web's /api/system/a11y, which the desktop's quick settings also set (when khoj-web has it).
// setTheme() updates all three, so one quick settings toggle changes the whole OS at once.
// (localStorage['khoj.theme'] is the design system's light or dark choice, a separate setting.)
//
//   import { getTheme, setTheme, onTheme } from '/reader-mode/theme.js';
//   setTheme({ contrast: true });  // { contrast: bool, large: bool }

const KEY = 'khoj.a11y';
const SYSTEM = '/api/system/a11y';
const DEFAULT = { contrast: false, large: false };
const listeners = new Set();
let extId = null, extTried = false;

function read() {
  try { return { ...DEFAULT, ...JSON.parse(localStorage.getItem(KEY) || '{}') }; } catch { return { ...DEFAULT }; }
}

let theme = read();

export function getTheme() { return { ...theme }; }

export function onTheme(fn) { listeners.add(fn); return () => listeners.delete(fn); }

/** Set the theme attributes and the token sheet on a document. */
export function applyTheme(doc = document, th = theme) {
  const html = doc.documentElement;
  html.toggleAttribute('data-k-contrast', !!th.contrast);
  if (th.large) html.setAttribute('data-k-text', 'large'); else html.removeAttribute('data-k-text');
  const href = new URL('./theme/tokens.css', import.meta.url).pathname;
  if (!doc.querySelector(`link[data-k-theme]`)) {
    const l = doc.createElement('link');
    l.rel = 'stylesheet'; l.href = href; l.dataset.kTheme = '';
    doc.head.append(l);
  }
  const meta = doc.querySelector('meta[name="color-scheme"]') || doc.head.appendChild(Object.assign(doc.createElement('meta'), { name: 'color-scheme' }));
  meta.content = th.contrast ? 'dark' : 'light';
}

async function extensionId() {
  if (extTried) return extId;
  extTried = true;
  try {
    const r = await fetch(new URL('./ext/id.json', import.meta.url), { cache: 'no-store' });
    if (r.ok) extId = (await r.json()).id || null;
  } catch { /* not installed */ }
  return extId;
}

function sendToExtension(msg) {
  return extensionId().then(id => new Promise(resolve => {
    const rt = globalThis.chrome?.runtime;
    if (!id || !rt?.sendMessage) { resolve(null); return; }
    try {
      rt.sendMessage(id, msg, reply => { void rt.lastError; resolve(reply || null); });
    } catch { resolve(null); }
  }));
}

/** Change the theme everywhere. Resolves with the new theme. */
export async function setTheme(patch) {
  theme = { ...theme, ...patch };
  try { localStorage.setItem(KEY, JSON.stringify(theme)); } catch { /* private mode */ }
  applyTheme();
  listeners.forEach(fn => fn(getTheme()));
  await Promise.all([
    sendToExtension({ type: 'khoj-theme:set', theme }),
    fetch(SYSTEM, { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(theme) }).catch(() => null),
  ]);
  return getTheme();
}

async function systemTheme() {
  try {
    const r = await fetch(SYSTEM, { cache: 'no-store' });
    return r.ok ? await r.json() : null;
  } catch { return null; }
}

/** Follow the system's setting, else the extension's (either may have been changed elsewhere). */
export async function syncTheme() {
  const r = (await systemTheme()) || (await sendToExtension({ type: 'khoj-theme:get' }));
  if (r && typeof r.contrast === 'boolean' && (r.contrast !== theme.contrast || r.large !== theme.large)) {
    theme = { ...DEFAULT, ...r };
    try { localStorage.setItem(KEY, JSON.stringify(theme)); } catch { /* private mode */ }
    applyTheme();
    listeners.forEach(fn => fn(getTheme()));
  }
  return getTheme();
}

addEventListener('storage', e => {
  if (e.key !== KEY) return;
  theme = read();
  applyTheme();
  listeners.forEach(fn => fn(getTheme()));
});

applyTheme();
syncTheme();
