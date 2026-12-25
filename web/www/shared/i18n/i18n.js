// Khoj OS shared i18n loader. Format and rules: docs/i18n.md.
//
//   import { load } from '/shared/i18n/i18n.js';
//   const cat = await load('./i18n/', 'mr');          // fetches ./i18n/mr.json, ./i18n/hi.json, ./i18n/en.json
//   cat.t('items.count', { count: 3 });                // ICU MessageFormat subset
//
// No dependencies; works in the browser and in Node 20+ (the CI checker imports it). Keep it small.

/** The eight languages, each named in its own script. Order is the order every picker shows. */
export const LANGUAGES = Object.freeze([
  { code: 'en', name: 'English', english: 'English', script: 'Latn', bcp47: 'en-IN', posix: 'en_IN.UTF-8', font: 'Noto Sans' },
  { code: 'hi', name: 'हिन्दी', english: 'Hindi', script: 'Deva', bcp47: 'hi-IN', posix: 'hi_IN.UTF-8', font: 'Noto Sans Devanagari' },
  { code: 'mr', name: 'मराठी', english: 'Marathi', script: 'Deva', bcp47: 'mr-IN', posix: 'mr_IN.UTF-8', font: 'Noto Sans Devanagari' },
  { code: 'bn', name: 'বাংলা', english: 'Bengali', script: 'Beng', bcp47: 'bn-IN', posix: 'bn_IN.UTF-8', font: 'Noto Sans Bengali' },
  { code: 'ta', name: 'தமிழ்', english: 'Tamil', script: 'Taml', bcp47: 'ta-IN', posix: 'ta_IN.UTF-8', font: 'Noto Sans Tamil' },
  { code: 'te', name: 'తెలుగు', english: 'Telugu', script: 'Telu', bcp47: 'te-IN', posix: 'te_IN.UTF-8', font: 'Noto Sans Telugu' },
  { code: 'gu', name: 'ગુજરાતી', english: 'Gujarati', script: 'Gujr', bcp47: 'gu-IN', posix: 'gu_IN.UTF-8', font: 'Noto Sans Gujarati' },
  { code: 'kn', name: 'ಕನ್ನಡ', english: 'Kannada', script: 'Knda', bcp47: 'kn-IN', posix: 'kn_IN.UTF-8', font: 'Noto Sans Kannada' },
]);
export const CODES = Object.freeze(LANGUAGES.map(l => l.code));
/** Catalogs every component must have complete (CI fails otherwise). */
export const REQUIRED = Object.freeze(['en', 'hi']);

/** Default middle step of the fallback chain: locale -> this -> en. Hindi-belt languages fall back to Hindi. */
export const DEFAULT_FALLBACK = Object.freeze({ mr: 'hi', gu: 'hi', bn: 'en', ta: 'en', te: 'en', kn: 'en', hi: 'en', en: 'en' });

/** 'mr_IN.UTF-8', 'mr-IN', 'MR' -> 'mr'. Unknown -> null. */
export function normalize(tag) {
  if (!tag) return null;
  const c = String(tag).trim().toLowerCase().split(/[-_.@]/)[0];
  return CODES.includes(c) ? c : null;
}

/**
 * The chain of catalogs to try, most wanted first, always ending in 'en'.
 * fallback: 'hi' | 'en' (the same middle step for every language) or a map { mr: 'hi', ... } overriding DEFAULT_FALLBACK.
 */
export function chain(locale, fallback) {
  const l = normalize(locale) || 'en';
  let mid = DEFAULT_FALLBACK[l];
  if (typeof fallback === 'string' && normalize(fallback)) mid = normalize(fallback);
  else if (fallback && typeof fallback === 'object' && normalize(fallback[l])) mid = normalize(fallback[l]);
  return [...new Set([l, mid, 'en'])];
}

