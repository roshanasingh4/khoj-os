// Word timing for audio that came without marks (khoj-tts v1 returns plain WAV). The pauses the voice makes at commas
// and sentence ends are found in the audio and matched to the punctuation in the text; between two pauses the time is
// shared among the words by their length in syllables. Good enough to follow along; exact marks are better, so
// LocalTTS asks for them when the service offers them.

import { words, syllables } from './segment.js';

const FRAME_MS = 10;
const MIN_PAUSE_MS = 110;
const BREAK = /[,;:.?!।॥—–)\]"”]\s*$|\n/;

/** RMS energy per 10 ms frame. */
export function energy(samples, sampleRate) {
  const n = Math.max(1, Math.round(sampleRate * FRAME_MS / 1000));
  const out = new Float32Array(Math.ceil(samples.length / n));
  for (let f = 0; f < out.length; f++) {
    let s = 0;
    const end = Math.min(samples.length, (f + 1) * n);
    for (let i = f * n; i < end; i++) s += samples[i] * samples[i];
    out[f] = Math.sqrt(s / Math.max(1, end - f * n));
  }
  return out;
}

/** Silent stretches of at least MIN_PAUSE_MS: [{ start, end }] in ms, leading and trailing silence included. */
export function pauses(samples, sampleRate, minMs = MIN_PAUSE_MS) {
  const e = energy(samples, sampleRate);
  let peak = 0;
  for (const v of e) peak = Math.max(peak, v);
  const thr = Math.max(peak * 0.04, 1e-4);
  const out = [];
  let run = -1;
  for (let f = 0; f <= e.length; f++) {
    const quiet = f < e.length && e[f] < thr;
    if (quiet && run < 0) run = f;
    if (!quiet && run >= 0) {
      if ((f - run) * FRAME_MS >= minMs || run === 0 || f === e.length) out.push({ start: run * FRAME_MS, end: f * FRAME_MS });
      run = -1;
    }
  }
  return { pauses: out, durationMs: e.length * FRAME_MS };
}

const beats = w => (/[\u0900-\u097F]/.test(w) ? Math.max(1, syllables(w).length) : Math.max(1, (w.toLowerCase().match(/[aeiouy]+/g) || []).length));

/** Estimated word marks for text spoken in the given PCM samples (Float32 or Int16). */
export function estimateMarks(text, samples, sampleRate) {
  const f = samples instanceof Int16Array ? Float32Array.from(samples, v => v / 32768) : samples;
  const { pauses: ps, durationMs } = pauses(f, sampleRate);
  const gaps = pauses(f, sampleRate, 30).pauses;
  const ws = words(text);
  if (!ws.length) return [];
  const lead = ps[0]?.start === 0 ? ps[0].end : 0;
  const lastP = ps[ps.length - 1];
  const tail = lastP && lastP.end >= durationMs - FRAME_MS ? lastP.start : durationMs;
  const inner = ps.filter(p => p.start > lead && p.end < tail);

  // Groups of words between punctuation that a voice pauses at.
  const groups = [[]];
  ws.forEach((w, i) => {
    groups[groups.length - 1].push(w);
    const after = text.slice(w.end, ws[i + 1]?.start ?? text.length);
    if (i < ws.length - 1 && BREAK.test(after)) groups.push([]);
  });

  // Match the longest inner pauses, kept in time order, to the group breaks.
  let anchors = [];
  const k = groups.length - 1;
  if (k > 0 && inner.length >= k) {
    anchors = [...inner].sort((a, b) => (b.end - b.start) - (a.end - a.start)).slice(0, k).sort((a, b) => a.start - b.start);
  }
  const spans = [];
  if (anchors.length === k) {
    let at = lead;
    groups.forEach((g, i) => { const end = i < k ? anchors[i].start : tail; spans.push([at, end]); if (i < k) at = anchors[i].end; });
  } else {
    // No reliable pauses: share the whole speech time by syllables.
    const total = groups.reduce((n, g) => n + g.reduce((m, w) => m + beats(w.text), 0), 0);
    let at = lead;
    for (const g of groups) { const d = (tail - lead) * g.reduce((m, w) => m + beats(w.text), 0) / total; spans.push([at, at + d]); at += d; }
  }
  const marks = [];
  groups.forEach((g, i) => {
    const [s, e] = spans[i];
    // Clear gaps between every word of the group (careful speech): use them as they are.
    const inside = gaps.filter(p => p.start > s + 20 && p.end < e - 20);
    if (g.length > 1 && inside.length === g.length - 1) {
      g.forEach((w, j) => marks.push({ type: 'word', start: w.start, end: w.end, ms: Math.round(j ? inside[j - 1].end : s) }));
      return;
    }
    const total = g.reduce((m, w) => m + beats(w.text) + 0.3, 0);
    let at = s;
    for (const w of g) {
      marks.push({ type: 'word', start: w.start, end: w.end, ms: Math.round(at) });
      at += (e - s) * (beats(w.text) + 0.3) / total;
    }
  });
  return marks;
}

/** 16-bit PCM samples and rate from a WAV file, or null if it is not plain PCM WAV. */
export function parseWav(buf) {
  const v = new DataView(buf);
  if (v.byteLength < 44 || v.getUint32(0, false) !== 0x52494646 || v.getUint32(8, false) !== 0x57415645) return null;
  let off = 12, rate = 0, bits = 0, ch = 1;
  while (off + 8 <= v.byteLength) {
    const id = v.getUint32(off, false), len = v.getUint32(off + 4, true);
    if (id === 0x666d7420) { ch = v.getUint16(off + 10, true); rate = v.getUint32(off + 12, true); bits = v.getUint16(off + 22, true); }
    if (id === 0x64617461) {
      if (bits !== 16 || !rate) return null;
      const n = Math.floor(Math.min(len, v.byteLength - off - 8) / 2 / ch);
      const s = new Int16Array(n);
      for (let i = 0; i < n; i++) s[i] = v.getInt16(off + 8 + i * 2 * ch, true);
      return { samples: s, sampleRate: rate };
    }
    off += 8 + len + (len & 1);
  }
  return null;
}
