// Keyboard geometry, fingers and the layouts: English QWERTY, and InScript and phonetic for seven Indian languages
// (Hindi, Marathi, Gujarati, Bengali, Tamil, Telugu, Kannada). Pure data and functions, no DOM: the tests import it.
import { XKB } from './inscript-xkb.js';

// Physical keys by row, as KeyboardEvent.code values. Each: [code, width in key units].
export const ROWS = [
  [['Backquote', 1], ['Digit1', 1], ['Digit2', 1], ['Digit3', 1], ['Digit4', 1], ['Digit5', 1], ['Digit6', 1],
    ['Digit7', 1], ['Digit8', 1], ['Digit9', 1], ['Digit0', 1], ['Minus', 1], ['Equal', 1], ['Backspace', 2]],
  [['Tab', 1.5], ['KeyQ', 1], ['KeyW', 1], ['KeyE', 1], ['KeyR', 1], ['KeyT', 1], ['KeyY', 1], ['KeyU', 1],
    ['KeyI', 1], ['KeyO', 1], ['KeyP', 1], ['BracketLeft', 1], ['BracketRight', 1], ['Backslash', 1.5]],
  [['CapsLock', 1.75], ['KeyA', 1], ['KeyS', 1], ['KeyD', 1], ['KeyF', 1], ['KeyG', 1], ['KeyH', 1], ['KeyJ', 1],
    ['KeyK', 1], ['KeyL', 1], ['Semicolon', 1], ['Quote', 1], ['Enter', 2.25]],
  [['ShiftLeft', 2.25], ['KeyZ', 1], ['KeyX', 1], ['KeyC', 1], ['KeyV', 1], ['KeyB', 1], ['KeyN', 1], ['KeyM', 1],
    ['Comma', 1], ['Period', 1], ['Slash', 1], ['ShiftRight', 2.75]],
  [['Space', 6.25]],
];

// Fingers: lp lr lm li (left pinky, ring, middle, index), th (thumb), ri rm rr rp.
const F = {
  lp: 'Backquote Digit1 Tab KeyQ CapsLock KeyA ShiftLeft KeyZ',
  lr: 'Digit2 KeyW KeyS KeyX',
  lm: 'Digit3 KeyE KeyD KeyC',
  li: 'Digit4 Digit5 KeyR KeyT KeyF KeyG KeyV KeyB',
  ri: 'Digit6 Digit7 KeyY KeyU KeyH KeyJ KeyN KeyM',
  rm: 'Digit8 KeyI KeyK Comma',
  rr: 'Digit9 KeyO KeyL Period',
  rp: 'Digit0 Minus Equal Backspace KeyP BracketLeft BracketRight Backslash Semicolon Quote Enter Slash ShiftRight',
  th: 'Space',
};
export const FINGER = {};
for (const [f, codes] of Object.entries(F)) for (const c of codes.split(' ')) FINGER[c] = f;
export const HOME_KEYS = new Set(['KeyA', 'KeyS', 'KeyD', 'KeyF', 'KeyJ', 'KeyK', 'KeyL', 'Semicolon']);
export const leftHand = (code) => FINGER[code]?.startsWith('l');

// ---------- English QWERTY ----------
// code -> [normal, shifted]
export const QWERTY = {
  Backquote: ['`', '~'], Digit1: ['1', '!'], Digit2: ['2', '@'], Digit3: ['3', '#'], Digit4: ['4', '$'],
  Digit5: ['5', '%'], Digit6: ['6', '^'], Digit7: ['7', '&'], Digit8: ['8', '*'], Digit9: ['9', '('], Digit0: ['0', ')'],
  Minus: ['-', '_'], Equal: ['=', '+'],
  KeyQ: ['q', 'Q'], KeyW: ['w', 'W'], KeyE: ['e', 'E'], KeyR: ['r', 'R'], KeyT: ['t', 'T'], KeyY: ['y', 'Y'],
  KeyU: ['u', 'U'], KeyI: ['i', 'I'], KeyO: ['o', 'O'], KeyP: ['p', 'P'], BracketLeft: ['[', '{'], BracketRight: [']', '}'],
  Backslash: ['\\', '|'],
  KeyA: ['a', 'A'], KeyS: ['s', 'S'], KeyD: ['d', 'D'], KeyF: ['f', 'F'], KeyG: ['g', 'G'], KeyH: ['h', 'H'],
  KeyJ: ['j', 'J'], KeyK: ['k', 'K'], KeyL: ['l', 'L'], Semicolon: [';', ':'], Quote: ["'", '"'],
  KeyZ: ['z', 'Z'], KeyX: ['x', 'X'], KeyC: ['c', 'C'], KeyV: ['v', 'V'], KeyB: ['b', 'B'], KeyN: ['n', 'N'],
  KeyM: ['m', 'M'], Comma: [',', '<'], Period: ['.', '>'], Slash: ['/', '?'],
  Space: [' ', ' '],
};

