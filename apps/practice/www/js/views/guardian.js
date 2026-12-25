// The guardian view (behind the guardian PIN) and the printable report.
import { t, esc, icon, api, confirm, formatDate, getLang } from '/shared/khoj-os.js';
import * as store from '../store.js';
import { app, day, h, n, skillTitle, strandName, studentName, DEVA_KEY, loadProfile, postImpact } from '../ctx.js';
import { masteredThisWeek, levelSummary, week } from '../engine/progress.js';
import { addDays } from '../engine/mastery.js';
import { startPlacement } from '../engine/placement.js';
import { L, setDevaDigits } from '../i18n.js';

const UNLOCK_MS = 10 * 60 * 1000;
const unlocked = () => Date.now() < app.guardianUntil;

function pinForm(nav, then) {
  app.main.innerHTML = `
    <div class="k-page pr-narrow">
      <form class="pin" novalidate>
        <h1 class="k-h1">${icon('lock')} ${h('g.pin.title')}</h1>
        <p class="k-lede">${h('g.pin.body')}</p>
        <label class="k-field"><span class="k-field-label">${h('g.pin.label')}</span>
          <input class="k-input pin-input" type="password" inputmode="numeric" autocomplete="off" maxlength="8" data-testid="pin"></label>
        <p class="pin-err" role="alert" data-testid="pin-error"></p>
        <div class="row">
          <button class="k-btn k-btn--primary" type="submit" data-testid="pin-open">${h('g.pin.open')}</button>
          <button class="k-btn k-btn--quiet" type="button" data-back>${h('r.back')}</button>
        </div>
      </form>
    </div>`;
  const form = app.main.querySelector('form'), input = form.querySelector('input'), err = form.querySelector('.pin-err');
  form.querySelector('[data-back]').addEventListener('click', () => nav('#/home'));
  form.addEventListener('submit', async e => {
    e.preventDefault();
    err.textContent = '';
    try {
      await api('/api/policyd/v1/pin/check', { method: 'POST', body: { guardian_pin: input.value } });
      app.guardianUntil = Date.now() + UNLOCK_MS;
      then();
    } catch (x) {
      input.value = '';
      const d = x.data ?? {};
      if (x.status === 403) err.textContent = Number.isFinite(d.attempts_left) ? t('g.pin.wrong', { n: n(d.attempts_left) }) : t('g.pin.wrong0');
      else if (x.status === 429) err.textContent = t('g.pin.wait', { n: n(d.retry_after ?? 60) });
      else err.textContent = t('g.pin.unavailable');
      input.focus();
    }
  });
  input.focus();
}

async function data() {
  const p = app.profile, today = day();
  const daily = await store.daily(p.id);
  const byDay = new Map(daily.map(r => [r.date, r]));
  const days14 = Array.from({ length: 14 }, (_, i) => { const d = addDays(today, i - 13); return { date: d, minutes: Math.floor((byDay.get(d)?.seconds ?? 0) / 60) }; });
  const lvl = levelSummary(app.graph, app.states, p.cls);
  const strands = app.graph.strands.map(s => {
    const sk = app.graph.skills.filter(x => x.strand === s.id && x.grade <= Math.max(p.cls, lvl.workingClass));
    return { s, total: sk.length, mastered: sk.filter(x => app.states.get(x.id)?.mastered).length };
  }).filter(x => x.total);
  return { p, today, days14, lvl, strands, learnt: masteredThisWeek(app.states, today), wk: week(daily, today) };
}

function levelText(p, lvl) {
  if (lvl.done) return t('g.level.done', { w: n(lvl.workingClass) });
  const ws = strandName(lvl.workingStrand), ts = lvl.targetStrand ? strandName(lvl.targetStrand) : ws;
  if (lvl.gap <= 0) return t('g.level.ahead', { w: n(lvl.workingClass), ws });
  return `${t('g.level.text', { w: n(lvl.workingClass), ws, t: n(lvl.targetClass), ts })} ${t('g.level.behind')}`;
}

function minutesChart(days) {
  const max = Math.max(20, ...days.map(d => d.minutes)), W = 14 * 34, H = 120;
  const lang = getLang();
  const bars = days.map((d, i) => {
    const bh = Math.round((d.minutes / max) * (H - 30)), x = i * 34 + 6;
    const label = n(formatDate(new Date(d.date + 'T12:00:00'), { day: 'numeric' }));
    return `<rect x="${x}" y="${H - 18 - bh}" width="22" height="${Math.max(bh, d.minutes ? 2 : 0)}" rx="3" class="mc-bar"/>
      ${d.minutes ? `<text x="${x + 11}" y="${H - 22 - bh}" class="mc-n" text-anchor="middle">${esc(n(d.minutes))}</text>` : ''}
      <text x="${x + 11}" y="${H - 4}" class="mc-day" text-anchor="middle">${esc(label)}</text>`;
  }).join('');
  return `<svg class="mc" viewBox="0 0 ${W} ${H}" role="img" lang="${lang}" aria-label="${esc(t('g.minutes', { n: n(14) }))}"><line x1="0" x2="${W}" y1="${H - 18}" y2="${H - 18}" class="mc-axis"/>${bars}</svg>`;
}

