// Family profiles: strings, avatars and API helpers shared by the picker, the Parent corner and the manager.
import { addStrings, t, esc, getLang, formatTime, formatDuration } from '/shared/khoj-os.js';
import { load, normalize } from '/shared/i18n/i18n.js';

export const API = '/api/profiles/v1';

// The strings are the catalogs in /i18n/ (docs/i18n.md): <lang>.json, falling back along the chain to en. The UI
// language is the device's (khoj.lang): any of the eight languages once the shell offers them, en or hi today.
export function uiLang() { return normalize(localStorage.getItem('khoj.lang')) || getLang(); }
export let catalog = null;
async function loadCatalog() {
  const fallback = localStorage.getItem('khoj.fallback') || undefined;
  let hi;
  try {
    [catalog, hi] = await Promise.all([load('/i18n/', uiLang(), { fallback }), load('/i18n/', 'hi')]);
  } catch (e) {
    console.warn('profiles: no catalog', e);
    return;
  }
  // The shell's t() reads its current language's table, en or hi. Both are filled, so its language button switches
  // at once; a third language (from the device setting) goes into the shell's current table.
  const dicts = { en: hi.dicts.en, hi: hi.dicts.hi };
  if (!['en', 'hi'].includes(catalog.locale)) {
    const merged = {};
    for (const l of [...catalog.chain].reverse()) Object.assign(merged, catalog.dicts[l] || {});
    dicts[getLang()] = merged;
  }
  addStrings(dicts);
}
/** Resolves once the strings are loaded. Entry modules await it before their first render. */
export const ready = loadCatalog();
/** One catalog's own strings (for a page shown in another language than the UI, like a resume). */
export async function stringsFor(lang) {
  const c = await load('/i18n/', lang);
  return (key) => c.t(key);
}


export const DAYS = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'];
export const APPS = ['khoj-books', 'khoj-tutor', 'khoj-coding', 'khoj-wiki', 'khoj-lifeskills'];

/** JSON request to the profiles API. Resolves { ok, status, data }; never throws. */
export async function call(path, { method = 'GET', body, timeout = 40000 } = {}) {
  const ctl = new AbortController();
  const timer = setTimeout(() => ctl.abort(), timeout);
  try {
    const res = await fetch(API + path, {
      method, signal: ctl.signal, cache: 'no-store',
      headers: body !== undefined ? { 'Content-Type': 'application/json' } : {},
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
    const data = res.status === 204 ? {} : await res.json().catch(() => ({}));
    return { ok: res.ok, status: res.status, data };
  } catch {
    return { ok: false, status: 0, data: { error: 'unavailable' } };
  } finally { clearTimeout(timer); }
}

export function displayName(p) {
  return p.name || (p.kind === 'parent' ? t('kp.parent') : t('kp.unnamed'));
}

export function avatar(name, label = '') {
  const a = /^[a-z]+$/.test(name || '') ? name : 'kite';
  const aria = label ? `role="img" aria-label="${esc(label)}"` : 'aria-hidden="true"';
  return `<span class="kp-av" data-av="${a}" ${aria}><svg aria-hidden="true" focusable="false"><use href="/p/avatars.svg#${a}"></use></svg></span>`;
}

export function picon(name, cls = '') {
  return `<svg class="k-icon ${cls}" aria-hidden="true" focusable="false"><use href="/p/avatars.svg#${name}"></use></svg>`;
}

export function hm(iso) { return formatTime(new Date(iso)); }
export { formatDuration };

/** A short status line for a profile on the picker. */
export function statusLine(p, byId) {
  if (p.kind === 'parent') return t('kp.parent.sub');
  if (p.active) return t('kp.using');
  if (!p.now_allowed) {
    switch (p.blocked_reason) {
      case 'daily_limit': return t('kp.over');
      case 'run_hours': return p.next_change ? t('kp.hours', { time: hm(p.next_change) }) : t('kp.hours.closed');
      case 'turn': return '';
      case 'device': return t('kp.device');
      default: return t('kp.hours.closed');
    }
  }
  if (p.time_left_minutes == null) return t('kp.nolimit');
  return t('kp.left', { t: formatDuration(p.time_left_minutes) });
}

/** Read text aloud. Uses khoj-tts (Piper voices on this computer, through /api/tts/), else the browser's own voices. */
let ttsStatus = null;
let audio = null;
async function tts() {
  if (ttsStatus) return ttsStatus;
  try {
    const r = await fetch('/api/tts/v1/status', { cache: 'no-store' });
    ttsStatus = r.ok ? await r.json() : { languages: [] };
  } catch { ttsStatus = { languages: [] }; }
  return ttsStatus;
}
function browserVoice(lang) {
  if (!('speechSynthesis' in window)) return null;
  const want = lang === 'hi' ? 'hi' : 'en';
  const voices = speechSynthesis.getVoices();
  return voices.find(x => x.lang?.toLowerCase().startsWith(want + '-in')) || voices.find(x => x.lang?.toLowerCase().startsWith(want)) || null;
}
export async function speak(text, lang = getLang()) {
  const st = await tts();
  if (st.languages?.includes(lang)) {
    try {
      const r = await fetch('/api/tts/v1/speak', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ text, lang, rate: 0.9 }) });
      if (r.ok) {
        audio?.pause();
        audio = new Audio(URL.createObjectURL(await r.blob()));
        audio.addEventListener('ended', () => URL.revokeObjectURL(audio.src), { once: true });
        await audio.play();
        return true;
      }
    } catch { /* fall back to the browser's voices */ }
  }
  const v = browserVoice(lang);
  if (!v) return false;
  speechSynthesis.cancel();
  const u = new SpeechSynthesisUtterance(text);
  u.voice = v; u.lang = v.lang; u.rate = 0.9;
  speechSynthesis.speak(u);
  return true;
}
/** Resolves true when the computer can read aloud in the language (khoj-tts, or a browser voice). */
export async function hasVoice(lang = getLang()) {
  const st = await tts();
  if (st.languages?.includes(lang)) return true;
  if (!('speechSynthesis' in window)) return false;
  if (browserVoice(lang)) return true;
  return new Promise(res => {
    const done = () => res(!!browserVoice(lang));
    speechSynthesis.addEventListener('voiceschanged', done, { once: true });
    setTimeout(done, 1500);
  });
}

/** A language toggle button (English <-> Hindi). */
export function wireLang(btn, setLang, onLang) {
  const paint = () => { btn.textContent = t('kp.lang'); btn.setAttribute('aria-label', t('kp.lang.label')); btn.lang = getLang() === 'en' ? 'hi' : 'en'; };
  btn.addEventListener('click', () => setLang(getLang() === 'en' ? 'hi' : 'en'));
  onLang(paint); paint();
}
