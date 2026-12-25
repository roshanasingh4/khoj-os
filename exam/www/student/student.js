// Khoj OS exam page, served by the exam agent on this lab PC (127.0.0.1:8760). It polls the agent every second,
// saves every answer to the agent at once (the agent writes it to disk, then sends it to the exam server), and
// reports focus loss and idle time when the exam profile asks for them. There is no camera and no microphone.
import { addCatalog, t, getLang, setLang, onLang, applyI18n, esc, icon, confirm, LANGUAGES } from '/shared/khoj-os.js';
import { mount as mountCalc } from './calc.js';

// Strings: exam/i18n/<locale>.json, served at /i18n/ by the exam agent and the exam server.
await addCatalog('/i18n/');

const app = document.getElementById('app');
const KEYS = 'ABCDEFGH';
let st = null;          // the agent's latest view
let paper = null;       // the paper (kept between polls)
let answers = {};       // our working copy
let cur = 0;            // current question (layout "one")
let screen = '';        // what is drawn, so typing is never interrupted by a redraw
let reviewing = false;
let large = localStorage.getItem('khoj.exam.large') === '1';
let saving = 0;
let warned = new Set();
const timers = new Map();

async function call(path, body, method = 'POST') {
  const res = await fetch(path, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body ?? {}), cache: 'no-store' });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw Object.assign(new Error(data.error || res.statusText), { code: data.error, status: res.status });
  return data;
}
const event = (kind, detail = '') => call('/api/v1/event', { kind, detail }).catch(() => {});

// The language picker: the eight languages, each in its own script (as setup and the system bar show them).
let langPop = null;
function closeLangs() { langPop?.btn.setAttribute('aria-expanded', 'false'); langPop?.el.remove(); langPop = null; }
function openLangs(btn, done) {
  if (langPop?.btn === btn) { closeLangs(); return; }
  closeLangs();
  const el = document.createElement('div');
  el.className = 'k-pop';
  el.setAttribute('role', 'dialog');
  el.setAttribute('aria-label', t('ex.lang.pick'));
  el.innerHTML = `<p class="k-pop-title">${esc(t('ex.lang.pick'))}</p><ul class="k-menu" role="listbox">${LANGUAGES.map(l =>
    `<li><button class="k-menu-item" type="button" role="option" lang="${l.code}" data-lang="${l.code}" aria-selected="${l.code === getLang()}">
      <span>${esc(l.name)}</span>${l.code === getLang() ? icon('check', 'k-menu-end') : ''}</button></li>`).join('')}</ul>`;
  document.body.append(el);
  langPop = { el, btn };
  btn.setAttribute('aria-expanded', 'true');
  const r = btn.getBoundingClientRect();
  el.style.position = 'fixed';
  el.style.top = `${r.bottom + 6}px`;
  el.style.right = `${Math.max(8, innerWidth - r.right)}px`;
  el.querySelectorAll('[data-lang]').forEach(b => b.addEventListener('click', async () => { closeLangs(); await setLang(b.dataset.lang); done?.(b.dataset.lang); }));
  (el.querySelector('[aria-selected="true"]') || el.querySelector('button')).focus();
}
document.addEventListener('keydown', e => { if (e.key === 'Escape' && langPop) { const b = langPop.btn; closeLangs(); b.focus(); } });
document.addEventListener('pointerdown', e => { if (langPop && !langPop.el.contains(e.target) && !langPop.btn.contains(e.target)) closeLangs(); });
function langLabel() {
  const cur = LANGUAGES.find(l => l.code === getLang()) || LANGUAGES[0];
  return `${icon('language')}<span lang="${cur.code}">${esc(cur.name)}</span>`;
}

