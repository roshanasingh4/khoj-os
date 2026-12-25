// Khoj Apps: the store's pages. One page, routes by path: / (all apps), /c/<subject>, /app/<id>, /installed,
// /requests, /offline, /search?q=. Talks only to its own backend (/v1/*); see store/README.md for the API.
import { addStrings, t, getLang, onLang, api, esc, icon, dialog, confirm, toast, formatDate, motionOK } from '/shared/khoj-os.js';
import { STRINGS } from './strings.js';
import { sprite, catTile, plate, mark } from './art.js';

addStrings(STRINGS);

const $ = (s, r = document) => r.querySelector(s);
const main = $('#st-main');
const state = { data: null, jobs: [], requests: [], sources: null, hub: null, hubDefault: '', loadError: false };
const done = new Set(); // finished job ids already announced

/* ---------- Data ---------- */
async function load() {
  try { state.data = await api('/v1/apps', { timeout: 10000 }); state.loadError = false; }
  catch { state.loadError = true; }
}
async function loadRequests() {
  try { state.requests = (await api('/v1/requests')).requests || []; } catch { /* keep the last list */ }
}
const apps = () => state.data?.apps || [];
const app = id => apps().find(a => a.id === id);
const jobFor = id => state.jobs.find(j => j.app === id && (j.state === 'queued' || j.state === 'running'));
const L = o => (o ? o[getLang()] || o.en : '');

/* ---------- Formatting ---------- */
function size(bytes) {
  if (!bytes) return '';
  const nf = (n, d) => n.toLocaleString(getLang() === 'hi' ? 'hi-IN' : 'en-IN', { maximumFractionDigits: d });
  if (bytes >= 1e9) return `${nf(bytes / 1e9, 1)} GB`;
  if (bytes >= 1e6) return `${nf(bytes / 1e6, bytes >= 1e8 ? 0 : 1)} MB`;
  return `${nf(Math.max(1, bytes / 1e3), 0)} KB`;
}
/** What installing downloads now: the app, plus its platform if this is the first app that needs it. */
const needed = a => (a.download_size || 0) + (a.runtime_installed ? 0 : a.runtime_download_size || 0);
const runtimeLabel = a => (a.runtime_name || a.runtime || '').replace(/ version [\d.]+$/i, '').replace(/ Application Platform$/i, ' platform');
const offlineTag = a => a.offline === 'yes'
  ? `<span class="st-tag st-tag--offline">${icon('check')}${esc(t('card.offline'))}</span>`
  : `<span class="st-tag">${esc(t('card.partly'))}</span>`;

function plateState(a) {
  if (jobFor(a.id)) return 'busy';
  if (a.installed) return 'installed';
  if (a.request && (a.request.state === 'pending' || a.request.state === 'approved')) return 'asked';
  return '';
}

function errText(e) {
  const code = e?.code || 'failed';
  if (code === 'pin_wrong' && Number.isFinite(e.data?.attempts_left)) return t('err.pin_wrong.left', { n: e.data.attempts_left });
  if (code === 'rate_limited') return t('err.rate_limited', { n: e.data?.retry_after ?? 30 });
  const k = 'err.' + code;
  return t(k) === k ? t('err.failed') : t(k);
}

/* api() from the shared runtime drops the error body; PIN errors need it (attempts_left, retry_after). */
async function post(path, body) {
  const res = await fetch(path, { method: 'POST', cache: 'no-store', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body || {}) });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw Object.assign(new Error(data.error || res.statusText), { status: res.status, code: data.error, data });
  return data;
}

/* ---------- Rail ---------- */
function rail(route) {
  if (!$('#st-mark').firstChild) $('#st-mark').innerHTML = mark();
  const cats = state.data?.categories || ['khoj', 'maths', 'science', 'languages', 'art', 'coding', 'tools'];
  const count = c => apps().filter(a => a.categories.includes(c)).length + (c === 'khoj' ? (state.data?.builtin || []).length : 0);
  const cur = (p) => (route.path === p ? ' aria-current="page"' : '');
  $('#st-cats').innerHTML = `<li><a href="/" data-link${cur('/')}>${icon('home')}<span>${esc(t('store.home'))}</span></a></li>` +
    cats.map(c => `<li><a href="/c/${c}" data-link${cur('/c/' + c)}>${catTile(c)}<span>${esc(t('cat.' + c))}</span><span class="st-count">${count(c) || ''}</span></a></li>`).join('');
  const nInst = apps().filter(a => a.installed).length;
  const nReq = state.requests.filter(r => r.state === 'pending').length;
  $('#st-more').innerHTML =
    `<li><a href="/installed" data-link${cur('/installed')}>${icon('check')}<span>${esc(t('store.installed'))}</span><span class="st-count">${nInst || ''}</span></a></li>` +
    `<li><a href="/requests" data-link${cur('/requests')}>${icon('ask')}<span>${esc(t('store.requests'))}</span>${nReq ? `<span class="st-badge">${nReq}</span>` : ''}</a></li>` +
    `<li><a href="/offline" data-link${cur('/offline')}>${icon('wifi-off')}<span>${esc(t('store.offline'))}</span></a></li>`;
  const st = $('#st-status');
  const d = state.data;
  if (!d) { st.innerHTML = ''; return; }
  st.className = 'st-rail-status' + (d.install === 'allowed' ? ' is-ok' : '');
  st.innerHTML = d.install === 'allowed' ? '' : `${icon('lock')}<span>${esc(d.install === 'ask' ? t('lock.ask') : t(`lock.${d.install}.${d.reason}`))}</span>`;
}

