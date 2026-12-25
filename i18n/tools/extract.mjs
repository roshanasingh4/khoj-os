// Extract a component's in-code string tables into <outdir>/<locale>.json (the shared catalog format).
//   node i18n/tools/extract.mjs <outdir> <source>[:NAME] ...           write en.json and hi.json
//   node i18n/tools/extract.mjs --check <outdir> <source>[:NAME] ...   exit 1 if the catalogs differ from the sources
// NAME is a variable (`STRINGS = { en: {...}, hi: {...} }`, the default) or `addStrings` (`addStrings({ en, hi })`).
// The object must be a plain literal (no function calls inside). A .c source is read as the shell's C table, a .go
// source as NAME = map[string]map[string]string{...} (printf verbs become positional ICU arguments {0}, {1}).
// Several sources merge into one catalog (later sources win on a repeated key).
// Keys listed in en.json's "@staged" array are new keys not in the code yet (a fixed sentence the owner switches to):
// they are kept as they are in every locale file and never overwritten.
// Used while a component still keeps its strings in code: CI runs --check so the JSON never drifts.
import { readFileSync, writeFileSync, mkdirSync, existsSync } from 'node:fs';
import { join } from 'node:path';
import { parse, CODES } from '../../web/www/shared/i18n/i18n.js';

