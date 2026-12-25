// The profile picker: the kiosk shows it between sessions. Pick a profile, type its PIN if it has one, and the
// computer opens as that profile.
import { t, esc, onLang, applyI18n } from '/shared/khoj-os.js';
import { ready, call, avatar, displayName, statusLine, hm } from '/p/common.js';

await ready; // the strings (i18n catalogs)

const $ = (s, r = document) => r.querySelector(s);
let data = null;
let pad = null; // the open PIN pad

onLang(() => { applyI18n(); render(); });

async function load() {
  const r = await call('/profiles', { timeout: 8000 });
  if (r.ok) data = r.data;
  else if (!data) data = { profiles: [], error: r.data.error || 'unavailable' };
  render();
}

function byId(id) { return data?.profiles.find(p => p.id === id); }

function render() {
  if (!data) return;
  const people = $('#people');
  const turn = $('#turn');
  const notice = $('#notice');
  if (data.error) {
    turn.innerHTML = '';
    notice.hidden = true;
    people.innerHTML = `<li class="kp-empty-state" data-testid="picker-error"><p>${esc(data.error === 'state_error' ? t('kp.err.state2') : t('kp.err.unavailable2'))}</p>
      <button type="button" class="k-btn k-btn--primary" data-act="retry">${esc(t('kp.retry'))}</button></li>`;
    return;
  }
  // Whose turn
  turn.innerHTML = '';
  if (data.turn && byId(data.turn.profile)) {
    const p = byId(data.turn.profile);
    turn.innerHTML = `${avatar(p.avatar)}<span>${esc(t('kp.turn.now', { name: displayName(p), time: hm(data.turn.end) }))}</span>`;
  }
  if (data.next_turn && byId(data.next_turn.profile)) {
    const p = byId(data.next_turn.profile);
    const s = document.createElement('span');
    s.className = 'kp-turn-next';
    s.textContent = t('kp.turn.next', { name: displayName(p), time: hm(data.next_turn.start) });
    turn.append(s);
  }
  // Why the last session ended
  if (data.notice && byId(data.notice.profile)) {
    const p = byId(data.notice.profile);
    let key = 'kp.notice.' + (data.notice.reason === 'switched' ? 'finished' : data.notice.reason);
    const vars = { name: displayName(p) };
    if (data.notice.reason === 'turn') {
      if (data.turn && byId(data.turn.profile)) vars.next = displayName(byId(data.turn.profile)); else key = 'kp.notice.turn2';
    }
    notice.textContent = t(key, vars);
    notice.hidden = false;
    notice.classList.remove('kp-notice--why');
  } else if (!notice.classList.contains('kp-notice--why')) notice.hidden = true;

  const students = data.profiles.filter(p => p.kind === 'student');
  people.innerHTML = students.map(p => {
    const blocked = !p.now_allowed;
    let status = statusLine(p);
    if (p.blocked_reason === 'turn' && data.turn && byId(data.turn.profile)) status = t('kp.notturn', { name: displayName(byId(data.turn.profile)) });
    const limit = p.daily_limit_minutes;
    const left = p.time_left_minutes;
    const frac = limit == null || left == null ? 1 : Math.max(0, Math.min(1, left / Math.max(1, limit + (p.extra_minutes_today || 0))));
    // Blocked: a clock (time is over, or not now). Has a PIN: a key. Never the same icon for both.
    const icon = blocked ? '<svg class="k-icon" aria-hidden="true"><use href="/shared/icons.svg#clock"></use></svg>'
      : (p.has_pin ? '<svg class="k-icon" aria-hidden="true"><use href="/p/avatars.svg#key"></use></svg>' : '');
    return `<li><button type="button" class="kp-person" data-id="${esc(p.id)}" data-testid="person-${esc(p.id)}"
        aria-disabled="${blocked}" aria-label="${esc(displayName(p) + '. ' + status)}">
      <span class="kp-ring" style="--left:${frac.toFixed(3)}" ${limit == null ? 'data-unlimited' : ''}>${avatar(p.avatar)}</span>
      <span class="kp-name">${esc(displayName(p))}</span>
      <span class="kp-status">${icon}<span>${esc(status)}</span></span>
    </button></li>`;
  }).join('');
  if (!students.length) {
    people.innerHTML = `<li class="kp-empty-state" data-testid="picker-empty"><p>${esc(t('kp.empty'))}</p>
      <a class="k-btn k-btn--primary" href="/manage/#add"><svg class="k-icon" aria-hidden="true"><use href="/p/avatars.svg#plus"></use></svg><span>${esc(t('kp.empty.add'))}</span></a></li>`;
  }

  const parents = data.profiles.filter(p => p.kind === 'parent');
  $('#parents').innerHTML = parents.map(p => `<button type="button" class="kp-parent" data-id="${esc(p.id)}" data-testid="parent-${esc(p.id)}">
      ${avatar(p.avatar)}<span class="kp-parent-text"><strong>${esc(t('kp.parent'))}</strong><small>${esc(p.name || t('kp.parent.sub'))}</small></span></button>`).join('');
}

