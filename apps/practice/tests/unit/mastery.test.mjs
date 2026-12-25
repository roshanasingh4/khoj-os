// BKT mastery and FSRS review scheduling.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { bktUpdate, newSkillState, applyAnswer, fsrsNew, fsrsReview, isDue, addDays, dayDiff, BKT } from '../../www/js/engine/mastery.js';

const D0 = '2026-06-01';

test('BKT moves up on right answers and down on wrong ones; guessing and hints are weaker evidence', () => {
  assert.ok(bktUpdate(0.3, true) > 0.3);
  assert.ok(bktUpdate(0.7, false) < 0.7);
  assert.ok(bktUpdate(0.3, true, { guess: 0.5 }) < bktUpdate(0.3, true, { guess: 0.03 }));
  assert.ok(bktUpdate(0.3, true, { hinted: true }) < bktUpdate(0.3, true));
});

test('a skill is mastered after a run of right answers, not by hinted ones', () => {
  let s = newSkillState('X', 0.2), n = 0, ev = null;
  while (!s.mastered && n < 20) { ({ state: s, event: ev } = applyAnswer(s, { correct: true, day: D0 })); n++; }
  assert.ok(s.mastered, 'mastered');
  assert.ok(n >= BKT.streak && n <= 8, `took ${n} answers`);
  assert.equal(ev, 'mastered');
  assert.ok(s.card && s.card.due > D0, 'review card scheduled');
  let h = newSkillState('Y', 0.2);
  for (let i = 0; i < 15; i++) h = applyAnswer(h, { correct: true, hinted: true, day: D0 }).state;
  assert.ok(!h.mastered, 'hinted answers alone never master a skill');
  let g = newSkillState('Z', 0.2);
  for (let i = 0; i < 4; i++) g = applyAnswer(g, { correct: true, guess: 0.5, day: D0 }).state;
  assert.ok(!g.mastered, 'four lucky two-choice answers are not mastery');
});

test('mastery is lost only after repeated mistakes', () => {
  let s = newSkillState('X', 0.2);
  while (!s.mastered) s = applyAnswer(s, { correct: true, day: D0 }).state;
  s = applyAnswer(s, { correct: false, day: addDays(D0, 3), review: true }).state;
  assert.ok(s.mastered, 'one slip keeps mastery');
  let ev = null, k = 0;
  while (s.mastered && k < 6) { ({ state: s, event: ev } = applyAnswer(s, { correct: false, day: addDays(D0, 4 + k), review: true })); k++; }
  assert.ok(!s.mastered && ev === 'lost' && k <= 3, `lost after ${k + 1} wrong`);
});

test('FSRS intervals grow with good reviews and shrink after a lapse', () => {
  let c = fsrsNew(3, D0), day = D0, last = 0;
  for (let i = 0; i < 5; i++) {
    day = c.due;
    c = fsrsReview(c, 3, day);
    const ivl = dayDiff(day, c.due);
    assert.ok(ivl > last || ivl === 365, `interval ${ivl} after ${last}`);
    last = ivl;
  }
  const lapse = fsrsReview(c, 1, c.due);
  assert.equal(dayDiff(c.due, lapse.due), 1);
  assert.ok(lapse.s <= c.s);
  assert.equal(lapse.lapses, 1);
  assert.ok(dayDiff(D0, fsrsNew(3, D0).due) >= 1);
  assert.ok(fsrsReview(fsrsNew(3, D0), 2, addDays(D0, 3)).s < fsrsReview(fsrsNew(3, D0), 3, addDays(D0, 3)).s, 'hard grows less than good');
});

test('isDue', () => {
  const s = { mastered: true, card: { due: '2026-06-05' } };
  assert.ok(!isDue(s, '2026-06-04'));
  assert.ok(isDue(s, '2026-06-05'));
  assert.ok(!isDue({ mastered: false, card: null }, '2026-06-05'));
});