// Both languages side by side, or one, as the paper says.
function langs() {
  const l = paper?.profile?.language || 'both';
  return l === 'both' ? ['en', 'hi'] : [l];
}
function bi(text, cls = 'ex-text') {
  const ls = langs();
  const parts = ls.map(l => (text?.[l] ? `<div lang="${l}" class="${cls}">${esc(text[l])}</div>` : '')).filter(Boolean);
  if (!parts.length) { const any = text?.en || text?.hi || ''; return `<div class="${cls}">${esc(any)}</div>`; }
  return parts.length > 1 ? `<div class="ex-pair">${parts.join('')}</div>` : parts[0];
}
// Hindi-belt readers (hi, mr, gu) see a Hindi title first, everyone else English (docs/i18n.md, fallback chain).
const title = (x) => (['hi', 'mr', 'gu'].includes(getLang()) ? (x?.hi || x?.en) : (x?.en || x?.hi)) || '';

function fmtTime(ms) {
  const s = Math.max(0, Math.ceil(ms / 1000));
  const h = Math.floor(s / 3600), m = Math.floor((s % 3600) / 60), sec = s % 60;
  const two = n => String(n).padStart(2, '0');
  return h ? `${h}:${two(m)}:${two(sec)}` : `${two(m)}:${two(sec)}`;
}

function langButton() {
  return `<button class="k-btn k-btn--quiet ex-lang" type="button" data-act="lang" aria-haspopup="dialog" aria-expanded="false" title="${esc(t('ex.lang.pick'))}">${langLabel()}</button>`;
}

// ---------- Full-page states ----------

function panel(inner, { lang = true } = {}) {
  return `<div class="ex-center"><div class="ex-panel">${lang ? `<div class="ex-langs">${langButton()}</div>` : ''}<div class="ex-card">${inner}</div></div></div>`;
}

function rulesList(p, extra) {
  if (!p) return '';
  const r = [];
  r.push(['clock', t('ex.r.minutes', { n: p.timing.duration_minutes })]);
  if (extra > 0) r.push(['clock', t('ex.r.extra', { n: extra })]);
  r.push([p.internet.mode === 'allowlist' ? 'globe' : 'wifi-off', p.internet.mode === 'allowlist' ? t('ex.r.internet.list', { sites: p.internet.sites.join(', ') }) : t('ex.r.internet.off')]);
  r.push(['grid', p.apps.length ? t('ex.r.apps', { apps: p.apps.map(a => t('ex.app.' + a)).join(', ') }) : t('ex.r.apps.none')]);
  r.push([p.calculator === 'none' ? 'close' : 'plus', t('ex.r.calc.' + p.calculator)]);
  if (p.rough_pad) r.push(['edit', t('ex.r.pad')]);
  if (!p.devices.usb_storage) r.push(['shield', t('ex.r.usb')]);
  if (!p.devices.clipboard) r.push(['copy', t('ex.r.clip')]);
  if (p.navigation.layout === 'one' && !p.navigation.back) r.push(['back', t('ex.r.back.no')]);
  if (p.proctoring.focus_loss) r.push(['eye', t('ex.r.focus')]);
  r.push(['save', t('ex.r.save', { n: p.autosave_seconds })]);
  return `<h2 class="ex-rules-h">${esc(t('ex.rules'))}</h2>
    <ul class="ex-rules">${r.map(([i, s]) => `<li>${icon(i)}<span>${esc(s)}</span></li>`).join('')}</ul>`;
}

function drawLogin() {
  const p = st.profile;
  app.innerHTML = panel(`
    <p class="ex-school">${esc(t('ex.seat', { seat: st.seat || '–' }))}, ${esc(t('ex.computer', { host: st.host }))}</p>
    <h1 class="ex-title">${esc(title(st.title))}</h1>
    <form class="ex-roll" novalidate>
      <label for="roll">${esc(t('ex.roll'))}</label>
      <input id="roll" name="roll" autocomplete="off" autocapitalize="characters" spellcheck="false" inputmode="text" maxlength="24" required>
      <p class="ex-hint">${esc(t('ex.roll.hint'))}</p>
      <p class="ex-error" role="alert"></p>
      ${rulesList(p, 0)}
      <button class="k-btn k-btn--primary" type="submit">${esc(t('ex.start'))}</button>
    </form>`);
  const form = app.querySelector('form'), input = form.roll, err = form.querySelector('.ex-error');
  input.focus();
  form.addEventListener('submit', async e => {
    e.preventDefault();
    const roll = input.value.trim().toUpperCase();
    if (!/^[A-Za-z0-9/-]{1,24}$/.test(roll)) { err.textContent = t('ex.badroll'); return; }
    form.querySelector('button').disabled = true;
    form.querySelector('button').textContent = t('ex.checking');
    try { await call('/api/v1/login', { roll }); } catch (x) { err.textContent = x.code === 'bad_roll' ? t('ex.badroll') : x.message; form.querySelector('button').disabled = false; }
  });
}

