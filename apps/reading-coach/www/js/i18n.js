// Strings for the coach's screens, from i18n/<locale>.json through the shared loader (docs/i18n.md).
import { load, apply, LANGUAGES, CODES, normalize } from '/shared/i18n/i18n.js';

export { LANGUAGES, CODES };

let cat = null;

/** The screen language: ?lang=, else the OS setting (any of the eight languages), else English. */
export function uiLang() {
  const q = new URLSearchParams(location.search).get('lang');
  for (const c of [q, localStorage.getItem('khoj.lang'), document.documentElement.lang]) {
    const n = c && normalize(c);
    if (n && CODES.includes(n)) return n;
  }
  return 'en';
}

export async function loadStrings(lang) {
  const fallback = localStorage.getItem('khoj.fallback') || undefined;
  cat = await load(new URL('../i18n/', import.meta.url).href, lang, { fallback });
  document.documentElement.lang = lang;
  apply(cat);
  return cat;
}

export const t = (key, vars) => (cat ? cat.t(key, vars) : key);
export const applyAll = root => cat && apply(cat, root);

/** A language's name in its own script. */
export const langName = code => LANGUAGES.find(l => l.code === code)?.name || code;
export const bcp47 = code => LANGUAGES.find(l => l.code === code)?.bcp47 || code;
