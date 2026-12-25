// Daily sessions: 15–20 minutes, mixing new skills on the student's frontier, spaced review of mastered skills and
// on-grade practice, in shares that depend on the track and on how far behind the student is.
// The planner is pure: it reads skill states and a serialisable session object, so a session survives a power cut.

import { isDue } from './mastery.js';

export const TRACKS = ['mix', 'class'];
const FOCUS_MAX = 6, STEP_BACK = 3;

/** Skills ready to learn: not mastered, all prerequisites mastered. Sorted by difficulty. */
export function frontier(graph, states) {
  return graph.skills.filter(s => !states.get(s.id)?.mastered && s.prereqs.every(p => states.get(p)?.mastered)).sort((a, b) => a.b - b.b);
}

/** The level the student is working at: the easiest frontier skill's difficulty (or the top if all mastered). */
export function workingLevel(graph, states) {
  const f = frontier(graph, states);
  return f.length ? f[0].b : graph.maxGrade;
}

export function shares(track, gap) {
  if (track === 'class') return { grade: 0.7, review: 0.2, learn: 0.1 };
  return gap <= 0.5 ? { learn: 0.5, review: 0.25, grade: 0.25 } : { learn: 0.6, review: 0.3, grade: 0.1 };
}

export function newSession({ day, track = 'mix', minutes = 15 }) {
  return { day, track, target: minutes * 60, active: 0, items: 0, right: 0, credits: { learn: 0, review: 0, grade: 0 },
    focus: null, seen: {}, cooldown: {}, masteredNow: [], current: null, done: false };
}

function candidates(graph, states, session, cls, day) {
  const g = Math.min(cls, graph.maxGrade);
  const cool = id => (session.cooldown[id] ?? -1) > session.items;
  const learn = frontier(graph, states).filter(s => !cool(s.id));
  const review = graph.skills.filter(s => isDue(states.get(s.id), day) && !session.seen[s.id]).sort((a, b) => states.get(a.id).card.due.localeCompare(states.get(b.id).card.due));
  const grade = graph.skills.filter(s => s.grade === g && !states.get(s.id)?.mastered && !cool(s.id))
    .sort((a, b) => (Number(b.prereqs.every(p => states.get(p)?.mastered)) - Number(a.prereqs.every(p => states.get(p)?.mastered))) || a.b - b.b);
  return { learn, review, grade };
}

/**
 * The next skill to practise: { sid, bucket } with bucket 'learn' | 'review' | 'grade' | 'step' (a step back to a
 * prerequisite after two wrong answers), or null if nothing at all is left. Mutates session (credits, focus).
 */
export function planNext(graph, states, session, cls, day) {
  const f = session.focus;
  if (f && f.bucket === 'step' && f.remaining > 0) return { sid: f.sid, bucket: 'step' };
  if (f && f.bucket === 'step') session.focus = f.returnTo ? { sid: f.returnTo, bucket: f.returnBucket, count: 0 } : null;

  const c = candidates(graph, states, session, cls, day);
  const gap = Math.min(cls, graph.maxGrade) - 1 - workingLevel(graph, states);
  const sh = shares(session.track, gap);
  const avail = Object.keys(sh).filter(b => c[b].length);
  if (!avail.length) {
    // Everything is mastered and nothing is due: extra review of the skill due soonest.
    const m = graph.skills.filter(s => states.get(s.id)?.mastered && !session.seen[s.id]).sort((a, b) => states.get(a.id).card.due.localeCompare(states.get(b.id).card.due));
    return m.length ? { sid: m[0].id, bucket: 'review' } : null;
  }
  for (const b of Object.keys(sh)) session.credits[b] = (session.credits[b] ?? 0) + sh[b];
  const bucket = avail.sort((x, y) => session.credits[y] - session.credits[x])[0];
  session.credits[bucket] -= 1;
  if (bucket === 'review') return { sid: c.review[0].id, bucket };
  const foc = session.focus;
  if (foc && foc.bucket === bucket && foc.count < FOCUS_MAX && c[bucket].some(s => s.id === foc.sid)) return { sid: foc.sid, bucket };
  const pick = c[bucket].find(s => s.id !== foc?.sid) ?? c[bucket][0];
  session.focus = { sid: pick.id, bucket, count: 0 };
  return { sid: pick.id, bucket };
}

/**
 * Record an answer in the session. st is the skill state after the answer, event 'mastered' | 'lost' | null.
 * Two wrong answers in a row on a new or on-grade skill step back to its weakest prerequisite for a few items.
 */
export function recordInSession(graph, states, session, { sid, bucket, correct, event }) {
  session.items += 1;
  if (correct) session.right += 1;
  session.seen[sid] = (session.seen[sid] ?? 0) + 1;
  session.current = null;
  if (event === 'mastered') { session.masteredNow.push(sid); session.cooldown[sid] = session.items + 1000; }
  const f = session.focus;
  if (bucket === 'step' && f && f.bucket === 'step') { f.remaining -= 1; return session; }
  if (f && f.sid === sid) f.count += 1;
  const st = states.get(sid);
  if ((bucket === 'learn' || bucket === 'grade') && st && st.wrongRun >= 2) {
    const anc = [...graph.ancestors(sid)].map(id => graph.get(id));
    const weak = anc.filter(s => !states.get(s.id)?.mastered).sort((a, b) => a.b - b.b)[0]
      ?? graph.get(sid).prereqs.map(id => graph.get(id)).sort((a, b) => states.get(a.id).p - states.get(b.id).p)[0];
    session.cooldown[sid] = session.items + 4;
    if (weak) session.focus = { sid: weak.id, bucket: 'step', remaining: STEP_BACK, returnTo: sid, returnBucket: bucket };
    else session.focus = null;
  } else if (event === 'mastered' && f && f.sid === sid) session.focus = null;
  return session;
}

/** Is the session over? (Checked between items; the item on screen is always finished first.) */
export const sessionOver = s => s.active >= s.target;
