// Streaks, weekly counts and the parent-dashboard totals (which must carry no item-level data).
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { streak, week, dashboardDays, masteredThisWeek } from '../../www/js/engine/progress.js';

const rec = (date, min, extra = {}) => ({ pid: 'a', date, seconds: min * 60, items: 10, right: 7, mastered: 0, sessions: 1, ...extra });

test('a streak survives one day off but not two', () => {
  const days = [rec('2026-06-01', 15), rec('2026-06-02', 15), rec('2026-06-04', 15), rec('2026-06-05', 15)];
  assert.equal(streak(days, '2026-06-05'), 4);
  assert.equal(streak(days, '2026-06-06'), 4, 'today not done yet');
  assert.equal(streak(days, '2026-06-08'), 0);
  assert.equal(streak([rec('2026-06-01', 15), rec('2026-06-04', 15)], '2026-06-04'), 1);
  assert.equal(streak([], '2026-06-04'), 0);
});

test('the week view', () => {
  const w = week([rec('2026-06-05', 20)], '2026-06-07');
  assert.equal(w.length, 7);
  assert.deepEqual(w.map(d => d.practised), [false, false, false, false, true, false, false]);
  assert.equal(w[4].minutes, 20);
});

test('dashboard totals: minutes and skills learnt per day, summed over students, nothing else', () => {
  const days = dashboardDays([
    rec('2026-06-05', 15, { mastered: 2 }), { ...rec('2026-06-05', 10, { mastered: 1 }), pid: 'b' }, rec('2026-06-07', 5),
  ], '2026-06-07');
  assert.deepEqual(days, [{ date: '2026-06-05', minutes: 25, skills_mastered: 3 }, { date: '2026-06-07', minutes: 5, skills_mastered: 0 }]);
  for (const d of days) assert.deepEqual(Object.keys(d).sort(), ['date', 'minutes', 'skills_mastered']);
});

test('mastered this week counts practice, not placement', () => {
  const states = new Map([
    ['A', { sid: 'A', mastered: true, placed: false, masteredOn: '2026-06-05' }],
    ['B', { sid: 'B', mastered: true, placed: true, masteredOn: '2026-06-05' }],
    ['C', { sid: 'C', mastered: true, placed: false, masteredOn: '2026-05-20' }],
  ]);
  assert.deepEqual(masteredThisWeek(states, '2026-06-07').map(s => s.sid), ['A']);
});
