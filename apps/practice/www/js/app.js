// Maths practice: boot, routes and test hooks.
import { t, esc, onLang, setRouter } from '/shared/khoj-os.js';
import * as store from './store.js';
import { app, day, h, loadProfile, postDaily, stopTimer, PROFILE_KEY, DEVA_KEY } from './ctx.js';
import { buildGraph } from './engine/graph.js';
import { canonicalResponse } from './engine/answer.js';
import { addDays } from './engine/mastery.js';
import { setDevaDigits, L } from './i18n.js';
import { makeItem } from './engine/items.js';
import { renderItem } from './item.js';
import { viewNew, viewPlacement, viewSession } from './views/practice.js';
import { viewHome, viewWho, viewMap } from './views/home.js';
import { viewGuardian, viewReport } from './views/guardian.js';

app.main = document.getElementById('main');
setDevaDigits(localStorage.getItem(DEVA_KEY) === '1');

function fail(key) {
  app.main.innerHTML = `<div class="k-page pr-narrow"><h1 class="k-h1">${h('app.title')}</h1><p class="k-lede" role="alert" data-testid="fatal">${h(key)}</p></div>`;
}

const nav = hash => { if (location.hash === hash) route(); else location.hash = hash; };

let routing = Promise.resolve();
function route() { routing = routing.then(doRoute).catch(e => { console.error(e); fail('store.failed'); }); return routing; }

async function doRoute() {
  stopTimer();
  app.item = null;
  const r = location.hash.replace(/^#\/?/, '') || 'home';
  document.body.dataset.view = r.split('/')[0];
  window.scrollTo(0, 0);
  if (r === 'new') return viewNew(nav);
  if (!app.profile) {
    const all = await store.profiles();
    if (!all.length) return nav('#/new');
    const want = localStorage.getItem(PROFILE_KEY);
    await loadProfile(all.some(p => p.id === want) ? want : all[0].id);
  }
  if (r === 'who') return viewWho(nav);
  if (!app.profile.placed && r !== 'placement' && r !== 'guardian') return nav('#/placement');
  switch (r) {
    case 'placement': return viewPlacement(nav);
    case 'session': return viewSession(nav);
    case 'session/more': return viewSession(nav, { more: true });
    case 'map': return viewMap(nav);
    case 'guardian': return viewGuardian(nav);
    case 'report': return viewReport(nav);
    default: return viewHome(nav);
  }
}

async function boot() {
  let data;
  try {
    const res = await fetch('data/skills.json', { cache: 'no-cache' });
    if (!res.ok) throw new Error(res.status);
    data = await res.json();
    app.graph = buildGraph(data);
  } catch (e) { console.error(e); return fail('load.failed'); }
  try { await store.open(); } catch (e) { console.error(e); return fail('store.failed'); }
  addEventListener('hashchange', route);
  onLang(() => route());
  // The system bar's Home button leaves the app; nothing to intercept.
  setRouter(null);
  await route();
  postDaily();
  store.pruneAttempts(addDays(day(), -366)).catch(() => {});
}

/* Test hooks, only when the test flag is set on this computer (never in normal use). */
if (localStorage.getItem('khoj.practice.test') === '1') {
  const wrongOf = spec => {
    if (spec.kind === 'choice') return (spec.value + 1) % spec.n;
    if (spec.kind === 'multi') return Object.fromEntries(spec.parts.map(p => [p.key, String(wrongOf(p.spec))]));
    if (spec.kind === 'int' || spec.kind === 'pct') return String(Number(spec.value) + 1);
    if (spec.kind === 'time') return `${(spec.h % 12) + 1}:${String(spec.m).padStart(2, '0')}`;
    if (spec.kind === 'ratio') return `${spec.value[0] + 1}:${spec.value[1]}`;
    if (spec.kind === 'expr') return `${spec.value}+1`;
    return '987654';
  };
  window.__practice = {
    item() {
      const it = app.item;
      if (!it) return null;
      return { sid: it.skill.id, grade: it.skill.grade, b: it.skill.b, kind: it.item.answer.kind };
    },
    fill(right = true) {
      const it = app.item;
      if (!it) return false;
      it.ctl.setResponse(right ? canonicalResponse(it.item.answer) : wrongOf(it.item.answer));
      return true;
    },
    /** Show one item on the board (no state change), for screenshots of the pictures. */
    show(sid, seed = 1) {
      stopTimer();
      const skill = app.graph.get(sid), item = makeItem(skill, seed);
      app.main.innerHTML = `<div class="k-page pr-q"><header class="q-head"><h1 class="q-title">${esc(L(skill.title))}</h1></header>
        <div class="q" data-testid="item" data-sid="${esc(sid)}"></div></div>`;
      const ctl = renderItem(app.main.querySelector('.q'), item, { tag: t('q.new') });
      app.item = { item, ctl, skill };
      return { visual: item.visual?.type ?? null, kind: item.answer.kind };
    },
    skills: () => app.graph.skills.map(s => ({ id: s.id, gen: s.gen, grade: s.grade })),
    advance(sec) { app.timer?.add(sec); app.timer?.flush(); return !!app.timer; },
    ready: () => !!app.graph,
    /** The current profile's local checkpoints (school impact reports), to read or to move one to last term. */
    checkpoints: () => store.getMeta('checkpoints:' + app.profile.id),
    setCheckpoints: list => store.setMeta('checkpoints:' + app.profile.id, list),
  };
}

boot();