/* ---------- ICU MessageFormat subset ----------
 * text with {name}, {n, number}, {n, number, integer|percent}, {d, date, short|medium|long}, {d, time, short},
 * {n, plural, [offset:1] =0 {..} one {..} other {..}} with # for the number, {n, selectordinal, ...},
 * {g, select, female {..} male {..} other {..}}. Apostrophe quoting as ICU: '' is a ', and '{...}' is literal. */

const cache = new Map();

/** Parse a message into parts. Throws SyntaxError with a position on bad syntax. */
export function parse(msg) {
  let hit = cache.get(msg);
  if (hit) return hit;
  let i = 0;
  const err = m => { throw new SyntaxError(`${m} at ${i} in ${JSON.stringify(msg)}`); };
  const ws = () => { while (i < msg.length && /\s/.test(msg[i])) i++; };
  const ident = () => { ws(); const s = i; while (i < msg.length && /[\p{L}\p{N}_.-]/u.test(msg[i])) i++; if (s === i) err('expected a name'); return msg.slice(s, i); };
  function parts(inPlural, depth) {
    const out = [];
    let text = '';
    const flush = () => { if (text) out.push(text); text = ''; };
    while (i < msg.length) {
      const c = msg[i];
      if (c === "'") {
        if (msg[i + 1] === "'") { text += "'"; i += 2; continue; }
        const n = msg[i + 1];
        if (n === '{' || n === '}' || (inPlural && n === '#')) {
          i++;
          while (i < msg.length) {
            if (msg[i] === "'") { if (msg[i + 1] === "'") { text += "'"; i += 2; continue; } i++; break; }
            text += msg[i++];
          }
          continue;
        }
        text += c; i++; continue;
      }
      if (c === '}') { if (depth === 0) err('unmatched }'); break; }
      if (c === '#' && inPlural) { flush(); out.push({ type: '#' }); i++; continue; }
      if (c === '{') { flush(); i++; out.push(arg(depth, inPlural)); continue; }
      text += c; i++;
    }
    flush();
    return out;
  }
  function arg(depth, inPlural) {
    const name = ident(); ws();
    if (msg[i] === '}') { i++; return { type: 'arg', name }; }
    if (msg[i] !== ',') err('expected , or }');
    i++;
    const kind = ident(); ws();
    if (kind === 'number' || kind === 'date' || kind === 'time') {
      let style = null;
      if (msg[i] === ',') { i++; style = ident(); ws(); }
      if (msg[i] !== '}') err('expected }');
      i++;
      return { type: kind, name, style };
    }
    if (kind !== 'plural' && kind !== 'select' && kind !== 'selectordinal') err(`unknown argument type ${kind}`);
    if (msg[i] !== ',') err('expected ,');
    i++;
    const node = { type: kind, name, offset: 0, options: {} };
    for (;;) {
      ws();
      if (msg[i] === '}') { i++; break; }
      if (i >= msg.length) err('unclosed {');
      let key;
      if (kind !== 'select' && msg.startsWith('offset:', i)) { i += 7; ws(); const s = i; while (/\d/.test(msg[i] || '')) i++; node.offset = +msg.slice(s, i); continue; }
      if (msg[i] === '=') { i++; const s = i; while (/\d/.test(msg[i] || '')) i++; key = '=' + msg.slice(s, i); }
      else key = ident();
      ws();
      if (msg[i] !== '{') err(`expected { after ${key}`);
      i++;
      node.options[key] = parts(kind !== 'select' || inPlural, depth + 1);
      if (msg[i] !== '}') err('unclosed option');
      i++;
    }
    if (!node.options.other) err(`${kind} needs an "other" option`);
    return node;
  }
  const ast = parts(false, 0);
  if (i < msg.length) err('unmatched }');
  if (cache.size > 2000) cache.clear();
  cache.set(msg, ast);
  return ast;
}

