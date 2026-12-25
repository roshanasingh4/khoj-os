// Requests on the computer: the child's "Ask" and its outcome, for every screen that offers one (time over and the
// 5-minute warning, the blocked-site screen, My requests). It talks to khoj-requests through khoj-web
// (/api/requests/v1/*, docs/contracts.md "Requests") and has its own catalogs (/requests/i18n/<locale>.json).
//
//   import { ready, mountMoreTime, mountSite, outcome } from '/requests/rq.js';
//   await ready;                         // the catalog is loaded
//   mountMoreTime(el)                    // 15 / 30 / 60 minutes, then the answer
//   mountSite(el, 'example.org')         // asks first whether to share the site's name
import { load, CODES, normalize } from '/shared/i18n/i18n.js';
import * as K from '/shared/khoj-os.js';

const BASE = '/api/requests/v1/requests';
let cat = null;
const listeners = new Set();

/** The screen language: the device setting (any of the eight), else the shared runtime's. */
export function lang() {
  let l = null;
  try { l = normalize(localStorage.getItem('khoj.lang') || ''); } catch { /* storage off */ }
  if (!CODES.includes(l)) l = K.getLang();
  return CODES.includes(l) ? l : 'en';
}

async function loadCat() {
  let fallback;
  try { fallback = localStorage.getItem('khoj.fallback') || undefined; } catch { /* storage off */ }
  cat = await load('/requests/i18n/', lang(), { fallback });
  document.querySelectorAll('[data-rq]').forEach(el => el.dispatchEvent(new CustomEvent('rq:lang')));
  listeners.forEach(fn => fn());
}
export const ready = loadCat().catch(() => { cat = { t: k => k, has: () => false }; });
K.onLang(() => { loadCat().catch(() => {}); });
export function onLang(fn) { listeners.add(fn); return () => listeners.delete(fn); }

export function t(key, vars) { return cat ? cat.t(key, vars) : ''; }

/** Fill [data-i18n] under root from the requests catalog only. */
export function applyText(root) {
  root.querySelectorAll('[data-i18n]').forEach(el => { if (cat?.has(el.dataset.i18n)) el.textContent = cat.t(el.dataset.i18n); });
  root.querySelectorAll('[data-i18n-attr]').forEach(el => {
    for (const pair of el.dataset.i18nAttr.split(',')) {
      const [attr, key] = pair.split(':').map(s => s.trim());
      if (attr && key && cat?.has(key)) el.setAttribute(attr, cat.t(key));
    }
  });
}

async function call(path, body) {
  const ctl = new AbortController();
  const timer = setTimeout(() => ctl.abort(), 8000);
  try {
    let res;
    try {
      res = await fetch(BASE + path, {
        method: body === undefined ? 'GET' : 'POST', cache: 'no-store', signal: ctl.signal,
        headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
        body: body === undefined ? undefined : JSON.stringify(body),
      });
    } catch { throw Object.assign(new Error('network'), { code: 'network', status: 0 }); }
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      throw Object.assign(new Error(data.error || 'failed'), {
        status: res.status, code: data.error || 'failed', data,
        retryAfter: Number(data.retry_after) || Number(res.headers.get('Retry-After')) || 0,
      });
    }
    return data;
  } finally { clearTimeout(timer); }
}

export const api = {
  list: (kind) => call(kind ? `?kind=${encodeURIComponent(kind)}` : ''),
  get: (id) => call('/' + encodeURIComponent(id)),
  ask: (body) => call('', body),
  cancel: (id) => call(`/${encodeURIComponent(id)}/cancel`, {}),
  decide: (id, decision, pin) => call(`/${encodeURIComponent(id)}/decide`, { decision, pin }),
};

/** Who answers, in words for the child: "your parent", "your teacher", "your school". */
export function who(role) { return t('who.' + (role || 'parent')); }

const day = (iso) => {
  const [y, m, d] = iso.split('-').map(Number);
  const date = new Date(y, m - 1, d);
  const today = new Date(); today.setHours(0, 0, 0, 0);
  const n = Math.round((date - today) / 86400000);
  if (n === 0) return t('date.today');
  if (n === 1) return t('date.tomorrow');
  return date.toLocaleDateString(lang() + '-IN', { weekday: 'long', day: 'numeric', month: 'long' });
};

/** One line saying what was asked. */
export function what(r) {
  switch (r.kind) {
    case 'more_time': return t('what.more_time', { n: r.minutes });
    case 'extra_hours': return t('what.extra_hours', { n: r.minutes, date: day(r.date) });
    case 'app_install': return t('what.app_install', { app: r.app_name || r.app });
    case 'site': return t('what.site', { domain: r.domain });
  }
  return '';
}

