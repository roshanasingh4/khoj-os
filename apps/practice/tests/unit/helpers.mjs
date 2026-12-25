// Test helpers: the skill graph from skills/*.json, as the prebuild merges it.
import { readFileSync, readdirSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { buildGraph } from '../../www/js/engine/graph.js';
import { Frac } from '../../www/js/engine/num.js';

export const APP = join(dirname(fileURLToPath(import.meta.url)), '..', '..');
const ORDER = ['number', 'addsub', 'muldiv', 'factors', 'fractions', 'decimals', 'percent', 'integers', 'algebra', 'geometry', 'measure', 'data'];

export function loadData() {
  const files = readdirSync(join(APP, 'skills')).filter(f => f.endsWith('.json'))
    .sort((a, b) => ORDER.indexOf(a.slice(0, -5)) - ORDER.indexOf(b.slice(0, -5)));
  return { strands: files.map(f => {
    const d = JSON.parse(readFileSync(join(APP, 'skills', f), 'utf8'));
    return { id: d.strand, name: d.name, home: d.home, skills: d.skills };
  }) };
}
export const loadGraph = () => buildGraph(loadData());

/** A response that must be marked wrong. */
export function wrongOf(spec) {
  switch (spec.kind) {
    case 'choice': return (spec.value + 1) % spec.n;
    case 'multi': return Object.fromEntries(spec.parts.map(p => [p.key, String(wrongOf(p.spec))]));
    case 'int': case 'pct': return String(Number(spec.value) + 1);
    case 'num': case 'frac': return Frac.of(spec.value).add(new Frac(1)).toString();
    case 'time': return `${(spec.h % 12) + 1}:${String(spec.m).padStart(2, '0')}`;
    case 'ratio': return `${spec.value[0] + 1}:${spec.value[1]}`;
    case 'expr': return `${spec.value}+1`;
  }
  throw new Error('kind ' + spec.kind);
}

/** Seeded random numbers for simulations. */
export function prng(seed) {
  let a = seed >>> 0;
  return () => { a = (a + 0x6D2B79F5) >>> 0; let t = a; t = Math.imul(t ^ (t >>> 15), t | 1); t ^= t + Math.imul(t ^ (t >>> 7), t | 61); return ((t ^ (t >>> 14)) >>> 0) / 4294967296; };
}
