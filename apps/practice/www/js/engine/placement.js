// Placement: a short ASER-style screen, then an adaptive test (CAT) that walks the skill graph.
// The student's level θ is on the same scale as skill difficulty b (graph.js): Class g skills sit in [g-1, g).
// Model (a 2PL item response model with a guessing floor):
//   P(right | θ, b) = guess + (1 − guess − slip) · σ(A · (θ − b))
// The posterior over θ is kept on a grid and updated exactly after every answer (EAP estimate).

import { newSkillState, fsrsNew, addDays } from './mastery.js';

/** The ASER arithmetic ladder: numbers 1–9, numbers 11–99, subtraction with borrowing, division 3-by-1 digits. */
export const SCREEN = ['N1.READ9', 'N1.READ99', 'A2.SUB2D', 'M4.DIV3BY1'];
export const SCREEN_ITEMS = 2;
export const MODEL = { A: 2.2, slip: 0.05 };
const STEP = 0.05;
const CAT_MIN = 6, CAT_MAX = 16, TOTAL_MAX = 26, SD_STOP = 0.4;

const sigma = x => 1 / (1 + Math.exp(-x));
export const pRight = (theta, b, guess) => guess + (1 - guess - MODEL.slip) * sigma(MODEL.A * (theta - b));

/** Start a placement for a student in class `cls` (1–8). */
export function startPlacement(cls) {
  return { phase: 'screen', cls, rung: 0, rungRight: 0, rungAsked: 0, rungsPassed: 0, asked: [], catCount: 0 };
}

function grid(maxLevel) {
  const g = [];
  for (let t = 0; t <= maxLevel + 1e-9; t += STEP) g.push(Math.round(t * 100) / 100);
  return g;
}

/** Posterior mean and SD of θ given the answers so far. */
export function posterior(state, graph) {
  const G = grid(graph.maxGrade);
  const mu0 = Math.min(Math.max(state.cls - 0.5, 0.5), graph.maxGrade - 0.5), sd0 = 2.5;
  let logw = G.map(t => -((t - mu0) ** 2) / (2 * sd0 * sd0));
  for (const a of state.asked) {
    logw = logw.map((lw, i) => {
      const p = pRight(G[i], a.b, a.guess);
      return lw + Math.log(a.correct ? p : 1 - p);
    });
  }
  const m = Math.max(...logw), w = logw.map(x => Math.exp(x - m)), Z = w.reduce((s, x) => s + x, 0);
  const mean = G.reduce((s, t, i) => s + t * w[i], 0) / Z;
  const varr = G.reduce((s, t, i) => s + (t - mean) ** 2 * w[i], 0) / Z;
  return { mean, sd: Math.sqrt(varr) };
}

/** The next skill to ask, or null when placement is finished. */
export function nextPlacementSkill(state, graph) {
  if (state.phase === 'done') return null;
  if (state.phase === 'screen') return SCREEN[state.rung];
  const { mean } = posterior(state, graph);
  const askedIds = new Set(state.asked.map(a => a.sid));
  const cands = graph.skills.filter(s => !askedIds.has(s.id)).sort((x, y) => Math.abs(x.b - mean) - Math.abs(y.b - mean)).slice(0, 4);
  if (!cands.length) return null;
  // Variety: of the nearest few, take the strand asked least recently.
  const lastSeen = strand => {
    for (let i = state.asked.length - 1; i >= 0; i--) if (graph.get(state.asked[i].sid).strand === strand) return i;
    return -1;
  };
  cands.sort((x, y) => lastSeen(x.strand) - lastSeen(y.strand) || Math.abs(x.b - mean) - Math.abs(y.b - mean));
  return cands[0].id;
}

/** Record an answer. guess is the item's guessing rate (items.js guessRate). Returns the new state. */
export function recordPlacement(state, graph, { sid, correct, guess }) {
  const s = { ...state, asked: [...state.asked, { sid, b: graph.get(sid).b, correct: !!correct, guess }] };
  if (s.phase === 'screen') {
    s.rungAsked += 1;
    if (correct) s.rungRight += 1;
    const failed = s.rungRight < s.rungAsked;
    if (failed || s.rungAsked >= SCREEN_ITEMS) {
      if (!failed) s.rungsPassed += 1;
      if (failed || s.rung + 1 >= SCREEN.length) s.phase = 'cat';
      else { s.rung += 1; s.rungRight = 0; s.rungAsked = 0; }
    }
    return s;
  }
  s.catCount += 1;
  const { sd } = posterior(s, graph);
  if ((s.catCount >= CAT_MIN && sd < SD_STOP) || s.catCount >= CAT_MAX || s.asked.length >= TOTAL_MAX) s.phase = 'done';
  return s;
}

/** The result: level θ, the class the student is working at, and the band from the screen. */
export function placementResult(state, graph) {
  const { mean, sd } = posterior(state, graph);
  return { theta: Math.round(mean * 100) / 100, sd: Math.round(sd * 100) / 100, workingClass: Math.min(graph.maxGrade, Math.floor(mean) + 1), screenRungs: state.rungsPassed, items: state.asked.length };
}

/**
 * Starting skill states from a placement. Skills well below θ start as mastered ("placed"), with reviews spread
 * over the next weeks; answers seen in placement count as direct evidence, spread along prerequisite edges.
 */
export function initialStates(state, graph, day) {
  const { theta } = placementResult(state, graph);
  const p = new Map(graph.skills.map(s => [s.id, Math.min(0.97, Math.max(0.03, sigma(2 * (theta - s.b))))]));
  const wrong = new Set();
  for (const a of state.asked) {
    if (a.correct) {
      p.set(a.sid, Math.max(p.get(a.sid), 0.9));
      for (const anc of graph.ancestors(a.sid)) p.set(anc, Math.max(p.get(anc), 0.93));
    }
  }
  for (const a of state.asked) {
    if (!a.correct) {
      wrong.add(a.sid);
      p.set(a.sid, Math.min(p.get(a.sid), 0.3));
      for (const d of graph.descendants(a.sid)) p.set(d, Math.min(p.get(d), 0.35));
    }
  }
  const out = new Map();
  for (const id of graph.order) {
    const s = graph.get(id), st = newSkillState(id, p.get(id));
    const prereqsOk = s.prereqs.every(q => out.get(q).mastered);
    if (p.get(id) >= 0.9 && prereqsOk && !wrong.has(id)) {
      st.mastered = true; st.placed = true; st.masteredOn = day;
      st.card = fsrsNew(3, day);
      st.card.due = addDays(day, Math.min(28, Math.max(2, Math.round((theta - s.b) * 6))));
    }
    out.set(id, st);
  }
  return out;
}
