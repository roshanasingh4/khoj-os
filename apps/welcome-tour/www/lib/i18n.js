// The tour's words in all eight languages (docs/i18n.md): catalogs in ../i18n/<code>.json, loaded with the shared
// loader. English and Hindi are complete; the other six cover everything a child meets on day 1 and fall back
// (Marathi and Gujarati to Hindi, the rest to English) for the later lessons and the teacher pages.
//
// The chosen language is the computer's language (localStorage 'khoj.lang', the shared setting). The shared
// runtime still only switches between en and hi; for the other six the tour writes the setting itself, as
// docs/i18n.md asks the runtime to do, and keeps its own state.
//
// Narration: khoj-tts has English and Hindi voices today (lang/). A line is spoken in the child's language when a
// voice exists for it; Marathi (Devanagari) is read by the Hindi voice; otherwise the line is spoken in the next
// language of the fallback chain that has a voice, while the caption stays in the child's language.
import { load, catalog, LANGUAGES, CODES, chain, normalize } from '/shared/i18n/i18n.js';
import { getLang, setLang as setSharedLang } from '/shared/khoj-os.js';

const BASE = new URL('../i18n/', import.meta.url).href;
const LANG_KEY = 'khoj.lang';
export const VOICES = ['en', 'hi'];   // what khoj-tts speaks (GET /v1/status "languages")

let cat = null;
let code = 'en';
const listeners = new Set();

export { LANGUAGES };
export const lang = () => code;
export const langInfo = (c = code) => LANGUAGES.find(l => l.code === c) || LANGUAGES[0];
export const t = (key, vars) => (cat ? cat.t(key, vars) : key);
export const has = key => !!cat?.has(key);
export function onLang(fn) { listeners.add(fn); return () => listeners.delete(fn); }

function initial() {
  const want = new URLSearchParams(location.search).get('lang');
  if (CODES.includes(want)) return want;
  const saved = normalize(localStorage.getItem(LANG_KEY));
  if (CODES.includes(saved)) return saved;
  return getLang() || 'en';
}

async function use(c) {
  const next = await load(BASE, c, { fallback: localStorage.getItem('khoj.fallback') || undefined });
  code = c;
  cat = next;
  const info = langInfo(c);
  document.documentElement.lang = info.bcp47;
  document.documentElement.dataset.script = info.script;
}

export async function initI18n() { await use(initial()); return code; }

/** Switch the tour (and the computer's language setting) to `c`. */
export async function setLang(c) {
  if (!CODES.includes(c) || c === code) return;
  await use(c);
  if (c === 'en' || c === 'hi') setSharedLang(c);
  else localStorage.setItem(LANG_KEY, c);
  for (const fn of listeners) fn(code);
}

/** What to say for `key`, and with which voice: { text, voice } (voice null: nothing can speak it). */
export function spoken(key, vars) {
  if (!cat) return { text: key, voice: null };
  const info = langInfo();
  if (VOICES.includes(code)) return { text: cat.t(key, vars), voice: code };
  if (info.script === 'Deva' && VOICES.includes('hi')) return { text: cat.t(key, vars), voice: 'hi' };
  for (const l of chain(code).slice(1)) {
    if (!VOICES.includes(l)) continue;
    if (cat.dicts[l]?.[key] != null) return { text: singleT(cat.dicts, l, key, vars), voice: l };
  }
  return { text: cat.t(key, vars), voice: null };
}
// One locale's message, formatted by the shared formatter (a catalog over just that locale).
const single = new Map();
function singleT(dicts, l, key, vars) {
  if (!single.has(l)) single.set(l, catalog(l, { [l]: dicts[l] }, { fallback: l }));
  return single.get(l).t(key, vars);
}

/** Speak a literal string written in language `l` (used for each language's own name on the first screen). */
export function voiceFor(l) {
  const info = langInfo(l);
  if (VOICES.includes(l)) return l;
  if (info.script === 'Deva') return 'hi';
  return null;
}
