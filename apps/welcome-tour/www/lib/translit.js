// A small phonetic Latin-to-Devanagari converter for names, used only when the system input method (Fcitx5 with
// GoVarnam, lang/) is not running, so the Hindi name step still works. "roshan" -> रोशन, "priya" -> प्रिया,
// "ankit" -> अंकित. It is not a full transliterator: Fcitx5 does the real typing everywhere else.

const CONS = [
  ['ksh', 'क्ष'], ['gya', 'ज्ञ'], ['chh', 'छ'], ['shh', 'ष'],
  ['kh', 'ख'], ['gh', 'घ'], ['ch', 'च'], ['jh', 'झ'], ['th', 'थ'], ['dh', 'ध'], ['ph', 'फ'], ['bh', 'भ'], ['sh', 'श'],
  ['k', 'क'], ['g', 'ग'], ['c', 'क'], ['j', 'ज'], ['t', 'त'], ['d', 'द'], ['n', 'न'], ['p', 'प'], ['f', 'फ़'],
  ['b', 'ब'], ['m', 'म'], ['y', 'य'], ['r', 'र'], ['l', 'ल'], ['v', 'व'], ['w', 'व'], ['s', 'स'], ['h', 'ह'],
  ['z', 'ज़'], ['q', 'क'], ['x', 'क्स'],
];
// [latin, independent vowel, vowel sign]
const VOWELS = [
  ['aa', 'आ', 'ा'], ['ai', 'ऐ', 'ै'], ['au', 'औ', 'ौ'], ['ee', 'ई', 'ी'], ['ii', 'ई', 'ी'], ['oo', 'ऊ', 'ू'],
  ['uu', 'ऊ', 'ू'], ['a', 'अ', ''], ['i', 'इ', 'ि'], ['u', 'उ', 'ु'], ['e', 'ए', 'े'], ['o', 'ओ', 'ो'],
];
const HALANT = '्';
const NASAL_BEFORE = /^(k|g|c|j|t|d|p|b|s|sh)/;

function match(list, s, i) {
  for (const row of list) if (s.startsWith(row[0], i)) return row;
  return null;
}

export function toDevanagari(word) {
  const s = word.toLowerCase();
  let out = '';
  let i = 0;
  let afterCons = false;
  while (i < s.length) {
    const ch = s[i];
    if (!/[a-z]/.test(ch)) { out += ch; i++; afterCons = false; continue; }
    // n or m before another consonant at a syllable end becomes the dot above (anusvara).
    if (afterCons === false && out && (ch === 'n' || ch === 'm') && NASAL_BEFORE.test(s.slice(i + 1)) && i > 0) {
      out += 'ं'; i++; continue;
    }
    const c = match(CONS, s, i);
    if (c) {
      if (afterCons) out += HALANT;
      out += c[1];
      i += c[0].length;
      afterCons = true;
      continue;
    }
    const v = match(VOWELS, s, i);
    if (v) {
      i += v[0].length;
      if (afterCons) {
        // A final "a" after a consonant is usually long in names (priya, anita, sita).
        out += (v[0] === 'a' && i === s.length && out.length > 1) ? 'ा' : v[2];
      } else out += v[1];
      afterCons = false;
      continue;
    }
    out += ch; i++; afterCons = false;
  }
  return out;
}

export const hasDevanagari = s => /[\u0900-\u097F]/.test(s);
