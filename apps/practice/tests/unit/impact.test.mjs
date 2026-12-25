// School impact totals (docs/contracts.md, "Impact reports"): class totals only, the weekly cap, terms, checkpoints.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { loadGraph } from './helpers.mjs';
import { makeItem, guessRate } from '../../www/js/engine/items.js';
import { startPlacement, nextPlacementSkill, recordPlacement, placementResult } from '../../www/js/engine/placement.js';
import { addDays } from '../../www/js/engine/mastery.js';
import { termOf, weekStart, cappedMinutes, checkpointLevels, addCheckpoint, dayTotals, handoffDays, AREAS, AREA_NAMES, WEEK_CAP } from '../../www/js/engine/impact.js';

const graph = loadGraph();

function place(cls, answer) {
  let st = startPlacement(cls), k = 0;
  for (;;) {
    const sid = nextPlacementSkill(st, graph);
    if (!sid) break;
    const skill = graph.get(sid), item = makeItem(skill, 500 + k++);
    st = recordPlacement(st, graph, { sid, correct: answer(skill), guess: guessRate(item) });
  }
  return st;
}

test('terms are fixed: T1 Apr–Jul, T2 Aug–Nov, T3 Dec–Mar (across the new year)', () => {
  assert.equal(termOf('2026-04-01'), '2026-27-T1');
  assert.equal(termOf('2026-07-31'), '2026-27-T1');
  assert.equal(termOf('2026-08-01'), '2026-27-T2');
  assert.equal(termOf('2026-11-30'), '2026-27-T2');
  assert.equal(termOf('2026-12-01'), '2026-27-T3');
  assert.equal(termOf('2027-01-15'), '2026-27-T3');
  assert.equal(termOf('2027-03-31'), '2026-27-T3');
  assert.equal(termOf('2027-04-01'), '2027-28-T1');
  assert.equal(termOf('2099-12-31'), '2099-00-T3');
});

test('ISO weeks start on Monday', () => {
  assert.equal(weekStart('2026-12-25'), '2026-12-21');   // Friday
  assert.equal(weekStart('2026-12-21'), '2026-12-21');   // Monday
  assert.equal(weekStart('2026-12-27'), '2026-12-21');   // Sunday
  assert.equal(weekStart('2027-01-01'), '2026-12-28');   // across the year
});

test('minutes are capped at 120 per profile per ISO week, earlier days first, and the cap resets on Monday', () => {
  const raw = new Map([['2026-12-21', 100], ['2026-12-22', 50], ['2026-12-23', 30], ['2026-12-28', 200]]);
  assert.equal(cappedMinutes(raw, '2026-12-21'), 100);
  assert.equal(cappedMinutes(raw, '2026-12-22'), 20);
  assert.equal(cappedMinutes(raw, '2026-12-23'), 0);
  assert.equal(cappedMinutes(raw, '2026-12-24'), 0);
  assert.equal(cappedMinutes(raw, '2026-12-28'), WEEK_CAP);
  let week = 0;
  for (let d = '2026-12-21'; d <= '2026-12-27'; d = addDays(d, 1)) week += cappedMinutes(raw, d);
  assert.equal(week, WEEK_CAP);
});

const DAY = '2026-12-25';
const profiles = [
  { id: 'p1', name: 'Asha', cls: 6 },
  { id: 'p2', name: 'Ravi', cls: 6, counted: true },
  { id: 'p3', name: 'Meena', cls: 6, counted: false },       // the guardian said no
  { id: 'p4', name: 'Kiran', cls: 3 },
];
const daily = [
  { pid: 'p1', date: DAY, seconds: 20 * 60 + 59, items: 30, right: 25, mastered: 1, sessions: 1 },
  { pid: 'p1', date: '2026-12-21', seconds: 110 * 60, items: 90, right: 80, mastered: 2, sessions: 3 },
  { pid: 'p3', date: DAY, seconds: 40 * 60, items: 50, right: 45, mastered: 3, sessions: 2 },
  { pid: 'p4', date: DAY, seconds: 15 * 60, items: 20, right: 10, mastered: 0, sessions: 1 },
];