// Why a child cannot start now, and who to ask.
function whyText(p) {
  const vars = { name: displayName(p) };
  switch (p.blocked_reason) {
    case 'daily_limit': return t('kp.why.daily_limit', vars);
    case 'run_hours': return p.next_change ? t('kp.why.run_hours', { ...vars, time: hm(p.next_change) }) : t('kp.why.run_hours0', vars);
    case 'turn': {
      const other = data.turn && byId(data.turn.profile);
      return other ? t('kp.why.turn', { ...vars, other: displayName(other) }) : t('kp.why.run_hours0', vars);
    }
    default: return t('kp.why.device', vars);
  }
}

function explain(b, p) {
  const notice = $('#notice');
  notice.textContent = whyText(p);
  notice.hidden = false;
  notice.classList.add('kp-notice--why');
  b.animate?.([{ transform: 'translateX(0)' }, { transform: 'translateX(-6px)' }, { transform: 'translateX(6px)' }, { transform: 'translateX(0)' }], { duration: 240 });
}

document.addEventListener('click', (e) => {
  if (e.target.closest('[data-act="retry"]')) { data = null; $('#people').innerHTML = ''; load(); return; }
  const b = e.target.closest('.kp-person, .kp-parent');
  if (!b || pad) return;
  const p = byId(b.dataset.id);
  if (!p) return;
  if (p.kind === 'student' && !p.now_allowed) { explain(b, p); return; }
  if (p.kind === 'parent' || p.has_pin) openPad(p);
  else start(p, '');
});

async function start(p, pin) {
  const r = await call('/session/start', { method: 'POST', body: { profile: p.id, pin } });
  if (r.ok) { opening(p); return null; }
  return r;
}

function opening(p) {
  closePad();
  const s = document.createElement('div');
  s.className = 'kp-scrim';
  s.innerHTML = `<div class="kp-opening" role="status" data-testid="opening">${avatar(p.avatar)}<p>${esc(t('kp.opening', { name: displayName(p) }))}</p></div>`;
  document.body.append(s);
}

function errorText(p, r) {
  const d = r.data || {};
  switch (d.error) {
    case 'pin_wrong': return Number.isInteger(d.attempts_left) && d.attempts_left > 0 ? t('kp.pin.wrong', { n: d.attempts_left }) : t('kp.pin.wrong0');
    case 'rate_limited': return t('kp.pin.wait2', { s: d.retry_after || 30 });
    case 'not_allowed': return t('kp.err.not_allowed', { name: displayName(p) });
    case 'unavailable': case 'policyd_unavailable': return t('kp.err.unavailable2');
    default: return t('kp.err.generic');
  }
}

