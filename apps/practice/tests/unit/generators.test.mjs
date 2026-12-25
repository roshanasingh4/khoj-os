// Every skill's generator, over many seeds: complete bilingual items, worked hints and steps, the canonical answer
// is accepted, a wrong answer is refused, and the same seed always gives the same item.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { loadGraph, wrongOf } from './helpers.mjs';
import { makeItem } from '../../www/js/engine/items.js';
import { check, canonicalResponse } from '../../www/js/engine/answer.js';
import { renderVisual } from '../../www/js/engine/visual.js';

const graph = loadGraph();
const SEEDS = Number(process.env.SEEDS || 300);
const BAD = /undefined|NaN|\[object|Infinity|null/;
const DEVANAGARI = /[\u0900-\u097F]/;

function texts(item) {
  const out = [];
  const add = (v, where) => {
    if (v == null) return;
    if (typeof v === 'string') out.push([where, v]);
    else { out.push([where + '.en', v.en]); out.push([where + '.hi', v.hi]); }
  };
  add(item.prompt, 'prompt'); add(item.big, 'big');
  (item.choices ?? []).forEach((c, i) => add(c, 'choice' + i));
  (item.hints ?? []).forEach((c, i) => add(c, 'hint' + i));
  (item.steps ?? []).forEach((c, i) => add(c, 'step' + i));
  add(item.answer.display, 'display');
  return out;
}

test('the skill graph has 120+ skills, densest in Classes 1-5 and fractions, decimals and percentages', () => {
  assert.ok(graph.skills.length >= 120, `${graph.skills.length} skills`);
  const fdp = graph.skills.filter(s => ['F', 'D', 'P'].includes(s.strand)).length;
  assert.ok(fdp >= 40, `${fdp} fraction/decimal/percent skills`);
  for (let g = 1; g <= 8; g++) assert.ok(graph.skills.filter(s => s.grade === g).length >= 10, `class ${g}`);
  for (const s of graph.skills) {
    assert.ok(s.ncert?.length, `${s.id} has a textbook chapter`);
    assert.ok(s.b >= s.grade - 1 && s.b < s.grade, `${s.id} difficulty in its class band`);
  }
});

for (const skill of graph.skills) {
  test(`generator ${skill.gen} for ${skill.id}`, () => {
    const seen = new Set();
    for (let seed = 1; seed <= SEEDS; seed++) {
      const item = makeItem(skill, seed);
      const where = `${skill.id} seed ${seed}`;
      assert.ok(item.prompt?.en && item.prompt?.hi, `${where}: prompt in both languages`);
      assert.ok(DEVANAGARI.test(item.prompt.hi) || !/[a-z]{4}/i.test(item.prompt.en), `${where}: Hindi prompt is Hindi`);
      assert.ok(item.hints?.length >= 1, `${where}: at least one hint`);
      assert.ok(item.steps?.length >= 1, `${where}: worked steps`);
      for (const [w, s] of texts(item)) {
        assert.equal(typeof s, 'string', `${where}: ${w} is text`);
        assert.ok(s.length > 0, `${where}: ${w} is empty`);
        assert.ok(!BAD.test(s), `${where}: ${w} = ${s}`);
      }
      const spec = item.answer;
      if (spec.kind === 'choice') {
        assert.ok(spec.n >= 2 && spec.n === item.choices.length, `${where}: choices`);
        assert.ok(spec.value >= 0 && spec.value < spec.n, `${where}: answer index`);
        assert.equal(new Set(item.choices.map(c => c.en)).size, item.choices.length, `${where}: distinct choices`);
      }
      const right = check(spec, canonicalResponse(spec));
      assert.equal(right.status, 'right', `${where}: canonical answer ${JSON.stringify(canonicalResponse(spec))} → ${JSON.stringify(right)} (${item.big ?? item.prompt.en})`);
      const wrong = check(spec, wrongOf(spec));
      assert.equal(wrong.status, 'wrong', `${where}: wrong answer ${JSON.stringify(wrongOf(spec))} → ${wrong.status}`);
      assert.equal(check(spec, spec.kind === 'choice' ? null : '').status, 'retry', `${where}: empty answer is retry`);
      if (item.visual) {
        for (const lang of ['en', 'hi']) {
          const svg = renderVisual(item.visual, lang);
          assert.ok(svg.startsWith('<svg'), `${where}: visual ${item.visual.type} drawn`);
          assert.ok(!/NaN|undefined/.test(svg), `${where}: visual ${item.visual.type} has NaN/undefined`);
        }
      }
      assert.deepEqual(JSON.parse(JSON.stringify(makeItem(skill, seed))), JSON.parse(JSON.stringify(item)), `${where}: deterministic`);
      seen.add(JSON.stringify([item.prompt, item.big, item.visual, item.choices, spec.display]));
    }
    assert.ok(seen.size >= Math.min(5, SEEDS), `${skill.id}: only ${seen.size} different items`);
  });
}