/* ---------- Pieces ---------- */
function card(a) {
  const j = jobFor(a.id);
  let foot = '';
  if (j) {
    foot = `<span>${esc(t('phase.' + (j.phase || 'waiting')))}</span><span class="k-progress ${j.percent ? '' : 'is-indeterminate'}"><span style="--k-fill:${j.percent || 0}%"></span></span>`;
  } else if (a.installed) {
    foot = `<span class="st-tag st-tag--state st-tag--installed">${esc(t('card.installed'))}</span>${offlineTag(a)}`;
  } else {
    const r = a.request?.state;
    const tag = r === 'pending' ? `<span class="st-tag st-tag--state st-tag--asked">${esc(t('card.asked'))}</span>`
      : r === 'approved' ? `<span class="st-tag st-tag--state st-tag--asked">${esc(t('card.approved'))}</span>`
      : r === 'denied' ? `<span class="st-tag st-tag--state st-tag--denied">${esc(t('card.denied'))}</span>` : '';
    foot = `${tag}${needed(a) ? `<span class="k-num">${esc(size(needed(a)))}</span>` : ''}${offlineTag(a)}`;
  }
  return `<a class="st-card" href="/app/${esc(a.id)}" data-link>${plate(a, 56, plateState(a))}
    <span><span class="st-card-name">${esc(a.name)}</span><span class="st-card-sum">${esc(L(a.summary))}</span>
    <span class="st-card-foot">${foot}</span></span></a>`;
}
function builtinCard(b) {
  return `<div class="st-card st-card--builtin">${plate({ name: L(b.name) }, 56, 'installed')}
    <span><span class="st-card-name">${esc(L(b.name))}</span><span class="st-card-sum">${esc(L(b.summary))}</span>
    <span class="st-card-foot"><span class="st-tag st-tag--state st-tag--builtin">${esc(t('card.builtin'))}</span></span></span></div>`;
}
function notice() {
  const d = state.data;
  if (!d || d.install === 'allowed') return '';
  if (d.install === 'ask') {
    return `<div class="st-notice" role="note">${icon('lock')}<div><b>${esc(t('lock.ask'))}</b><p>${esc(t('lock.ask.body'))}</p></div></div>`;
  }
  return `<div class="st-notice" role="note">${icon('alert')}<div><b>${esc(t(`lock.${d.install}.${d.reason}`))}</b></div></div>`;
}
const loading = () => `<div class="st-page"><span class="k-progress is-indeterminate"><span></span></span></div>`;
const failedPage = () => `<div class="st-page"><div class="st-empty"><p>${esc(t('err.failed'))}</p></div></div>`;

/* ---------- Pages ---------- */
function pageHome() {
  const d = state.data;
  const cats = d.categories;
  const sections = cats.map(c => {
    const list = apps().filter(a => a.categories.includes(c));
    if (c === 'khoj') {
      const bi = d.builtin || [];
      return `<section class="st-section" aria-labelledby="h-${c}"><div class="st-section-head">${catTile(c)}<h2 class="k-h2" id="h-${c}">${esc(t('cat.khoj'))}</h2>
        <a class="k-btn k-btn--quiet" href="/c/khoj" data-link>${esc(t('home.seeall', { n: list.length + bi.length }))}</a></div>
        <div class="st-grid">${list.slice(0, 4).map(card).join('')}${bi.slice(0, Math.max(0, 4 - list.length)).map(builtinCard).join('')}</div></section>`;
    }
    if (!list.length) return '';
    return `<section class="st-section" aria-labelledby="h-${c}"><div class="st-section-head">${catTile(c)}<h2 class="k-h2" id="h-${c}">${esc(t('cat.' + c))}</h2>
      ${list.length > 4 ? `<a class="k-btn k-btn--quiet" href="/c/${c}" data-link>${esc(t('home.seeall', { n: list.length }))}</a>` : ''}</div>
      <div class="st-grid">${list.slice(0, 4).map(card).join('')}</div></section>`;
  }).join('');
  return `<div class="st-page"><header class="st-head"><h1 class="k-h1">${esc(t('home.h1'))}</h1><p class="k-lede">${esc(t('home.lede'))}</p></header>
    ${notice()}${sections}</div>`;
}