/** The outcome, with who decided: "Approved by Mummy", "Your teacher said not now". */
export function outcome(r) {
  const d = r.decided_by;
  const by = (verb) => {
    if (!d) return t(`out.${verb}.parent`);
    if (d.via === 'rule') return t(`out.${verb}.rule`);
    if (d.name) return t(`out.${verb}.by`, { name: d.name });
    if (d.via === 'computer') return t(`out.${verb}.computer`);
    return t(`out.${verb}.${d.role || 'parent'}`);
  };
  switch (r.state) {
    case 'pending':
      if (r.relay === 'queued') return t('out.queued', { who: who(r.approver) });
      if (r.relay === 'local') return t('out.local');
      return t('out.pending', { who: who(r.approver) });
    case 'approved': return by('approved');
    case 'denied': return by('denied');
    case 'expired': return t('out.expired');
    case 'cancelled': return t('out.cancelled');
  }
  return '';
}

/** What happened after a yes, if there is something to say. */
export function applied(r) {
  if (r.state !== 'approved') return '';
  switch (r.applied) {
    case 'done': return r.kind === 'more_time' || r.kind === 'extra_hours' ? t('applied.time', { n: r.minutes }) : r.kind === 'site' ? t('applied.site') : '';
    case 'waiting': return t('applied.waiting', { date: day(r.date) });
    case 'store': return t('applied.store');
    case 'policy': return t('applied.policy');
    case 'unused': return t('applied.unused');
    case 'failed': return t('applied.failed');
  }
  return '';
}

/** A sentence for an error from khoj-requests. */
export function errorText(e) {
  switch (e.code) {
    case 'exam_mode': return t('err.exam_mode');
    case 'rate_limited': return t('err.rate_limited', { n: Math.max(1, Math.ceil((e.retryAfter || 60) / 60)) });
    case 'not_onboarded': return t('err.not_onboarded');
    case 'pin_wrong': return t('err.pin_wrong');
    case 'not_your_decision': return t('err.not_your_decision');
    case 'already_decided': return t('err.already_decided');
    case 'expired': return t('out.expired');
    case 'network': case 'policy_unavailable': return t('err.unavailable');
  }
  return t('err.failed');
}

export const state = (r) => r.state === 'pending' ? 'waiting' : r.state === 'approved' ? 'yes' : r.state === 'denied' ? 'no' : 'over';

function el(tag, attrs = {}, ...kids) {
  const n = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (k === 'class') n.className = v;
    else if (k === 'text') n.textContent = v;
    else if (k.startsWith('on')) n.addEventListener(k.slice(2), v);
    else if (v !== false && v != null) n.setAttribute(k, v === true ? '' : v);
  }
  for (const c of kids) if (c) n.append(c);
  return n;
}
export { el };

/**
 * Follow one request until it is decided: calls render(r) on each change. Stops when the request is final and applied
 * (or after 30 minutes). Returns a stop function.
 */
export function follow(id, render) {
  let stop = false, last = '';
  const started = Date.now();
  (async () => {
    while (!stop && Date.now() - started < 30 * 60 * 1000) {
      try {
        const r = await api.get(id);
        const sig = `${r.state}/${r.relay}/${r.applied}`;
        if (sig !== last) { last = sig; render(r); }
        if (r.state !== 'pending' && r.applied !== 'waiting' && (r.state !== 'approved' || r.applied)) return;
      } catch { /* keep trying */ }
      await new Promise(res => setTimeout(res, 2000));
    }
  })();
  return () => { stop = true; };
}

/** The status line under an Ask: what was asked and where it stands. */
function statusLine(root) {
  const line = el('p', { class: 'rq-status', role: 'status', 'data-testid': 'rq-status' });
  const sub = el('p', { class: 'rq-status-sub', 'data-testid': 'rq-applied' });
  root.append(line, sub);
  return (r, err) => {
    if (err) { line.dataset.state = 'error'; line.textContent = errorText(err); sub.textContent = ''; return; }
    line.dataset.state = state(r);
    line.textContent = outcome(r);
    sub.textContent = applied(r);
  };
}

/** Open request of a kind, if any (so a reload shows it instead of a new Ask). */
async function openOf(kind, match = () => true) {
  try {
    const l = await api.list(kind);
    return { list: l, open: (l.requests || []).find(r => r.kind === kind && match(r) && (r.state === 'pending' || (r.state === 'approved' && r.applied !== 'done'))) };
  } catch (e) { return { list: null, open: null, error: e }; }
}

/**
 * "Ask for more time": three choices (15, 30, 60 minutes), then the answer, on the time-over screen and the
 * 5-minute warning. Hidden when asking is not possible (exam mode, khoj-requests not installed).
 */
