// Progress summaries for the student and the guardian, from daily totals and skill states. Nothing here leaves the
// computer except the daily totals in dashboardDays() (minutes practised and skills mastered, per day).

import { addDays, dayDiff } from './mastery.js';
import { frontier } from './session.js';

export const PRACTISED_SECONDS = 5 * 60;

/** Local date 'YYYY-MM-DD' (Asia/Kolkata on the device; the browser's own zone). */
export function today(d = new Date()) {
  const y = d.getFullYear(), m = String(d.getMonth() + 1).padStart(2, '0'), day = String(d.getDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
}

const practised = rec => !!rec && (rec.seconds >= PRACTISED_SECONDS || rec.sessions > 0);

/**
 * The streak: days practised in a row, counting back from today (or yesterday, if today is not done yet).
 * One missed day is a rest day and does not break it; two missed days in a row start a new streak. There is never a
 * penalty or a "lost" message, only the count.
 */
export function streak(daily, day) {
  const byDay = new Map(daily.map(r => [r.date, r]));
  let d = practised(byDay.get(day)) ? day : addDays(day, -1), n = 0, misses = 0;
  for (let i = 0; i < 400; i++) {
    if (practised(byDay.get(d))) { n += 1; misses = 0; }
    else if (n === 0 && i === 0) { misses = 1; }
    else { misses += 1; if (misses >= 2) break; }
    d = addDays(d, -1);
  }
  return n;
}

/** The last 7 days, oldest first: [{ date, practised, minutes }]. */
export function week(daily, day) {
  const byDay = new Map(daily.map(r => [r.date, r]));
  return Array.from({ length: 7 }, (_, i) => {
    const date = addDays(day, i - 6), r = byDay.get(date);
    return { date, practised: practised(r), minutes: Math.floor((r?.seconds ?? 0) / 60) };
  });
}

/** Skills mastered by practice in the 7 days up to `day` (placement does not count). */
export function masteredThisWeek(states, day) {
  return [...states.values()].filter(s => s.mastered && !s.placed && s.masteredOn && dayDiff(s.masteredOn, day) < 7 && dayDiff(s.masteredOn, day) >= 0);
}

/** Up to n next goals: the easiest skills on the frontier, one per strand first. */
export function nextGoals(graph, states, n = 3) {
  const f = frontier(graph, states), out = [], strands = new Set();
  for (const s of f) if (out.length < n && !strands.has(s.strand)) { out.push(s); strands.add(s.strand); }
  for (const s of f) if (out.length < n && !out.includes(s)) out.push(s);
  return out;
}

/**
 * For the guardian: where the student is working and where they are heading.
 * { workingClass, workingStrand, targetClass, targetStrand, gap } (gap in classes, never shown to the student).
 */
export function levelSummary(graph, states, cls) {
  const f = frontier(graph, states);
  const g = Math.min(cls, graph.maxGrade);
  const target = graph.skills.filter(s => s.grade === g && !states.get(s.id)?.mastered).sort((a, b) => a.b - b.b)[0] ?? null;
  if (!f.length) return { workingClass: graph.maxGrade, workingStrand: null, targetClass: g, targetStrand: null, gap: 0, done: true };
  const w = f[0];
  return { workingClass: w.grade, workingStrand: w.strand, targetClass: g, targetStrand: target?.strand ?? null, gap: Math.max(0, g - w.grade), done: false };
}

/** Counts by state for the skill map. */
export function mapCounts(graph, states) {
  const fr = new Set(frontier(graph, states).map(s => s.id));
  let mastered = 0, ready = 0, started = 0;
  for (const s of graph.skills) {
    const st = states.get(s.id);
    if (st?.mastered) mastered++;
    else if (fr.has(s.id)) ready++;
    if (!st?.mastered && st?.n > 0) started++;
  }
  return { mastered, ready, started, total: graph.skills.length };
}

/** A skill's state on the map: 'mastered' | 'working' (started, on the frontier) | 'ready' | 'locked'. */
export function nodeState(graph, states, id, fr) {
  const st = states.get(id);
  if (st?.mastered) return 'mastered';
  if (fr.has(id)) return st?.n > 0 ? 'working' : 'ready';
  return 'locked';
}

/**
 * Daily totals for the parent dashboard (docs/contracts.md): for each day, minutes practised and skills newly
 * mastered by practice, summed over every profile on this computer. No item, skill or profile data.
 */
export function dashboardDays(daily, day, days = 7) {
  const out = [];
  for (let i = days - 1; i >= 0; i--) {
    const date = addDays(day, -i), recs = daily.filter(r => r.date === date);
    const seconds = recs.reduce((s, r) => s + (r.seconds ?? 0), 0), mastered = recs.reduce((s, r) => s + (r.mastered ?? 0), 0);
    if (seconds || mastered) out.push({ date, minutes: Math.min(1440, Math.floor(seconds / 60)), skills_mastered: mastered });
  }
  return out;
}