function homeIdeas(lvl) {
  const ids = [...new Set([lvl.workingStrand, lvl.targetStrand].filter(Boolean))];
  return ids.map(id => { const s = app.graph.strands.find(x => x.id === id); return `<li><strong>${esc(L(s.name))}</strong><p>${esc(L(s.home))}</p></li>`; }).join('');
}

function strandTable(strands) {
  return `<table class="st"><thead><tr><th scope="col"></th><th scope="col">${h('r.mastered')}</th><th scope="col">${h('r.total')}</th></tr></thead><tbody>
    ${strands.map(x => `<tr><th scope="row">${esc(L(x.s.name))}</th><td><span class="st-bar"><span style="width:${Math.round(100 * x.mastered / x.total)}%"></span></span>${esc(n(x.mastered))}</td><td>${esc(n(x.total))}</td></tr>`).join('')}
  </tbody></table>`;
}

export function viewGuardian(nav) {
  if (!unlocked()) return pinForm(nav, () => viewGuardian(nav));
  return renderGuardian(nav);
}

async function renderGuardian(nav) {
  const d = await data(), p = d.p, deva = localStorage.getItem(DEVA_KEY) === '1';
  const total = d.days14.reduce((s, x) => s + x.minutes, 0);
  app.main.innerHTML = `
    <div class="k-page guardian" data-testid="guardian">
      <header class="map-head">
        <div><h1 class="k-h1">${h('g.title')}</h1>
          <p class="k-lede">${esc(studentName(p))}, ${h('g.class', { n: n(p.cls) })}</p></div>
        <div class="row">
          <button class="k-btn" type="button" data-print data-testid="to-report">${h('g.print')}</button>
          <button class="k-btn k-btn--quiet" type="button" data-close>${h('g.lock')}</button>
        </div>
      </header>
      <section class="g-sec">
        <h2 class="k-h2">${h('g.level', { name: studentName(p) })}</h2>
        <p class="g-level" data-testid="level">${esc(levelText(p, d.lvl))}</p>
      </section>
      <div class="g-cols">
        <section class="g-sec">
          <h2 class="k-h2">${h('g.minutes', { n: n(14) })}</h2>
          ${minutesChart(d.days14)}
          <p class="muted">${h('g.minutes.total', { n: n(total) })}</p>
        </section>
        <section class="g-sec">
          <h2 class="k-h2">${h('g.week')}</h2>
          ${d.learnt.length ? `<ul class="plain">${d.learnt.map(s => `<li>${esc(skillTitle(s.sid))}</li>`).join('')}</ul>` : `<p class="muted">${h('home.week.0')}</p>`}
        </section>
      </div>
      <section class="g-sec"><h2 class="k-h2">${h('g.strands')}</h2>${strandTable(d.strands)}</section>
      <section class="g-sec"><h2 class="k-h2">${h('g.home')}</h2><ul class="ideas">${homeIdeas(d.lvl)}</ul></section>
      <section class="g-sec g-settings">
        <h2 class="k-h2">${h('g.settings')}</h2>
        <div class="set"><span class="k-field-label" id="len-l">${h('g.length')}</span>
          <div class="k-seg" role="radiogroup" aria-labelledby="len-l">${[15, 20].map(m => `<button type="button" role="radio" aria-checked="${(p.minutes ?? 15) === m}" data-min="${m}">${h('g.length.n', { n: n(m) })}</button>`).join('')}</div></div>
        <div class="set"><span class="k-field-label" id="cls-l">${h('g.class.change')}</span>
          <div class="k-seg" role="radiogroup" aria-labelledby="cls-l">${[1, 2, 3, 4, 5, 6, 7, 8].map(c => `<button type="button" role="radio" aria-checked="${p.cls === c}" data-cls="${c}">${esc(n(c))}</button>`).join('')}</div></div>
        <div class="set"><span class="k-field-label" id="dg-l">${h('g.digits')}</span>
          <div class="k-seg" role="radiogroup" aria-labelledby="dg-l">
            <button type="button" role="radio" aria-checked="${!deva}" data-deva="0">${h('g.digits.latin')}</button>
            <button type="button" role="radio" aria-checked="${deva}" data-deva="1">${h('g.digits.deva')}</button></div></div>
        <div class="set"><span class="k-field-label" id="ct-l">${h('g.counted')}</span>
          <div class="k-seg" role="radiogroup" aria-labelledby="ct-l" data-testid="counted">
            <button type="button" role="radio" aria-checked="${p.counted !== false}" data-counted="1">${h('g.counted.yes')}</button>
            <button type="button" role="radio" aria-checked="${p.counted === false}" data-counted="0">${h('g.counted.no')}</button></div>
          <p class="muted small">${h('g.counted.hint')}</p></div>
        <div class="row">
          <button class="k-btn" type="button" data-redo>${h('g.redo')}</button>
          <button class="k-btn k-btn--danger" type="button" data-delete>${h('g.delete')}</button>
        </div>
      </section>
      <p class="muted small g-privacy">${h('g.privacy')}</p>
    </div>`;
  const $ = s => app.main.querySelector(s);
  $('[data-close]').addEventListener('click', () => { app.guardianUntil = 0; nav('#/home'); });
  $('[data-print]').addEventListener('click', () => nav('#/report'));
  const save = async patch => { app.profile = { ...app.profile, ...patch }; await store.putProfile(app.profile); renderGuardian(nav); };
  app.main.querySelectorAll('[data-min]').forEach(b => b.addEventListener('click', () => save({ minutes: Number(b.dataset.min) })));
  app.main.querySelectorAll('[data-cls]').forEach(b => b.addEventListener('click', () => save({ cls: Number(b.dataset.cls) })));
  app.main.querySelectorAll('[data-counted]').forEach(b => b.addEventListener('click', async () => {
    await save({ counted: b.dataset.counted === '1' });
    postImpact();
  }));
  app.main.querySelectorAll('[data-deva]').forEach(b => b.addEventListener('click', () => {
    localStorage.setItem(DEVA_KEY, b.dataset.deva); setDevaDigits(b.dataset.deva === '1'); renderGuardian(nav);
  }));
  $('[data-redo]').addEventListener('click', async () => {
    if (!await confirm({ title: t('g.redo.q'), body: t('g.redo.body') })) return;
    await store.setMeta('placement:' + p.id, { state: startPlacement(p.cls), current: null });
    await store.setMeta('session:' + p.id, undefined);
    nav('#/placement');
  });
  $('[data-delete]').addEventListener('click', async () => {
    if (!await confirm({ title: t('g.delete.q', { name: studentName(p) }), body: t('g.delete.body'), ok: t('g.delete.ok'), danger: true })) return;
    await store.deleteProfile(p.id);
    localStorage.removeItem('khoj.practice.profile');
    const rest = await store.profiles();
    app.profile = null; app.states = new Map();
    if (rest.length) await loadProfile(rest[0].id);
    postImpact();
    nav(rest.length ? '#/home' : '#/new');
  });
}

