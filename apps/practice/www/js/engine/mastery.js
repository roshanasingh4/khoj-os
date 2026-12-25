// Mastery: Bayesian Knowledge Tracing per skill, and the FSRS spaced-review scheduler for mastered skills.

/* ---------------- BKT ---------------- */
export const BKT = { learn: 0.12, slip: 0.1, mastered: 0.95, unmaster: 0.6, streak: 3 };

/**
 * Update P(known) after one answer. guess is the chance of a right answer without the skill (1/choices for multiple
 * choice). A right answer after hints is weak evidence, so it is treated as if guessing were likely.
 */
export function bktUpdate(p, correct, { guess = 0.03, hinted = false, slip = BKT.slip, learn = BKT.learn } = {}) {
  const g = hinted ? Math.max(guess, 0.5) : guess;
  const post = correct ? p * (1 - slip) / (p * (1 - slip) + (1 - p) * g)
    : p * slip / (p * slip + (1 - p) * (1 - g));
  return Math.min(0.999, Math.max(0.001, post + (1 - post) * learn));
}

/** A new skill state. */
export function newSkillState(sid, p0 = 0.1) {
  return { sid, p: p0, n: 0, right: 0, streak: 0, wrongRun: 0, mastered: false, masteredOn: null, placed: false, card: null, lastDay: null };
}

/**
 * Apply one answer to a skill state (returns a new state). day is the local date 'YYYY-MM-DD'.
 * Mastery: P(known) >= 0.95 with at least 3 right in a row. A mastered skill gets an FSRS review card; it is
 * un-mastered only if P(known) falls below 0.6 (two wrong reviews in a row, say).
 */
export function applyAnswer(st, { correct, hinted = false, guess = 0.03, day, review = false }) {
  const s = { ...st, card: st.card ? { ...st.card } : null };
  s.p = bktUpdate(s.p, correct, { guess, hinted });
  s.n += 1;
  s.lastDay = day;
  if (correct && !hinted) { s.right += 1; s.streak += 1; s.wrongRun = 0; }
  else if (correct) { s.streak = 0; s.wrongRun = 0; }
  else { s.streak = 0; s.wrongRun += 1; }
  let event = null;
  if (s.mastered) {
    if (s.card && (review || dayDiff(s.card.last, day) >= 1)) s.card = fsrsReview(s.card, correct ? (hinted ? 2 : 3) : 1, day);
    if (s.p < BKT.unmaster) { s.mastered = false; s.masteredOn = null; s.card = null; event = 'lost'; }
  } else if (s.p >= BKT.mastered && s.streak >= BKT.streak) {
    s.mastered = true; s.masteredOn = day; s.placed = false;
    s.card = fsrsNew(3, day);
    event = 'mastered';
  }
  return { state: s, event };
}

/* ---------------- FSRS (v4.5 formulas, default weights) ---------------- */
export const W = [0.4872, 1.4003, 3.7145, 13.8206, 5.1618, 1.2298, 0.8975, 0.031, 1.6474, 0.1367, 1.0461, 2.1072, 0.0793, 0.3246, 1.587, 0.2272, 2.8755];
const DECAY = -0.5, FACTOR = 19 / 81, RETENTION = 0.9, MAX_IVL = 365;
const clampD = d => Math.min(10, Math.max(1, d));

/** Days between two 'YYYY-MM-DD' dates (b − a). */
export function dayDiff(a, b) {
  if (!a || !b) return 0;
  return Math.round((Date.parse(b + 'T00:00:00Z') - Date.parse(a + 'T00:00:00Z')) / 86400000);
}
export function addDays(day, n) {
  const d = new Date(Date.parse(day + 'T00:00:00Z') + n * 86400000);
  return d.toISOString().slice(0, 10);
}

/** Probability of recall after t days with stability s. */
export function retrievability(t, s) { return (1 + FACTOR * t / s) ** DECAY; }
/** Days until recall falls to the target retention. */
export function interval(s) {
  return Math.min(MAX_IVL, Math.max(1, Math.round(s / FACTOR * (RETENTION ** (1 / DECAY) - 1))));
}
const d0 = g => clampD(W[4] - (g - 3) * W[5]);

/** A new card after the first rating g (1 Again, 2 Hard, 3 Good, 4 Easy). */
export function fsrsNew(g, day) {
  const s = W[g - 1], d = d0(g);
  return { s, d, last: day, due: addDays(day, interval(s)), reps: 1, lapses: 0 };
}

/** Review a card on `day` with rating g. */
export function fsrsReview(card, g, day) {
  const t = Math.max(0, dayDiff(card.last, day)), R = retrievability(t, card.s);
  let s;
  if (g === 1) {
    s = W[11] * card.d ** -W[12] * ((card.s + 1) ** W[13] - 1) * Math.exp(W[14] * (1 - R));
    s = Math.min(s, card.s);
  } else {
    const hard = g === 2 ? W[15] : 1, easy = g === 4 ? W[16] : 1;
    s = card.s * (Math.exp(W[8]) * (11 - card.d) * card.s ** -W[9] * (Math.exp(W[10] * (1 - R)) - 1) * hard * easy + 1);
  }
  let d = card.d - W[6] * (g - 3);
  d = clampD(W[7] * d0(3) + (1 - W[7]) * d);
  const ivl = g === 1 ? 1 : interval(s);
  return { s, d, last: day, due: addDays(day, ivl), reps: card.reps + 1, lapses: card.lapses + (g === 1 ? 1 : 0) };
}

/** Is a mastered skill due for review on `day`? */
export const isDue = (st, day) => !!(st?.mastered && st.card && st.card.due <= day);
