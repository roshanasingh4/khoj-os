// The daily session planner: frontier skills, spaced review, the "My class" track, stepping back when stuck,
// and simulated students learning over a month.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { loadGraph, prng } from './helpers.mjs';
import { newSkillState, applyAnswer, addDays } from '../../www/js/engine/mastery.js';
import { newSession, planNext, recordInSession, frontier, sessionOver } from '../../www/js/engine/session.js';
import { makeItem, guessRate } from '../../www/js/engine/items.js';

const graph = loadGraph();
const D0 = '2026-06-01';
function statesAt(theta) {
  const m = new Map();
  for (const id of graph.order) {
    const s = graph.get(id), st = newSkillState(id, 0.2);
    if (s.b < theta && s.prereqs.every(p => m.get(p).mastered)) Object.assign(st, { mastered: true, placed: true, masteredOn: D0, p: 0.97, card: { s: 10, d: 5, last: D0, due: addDays(D0, 30), reps: 1, lapses: 0 } });
    m.set(id, st);
  }
  return m;
}

test('a student behind their class mostly gets frontier skills, with some review and some class work', () => {
  const states = statesAt(2.4);
  for (const st of [...states.values()].filter(s => s.mastered).slice(0, 5)) st.card.due = D0;   // five reviews due
  const s = newSession({ day: D0 }), counts = { learn: 0, review: 0, grade: 0, step: 0 };
  const fr = new Set(frontier(graph, states).map(x => x.id));
  for (let i = 0; i < 20; i++) {
    const p = planNext(graph, states, s, 6, D0);
    counts[p.bucket]++;
    if (p.bucket === 'learn') assert.ok(fr.has(p.sid), `${p.sid} is on the frontier`);
    if (p.bucket === 'grade') assert.equal(graph.get(p.sid).grade, 6);
    recordInSession(graph, states, s, { sid: p.sid, bucket: p.bucket, correct: true, event: null });
  }
  assert.ok(counts.learn >= 10, JSON.stringify(counts));
  assert.ok(counts.review >= 4, JSON.stringify(counts));
  assert.ok(counts.grade >= 1, JSON.stringify(counts));
});

test('the "My class" track practises the enrolled class', () => {
  const states = statesAt(2.4), s = newSession({ day: D0, track: 'class' });
  let grade = 0;
  for (let i = 0; i < 20; i++) {
    const p = planNext(graph, states, s, 6, D0);
    if (p.bucket === 'grade') grade++;
    recordInSession(graph, states, s, { sid: p.sid, bucket: p.bucket, correct: true, event: null });
  }
  assert.ok(grade >= 12, `${grade} of 20 from Class 6`);
});

test('two wrong answers in a row step back to an unlearnt prerequisite, then return', () => {
  const states = statesAt(2.4), s = newSession({ day: D0 });
  let p = planNext(graph, states, s, 3, D0);
  while (p.bucket !== 'learn' && p.bucket !== 'grade') { recordInSession(graph, states, s, { ...p, correct: true }); p = planNext(graph, states, s, 3, D0); }
  // Make the chosen skill's prerequisites look shaky, and answer it wrong twice.
  const target = p.sid;
  for (const q of graph.get(target).prereqs) states.get(q).p = 0.7;
  for (let i = 0; i < 2; i++) {
    const st = applyAnswer(states.get(target), { correct: false, day: D0 }).state;
    states.set(target, st);
    recordInSession(graph, states, s, { sid: target, bucket: p.bucket, correct: false, event: null });
  }
  const step = planNext(graph, states, s, 3, D0);
  assert.equal(step.bucket, 'step');
  assert.ok(graph.ancestors(target).has(step.sid), `${step.sid} comes before ${target}`);
  for (let i = 0; i < 3; i++) { const q = planNext(graph, states, s, 3, D0); assert.equal(q.bucket, 'step'); recordInSession(graph, states, s, { ...q, correct: true }); }
  assert.notEqual(planNext(graph, states, s, 3, D0).bucket, 'step');
});

test('sessions end on active time', () => {
  const s = newSession({ day: D0, minutes: 15 });
  assert.ok(!sessionOver(s));
  s.active = 15 * 60;
  assert.ok(sessionOver(s));
});

test('simulated students learn over 30 days of practice, and nothing breaks', () => {
  const r = prng(7);
  for (const start of [0.5, 2.2, 4.6]) {
    let theta = start;
    const states = statesAt(start);
    const before = [...states.values()].filter(s => s.mastered).length;
    let day = D0;
    for (let d = 0; d < 30; d++) {
      const s = newSession({ day, minutes: 15 });
      for (let i = 0; i < 25; i++) {
        const p = planNext(graph, states, s, 6, day);
        if (!p) break;
        const skill = graph.get(p.sid), item = makeItem(skill, d * 100 + i);
        const g = guessRate(item);
        const correct = r() < g + (1 - g - 0.05) / (1 + Math.exp(-3 * (theta + 0.3 - skill.b)));
        const { state, event } = applyAnswer(states.get(p.sid), { correct, day, guess: g, review: p.bucket === 'review' });
        states.set(p.sid, state);
        recordInSession(graph, states, s, { ...p, correct, event });
        if (correct && p.bucket === 'learn') theta += 0.004;   // practice on the frontier moves the student on
      }
      day = addDays(day, 1);
    }
    const after = [...states.values()].filter(s => s.mastered).length;
    assert.ok(after > before + 3, `start ${start}: ${before} → ${after} skills`);
  }
});
