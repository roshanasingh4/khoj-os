// A typing session: the target text as units (characters to produce), the student's progress, speed and accuracy.
// The student must press the right key to move on; wrong keys count as errors. Pure logic, no DOM.
import { planKeys } from './layouts.js';

/**
 * WPM is the standard measure: correct keystrokes (characters) divided by 5, per minute. Accuracy is the share of
 * key presses that were right. Both are rounded for display only.
 */
export function wpm(correct, ms) { return ms > 0 ? (correct / 5) / (ms / 60000) : 0; }
export function accuracy(correct, wrong) { return correct + wrong ? (100 * correct) / (correct + wrong) : 100; }

export class Session {
  /** layout: a layout id (layouts.js); text: the string to type (roman for phonetic); minutes: a timed test, or 0. */
  constructor({ layout, text, minutes = 0, now = () => performance.now() }) {
    this.layout = layout;
    this.units = Array.from(text.normalize('NFD'));
    this.minutes = minutes;
    this.now = now;
    this.pos = 0;
    this.wrong = 0;
    this.started = null;
    this.ended = null;
    this.lastAt = null;
    this.keys = {};          // per character: { n: presses, e: errors, ms: total time to press }
    this.missed = new Set(); // unit positions that had an error
  }

  get done() { return this.ended !== null; }
  get expected() { return this.units[this.pos] ?? null; }
  /** Key (code, Shift, how many code points it types) for the next character, for the on-screen keyboard. */
  get nextKey() {
    if (this.expected == null) return null;
    this.plan ||= planKeys(this.layout, this.units);
    return this.plan[this.pos];
  }
  elapsed() {
    if (this.started === null) return 0;
    const end = this.ended ?? this.now();
    return this.minutes ? Math.min(end - this.started, this.minutes * 60000) : end - this.started;
  }
  remaining() { return this.minutes ? Math.max(0, this.minutes * 60000 - this.elapsed()) : null; }

  /** Feed the text a key press made. Returns 'ok', 'wrong' or 'ignored'. */
  input(text) {
    if (this.done || text == null || text === '') return 'ignored';
    const t = this.now();
    if (this.started === null) { this.started = t; this.lastAt = t; }
    if (this.minutes && t - this.started >= this.minutes * 60000) { this.finish(this.started + this.minutes * 60000); return 'ignored'; }
    const want = this.expected;
    const stat = (this.keys[want] ||= { n: 0, e: 0, ms: 0 });
    const got = Array.from(text.normalize('NFD'));
    const ok = got.length > 0 && got.every((c, i) => this.units[this.pos + i] === c);
    if (!ok) {
      this.wrong++; stat.e++; this.missed.add(this.pos);
      return 'wrong';
    }
    stat.n++; stat.ms += Math.min(t - this.lastAt, 5000);
    this.lastAt = t;
    this.pos += got.length;
    if (this.pos >= this.units.length) this.finish(t);
    return 'ok';
  }

  /** Called by the clock for timed tests. */
  tick() {
    if (this.minutes && this.started !== null && !this.done && this.now() - this.started >= this.minutes * 60000) {
      this.finish(this.started + this.minutes * 60000);
    }
  }

  finish(at = this.now()) { if (this.ended === null) { if (this.started === null) this.started = at; this.ended = at; } }

  stats() {
    const ms = this.elapsed();
    return {
      wpm: wpm(this.pos, ms), accuracy: accuracy(this.pos, this.wrong), correct: this.pos, wrong: this.wrong,
      seconds: ms / 1000, total: this.units.length, keys: this.keys,
    };
  }
}

/** Stars for a lesson: 1 for finishing at 90% accuracy, 2 at 95% and a speed goal, 3 at 98% and a higher one. */
export function stars({ wpm: w, accuracy: a }, kind) {
  const goal = kind === 'drill' ? 12 : 18;
  if (a < 90) return 0;
  if (a >= 98 && w >= goal * 1.5) return 3;
  if (a >= 95 && w >= goal) return 2;
  return 1;
}

/** Weak keys from a profile's per-character stats: most errors per press, then slowest. */
export function weakKeys(keys, { min = 6, count = 5 } = {}) {
  const rows = Object.entries(keys || {})
    .filter(([c, s]) => c !== ' ' && (s.n + s.e) >= min)
    .map(([c, s]) => ({ c, err: s.e / (s.n + s.e), ms: s.n ? s.ms / s.n : 9999 }));
  if (!rows.length) return [];
  const avgMs = rows.reduce((a, r) => a + Math.min(r.ms, 3000), 0) / rows.length;
  return rows
    .map(r => ({ ...r, score: r.err * 3 + Math.max(0, (Math.min(r.ms, 3000) - avgMs) / avgMs) }))
    .filter(r => r.score > 0.15)
    .sort((a, b) => b.score - a.score)
    .slice(0, count);
}

/** Add one session's per-character stats into the running totals. */
export function mergeKeys(into, add) {
  for (const [c, s] of Object.entries(add)) {
    const t = (into[c] ||= { n: 0, e: 0, ms: 0 });
    t.n += s.n; t.e += s.e; t.ms += s.ms;
  }
  return into;
}