function drawPending() {
  const reason = st.reason || 'roll_mismatch';
  const back = reason !== 'too_late';
  app.innerHTML = panel(`<h1 class="ex-title">${esc(t('ex.pending.title'))}</h1>
    <p class="ex-sub">${esc(t('ex.pending.' + reason, { roll: st.roll || st.login_roll || '' }))}</p>
    ${back ? `<div class="ex-back"><p>${esc(t('ex.notmine'))}</p>
      <button class="k-btn k-btn--primary" type="button" data-act="cancel">${esc(t('ex.notmine.btn'))}</button></div>` : ''}`);
  app.querySelector('[data-act="cancel"]')?.addEventListener('click', async e => {
    e.currentTarget.disabled = true;
    try { await call('/api/v1/login/cancel'); } catch { /* the next poll shows the state */ }
    screen = ''; poll();
  });
}

function drawMessage(h, body, big = '') {
  app.innerHTML = panel(`<h1 class="ex-title">${esc(h)}</h1>${big ? `<p class="ex-big" data-live="big">${esc(big)}</p>` : ''}<p class="ex-sub">${esc(body)}</p>`);
}

function drawSubmitted() {
  const r = st.results;
  let score = '';
  if (r) {
    score = `<h2 class="k-h2" style="margin-top:var(--k-s6)">${esc(t('ex.score'))}</h2>
      <p class="ex-score"><b>${r.total}</b><span>/ ${r.max} (${r.percent}%)</span></p>
      ${r.unmarked ? `<p class="ex-note">${esc(t('ex.score.pending', { n: r.unmarked }))}</p>` : ''}
      <ul class="ex-scores">${r.questions.map((q, i) => `<li>${i + 1}: ${q.score == null ? '…' : q.score} / ${q.marks}</li>`).join('')}</ul>`;
  }
  app.innerHTML = panel(`<h1 class="ex-title">${esc(t('ex.submitted.title'))}</h1>
    ${st.reason === 'time' ? `<p class="ex-sub">${esc(t('ex.timeup'))}</p>` : ''}
    <p class="ex-sub">${esc(t('ex.submitted.body'))}</p>
    <p class="ex-note">${esc(t('ex.seat', { seat: st.seat }))}, ${esc(st.roll || '')}</p>${score}`);
}

// ---------- The paper ----------

function strip() {
  const p = paper.profile;
  const tools = [];
  if (p.calculator !== 'none') tools.push(`<button class="k-btn" type="button" data-act="calc" aria-pressed="false">${esc(t('ex.tools.calc'))}</button>`);
  if (p.rough_pad) tools.push(`<button class="k-btn" type="button" data-act="pad" aria-pressed="false">${esc(t('ex.tools.pad'))}</button>`);
  if (p.accessibility.large_text || paper.large_text) tools.push(`<button class="k-btn k-btn--quiet" type="button" data-act="large">${esc(t(large ? 'ex.smaller' : 'ex.larger'))}</button>`);
  if (paper.read_aloud) tools.push(`<button class="k-btn k-btn--quiet" type="button" data-act="read">${esc(t('ex.read'))}</button>`);
  tools.push(langButton());
  return `<header class="ex-strip">
    <div class="ex-who"><b>${esc(title(paper.title))}</b><span>${esc(t('ex.seat', { seat: st.seat }))}, ${esc(st.roll)}</span></div>
    <div class="ex-tools">${tools.join('')}</div>
    <div class="ex-save" data-live="save" role="status"></div>
    <div class="ex-time" data-live="time"><b>--:--</b><span>${esc(t('ex.left'))}</span></div>
    <div class="ex-needle" data-live="needle"><i></i></div>
  </header>`;
}