test('day totals: one entry per class, counted profiles only, capped minutes, sorted by class', () => {
  const { practice, checkpoints } = dayTotals(DAY, profiles, daily);
  assert.deepEqual(practice, [
    { grade: 3, profiles: 1, active: 1, minutes: 15, items: 20, mastered: 0 },
    // p1: 110 on Monday, 20 today, capped at 120 → 10. p2 did not practise. p3 is not counted.
    { grade: 6, profiles: 2, active: 1, minutes: 10, items: 30, mastered: 1 },
  ]);
  assert.deepEqual(checkpoints, []);
  // Field order is the contract's (the agent signs what it is given, in this order).
  assert.deepEqual(Object.keys(practice[0]), ['grade', 'profiles', 'active', 'minutes', 'items', 'mastered']);
});

test('a day with no practice still has its record, with the counted profiles and no activity', () => {
  const { practice } = dayTotals('2026-12-24', profiles, daily);
  assert.deepEqual(practice, [
    { grade: 3, profiles: 1, active: 0, minutes: 0, items: 0, mastered: 0 },
    { grade: 6, profiles: 2, active: 0, minutes: 0, items: 0, mastered: 0 },
  ]);
  assert.deepEqual(dayTotals(DAY, [], []), { practice: [], checkpoints: [] });
});

test('a deleted or not-counted profile drops out of the totals', () => {
  const without = dayTotals(DAY, profiles.filter(p => p.id !== 'p4'), daily.filter(r => r.pid !== 'p4'));
  assert.deepEqual(without.practice.map(p => p.grade), [6]);
  const none = dayTotals(DAY, profiles.map(p => ({ ...p, counted: false })), daily);
  assert.deepEqual(none.practice, []);
});

test('nothing about one student leaves: no ids, names, answers or skills in what is handed on', () => {
  const cps = new Map([['p1', [{ term: '2026-27-T3', date: DAY, grade: 6, levels: { overall: 4, number: 5, fractions: 3, measure: 4, algebra: 1 }, baseline: null }]]]);
  const days = handoffDays(DAY, profiles, daily, cps, 7);
  assert.equal(days.length, 7);
  assert.deepEqual(days.map(d => d.date), Array.from({ length: 7 }, (_, i) => addDays(DAY, i - 6)));
  const text = JSON.stringify(days);
  for (const bad of ['p1', 'p2', 'Asha', 'Ravi', 'Meena', 'Kiran', 'right', 'sessions', 'seconds', 'sid', 'pid', 'name', 'term"']) {
    assert.ok(!text.includes(bad), `${bad} must not be handed on`);
  }
  const allowed = { day: ['date', 'practice', 'checkpoints'], practice: ['grade', 'profiles', 'active', 'minutes', 'items', 'mastered'], checkpoints: ['grade', 'area', 'baseline', 'level', 'count'] };
  for (const d of days) {
    assert.deepEqual(Object.keys(d), allowed.day);
    for (const p of d.practice) assert.deepEqual(Object.keys(p), allowed.practice);
    for (const c of d.checkpoints) assert.deepEqual(Object.keys(c), allowed.checkpoints);
  }
});

test('the record ranges hold (impact/record Check): grades 1–12, active ≤ profiles, minutes ≤ 1440 × profiles', () => {
  const many = Array.from({ length: 40 }, (_, i) => ({ id: 'q' + i, cls: 1 + (i % 12) }));
  const lots = many.map(p => ({ pid: p.id, date: DAY, seconds: 1440 * 60, items: 5000, mastered: 20 }));
  const { practice } = dayTotals(DAY, many.concat([{ id: 'bad', cls: 0 }, { id: 'bad2', cls: 13 }, { id: 'bad3' }]), lots);
  assert.equal(practice.length, 12);
  for (const p of practice) {
    assert.ok(p.grade >= 1 && p.grade <= 12);
    assert.ok(p.active <= p.profiles && p.profiles <= 500);
    assert.ok(p.minutes <= WEEK_CAP * p.profiles && p.minutes <= 1440 * p.profiles);
  }
});