// ---------- Hindi InScript (the Government of India standard layout, as in Windows "Hindi Traditional") ----------
export const INSCRIPT = {
  Backquote: ['ॊ', 'ऒ'], Digit1: ['१', 'ऍ'], Digit2: ['२', 'ॅ'], Digit3: ['३', '्र'], Digit4: ['४', 'र्'],
  Digit5: ['५', 'ज्ञ'], Digit6: ['६', 'त्र'], Digit7: ['७', 'क्ष'], Digit8: ['८', 'श्र'], Digit9: ['९', '('],
  Digit0: ['०', ')'], Minus: ['-', 'ः'], Equal: ['ृ', 'ऋ'],
  KeyQ: ['ौ', 'औ'], KeyW: ['ै', 'ऐ'], KeyE: ['ा', 'आ'], KeyR: ['ी', 'ई'], KeyT: ['ू', 'ऊ'], KeyY: ['ब', 'भ'],
  KeyU: ['ह', 'ङ'], KeyI: ['ग', 'घ'], KeyO: ['द', 'ध'], KeyP: ['ज', 'झ'], BracketLeft: ['ड', 'ढ'],
  BracketRight: ['़', 'ञ'], Backslash: ['ॉ', 'ऑ'],
  KeyA: ['ो', 'ओ'], KeyS: ['े', 'ए'], KeyD: ['्', 'अ'], KeyF: ['ि', 'इ'], KeyG: ['ु', 'उ'], KeyH: ['प', 'फ'],
  KeyJ: ['र', 'ऱ'], KeyK: ['क', 'ख'], KeyL: ['त', 'थ'], Semicolon: ['च', 'छ'], Quote: ['ट', 'ठ'],
  KeyZ: ['ॆ', 'ऎ'], KeyX: ['ं', 'ँ'], KeyC: ['म', 'ण'], KeyV: ['न', 'ऩ'], KeyB: ['व', 'ऴ'], KeyN: ['ल', 'ळ'],
  KeyM: ['स', 'श'], Comma: [',', 'ष'], Period: ['.', '।'], Slash: ['य', 'य़'],
  Space: [' ', ' '],
};

// ---------- Languages and layout ids ----------
// Layout ids: 'en'; Hindi keeps its first ids, 'inscript' and 'phonetic'; the others are 'inscript-mr', 'phonetic-mr' ...
export const INDIC = ['hi', 'mr', 'gu', 'bn', 'ta', 'te', 'kn'];
/** Unicode block start of each script; south: words may end in a consonant with a virama, short and long e and o. */
export const SCRIPT = {
  hi: { base: 0x0900, tag: 'Deva' }, mr: { base: 0x0900, tag: 'Deva' }, gu: { base: 0x0A80, tag: 'Gujr' },
  bn: { base: 0x0980, tag: 'Beng' }, ta: { base: 0x0B80, tag: 'Taml', south: true }, te: { base: 0x0C00, tag: 'Telu', south: true },
  kn: { base: 0x0C80, tag: 'Knda', south: true },
};
export const layoutId = (method, lang) => (method === 'en' ? 'en' : lang === 'hi' ? method : `${method}-${lang}`);
export const LAYOUTS = ['en', ...INDIC.flatMap(l => [layoutId('inscript', l), layoutId('phonetic', l)])];
/** 'inscript-ta' -> { method: 'inscript', lang: 'ta' }; 'phonetic' -> { method: 'phonetic', lang: 'hi' }. */
export function layoutInfo(id) {
  if (id === 'en' || !id) return { method: 'en', lang: 'en' };
  const [method, lang = 'hi'] = id.split('-');
  return { method, lang };
}
/** The script of a layout's text, as a lang attribute (fonts): 'en' for English and the roman letters of phonetic. */
export const scriptLang = (id) => layoutInfo(id).lang;
const inBlock = (lang, s) => { const b = SCRIPT[lang]?.base; return b != null && [...s].some(c => { const p = c.codePointAt(0); return p >= b && p < b + 0x80; }); };