function questionCard(q, i, total) {
  const a = answers[q.id] || {};
  const locked = isLocked(i);
  const marks = q.marks === 1 ? t('ex.mark1') : t('ex.marks', { n: q.marks });
  let body = '';
  if (q.type === 'mcq') {
    body = `<ul class="ex-opts" role="radiogroup" aria-label="${esc(t('ex.q', { n: i + 1, total }))}">${q.options.map((o, k) => `
      <li><label class="ex-opt" ${locked ? 'aria-disabled="true"' : ''}>
        <input type="radio" name="q-${esc(q.id)}" value="${o.i}" ${a.choice === o.i ? 'checked' : ''} ${locked ? 'disabled' : ''} data-q="${esc(q.id)}" data-i="${i}">
        <span class="ex-key" aria-hidden="true">${KEYS[k]}</span>${bi(o.text, '')}
      </label></li>`).join('')}</ul>`;
  } else if (q.type === 'numeric') {
    body = `<div class="ex-answer"><label for="a-${esc(q.id)}">${esc(t('ex.number'))}</label>
      <input id="a-${esc(q.id)}" inputmode="decimal" autocomplete="off" spellcheck="false" value="${esc(a.text || '')}" ${locked ? 'disabled' : ''} data-q="${esc(q.id)}" data-i="${i}"></div>`;
  } else {
    const code = q.type === 'practical';
    const val = a.text ?? (code ? q.starter || '' : '');
    body = `<div class="ex-answer"><label for="a-${esc(q.id)}">${esc(t(code ? 'ex.code' : 'ex.answer'))}</label>
      <textarea id="a-${esc(q.id)}" class="${code ? 'ex-code' : ''}" spellcheck="${code ? 'false' : 'true'}" autocomplete="off" ${code ? 'wrap="off"' : ''}
        ${locked ? 'disabled' : ''} data-q="${esc(q.id)}" data-i="${i}">${esc(val)}</textarea></div>`;
    if (q.rubric?.length) {
      body += `<div class="ex-rubric">${esc(t('ex.rubric'))}<ul>${q.rubric.map(r => `<li>${esc(title(r))}</li>`).join('')}</ul></div>`;
    }
  }
  return `<article class="ex-card" data-card="${i}">
    <div class="ex-qhead"><b>${esc(t('ex.q', { n: i + 1, total }))}</b><span>${esc(marks)}</span><span class="ex-grow"></span>
      ${a.flag ? `<span class="ex-flagged">${esc(t('ex.flagged'))}</span>` : ''}
      <button class="k-btn k-btn--quiet" type="button" data-act="flag" data-q="${esc(q.id)}" ${locked ? 'disabled' : ''}>${esc(t(a.flag ? 'ex.unflag' : 'ex.flag'))}</button></div>
    ${bi(q.text)}
    ${q.image ? `<img class="ex-img" src="/media/${esc(q.image)}" alt="">` : ''}
    ${locked ? `<p class="ex-hint">${esc(t('ex.locked'))}</p>` : ''}
    ${body}
  </article>`;
}

const oneAtATime = () => paper.profile.navigation.layout === 'one';
const noBack = () => oneAtATime() && !paper.profile.navigation.back;
const isLocked = (i) => noBack() && i < (st.locked_up_to || 0);
const answered = (q) => { const a = answers[q.id]; return !!a && (a.choice != null || (a.text || '').trim() !== ''); };