function pageCategory(c) {
  if (!state.data.categories.includes(c)) return pageMissing();
  const list = apps().filter(a => a.categories.includes(c));
  const extra = c === 'khoj'
    ? `${(state.data.builtin || []).length ? `<section class="st-section"><h2 class="k-h2 st-section-head">${esc(t('home.builtin'))}</h2><div class="st-grid">${state.data.builtin.map(builtinCard).join('')}</div></section>` : ''}
       ${state.data.coming ? `<div class="st-notice st-notice--info" style="margin-top:var(--k-s6)">${icon('info')}<div><p>${esc(L(state.data.coming))}</p></div></div>` : ''}`
    : '';
  return `<div class="st-page"><header class="st-head st-cat-head">${catTile(c)}<div><h1 class="k-h1">${esc(t('cat.' + c))}</h1>
    <p class="k-lede">${esc(t('catdesc.' + c))}</p></div></header>${notice()}
    ${list.length ? `<section class="st-section"><div class="st-grid">${list.map(card).join('')}</div></section>` : ''}${extra}</div>`;
}

function action(a) {
  const d = state.data;
  const j = jobFor(a.id);
  if (j) {
    const pct = Math.round(j.percent || 0);
    const bytes = j.bytes_total ? t('progress.bytes', { done: size(j.bytes_done) || '0 MB', total: size(j.bytes_total) }) : '';
    return `<div class="st-progress" role="group" aria-label="${esc(a.name)}">
      <div class="st-progress-row"><span>${esc(t('phase.' + (j.phase || 'waiting')))}</span><b>${j.percent ? pct + '%' : ''}</b></div>
      <span class="k-progress ${j.percent ? '' : 'is-indeterminate'}" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow="${pct}"><span style="--k-fill:${pct}%"></span></span>
      ${bytes ? `<span class="st-progress-bytes">${esc(bytes)}</span>` : ''}
      <button class="k-btn k-btn--quiet" data-act="cancel" data-job="${esc(j.id)}">${esc(t('app.cancel'))}</button></div>`;
  }
  if (a.installed) {
    return `<p class="st-act-state">${icon('check')}${esc(a.installed_version ? t('app.installed.v', { v: a.installed_version }) : t('app.installed'))}</p>
      <button class="k-btn st-btn-danger-quiet" data-act="remove" ${d.install === 'blocked' || d.install === 'unavailable' ? 'disabled' : ''}>${esc(t('app.remove'))}</button>`;
  }
  const sz = size(needed(a));
  const installBtn = (label = sz ? t('app.install.size', { size: sz }) : t('app.install')) =>
    `<button class="k-btn k-btn--primary" data-act="install">${esc(label)}</button>`;
  if (d.install === 'blocked' || d.install === 'unavailable') {
    return `<button class="k-btn k-btn--primary" disabled>${esc(t('app.install'))}</button><p class="st-act-note">${esc(t(`lock.${d.install}.${d.reason}`))}</p>`;
  }
  if (d.install === 'allowed') return installBtn();
  if (a.approved) return `${installBtn()}<p class="st-act-note">${esc(t('app.install.approved'))}</p>`;
  const r = a.request;
  if (r?.state === 'pending') {
    return `<p class="st-act-state st-act-state--asked">${icon('clock')}${esc(t('app.asked', { date: formatDate(new Date(r.created)) }))}</p>
      <button class="k-btn" data-act="pin">${icon('lock')}${esc(t('app.ask.pin'))}</button>
      <button class="k-btn k-btn--quiet" data-act="takeback">${esc(t('app.takeback'))}</button>`;
  }
  if (r?.state === 'approved') return `<p class="st-act-state">${icon('check')}${esc(t('app.approved'))}</p>`;
  return `${r?.state === 'denied' ? `<p class="st-act-note">${esc(t('app.denied'))}</p>` : ''}
    <button class="k-btn k-btn--primary" data-act="ask">${icon('ask')}${esc(r?.state === 'denied' ? t('app.ask.again') : t('app.ask'))}</button>
    <button class="k-btn k-btn--quiet" data-act="pin">${esc(t('app.ask.pin'))}</button>
`;
}

