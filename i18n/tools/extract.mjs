// Extract a component's in-code string table into <outdir>/<locale>.json (the shared catalog format).
//   node i18n/tools/extract.mjs <source file> <outdir> [variable name, default STRINGS]
//   node i18n/tools/extract.mjs --check <source file> <outdir> [name]   exit 1 if the catalogs differ from the source
// The source must hold `NAME = { en: {...}, hi: {...} }` as a plain object literal (no function calls inside).
// Used while a component still keeps its strings in code: CI runs --check so the JSON never drifts.
import { readFileSync, writeFileSync, mkdirSync, existsSync } from 'node:fs';
import { join } from 'node:path';
import { parse, CODES } from '../../web/www/shared/i18n/i18n.js';

export function literal(src, name = 'STRINGS') {
  const m = new RegExp(`\\b${name}\\s*=\\s*\\{`).exec(src);
  if (!m) throw new Error(`no ${name} = { ... } found`);
  let i = m.index + m[0].length - 1, depth = 0, q = null;
  const start = i;
  for (; i < src.length; i++) {
    const c = src[i];
    if (q) { if (c === '\\') i++; else if (c === q) q = null; continue; }
    if (c === '"' || c === "'" || c === '`') q = c;
    else if (c === '/' && src[i + 1] === '/') i = src.indexOf('\n', i);
    else if (c === '/' && src[i + 1] === '*') i = src.indexOf('*/', i) + 1;
    else if (c === '{') depth++;
    else if (c === '}' && --depth === 0) break;
  }
  // eslint-disable-next-line no-new-func
  return new Function(`return (${src.slice(start, i + 1)});`)();
}

export function catalogs(file, name) {
  const table = literal(readFileSync(file, 'utf8'), name);
  const out = {};
  for (const [loc, dict] of Object.entries(table)) {
    if (!CODES.includes(loc)) continue;
    const d = {};
    for (const k of Object.keys(dict)) {
      if (typeof dict[k] !== 'string') continue;
      parse(dict[k]); // throws on text that is not valid ICU
      d[k] = dict[k];
    }
    out[loc] = JSON.stringify(d, null, 2) + '\n';
  }
  return out;
}

const isMain = process.argv[1] && import.meta.url === new URL(`file://${process.argv[1]}`).href;
if (isMain) {
  const args = process.argv.slice(2);
  const check = args[0] === '--check';
  if (check) args.shift();
  const [file, outdir, name] = args;
  const out = catalogs(file, name);
  let bad = 0;
  for (const [loc, text] of Object.entries(out)) {
    const p = join(outdir, `${loc}.json`);
    if (check) {
      if (!existsSync(p) || readFileSync(p, 'utf8') !== text) { console.error(`${p} differs from ${file}; run: node i18n/tools/extract.mjs ${file} ${outdir}${name ? ' ' + name : ''}`); bad++; }
    } else { mkdirSync(outdir, { recursive: true }); writeFileSync(p, text); console.log(`wrote ${p}`); }
  }
  process.exit(bad ? 1 : 0);
}
