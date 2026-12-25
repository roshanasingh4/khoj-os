// Home (today, streak, next goals), the student picker and the skill map.
import { t, esc, icon, dialog, getLang } from '/shared/khoj-os.js';
import * as store from '../store.js';
import { app, day, h, n, skillTitle, strandName, studentName, loadProfile, impactOn } from '../ctx.js';
import { termOf } from '../engine/impact.js';
import { startPlacement } from '../engine/placement.js';
import { streak, week, masteredThisWeek, nextGoals, mapCounts, nodeState } from '../engine/progress.js';
import { frontier } from '../engine/session.js';
import { goalCard } from './practice.js';
import { L } from '../i18n.js';

function ring(frac) {
  const r = 34, c = 2 * Math.PI * r, f = Math.max(0, Math.min(1, frac));
  return `<svg class="ring" viewBox="0 0 80 80" aria-hidden="true"><circle cx="40" cy="40" r="${r}" class="ring-bg"/>
    ${f > 0 ? `<circle cx="40" cy="40" r="${r}" class="ring-fg" stroke-dasharray="${(c * f).toFixed(1)} ${c.toFixed(1)}" transform="rotate(-90 40 40)"/>` : ''}</svg>`;
}

/** Tally marks: one chalk stroke per day practised in the last 7 days; a gap for days off. */
function tally(days) {
  let b = '';
  days.forEach((d, i) => {
    const x = 14 + i * 22;
    b += d.practised
      ? `<line x1="${x}" y1="12" x2="${x + (i === 4 ? 0 : 2)}" y2="52" class="tally-mark"/>`
      : `<circle cx="${x + 1}" cy="48" r="2.5" class="tally-off"/>`;
  });
  if (days.slice(0, 5).every(d => d.practised)) b += '<line x1="4" y1="44" x2="110" y2="18" class="tally-mark"/>';
  return `<svg class="tally" viewBox="0 0 160 64" aria-hidden="true">${b}</svg>`;
}