/** Argument names a message uses, with their kinds: Map name -> Set('arg'|'number'|'plural'|...). The CI checker compares these. */
export function placeholders(msg) {
  const found = new Map();
  const walk = list => {
    for (const p of list) {
      if (typeof p === 'string' || p.type === '#') continue;
      if (!found.has(p.name)) found.set(p.name, new Set());
      found.get(p.name).add(p.type === 'selectordinal' ? 'plural' : p.type);
      if (p.options) Object.values(p.options).forEach(walk);
    }
  };
  walk(parse(msg));
  return found;
}

const intl = new Map();
function cached(kind, tag, opts) {
  const k = kind + tag + JSON.stringify(opts);
  if (!intl.has(k)) intl.set(k, new Intl[kind](tag, opts));
  return intl.get(k);
}
/** Latin digits by default on every screen (setting: numbering 'native' uses the script's own digits where CLDR does). */
let numbering = 'latn';
export function setNumbering(n) { numbering = n === 'native' ? null : 'latn'; }
function tagFor(locale) {
  const l = LANGUAGES.find(x => x.code === normalize(locale)) || LANGUAGES[0];
  return numbering ? `${l.bcp47}-u-nu-${numbering}` : l.bcp47;
}

const NUM = { integer: { maximumFractionDigits: 0 }, percent: { style: 'percent' } };
const DATE = { short: { dateStyle: 'short' }, medium: { dateStyle: 'medium' }, long: { dateStyle: 'long' }, full: { dateStyle: 'full' } };
const TIME = { short: { timeStyle: 'short' }, medium: { timeStyle: 'medium' } };

/** Format one message for a locale. Missing values become ''. Bad syntax returns the message unchanged. */
export function format(msg, vars = {}, locale = 'en') {
  let ast;
  try { ast = parse(msg); } catch { return msg; }
  const tag = tagFor(locale);
  const out = (list, num) => list.map(p => {
    if (typeof p === 'string') return p;
    if (p.type === '#') return num == null ? '' : cached('NumberFormat', tag, {}).format(num);
    const v = vars[p.name];
    switch (p.type) {
      case 'arg': return v == null ? '' : (typeof v === 'number' ? cached('NumberFormat', tag, {}).format(v) : String(v));
      case 'number': return v == null || isNaN(+v) ? '' : cached('NumberFormat', tag, NUM[p.style] || {}).format(+v);
      case 'date': return v == null ? '' : cached('DateTimeFormat', tag, DATE[p.style] || DATE.medium).format(new Date(v));
      case 'time': return v == null ? '' : cached('DateTimeFormat', tag, TIME[p.style] || TIME.short).format(new Date(v));
      case 'select': return out(p.options[String(v)] || p.options.other, num);
      default: { // plural, selectordinal
        const n = +v || 0;
        const exact = p.options['=' + n];
        if (exact) return out(exact, n - p.offset);
        const cat = cached('PluralRules', tag, { type: p.type === 'plural' ? 'cardinal' : 'ordinal' }).select(n - p.offset);
        return out(p.options[cat] || p.options.other, n - p.offset);
      }
    }
  }).join('');
  return out(ast, null);
}

/* ---------- Times and durations: one formatter for every screen (docs/i18n.md) ---------- */
// The words come from the screen's own catalog through `t(key, vars)`, so each language orders them its own way;
// digits stay Latin (setNumbering). Hindi: "सुबह 6:00", "1 घंटा", "2 घंटे", "1 घंटा 20 मिनट", "25 दिसंबर".

/** The part of the day for an hour, as in the `time.<part>` keys: lateNight 0-3, morning 4-11, afternoon 12-15,
 *  evening 16-19, night 20-23. */
export function dayPart(h) {
  return h < 4 ? 'lateNight' : h < 12 ? 'morning' : h < 16 ? 'afternoon' : h < 20 ? 'evening' : 'night';
}

