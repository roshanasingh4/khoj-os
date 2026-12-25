// CI only. Make www/js/inscript-xkb.js from the XKB "in" symbols file of Debian trixie (xkb-data), so the app's
// InScript keys are exactly the ones Fcitx5 types in the OS (keyboard-in-marathi, keyboard-in-guj, ...).
//   node xkb-tables.mjs <symbols/in> <out.js>
// Levels 1 and 2 (no Shift, Shift) only: lessons never need AltGr.
import { readFileSync, writeFileSync } from 'node:fs';

const [src, dest] = process.argv.slice(2);
if (!src || !dest) { console.error('usage: xkb-tables.mjs <symbols/in> <out.js>'); process.exit(2); }

// The OS input methods (lang/ime/fcitx5/profile) and the xkb variant each uses. hi is generated for comparison only.
const VARIANTS = { hi: 'deva', mr: 'marathi', gu: 'guj', bn: 'ben_inscript', ta: 'tam', te: 'tel', kn: 'kan' };

const CODES = {
  TLDE: 'Backquote', AE01: 'Digit1', AE02: 'Digit2', AE03: 'Digit3', AE04: 'Digit4', AE05: 'Digit5', AE06: 'Digit6',
  AE07: 'Digit7', AE08: 'Digit8', AE09: 'Digit9', AE10: 'Digit0', AE11: 'Minus', AE12: 'Equal',
  AD01: 'KeyQ', AD02: 'KeyW', AD03: 'KeyE', AD04: 'KeyR', AD05: 'KeyT', AD06: 'KeyY', AD07: 'KeyU', AD08: 'KeyI',
  AD09: 'KeyO', AD10: 'KeyP', AD11: 'BracketLeft', AD12: 'BracketRight', BKSL: 'Backslash',
  AC01: 'KeyA', AC02: 'KeyS', AC03: 'KeyD', AC04: 'KeyF', AC05: 'KeyG', AC06: 'KeyH', AC07: 'KeyJ', AC08: 'KeyK',
  AC09: 'KeyL', AC10: 'Semicolon', AC11: 'Quote',
  AB01: 'KeyZ', AB02: 'KeyX', AB03: 'KeyC', AB04: 'KeyV', AB05: 'KeyB', AB06: 'KeyN', AB07: 'KeyM', AB08: 'Comma',
  AB09: 'Period', AB10: 'Slash',
};
const NAMED = {
  space: ' ', exclam: '!', quotedbl: '"', numbersign: '#', dollar: '$', percent: '%', ampersand: '&', apostrophe: "'",
  parenleft: '(', parenright: ')', asterisk: '*', plus: '+', comma: ',', minus: '-', period: '.', slash: '/',
  colon: ':', semicolon: ';', less: '<', equal: '=', greater: '>', question: '?', at: '@', bracketleft: '[',
  backslash: '\\', bracketright: ']', asciicircum: '^', underscore: '_', grave: '`', braceleft: '{', bar: '|',
  braceright: '}', asciitilde: '~', rupeesign: '₹', EuroSign: '€', zerowidthjoiner: '\u200D', zerowidthnonjoiner: '\u200C',
};
const unknown = new Set();

function keysym(s) {
  s = s.trim();
  if (!s || s === 'NoSymbol' || s === 'VoidSymbol') return null;
  if (/^U[0-9A-Fa-f]{4,6}$/.test(s)) return String.fromCodePoint(parseInt(s.slice(1), 16));
  if (/^0x0*1[0-9A-Fa-f]{6}$/.test(s)) return String.fromCodePoint(parseInt(s, 16) - 0x1000000);
  if (/^[0-9A-Za-z]$/.test(s)) return s;
  if (s in NAMED) return NAMED[s];
  unknown.add(s);
  return null;
}

// Split "a, {b, c}, d" at top-level commas.
function splitTop(s) {
  const out = []; let depth = 0, cur = '';
  for (const ch of s) {
    if (ch === '{') depth++;
    if (ch === '}') depth--;
    if (ch === ',' && depth === 0) { out.push(cur); cur = ''; } else cur += ch;
  }
  if (cur.trim()) out.push(cur);
  return out;
}
function level(s) {
  s = s.trim();
  if (s.startsWith('{')) {
    const parts = s.slice(1, -1).split(',').map(keysym);
    return parts.some(p => p == null) ? null : parts.join('');
  }
  return keysym(s);
}

