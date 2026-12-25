// Local storage in IndexedDB. Everything stays on this computer.
// Every answer is saved in one transaction with strict durability, so a power cut loses at most the answer
// being typed. Stores:
//   profiles  { id, name, cls, created, minutes, track, placed }
//   skills    { pid, sid, ...skill state }            key [pid, sid]
//   attempts  { id, pid, sid, day, correct, hinted }  item-level history, local only, pruned after a year
//   daily     { pid, date, seconds, items, right, mastered, sessions }  key [pid, date]
//   meta      { key, value }                          current session, placement in progress, settings

const DB = 'khoj-practice', VERSION = 1;
let db = null;

function req(r) { return new Promise((res, rej) => { r.onsuccess = () => res(r.result); r.onerror = () => rej(r.error); }); }
function done(tx) { return new Promise((res, rej) => { tx.oncomplete = () => res(); tx.onerror = () => rej(tx.error); tx.onabort = () => rej(tx.error || new Error('aborted')); }); }

export async function open() {
  if (db) return db;
  db = await new Promise((res, rej) => {
    const r = indexedDB.open(DB, VERSION);
    r.onupgradeneeded = () => {
      const d = r.result;
      d.createObjectStore('profiles', { keyPath: 'id' });
      d.createObjectStore('skills', { keyPath: ['pid', 'sid'] }).createIndex('pid', 'pid');
      const a = d.createObjectStore('attempts', { keyPath: 'id', autoIncrement: true });
      a.createIndex('pid', 'pid'); a.createIndex('day', 'day');
      d.createObjectStore('daily', { keyPath: ['pid', 'date'] }).createIndex('pid', 'pid');
      d.createObjectStore('meta', { keyPath: 'key' });
    };
    r.onsuccess = () => res(r.result);
    r.onerror = () => rej(r.error);
    r.onblocked = () => rej(new Error('blocked'));
  });
  if (navigator.storage?.persist) navigator.storage.persist().catch(() => {});
  return db;
}

const tx = (stores, mode = 'readonly') => db.transaction(stores, mode, mode === 'readwrite' ? { durability: 'strict' } : undefined);

export async function profiles() { return req(tx('profiles').objectStore('profiles').getAll()); }
export async function getProfile(id) { return req(tx('profiles').objectStore('profiles').get(id)); }
export async function putProfile(p) { const t = tx('profiles', 'readwrite'); t.objectStore('profiles').put(p); await done(t); }

export async function skillStates(pid) {
  const all = await req(tx('skills').objectStore('skills').index('pid').getAll(pid));
  return new Map(all.map(s => [s.sid, s]));
}
export async function daily(pid) {
  const s = tx('daily').objectStore('daily');
  return pid ? req(s.index('pid').getAll(pid)) : req(s.getAll());
}
export async function getMeta(key) { return (await req(tx('meta').objectStore('meta').get(key)))?.value; }
export async function setMeta(key, value) { const t = tx('meta', 'readwrite'); t.objectStore('meta').put({ key, value }); await done(t); }

/** Replace all skill states of a profile (after placement), and clear the placement in progress. */
export async function saveStates(pid, states, metaUpdates = {}) {
  const t = tx(['skills', 'meta'], 'readwrite'), s = t.objectStore('skills'), m = t.objectStore('meta');
  for (const st of states.values()) s.put({ ...st, pid });
  for (const [k, v] of Object.entries(metaUpdates)) v === undefined ? m.delete(k) : m.put({ key: k, value: v });
  await done(t);
}

/**
 * Save one answer atomically: the skill state, the attempt, today's totals and the session (or placement) record.
 * rec = { pid, day, state?, attempt?, seconds?, items?, right?, mastered?, sessions?, meta: { key: value|undefined } }
 */
export async function saveAnswer(rec) {
  const t = tx(['skills', 'attempts', 'daily', 'meta'], 'readwrite');
  if (rec.state) t.objectStore('skills').put({ ...rec.state, pid: rec.pid });
  if (rec.attempt) t.objectStore('attempts').add({ ...rec.attempt, pid: rec.pid, day: rec.day });
  if (rec.seconds || rec.items || rec.mastered || rec.sessions) {
    const ds = t.objectStore('daily');
    const cur = (await req(ds.get([rec.pid, rec.day]))) ?? { pid: rec.pid, date: rec.day, seconds: 0, items: 0, right: 0, mastered: 0, sessions: 0 };
    cur.seconds += rec.seconds ?? 0; cur.items += rec.items ?? 0; cur.right += rec.right ?? 0;
    cur.mastered += rec.mastered ?? 0; cur.sessions += rec.sessions ?? 0;
    ds.put(cur);
  }
  const m = t.objectStore('meta');
  for (const [k, v] of Object.entries(rec.meta ?? {})) v === undefined ? m.delete(k) : m.put({ key: k, value: v });
  await done(t);
}

/** Delete a profile and everything about it. */
export async function deleteProfile(pid) {
  const t = tx(['profiles', 'skills', 'attempts', 'daily', 'meta'], 'readwrite');
  t.objectStore('profiles').delete(pid);
  for (const name of ['skills', 'attempts', 'daily']) {
    const keys = await req(t.objectStore(name).index('pid').getAllKeys(pid));
    for (const k of keys) t.objectStore(name).delete(k);
  }
  for (const k of ['session:', 'placement:', 'checkpoints:']) t.objectStore('meta').delete(k + pid);
  await done(t);
}

/** Drop item-level attempts older than `before` ('YYYY-MM-DD'). */
export async function pruneAttempts(before) {
  const t = tx('attempts', 'readwrite');
  const keys = await req(t.objectStore('attempts').index('day').getAllKeys(IDBKeyRange.upperBound(before, true)));
  for (const k of keys) t.objectStore('attempts').delete(k);
  await done(t);
}