/** A time of day, "6:00 AM" / "सुबह 6:00", from an hour and minute or "HH:MM". Needs the five `time.<part>` keys. */
export function clockText(t, h, m = 0) {
  if (typeof h === 'string') [h, m] = h.split(':').map(Number);
  const h12 = ((h + 11) % 12) + 1;
  return t('time.' + dayPart(h), { t: `${h12}:${String(m).padStart(2, '0')}` });
}

/** A duration in whole minutes: "45 minutes", "1 hour", "2 hours", "1 hour 20 minutes" ("1 घंटा", "2 घंटे").
 *  Zero minutes are dropped. Keys `<prefix>h`, `<prefix>m` and `<prefix>hm` are plural messages on {h} and {m}. */
export function durationText(t, minutes, prefix = 'dur.') {
  const n = Math.max(0, Math.round(minutes));
  const h = Math.floor(n / 60), m = n % 60;
  if (h === 0) return t(prefix + 'm', { m });
  if (m === 0) return t(prefix + 'h', { h });
  return t(prefix + 'hm', { h, m });
}

/** A countdown, "4:05" (minutes and seconds). */
export function countdownText(seconds) {
  const s = Math.max(0, Math.ceil(seconds));
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
}

/** A date with the full month name: "25 December" / "25 दिसंबर", with `year` "25 December 2026". */
export function dateText(locale, date, { year = false } = {}) {
  const opts = { day: 'numeric', month: 'long' };
  if (year) opts.year = 'numeric';
  return cached('DateTimeFormat', tagFor(locale), opts).format(new Date(date));
}

/* ---------- Catalogs ---------- */

/** Strip metadata keys ("@..."); keep string values only. */
export function messages(json) {
  const m = {};
  for (const [k, v] of Object.entries(json || {})) if (k[0] !== '@' && typeof v === 'string') m[k] = v;
  return m;
}

/**
 * A catalog over several locales' messages. dicts: { mr: {...}, hi: {...}, en: {...} }.
 * t(key) looks the key up along the chain, and returns the key itself if no locale has it.
 */
export function catalog(locale, dicts, { fallback } = {}) {
  const order = chain(locale, fallback);
  const lookup = key => { for (const l of order) { const s = dicts[l]?.[key]; if (s != null) return [s, l]; } return [null, null]; };
  return {
    locale: order[0],
    chain: order,
    dicts,
    has: key => lookup(key)[0] != null,
    /** Which locale actually answered a key (for coverage overlays and tests). */
    source: key => lookup(key)[1],
    t(key, vars = {}) { const [s, l] = lookup(key); return s == null ? key : format(s, vars, l); },
  };
}

/**
 * Load <base><locale>.json for each locale in the chain (missing files are skipped, en is required).
 * base: a URL or path ending in '/', e.g. './i18n/' or '/guardian/i18n/'.
 */
export async function load(base, locale, { fallback, fetch: f = globalThis.fetch } = {}) {
  const order = chain(locale, fallback);
  const dicts = {};
  await Promise.all(order.map(async l => {
    try {
      const res = await f(`${base}${l}.json`, { cache: 'no-cache' });
      if (res.ok) dicts[l] = messages(await res.json());
    } catch { /* missing locale: the chain covers it */ }
  }));
  if (!dicts.en) throw new Error(`i18n: no ${base}en.json`);
  return catalog(locale, dicts, { fallback });
}

/** Fill [data-i18n] text and [data-i18n-attr="attr:key,attr:key"] attributes under root from a catalog. */
export function apply(cat, root = document) {
  root.querySelectorAll('[data-i18n]').forEach(el => { if (cat.has(el.dataset.i18n)) el.textContent = cat.t(el.dataset.i18n); });
  root.querySelectorAll('[data-i18n-attr]').forEach(el => {
    for (const pair of el.dataset.i18nAttr.split(',')) {
      const [attr, key] = pair.split(':').map(s => s.trim());
      if (attr && key && cat.has(key)) el.setAttribute(attr, cat.t(key));
    }
  });
}
