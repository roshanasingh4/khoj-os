// Strings for the reading layer: the catalogs in ../i18n/<locale>.json (docs/i18n.md), through the shared loader, so
// every translated language shows (missing strings fall back along the language's chain, e.g. ta -> en, mr -> hi -> en).
// The language is the shared design system's (khoj-os.js) when the page loads it, else localStorage['khoj.lang'], else
// the page's <html lang>.
import { load, normalize } from '/shared/i18n/i18n.js';

const BASE = new URL('../i18n/', import.meta.url).href;
const listeners = new Set();
let forced = null;

export function getLang() {
  if (forced) return forced;
  const k = normalize(globalThis.KhojOS?.getLang?.());
  if (k) return k;
  try { const l = normalize(localStorage.getItem('khoj.lang')); if (l) return l; } catch { /* no storage */ }
  return normalize(document.documentElement.lang) || 'en';
}

const fallback = () => { try { return localStorage.getItem('khoj.fallback') || undefined; } catch { return undefined; } };
let cat = await load(BASE, getLang(), { fallback: fallback() });

// Load the catalogs for the language now in use (if they changed), then tell the listeners.
async function reload() {
  const l = getLang();
  if (cat.locale !== l) {
    try { cat = await load(BASE, l, { fallback: fallback() }); } catch { /* keep the strings we have */ }
  }
  listeners.forEach(fn => fn(l));
}

/** Force the UI language (tests, pages without khoj-os.js). */
export function setLang(l) { forced = normalize(l); return reload(); }

export function onLang(fn) {
  listeners.add(fn);
  return () => listeners.delete(fn);
}
globalThis.KhojOS?.onLang?.(() => reload());

export function t(key, vars = {}) {
  return cat.t(key, vars);
}

export function esc(s) {
  return String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
}

const ICONS = new URL('../icons.svg', import.meta.url).pathname;
export function icon(name) {
  return `<svg class="rm-icon" aria-hidden="true" focusable="false"><use href="${ICONS}#${name}"></use></svg>`;
}
