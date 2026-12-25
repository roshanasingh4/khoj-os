// Khoj OS exam console: school admin and invigilator. Served by the exam server (port 8761) on the teacher's PC or
// the hub. One page, hash routes, no remote resources, no inline scripts.
import { addCatalog, t, getLang, setLang, onLang, esc, icon, dialog, confirm, toast, LANGUAGES } from '/shared/khoj-os.js';

// Strings: exam/i18n/<locale>.json, served at /i18n/ by the exam agent and the exam server.
await addCatalog('/i18n/');

const app = document.getElementById('app');
const $ = (s, r = app) => r.querySelector(s);
const $$ = (s, r = app) => [...r.querySelectorAll(s)];
const tx = (x) => (getLang() === 'hi' ? (x?.hi || x?.en) : (x?.en || x?.hi)) || '';
const when = (s) => (s ? new Date(s).toLocaleString(getLang() === 'hi' ? 'hi-IN' : 'en-IN', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }) : '');
const clock = (s) => (s ? new Date(s).toLocaleTimeString(getLang() === 'hi' ? 'hi-IN' : 'en-IN', { hour: '2-digit', minute: '2-digit', second: '2-digit' }) : '');
function mmss(ms) {
  const s = Math.max(0, Math.round(ms / 1000)); const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60), x = s % 60;
  return (h ? `${h}:${String(m).padStart(2, '0')}` : `${m}`) + `:${String(x).padStart(2, '0')}`;
}
const st = (s) => `<span class="c-st" data-s="${esc(s)}">${esc(t('st.' + s))}</span>`;

let me = null, school = '', poller = null;

async function api(path, { method = 'GET', body, raw, type } = {}) {
  const headers = {};
  let data;
  if (raw !== undefined) { headers['Content-Type'] = type || 'text/plain'; data = raw; }
  else if (body !== undefined) { headers['Content-Type'] = 'application/json'; data = JSON.stringify(body); }
  const res = await fetch(path, { method, headers, body: data, cache: 'no-store', credentials: 'same-origin' });
  const out = await res.json().catch(() => ({}));
  if (res.status === 401 && path !== '/api/v1/session') { me = null; route(); }
  if (!res.ok) throw Object.assign(new Error(out.message || out.error || res.statusText), { code: out.error, status: res.status, data: out });
  return out;
}
const fail = (e) => toast({ kind: 'error', title: t('error', { msg: e.message }) });

// ---------- Shell ----------

const NAV = [
  ['nav.run', [['exams', 'clock', 'nav.exams'], ['marking', 'check', 'nav.marking'], ['reports', 'books', 'nav.reports']]],
  ['nav.prepare', [['bank', 'search', 'nav.bank'], ['papers', 'books', 'nav.papers'], ['profiles', 'settings', 'nav.profiles', 'view']]],
  ['nav.school', [['seatplans', 'home', 'nav.seatplans', 'view'], ['devices', 'ethernet', 'nav.devices'], ['people', 'lock', 'nav.people', 'admin'], ['audit', 'eye', 'nav.audit', 'admin']]],
];

function shell(section, head, body) {
  const nav = NAV.map(([h, items]) => `<h3>${esc(t(h))}</h3>` + items
    .filter(([, , , need]) => need !== 'admin' || me.role === 'admin')
    .map(([id, ic, label]) => `<a href="#/${id}" ${section === id ? 'aria-current="page"' : ''}>${icon(ic)}<span>${esc(t(label))}</span></a>`).join('')).join('');
  app.innerHTML = `<div class="c-shell">
    <nav class="c-nav" aria-label="Sections"><div class="c-brand"><img src="/shared/khoj-logo.svg" alt="" width="28" height="28"><div>${esc(t('c.brand'))}<small>${esc(school)}</small></div></div>
      ${nav}<div class="c-grow"></div>
      <div class="c-me"><div>${esc(t('c.as'))} <b>${esc(me.display || me.name)}</b><br>${esc(t('role.' + me.role))}</div>
        <div class="c-btns"><button class="k-btn k-btn--quiet" data-act="lang" type="button" aria-haspopup="dialog" aria-expanded="false" title="${esc(t('c.lang.pick'))}">${langLabel()}</button>
        <button class="k-btn k-btn--quiet" data-act="signout" type="button">${esc(t('c.signout'))}</button></div></div></nav>
    <main class="c-main"><header class="c-head"><div class="c-head-in"><div class="c-grow"><h1>${head.title}</h1>${head.sub ? `<p>${head.sub}</p>` : ''}</div>
      ${head.actions ? `<div class="c-btns">${head.actions}</div>` : ''}</div></header>
      <div class="c-page">${body}</div></main></div>`;
}