export function literal(src, name = 'STRINGS') {
  const m = new RegExp(name === 'addStrings' ? '\\baddStrings\\(\\s*\\{' : `\\b${name}\\s*=\\s*\\{`).exec(src);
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
  // Plain string constants the table uses (const OFFICE = 'office@school.example';) are declared first.
  const consts = [...src.matchAll(/^(?:export\s+)?const\s+([A-Za-z_$][\w$]*)\s*=\s*('(?:[^'\\\n]|\\.)*'|"(?:[^"\\\n]|\\.)*")\s*;?\s*$/gm)]
    .map(m => `const ${m[1]} = ${m[2]};`).join('\n');
  return new Function(`${consts}\nreturn (${src.slice(start, i + 1)});`)();
}

/** printf to ICU: "%d%%, about %s left" -> "{0}%, about {1} left". */
export function printfToICU(s) {
  let n = 0;
  return s.replace(/%%|%(?:\[(\d+)\])?[-+ 0#]*\d*(?:\.\d+)?(?:l|ll|z)?[sdiuxfgcvq]/g, (m, at) => {
    if (m === '%%') return '%';
    if (at) n = +at - 1;
    return `{${n++}}`;
  }).replace(/'(?=[{}])/g, "''");
}

const cstr = s => JSON.parse(s.replace(/\\'/g, "'"));
/** A C table: { "key", "en", "hi" }, entries and static const char *name_en[] / name_hi[] = { ... } arrays. */
export function cTable(src) {
  const out = { en: {}, hi: {} };
  const S = '"(?:[^"\\\\]|\\\\.)*"';
  const row = new RegExp(`\\{\\s*(${S})\\s*,\\s*(${S})\\s*,\\s*(${S})\\s*\\}`, 'g');
  for (const m of src.matchAll(row)) {
    const k = cstr(m[1]);
    out.en[k] = printfToICU(cstr(m[2]));
    out.hi[k] = printfToICU(cstr(m[3]));
  }
  const arr = new RegExp(`static\\s+const\\s+char\\s*\\*\\s*(\\w+)_(en|hi)\\s*\\[\\]\\s*=\\s*\\{([^}]*)\\}`, 'g');
  const arrays = {};
  for (const m of src.matchAll(arr)) (arrays[m[1]] ||= {})[m[2]] = [...m[3].matchAll(new RegExp(S, 'g'))].map(x => cstr(x[0]));
  for (const [name, by] of Object.entries(arrays)) {
    if (!by.en || !by.hi) continue;
    by.en.forEach((v, i) => { out.en[`${name}.${i}`] = v; out.hi[`${name}.${i}`] = by.hi[i]; });
  }
  return out;
}

/** A Go table: NAME = map[string]map[string]string{ "en": { "key": "value", ... }, "hi": { ... } }. */
export function goTable(src, name) {
  const start = src.search(new RegExp(`\\b${name}\\s*=\\s*map\\[string\\]map\\[string\\]string\\{`));
  if (start < 0) throw new Error(`no ${name} = map[string]map[string]string{ found`);
  const out = {};
  let loc = null;
  for (const line of src.slice(start).split('\n').slice(1)) {
    if (/^}/.test(line)) break;
    const open = /^\s*"(\w+)":\s*\{\s*$/.exec(line);
    if (open) { loc = open[1]; out[loc] ||= {}; continue; }
    const pair = /("(?:[^"\\]|\\.)*")\s*:\s*("(?:[^"\\]|\\.)*")\s*,?/g;
    const code = line.replace(/\/\/[^"]*$/, '');
    let rest = code, m;
    while (loc && (m = pair.exec(code))) { out[loc][JSON.parse(m[1])] = printfToICU(JSON.parse(m[2])); rest = rest.replace(m[0], ''); }
    if (loc && rest.trim() && !/^\s*},?\s*$/.test(rest)) throw new Error(`cannot read Go line: ${line}`);
  }
  return out;
}

export function catalogs(specs) {
  const merged = {};
  for (const spec of specs) {
    const [file, name = 'STRINGS'] = spec.split(':');
    const src = readFileSync(file, 'utf8');
    const table = file.endsWith('.c') ? cTable(src) : file.endsWith('.go') ? goTable(src, name) : literal(src, name);
    for (const [loc, dict] of Object.entries(table)) {
      if (!CODES.includes(loc)) continue;
      const d = (merged[loc] ||= {});
      for (const k of Object.keys(dict)) {
        if (typeof dict[k] !== 'string') continue;
        try { parse(dict[k]); } catch (e) { throw new Error(`${file}: ${loc} ${k}: ${e.message}`); }
        if (d[k] != null && d[k] !== dict[k]) console.error(`warning: ${file}: ${loc} ${k} differs from an earlier source; the later one is kept`);
        d[k] = dict[k];
      }
    }
  }
  return merged;
}

/** Text of <outdir>/<loc>.json: "@staged" keys (listed in en.json, not yet in the code) are kept from the file. */
export function render(outdir, merged) {
  const read = loc => { try { return JSON.parse(readFileSync(join(outdir, `${loc}.json`), 'utf8')); } catch { return {}; } };
  const staged = read('en')['@staged'] || [];
  const out = {};
  for (const [loc, d] of Object.entries(merged)) {
    const old = read(loc), o = {};
    if (staged.length && loc === 'en') o['@staged'] = staged;
    Object.assign(o, d);
    for (const k of staged) if (old[k] != null) o[k] = old[k];
    out[loc] = JSON.stringify(o, null, 2) + '\n';
  }
  return out;
}

const isMain = process.argv[1] && import.meta.url === new URL(`file://${process.argv[1]}`).href;
if (isMain) {
  const args = process.argv.slice(2);
  const check = args[0] === '--check';
  if (check) args.shift();
  // --all: every line of i18n/sources.tsv (what CI runs: node i18n/tools/extract.mjs --check --all).
  const jobs = args[0] === '--all'
    ? readFileSync(new URL('../sources.tsv', import.meta.url), 'utf8').split('\n').filter(l => l.trim() && l[0] !== '#')
      .map(l => { const [d, srcs = ''] = l.split('\t'); return [d, srcs.trim().split(/\s+/)]; })
    : [[args[0], args.slice(1)]];
  let bad = 0;
  for (const [outdir, specs] of jobs) bad += run(outdir, specs);
  process.exit(bad ? 1 : 0);
}

function run(outdir, specs) {
  const check = process.argv.includes('--check');
  const out = render(outdir, catalogs(specs));
  let bad = 0;
  for (const [loc, text] of Object.entries(out)) {
    const p = join(outdir, `${loc}.json`);
    if (check) {
      if (!existsSync(p) || readFileSync(p, 'utf8') !== text) { console.error(`::error file=${p}::${p} differs from ${specs.join(' ')}; run: node i18n/tools/extract.mjs ${outdir} ${specs.join(' ')}`); bad++; }
    } else { mkdirSync(outdir, { recursive: true }); writeFileSync(p, text); console.log(`wrote ${p}`); }
  }
  return bad;
}
