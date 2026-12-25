// Reader view text from pdf.js: rebuild lines and paragraphs from a page's text content (page.getTextContent())
// or from a rendered pdf.js text layer (.textLayer spans). Returns [{ text, lang, heading }].

import { detectLang } from './segment.js';

const END = /[.?!।॥:;"”’)]$/;

/** Lines from positioned pieces: [{ str, x, y, w, h, eol }], in reading order (y grows downwards). */
function toLines(pieces) {
  const lines = [];
  let cur = null;
  for (const p of pieces) {
    if (!p.str) { if (p.eol && cur) cur.eol = true; continue; }
    const sameLine = cur && !cur.eol && Math.abs(p.y - cur.y) < Math.max(2, 0.5 * Math.min(p.h || cur.h, cur.h || p.h));
    if (!sameLine) {
      cur = { y: p.y, h: p.h, x: p.x, right: p.x + p.w, text: '', eol: false };
      lines.push(cur);
    } else {
      const gap = p.x - cur.right;
      // A gap means a space, unless the PDF breaks a Devanagari word into glyph runs (conjuncts and the reph are
      // placed apart): there a word gap is much wider than a run gap.
      const deva = /[\u0900-\u097F]$/.test(cur.text) && /^[\u0900-\u097F]/.test(p.str);
      // Never a space after a virama or before a vowel sign: those are inside a word, wherever the glyphs sit.
      const inWord = /\u094D$/.test(cur.text) || /^[\u0900-\u0903\u093A-\u094F\u0955-\u0957\u0962\u0963]/.test(p.str);
      if (!inWord && gap > (deva ? 0.35 : 0.15) * (p.h || cur.h) && !/\s$/.test(cur.text) && !/^\s/.test(p.str)) cur.text += ' ';
    }
    cur.text += p.str;
    cur.right = Math.max(cur.right, p.x + p.w);
    cur.h = Math.max(cur.h, p.h);
    if (p.eol) cur.eol = true;
  }
  return lines.map(l => ({ ...l, text: l.text.replace(/\s+/g, ' ').trim() })).filter(l => l.text);
}

/** The lower median: with few lines, paragraph gaps must not pass for the line spacing. */
function median(xs) {
  const s = xs.filter(Number.isFinite).sort((a, b) => a - b);
  return s.length ? s[(s.length - 1) >> 1] : 0;
}

/** Paragraphs from lines: a break where the gap is clearly larger, the text is indented, or the size changes. */
function toParagraphs(lines) {
  if (!lines.length) return [];
  const gaps = [];
  for (let i = 1; i < lines.length; i++) gaps.push(lines[i].y - lines[i - 1].y);
  const g = median(gaps.filter(x => x > 0)) || lines[0].h * 1.2;
  const h = median(lines.map(l => l.h));
  const left = median(lines.map(l => l.x));
  const width = median(lines.map(l => l.right - l.x));
  const paras = [];
  let cur = null;
  lines.forEach((l, i) => {
    const prev = lines[i - 1];
    const gap = prev ? l.y - prev.y : 0;
    const big = l.h > h * 1.25;
    const brk = !prev || gap > g * 1.45 || gap < 0 || (l.x - left > h * 0.8 && END.test(prev.text)) ||
      (END.test(prev.text) && prev.right - prev.x < width * 0.7) || big !== cur?.heading;
    if (brk) { cur = { lines: [], heading: big }; paras.push(cur); }
    cur.lines.push(l.text);
  });
  return paras.map(p => {
    let text = '';
    for (const t of p.lines) {
      if (/[A-Za-z]-$/.test(text) && /^[a-z]/.test(t)) text = text.slice(0, -1) + t;   // re-join hyphenated English words
      else text += (text ? ' ' : '') + t;
    }
    // A space right after a virama, before a consonant, splits a conjunct: PDFs place its glyphs apart.
    text = text.replace(/\u094D\s+(?=[\u0915-\u0939\u0958-\u095F])/g, '\u094D');
    return { text, lang: detectLang(text), heading: p.heading && text.length < 120 };
  }).filter(p => /[\p{L}\p{N}]/u.test(p.text));
}

/** From pdf.js getTextContent() output. viewport (optional) puts y in page order; without it, PDF y (upwards) is flipped. */
export function fromTextContent(tc) {
  const pieces = (tc.items || []).map(it => {
    const [a, b, , d, e, f] = it.transform;
    const h = Math.hypot(b, d) || it.height || 10;
    return { str: it.str, x: e, y: -f, w: it.width || 0, h, eol: !!it.hasEOL, rot: Math.abs(b) > Math.abs(a) };
  }).filter(p => !p.rot || !p.str);
  return toParagraphs(toLines(pieces));
}

/** From a rendered pdf.js text layer element. */
export function fromTextLayer(layer) {
  const pieces = [];
  for (const n of layer.querySelectorAll('span, br')) {
    if (n.tagName === 'BR') { pieces.push({ str: '', eol: true }); continue; }
    if (n.querySelector('span')) continue;
    const r = n.getBoundingClientRect();
    pieces.push({ str: n.textContent, x: r.left, y: r.top, w: r.width, h: r.height, eol: false });
  }
  return toParagraphs(toLines(pieces));
}

/** From a pdf.js page object. */
export async function fromPdfPage(page) {
  return fromTextContent(await page.getTextContent({ disableNormalization: false }));
}

/**
 * True when Hindi text from a PDF has clearly lost its vowel signs. Many PDFs (and Chrome's own) draw the shaped forms
 * of ि and the nasal marks with glyphs that have no Unicode mapping, so pdf.js never sees them. In real Hindi
 * these signs come every few letters; when a long text has almost none, the text layer is broken.
 */
export function devanagariLooksBroken(text) {
  const consonants = (text.match(/[\u0915-\u0939\u0958-\u095F]/g) || []).length;
  if (consonants < 40) return false;
  // ि (drawn before its consonant) and ं are the signs most often lost; real Hindi has several in every sentence.
  const signs = (text.match(/[\u093F\u0902]/g) || []).length;
  return signs / consonants < 0.02;
}
