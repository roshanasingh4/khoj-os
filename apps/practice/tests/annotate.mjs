// Turns failing unit tests in a `node --test` spec log into GitHub annotations (at most 10), so failures show on the
// run page. Usage: node annotate.mjs unit.log
import { readFileSync } from 'node:fs';

const lines = readFileSync(process.argv[2], 'utf8').split('\n');
const start = lines.findIndex(l => /failing tests:/.test(l));
const out = [];
for (let i = Math.max(0, start); i < lines.length && out.length < 10; i++) {
  const m = /^\s*✖ (.+?)(?: \([\d.]+m?s\))?$/.exec(lines[i]);
  if (!m) continue;
  const detail = [];
  for (let j = i + 1; j < Math.min(lines.length, i + 12); j++) {
    if (/^\s*✖ /.test(lines[j])) break;
    const t = lines[j].trim();
    if (t && !/^at |^\{|^\}|^code:|^generatedMessage|^operator|^actual|^expected/.test(t)) detail.push(t);
    if (detail.length >= 3) break;
  }
  const msg = `${m[1]}: ${detail.join(' | ')}`.replace(/%/g, '%25').replace(/\r?\n/g, ' ').slice(0, 900);
  if (!out.includes(msg)) out.push(msg);
}
for (const m of out) console.log(`::error title=unit test::${m}`);
for (const l of lines) if (/placed within|^ℹ (tests|pass|fail) /.test(l)) console.log(`::notice title=unit::${l.trim().slice(0, 600)}`);