function drawPaper() {
  const qs = paper.questions, total = qs.length;
  const both = langs().length > 1;
  let main;
  if (reviewing) {
    const done = qs.filter(answered).length;
    main = `<article class="ex-card"><h1 class="ex-title">${esc(t('ex.review.title'))}</h1>
      <p class="ex-sub">${esc(t('ex.review.body', { done, total }))}</p>
      <ul class="ex-review">${qs.map((q, i) => `<li><button type="button" data-go="${i}" ${isLocked(i) ? 'disabled' : ''}>
        <span class="k-num">${i + 1}</span><span class="tx">${esc(title(q.text))}</span>
        <span class="st" ${answered(q) ? '' : 'data-blank'}>${esc(t(answered(q) ? 'ex.review.done' : 'ex.review.blank'))}${answers[q.id]?.flag ? `, ${esc(t('ex.flagged'))}` : ''}</span></button></li>`).join('')}</ul></article>`;
  } else if (oneAtATime()) {
    main = questionCard(qs[cur], cur, total);
  } else {
    main = qs.map((q, i) => questionCard(q, i, total)).join('');
  }
  const side = `<aside class="ex-side" data-live="side" hidden>
    ${paper.profile.calculator !== 'none' ? `<section class="ex-card" data-tool="calc" hidden><h2>${esc(t('ex.tools.calc'))}</h2><div data-calc></div></section>` : ''}
    ${paper.profile.rough_pad ? `<section class="ex-card" data-tool="pad" hidden><h2>${esc(t('ex.tools.pad'))}</h2>
      <textarea class="ex-pad" data-pad aria-label="${esc(t('ex.tools.pad'))}" spellcheck="false"></textarea><p class="ex-hint">${esc(t('ex.pad.hint'))}</p></section>` : ''}
  </aside>`;
  const last = cur === total - 1;
  const moves = reviewing
    ? `<button class="k-btn" type="button" data-act="unreview">${esc(t('ex.review.back'))}</button><button class="k-btn k-btn--primary" type="button" data-act="submit">${esc(t('ex.submit'))}</button>`
    : oneAtATime()
      ? `${!noBack() ? `<button class="k-btn" type="button" data-act="prev" ${cur === 0 ? 'disabled' : ''}>${esc(t('ex.prev'))}</button>` : ''}
         ${last ? '' : `<button class="k-btn k-btn--primary" type="button" data-act="next">${esc(t('ex.next'))}</button>`}
         ${last ? `<button class="k-btn k-btn--primary" type="button" data-act="${paper.profile.navigation.review ? 'review' : 'submit'}">${esc(t(paper.profile.navigation.review ? 'ex.review' : 'ex.submit'))}</button>` : ''}`
      : `<button class="k-btn k-btn--primary" type="button" data-act="${paper.profile.navigation.review ? 'review' : 'submit'}">${esc(t(paper.profile.navigation.review ? 'ex.review' : 'ex.submit'))}</button>`;
  app.innerHTML = `${strip()}
    <div class="ex-body ${both ? 'ex-both' : ''}"><div class="ex-col">
      <p class="ex-banner" data-live="banner" hidden></p>
      ${main}</div>${side}</div>
    <footer class="ex-foot"><nav class="ex-map" aria-label="Questions" data-live="map"></nav><div class="ex-moves">${moves}</div></footer>`;
  const calc = app.querySelector('[data-calc]');
  if (calc) mountCalc(calc, paper.profile.calculator, t);
  const pad = app.querySelector('[data-pad]');
  if (pad) {
    pad.value = localStorage.getItem('khoj.exam.pad.' + paper.exam) || '';
    pad.addEventListener('input', () => localStorage.setItem('khoj.exam.pad.' + paper.exam, pad.value));
  }
  drawMap();
  live();
}

function drawMap() {
  const nav = app.querySelector('[data-live="map"]');
  if (!nav) return;
  nav.innerHTML = paper.questions.map((q, i) => `<button type="button" data-go="${i}" ${answered(q) ? 'data-done' : ''} ${answers[q.id]?.flag ? 'data-flag' : ''}
    ${!reviewing && oneAtATime() && i === cur ? 'aria-current="true"' : ''} ${isLocked(i) || (noBack() && i > cur) ? 'disabled' : ''}
    aria-label="${esc(t('ex.q', { n: i + 1, total: paper.questions.length }))}">${i + 1}</button>`).join('');
}

