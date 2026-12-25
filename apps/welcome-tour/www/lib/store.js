// What the tour keeps, all on this computer (localStorage of whoever is signed in) and never sent anywhere:
//
//   khoj.tour        { v: 2, done: [stop or lesson ids], day1: bool, day1At: "YYYY-MM-DD"|null, days: n, lastDay }
//                    days = how many different days the child has opened Khoj since the first tour (day-of-use
//                    count, not dates); used to offer one new lesson a day.
//   khoj.tour.count  { "<name>": integer }  whole-number counters only (docs/contracts.md, "Welcome tour"):
//                    no names, no free text, no times finer than the day, no per-child timeline.
//   khoj.tour.tips   { shown: [tip ids], session: n, quietUntil: n }  which tips were shown (each shows once)
//   khoj.tour.mode   "lab" on lab computers (voice off by default, teacher-paced stops)
//   khoj.tour.shared "1" when two or more children share this computer ("Swap the mouse" between stops)
//
// The names a child types stay in sessionStorage (khoj.tour.names) and go when the tour is closed.

const KEY = 'khoj.tour';
const COUNT = 'khoj.tour.count';
const NAMES = 'khoj.tour.names';

const today = () => new Date().toLocaleDateString('en-CA');   // YYYY-MM-DD, local
const read = (k, d) => { try { return JSON.parse(localStorage.getItem(k)) ?? d; } catch (_) { return d; } };

export function progress() {
  const p = read(KEY, {});
  // v1 (the first tour) kept stop ids that no longer exist; keep what still means something.
  return { v: 2, done: Array.isArray(p.done) ? p.done : [], day1: !!(p.day1 || p.finished), day1At: p.day1At || p.finishedAt || null, days: p.days || 0, lastDay: p.lastDay || null };
}
export function saveProgress(p) {
  localStorage.setItem(KEY, JSON.stringify({ v: 2, done: [...new Set(p.done)], day1: !!p.day1, day1At: p.day1At || null, days: p.days || 0, lastDay: p.lastDay || null }));
}
export function markDone(id) {
  const p = progress();
  if (!p.done.includes(id)) p.done.push(id);
  saveProgress(p);
  return p;
}
export function finishDay1() {
  const p = progress();
  if (!p.day1) { p.day1 = true; p.day1At = today(); p.days = Math.max(1, p.days); p.lastDay = today(); }
  saveProgress(p);
  // The session right after the tour is a quiet one: no tips (docs/contracts.md).
  const s = tipState();
  s.quietUntil = Math.max(s.quietUntil || 0, (s.session || 0) + 1);
  localStorage.setItem('khoj.tour.tips', JSON.stringify(s));
  return p;
}
/** Count one more day of use (call once per page load of the home screen or the hub). Returns the day number. */
export function touchDay() {
  const p = progress();
  if (!p.day1) return 0;
  if (p.lastDay !== today()) { p.days = (p.days || 1) + 1; p.lastDay = today(); saveProgress(p); }
  return p.days || 1;
}

/* ---------- Counters ---------- */
export function count(name, n = 1) {
  if (!/^[a-z0-9_.-]{1,64}$/.test(name)) return;
  const c = read(COUNT, {});
  c[name] = Math.min(1e9, (Number.isInteger(c[name]) ? c[name] : 0) + n);
  localStorage.setItem(COUNT, JSON.stringify(c));
}
export const counts = () => read(COUNT, {});
/** How long a step took, as a bucket only: under 30 s, 30 to 90 s, over 90 s. */
export const bucket = ms => (ms < 30_000 ? 'fast' : ms < 90_000 ? 'mid' : 'slow');

/* ---------- Tips ---------- */
export function tipState() {
  const s = read('khoj.tour.tips', {});
  return { shown: Array.isArray(s.shown) ? s.shown : [], session: s.session || 0, quietUntil: s.quietUntil || 0 };
}

/* ---------- Names (session only) ---------- */
export function names() { try { return JSON.parse(sessionStorage.getItem(NAMES) || '{}'); } catch (_) { return {}; } }
export function setName(kind, v) { const n = names(); n[kind] = v; sessionStorage.setItem(NAMES, JSON.stringify(n)); }

/* ---------- Lab ---------- */
export const isLab = () => localStorage.getItem('khoj.tour.mode') === 'lab';
export function setLab(on) { if (on) localStorage.setItem('khoj.tour.mode', 'lab'); else localStorage.removeItem('khoj.tour.mode'); }
export const isShared = () => localStorage.getItem('khoj.tour.shared') === '1';
export function setShared(on) { if (on) localStorage.setItem('khoj.tour.shared', '1'); else localStorage.removeItem('khoj.tour.shared'); }
