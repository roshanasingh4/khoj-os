// Shared app state and small helpers for the views.
import { esc, t, api } from '/shared/khoj-os.js';
import * as store from './store.js';
import { today, dashboardDays } from './engine/progress.js';
import { handoffDays } from './engine/impact.js';
import { L, D } from './i18n.js';

export const app = {
  graph: null,        // engine/graph.js
  profile: null,      // the current student
  states: new Map(),  // skill states of the current student
  main: null,         // <main> element
  guardianUntil: 0,   // guardian view unlocked until (ms)
  item: null,         // { item, ctl } on screen, for the test hooks
  timer: null,        // active-time counter while practising
  wantSkill: null,    // "Practise this" on the skill map: the skill the next session starts with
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
  await postImpact();
}

/**
 * School impact reports (docs/contracts.md, "Impact reports" and "Maths practice"). The fleet agent's local API,
 * through khoj-web's same-origin proxy, says whether the school opted in: GET /api/fleet/v1/impact →
 * { "opt_in": true, ... }. Anything else (no proxy, no agent, an error, opt_in not true) means "not opted in":
 * nothing is sent and no term check is offered.
 */
const AGENT = '/api/fleet';
const agentBase = () => (localStorage.getItem('khoj.practice.test') === '1' && localStorage.getItem('khoj.practice.agent')) || AGENT;
let impactCache = null;
export async function impactOn() {
  if (impactCache && Date.now() - impactCache.at < 10 * 60 * 1000) return impactCache.on;
  let on = false;
  try { on = (await api(agentBase() + '/v1/impact', { timeout: 4000 })).opt_in === true; } catch { /* not opted in */ }
  impactCache = { at: Date.now(), on };
  return on;
}

/** Every profile's checkpoints on this computer, kept locally (meta `checkpoints:<pid>`). */
export async function allCheckpoints(profiles) {
  const out = new Map();
  for (const p of profiles) out.set(p.id, (await store.getMeta('checkpoints:' + p.id)) ?? []);
  return out;
}

/**
 * Hand the last 7 days' class totals to the fleet agent, which signs them into the impact day records. Each post
 * replaces what the agent holds for those dates until it signs them. Totals per class only: no profile, name or answer.
 */
export async function postImpact() {
  try {
    if (!(await impactOn())) return;
    const profiles = await store.profiles();
    const days = handoffDays(day(), profiles, await store.daily(), await allCheckpoints(profiles), 7);
    await api(agentBase() + '/v1/impact/practice', { method: 'POST', body: { days } });
  } catch { /* best-effort: the next post sends the same days again */ }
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
