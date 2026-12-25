// Shared app state and small helpers for the views.
import { esc, t, api } from '/shared/khoj-os.js';
import * as store from './store.js';
import { today, dashboardDays } from './engine/progress.js';
import { L, D } from './i18n.js';

export const app = {
  graph: null,        // engine/graph.js
  profile: null,      // the current student
  states: new Map(),  // skill states of the current student
  main: null,         // <main> element
  guardianUntil: 0,   // guardian view unlocked until (ms)
  item: null,         // { item, ctl } on screen, for the test hooks
  timer: null,        // active-time counter while practising
};

export const PROFILE_KEY = 'khoj.practice.profile';
export const DEVA_KEY = 'khoj.practice.deva';
export const day = () => today();

export const skillTitle = s => L((typeof s === 'string' ? app.graph.get(s) : s).title);
export const strandName = id => L(app.graph.strands.find(s => s.id === id)?.name);
export const studentName = p => (p?.name?.trim() ? p.name.trim() : t('anon'));
export const n = x => D(x);
export const h = (key, vars) => esc(t(key, vars));

export async function loadProfile(pid) {
  app.profile = await store.getProfile(pid);
  if (!app.profile) return null;
  localStorage.setItem(PROFILE_KEY, pid);
  app.states = await store.skillStates(pid);
  return app.profile;
}

/** Send the daily totals (minutes, skills learnt; summed over students) to policyd for the parent dashboard. */
export async function postDaily() {
  try {
    const days = dashboardDays(await store.daily(), day(), 7);
    if (days.length) await api('/api/policyd/v1/practice/daily', { method: 'POST', body: { days } });
  } catch { /* the dashboard link is best-effort; nothing is lost */ }
}

/**
 * Counts active practice time: seconds while the page is visible and the student did something in the last
 * 90 seconds. flush(seconds) is called every 10 s and when the page is hidden.
 */
export function startTimer(flush) {
  stopTimer();
  let pending = 0, last = Date.now();
  const poke = () => { last = Date.now(); };
  const evs = ['pointerdown', 'keydown', 'input'];
  evs.forEach(e => addEventListener(e, poke, true));
  const tick = setInterval(() => {
    if (document.visibilityState === 'visible' && Date.now() - last < 90000) pending += 1;
  }, 1000);
  const doFlush = () => { if (pending > 0) { const s = pending; pending = 0; flush(s); } };
  const fl = setInterval(doFlush, 10000);
  const hide = () => { if (document.visibilityState === 'hidden') doFlush(); };
  document.addEventListener('visibilitychange', hide);
  addEventListener('pagehide', doFlush);
  app.timer = {
    add(s) { pending += s; },
    pending: () => pending,
    flush: doFlush,
    stop() {
      doFlush(); clearInterval(tick); clearInterval(fl);
      evs.forEach(e => removeEventListener(e, poke, true));
      document.removeEventListener('visibilitychange', hide);
      removeEventListener('pagehide', doFlush);
    },
  };
  return app.timer;
}
export function stopTimer() { app.timer?.stop(); app.timer = null; }