export async function mountMoreTime(host, { onApproved } = {}) {
  await ready;
  host.dataset.rq = 'more_time';
  host.classList.add('rq', 'rq-ask');
  const { list, open } = await openOf('more_time');
  if (!list) { host.hidden = true; return; }
  const can = list.can_ask?.more_time;
  host.replaceChildren();
  const title = el('h2', { class: 'rq-ask-title', id: 'rq-mt-title' });
  const sub = el('p', { class: 'rq-ask-sub' });
  const choices = el('div', { class: 'rq-choices', role: 'group', 'aria-labelledby': 'rq-mt-title' });
  host.append(title, sub, choices);
  const show = statusLine(host);
  const text = () => {
    title.textContent = t('ask.more.title');
    sub.textContent = can && !can.allowed ? t('err.exam_mode') : t('ask.more.sub', { who: who(can?.approver) });
    choices.querySelectorAll('button').forEach(b => {
      b.querySelector('.rq-n').textContent = new Intl.NumberFormat(lang() + '-IN').format(+b.value);
      b.querySelector('.rq-u').textContent = t('ask.min');
      b.setAttribute('aria-label', t('ask.more.n', { n: +b.value }));
    });
  };
  let stop = null;
  const track = (r) => {
    choices.hidden = true;
    stop?.();
    stop = follow(r.id, (x) => {
      show(x);
      if (x.state === 'approved' && x.applied === 'done') onApproved?.(x);
      if (x.state === 'denied' || x.state === 'expired' || x.state === 'cancelled') choices.hidden = false;
    });
  };
  // Choosing an amount only asks "Ask for 30 more minutes?"; nothing is sent until the child says yes.
  const confirmBox = el('div', { class: 'rq-confirm', hidden: true, 'data-testid': 'ask-more-confirm' });
  const confirmQ = el('p', { class: 'rq-confirm-q', id: 'rq-mt-q' });
  const sendBtn = el('button', { type: 'button', class: 'k-btn k-btn--primary', 'data-testid': 'ask-more-send' });
  const backBtn = el('button', { type: 'button', class: 'k-btn rq-back', 'data-testid': 'ask-more-back' });
  confirmBox.append(confirmQ, el('div', { class: 'rq-confirm-acts' }, sendBtn, backBtn));
  choices.after(confirmBox);
  let picked = 0;
  const confirmText = () => {
    confirmQ.textContent = picked ? t('ask.more.confirm', { n: picked }) : '';
    sendBtn.textContent = t('ask.more.send');
    backBtn.textContent = t('ask.more.back');
  };
  const pick = (m) => {
    picked = m;
    confirmText();
    choices.hidden = !!m;
    confirmBox.hidden = !m;
    (m ? sendBtn : choices.querySelector(`[value="${picked || 15}"]`))?.focus();
  };
  backBtn.addEventListener('click', () => { const m = picked; pick(0); choices.querySelector(`[value="${m}"]`)?.focus(); });
  sendBtn.addEventListener('click', async () => {
    sendBtn.disabled = backBtn.disabled = true;
    try { const r = await api.ask({ kind: 'more_time', minutes: picked }); picked = 0; confirmBox.hidden = true; track(r); }
    catch (e) { show(null, e); }
    finally { sendBtn.disabled = backBtn.disabled = false; }
  });
  for (const m of [15, 30, 60]) {
    choices.append(el('button', {
      type: 'button', class: 'rq-choice', value: String(m), 'data-testid': `ask-more-${m}`,
      onclick: () => pick(m),
    }, el('span', { class: 'rq-n' }), el('span', { class: 'rq-u' })));
  }
  if (can && !can.allowed) choices.hidden = true;
  text();
  host.addEventListener('rq:lang', () => { text(); confirmText(); });
  if (open) track(open);
}

/**
 * "Ask to open this site" on the blocked-site screen. Nothing is sent until the child chooses to share the site's
 * name; only the domain goes (never the page, the address or the history).
 */
export async function mountSite(host, domain) {
  await ready;
  if (!domain) { host.hidden = true; return; }
  host.dataset.rq = 'site';
  host.classList.add('rq', 'rq-site');
  const { list, open } = await openOf('site', r => r.domain === domain.replace(/^www\./, ''));
  if (!list || list.can_ask?.site?.allowed === false) { host.hidden = true; return; }
  const approver = list.can_ask?.site?.approver;
  host.replaceChildren();
  const start = el('button', { type: 'button', class: 'k-btn rq-site-ask', 'data-testid': 'ask-site' });
  const consent = el('div', { class: 'rq-consent', hidden: true, 'data-testid': 'ask-site-consent' });
  const ctext = el('p', { class: 'rq-consent-text' });
  const share = el('button', { type: 'button', class: 'k-btn k-btn--primary', 'data-testid': 'ask-site-share' });
  const no = el('button', { type: 'button', class: 'k-btn k-btn--quiet' });
  consent.append(ctext, el('div', { class: 'rq-row' }, share, no));
  host.append(start, consent);
  const show = statusLine(host);
  const text = () => {
    start.textContent = t('site.ask');
    ctext.textContent = t('site.consent', { domain, who: who(approver) });
    share.textContent = t('site.share');
    no.textContent = t('site.no');
  };
  start.addEventListener('click', () => { start.hidden = true; consent.hidden = false; share.focus(); });
  no.addEventListener('click', () => { consent.hidden = true; start.hidden = false; start.focus(); });
  const track = (r) => { start.hidden = true; consent.hidden = true; follow(r.id, show); };
  share.addEventListener('click', async () => {
    share.disabled = true;
    try { track(await api.ask({ kind: 'site', domain })); } catch (e) { consent.hidden = true; show(null, e); }
    share.disabled = false;
  });
  text();
  host.addEventListener('rq:lang', () => { text(); confirmText(); });
  if (open) track(open);
}