export async function viewHome(nav) {
  const p = app.profile, today = day();
  const daily = await store.daily(p.id);
  const rec = daily.find(r => r.date === today);
  const session = await store.getMeta('session:' + p.id);
  const live = session && session.day === today;
  const target = (live ? session.target : (p.minutes ?? 15) * 60);
  const doneSec = live ? session.active : 0;
  const finished = live && session.done;
  const st = streak(daily, today), wk = week(daily, today), learnt = masteredThisWeek(app.states, today);
  const goals = nextGoals(app.graph, app.states, 3);
  const all = await store.profiles();
  const minutesToday = Math.floor((rec?.seconds ?? 0) / 60);
  // The term check (school impact reports, only when the school opted in): one per term, a fresh level test.
  const cps = (await store.getMeta('checkpoints:' + p.id)) ?? [];
  const termCheck = p.counted !== false && !cps.some(c => c.term === termOf(today)) && await impactOn();
  app.main.innerHTML = `
    <div class="k-page home" data-testid="home">
      <header class="home-head">
        <h1 class="k-h1">${p.name ? h('home.hello', { name: p.name }) : h('home.hello.anon')}</h1>
        <div class="home-head-actions">
          ${all.length > 1 ? `<button class="k-btn k-btn--quiet" type="button" data-who>${h('home.switch')}</button>` : `<button class="k-btn k-btn--quiet" type="button" data-add>${h('home.add')}</button>`}
          <button class="k-btn" type="button" data-guardian data-testid="to-guardian">${icon('lock')}<span>${h('home.guardian')}</span></button>
        </div>
      </header>
      ${termCheck ? `<section class="term-check" aria-labelledby="tc-h" data-testid="term-check">
        <h2 class="k-h2" id="tc-h">${h('home.check')}</h2>
        <p class="muted">${h(cps.length ? 'home.check.body' : 'home.check.first')}</p>
        <button class="k-btn" type="button" data-check data-testid="start-check">${h('home.check.go')}</button>
      </section>` : ''}
      <section class="today">
        <div class="today-ring">${ring(doneSec / target)}<span class="today-ring-n">${esc(n(Math.floor(doneSec / 60)))}</span></div>
        <div class="today-body">
          <h2 class="k-h2">${h('home.today')}</h2>
          <p class="muted" data-testid="today-min">${h('home.today.min', { n: n(Math.max(minutesToday, Math.floor(doneSec / 60))), t: n(Math.round(target / 60)) })}</p>
          <button class="k-btn k-btn--primary today-go" type="button" data-start data-testid="start">${h(finished ? 'home.more' : live && session.items ? 'home.continue' : 'home.start')}</button>
          <div class="today-track">
            <span class="k-field-label" id="track-l">${h('home.track')}</span>
            <div class="k-seg" role="radiogroup" aria-labelledby="track-l">
              ${['mix', 'class'].map(k => `<button type="button" role="radio" aria-checked="${(p.track ?? 'mix') === k}" data-track="${k}">${h('home.track.' + k)}</button>`).join('')}
            </div>
            <p class="muted small">${h('home.track.' + (p.track ?? 'mix') + '.hint')}</p>
          </div>
        </div>
      </section>
      <section class="streak" aria-labelledby="streak-h">
        <h2 class="k-h2" id="streak-h">${h('home.streak')}</h2>
        ${tally(wk)}
        <p class="streak-n" data-testid="streak">${st ? h('home.streak.n', { n: n(st) }) : h('home.streak.0')}</p>
        <p class="muted small">${h('home.streak.rest')}</p>
      </section>
      <section class="next" aria-labelledby="next-h">
        <h2 class="k-h2" id="next-h">${h('home.goals')}</h2>
        <ul class="goals">${goals.map(goalCard).join('')}</ul>
      </section>
      <section class="week">
        <h2 class="k-h2">${h('home.week')}</h2>
        <p>${learnt.length === 1 ? h('home.week.one', { n: n(1) }) : learnt.length ? h('home.week.n', { n: n(learnt.length) }) : h('home.week.0')}</p>
        ${learnt.length ? `<p class="muted small">${learnt.slice(0, 4).map(s => esc(skillTitle(s.sid))).join('; ')}</p>` : ''}
        <button class="k-btn" type="button" data-map data-testid="to-map">${h('home.map')}</button>
      </section>
    </div>`;
  const $ = s => app.main.querySelector(s);
  $('[data-start]').addEventListener('click', () => nav(finished ? '#/session/more' : '#/session'));
  $('[data-map]').addEventListener('click', () => nav('#/map'));
  $('[data-check]')?.addEventListener('click', async () => {
    await store.setMeta('placement:' + p.id, { state: startPlacement(p.cls), current: null, check: true });
    nav('#/placement');
  });
  $('[data-guardian]').addEventListener('click', () => nav('#/guardian'));
  $('[data-who]')?.addEventListener('click', () => nav('#/who'));
  $('[data-add]')?.addEventListener('click', () => nav('#/new'));
  app.main.querySelectorAll('[data-track]').forEach(b => b.addEventListener('click', async () => {
    app.profile = { ...app.profile, track: b.dataset.track };
    await store.putProfile(app.profile);
    const s = await store.getMeta('session:' + p.id);
    if (s && s.day === today && !s.done) { s.track = b.dataset.track; s.focus = null; await store.setMeta('session:' + p.id, s); }
    viewHome(nav);
  }));
  $('[data-start]').focus();
}

export async function viewWho(nav) {
  const all = (await store.profiles()).sort((a, b) => a.created.localeCompare(b.created));
  app.main.innerHTML = `
    <div class="k-page pr-narrow">
      <h1 class="k-h1">${h('home.who')}</h1>
      <ul class="who">${all.map(p => `<li><button class="who-btn" type="button" data-pid="${esc(p.id)}">
        <span class="who-name">${esc(studentName(p))}</span><span class="muted">${h('g.class', { n: n(p.cls) })}</span></button></li>`).join('')}</ul>
      <button class="k-btn" type="button" data-add>${h('home.add')}</button>
    </div>`;
  app.main.querySelectorAll('[data-pid]').forEach(b => b.addEventListener('click', async () => {
    await loadProfile(b.dataset.pid);
    nav(app.profile.placed ? '#/home' : '#/placement');
  }));
  app.main.querySelector('[data-add]').addEventListener('click', () => nav('#/new'));
}

