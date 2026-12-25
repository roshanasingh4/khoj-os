// Progress, kept on this computer only. localStorage holds one record per OS account (from /api/whoami), and
// inside it one or more learners, because school labs often share one account between several students.
// IndexedDB keeps the file handles of office tasks (handles cannot go into localStorage). Nothing is sent anywhere.
import { mergeKeys } from './engine.js';

const PREFIX = 'khoj.skills.v1:';
let osUser = null;

export async function whoami() {
  if (osUser) return osUser;
  try {
    const r = await fetch('/api/whoami', { cache: 'no-store' });
    if (r.ok) osUser = (await r.json()).user;
  } catch { /* offline server or old build: one shared record */ }
  osUser ||= 'student';
  return osUser;
}

function key() { return PREFIX + (osUser || 'student'); }

function blank() { return { version: 1, active: null, learners: {} }; }

export function load() {
  try {
    const d = JSON.parse(localStorage.getItem(key()) || 'null');
    if (d && d.version === 1 && d.learners) return d;
  } catch { /* damaged record: start again rather than break the app */ }
  return blank();
}

function save(d) { localStorage.setItem(key(), JSON.stringify(d)); }

function newLearner(name) {
  return { name, created: new Date().toISOString(), lessons: {}, keys: {}, tests: [], tasks: {}, layout: 'en' };
}

/** The active learner, created on first use with the OS account's name. */
export function learner() {
  const d = load();
  if (!d.active || !d.learners[d.active]) {
    const id = 'l' + Date.now().toString(36);
    d.learners[id] = newLearner(prettyName(osUser || 'student'));
    d.active = id;
    save(d);
  }
  return { id: d.active, ...d.learners[d.active] };
}

export function learners() {
  const d = load();
  return Object.entries(d.learners).map(([id, l]) => ({ id, name: l.name, active: id === d.active }));
}

export function addLearner(name) {
  const d = load();
  const id = 'l' + Date.now().toString(36) + Math.floor(Math.random() * 1e4).toString(36);
  d.learners[id] = newLearner(name.trim().slice(0, 40) || 'Learner');
  d.active = id;
  save(d);
  return id;
}

export function switchLearner(id) {
  const d = load();
  if (d.learners[id]) { d.active = id; save(d); }
}

/** Delete a learner and their progress. If it was the active one, another learner (or a new one) takes over. */
export function removeLearner(id) {
  const d = load();
  if (!d.learners[id]) return;
  delete d.learners[id];
  if (d.active === id) d.active = Object.keys(d.learners)[0] || null;
  save(d);
}

export function update(fn) {
  learner(); // makes sure there is an active learner
  const d = load();
  fn(d.learners[d.active]);
  save(d);
  return d.learners[d.active];
}

export function rename(name) { update(l => { l.name = name.trim().slice(0, 40) || l.name; }); }

function prettyName(u) {
  if (!u || /^user\d+$/.test(u)) return 'Student';
  return u.charAt(0).toUpperCase() + u.slice(1);
}

/** Record a finished lesson or test. Returns the learner record after saving. */
export function recordLesson(lesson, st, starCount) {
  return update(l => {
    const prev = l.lessons[lesson.id] || { best_wpm: 0, best_acc: 0, stars: 0, tries: 0 };
    l.lessons[lesson.id] = {
      best_wpm: Math.max(prev.best_wpm, Math.round(st.wpm)),
      best_acc: Math.max(prev.best_acc, Math.round(st.accuracy)),
      stars: Math.max(prev.stars, starCount), tries: prev.tries + 1, last: new Date().toISOString(),
    };
    l.keys[lesson.layout] = mergeKeys(l.keys[lesson.layout] || {}, st.keys);
    if (lesson.kind === 'timed') {
      l.tests.push({ layout: lesson.layout, lesson: lesson.id, minutes: lesson.minutes, wpm: Math.round(st.wpm * 10) / 10,
        accuracy: Math.round(st.accuracy * 10) / 10, seconds: Math.round(st.seconds), date: new Date().toISOString() });
      l.tests = l.tests.slice(-100);
    }
    l.layout = lesson.layout;
  });
}

/** Best timed test that earns a certificate: at least 1 minute and 90% accuracy. */
export function bestTest(l, layout) {
  return (l.tests || []).filter(t => t.layout === layout && t.accuracy >= 90 && t.seconds >= 55)
    .sort((a, b) => b.wpm - a.wpm)[0] || null;
}

export function recordTask(id, result) {
  return update(l => {
    const prev = l.tasks[id] || {};
    l.tasks[id] = { done: prev.done || result.passed, passed: result.passed, score: result.score,
      total: result.total, last: new Date().toISOString(), doneAt: prev.doneAt || (result.passed ? new Date().toISOString() : null) };
  });
}

// ---------- IndexedDB: file handles for office tasks ----------
function idb() {
  return new Promise((res, rej) => {
    const r = indexedDB.open('khoj-skills', 1);
    r.onupgradeneeded = () => r.result.createObjectStore('handles');
    r.onsuccess = () => res(r.result);
    r.onerror = () => rej(r.error);
  });
}
async function tx(mode, fn) {
  const db = await idb();
  return new Promise((res, rej) => {
    const t = db.transaction('handles', mode);
    const req = fn(t.objectStore('handles'));
    t.oncomplete = () => res(req?.result);
    t.onerror = () => rej(t.error);
  });
}
const hkey = (task) => `${osUser || 'student'}:${load().active}:${task}`;
export const saveHandle = (task, h) => tx('readwrite', s => s.put(h, hkey(task))).catch(() => null);
export const getHandle = (task) => tx('readonly', s => s.get(hkey(task))).catch(() => null);
export const dropHandle = (task) => tx('readwrite', s => s.delete(hkey(task))).catch(() => null);
