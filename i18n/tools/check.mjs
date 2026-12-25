// Catalog checks for every <component>/i18n/ folder (docs/i18n.md, "CI").
//   node i18n/tools/check.mjs            fails (exit 1) on: no en.json, keys missing from hi, keys en lacks, bad ICU,
//                                        placeholder mismatches, keys used in code but missing from en or hi
// Writes a coverage table for mr, bn, ta, te, gu, kn to $GITHUB_STEP_SUMMARY (or stdout). Coverage never fails.
import { readFileSync, readdirSync, statSync, appendFileSync, existsSync } from 'node:fs';
import { join, dirname, relative, sep } from 'node:path';
import { execFileSync } from 'node:child_process';
import { CODES, REQUIRED, LANGUAGES, parse, placeholders } from '../../web/www/shared/i18n/i18n.js';

const root = new URL('../../', import.meta.url).pathname;
const OPTIONAL = CODES.filter(c => !REQUIRED.includes(c));
const SKIP = [/^i18n\/c\/testdata\//, /node_modules\//];
const errors = [];
const warn = [];
const err = (file, msg) => errors.push(`::error file=${file}::${msg}`);

const files = execFileSync('git', ['ls-files', '-co', '--exclude-standard', '*/i18n/*.json', 'i18n/*.json'], { cwd: root, encoding: 'utf8' })
  .split('\n').filter(f => /(^|\/)i18n\/[a-z]{2}\.json$/.test(f) && existsSync(join(root, f)) && !SKIP.some(r => r.test(f)));
const dirs = [...new Set(files.map(f => dirname(f)))].sort();

const read = f => {
  try { return JSON.parse(readFileSync(join(root, f), 'utf8')); } catch (e) { err(f, `not valid JSON: ${e.message}`); return null; }
};
const msgs = j => Object.fromEntries(Object.entries(j || {}).filter(([k]) => k[0] !== '@'));
// Placeholders match by name: a translation may use a plural or select where English has a plain {n} (and back).
const sig = m => { try { return [...placeholders(m).keys()].sort().join(', '); } catch { return null; } };

// Keys used in code: data-i18n="k", data-i18n-attr="attr:k", and t('a.b') / T("a.b") / tr("a.b") with a literal
// dotted key. Keys built at run time ("day." + d) cannot be seen and are not checked.
const KEY = /^[a-z][A-Za-z0-9_-]*(\.[A-Za-z0-9_-]+)+$/;
function usedKeys(dir) {
  const out = new Map();
  const walk = d => {
    for (const name of readdirSync(d)) {
      const p = join(d, name);
      if (name === 'node_modules' || name === 'i18n' || name.startsWith('.') || /tests?(-|$)/.test(name)) continue;
      const st = statSync(p);
      if (st.isDirectory()) { walk(p); continue; }
      if (!/\.(js|mjs|html|go|c|tmpl)$/.test(name) || /_test\.go$|\.spec\.js$/.test(name) || st.size > 400_000) continue;
      const src = readFileSync(p, 'utf8');
      const add = k => { if (KEY.test(k) && !out.has(k)) out.set(k, relative(root, p)); };
      for (const m of src.matchAll(/data-i18n="([^"$]+)"/g)) add(m[1]);
      for (const m of src.matchAll(/data-i18n-attr="([^"$]+)"/g)) for (const pair of m[1].split(/[,;]/)) add((pair.split(':')[1] || '').trim());
      for (const m of src.matchAll(/(?:^|[^\w.])(?:t|T|tr|\.T)\(\s*(?:[a-z]+\s*,\s*)?["'`]([^"'`$]+)["'`]\s*[,)]/g)) add(m[1]);
      for (const m of src.matchAll(/\{\{\s*\.T\s+"([^"]+)"/g)) add(m[1]);
    }
  };
  walk(dir);
  return out;
}
const shared = msgs(read('web/www/shared/i18n/en.json'));

// Counts: {n} and {count} must sit in a plural, and a name English pluralises must be a plural (or select) in the
// translation too, or 1 reads as a plural ("1 tries"). Fails when hi leaves plain what en pluralises; everything else
// is a warning and a count in the job summary ({n} is also used for "Class {n}" and "Step {n}", which are fine).
const COUNT = new Set(['n', 'count']);
const counts = [];
function kindsOf(msg) { try { return placeholders(msg); } catch { return new Map(); } }
function countCheck(file, loc, key, msg, enMsg) {
  const mine = kindsOf(msg), en = enMsg != null && loc !== 'en' ? kindsOf(enMsg) : new Map();
  for (const [name, kinds] of mine) {
    const counted = kinds.has('plural') || kinds.has('select');
    const enPlural = en.get(name)?.has('plural');
    if (counted || !kinds.has('arg')) continue;
    if (enPlural && !COUNT.has(name) && [...mine.values()].some(k => k.has('plural'))) continue; // the count moved to another word
    if (COUNT.has(name) || enPlural) {
      const m = `${key}: {${name}} is a count outside a plural; write {${name}, plural, one {...} other {...}}${enPlural ? ' as en does' : ''}`;
      if (REQUIRED.includes(loc) && enPlural) err(file, m); else { warn.push(`::warning file=${file}::${m}`); counts.push([file, key, name]); }
    }
  }
}

const coverage = [];
for (const dir of dirs) {
  const en = read(`${dir}/en.json`);
  if (!en) { err(`${dir}/en.json`, `${dir} has catalogs but no en.json`); continue; }
  const E = msgs(en);
  const enSig = {};
  for (const [k, v] of Object.entries(E)) {
    if (typeof v !== 'string') { err(`${dir}/en.json`, `${k}: value must be a string`); continue; }
    try { parse(v); enSig[k] = sig(v); countCheck(`${dir}/en.json`, 'en', k, v, null); } catch (e) { err(`${dir}/en.json`, `${k}: ${e.message}`); }
  }
  const row = { dir, total: Object.keys(E).length };
  for (const loc of CODES.filter(c => c !== 'en')) {
    const f = `${dir}/${loc}.json`;
    const j = existsSync(join(root, f)) ? read(f) : null;
    const L = msgs(j);
    if (!j && REQUIRED.includes(loc)) err(f, `${dir} has no ${loc}.json (required)`);
    let done = 0;
    for (const [k, v] of Object.entries(L)) {
      if (!(k in E)) { err(f, `${k}: not in en.json (a typo, or a removed string)`); continue; }
      if (typeof v !== 'string') { err(f, `${k}: value must be a string`); continue; }
      try { parse(v); } catch (e) { err(f, `${k}: ${e.message}`); continue; }
      countCheck(f, loc, k, v, E[k]);
      const s = sig(v);
      if (enSig[k] != null && s !== enSig[k]) err(f, `${k}: placeholders {${s}} do not match en {${enSig[k]}}`);
      else if (v.trim()) done++;
    }
    if (REQUIRED.includes(loc) && j) {
      const missing = Object.keys(E).filter(k => !(k in L));
      if (missing.length) err(f, `${missing.length} keys missing from ${loc}: ${missing.slice(0, 20).join(', ')}${missing.length > 20 ? ', ...' : ''}`);
    }
    row[loc] = j ? done : null;
  }
  coverage.push(row);
}

// Keys the code uses must exist in en and hi of a catalog that covers the file: the catalog of the nearest folder
// above it that has an i18n/ folder (or SCAN below), or the shared runtime's, which every web screen has.
const SCAN = { 'web/www/guardian': 'web/www/setup/i18n', 'web/www/blocked': 'web/www/setup/i18n' };
const sharedHi = msgs(read('web/www/shared/i18n/hi.json'));
const cache = {};
const cat = d => (cache[d] ||= { en: msgs(read(`${d}/en.json`)), hi: msgs(read(`${d}/hi.json`)) });
for (const dir of dirs) {
  const comp = dir.replace(/\/i18n$/, '');
  for (const [k, where] of usedKeys(join(root, comp))) {
    let owner = null;
    for (let d = dirname(where); d !== '.' && d !== '/'; d = dirname(d)) {
      if (SCAN[d]) { owner = SCAN[d]; break; }
      if (dirs.includes(`${d}/i18n`)) { owner = `${d}/i18n`; break; }
    }
    if (owner !== dir) continue; // another catalog's file; checked in its own pass
    const c = cat(dir);
    if (k in shared) { if (!(k in sharedHi)) err(where, `${k}: missing from web/www/shared/i18n/hi.json`); continue; }
    if (!(k in c.en)) err(where, `${k}: used here but missing from ${dir}/en.json`);
    else if (!(k in c.hi)) err(where, `${k}: used here but missing from ${dir}/hi.json`);
  }
}
for (const [d, owner] of Object.entries(SCAN)) {
  if (!dirs.includes(owner)) continue;
  const c = cat(owner);
  for (const [k, where] of usedKeys(join(root, d))) {
    if (k in shared) continue;
    if (!(k in c.en)) err(where, `${k}: used here but missing from ${owner}/en.json`);
    else if (!(k in c.hi)) err(where, `${k}: used here but missing from ${owner}/hi.json`);
  }
}

// Summary
const pct = (n, t) => (n == null ? '–' : `${n}/${t} (${t ? Math.floor((100 * n) / t) : 100}%)`);
const name = c => LANGUAGES.find(l => l.code === c).name;
let md = `## Translation coverage\n\nen and hi must be complete (the run fails otherwise). The other six are reported only.\n\n`;
md += `| Catalog | Keys | ${OPTIONAL.map(c => `${c} ${name(c)}`).join(' | ')} |\n|---|---|${OPTIONAL.map(() => '---').join('|')}|\n`;
const totals = Object.fromEntries(OPTIONAL.map(c => [c, 0]));
let all = 0;
for (const r of coverage) {
  md += `| \`${r.dir}\` | ${r.total} | ${OPTIONAL.map(c => pct(r[c], r.total)).join(' | ')} |\n`;
  all += r.total;
  for (const c of OPTIONAL) totals[c] += r[c] || 0;
}
md += `| **All** | ${all} | ${OPTIONAL.map(c => `**${pct(totals[c], all)}**`).join(' | ')} |\n`;
if (counts.length) {
  const by = {};
  for (const [f] of counts) by[f] = (by[f] || 0) + 1;
  md += `\n### Counts outside a plural (warnings)\n\n\`{n}\`/\`{count}\` as plain text, or a name en pluralises left plain. Fine for "Class {n}"; a count needs \`{n, plural, ...}\`.\n\n| File | Keys |\n|---|---|\n`;
  for (const [f, n] of Object.entries(by).sort()) md += `| \`${f}\` | ${n} |\n`;
}
if (errors.length) md += `\n**${errors.length} problems** (see the log).\n`;
if (process.env.GITHUB_STEP_SUMMARY) appendFileSync(process.env.GITHUB_STEP_SUMMARY, md + '\n');
else console.log(md);
for (const w of warn) console.log(w);
for (const e of errors) console.log(e);
console.log(`${dirs.length} catalogs, ${errors.length} problems`);
process.exit(errors.length ? 1 : 0);
void sep;