/** The InScript table of a language: Hindi's own (above), the others from xkb-data (inscript-xkb.js). */
export function inscriptTable(lang) {
  if (lang === 'hi') return INSCRIPT;
  const t = XKB[lang] || {};
  return t.Space ? t : { ...t, Space: [' ', ' '] };
}

// Reverse maps: key output (NFD) -> { code, shift }. Keys without Shift first, so they win over a Shift key.
function reverse(map) {
  const r = new Map();
  for (const shift of [false, true]) {
    for (const [code, pair] of Object.entries(map)) {
      const out = pair[shift ? 1 : 0];
      if (!out) continue;
      const k = out.normalize('NFD');
      if (!r.has(k)) r.set(k, { code, shift, len: [...k].length });
    }
  }
  return r;
}
const REV = new Map();
function rev(layout) {
  const { method, lang } = layoutInfo(layout);
  const id = method === 'inscript' ? lang : 'en';
  if (!REV.has(id)) REV.set(id, reverse(method === 'inscript' ? inscriptTable(lang) : QWERTY));
  return REV.get(id);
}

/** Which key (and Shift) types this one character in a layout. null if none. */
export function keyFor(layout, ch) { const k = rev(layout).get(ch); return k && k.len === 1 ? k : null; }

/**
 * The keys that type `units` (code points, NFD): for each position where a key press starts, { code, shift, len }.
 * One code point per key where possible; a key that types several (Kannada ೀ is ಿ + ೕ in NFD) only where needed.
 * Positions inside a several-code-point key are null, and so is a character no key types.
 */
export function planKeys(layout, units) {
  const r = rev(layout), n = units.length;
  const ok = new Array(n + 1).fill(false);
  const pick = new Array(n).fill(null);
  ok[n] = true;
  for (let i = n - 1; i >= 0; i--) {
    for (let len = 1; len <= 4 && i + len <= n; len++) {
      const k = r.get(units.slice(i, i + len).join(''));
      if (k && ok[i + len]) { pick[i] = k; ok[i] = true; break; }
    }
  }
  // A position nothing can finish from still gets its single key, so the hint shows something.
  for (let i = 0; i < n; i++) if (!pick[i]) pick[i] = r.get(units[i]) ?? null;
  return pick;
}

/** The text a key press makes in a layout. An OS input method that already gives the script's letters wins. */
export function produced(layout, e) {
  const { method, lang } = layoutInfo(layout);
  if (method === 'inscript') {
    if (e.key && inBlock(lang, e.key)) return e.key;
    const k = inscriptTable(lang)[e.code];
    if (k) return (e.shiftKey ? k[1] : k[0]) || null;
    return null;
  }
  if (e.key === ' ' || e.code === 'Space') return ' ';
  return e.key && [...e.key].length === 1 ? e.key : null;
}

/** Label printed on a key cap: [normal, shifted]. */
export function capLabels(layout, code) {
  const { method, lang } = layoutInfo(layout);
  if (method === 'inscript') return inscriptTable(lang)[code] ?? null;
  const q = QWERTY[code];
  if (!q) return null;
  if (/^Key/.test(code)) return [q[1], '']; // letters: one capital, as on a real keyboard
  return q;
}