test('checkpoint levels come from the test alone: 0 to 8, one per area, ⌊θ⌋ overall', () => {
  const top = place(8, () => true), none = place(5, () => false);
  const hi = checkpointLevels(top, graph, DAY), lo = checkpointLevels(none, graph, DAY);
  assert.deepEqual(Object.keys(hi), AREA_NAMES);
  for (const lv of [hi, lo]) for (const a of AREA_NAMES) assert.ok(Number.isInteger(lv[a]) && lv[a] >= 0 && lv[a] <= 8, `${a} ${lv[a]}`);
  assert.equal(hi.overall, Math.min(8, Math.floor(placementResult(top, graph).theta)));
  assert.equal(lo.overall, 0);
  assert.ok(hi.overall >= 6, 'a student who gets everything right is placed high');
  assert.ok(hi.number >= lo.number && hi.fractions >= lo.fractions);
  assert.equal(lo.number, 0, 'a student who gets nothing right has not finished Class 1 number work');
  // A student who knows the work up to Class 3 and nothing above it.
  const three = checkpointLevels(place(5, s => s.grade <= 3), graph, DAY);
  assert.ok(three.overall >= 2 && three.overall <= 4, `overall ${three.overall}`);
  assert.ok(three.number <= 4, `number ${three.number}`);
  // The areas cover every strand once.
  assert.deepEqual(Object.values(AREAS).filter(Boolean).flat().sort(), graph.strands.map(s => s.id).sort());
});

test('the first checkpoint is the baseline; one per term; later ones carry the baseline levels', () => {
  const l1 = { overall: 3, number: 3, fractions: 2, measure: 3, algebra: 1 };
  const l2 = { overall: 4, number: 4, fractions: 3, measure: 3, algebra: 1 };
  let list = addCheckpoint([], { date: '2026-12-02', grade: 6, levels: l1 });
  assert.equal(list.length, 1);
  assert.equal(list[0].baseline, null);
  assert.equal(addCheckpoint(list, { date: '2027-03-20', grade: 6, levels: l2 }), null, 'one per term');
  list = addCheckpoint(list, { date: '2027-04-05', grade: 7, levels: l2 });
  assert.equal(list.length, 2);
  assert.deepEqual(list[1].baseline, l1);
  assert.equal(list[1].term, '2027-28-T1');
});

test('checkpoints are counted by (class, area, baseline, level), one count per area per finished test', () => {
  const l1 = { overall: 3, number: 3, fractions: 2, measure: 3, algebra: 1 };
  const l2 = { overall: 4, number: 4, fractions: 2, measure: 3, algebra: 1 };
  const cps = new Map([
    ['p1', [{ term: '2026-27-T1', date: '2026-05-01', grade: 6, levels: l1, baseline: null }, { term: '2026-27-T3', date: DAY, grade: 6, levels: l2, baseline: l1 }]],
    ['p2', [{ term: '2026-27-T1', date: '2026-05-01', grade: 6, levels: l1, baseline: null }, { term: '2026-27-T3', date: DAY, grade: 6, levels: l2, baseline: l1 }]],
    ['p3', [{ term: '2026-27-T3', date: DAY, grade: 6, levels: l2, baseline: null }]],   // not counted
    ['p4', [{ term: '2026-27-T3', date: DAY, grade: 3, levels: l1, baseline: null }]],
  ]);
  const { checkpoints } = dayTotals(DAY, profiles, daily, cps);
  assert.deepEqual(checkpoints, [
    { grade: 3, area: 'overall', baseline: null, level: 3, count: 1 },
    { grade: 3, area: 'number', baseline: null, level: 3, count: 1 },
    { grade: 3, area: 'fractions', baseline: null, level: 2, count: 1 },
    { grade: 3, area: 'measure', baseline: null, level: 3, count: 1 },
    { grade: 3, area: 'algebra', baseline: null, level: 1, count: 1 },
    { grade: 6, area: 'overall', baseline: 3, level: 4, count: 2 },
    { grade: 6, area: 'number', baseline: 3, level: 4, count: 2 },
    { grade: 6, area: 'fractions', baseline: 2, level: 2, count: 2 },
    { grade: 6, area: 'measure', baseline: 3, level: 3, count: 2 },
    { grade: 6, area: 'algebra', baseline: 1, level: 1, count: 2 },
  ]);
  // Another day: none finished.
  assert.deepEqual(dayTotals('2026-12-24', profiles, daily, cps).checkpoints, []);
});