// live updates the parts that change every second without redrawing the paper.
function live() {
  const time = app.querySelector('[data-live="time"]');
  if (time && st) {
    const left = st.remaining_ms;
    time.querySelector('b').textContent = fmtTime(left);
    time.querySelector('span').textContent = st.running || st.phase !== 'answering' ? t('ex.left') : t('ex.paused.short');
    const low = left < 5 * 60000;
    time.toggleAttribute('data-low', low);
    const n = app.querySelector('[data-live="needle"]');
    if (n) { n.style.setProperty('--left', `${st.limit_ms ? Math.max(0, Math.min(100, 100 * left / st.limit_ms)) : 100}%`); n.toggleAttribute('data-low', low); }
    for (const [mins, key] of [[5, 'ex.time5'], [1, 'ex.time1']]) {
      if (left <= mins * 60000 && left > (mins - 0.5) * 60000 && !warned.has(mins)) { warned.add(mins); banner(t(key)); }
    }
  }
  const save = app.querySelector('[data-live="save"]');
  if (save && st) {
    const state = saving ? 'saving' : (!st.online || st.unsent) ? 'local' : 'saved';
    save.dataset.state = state;
    save.textContent = t(state === 'saving' ? 'ex.saving' : state === 'local' ? 'ex.local' : 'ex.saved');
  }
  const b = app.querySelector('[data-live="banner"]');
  if (b && st && !st.online && !b.dataset.sticky) { b.hidden = false; b.textContent = t('ex.offline'); }
  else if (b && st?.online && !b.dataset.sticky) b.hidden = true;
}

function banner(text) {
  const b = app.querySelector('[data-live="banner"]');
  if (!b) return;
  b.hidden = false; b.textContent = text; b.dataset.sticky = '1';
  setTimeout(() => { delete b.dataset.sticky; live(); }, 15000);
}

// ---------- Saving ----------

function save(qid, idx, patch, delay = 0) {
  answers[qid] = { ...(answers[qid] || {}), ...patch };
  clearTimeout(timers.get(qid));
  const go = async () => {
    saving++; live();
    try { await call('/api/v1/answer', { qid, index: idx, answer: answers[qid] }, 'PUT'); }
    catch (e) { if (e.code === 'locked') banner(t('ex.locked')); }
    finally { saving--; live(); drawMap(); }
  };
  if (delay) timers.set(qid, setTimeout(go, delay)); else go();
}

async function flush() {
  const pending = [...timers.entries()];
  timers.clear();
  for (const [qid, h] of pending) {
    clearTimeout(h);
    try { await call('/api/v1/answer', { qid, index: paper.questions.findIndex(q => q.id === qid), answer: answers[qid] }, 'PUT'); } catch {}
  }
}

async function move(to) {
  await flush();
  if (noBack() && to > cur) await call('/api/v1/nav', { index: to }).catch(() => {});
  cur = Math.max(0, Math.min(paper.questions.length - 1, to));
  if (st) st.locked_up_to = Math.max(st.locked_up_to || 0, noBack() ? cur : 0);
  drawPaper();
  scrollTo(0, 0);
  app.querySelector('.ex-opts input, .ex-answer textarea, .ex-answer input')?.focus({ preventScroll: true });
}

async function submit() {
  await flush();
  const blank = paper.questions.filter(q => !answered(q)).length;
  const ok = await confirm({ title: t('ex.submit.q'), body: blank ? t('ex.submit.blank', { n: blank }) : t('ex.submit.body'), ok: t('ex.submit') });
  if (!ok) return;
  try { await call('/api/v1/submit'); } catch {}
  poll();
}

// ---------- Events ----------

