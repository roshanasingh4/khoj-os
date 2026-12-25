// Text segmentation for read-aloud: words, sentences and Devanagari aksharas (orthographic syllables).
// Offsets are JavaScript string indices (UTF-16 code units), end exclusive, so they can become DOM Ranges directly.
//
// An akshara is never split: a consonant cluster joined by virama (क्ष, स्त्र, न्द), with its nukta, vowel sign,
// candrabindu, anusvara or visarga, is one unit. Highlights, cursors and timing marks are snapped to these units.

const C = '[\\u0915-\\u0939\\u0958-\\u095F\\u0978-\\u097F]';          // consonants, including precomposed nukta forms
const NUKTA = '\\u093C';
const VIRAMA = '\\u094D';
const ZW = '[\\u200C\\u200D]';                                        // ZWNJ, ZWJ (explicit half forms)
const V = '[\\u0904-\\u0914\\u0960\\u0961\\u0972-\\u0977]';            // independent vowels
const MATRA = '[\\u093A\\u093B\\u093E-\\u094C\\u094E\\u094F\\u0955-\\u0957\\u0962\\u0963]';
const MOD = '[\\u0900-\\u0903\\u0951-\\u0954]';                       // candrabindu, anusvara, visarga, accents

// consonant (+ virama + consonant)* then either a final virama (halant) or vowel signs; or an independent vowel.
const AKSHARA = new RegExp(
  `(?:${C}${NUKTA}?(?:${VIRAMA}${ZW}?${C}${NUKTA}?)*(?:${VIRAMA}${ZW}?(?!${C})|${MATRA}*)|${V}${NUKTA}?${MATRA}*)${MOD}*` +
  `|[\\u0900-\\u097F\\uA8E0-\\uA8FF]`, 'gu');

const DEVANAGARI = /[\u0900-\u097F\uA8E0-\uA8FF]/;
const LATIN = /[A-Za-z\u00C0-\u024F]/;
// A word: letters, combining marks (matras, virama, nukta stay attached), digits and joiners, with inner ' or -.
const WORD = /[\p{L}\p{M}\p{Nd}\u200C\u200D]+(?:['’\-][\p{L}\p{M}\p{Nd}\u200C\u200D]+)*/gu;

/** Words in text: [{ start, end, text }]. */
export function words(text) {
  const out = [];
  for (const m of text.matchAll(WORD)) out.push({ start: m.index, end: m.index + m[0].length, text: m[0] });
  return out;
}

/** Aksharas of a Devanagari string: [{ start, end, text }]. Non-Devanagari runs come back as one unit each. */
export function aksharas(text, base = 0) {
  const out = [];
  let i = 0;
  AKSHARA.lastIndex = 0;
  for (const m of text.matchAll(AKSHARA)) {
    if (m.index > i) pushOther(text.slice(i, m.index), base + i, out);
    out.push({ start: base + m.index, end: base + m.index + m[0].length, text: m[0] });
    i = m.index + m[0].length;
  }
  if (i < text.length) pushOther(text.slice(i), base + i, out);
  return out;
}
function pushOther(s, at, out) {
  // Latin and other scripts: grapheme clusters are the smallest safe unit.
  if (!s) return;
  if (typeof Intl !== 'undefined' && Intl.Segmenter) {
    for (const g of new Intl.Segmenter('en', { granularity: 'grapheme' }).segment(s)) {
      out.push({ start: at + g.index, end: at + g.index + g.segment.length, text: g.segment });
    }
  } else out.push({ start: at, end: at + s.length, text: s });
}

/** Syllables of one word for highlighting. Devanagari: aksharas. Other scripts: the whole word (no reliable rule). */
export function syllables(word, base = 0) {
  if (!DEVANAGARI.test(word)) return [{ start: base, end: base + word.length, text: word }];
  return aksharas(word, base).filter(a => /[\p{L}\p{M}]/u.test(a.text));
}

/** How long an akshara takes to say, relative to the others: one beat, plus a little for each extra consonant. */
export function weight(syl) {
  const virama = (syl.text.match(/\u094D/g) || []).length;
  const long = /[\u093E\u0940\u0942\u0948\u094C\u0947\u094B]/.test(syl.text) ? 0.3 : 0;
  return 1 + 0.4 * virama + long;
}

/** Cluster boundaries of a whole text, as a sorted array of offsets (start of every akshara or grapheme, and the end). */
export function boundaries(text) {
  const b = [0];
  for (const a of aksharas(text)) b.push(a.end);
  return b;
}

/** Move a [start, end) range out so it never cuts through an akshara or grapheme cluster. */
export function snap(text, start, end, bounds = boundaries(text)) {
  let s = 0, e = text.length;
  // largest boundary <= start, smallest boundary >= end (binary search)
  let lo = 0, hi = bounds.length - 1;
  while (lo <= hi) { const mid = (lo + hi) >> 1; if (bounds[mid] <= start) { s = bounds[mid]; lo = mid + 1; } else hi = mid - 1; }
  lo = 0; hi = bounds.length - 1;
  while (lo <= hi) { const mid = (lo + hi) >> 1; if (bounds[mid] >= end) { e = bounds[mid]; hi = mid - 1; } else lo = mid + 1; }
  return [s, Math.max(s, e)];
}

/** Sentences: [{ start, end, text }], split after . ? ! । ॥ (and their runs), keeping each sentence's own offsets. */
export function sentences(text) {
  const out = [];
  const re = /[^.?!।॥\n]+(?:[.?!।॥]+["'”’)\]]*|\n+|$)/gu;
  for (const m of text.matchAll(re)) {
    const raw = m[0];
    const lead = raw.length - raw.trimStart().length;
    const t = raw.trim();
    if (!t || !/[\p{L}\p{N}]/u.test(t)) continue;
    out.push({ start: m.index + lead, end: m.index + lead + t.length, text: t });
  }
  return out;
}

/** 'hi' if the text has more Devanagari than Latin letters, else 'en'. */
export function detectLang(text) {
  let d = 0, l = 0;
  for (const ch of text.slice(0, 2000)) { if (DEVANAGARI.test(ch)) d++; else if (LATIN.test(ch)) l++; }
  // A Devanagari letter carries about a syllable, a Latin one less; and an English voice cannot read Devanagari at
  // all, while a Hindi voice copes with some English. So Devanagari counts one and a half.
  return d * 1.5 >= l && d > 0 ? 'hi' : 'en';
}

/** Split a long text into chunks of whole sentences, at most `max` characters each (a single long sentence is cut at a word). */
export function chunks(text, max = 600) {
  const out = [];
  let cur = null;
  for (const s of sentences(text)) {
    if (cur && s.end - cur.start <= max) { cur.end = s.end; continue; }
    if (cur) out.push(cur);
    cur = { start: s.start, end: s.end };
    while (cur.end - cur.start > max) {
      const ws = words(text.slice(cur.start, cur.start + max));
      const cut = ws.length > 1 ? cur.start + ws[ws.length - 1].start : cur.start + max;
      out.push({ start: cur.start, end: cut });
      cur = { start: cut, end: cur.end };
    }
  }
  if (cur) out.push(cur);
  return out.map(c => ({ ...c, text: text.slice(c.start, c.end) }));
}

/** UTF-16 offset of the n-th code point (eSpeak NG counts characters as code points). */
export function codePointToIndex(text, n) {
  let i = 0, c = 0;
  while (i < text.length && c < n) { const cp = text.codePointAt(i); i += cp > 0xFFFF ? 2 : 1; c++; }
  return i;
}
