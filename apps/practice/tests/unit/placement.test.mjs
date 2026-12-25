// Placement with simulated students of known level: they must be placed within ±1 class level.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { loadGraph, prng } from './helpers.mjs';
import { makeItem, guessRate } from '../../www/js/engine/items.js';
import { startPlacement, nextPlacementSkill, recordPlacement, placementResult, initialStates, SCREEN } from '../../www/js/engine/placement.js';

const graph = loadGraph();
const level = theta => Math.min(graph.maxGrade, Math.floor(theta) + 1);

/** Run a placement. answer(skill, item) → true/false. */
function place(cls, answer) {
  let st = startPlacement(cls), k = 0;
  const asked = [];
  for (;;) {
    const sid = nextPlacementSkill(st, graph);
    if (!sid) break;
    const skill = graph.get(sid), item = makeItem(skill, 1000 + k++);
    const correct = answer(skill, item);
    asked.push(sid);
    st = recordPlacement(st, graph, { sid, correct, guess: guessRate(item) });
    assert.ok(k <= 30, 'placement ends');
  }
  return { st, result: placementResult(st, graph), asked };
}

test('the ASER screen comes first: 9 → 99 → subtraction → division, and stops at the first failed rung', () => {
  const all = place(8, () => true);
  assert.deepEqual(all.asked.slice(0, 8), SCREEN.flatMap(s => [s, s]));
  const none = place(5, () => false);
  assert.equal(none.asked[0], SCREEN[0]);
  assert.notEqual(none.asked[1], SCREEN[0], 'a failed rung ends the screen');
  assert.equal(none.result.workingClass, 1);
});

test('deterministic students (right exactly on skills below their level) are placed within ±1, always', () => {
  const misses = [];
  for (let theta = 0.2; theta < 8; theta += 0.25) {
    for (const cls of new Set([Math.min(8, level(theta)), Math.min(8, level(theta) + 2), 8])) {
      const { result } = place(cls, s => s.b < theta);
      if (Math.abs(result.workingClass - level(theta)) > 1) misses.push({ theta, cls, got: result });
    }
  }
  assert.deepEqual(misses, []);
});

test('noisy students (slips, guesses) are placed within ±1 at least 95% of the time', () => {
  const r = prng(42);
  let ok = 0, n = 0, items = 0;
  const bad = [];
  for (let i = 0; i < 600; i++) {
    const theta = 0.1 + r() * 7.8, lv = level(theta);
    const cls = Math.min(8, lv + Math.floor(r() * 4));
    const { result, asked } = place(cls, (s, item) => {
      const g = guessRate(item), p = g + (1 - g - 0.05) / (1 + Math.exp(-3 * (theta - s.b)));
      return r() < p;
    });
    n++; items += asked.length;
    if (Math.abs(result.workingClass - lv) <= 1) ok++; else bad.push({ theta: theta.toFixed(2), cls, got: result.workingClass });
  }
  const rate = ok / n;
  console.log(`placed within ±1: ${(100 * rate).toFixed(1)}%, mean ${(items / n).toFixed(1)} questions`, bad.slice(0, 10));
  assert.ok(rate >= 0.95, `only ${(100 * rate).toFixed(1)}% within ±1`);
  assert.ok(items / n <= 26);
});

test('starting skill states follow the placement: easy skills learnt, hard ones not, prerequisites respected', () => {
  const theta = 3.5;
  const { st } = place(5, s => s.b < theta);
  const states = initialStates(st, graph, '2026-06-01');
  for (const s of graph.skills) {
    const x = states.get(s.id);
    if (x.mastered) for (const p of s.prereqs) assert.ok(states.get(p).mastered, `${s.id} learnt but not ${p}`);
    if (s.b < 1.5) assert.ok(x.mastered, `${s.id} (b ${s.b.toFixed(2)}) should start learnt`);
    if (s.b > 5) assert.ok(!x.mastered, `${s.id} (b ${s.b.toFixed(2)}) should not start learnt`);
    if (x.mastered) assert.ok(x.placed && x.card.due > '2026-06-01', 'placed skills get reviews');
  }
});