app.addEventListener('change', e => {
  const el = e.target;
  if (el.type === 'radio' && el.dataset.q) save(el.dataset.q, +el.dataset.i, { choice: +el.value });
});
app.addEventListener('input', e => {
  const el = e.target;
  if ((el.tagName === 'TEXTAREA' || el.tagName === 'INPUT') && el.dataset.q && el.type !== 'radio') save(el.dataset.q, +el.dataset.i, { text: el.value }, 500);
});
app.addEventListener('keydown', e => {
  // Tab in a program answer indents instead of leaving the box.
  const el = e.target;
  if (e.key === 'Tab' && el.classList?.contains('ex-code') && !e.shiftKey) {
    e.preventDefault();
    const s = el.selectionStart;
    el.setRangeText('    ', s, el.selectionEnd, 'end');
    el.dispatchEvent(new Event('input', { bubbles: true }));
  }
});
app.addEventListener('click', async e => {
  const go = e.target.closest('[data-go]');
  if (go && !go.disabled) { reviewing = false; await move(+go.dataset.go); return; }
  const btn = e.target.closest('[data-act]');
  if (!btn) return;
  switch (btn.dataset.act) {
    case 'lang': openLangs(btn, code => event('language', code)); break;
    case 'prev': await move(cur - 1); break;
    case 'next': await move(cur + 1); break;
    case 'review': await flush(); reviewing = true; drawPaper(); scrollTo(0, 0); break;
    case 'unreview': reviewing = false; drawPaper(); break;
    case 'submit': await submit(); break;
    case 'flag': {
      const q = btn.dataset.q;
      save(q, paper.questions.findIndex(x => x.id === q), { flag: !answers[q]?.flag });
      drawPaper();
      break;
    }
    case 'calc': case 'pad': {
      const on = btn.getAttribute('aria-pressed') !== 'true';
      btn.setAttribute('aria-pressed', String(on));
      app.querySelector(`[data-tool="${btn.dataset.act}"]`).hidden = !on;
      const side = app.querySelector('[data-live="side"]');
      side.hidden = !side.querySelector('[data-tool]:not([hidden])');
      break;
    }
    case 'large': large = !large; localStorage.setItem('khoj.exam.large', large ? '1' : '0'); document.documentElement.classList.toggle('ex-large', large); drawPaper(); break;
    case 'read': readAloud(); break;
  }
});

function readAloud() {
  const synth = window.speechSynthesis;
  const q = oneAtATime() ? paper.questions[cur] : null;
  if (!synth || !synth.getVoices().length) { banner(t('ex.read.none')); return; }
  synth.cancel();
  const items = q ? [q] : paper.questions;
  for (const x of items) {
    for (const l of langs()) {
      const parts = [x.text?.[l], ...(x.options || []).map((o, k) => `${KEYS[k]}. ${o.text?.[l] || ''}`)].filter(Boolean);
      const u = new SpeechSynthesisUtterance(parts.join('. '));
      u.lang = l === 'hi' ? 'hi-IN' : 'en-IN';
      synth.speak(u);
    }
  }
}

// Focus loss and idle time, only when the profile asks for them.
let away = false, lastInput = Date.now(), idle = false;
function proctor() { return paper?.profile?.proctoring || {}; }
function lost(why) { if (!away && st?.phase === 'answering' && proctor().focus_loss) { away = true; event('focus_lost', why); } }
function back() { if (away) { away = false; event('focus_back'); } }
document.addEventListener('visibilitychange', () => (document.hidden ? lost('hidden') : back()));
addEventListener('blur', () => lost('blur'));
addEventListener('focus', back);
for (const ev of ['keydown', 'pointerdown', 'pointermove', 'wheel']) {
  addEventListener(ev, () => { lastInput = Date.now(); if (idle) { idle = false; event('active'); } }, { passive: true, capture: true });
}
setInterval(() => {
  const p = proctor();
  if (p.idle && st?.phase === 'answering' && !idle && Date.now() - lastInput > (p.idle_seconds || 180) * 1000) { idle = true; event('idle', `${p.idle_seconds}s`); }
}, 5000);

