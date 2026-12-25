// Turns a chunk's TTS marks into the steps the highlight follows: [{ start, end, ms, word: [start, end] }].
// Word marks are widened to whole words; syllable marks are snapped to aksharas. When only word marks exist and the
// student follows by syllable, each Hindi word's time is shared among its aksharas by weight. Without any marks the
// audio's length is shared among the words by their length.

import { words, syllables, weight, boundaries, snap } from './segment.js';

const MAX_SYL_MS = 420;

export function timeline(text, marks, durationMs, unit = 'word') {
  const ws = words(text);
  const bounds = boundaries(text);
  const wordAt = i => ws.find(w => i >= w.start && i < w.end) || null;
  let steps = [];

  const wm = (marks || []).filter(m => m.type !== 'syllable');
  const sm = (marks || []).filter(m => m.type === 'syllable');

  if (unit === 'syllable' && sm.length) {
    for (const m of sm) {
      const [s, e] = snap(text, m.start, m.end, bounds);
      const w = wordAt(s);
      steps.push({ start: s, end: e, ms: m.ms, word: w ? [w.start, w.end] : [s, e] });
    }
    return dedupe(steps);
  }

  if (wm.length) {
    for (const m of wm) {
      const w = wordAt(m.start) || wordAt(Math.max(0, m.end - 1));
      const [s, e] = w ? [w.start, w.end] : snap(text, m.start, m.end, bounds);
      steps.push({ start: s, end: e, ms: m.ms, word: [s, e] });
    }
  } else if (ws.length) {
    const total = durationMs || ws.length * 350;
    const len = ws.reduce((n, w) => n + w.text.length + 1, 0);
    let at = 0;
    for (const w of ws) {
      steps.push({ start: w.start, end: w.end, ms: Math.round(at), word: [w.start, w.end] });
      at += total * (w.text.length + 1) / len;
    }
  }
  steps = dedupe(steps);

  if (unit !== 'syllable') return steps;
  const out = [];
  steps.forEach((st, i) => {
    const wtext = text.slice(st.start, st.end);
    const syl = syllables(wtext, st.start);
    if (syl.length < 2) { out.push(st); return; }
    const next = steps[i + 1]?.ms ?? (durationMs || st.ms + syl.length * 300);
    const dur = Math.min(Math.max(0, next - st.ms), syl.length * MAX_SYL_MS);
    const ws2 = syl.map(weight), sum = ws2.reduce((a, b) => a + b, 0);
    let at = st.ms;
    syl.forEach((s, k) => {
      out.push({ start: s.start, end: s.end, ms: Math.round(at), word: st.word });
      at += dur * ws2[k] / sum;
    });
  });
  return out;
}

function dedupe(steps) {
  steps.sort((a, b) => a.ms - b.ms || a.start - b.start);
  const out = [];
  for (const s of steps) {
    const last = out[out.length - 1];
    if (last && last.start === s.start && last.end === s.end) continue;
    out.push(s);
  }
  return out;
}

/** The step to show at time t (ms): the last step that has started. Returns its index, or -1. */
export function stepAt(steps, t, from = 0) {
  let i = Math.max(-1, Math.min(from, steps.length - 1));
  if (i >= 0 && steps[i].ms > t) i = -1;
  while (i + 1 < steps.length && steps[i + 1].ms <= t) i++;
  return i;
}