export async function viewReport(nav) {
  if (!unlocked()) return pinForm(nav, () => viewReport(nav));
  const d = await data(), p = d.p;
  const total = d.days14.reduce((s, x) => s + x.minutes, 0);
  app.main.innerHTML = `
    <div class="report" data-testid="report">
      <div class="report-actions no-print">
        <button class="k-btn k-btn--primary" type="button" data-print>${h('r.print')}</button>
        <button class="k-btn" type="button" data-back>${h('r.back')}</button>
      </div>
      <article class="sheet">
        <header class="sheet-head">
          <h1>${h('r.title')}</h1>
          <p>${esc(studentName(p))}, ${h('g.class', { n: n(p.cls) })}</p>
          <p class="muted">${h('r.date', { date: n(formatDate(new Date(), { day: 'numeric', month: 'long', year: 'numeric' })) })}</p>
        </header>
        <section><h2>${h('g.level', { name: studentName(p) })}</h2><p>${esc(levelText(p, d.lvl))}</p></section>
        <section><h2>${h('g.minutes', { n: n(14) })}</h2>${minutesChart(d.days14)}<p>${h('g.minutes.total', { n: n(total) })}</p></section>
        <section><h2>${h('g.week')}</h2>${d.learnt.length ? `<ul>${d.learnt.map(s => `<li>${esc(skillTitle(s.sid))}</li>`).join('')}</ul>` : `<p>${h('home.week.0')}</p>`}</section>
        <section><h2>${h('g.strands')}</h2>${strandTable(d.strands)}</section>
        <section><h2>${h('g.home')}</h2><ul class="ideas">${homeIdeas(d.lvl)}</ul></section>
      </article>
    </div>`;
  app.main.querySelector('[data-print]').addEventListener('click', () => window.print());
  app.main.querySelector('[data-back]').addEventListener('click', () => nav('#/guardian'));
}
