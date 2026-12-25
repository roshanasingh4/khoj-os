// Progress and badges, kept only on this computer (localStorage). Nothing typed in a mission is stored.
const KEY = 'khoj.lifeskills.v1';

function read() {
  try {
    const v = JSON.parse(localStorage.getItem(KEY) || '{}');
    return { badges: v.badges || {}, tasks: v.tasks || {} };
  } catch {
    return { badges: {}, tasks: {} };
  }
}
function write(v) {
  try { localStorage.setItem(KEY, JSON.stringify(v)); } catch { /* storage full or off: progress is not kept */ }
}

export function badges() { return read().badges; }
export function hasBadge(id) { return Boolean(read().badges[id]); }
export function giveBadge(id) {
  const v = read();
  if (!v.badges[id]) v.badges[id] = new Date().toISOString();
  write(v);
}
export function doneTasks(id) { return new Set(read().tasks[id] || []); }
export function markTask(id, task) {
  const v = read();
  const s = new Set(v.tasks[id] || []);
  s.add(task);
  v.tasks[id] = [...s];
  write(v);
}
export function resetMission(id) {
  const v = read();
  delete v.tasks[id];
  write(v);
}