function pageApp(id) {
  const a = app(id);
  if (!a) return pageMissing();
  const shots = a.screenshots || [];
  const licFree = a.licence_free !== false;
  const offlineSub = a.offline === 'yes' ? t('fact.offline.yes.sub') : L(a.offline_note);
  const desc = (a.description || []).map(b => b.p ? `<p>${esc(b.p)}</p>` : `<ul>${b.ul.map(li => `<li>${esc(li)}</li>`).join('')}</ul>`).join('');
  const rt = runtimeLabel(a);
  const back = history.state?.from || '/c/' + a.categories[0];
  return `<div class="st-page">
    <a class="k-btn k-btn--quiet st-back" href="${esc(back)}" data-link data-back>${icon('back')}${esc(t('app.back'))}</a>
    <header class="st-hero">${plate(a, 104, plateState(a))}
      <div class="st-hero-text"><h1 class="k-h1">${esc(a.name)}</h1>${a.developer ? `<p class="st-hero-dev">${esc(t('app.by', { dev: a.developer }))}</p>` : ''}
        <p class="st-hero-sum">${esc(L(a.summary))}</p></div>
      <div class="st-act" id="st-act" aria-live="polite">${action(a)}</div></header>
    <dl class="st-facts">
      <div class="st-fact"><dt>${esc(t('fact.download'))}</dt><dd class="k-num">${esc(size(needed(a)) || '–')}</dd>
        ${rt && !a.runtime_installed && a.runtime_download_size ? `<dd class="st-fact-sub">${esc(t('fact.download.platform', { name: rt }))}</dd>` : ''}</div>
      <div class="st-fact"><dt>${esc(t('fact.ages'))}</dt><dd>${esc(a.ages <= 3 ? t('fact.ages.all') : t('fact.ages.v', { n: a.ages }))}</dd>
        <dd class="st-fact-sub">${esc(t('fact.ages.sub', { n: a.ages }))}</dd></div>
      <div class="st-fact st-fact--offline"><dt>${esc(t('fact.offline'))}</dt><dd>${esc(a.offline === 'yes' ? t('fact.offline.yes') : t('fact.offline.partly'))}</dd>
        <dd class="st-fact-sub">${esc(offlineSub)}</dd></div>
      <div class="st-fact"><dt>${esc(t('fact.licence'))}</dt><dd>${esc(licFree ? t('fact.licence.free') : L(a.licence_note))}</dd>
        <dd class="st-fact-sub">${esc(licFree ? a.licence : '')}</dd></div>
    </dl>
    ${shots.length ? `<section class="st-shots" aria-labelledby="h-shots"><h2 class="k-h2" id="h-shots">${esc(t('shots'))}</h2>
      <figure class="st-shot-main"><img id="st-shot" src="/meta/${esc(shots[0])}" alt="${esc(t('shot.n', { n: 1, total: shots.length }))}" decoding="async"></figure>
      ${shots.length > 1 ? `<div class="st-thumbs" role="group" aria-label="${esc(t('shots'))}">${shots.map((s, i) => `<button class="st-thumb" data-shot="${i}" aria-current="${i === 0}" aria-label="${esc(t('shot.n', { n: i + 1, total: shots.length }))}"><img src="/meta/${esc(s)}" alt="" loading="lazy"></button>`).join('')}</div>` : ''}
    </section>` : ''}
    <section class="st-about"><div><h2 class="k-h2">${esc(t('about'))}</h2><div class="st-prose" style="margin-top:var(--k-s3)">
      ${getLang() === 'hi' ? `<p>${esc(a.summary.hi)}</p>${desc ? `<p class="st-en-note">${esc(t('about.en'))}</p>` : ''}<div lang="en" class="st-prose">${desc}</div>` : desc || `<p>${esc(a.summary.en)}</p>`}</div></div>
      <dl class="st-details" aria-label="${esc(t('details'))}">
        ${a.version ? `<div><dt>${esc(t('details.version'))}</dt><dd>${esc(a.version)}</dd></div>` : ''}
        ${a.developer ? `<div><dt>${esc(t('details.dev'))}</dt><dd>${esc(a.developer)}</dd></div>` : ''}
        <div><dt>${esc(t('details.source'))}</dt><dd>${esc(t('source.' + (a.remote || 'khoj-apps')))}</dd></div>
        ${a.homepage ? `<div><dt>${esc(t('details.site'))}</dt><dd class="k-selectable">${esc(a.homepage.replace(/^https?:\/\//, '').replace(/\/$/, ''))}</dd></div>` : ''}
        <div><dt>${esc(t('details.id'))}</dt><dd class="k-selectable">${esc(a.id)}</dd></div>
      </dl></section></div>`;
}

function pageInstalled() {
  const list = apps().filter(a => a.installed || jobFor(a.id)?.action === 'install');
  return `<div class="st-page"><header class="st-head"><h1 class="k-h1">${esc(t('installed.h1'))}</h1><p class="k-lede">${esc(t('installed.lede'))}</p></header>
    ${list.length ? `<div class="st-grid">${list.map(card).join('')}</div>` : `<div class="st-empty">${plate({ name: '+' }, 64)}<p>${esc(t('installed.empty'))}</p></div>`}</div>`;
}

function pageRequests() {
  const rs = [...state.requests].sort((x, y) => new Date(y.created) - new Date(x.created));
  const row = r => {
    const a = app(r.app) || { id: r.app, name: r.name };
    const tagCls = r.state === 'pending' || r.state === 'approved' ? 'asked' : r.state === 'installed' ? 'installed' : 'denied';
    return `<li class="st-row">${plate(a, 44, r.state === 'installed' ? 'installed' : tagCls === 'asked' ? 'asked' : '')}
      <div><a href="/app/${esc(r.app)}" data-link><b>${esc(a.name)}</b></a><div class="st-row-sub">${esc(t('requests.asked', { date: formatDate(new Date(r.created)) }))}</div></div>
      <div class="st-row-act"><span class="st-tag st-tag--state st-tag--${tagCls}">${esc(t('requests.state.' + r.state))}</span>
      ${r.state === 'pending' ? `<button class="k-btn k-btn--quiet" data-act="takeback" data-req="${esc(r.id)}">${esc(t('app.takeback'))}</button>` : ''}</div></li>`;
  };
  return `<div class="st-page"><header class="st-head"><h1 class="k-h1">${esc(t('requests.h1'))}</h1><p class="k-lede">${esc(t('requests.lede'))}</p></header>
    ${rs.length ? `<ul class="st-list">${rs.map(row).join('')}</ul>` : `<div class="st-empty"><p>${esc(t('requests.empty'))}</p></div>`}</div>`;
}

function sourceRows(src) {
  return `<ul class="st-list">${src.apps.map(id => {
    const a = app(id);
    if (!a) return '';
    const j = jobFor(id);
    return `<li class="st-row">${plate(a, 40, plateState(a))}<div><b>${esc(a.name)}</b><div class="st-row-sub">${esc(L(a.summary))}</div></div>
      <div class="st-row-act">${a.installed ? `<span class="st-tag st-tag--state st-tag--installed">${esc(t('card.installed'))}</span>`
        : j ? `<span class="st-row-sub">${esc(t('phase.' + (j.phase || 'waiting')))} ${j.percent ? Math.round(j.percent) + '%' : ''}</span>`
        : `<button class="k-btn" data-act="install-from" data-kind="${esc(src.kind)}" data-path="${esc(src.path || '')}" data-url="${esc(src.url || '')}" data-app="${esc(id)}">${esc(t('offline.install'))}</button>`}</div></li>`;
  }).join('')}</ul>`;
}

function pageOffline() {
  const usb = state.sources || [];
  const hub = state.hub;
  return `<div class="st-page"><header class="st-head"><h1 class="k-h1">${esc(t('offline.h1'))}</h1><p class="k-lede">${esc(t('offline.lede'))}</p></header>
    ${notice()}
    <div class="st-panels">
      <section class="st-panel k-card"><h2 class="k-h2">${esc(t('offline.usb'))}</h2>
        ${usb.length ? usb.map(s => `<p class="st-row-sub">${esc(s.label)}: ${esc(t('offline.usb.apps', { n: s.apps.length }))}</p>${sourceRows(s)}`).join('')
          : `<p class="st-row-sub">${esc(t('offline.usb.empty'))}</p>`}
        <button class="k-btn" data-act="usb-refresh" style="justify-self:start">${icon('restart')}${esc(t('offline.usb.refresh'))}</button>
      </section>
      <section class="st-panel k-card"><h2 class="k-h2">${esc(t('offline.hub'))}</h2><p class="st-row-sub">${esc(t('offline.hub.body'))}</p>
        <form class="st-hub-form" id="st-hub-form"><label class="k-field"><span class="k-field-label">${esc(t('offline.hub.address'))}</span>
          <input class="k-input" id="st-hub" value="${esc(hub?.url || state.hubDefault || state.data?.hub || '')}" placeholder="${esc(t('offline.hub.example'))}" spellcheck="false" autocomplete="off"></label>
          <button class="k-btn">${esc(t('offline.hub.look'))}</button></form>
        ${hub?.error ? `<p class="k-field-error">${esc(t('offline.hub.failed'))}</p>` : hub ? (hub.apps.length ? sourceRows(hub) : `<p class="st-row-sub">${esc(t('offline.hub.none'))}</p>`) : ''}
      </section>
    </div>
    <section class="st-section" style="margin-top:var(--k-s6)"><h2 class="k-h2">${esc(t('offline.make'))}</h2>
      <p class="st-row-sub" style="margin:var(--k-s2) 0">${esc(t('offline.make.body'))}</p>
</section></div>`;
}

function pageSearch(q) {
  const n = s => (s || '').toLocaleLowerCase();
  const qq = n(q).trim();
  const list = qq ? apps().filter(a => [a.name, a.id, a.summary.en, a.summary.hi, a.developer].some(f => n(f).includes(qq))) : [];
  return `<div class="st-page"><header class="st-head"><h1 class="k-h1">${esc(t('search.h1'))}</h1>
    <p class="k-lede">${esc(list.length ? t('search.results', { n: list.length, q }) : t('search.none', { q }))}</p></header>
    ${list.length ? `<div class="st-grid">${list.map(card).join('')}</div>` : ''}</div>`;
}

function pageMissing() {
  return `<div class="st-page"><div class="st-empty"><p>${esc(t('app.notfound'))}</p><a class="k-btn" href="/" data-link>${esc(t('store.home'))}</a></div></div>`;
}

/* ---------- Router ---------- */
function parse() {
  const p = location.pathname;
  const q = new URLSearchParams(location.search).get('q') || '';
  if (p.startsWith('/app/')) return { path: p, page: 'app', id: decodeURIComponent(p.slice(5)) };
  if (p.startsWith('/c/')) return { path: p, page: 'cat', cat: p.slice(3) };
  if (['/installed', '/requests', '/offline', '/search'].includes(p)) return { path: p, page: p.slice(1), q };
  return { path: '/', page: 'home' };
}

let lastPage = '';
function render({ keepScroll = false } = {}) {
  const route = parse();
  rail(route);
  if (!state.data) { main.innerHTML = state.loadError ? failedPage() : loading(); return; }
  const html = {
    home: pageHome, cat: () => pageCategory(route.cat), app: () => pageApp(route.id), installed: pageInstalled,
    requests: pageRequests, offline: pageOffline, search: () => pageSearch(route.q),
  }[route.page]();
  const top = main.scrollTop;
  main.innerHTML = html;
  if (route.page === 'search' && document.activeElement !== $('#st-q')) $('#st-q').value = route.q;
  if (keepScroll && lastPage === route.path) main.scrollTop = top;
  lastPage = route.path;
  tray();
}

/** Re-render only the parts that show progress, so focus and scroll stay put while an app installs. */
function refreshLive() {
  const route = parse();
  if (route.page === 'app' && $('#st-act')) {
    const a = app(route.id);
    const had = document.activeElement?.closest('#st-act');
    if (a) {
      $('#st-act').innerHTML = action(a);
      const p = $('.st-hero .st-plate');
      if (p) p.outerHTML = plate(a, 104, plateState(a));
      if (had) $('#st-act button')?.focus();
    }
  } else if (route.page !== 'offline' || !document.activeElement?.closest('#st-hub-form')) {
    render({ keepScroll: true });
    return;
  }
  rail(route);
  tray();
}

function navigate(href, { replace = false } = {}) {
  const from = location.pathname + location.search;
  const go = () => {
    history[replace ? 'replaceState' : 'pushState']({ from }, '', href);
    render();
    main.scrollTop = 0;
    if (document.activeElement !== $('#st-q')) main.focus({ preventScroll: true });
  };
  if (document.startViewTransition && motionOK()) document.startViewTransition(go); else go();
}

/* ---------- Install tray ---------- */
function tray() {
  const el = $('#st-tray');
  const active = state.jobs.filter(j => j.state === 'queued' || j.state === 'running');
  const route = parse();
  const shown = active.filter(j => !(route.page === 'app' && route.id === j.app));
  if (!shown.length) { el.hidden = true; el.innerHTML = ''; return; }
  el.hidden = false;
  el.innerHTML = shown.map(j => {
    const a = app(j.app) || { id: j.app, name: j.app };
    return `<a class="st-tray-item" href="/app/${esc(j.app)}" data-link>${plate(a, 32, 'busy')}<div><b>${esc(a.name)}</b>
      <span>${esc(t('phase.' + (j.phase || 'waiting')))}${j.percent ? ' ' + Math.round(j.percent) + '%' : ''}</span>
      <span class="k-progress ${j.percent ? '' : 'is-indeterminate'}"><span style="--k-fill:${j.percent || 0}%"></span></span></div></a>`;
  }).join('');
}

/* ---------- Polling ---------- */
let pollTimer;
async function poll() {
  clearTimeout(pollTimer);
  let finished = false;
  try {
    const jobs = (await api('/v1/jobs')).jobs || [];
    for (const j of jobs) {
      if ((j.state === 'done' || j.state === 'failed') && !done.has(j.id)) {
        done.add(j.id);
        const known = state.jobs.find(o => o.id === j.id);
        if (known && known.state !== j.state) { finished = true; announce(j); }
      }
      if (j.state === 'done' || j.state === 'failed' || j.state === 'cancelled') done.add(j.id);
    }
    const changed = JSON.stringify(jobs) !== JSON.stringify(state.jobs);
    state.jobs = jobs;
    if (finished) { await Promise.all([load(), loadRequests()]); render({ keepScroll: true }); }
    else if (changed) refreshLive();
  } catch { /* the backend restarts: try again */ }
  const busy = state.jobs.some(j => j.state === 'queued' || j.state === 'running');
  pollTimer = setTimeout(poll, busy ? 700 : 4000);
}
function announce(j) {
  const a = app(j.app) || { name: j.app };
  if (j.state === 'done') {
    toast({ title: t(j.action === 'remove' ? 'done.remove' : 'done.install', { name: a.name }), body: j.action === 'install' ? t('done.install.body') : '', iconName: 'check' });
  } else {
    toast({ kind: 'error', title: t(j.action === 'remove' ? 'failed.remove' : 'failed.install', { name: a.name }), body: errText({ code: j.error }), timeout: 0 });
  }
}
setInterval(async () => { await Promise.all([load(), loadRequests()]); refreshLive(); }, 20000);

/* ---------- Actions ---------- */
/**
 * The PIN dialog. send(pin) makes the request; a wrong PIN (or too many) keeps the dialog open with the reason under
 * the field, so the parent or teacher can try again. Resolves with the answer, or null when cancelled or failed.
 */
function withPIN(a, verb, send) {
  return new Promise(resolve => {
    const d = document.createElement('dialog');
    d.className = 'k-dialog' + (verb === 'remove' ? ' k-dialog--danger' : '');
    d.setAttribute('aria-labelledby', 'st-pin-t');
    d.setAttribute('aria-describedby', 'st-pin-b');
    d.innerHTML = `${icon('lock', 'k-dialog-icon')}
      <h2 class="k-dialog-title" id="st-pin-t">${esc(t('pin.title'))}</h2>
      <p class="k-dialog-body" id="st-pin-b">${esc(t(verb === 'remove' ? 'pin.remove' : 'pin.install', { name: a.name }))}</p>
      <form class="st-pin-form" novalidate>
        <div class="k-dialog-fields"><label class="k-field"><span class="k-field-label">${esc(t('pin.label'))}</span>
          <input class="k-input" name="pin" type="password" inputmode="numeric" autocomplete="off" spellcheck="false" aria-describedby="st-pin-err">
          <span class="k-field-error" id="st-pin-err" role="alert"></span></label></div>
        <div class="k-dialog-actions">
          <button type="button" class="k-btn" value="cancel">${esc(t('cancel'))}</button>
          <button type="submit" class="k-btn ${verb === 'remove' ? 'k-btn--danger' : 'k-btn--primary'}">${esc(t(verb === 'remove' ? 'pin.ok.remove' : 'pin.ok.install'))}</button>
        </div></form>`;
    const input = d.querySelector('input');
    const err = d.querySelector('#st-pin-err');
    const ok = d.querySelector('button[type="submit"]');
    let result = null;
    d.querySelector('button[value="cancel"]').addEventListener('click', () => d.close());
    d.querySelector('form').addEventListener('submit', async e => {
      e.preventDefault();
      const pin = input.value.trim();
      if (pin.length < 4) { err.textContent = t('err.pin_wrong'); input.focus(); return; }
      ok.disabled = true;
      const label = ok.textContent;
      ok.textContent = t('pin.checking');
      try {
        result = await send(pin);
        d.close();
      } catch (ex) {
        if (ex.code === 'pin_wrong' || ex.code === 'rate_limited') {
          err.textContent = errText(ex);
          input.value = '';
          input.setAttribute('aria-invalid', 'true');
          input.focus();
        } else {
          d.close();
          toast({ kind: 'error', title: t(verb === 'remove' ? 'failed.remove' : 'failed.install', { name: a.name }), body: errText(ex), timeout: 8000 });
        }
      } finally {
        ok.disabled = false;
        ok.textContent = label;
      }
    });
    d.addEventListener('close', () => { d.remove(); resolve(result); });
    document.body.append(d);
    d.showModal();
    input.focus();
  });
}

function jobStarted(r) {
  if (r?.job) state.jobs = [...state.jobs.filter(j => j.id !== r.job.id), r.job];
  refreshLive();
  poll();
}

/** Install with the PIN of the parent or teacher at the computer. */
const installWithPIN = (a, extra = {}) => withPIN(a, 'install', pin => post('/v1/install', { app: a.id, ...extra, guardian_pin: pin })).then(r => r && jobStarted(r));

async function doInstall(a, extra = {}) {
  try {
    const r = await post('/v1/install', { app: a.id, ...extra });
    if (r.job) state.jobs = [...state.jobs.filter(j => j.id !== r.job.id), r.job];
    refreshLive();
    poll();
  } catch (e) {
    if (e.code === 'install_locked' && !extra.guardian_pin) { refreshLive(); return; }
    toast({ kind: 'error', title: t('failed.install', { name: a.name }), body: errText(e), timeout: 8000 });
  }
}

async function onAction(btn) {
  const route = parse();
  const id = btn.dataset.app || route.id;
  const a = app(id);
  switch (btn.dataset.act) {
    case 'install': return a && doInstall(a);
    case 'pin':
      if (a) await installWithPIN(a);
      return;
    case 'ask': {
      if (!a) return;
      const r = await dialog({ title: t('ask.title', { name: a.name }), body: t('ask.body'), iconName: 'ask',
        actions: [{ id: 'here', label: t('ask.here') }, { id: 'send', label: t('ask.send'), kind: 'primary' }] });
      if (r.action === 'here') {
        await installWithPIN(a);
      } else if (r.action === 'send') {
        try {
          await post('/v1/requests', { app: a.id });
          toast({ title: t('ask.sent'), body: t('ask.sent.body', { name: a.name }), iconName: 'check' });
        } catch (e) { toast({ kind: 'error', title: t('ask.title', { name: a.name }), body: errText(e) }); }
        await Promise.all([load(), loadRequests()]);
        refreshLive();
      }
      return;
    }
    case 'takeback': {
      const rid = btn.dataset.req || a?.request?.id;
      if (!rid) return;
      try { await post(`/v1/requests/${encodeURIComponent(rid)}/cancel`, {}); } catch (e) { toast({ kind: 'error', title: t('err.failed'), body: errText(e) }); }
      await Promise.all([load(), loadRequests()]);
      render({ keepScroll: true });
      return;
    }
    case 'remove': {
      if (!a) return;
      const ok = await confirm({ title: t('remove.title', { name: a.name }), body: t('remove.body'), ok: t('app.remove'), danger: true });
      if (!ok) return;
      if (state.data.install !== 'allowed') {
        const r = await withPIN(a, 'remove', pin => post('/v1/remove', { app: a.id, guardian_pin: pin }));
        if (r) jobStarted(r);
        return;
      }
      try {
        jobStarted(await post('/v1/remove', { app: a.id }));
      } catch (e) { toast({ kind: 'error', title: t('failed.remove', { name: a.name }), body: errText(e), timeout: 8000 }); }
      return;
    }
    case 'cancel':
      try { await post(`/v1/jobs/${encodeURIComponent(btn.dataset.job)}/cancel`, {}); } catch { /* finished meanwhile */ }
      poll();
      return;
    case 'usb-refresh':
      await loadSources(); render({ keepScroll: true });
      return;
    case 'install-from': {
      if (!a) return;
      const source = btn.dataset.kind === 'usb' ? { kind: 'usb', path: btn.dataset.path } : { kind: 'hub', url: btn.dataset.url };
      if (state.data.install !== 'allowed' && !a.approved) await installWithPIN(a, { source });
      else await doInstall(a, { source });
      return;
    }
  }
}

async function loadSources() {
  try {
    const r = await api('/v1/sources', { timeout: 15000 });
    state.sources = r.sources || [];
    state.hubDefault = r.hub || '';
  } catch { state.sources = []; }
}

document.addEventListener('click', e => {
  const link = e.target.closest('a[data-link]');
  if (link && !e.defaultPrevented && e.button === 0 && !e.ctrlKey && !e.metaKey) {
    e.preventDefault();
    if (link.hasAttribute('data-back') && history.state?.from) { history.back(); return; }
    navigate(link.getAttribute('href'));
    return;
  }
  const thumb = e.target.closest('[data-shot]');
  if (thumb) {
    const i = +thumb.dataset.shot;
    const a = app(parse().id);
    const img = $('#st-shot');
    if (a && img) {
      img.src = '/meta/' + a.screenshots[i];
      img.alt = t('shot.n', { n: i + 1, total: a.screenshots.length });
      document.querySelectorAll('[data-shot]').forEach(b => b.setAttribute('aria-current', String(b === thumb)));
    }
    return;
  }
  const btn = e.target.closest('button[data-act]');
  if (btn && !btn.disabled) onAction(btn);
});
document.addEventListener('keydown', e => {
  const thumb = e.target.closest?.('[data-shot]');
  if (thumb && (e.key === 'ArrowRight' || e.key === 'ArrowLeft')) {
    const all = [...document.querySelectorAll('[data-shot]')];
    const next = all[(all.indexOf(thumb) + (e.key === 'ArrowRight' ? 1 : all.length - 1)) % all.length];
    next.focus(); next.click(); e.preventDefault();
  }
});
document.addEventListener('submit', async e => {
  if (e.target.id !== 'st-hub-form') return;
  e.preventDefault();
  const url = $('#st-hub').value.trim();
  try { state.hub = (await api('/v1/sources/hub?url=' + encodeURIComponent(url), { timeout: 15000 })).source; }
  catch { state.hub = { url, apps: [], error: true }; }
  render({ keepScroll: true });
});
let qTimer;
$('#st-q').addEventListener('input', e => {
  clearTimeout(qTimer);
  const q = e.target.value;
  qTimer = setTimeout(() => {
    if (!q.trim()) { if (parse().page === 'search') navigate('/', { replace: true }); return; }
    navigate('/search?q=' + encodeURIComponent(q), { replace: parse().page === 'search' });
  }, 180);
});
addEventListener('popstate', () => render());
onLang(() => render({ keepScroll: true }));

document.body.insertAdjacentHTML('afterbegin', sprite());
(async () => {
  render();
  // Sources can wait for a hub search on the network (mDNS), so the page doesn't wait for them.
  loadSources().then(() => render({ keepScroll: true }));
  await Promise.all([load(), loadRequests()]);
  try { state.jobs = (await api('/v1/jobs')).jobs || []; state.jobs.forEach(j => { if (j.state !== 'queued' && j.state !== 'running') done.add(j.id); }); } catch { /* none yet */ }
  render();
  poll();
})();