// The language picker: the eight languages, each in its own script (as setup and the system bar show them).
let langPop = null;
function closeLangs() { langPop?.btn.setAttribute('aria-expanded', 'false'); langPop?.el.remove(); langPop = null; }
function openLangs(btn, done) {
  if (langPop?.btn === btn) { closeLangs(); return; }
  closeLangs();
  const el = document.createElement('div');
  el.className = 'k-pop';
  el.setAttribute('role', 'dialog');
  el.setAttribute('aria-label', t('c.lang.pick'));
  el.innerHTML = `<p class="k-pop-title">${esc(t('c.lang.pick'))}</p><ul class="k-menu" role="listbox">${LANGUAGES.map(l =>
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

function empty(ic, title, body, action = '') {
  return `<div class="c-empty">${icon(ic)}<b>${esc(title)}</b><span>${esc(body)}</span>${action}</div>`;
}

app.addEventListener('click', async e => {
  const a = e.target.closest('[data-act]');
  if (a?.dataset.act === 'lang') openLangs(a, () => route());
  if (a?.dataset.act === 'signout') { await api('/api/v1/logout', { method: 'POST', body: {} }).catch(() => {}); me = null; route(); }
  const row = e.target.closest('tr[data-href]');
  if (row && !e.target.closest('button, a, input')) location.hash = row.dataset.href;
});

// ---------- Sign in and first setup ----------

function loginPage(setup) {
  app.innerHTML = `<div class="c-login"><form class="c-card c-form" novalidate>
    <header><h2>${esc(t(setup ? 'setup.title' : 'login.title'))}</h2>${setup ? `<p>${esc(t('setup.body'))}</p>` : ''}</header>
    <div class="c-body c-form">
      ${setup ? `<label class="c-field"><span>${esc(t('setup.school'))}</span><input name="school" autocomplete="organization"></label>` : ''}
      <label class="c-field"><span>${esc(t('login.name'))}</span><input name="name" autocomplete="username" autocapitalize="off" spellcheck="false" required></label>
      <label class="c-field"><span>${esc(t('login.pw'))}</span><input name="password" type="password" autocomplete="${setup ? 'new-password' : 'current-password'}" required></label>
      <p class="c-error" role="alert"></p></div>
    <div class="c-foot"><span class="c-grow"></span><button class="k-btn" type="button" data-act="lang" aria-haspopup="dialog" aria-expanded="false" title="${esc(t('c.lang.pick'))}">${langLabel()}</button>
      <button class="k-btn k-btn--primary" type="submit">${esc(t(setup ? 'setup.go' : 'login.go'))}</button></div></form></div>`;
  const f = $('form');
  f.name.focus();
  f.addEventListener('submit', async e => {
    e.preventDefault();
    const err = $('.c-error');
    try {
      if (setup) await api('/api/v1/setup', { method: 'POST', body: { name: f.name.value.trim(), password: f.password.value, school: f.school.value } });
      else await api('/api/v1/login', { method: 'POST', body: { name: f.name.value.trim(), password: f.password.value } });
      me = null; route();
    } catch (x) {
      err.textContent = x.code === 'rate_limited' ? t('login.rate') : setup ? t('setup.weak') : t('login.wrong');
    }
  });
}

// ---------- Exams ----------

async function examsPage() {
  const [exams, papers, plans, profs] = await Promise.all([api('/api/v1/exams'), api('/api/v1/papers'), api('/api/v1/seatplans'), api('/api/v1/profiles')]);
  const rows = exams.map(e => `<tr data-href="#/exam/${esc(e.id)}"><td><b>${esc(tx(e.title))}</b><div class="sub mono">${esc(e.id)}</div></td>
    <td>${st(e.state)}</td><td class="sub">${esc(tx(e.profile))}</td><td class="n">${e.seats}</td><td class="n">${e.counts.submitted || 0}</td><td class="sub">${esc(when(e.started_at))}</td></tr>`).join('');
  const opt = (v, l) => `<option value="${esc(v)}">${esc(l)}</option>`;
  const form = papers.length && plans.length ? `<form class="c-card" id="newexam"><header><h2>${esc(t('exams.new'))}</h2></header><div class="c-body c-form"><div class="c-row">
    <label class="c-field"><span>${esc(t('exams.paper'))}</span><select name="paper_id">${papers.map(p => opt(p.paper.id, `${tx(p.paper.title)} (${p.paper.id})`)).join('')}</select></label>
    <label class="c-field"><span>${esc(t('exams.seatplan'))}</span><select name="seat_plan_id">${plans.map(p => opt(p.id, `${p.name} (${p.seats.length})`)).join('')}</select></label>
    <label class="c-field"><span>${esc(t('exams.profile'))}</span><select name="profile_id">${opt('', t('exams.profile.paper'))}${profs.profiles.map(p => opt(p.id, tx(p.name))).join('')}</select></label>
    <label class="c-field"><span>${esc(t('exams.grading'))}</span><select name="grading">${['cbse', 'kerala', 'none'].map(g => opt(g, t('grading.' + g))).join('')}</select></label>
    <label class="c-field"><span>${esc(t('exams.title.opt'))}</span><input name="title"></label></div></div>
    <div class="c-foot"><span class="c-grow"></span><button class="k-btn k-btn--primary" type="submit">${esc(t('exams.create'))}</button></div></form>` : '';
  shell('exams', { title: esc(t('exams.title')), sub: esc(t('exams.sub')) },
    (exams.length ? `<section class="c-card c-scroll"><table class="c-table"><thead><tr><th>${esc(t('exams.col.exam'))}</th><th>${esc(t('exams.col.state'))}</th>
      <th>${esc(t('exams.profile'))}</th><th class="n">${esc(t('exams.col.seats'))}</th><th class="n">${esc(t('exams.col.done'))}</th><th>${esc(t('exams.col.when'))}</th></tr></thead><tbody>${rows}</tbody></table></section>`
      : empty('clock', t('exams.empty'), t('exams.empty.body'))) + form);
  $('#newexam')?.addEventListener('submit', async e => {
    e.preventDefault();
    const f = e.target;
    try {
      const r = await api('/api/v1/exams', { method: 'POST', body: { paper_id: f.paper_id.value, seat_plan_id: f.seat_plan_id.value, profile_id: f.profile_id.value,
        grading: f.grading.value, title: f.title.value.trim() ? { en: f.title.value.trim() } : {} } });
      location.hash = '#/exam/' + r.id;
    } catch (x) { fail(x); }
  });
}

let selected = null;

async function examPage(id) {
  const e = await api('/api/v1/exams/' + encodeURIComponent(id));
  const actions = [];
  if (e.state === 'ready') actions.push(`<button class="k-btn k-btn--primary" data-x="start" type="button">${esc(t('live.start'))}</button>`);
  if (e.state === 'running') actions.push(`<button class="k-btn" data-x="pause" type="button">${esc(t('live.pause'))}</button>`);
  if (e.state === 'paused') actions.push(`<button class="k-btn k-btn--primary" data-x="resume" type="button">${esc(t('live.resume'))}</button>`);
  if (e.state === 'running' || e.state === 'paused') {
    actions.push(`<button class="k-btn" data-x="extend" type="button">${esc(t('live.extend'))}</button>`);
    actions.push(`<button class="k-btn k-btn--danger" data-x="stop" type="button">${esc(t('live.stop'))}</button>`);
  }
  if (e.state === 'ended') {
    if (e.profile.results === 'release') actions.push(e.released ? `<span class="c-pill">${esc(t('live.released'))}</span>` : `<button class="k-btn" data-x="release" type="button">${esc(t('live.release'))}</button>`);
    actions.push(`<a class="k-btn" href="#/marking/${esc(e.id)}">${esc(t('live.marking'))}</a>`, `<a class="k-btn k-btn--primary" href="#/reports/${esc(e.id)}">${esc(t('live.report'))}</a>`);
  }
  const counts = {};
  for (const s of e.seats) counts[s.status] = (counts[s.status] || 0) + 1;
  const order = ['answering', 'submitted', 'disconnected', 'pending', 'paused', 'break', 'not_started', 'absent'];
  const cols = Math.max(1, ...e.seats.map(s => s.col));
  const seat = (s) => {
    const left = s.limit_ms ? Math.round(100 * s.remaining_ms / s.limit_ms) : 0;
    return `<button class="c-seat" type="button" data-seat="${esc(s.seat)}" data-s="${esc(s.status)}" aria-pressed="${selected === s.seat}"
      style="grid-row:${s.row + 1};grid-column:${s.col};--left:${left}%">
      <span class="id">${esc(s.seat)}<small>${esc(s.device || '')}</small></span>
      <span class="roll">${esc(s.roll || s.pending_roll || '')}</span>${st(s.status)}
      ${s.status === 'answering' || s.status === 'disconnected' || s.status === 'paused' ? `<span class="flagline k-num">${esc(t('live.left', { t: mmss(s.remaining_ms) }))}${s.focus_lost ? `, ${esc(t('live.focus', { n: s.focus_lost }))}` : ''}</span>` : ''}
      <span class="bar"><i></i></span></button>`;
  };
  const body = `<section class="c-card"><div class="c-body c-counts">${order.filter(k => counts[k]).map(k => `<div><b>${counts[k]}</b><span>${esc(t('st.' + k))}</span></div>`).join('')}
      <div><b>${e.questions}</b><span>${esc(t('papers.questions'))}</span></div><div><b>${e.profile.timing.duration_minutes + e.extra_minutes}</b><span>${esc(t('live.minutes'))}</span></div></div></section>
    <div class="c-split" style="margin-top:1.5rem"><section class="c-card"><div class="c-floor" style="--cols:${cols}"><div class="c-front">${esc(t('live.front'))}</div>${e.seats.map(seat).join('')}</div></section>
      <aside class="c-card c-detail" id="detail"></aside></div>`;
  shell('exams', { title: esc(tx(e.title)), sub: `${st(e.state)} <span class="sub mono">${esc(e.id)}</span>, ${esc(tx(e.profile.name))}`, actions: actions.join('') }, body);
  drawDetail(e);
  $$('[data-seat]').forEach(b => b.addEventListener('click', () => { selected = b.dataset.seat; $$('[data-seat]').forEach(x => x.setAttribute('aria-pressed', String(x === b))); drawDetail(e); }));
  $$('[data-x]').forEach(b => b.addEventListener('click', () => examAct(e, b.dataset.x)));
}

async function examAct(e, act) {
  try {
    let body = {};
    if (act === 'stop' && !await confirm({ title: t('live.stop.q'), body: t('live.stop.body'), ok: t('live.stop'), danger: true })) return;
    if (act === 'start' && !await confirm({ title: t('live.start.q'), body: t('live.start.body'), ok: t('live.start') })) return;
    if (act === 'extend') {
      const r = await dialog({ title: t('live.extend'), body: t('live.extend.body'), fields: [{ id: 'm', label: t('live.minutes'), type: 'number' }],
        actions: [{ id: 'cancel', label: t('cancel') }, { id: 'ok', label: t('live.extend'), kind: 'primary' }] });
      if (r.action !== 'ok') return;
      body = { minutes: +r.values.m };
    }
    await api(`/api/v1/exams/${encodeURIComponent(e.id)}/${act}`, { method: 'POST', body });
    route();
  } catch (x) { fail(x); }
}

// Plain checks for what the lab PC reported about its lockdown.
function lockChecks(l, p) {
  if (!l) return '';
  const bad = v => !v || /fail|unreach|refused|error/.test(v);
  const items = [
    [t('chk.rules'), !bad(l.policyd) && !/unsupported/.test(l.policyd)],
    [t(p?.internet?.mode === 'allowlist' ? 'chk.sites' : 'chk.net'), l.firewall === 'on'],
    [t(p?.devices?.usb_storage ? 'chk.usb.on' : 'chk.usb'), p?.devices?.usb_storage ? true : /^blocked/.test(l.usb || '')],
    [t('chk.screen'), !bad(l.kiosk)],
  ];
  return `<ul class="c-checks-list">${items.map(([label, ok]) => `<li data-ok="${ok ? 1 : 0}">${icon(ok ? 'check' : 'alert')}<span>${esc(label)}${ok ? '' : ` <span class="sub">${esc(t('chk.not'))}</span>`}</span></li>`).join('')}</ul>`;
}

// Event details in plain words: reason codes become sentences, technical lockdown details stay in the export.
function evDetail(v) {
  if (!v.detail || ['lockdown', 'page_open', 'login', 'submitted', 'submit_click'].includes(v.kind)) return '';
  if (v.kind === 'lockdown_failed') return t('chk.ask');
  let d = v.detail;
  for (const code of ['roll_mismatch', 'other_device', 'too_late', 'already_submitted', 'key_changed']) d = d.replace(code, t('why.' + code));
  d = d.replace(/\bseat ([A-Z0-9-]+)/i, (_, x) => t('why.seat', { seat: x }));
  if (/^\d+ chars$/.test(d)) d = t('why.chars', { n: d.split(' ')[0] });
  return d;
}

async function drawDetail(e) {
  const el = document.getElementById('detail');
  if (!el) return;
  const s = e.seats.find(x => x.seat === selected);
  if (!s) { el.innerHTML = `<div class="c-body sub">${esc(t('live.pick'))}</div>`; return; }
  const live = e.state === 'running' || e.state === 'paused';
  const lock = lockChecks(s.lockdown, e.profile);
  const btns = [];
  if (s.pending) btns.push(`<button class="k-btn k-btn--primary" data-s="approve" type="button">${esc(t('live.s.approve'))}</button>`, `<button class="k-btn" data-s="deny" type="button">${esc(t('live.s.deny'))}</button>`);
  if (live && ['answering', 'disconnected', 'paused'].includes(s.status)) {
    btns.push(s.status === 'paused' ? `<button class="k-btn" data-s="resume" type="button">${esc(t('live.s.resume'))}</button>` : `<button class="k-btn" data-s="pause" type="button">${esc(t('live.s.pause'))}</button>`);
    btns.push(`<button class="k-btn" data-s="extend" type="button">${esc(t('live.s.extend'))}</button>`, `<button class="k-btn k-btn--danger" data-s="submit" type="button">${esc(t('live.s.submit'))}</button>`);
  }
  if (e.state !== 'ended') btns.push(`<button class="k-btn k-btn--quiet" data-s="assign" type="button">${esc(t('live.s.assign'))}</button>`);
  el.innerHTML = `<header><h2>${esc(t('live.seat', { seat: s.seat }))}</h2>${st(s.status)}</header><div class="c-body c-form">
    ${s.pending ? `<p class="c-note" data-kind="warn">${esc(t('pend.' + s.pending.reason, { roll: s.roll || s.pending_roll, seat: s.pending.seat }))}</p>` : ''}
    <dl><dt>${esc(t('live.roll'))}</dt><dd class="k-num">${esc(s.roll || s.pending_roll || '–')}${s.name ? `, ${esc(s.name)}` : ''}</dd>
      <dt>${esc(t('live.time'))}</dt><dd class="k-num">${esc(mmss(s.remaining_ms))}</dd>
      <dt>${esc(t('papers.questions'))}</dt><dd>${esc(t('live.answered', { n: s.answered, total: s.total }))}</dd>
      <dt>${esc(t('live.device'))}</dt><dd><span class="c-st" data-s="${s.device_online ? 'on' : 'off'}">${esc(s.device || '–')}</span></dd>
      <dt>${esc(t('live.lastseen'))}</dt><dd class="k-num">${esc(clock(s.last_seen))}</dd>
      ${s.extra_minutes ? `<dt>${esc(t('live.extra'))}</dt><dd>+${s.extra_minutes} min</dd>` : ''}
      ${lock ? `<dt>${esc(t('live.lock'))}</dt><dd>${lock}</dd>` : ''}</dl>
    ${btns.length ? `<div class="c-btns">${btns.join('')}</div>` : ''}
    <div class="c-sep"></div><h3 style="font-weight:600">${esc(t('live.events'))}</h3><ul class="c-events" id="events"><li class="sub">…</li></ul></div>`;
  $$('[data-s]', el).forEach(b => b.addEventListener('click', () => seatAct(e, s, b.dataset.s)));
  const roll = s.roll || s.pending_roll;
  const evs = roll ? await api(`/api/v1/exams/${encodeURIComponent(e.id)}/events?roll=${encodeURIComponent(roll)}`).catch(() => []) : [];
  const list = evs[0]?.events || [];
  const ul = document.getElementById('events');
  if (ul) ul.innerHTML = list.length ? list.slice().reverse().map(v => `<li><time>${esc(clock(v.at))}</time><span>${esc(t('ev.' + v.kind) === 'ev.' + v.kind ? v.kind : t('ev.' + v.kind))}${evDetail(v) ? ` <span class="sub">${esc(evDetail(v))}</span>` : ''}${v.by !== 'pc' && v.by !== 'server' ? ` <span class="sub">(${esc(v.by)})</span>` : ''}</span></li>`).join('')
    : `<li class="sub">${esc(t('live.noevents'))}</li>`;
}

async function seatAct(e, s, act) {
  try {
    let body = {};
    if (act === 'submit' && !await confirm({ title: t('live.s.submit.q', { roll: s.roll }), body: t('live.s.submit.body'), ok: t('live.s.submit'), danger: true })) return;
    if (act === 'extend') {
      const r = await dialog({ title: t('live.s.extend'), fields: [{ id: 'm', label: t('live.minutes'), type: 'number' }], actions: [{ id: 'cancel', label: t('cancel') }, { id: 'ok', label: t('live.s.extend'), kind: 'primary' }] });
      if (r.action !== 'ok') return;
      body = { minutes: +r.values.m };
    }
    if (act === 'assign') {
      const r = await dialog({ title: t('live.s.assign'), fields: [{ id: 'd', label: t('live.s.assign.label') }], actions: [{ id: 'cancel', label: t('cancel') }, { id: 'ok', label: t('save'), kind: 'primary' }] });
      if (r.action !== 'ok') return;
      body = { device: r.values.d.trim() };
    }
    await api(`/api/v1/exams/${encodeURIComponent(e.id)}/seats/${encodeURIComponent(s.seat)}/${act}`, { method: 'POST', body });
    route();
  } catch (x) { fail(x); }
}

// ---------- Question bank ----------

const HELP = `CSV  id,type,class,subject,chapter,marks,negative,text_en,text_hi,option1_en,option1_hi,…,option8_hi,answer,tolerance,image,rubric,starter
     answer: the correct option's letter (A-H) or the number. rubric: "text | marks; text | marks".

JSON {"questions": [{"id","type":"mcq|numeric|short|practical","text":{"en","hi"},"options":[{"en","hi"}],"correct":0,
      "value":3.14,"tolerance":0.01,"marks":1,"rubric":[{"text":{"en"},"marks":2}],"image":"<uploaded name>","tags":{"class":10,"subject","chapter"}}]}

MD   ## py-loop-01
     type: mcq
     class: 10
     subject: IT
     chapter: Python
     en: Which keyword starts a loop?
     hi: कौन-सा शब्द लूप शुरू करता है?
     - [ ] if | if
     - [x] for | for
     (numeric: answer: 42, tolerance: 0.5; short or practical: rubric: Correct output | 2)`;

async function bankPage() {
  const q = new URLSearchParams(location.hash.split('?')[1] || '');
  const data = await api('/api/v1/bank?' + q.toString());
  const sel = (name, list, label) => `<label class="c-field"><span>${esc(label)}</span><select name="${name}"><option value="">${esc(t('all'))}</option>
    ${list.map(v => `<option ${q.get(name) === v ? 'selected' : ''}>${esc(v)}</option>`).join('')}</select></label>`;
  const rows = data.questions.map(x => `<tr><td class="mono">${esc(x.id)}</td><td><div class="c-qtext">${esc(x.text.en || '')}</div>${x.text.hi ? `<div class="c-qtext" lang="hi">${esc(x.text.hi)}</div>` : ''}
    ${x.image ? `<img src="/media/${esc(x.image)}" alt="" style="max-height:4rem;margin-top:.5rem;border-radius:4px">` : ''}</td>
    <td>${esc(t('type.' + x.type))}</td><td class="n">${x.marks}</td><td class="sub">${[x.tags.class || '', x.tags.subject, x.tags.chapter].filter(Boolean).map(esc).join(', ')}</td>
    <td><button class="k-btn k-btn--quiet" data-del="${esc(x.id)}" type="button">${esc(t('delete'))}</button></td></tr>`).join('');
  shell('bank', { title: esc(t('bank.title')), sub: esc(t('bank.sub')) }, `
    <form class="c-card" id="filter"><div class="c-body c-row">
      <label class="c-field"><span>${esc(t('bank.filter'))}</span><input name="q" value="${esc(q.get('q') || '')}"></label>
      ${sel('class', data.classes, t('bank.class'))}${sel('subject', data.subjects, t('bank.subject'))}${sel('chapter', data.chapters, t('bank.chapter'))}</div></form>
    ${data.questions.length ? `<section class="c-card c-scroll"><table class="c-table"><thead><tr><th>${esc(t('bank.col.id'))}</th><th>${esc(t('bank.col.q'))}</th><th>${esc(t('bank.col.type'))}</th>
      <th class="n">${esc(t('bank.col.marks'))}</th><th>${esc(t('bank.col.tags'))}</th><th></th></tr></thead><tbody>${rows}</tbody></table></section>`
      : empty('search', t('bank.empty'), t('bank.empty.body'))}
    <form class="c-card" id="imp"><header><h2>${esc(t('bank.import'))}</h2></header><div class="c-body c-form"><div class="c-row">
      <label class="c-field"><span>${esc(t('bank.format'))}</span><select name="format"><option value="csv">CSV</option><option value="json">JSON</option><option value="md">Markdown</option></select></label>
      <label class="c-field"><span>${esc(t('bank.file'))}</span><input type="file" name="file" accept=".csv,.json,.md,.txt,text/*,application/json"></label>
      <label class="c-field"><span>${esc(t('bank.prefix'))}</span><input name="prefix" value="q" spellcheck="false"></label></div>
      <label class="c-field"><span>${esc(t('bank.paste'))}</span><textarea name="text" spellcheck="false"></textarea></label>
      <label class="c-check"><input type="checkbox" name="replace"><span>${esc(t('bank.replace'))}</span></label>
      <div id="impres"></div>
      <details><summary>${esc(t('bank.help'))}</summary><pre class="c-answer">${esc(HELP)}</pre></details></div>
      <div class="c-foot"><label class="k-btn">${esc(t('bank.image'))}<input type="file" id="img" accept="image/png,image/jpeg,image/gif,image/webp" hidden></label>
        <span class="c-grow"></span><button class="k-btn k-btn--primary" type="submit">${esc(t('import'))}</button></div></form>`);
  $('#filter').addEventListener('change', e => {
    const f = e.currentTarget, p = new URLSearchParams();
    for (const n of ['q', 'class', 'subject', 'chapter']) if (f[n].value) p.set(n, f[n].value);
    location.hash = '#/bank?' + p.toString();
  });
  $('#imp').addEventListener('submit', async e => {
    e.preventDefault();
    const f = e.target;
    const text = f.file.files[0] ? await f.file.files[0].text() : f.text.value;
    try {
      const r = await api(`/api/v1/bank/import?format=${f.format.value}&prefix=${encodeURIComponent(f.prefix.value || 'q')}${f.replace.checked ? '&replace=1' : ''}`, { method: 'POST', raw: text });
      $('#impres').innerHTML = `<p class="c-note">${esc(t('bank.result', { added: r.added, replaced: r.replaced, skipped: r.skipped.length }))}</p>
        ${r.problems.length ? `<p class="c-note" data-kind="bad"><b>${esc(t('bank.problems'))}</b><br>${r.problems.map(p => esc((p.line ? p.line + ': ' : '') + p.msg)).join('<br>')}</p>` : ''}`;
      if (r.added || r.replaced) setTimeout(route, 1500);
    } catch (x) { fail(x); }
  });
  $('#img').addEventListener('change', async e => {
    const file = e.target.files[0];
    if (!file) return;
    try {
      const r = await api('/api/v1/media', { method: 'POST', raw: await file.arrayBuffer(), type: 'application/octet-stream' });
      $('#impres').innerHTML = `<p class="c-note mono">${esc(t('bank.image.done', { name: r.name }))}</p>`;
    } catch (x) { fail(x); }
  });
  $$('[data-del]').forEach(b => b.addEventListener('click', async () => {
    if (!await confirm({ title: t('delete') + ' ' + b.dataset.del + '?', ok: t('delete'), danger: true })) return;
    try { await api('/api/v1/bank/' + encodeURIComponent(b.dataset.del), { method: 'DELETE' }); route(); } catch (x) { fail(x); }
  }));
}

// ---------- Papers ----------

async function papersPage() {
  const [papers, bank, profs] = await Promise.all([api('/api/v1/papers'), api('/api/v1/bank'), api('/api/v1/profiles')]);
  const byId = Object.fromEntries(profs.profiles.map(p => [p.id, p]));
  const rows = papers.map(({ paper: p, marks }) => `<tr><td><b>${esc(tx(p.title))}</b><div class="sub mono">${esc(p.id)}</div></td><td class="n">${p.question_ids.length}</td>
    <td class="n">${marks}</td><td>${esc(tx(byId[p.profile_id]?.name) || p.profile_id)}</td></tr>`).join('');
  const qrows = bank.questions.map(q => `<label class="c-check" data-tags="${esc([q.tags.class, q.tags.subject, q.tags.chapter].join('|'))}">
    <input type="checkbox" name="q" value="${esc(q.id)}" data-marks="${q.marks}"><span><span class="mono">${esc(q.id)}</span> ${esc(tx(q.text).slice(0, 90))}
    <span class="sub">${esc(t('type.' + q.type))}, ${q.marks}</span></span></label>`).join('');
  shell('papers', { title: esc(t('papers.title')), sub: esc(t('papers.sub')) }, `
    ${papers.length ? `<section class="c-card c-scroll"><table class="c-table"><thead><tr><th>${esc(t('papers.col.paper'))}</th><th class="n">${esc(t('papers.col.q'))}</th>
      <th class="n">${esc(t('papers.col.marks'))}</th><th>${esc(t('papers.col.profile'))}</th></tr></thead><tbody>${rows}</tbody></table></section>` : empty('books', t('papers.empty'), t('papers.empty.body'))}
    <form class="c-card" id="paper"><header><h2>${esc(t('papers.new'))}</h2></header><div class="c-body c-form"><div class="c-row">
      <label class="c-field"><span>${esc(t('papers.id'))}</span><input name="id" required pattern="[A-Za-z0-9][A-Za-z0-9._-]{0,63}" spellcheck="false"></label>
      <label class="c-field"><span>${esc(t('papers.title.en'))}</span><input name="ten"></label>
      <label class="c-field"><span>${esc(t('papers.title.hi'))}</span><input name="thi" lang="hi"></label>
      <label class="c-field"><span>${esc(t('exams.profile'))}</span><select name="profile">${profs.profiles.map(p => `<option value="${esc(p.id)}">${esc(tx(p.name))}</option>`).join('')}</select></label>
      <label class="c-field"><span>${esc(t('bank.class'))}</span><input name="class" type="number" min="1" max="12"></label>
      <label class="c-field"><span>${esc(t('bank.subject'))}</span><input name="subject"></label></div>
      <div class="c-row"><label class="c-field"><span>${esc(t('papers.instr.en'))}</span><textarea name="ien" style="font-family:inherit"></textarea></label>
      <label class="c-field"><span>${esc(t('papers.instr.hi'))}</span><textarea name="ihi" lang="hi" style="font-family:inherit"></textarea></label></div>
      <fieldset class="c-set"><legend>${esc(t('papers.questions'))} <span class="sub" id="picked"></span></legend><div class="c-form" style="max-height:24rem;overflow:auto">${qrows || esc(t('bank.empty'))}</div></fieldset></div>
      <div class="c-foot"><span class="c-grow"></span><button class="k-btn k-btn--primary" type="submit">${esc(t('save'))}</button></div></form>`);
  const f = $('#paper');
  const count = () => { const c = $$('input[name=q]:checked', f); $('#picked').textContent = t('papers.picked', { n: c.length, m: c.reduce((s, x) => s + +x.dataset.marks, 0) }); };
  f.addEventListener('change', count); count();
  f.addEventListener('submit', async e => {
    e.preventDefault();
    try {
      await api('/api/v1/papers/' + encodeURIComponent(f.id.value.trim()), { method: 'PUT', body: {
        title: { en: f.ten.value.trim(), hi: f.thi.value.trim() }, instructions: { en: f.ien.value.trim(), hi: f.ihi.value.trim() }, profile_id: f.profile.value,
        question_ids: $$('input[name=q]:checked', f).map(x => x.value), tags: { class: +f.class.value || 0, subject: f.subject.value.trim() } } });
      toast({ title: t('saved') }); route();
    } catch (x) { fail(x); }
  });
}

// ---------- Profiles ----------

const PFIELDS = [
  ['prof.apps', [['apps', 'apps']]],
  ['sec.net', [['internet.mode', 'sel', ['off', 'allowlist'], 'prof.internet.', 'prof.internet'], ['internet.sites', 'lines', 'prof.sites']]],
  ['prof.devices', [['devices.usb_storage', 'bool', 'prof.usb'], ['devices.printing', 'bool', 'prof.printing'], ['devices.screenshots', 'bool', 'prof.screenshots'], ['devices.clipboard', 'bool', 'prof.clipboard']]],
  ['prof.timing', [['timing.duration_minutes', 'int', 'prof.duration'], ['timing.start', 'sel', ['fixed', 'flexible'], 'prof.start.', 'prof.start'], ['timing.grace_minutes', 'int', 'prof.grace'], ['timing.breaks', 'breaks', 'prof.breaks']]],
  ['prof.order', [['order.shuffle_questions', 'bool', 'prof.shuffleq'], ['order.shuffle_options', 'bool', 'prof.shuffleo']]],
  ['prof.nav', [['navigation.layout', 'sel', ['one', 'all'], 'prof.layout.', 'prof.layout'], ['navigation.back', 'bool', 'prof.back'], ['navigation.review', 'bool', 'prof.review']]],
  ['prof.save', [['autosave_seconds', 'int', 'prof.autosave'], ['on_disconnect', 'sel', ['pause', 'run'], 'prof.disc.', 'prof.disc']]],
  ['prof.access', [['accessibility.large_text', 'bool', 'prof.large'], ['accessibility.screen_reader', 'bool', 'prof.reader'], ['accessibility.read_aloud', 'bool', 'prof.readaloud']]],
  ['sec.paper', [['language', 'sel', ['both', 'en', 'hi'], 'prof.lang.', 'prof.lang'], ['calculator', 'sel', ['none', 'basic', 'scientific'], 'prof.calc.', 'prof.calc'], ['rough_pad', 'bool', 'prof.pad']]],
  ['prof.proctor', [['proctoring.focus_loss', 'bool', 'prof.focus'], ['proctoring.idle', 'bool', 'prof.idle'], ['proctoring.idle_seconds', 'int', 'prof.idlesec']]],
  ['sec.results', [['results', 'sel', ['immediate', 'release', 'never'], 'prof.results.', 'prof.results'], ['marking.negative', 'bool', 'prof.negative']]],
];
const getPath = (o, p) => p.split('.').reduce((x, k) => x?.[k], o);
function setPath(o, p, v) { const ks = p.split('.'); let x = o; ks.slice(0, -1).forEach(k => { x[k] ??= {}; x = x[k]; }); x[ks.at(-1)] = v; }

function profileForm(p, apps, ro) {
  const field = ([path, kind, a, b, c]) => {
    const v = getPath(p, path);
    const dis = ro ? 'disabled' : '';
    if (kind === 'apps') return `<div class="c-checks">${apps.map(x => `<label class="c-check"><input type="checkbox" data-path="apps" value="${x}" ${v?.includes(x) ? 'checked' : ''} ${dis}><span>${esc(t('app.' + x))}</span></label>`).join('')}</div>`;
    if (kind === 'bool') return `<label class="c-check"><input type="checkbox" data-path="${path}" data-k="bool" ${v ? 'checked' : ''} ${dis}><span>${esc(t(a))}</span></label>`;
    if (kind === 'int') return `<label class="c-field"><span>${esc(t(a))}</span><input type="number" data-path="${path}" data-k="int" value="${v ?? ''}" ${dis}></label>`;
    if (kind === 'lines') return `<label class="c-field"><span>${esc(t(a))}</span><textarea data-path="${path}" data-k="lines" ${dis}>${esc((v || []).join('\n'))}</textarea></label>`;
    if (kind === 'breaks') return `<label class="c-field"><span>${esc(t(a))}</span><textarea data-path="${path}" data-k="breaks" style="min-height:4rem" ${dis}>${esc((v || []).map(x => `${x.after_minutes}, ${x.minutes}`).join('\n'))}</textarea></label>`;
    if (kind === 'sel') return `<label class="c-field"><span>${esc(t(c))}</span>
      <select data-path="${path}" ${dis}>${a.map(o => `<option value="${o}" ${v === o ? 'selected' : ''}>${esc(t(b + o))}</option>`).join('')}</select></label>`;
    return '';
  };
  return `<div class="c-row">
      <label class="c-field"><span>${esc(t('prof.id'))}</span><input name="id" value="${esc(p.id || '')}" ${p.id ? 'readonly' : ''} spellcheck="false" required></label>
      <label class="c-field"><span>${esc(t('prof.name.en'))}</span><input data-path="name.en" value="${esc(p.name?.en || '')}" ${ro ? 'disabled' : ''}></label>
      <label class="c-field"><span>${esc(t('prof.name.hi'))}</span><input data-path="name.hi" lang="hi" value="${esc(p.name?.hi || '')}" ${ro ? 'disabled' : ''}></label></div>
    ${PFIELDS.map(([legend, fs]) => `<fieldset class="c-set"><legend>${esc(t(legend))}</legend><div class="c-row">${fs.map(field).join('')}</div>
      ${legend === 'prof.proctor' ? `<p class="c-note">${esc(t('prof.nocamera'))}</p>` : ''}</fieldset>`).join('<div class="c-sep"></div>')}`;
}

function readProfile(form, base) {
  const p = structuredClone(base);
  p.apps = $$('input[data-path=apps]:checked', form).map(x => x.value);
  for (const el of $$('[data-path]', form)) {
    const path = el.dataset.path;
    if (path === 'apps') continue;
    const k = el.dataset.k;
    const v = k === 'bool' ? el.checked : k === 'int' ? +el.value : k === 'lines' ? el.value.split('\n').map(s => s.trim()).filter(Boolean)
      : k === 'breaks' ? el.value.split('\n').map(s => s.split(',').map(n => +n.trim())).filter(x => x.length === 2 && x[0]).map(([a, m]) => ({ after_minutes: a, minutes: m })) : el.value;
    setPath(p, path, v);
  }
  return p;
}

async function profilesPage() {
  const id = location.hash.split('/')[2];
  const data = await api('/api/v1/profiles');
  const ro = me.role !== 'admin';
  const cur = id === 'new' ? { ...structuredClone(data.default), id: '' } : data.profiles.find(p => p.id === id);
  const list = data.profiles.map(p => `<tr data-href="#/profiles/${esc(p.id)}"><td><b>${esc(tx(p.name))}</b><div class="sub mono">${esc(p.id)}</div></td>
    <td class="n">${p.timing.duration_minutes} min</td><td class="sub">${esc(t('prof.internet.' + p.internet.mode))}, ${esc(t('prof.calc.' + p.calculator))}, ${esc(t('prof.layout.' + p.navigation.layout))}</td></tr>`).join('');
  shell('profiles', { title: esc(t('prof.title')), sub: esc(t('prof.sub')), actions: ro ? '' : `<a class="k-btn" href="#/profiles/new">${esc(t('prof.new'))}</a>` }, `
    <section class="c-card c-scroll"><table class="c-table"><tbody>${list}</tbody></table></section>
    ${cur ? `<form class="c-card" id="prof"><header><h2>${esc(tx(cur.name) || t('prof.new'))}</h2>${ro ? `<p>${esc(t('prof.readonly'))}</p>` : ''}</header>
      <div class="c-body c-form">${profileForm(cur, data.apps, ro)}</div>
      ${ro ? '' : `<div class="c-foot">${cur.id ? `<button class="k-btn k-btn--quiet" type="button" id="pdel">${esc(t('delete'))}</button>` : ''}<span class="c-grow"></span><button class="k-btn k-btn--primary" type="submit">${esc(t('save'))}</button></div>`}</form>` : ''}`);
  const f = $('#prof');
  if (!f || ro) return;
  f.addEventListener('submit', async e => {
    e.preventDefault();
    const p = readProfile(f, cur);
    try { const r = await api('/api/v1/profiles/' + encodeURIComponent(f.id.value.trim()), { method: 'PUT', body: p }); toast({ title: t('saved') }); location.hash = '#/profiles/' + r.id; route(); }
    catch (x) { fail(x); }
  });
  $('#pdel')?.addEventListener('click', async () => {
    if (!await confirm({ title: t('delete') + '?', ok: t('delete'), danger: true })) return;
    try { await api('/api/v1/profiles/' + encodeURIComponent(cur.id), { method: 'DELETE' }); location.hash = '#/profiles'; } catch (x) { fail(x); }
  });
}

// ---------- Seat plans ----------

function planCSV(p) {
  const head = 'seat,row,col,device,roll,name,extra_minutes,read_aloud,large_text';
  const q = (s) => (/[",\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s);
  return [head, ...(p?.seats || []).map(s => [s.id, s.row, s.col, s.device || '', s.roll || '', s.name || '', s.extra_minutes || '', s.read_aloud ? 'yes' : '', s.large_text ? 'yes' : ''].map(x => q(String(x))).join(','))].join('\n');
}

async function seatsPage() {
  const id = location.hash.split('/')[2];
  const plans = await api('/api/v1/seatplans');
  const ro = me.role !== 'admin';
  const cur = id === 'new' ? { id: '', name: '', seats: [] } : plans.find(p => p.id === id) || plans[0];
  const list = plans.map(p => `<tr data-href="#/seatplans/${esc(p.id)}"><td><b>${esc(p.name)}</b><div class="sub mono">${esc(p.id)}</div></td><td class="n">${p.seats.length}</td></tr>`).join('');
  const dis = ro ? 'disabled' : '';
  const seatRow = (s = {}) => `<tr>
    <td><input class="c-cell" data-c="id" value="${esc(s.id || '')}" aria-label="${esc(t('seats.col.seat'))}" spellcheck="false" style="width:4.5rem" ${dis}></td>
    <td><input class="c-cell" data-c="row" type="number" min="1" value="${s.row || ''}" aria-label="${esc(t('seats.col.row'))}" style="width:4rem" ${dis}></td>
    <td><input class="c-cell" data-c="col" type="number" min="1" value="${s.col || ''}" aria-label="${esc(t('seats.col.col'))}" style="width:4rem" ${dis}></td>
    <td><input class="c-cell mono" data-c="device" value="${esc(s.device || '')}" aria-label="${esc(t('seats.col.device'))}" spellcheck="false" ${dis}></td>
    <td><input class="c-cell" data-c="roll" value="${esc(s.roll || '')}" aria-label="${esc(t('seats.col.roll'))}" spellcheck="false" style="width:7rem" ${dis}></td>
    <td><input class="c-cell" data-c="name" value="${esc(s.name || '')}" aria-label="${esc(t('seats.col.name'))}" ${dis}></td>
    <td><input class="c-cell" data-c="extra_minutes" type="number" min="0" value="${s.extra_minutes || ''}" aria-label="${esc(t('seats.col.extra'))}" style="width:4.5rem" ${dis}></td>
    <td><label class="c-check"><input type="checkbox" data-c="read_aloud" ${s.read_aloud ? 'checked' : ''} ${dis}><span class="sr">${esc(t('seats.col.read'))}</span></label></td>
    <td><label class="c-check"><input type="checkbox" data-c="large_text" ${s.large_text ? 'checked' : ''} ${dis}><span class="sr">${esc(t('seats.col.large'))}</span></label></td>
    <td>${ro ? '' : `<button class="k-btn k-btn--quiet" type="button" data-del-row aria-label="${esc(t('seats.remove'))}">${esc(t('seats.remove'))}</button>`}</td></tr>`;
  const table = `<table class="c-table c-edit"><thead><tr><th>${esc(t('seats.col.seat'))}</th><th>${esc(t('seats.col.row'))}</th><th>${esc(t('seats.col.col'))}</th>
    <th>${esc(t('seats.col.device'))}</th><th>${esc(t('seats.col.roll'))}</th><th>${esc(t('seats.col.name'))}</th><th>${esc(t('seats.col.extra'))}</th>
    <th>${esc(t('seats.col.read'))}</th><th>${esc(t('seats.col.large'))}</th><th></th></tr></thead><tbody id="seatrows">${(cur?.seats || []).map(seatRow).join('')}</tbody></table>`;
  shell('seatplans', { title: esc(t('seats.title')), sub: esc(t('seats.sub')), actions: ro ? '' : `<a class="k-btn" href="#/seatplans/new">${esc(t('seats.new'))}</a>` }, `
    ${plans.length ? `<section class="c-card"><table class="c-table"><tbody>${list}</tbody></table></section>` : empty('home', t('seats.empty'), t('seats.empty.body'))}
    ${cur ? `<section class="c-card"><header><h2>${esc(cur.name || t('seats.new'))}</h2></header>
      <form class="c-body c-form" id="plan"><div class="c-row"><label class="c-field"><span>${esc(t('seats.id'))}</span><input name="id" value="${esc(cur.id)}" ${cur.id ? 'readonly' : ''} spellcheck="false" required ${dis}></label>
        <label class="c-field"><span>${esc(t('seats.name'))}</span><input name="name" value="${esc(cur.name)}" ${dis}></label></div>
        <div class="c-scroll">${table}</div>
        ${ro ? '' : `<div class="c-btns"><button class="k-btn" type="button" id="addseat">${esc(t('seats.add'))}</button><div class="c-grow"></div>
          <button class="k-btn k-btn--primary" type="submit">${esc(t('save'))}</button></div>`}
      </form>
      ${ro ? '' : `<details class="c-body c-more"><summary>${esc(t('seats.import'))}</summary><form class="c-form" id="plancsv">
        <label class="c-field"><span>${esc(t('seats.csv'))}</span><textarea name="csv" spellcheck="false" style="min-height:12rem">${esc(planCSV(cur))}</textarea><small>${esc(t('seats.csv.help'))}</small></label>
        <div class="c-btns"><button class="k-btn" type="submit">${esc(t('seats.import.btn'))}</button></div></form></details>`}</section>` : ''}`);
  const rows = $('#seatrows');
  const wireRow = tr => tr.querySelector('[data-del-row]')?.addEventListener('click', () => tr.remove());
  rows && [...rows.children].forEach(wireRow);
  $('#addseat')?.addEventListener('click', () => {
    const last = rows.lastElementChild;
    const n = rows.children.length;
    const prev = last ? Object.fromEntries([...last.querySelectorAll('[data-c]')].map(i => [i.dataset.c, i.value])) : {};
    const next = { row: +prev.row || 1, col: (+prev.col || 0) + 1, id: prev.id ? prev.id.replace(/\d+$/, d => String(+d + 1)) : 'A1' };
    if (!prev.id) next.id = `A${n + 1}`;
    rows.insertAdjacentHTML('beforeend', seatRow(next));
    wireRow(rows.lastElementChild);
    rows.lastElementChild.querySelector('[data-c="device"]').focus();
  });
  const planId = () => $('#plan').id.value.trim();
  $('#plan')?.addEventListener('submit', async e => {
    e.preventDefault();
    const seats = [...rows.children].map(tr => {
      const v = c => tr.querySelector(`[data-c="${c}"]`);
      return { id: v('id').value.trim(), row: +v('row').value || 0, col: +v('col').value || 0, device: v('device').value.trim(), roll: v('roll').value.trim().toUpperCase(),
        name: v('name').value.trim(), extra_minutes: +v('extra_minutes').value || 0, read_aloud: v('read_aloud').checked, large_text: v('large_text').checked };
    }).filter(x => x.id || x.device || x.roll);
    try {
      await api(`/api/v1/seatplans/${encodeURIComponent(planId())}`, { method: 'PUT', body: { id: planId(), name: e.target.name.value.trim(), seats } });
      toast({ title: t('saved') }); location.hash = '#/seatplans/' + planId(); route();
    } catch (x) { fail(x); }
  });
  $('#plancsv')?.addEventListener('submit', async e => {
    e.preventDefault();
    if (!planId()) { fail(new Error(t('seats.id'))); return; }
    try {
      await api(`/api/v1/seatplans/${encodeURIComponent(planId())}/import?name=${encodeURIComponent($('#plan').name.value.trim())}`, { method: 'POST', raw: e.target.csv.value, type: 'text/csv' });
      toast({ title: t('saved') }); location.hash = '#/seatplans/' + planId(); route();
    } catch (x) { fail(x); }
  });
}

// ---------- Lab computers ----------

async function devicesPage() {
  const devs = await api('/api/v1/devices');
  const rows = devs.map(d => `<tr><td><b>${esc(d.host)}</b></td><td class="mono">${esc(d.id)}</td><td class="mono">${esc(d.fingerprint)}${d.pending_fingerprint ? `<div><span class="c-st" data-s="pending">${esc(t('dev.pending', { fp: d.pending_fingerprint }))}</span></div>` : ''}</td>
    <td><span class="c-st" data-s="${d.online ? 'on' : 'off'}">${esc(t(d.online ? 'dev.online' : 'dev.offline'))}</span><div class="sub">${esc(when(d.last_seen))}</div></td><td class="mono">${esc(d.addr)}</td>
    <td>${d.pending_key && me.role === 'admin' ? `<button class="k-btn" data-accept="${esc(d.id)}" data-host="${esc(d.host)}" type="button">${esc(t('dev.accept'))}</button>` : ''}</td></tr>`).join('');
  shell('devices', { title: esc(t('dev.title')), sub: esc(t('dev.sub')) }, devs.length ? `<section class="c-card c-scroll"><table class="c-table"><thead><tr><th>${esc(t('dev.col.host'))}</th><th>${esc(t('dev.col.id'))}</th>
    <th>${esc(t('dev.col.key'))}</th><th>${esc(t('dev.col.seen'))}</th><th>${esc(t('dev.col.addr'))}</th><th></th></tr></thead><tbody>${rows}</tbody></table></section>` : empty('ethernet', t('dev.empty'), t('dev.empty.body')));
  $$('[data-accept]').forEach(b => b.addEventListener('click', async () => {
    if (!await confirm({ title: t('dev.accept.q', { host: b.dataset.host }), body: t('dev.accept.body'), ok: t('dev.accept'), danger: true })) return;
    try { await api(`/api/v1/devices/${encodeURIComponent(b.dataset.accept)}/accept-key`, { method: 'POST', body: {} }); route(); } catch (x) { fail(x); }
  }));
}

// ---------- People and tokens ----------

async function peoplePage() {
  const [users, tokens] = await Promise.all([api('/api/v1/users'), api('/api/v1/tokens')]);
  const rows = users.map(u => `<tr><td class="mono">${esc(u.name)}</td><td>${esc(u.display || '')}</td><td>${esc(t('role.' + u.role))}${u.disabled ? ` <span class="c-pill">${esc(t('people.disabled'))}</span>` : ''}</td>
    <td><button class="k-btn k-btn--quiet" data-edit="${esc(u.name)}" type="button">${esc(t('edit'))}</button></td></tr>`).join('');
  shell('people', { title: esc(t('people.title')), sub: esc(t('people.sub')) }, `
    <section class="c-card c-scroll"><table class="c-table"><thead><tr><th>${esc(t('people.col.name'))}</th><th>${esc(t('people.col.display'))}</th><th>${esc(t('people.col.role'))}</th><th></th></tr></thead><tbody>${rows}</tbody></table></section>
    <form class="c-card" id="user"><header><h2>${esc(t('people.add'))}</h2></header><div class="c-body c-row">
      <label class="c-field"><span>${esc(t('people.name'))}</span><input name="name" required spellcheck="false" autocomplete="off"></label>
      <label class="c-field"><span>${esc(t('people.display'))}</span><input name="display"></label>
      <label class="c-field"><span>${esc(t('people.role'))}</span><select name="role"><option value="invigilator">${esc(t('role.invigilator'))}</option><option value="admin">${esc(t('role.admin'))}</option></select></label>
      <label class="c-field"><span>${esc(t('people.pw'))}</span><input name="password" type="password" autocomplete="new-password"></label>
      <label class="c-check" style="align-self:end"><input type="checkbox" name="disabled"><span>${esc(t('people.disabled'))}</span></label></div>
      <div class="c-foot"><span class="c-grow"></span><button class="k-btn k-btn--primary" type="submit">${esc(t('save'))}</button></div></form>
    <form class="c-card" id="school"><div class="c-body c-row"><label class="c-field"><span>${esc(t('people.school'))}</span><input name="school" value="${esc(school)}"></label></div>
      <div class="c-foot"><span class="c-grow"></span><button class="k-btn" type="submit">${esc(t('save'))}</button></div></form>
    <section class="c-card"><header><h2>${esc(t('tokens.title'))}</h2><p>${esc(t('tokens.sub'))}</p></header><div class="c-body c-form">
      ${tokens.map(k => `<div class="c-btns"><span class="mono">${esc(k.id)}</span><span>${esc(k.name)}</span><span class="c-pill">${esc(t('tokens.scope.' + (k.scope || 'summary')))}</span><span class="sub">${esc(when(k.created))}</span>
        <button class="k-btn k-btn--quiet" data-tdel="${esc(k.id)}" data-tname="${esc(k.name)}" type="button">${esc(t('delete'))}</button></div>`).join('')}
      <form id="tok" class="c-btns"><input class="c-input" name="name" placeholder="${esc(t('tokens.name'))}" style="max-width:20rem" required>
        <select class="c-input" name="scope" style="width:auto"><option value="">${esc(t('tokens.scope.summary'))}</option><option value="school">${esc(t('tokens.scope.school'))}</option></select>
        <button class="k-btn" type="submit">${esc(t('tokens.new'))}</button></form>
      <div id="tokout"></div></div></section>`);
  const f = $('#user');
  $$('[data-edit]').forEach(b => b.addEventListener('click', () => {
    const u = users.find(x => x.name === b.dataset.edit);
    f.name.value = u.name; f.name.readOnly = true; f.display.value = u.display || ''; f.role.value = u.role; f.disabled.checked = u.disabled;
    f.password.placeholder = t('people.pw.new'); f.scrollIntoView({ behavior: 'smooth' });
  }));
  f.addEventListener('submit', async e => {
    e.preventDefault();
    try { await api('/api/v1/users/' + encodeURIComponent(f.name.value.trim()), { method: 'PUT', body: { display: f.display.value, role: f.role.value, password: f.password.value, disabled: f.disabled.checked } }); toast({ title: t('saved') }); route(); }
    catch (x) { fail(x); }
  });
  $('#school').addEventListener('submit', async e => { e.preventDefault(); try { await api('/api/v1/school', { method: 'PUT', body: { school: e.target.school.value } }); school = e.target.school.value; toast({ title: t('saved') }); route(); } catch (x) { fail(x); } });
  $('#tok').addEventListener('submit', async e => {
    e.preventDefault();
    try { const r = await api('/api/v1/tokens', { method: 'POST', body: { name: e.target.name.value, scope: e.target.scope.value } }); $('#tokout').innerHTML = `<p class="c-note mono">${esc(t('tokens.made', { tok: r.token }))}</p>`; }
    catch (x) { fail(x); }
  });
  $$('[data-tdel]').forEach(b => b.addEventListener('click', async () => {
    if (!await confirm({ title: t('tokens.del.title'), body: t('tokens.del.body', { name: b.dataset.tname || '' }), ok: t('tokens.del.ok'), danger: true })) return;
    try { await api('/api/v1/tokens/' + b.dataset.tdel, { method: 'DELETE' }); route(); } catch (x) { fail(x); }
  }));
}

async function auditPage() {
  const a = await api('/api/v1/audit');
  const rows = a.entries.slice().reverse().map(e => `<tr><td class="k-num sub">${esc(when(e.at))}</td><td class="mono">${esc(e.user)}</td><td class="mono">${esc(e.action)}</td>
    <td class="mono">${esc(e.target || '')}</td><td class="sub mono">${e.detail ? esc(JSON.stringify(e.detail)) : ''}</td></tr>`).join('');
  shell('audit', { title: esc(t('audit.title')), sub: esc(t('audit.sub')) }, `<p class="c-note" ${a.chain_ok ? '' : 'data-kind="bad"'}>${esc(t(a.chain_ok ? 'audit.ok' : 'audit.bad'))}</p>
    <section class="c-card c-scroll" style="margin-top:1.5rem"><table class="c-table"><thead><tr><th>${esc(t('audit.col.when'))}</th><th>${esc(t('audit.col.who'))}</th><th>${esc(t('audit.col.what'))}</th>
    <th>${esc(t('audit.col.target'))}</th><th></th></tr></thead><tbody>${rows}</tbody></table></section>`);
}

// ---------- Marking ----------

async function pickExam(section, titleKey, subKey) {
  const exams = (await api('/api/v1/exams')).filter(e => e.state !== 'ready');
  shell(section, { title: esc(t(titleKey)), sub: subKey ? esc(t(subKey)) : '' }, exams.length ? `<section class="c-card"><table class="c-table"><tbody>${exams.map(e =>
    `<tr data-href="#/${section}/${esc(e.id)}"><td><b>${esc(tx(e.title))}</b><div class="sub mono">${esc(e.id)}</div></td><td>${st(e.state)}</td><td class="sub">${esc(when(e.started_at))}</td></tr>`).join('')}</tbody></table></section>`
    : empty('clock', t('exams.empty'), t('exams.empty.body')));
}

async function markingPage(id) {
  if (!id) return pickExam('marking', 'mark.title', 'mark.sub');
  const items = await api(`/api/v1/exams/${encodeURIComponent(id)}/marking`);
  const todo = items.filter(i => !i.mark);
  const it = todo[0];
  let main;
  if (!items.length) main = empty('check', t('mark.empty'), t('mark.empty.body'));
  else if (!it) main = `<p class="c-note">${esc(t('mark.done'))}</p>`;
  else {
    main = `<form class="c-card" id="mark"><header><h2>${esc(it.qid)} <span class="sub">${esc(t('type.' + it.type))}, ${it.marks}</span></h2><span class="c-pill">${esc(t('mark.left', { n: todo.length }))}</span></header>
      <div class="c-body c-form"><div class="c-qtext">${esc(it.text.en || '')}</div>${it.text.hi ? `<div class="c-qtext" lang="hi">${esc(it.text.hi)}</div>` : ''}
        <div><b>${esc(t('mark.answer', { roll: it.roll }))}</b><pre class="c-answer ${it.type === 'short' ? 'prose' : ''}">${esc(it.answer)}</pre></div>
        ${it.rubric?.length ? `<fieldset class="c-set"><legend>${esc(t('mark.rubric'))}</legend>${it.rubric.map((r, k) => `<label class="c-check"><input type="checkbox" name="r" value="${k}" data-m="${r.marks}"><span>${esc(tx(r.text))} <span class="sub">(${r.marks})</span></span></label>`).join('')}</fieldset>` : ''}
        <div class="c-row"><label class="c-field"><span>${esc(t('mark.score', { n: it.marks }))}</span><input name="score" type="number" step="0.5" min="0" max="${it.marks}" required></label>
        <label class="c-field"><span>${esc(t('mark.comment'))}</span><input name="comment" maxlength="500"></label></div></div>
      <div class="c-foot"><span class="c-grow"></span><button class="k-btn k-btn--primary" type="submit">${esc(t('mark.save'))}</button></div></form>`;
  }
  const done = items.filter(i => i.mark).map(i => `<tr><td class="mono">${esc(i.qid)}</td><td class="k-num">${esc(i.roll)}</td><td class="n">${i.mark.score} / ${i.marks}</td><td class="sub">${esc(i.mark.by)}</td></tr>`).join('');
  shell('marking', { title: esc(t('mark.title')), sub: esc(t('mark.sub')), actions: `<a class="k-btn" href="#/reports/${esc(id)}">${esc(t('live.report'))}</a>` },
    main + (done ? `<section class="c-card c-scroll"><table class="c-table"><tbody>${done}</tbody></table></section>` : ''));
  const f = $('#mark');
  if (!f) return;
  f.addEventListener('change', () => { const r = $$('input[name=r]', f); if (r.length) f.score.value = r.filter(x => x.checked).reduce((s, x) => s + +x.dataset.m, 0); });
  f.score.focus();
  f.addEventListener('submit', async e => {
    e.preventDefault();
    const r = $$('input[name=r]', f);
    try {
      await api(`/api/v1/exams/${encodeURIComponent(id)}/marks`, { method: 'PUT', body: { roll: it.roll, qid: it.qid, score: +f.score.value, rubric: r.length ? r.map(x => x.checked) : undefined, comment: f.comment.value } });
      route();
    } catch (x) { fail(x); }
  });
}

// ---------- Reports ----------

async function reportsPage(id) {
  if (!id) return pickExam('reports', 'rep.title');
  const grading = new URLSearchParams(location.hash.split('?')[1] || '').get('grading') || '';
  const { report: r, meta } = await api(`/api/v1/exams/${encodeURIComponent(id)}/report${grading ? '?grading=' + grading : ''}`);
  const c = r.class;
  const g = grading || r.grading;
  const files = ['results.csv', 'results.pdf', 'marksheet.csv', 'marksheet.pdf', 'items.csv', 'events.csv', 'submissions.json'];
  const studs = r.students.map(s => `<tr><td class="k-num">${esc(s.roll)}</td><td>${esc(s.name || '')}</td><td>${esc(s.seat)}</td><td class="n">${s.total} / ${s.max}</td><td class="n">${s.percent}</td>
    <td>${esc(s.grade || '')}</td><td><span class="c-st" data-s="${s.signature === 'ok' ? 'ok' : s.signature === 'bad' ? 'bad' : 'off'}">${esc(t('sig.' + s.signature))}</span></td>
    <td class="n">${s.focus_lost}</td><td class="n">${s.unmarked || ''}</td></tr>`).join('');
  const items = r.items.map(i => `<tr><td class="mono">${esc(i.id)}<div class="sub">${esc(i.text)}</div></td><td>${esc(t('type.' + i.type))}</td><td class="n">${i.attempted}</td>
    <td class="n"><div class="c-btns" style="justify-content:flex-end"><span class="c-bar" style="--w:${Math.round(i.difficulty * 100)}%"><i></i></span>${i.difficulty}</div></td>
    <td class="n">${i.discrimination}</td><td>${i.flag ? `<span class="c-pill">${esc(t('flag.' + i.flag))}</span>` : ''}${i.option_counts ? `<div class="sub mono">${i.option_counts.map((n, k) => 'ABCDEFGH'[k] + ':' + n).join(' ')}</div>` : ''}</td></tr>`).join('');
  shell('reports', { title: esc(meta.title), sub: esc([meta.school, meta.class && `${t('rep.class')} ${meta.class}`, meta.subject, meta.date].filter(Boolean).join(', ')),
    actions: `<select class="c-input" id="grading" style="width:auto">${['cbse', 'kerala', 'none'].map(x => `<option value="${x}" ${g === x ? 'selected' : ''}>${esc(t('grading.' + x))}</option>`).join('')}</select>` }, `
    <section class="c-card"><div class="c-body c-counts">
      ${[['rep.students', c.students], ['rep.sat', c.sat], ['rep.passed', c.passed], ['rep.mean', c.mean_percent + '%'], ['rep.median', c.median_percent + '%'], ['rep.high', c.high_percent + '%'], ['rep.low', c.low_percent + '%'], ['rep.unmarked', c.unmarked]]
        .map(([k, v]) => `<div><b>${esc(String(v))}</b><span>${esc(t(k))}</span></div>`).join('')}</div>
      <div class="c-foot"><b>${esc(t('rep.export'))}</b>${files.map(f => `<a class="k-btn" href="/api/v1/exams/${encodeURIComponent(id)}/export/${f}?grading=${g}" download>${esc(t('rep.' + f))}</a>`).join('')}
        <span class="sub" style="width:100%">${esc(t('rep.pdfnote'))}</span></div></section>
    <section class="c-card c-scroll"><header><h2>${esc(t('rep.students'))}</h2></header><table class="c-table"><thead><tr><th>${esc(t('rep.col.roll'))}</th><th>${esc(t('rep.col.name'))}</th><th>${esc(t('rep.col.seat'))}</th>
      <th class="n">${esc(t('rep.col.total'))}</th><th class="n">${esc(t('rep.col.pct'))}</th><th>${esc(t('rep.col.grade'))}</th><th>${esc(t('rep.col.sig'))}</th><th class="n">${esc(t('rep.col.focus'))}</th><th class="n">${esc(t('rep.unmarked'))}</th></tr></thead><tbody>${studs}</tbody></table></section>
    <section class="c-card c-scroll"><header><h2>${esc(t('rep.items'))}</h2><p>${esc(t('rep.diff.help'))}</p></header><table class="c-table"><thead><tr><th>${esc(t('rep.col.q'))}</th><th>${esc(t('bank.col.type'))}</th>
      <th class="n">${esc(t('rep.col.att'))}</th><th class="n">${esc(t('rep.col.diff'))}</th><th class="n">${esc(t('rep.col.disc'))}</th><th>${esc(t('rep.col.flag'))}</th></tr></thead><tbody>${items}</tbody></table></section>`);
  $('#grading').addEventListener('change', e => { location.hash = `#/reports/${id}?grading=${e.target.value}`; });
}

// ---------- Router ----------

async function route() {
  clearInterval(poller);
  poller = null;
  try {
    if (!me) {
      const s = await api('/api/v1/session');
      school = s.school || '';
      if (!s.user) return loginPage(s.setup_needed);
      me = s.user;
    }
    const [section, id] = location.hash.replace(/^#\//, '').split('?')[0].split('/');
    document.documentElement.lang = getLang();
    switch (section) {
      case 'exam': await examPage(id); poller = setInterval(() => { if (!document.querySelector('dialog[open], .k-dialog')) examPage(id).catch(() => {}); }, 2000); break;
      case 'bank': await bankPage(); break;
      case 'papers': await papersPage(); break;
      case 'profiles': await profilesPage(); break;
      case 'seatplans': await seatsPage(); break;
      case 'devices': await devicesPage(); break;
      case 'people': await peoplePage(); break;
      case 'audit': await auditPage(); break;
      case 'marking': await markingPage(id); break;
      case 'reports': await reportsPage(id); break;
      default: await examsPage();
    }
  } catch (e) {
    if (e.status !== 401) fail(e);
  }
}

addEventListener('hashchange', route);
onLang(() => route());
route();