// ---------- Hindi phonetic (Khoj's own simple scheme, shown on screen as a chart) ----------
// Consonants: roman -> Devanagari (with any nukta). Longest first matters, so lists are ordered by length below.
export const PH_CONS = {
  ksh: 'क्ष', chh: 'छ', gy: 'ज्ञ',
  kh: 'ख', gh: 'घ', ch: 'च', jh: 'झ', Th: 'ठ', Dh: 'ढ', th: 'थ', dh: 'ध', ph: 'फ', bh: 'भ', sh: 'श', Sh: 'ष',
  k: 'क', g: 'ग', j: 'ज', T: 'ट', D: 'ड', N: 'ण', t: 'त', d: 'द', n: 'न', p: 'प', b: 'ब', m: 'म',
  y: 'य', r: 'र', l: 'ल', v: 'व', w: 'व', s: 'स', h: 'ह', f: 'फ़', z: 'ज़',
};
// Vowels: roman -> [independent, matra]
export const PH_VOW = {
  aa: ['आ', 'ा'], ee: ['ई', 'ी'], oo: ['ऊ', 'ू'], ai: ['ऐ', 'ै'], au: ['औ', 'ौ'], Ri: ['ऋ', 'ृ'],
  a: ['अ', ''], i: ['इ', 'ि'], u: ['उ', 'ु'], e: ['ए', 'े'], o: ['ओ', 'ो'],
};
export const PH_MARK = { M: 'ं', H: 'ः', '~': 'ँ' };
const VIRAMA_OFF = 0x4D;

// ---------- Phonetic for the other languages: the same letters, in each script ----------
// North (mr, gu, bn) work like Hindi: a consonant at the end of a word is whole. South (te, kn) write every vowel,
// and a consonant at the end of a word gets a virama; e and o are short, E and O long. Tamil has its own letters.
const shift = (s, base) => [...s].map(c => { const p = c.codePointAt(0); return p >= 0x0900 && p < 0x0980 ? String.fromCodePoint(p - 0x0900 + base) : c; }).join('');
const U = (...cps) => String.fromCodePoint(...cps);

function northScheme(lang) {
  const base = SCRIPT[lang].base;
  const cons = {}, vow = {}, mark = {};
  for (const [k, v] of Object.entries(PH_CONS)) cons[k] = shift(v, base);
  for (const [k, [a, b]] of Object.entries(PH_VOW)) vow[k] = [shift(a, base), shift(b, base)];
  for (const [k, v] of Object.entries(PH_MARK)) mark[k] = shift(v, base);
  const punct = {};
  if (lang === 'mr') cons.L = 'ळ';
  if (lang === 'gu') { cons.L = U(0x0AB3); cons.f = U(0x0AAB); cons.z = U(0x0A9C); }
  if (lang === 'bn') {
    // Bengali has no separate va: v and w are ব. rr is ড়, Y is য়.
    cons.v = cons.w = U(0x09AC); cons.f = U(0x09AB); cons.z = U(0x099C);
    cons.rr = U(0x09DC); cons.Y = U(0x09DF);
    punct['.'] = '।';
  }
  return { lang, cons, vow, mark, punct, south: false };
}

function southScheme(lang) {
  const s = northScheme('hi');
  const base = SCRIPT[lang].base;
  const cons = {}, vow = {}, mark = {};
  for (const [k, v] of Object.entries(s.cons)) cons[k] = shift(v, base);
  for (const [k, v] of Object.entries(s.vow)) vow[k] = [shift(v[0], base), shift(v[1], base)];
  // Short e and o (ऎ ॆ ऒ ॊ in Devanagari terms), long E and O.
  vow.e = [U(base + 0x0E), U(base + 0x46)]; vow.E = [U(base + 0x0F), U(base + 0x47)];
  vow.o = [U(base + 0x12), U(base + 0x4A)]; vow.O = [U(base + 0x13), U(base + 0x4B)];
  cons.L = U(base + 0x33); cons.f = U(base + 0x2B); cons.z = U(base + 0x1C);
  mark.M = U(base + 0x02); mark.H = U(base + 0x03);
  delete mark['~']; // chandrabindu: not used in Telugu or Kannada words here
  return { lang, cons, vow, mark, punct: {}, south: true };
}