function openPad(p) {
  const parent = p.kind === 'parent';
  const max = parent ? 6 : 4; // a profile PIN is 4 digits; the parent's (or guardian's) PIN is 4 to 6, as setup asks
  let digits = '';
  let busy = false;
  const el = document.createElement('div');
  el.className = 'kp-scrim';
  el.innerHTML = `<div class="kp-pad" role="dialog" aria-modal="true" aria-labelledby="pad-title" data-testid="pin-pad">
    ${avatar(p.avatar)}
    <h2 id="pad-title">${esc(parent ? t('kp.pin.parent2') : t('kp.pin.title', { name: displayName(p) }))}</h2>
    ${parent ? `<p class="kp-pad-note">${esc(t('kp.pin.parent.note'))}</p>` : ''}
    <div class="kp-dots" aria-hidden="true"></div>
    <p class="kp-pad-msg" role="alert" data-testid="pin-msg"></p>
    <div class="kp-keys">
      ${[1, 2, 3, 4, 5, 6, 7, 8, 9].map(n => `<button type="button" class="kp-key" data-k="${n}">${n}</button>`).join('')}
      <button type="button" class="kp-key kp-key--quiet" data-k="back" aria-label="${esc(t('kp.pin.back'))}"><svg class="k-icon" aria-hidden="true"><use href="/p/avatars.svg#backspace"></use></svg></button>
      <button type="button" class="kp-key" data-k="0">0</button>
      <button type="button" class="kp-key kp-key--ok" data-k="ok">${esc(t('kp.pin.ok'))}</button>
    </div>
    <button type="button" class="k-btn k-btn--quiet kp-pad-cancel" data-k="cancel">${esc(t('kp.cancel'))}</button>
  </div>`;
  document.body.append(el);
  const dots = el.querySelector('.kp-dots');
  const msg = el.querySelector('.kp-pad-msg');
  const paint = () => {
    const n = parent ? Math.max(4, digits.length) : 4;
    dots.innerHTML = Array.from({ length: n }, (_, i) => `<span class="${i < digits.length ? 'on' : ''}"></span>`).join('');
  };
  const setBusy = (v) => { busy = v; el.querySelectorAll('.kp-key').forEach(k => { k.disabled = v; }); };
  const submit = async () => {
    if (busy || digits.length < 4) return;
    setBusy(true);
    msg.className = 'kp-pad-msg';
    msg.textContent = '';
    const r = await start(p, digits);
    if (!r) return;
    digits = '';
    paint();
    msg.className = 'kp-pad-msg err';
    msg.textContent = errorText(p, r);
    if (r.data?.error === 'rate_limited') {
      // Count down live, then let the child try again.
      let left = Math.max(1, Math.ceil(r.data.retry_after || 30));
      const tick = setInterval(() => {
        left -= 1;
        if (!pad || pad.el !== el) { clearInterval(tick); return; }
        if (left <= 0) { clearInterval(tick); setBusy(false); msg.textContent = ''; return; }
        msg.textContent = t('kp.pin.wait2', { s: left });
      }, 1000);
    } else setBusy(false);
    if (r.data?.error === 'not_allowed') setTimeout(() => { closePad(); load(); }, 2500);
  };
  const press = (k) => {
    if (k === 'cancel') { closePad(); return; }
    if (busy) return;
    if (k === 'back') digits = digits.slice(0, -1);
    else if (k === 'ok') { submit(); return; }
    else if (/^\d$/.test(k) && digits.length < max) digits += k;
    paint();
    if (!parent && digits.length === 4) submit();
  };
  el.addEventListener('click', (e) => {
    const k = e.target.closest('[data-k]');
    if (k) press(k.dataset.k);
    else if (e.target === el) closePad();
  });
  const onKey = (e) => {
    if (e.key === 'Escape') press('cancel');
    else if (e.key === 'Backspace') press('back');
    else if (e.key === 'Enter') press('ok');
    else if (/^\d$/.test(e.key)) press(e.key);
    else return;
    e.preventDefault();
  };
  document.addEventListener('keydown', onKey);
  pad = { el, onKey };
  paint();
  el.querySelector('[data-k="1"]').focus();
}

function closePad() {
  if (!pad) return;
  document.removeEventListener('keydown', pad.onKey);
  pad.el.remove();
  pad = null;
}

load();
setInterval(() => { if (!pad) load(); }, 20000);
document.addEventListener('visibilitychange', () => { if (!document.hidden && !pad) load(); });