// NCERT book names as the Hindi editions print them; chapter titles are kept in English in the skill files, so other
// languages show the book, class and chapter number instead of an English title.
const BOOK_HI = { 'Math-Magic': 'गणित का जादू', 'Mathematics': 'गणित', 'Ganita Prakash': 'गणित प्रकाश' };
function chapterRef(r) {
  const lang = getLang(), title = typeof r.title === 'object' ? r.title[lang] : (lang === 'en' ? r.title : null);
  const book = lang === 'hi' ? (BOOK_HI[r.book] ?? r.book) : r.book;
  return title ? t('map.chapter.ref', { book, class: n(r.class), title })
    : t('map.chapter.num', { book, class: n(r.class), chapter: n(r.chapter) });
}

const STATE_KEY = { mastered: 'map.mastered', working: 'map.working', ready: 'map.ready', locked: 'map.locked' };

export function viewMap(nav) {
  const g = app.graph, fr = new Set(frontier(g, app.states).map(s => s.id)), c = mapCounts(g, app.states);
  const classes = Array.from({ length: g.maxGrade }, (_, i) => i + 1);
  app.main.innerHTML = `
    <div class="k-page map" data-testid="map">
      <header class="map-head">
        <div><h1 class="k-h1">${h('map.title')}</h1><p class="k-lede">${h('map.lede')}</p></div>
        <button class="k-btn" type="button" data-back>${icon('back')}<span>${h('sum.home')}</span></button>
      </header>
      <p class="map-count">${h('map.count', { m: n(c.mastered), t: n(c.total) })}</p>
      <ul class="map-legend">${Object.entries(STATE_KEY).map(([k, v]) => `<li><span class="node node--${k}" aria-hidden="true"></span>${h(v)}</li>`).join('')}</ul>
      <div class="map-grid" role="table" style="--cols:${classes.length}">
        <div class="map-row map-row--head" role="row"><span role="columnheader"></span>${classes.map(k => `<span role="columnheader">${h('map.class', { n: n(k) })}</span>`).join('')}</div>
        ${g.strands.map(s => {
          const sk = g.skills.filter(x => x.strand === s.id);
          return `<div class="map-row" role="row"><span class="map-strand" role="rowheader">${esc(L(s.name))}</span>${classes.map(k =>
            `<span class="map-cell" role="cell">${sk.filter(x => x.grade === k).map(x => {
              const ns = nodeState(g, app.states, x.id, fr);
              return `<button type="button" class="node node--${ns}" data-sid="${esc(x.id)}" aria-label="${esc(skillTitle(x))}: ${esc(t(STATE_KEY[ns]))}" title="${esc(skillTitle(x))}"></button>`;
            }).join('')}</span>`).join('')}</div>`;
        }).join('')}
      </div>
    </div>`;
  app.main.querySelector('[data-back]').addEventListener('click', () => nav('#/home'));
  app.main.querySelectorAll('.map-cell .node').forEach(b => b.addEventListener('click', async () => {
    const s = g.get(b.dataset.sid), ns = nodeState(g, app.states, s.id, fr);
    const ref = (s.ncert ?? []).map(chapterRef).join('\n');
    const needs = s.prereqs.map(p => skillTitle(p)).join(', ');
    const canPractise = ns !== 'locked';
    const { action } = await dialog({ title: skillTitle(s), iconName: ns === 'mastered' ? 'check' : 'info',
      body: [t('map.is.' + ns), `${strandName(s.strand)}, ${t('map.class', { n: n(s.grade) })}`,
        needs ? `${t('map.needs')}: ${needs}` : '', ref ? `${t('map.chapter')}: ${ref}` : ''].filter(Boolean).join('\n'),
      actions: [{ id: 'ok', label: t('close'), kind: canPractise ? '' : 'primary' },
        ...(canPractise ? [{ id: 'practise', label: t('map.practise'), kind: 'primary' }] : [])] });
    if (action !== 'practise') return;
    app.wantSkill = s.id;
    const session = await store.getMeta('session:' + app.profile.id);
    nav(session && session.day === day() && session.done ? '#/session/more' : '#/session');
  }));
}