function tamilScheme() {
  const t = (cp) => U(cp);
  const cons = {
    k: t(0x0B95), ng: t(0x0B99), ch: t(0x0B9A), nj: t(0x0B9E), T: t(0x0B9F), N: t(0x0BA3), th: t(0x0BA4),
    n: 'n', // ந at the start of a word and before th, ன elsewhere (see tamilN)
    p: t(0x0BAA), m: t(0x0BAE), y: t(0x0BAF), r: t(0x0BB0), l: t(0x0BB2), v: t(0x0BB5), w: t(0x0BB5),
    zh: t(0x0BB4), L: t(0x0BB3), R: t(0x0BB1), j: t(0x0B9C), sh: t(0x0BB7), s: t(0x0BB8), h: t(0x0BB9),
    ksh: t(0x0B95) + t(0x0BCD) + t(0x0BB7),
  };
  const vow = {
    a: [t(0x0B85), ''], aa: [t(0x0B86), t(0x0BBE)], i: [t(0x0B87), t(0x0BBF)], ee: [t(0x0B88), t(0x0BC0)],
    ii: [t(0x0B88), t(0x0BC0)], u: [t(0x0B89), t(0x0BC1)], oo: [t(0x0B8A), t(0x0BC2)], uu: [t(0x0B8A), t(0x0BC2)],
    e: [t(0x0B8E), t(0x0BC6)], E: [t(0x0B8F), t(0x0BC7)], ai: [t(0x0B90), t(0x0BC8)],
    o: [t(0x0B92), t(0x0BCA)], O: [t(0x0B93), t(0x0BCB)], au: [t(0x0B94), t(0x0BCC)],
  };
  return { lang: 'ta', cons, vow, mark: {}, punct: {}, south: true, tamil: true };
}

const SCHEMES = {};
/** The phonetic scheme of a language: { cons, vow, mark, punct, south }. */
export function scheme(lang = 'hi') {
  if (SCHEMES[lang]) return SCHEMES[lang];
  let s;
  if (lang === 'hi') s = { lang, cons: PH_CONS, vow: PH_VOW, mark: PH_MARK, punct: { '.': '।' }, south: false };
  else if (lang === 'ta') s = tamilScheme();
  else if (SCRIPT[lang]?.south) s = southScheme(lang);
  else s = northScheme(lang);
  s.virama = U(SCRIPT[lang].base + VIRAMA_OFF);
  s.tokens = [...Object.keys(s.cons).map(k => [k, 'c']), ...Object.keys(s.vow).map(k => [k, 'v']),
    ...Object.keys(s.mark).map(k => [k, 'm'])].sort((a, b) => b[0].length - a[0].length);
  return (SCHEMES[lang] = s);
}

const isLetter = (c) => c != null && /[A-Za-z~]/.test(c);

/**
 * Roman (Khoj phonetic) -> the script. Rules: a consonant followed by a consonant gets a virama (half letter);
 * a consonant before a vowel takes its vowel sign ("a" adds nothing). At the end of a word a consonant stays whole
 * in Hindi, Marathi, Gujarati and Bengali (kamal -> कमल), and gets a virama in Tamil, Telugu and Kannada
 * (maram -> மரம்). A vowel at the start or after a vowel is written in full.
 */
export function transliterate(roman, lang = 'hi') {
  const s = scheme(lang);
  let out = '', i = 0, afterCons = false;
  const endWord = () => { if (afterCons && s.south) out += s.virama; afterCons = false; };
  while (i < roman.length) {
    let tok = null;
    for (const [t, kind] of s.tokens) if (roman.startsWith(t, i)) { tok = [t, kind]; break; }
    if (!tok) {
      endWord();
      const ch = roman[i];
      out += s.punct[ch] ?? ch;
      i++;
      continue;
    }
    const [t, kind] = tok;
    if (kind === 'c') {
      let c = s.cons[t];
      if (s.tamil && t === 'n') c = (!isLetter(roman[i - 1]) || roman.startsWith('th', i + 1)) ? U(0x0BA8) : U(0x0BA9);
      out += (afterCons ? s.virama : '') + c; afterCons = true;
    } else if (kind === 'v') { out += afterCons ? s.vow[t][1] : s.vow[t][0]; afterCons = false; }
    else { out += s.mark[t]; afterCons = false; }
    i += t.length;
  }
  endWord();
  return out;
}