// Copy and paste between the exam and other apps, when the profile turns it off: text copied inside the page may
// be pasted inside it; anything else is refused and noted.
let inside = '';
document.addEventListener('copy', () => { inside = String(getSelection() || '') || document.activeElement?.value?.slice(document.activeElement.selectionStart, document.activeElement.selectionEnd) || ''; }, true);
document.addEventListener('cut', () => { inside = document.activeElement?.value?.slice(document.activeElement.selectionStart, document.activeElement.selectionEnd) || ''; }, true);
document.addEventListener('paste', e => {
  if (paper?.profile?.devices?.clipboard) return;
  const text = e.clipboardData?.getData('text/plain') || '';
  if (text && text === inside) return;
  e.preventDefault();
  banner(t('ex.paste'));
  event('paste_blocked', `${text.length} chars`);
}, true);
document.addEventListener('drop', e => { if (!paper?.profile?.devices?.clipboard) { e.preventDefault(); event('paste_blocked', 'drop'); } }, true);
document.addEventListener('dragover', e => { if (!paper?.profile?.devices?.clipboard) e.preventDefault(); }, true);

// ---------- Polling and drawing ----------

function render() {
  if (!st) return;
  document.documentElement.classList.toggle('ex-large', large || !!paper?.large_text && localStorage.getItem('khoj.exam.large') !== '0');
  const ph = st.phase;
  let key = ph + '|' + getLang();
  if (ph === 'answering') key += '|' + (paper?.hash || '');
  if (ph === 'pending' || ph === 'refused') key += '|' + st.reason;
  if (ph === 'submitted') key += '|' + JSON.stringify(st.results || null);
  if (ph === 'break' || ph === 'paused') key += '|';
  if (key === screen) { live(); tickBig(); return; }
  screen = key;
  switch (ph) {
    case 'answering': if (paper) drawPaper(); break;
    case 'login': drawLogin(); break;
    case 'pending': drawPending(); break;
    case 'refused': drawMessage(t('ex.refused.title'), t('ex.refused.' + (['already_submitted', 'key_changed'].includes(st.reason) ? st.reason : 'other'), { roll: st.login_roll || st.roll || '' })); break;
    case 'paused': drawMessage(t('ex.paused.title'), t('ex.paused.body'), fmtTime(st.remaining_ms)); break;
    case 'break': drawMessage(t('ex.break.title'), t('ex.break.body'), st.break_until ? fmtTime(new Date(st.break_until) - Date.now()) : ''); break;
    case 'submitting': drawMessage(t('ex.submitting.title'), t('ex.submitting.body')); break;
    case 'submitted': drawSubmitted(); break;
    case 'ended': drawMessage(t('ex.ended.title'), t('ex.ended.body')); break;
    case 'not_in_plan': drawMessage(t('ex.notinplan.title'), t('ex.notinplan.body', { host: st.host })); break;
    case 'no_server': drawMessage(t('ex.noserver.title'), t('ex.noserver.body')); break;
    case 'loading': drawMessage(t('ex.checking'), ''); break;
    default: drawMessage(t('ex.idle.title'), t('ex.idle.body'));
  }
  app.dataset.phase = ph;
  applyI18n(app);
}

function tickBig() {
  const big = app.querySelector('[data-live="big"]');
  if (!big) return;
  if (st.phase === 'paused') big.textContent = fmtTime(st.remaining_ms);
  if (st.phase === 'break' && st.break_until) big.textContent = fmtTime(new Date(st.break_until) - Date.now());
}

let polling = false;
async function poll() {
  if (polling) return;
  polling = true;
  try {
    const res = await fetch('/api/v1/state?have=' + encodeURIComponent(paper?.hash || '') + '&lang=' + getLang(), { cache: 'no-store' });
    const next = await res.json();
    if (next.paper) {
      paper = next.paper;
      if (screen.startsWith('answering')) screen = '';
    }
    if (next.answers && (!st || next.paper || st.exam !== next.exam)) {
      answers = { ...next.answers };
      if (noBackSafe(next)) cur = Math.min(Math.max(cur, next.locked_up_to || 0), (paper?.questions.length || 1) - 1);
    }
    if (!paper && next.phase === 'answering') next.phase = 'loading';
    st = next;
    render();
  } catch {
    // The agent restarts in a moment (it is a system service); keep the page as it is.
  } finally { polling = false; }
}
function noBackSafe(n) { return paper && paper.profile.navigation.layout === 'one' && !paper.profile.navigation.back; }

onLang(() => { screen = ''; render(); });
event('page_open');
poll();
setInterval(poll, 1000);
