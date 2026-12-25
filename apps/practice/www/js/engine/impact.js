// School impact totals (docs/contracts.md, "Impact reports"): what this computer's practice adds to the day record
// that the fleet agent signs and sends to the school's hub. Totals per class only. A profile's own history, its name,
// its answers and its skills never leave the app. Pure functions; the app and the tests share them.

import { addDays } from './mastery.js';
import { initialStates, placementResult } from './placement.js';

/** The five areas, by strand. "overall" is the placement level itself. */
export const AREAS = { overall: null, number: ['N', 'A', 'M'], fractions: ['F', 'D', 'P'], measure: ['L', 'G'], algebra: ['E', 'I', 'T', 'S'] };
export const AREA_NAMES = Object.keys(AREAS);
export const WEEK_CAP = 120;      // minutes per profile per ISO week
export const MAX_LEVEL = 8;

/** The fixed term of a date: T1 1 Apr–31 Jul, T2 1 Aug–30 Nov, T3 1 Dec–31 Mar. Returns e.g. "2026-27-T3". */
export function termOf(day) {
  const y = Number(day.slice(0, 4)), m = Number(day.slice(5, 7));
  const start = m >= 4 ? y : y - 1, term = m >= 4 && m <= 7 ? 1 : m >= 8 && m <= 11 ? 2 : 3;
  return `${start}-${String((start + 1) % 100).padStart(2, '0')}-T${term}`;
}

/** Monday of the ISO week of a date. */
export function weekStart(day) {
  const dow = (new Date(day + 'T00:00:00Z').getUTCDay() + 6) % 7;   // Monday 0 … Sunday 6
  return addDays(day, -dow);
}

/**
 * One profile's counted minutes on `day`: its minutes that day after capping the profile at WEEK_CAP minutes per
 * ISO week (earlier days of the same week count first). rawByDate: Map date → whole minutes.
 */
export function cappedMinutes(rawByDate, day) {
  let before = 0;
  for (let d = weekStart(day); d < day; d = addDays(d, 1)) before += rawByDate.get(d) ?? 0;
  const capBefore = Math.min(WEEK_CAP, before), capAfter = Math.min(WEEK_CAP, before + (rawByDate.get(day) ?? 0));
  return capAfter - capBefore;
}

/**
 * Checkpoint levels from one placement test's answers alone (not practice history), 0 to 8.
 * overall: ⌊θ⌋. Per area: the highest class c such that every skill of the area up to Class c is placed as mastered.
 */
export function checkpointLevels(placementState, graph, day) {
  const { theta } = placementResult(placementState, graph);
  const states = initialStates(placementState, graph, day);
  const out = { overall: Math.max(0, Math.min(MAX_LEVEL, Math.floor(theta))) };
  for (const [area, strands] of Object.entries(AREAS)) {
    if (!strands) continue;
    let level = 0;
    for (let c = 1; c <= Math.min(MAX_LEVEL, graph.maxGrade); c++) {
      const skills = graph.skills.filter(s => strands.includes(s.strand) && s.grade === c);
      if (!skills.every(s => states.get(s.id)?.mastered)) break;
      level = c;
    }
    out[area] = level;
  }
  return out;
}

/**
 * Add a finished checkpoint to a profile's local list, unless the profile already has one this term (at most one
 * per profile per term is counted). The first checkpoint is the baseline. Returns the new list, or null if not added.
 * list: [{ term, date, grade, levels, baseline: levels|null }]
 */
export function addCheckpoint(list, { date, grade, levels }) {
  const term = termOf(date);
  if (list.some(c => c.term === term)) return null;
  const baseline = list.length ? list[0].levels : null;
  return [...list, { term, date, grade: Math.min(12, Math.max(1, grade)), levels, baseline }];
}

/**
 * The practice part of one day's impact record, for the profiles on this computer.
 * profiles: [{ id, cls, counted }]; daily: [{ pid, date, seconds, items, mastered }]; checkpoints: Map pid → list.
 * Returns { practice: [...], checkpoints: [...] } in the contract's field order, sorted, with no profile in it.
 */
export function dayTotals(day, profiles, daily, checkpoints = new Map()) {
  const counted = profiles.filter(p => p.counted !== false && Number.isInteger(p.cls) && p.cls >= 1 && p.cls <= 12);
  const byGrade = new Map();
  for (const p of counted) {
    const recs = daily.filter(r => r.pid === p.id);
    const raw = new Map(recs.map(r => [r.date, Math.floor((r.seconds ?? 0) / 60)]));
    const today = recs.find(r => r.date === day);
    const g = byGrade.get(p.cls) ?? { grade: p.cls, profiles: 0, active: 0, minutes: 0, items: 0, mastered: 0 };
    g.profiles += 1;
    if (today && ((today.seconds ?? 0) >= 60 || (today.items ?? 0) > 0)) g.active += 1;
    g.minutes += cappedMinutes(raw, day);
    g.items += today?.items ?? 0;
    g.mastered += today?.mastered ?? 0;
    byGrade.set(p.cls, g);
  }
  const cps = new Map();
  for (const p of counted) {
    for (const c of checkpoints.get(p.id) ?? []) {
      if (c.date !== day) continue;
      for (const area of AREA_NAMES) {
        const baseline = c.baseline ? c.baseline[area] : null, level = c.levels[area];
        const key = `${c.grade}|${area}|${baseline}|${level}`;
        const e = cps.get(key) ?? { grade: c.grade, area, baseline, level, count: 0 };
        e.count += 1;
        cps.set(key, e);
      }
    }
  }
  const areaOrder = a => AREA_NAMES.indexOf(a);
  return {
    practice: [...byGrade.values()].sort((a, b) => a.grade - b.grade),
    checkpoints: [...cps.values()].sort((a, b) => a.grade - b.grade || areaOrder(a.area) - areaOrder(b.area) ||
      (a.baseline ?? -1) - (b.baseline ?? -1) || a.level - b.level),
  };
}

/** The days to hand to the fleet agent: the last `n` days up to today, oldest first, each with its totals. */
export function handoffDays(today, profiles, daily, checkpoints, n = 7) {
  const out = [];
  for (let i = n - 1; i >= 0; i--) {
    const date = addDays(today, -i);
    out.push({ date, ...dayTotals(date, profiles, daily, checkpoints) });
  }
  return out;
}
