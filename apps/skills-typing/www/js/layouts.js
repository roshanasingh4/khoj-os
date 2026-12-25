// Keyboard geometry, fingers and the three layouts: English QWERTY, Hindi InScript and Hindi phonetic.
// Pure data and functions, no DOM: the tests import this file too.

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

// Reverse maps: character -> { code, shift }. Single code points only (keys like क्ष also work as क ् ष).
function reverse(map) {
  const r = new Map();
  for (const [code, [n, s]] of Object.entries(map)) {
    if ([...n].length === 1 && !r.has(n)) r.set(n, { code, shift: false });
    if ([...s].length === 1 && !r.has(s) && s !== n) r.set(s, { code, shift: true });
  }
  return r;
}
const REV = { en: reverse(QWERTY), inscript: reverse(INSCRIPT) };
REV.phonetic = REV.en;

/** Which key (and Shift) types this character in a layout. null if none. */
export function keyFor(layout, ch) { return REV[layout].get(ch) ?? null; }

/** The text a key press makes in a layout. An OS input method that already gives Devanagari wins. */
export function produced(layout, e) {
  if (layout === 'inscript') {
    if (e.key && e.key.length >= 1 && /[\u0900-\u097F]/.test(e.key)) return e.key;
    const k = INSCRIPT[e.code];
    if (k) return e.shiftKey ? k[1] : k[0];
    return null;
  }
  if (e.key === ' ' || e.code === 'Space') return ' ';
  return e.key && [...e.key].length === 1 ? e.key : null;
}

/** Label printed on a key cap: [normal, shifted]. */
export function capLabels(layout, code) {
  if (layout === 'inscript') return INSCRIPT[code] ?? null;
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
const PH_PUNCT = { '.': '।' };
const TOKENS = [...Object.keys(PH_CONS).map(k => [k, 'c']), ...Object.keys(PH_VOW).map(k => [k, 'v']),
  ...Object.keys(PH_MARK).map(k => [k, 'm'])].sort((a, b) => b[0].length - a[0].length);
const VIRAMA = '्';

/**
 * Roman (Khoj phonetic) -> Devanagari. Rules: a consonant followed by a consonant gets a virama (half letter);
 * a consonant before a vowel takes its matra ("a" adds nothing); a consonant at the end of a word stays whole
 * (Hindi drops the final "a": kamal -> कमल). A vowel at the start or after a vowel is written in full.
 */
export function transliterate(roman) {
  let out = '', i = 0, afterCons = false;
  while (i < roman.length) {
    let tok = null;
    for (const [t, kind] of TOKENS) if (roman.startsWith(t, i)) { tok = [t, kind]; break; }
    if (!tok) {
      const ch = roman[i];
      out += PH_PUNCT[ch] ?? ch;
      afterCons = false; i++;
      continue;
    }
    const [t, kind] = tok;
    if (kind === 'c') { out += (afterCons ? VIRAMA : '') + PH_CONS[t]; afterCons = true; }
    else if (kind === 'v') { out += afterCons ? PH_VOW[t][1] : PH_VOW[t][0]; afterCons = false; }
    else { out += PH_MARK[t]; afterCons = false; }
    i += t.length;
  }
  return out;
}

export const LAYOUTS = ['en', 'inscript', 'phonetic'];