// Sections: name -> { includes: [name], keys: { code: [l1, l2] } }
const text = readFileSync(src, 'utf8').replace(/\/\/.*$/gm, '');
const sections = {};
const re = /xkb_symbols\s+"([^"]+)"\s*\{/g;
let m;
while ((m = re.exec(text))) {
  let i = re.lastIndex, depth = 1;
  while (depth && i < text.length) { if (text[i] === '{') depth++; else if (text[i] === '}') depth--; i++; }
  const body = text.slice(re.lastIndex, i - 1);
  const includes = [...body.matchAll(/include\s+"in\(([^)]+)\)"/g)].map(x => x[1]);
  const keys = {};
  for (const k of body.matchAll(/key\s+<([A-Z0-9]+)>\s*\{([^;]*)\}\s*;/g)) {
    const code = CODES[k[1]];
    if (!code) continue;
    // Drop type[...]="..." and symbols[GroupN]= so the first [ ... ] is the keysym list.
    const def = k[2].replace(/type(\[[^\]]*\])?\s*=\s*"[^"]*"\s*,?/g, '').replace(/symbols\[[^\]]*\]\s*=/g, '');
    const list = def.match(/\[([^\]]*)\]/);
    if (!list) continue;
    const lv = splitTop(list[1]).map(level);
    keys[code] = [lv[0] ?? null, lv[1] ?? null];
  }
  sections[m[1]] = { includes, keys };
}

function resolve(name, seen = new Set()) {
  const s = sections[name];
  if (!s) throw new Error(`no xkb_symbols "${name}" in ${src}`);
  if (seen.has(name)) return {};
  seen.add(name);
  const keys = {};
  for (const inc of s.includes) Object.assign(keys, resolve(inc, seen));
  for (const [code, [a, b]] of Object.entries(s.keys)) {
    const prev = keys[code] || [null, null];
    keys[code] = [a ?? prev[0], b ?? prev[1]];
  }
  return keys;
}

const order = Object.values(CODES);
const tables = {};
for (const [lang, v] of Object.entries(VARIANTS)) {
  const keys = resolve(v);
  tables[lang] = {};
  for (const code of order) if (keys[code] && (keys[code][0] || keys[code][1])) tables[lang][code] = [keys[code][0] || '', keys[code][1] || ''];
  console.log(`${lang} in(${v}): ${Object.keys(tables[lang]).length} keys`);
}
if (unknown.size) console.log('keysyms not mapped (left out):', [...unknown].join(' '));

const lit = (s) => JSON.stringify(s).replace(/[\u0080-\uFFFF]/g, c => c);
let js = '// Generated by tests/xkb-tables.mjs from xkb-data (Debian trixie, symbols/in). Do not edit: CI regenerates it\n'
  + '// and fails if this copy differs. code -> [no Shift, Shift].\n';
js += `export const XKB_VARIANTS = ${JSON.stringify(VARIANTS)};\n`;
js += 'export const XKB = {\n';
for (const [lang, t] of Object.entries(tables)) {
  js += `  ${lang}: {\n`;
  for (const [code, [a, b]] of Object.entries(t)) js += `    ${code}: [${lit(a)}, ${lit(b)}],\n`;
  js += '  },\n';
}
js += '};\n';
writeFileSync(dest, js);
console.log('wrote', dest);

// For information: where the app's own Hindi table (layouts.js) differs from xkb's in(deva).
const { INSCRIPT } = await import(new URL('../www/js/layouts.js', import.meta.url).href);
const cp = (s) => [...(s || '')].map(c => 'U+' + c.codePointAt(0).toString(16).toUpperCase()).join('+') || '-';
for (const code of order) {
  const a = INSCRIPT[code], b = tables.hi[code];
  for (const i of [0, 1]) if ((a?.[i] || '') !== (b?.[i] || '')) console.log(`hi ${i ? 'Shift+' : ''}${code}: app ${cp(a?.[i])}, xkb ${cp(b?.[i])}`);
}
