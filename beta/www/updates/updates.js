// Settings, Software updates: the version, the channel (stable, beta, canary), the last check, Check now, and
// switching channel with the guardian PIN (the school admin's PIN at school; on the dashboard when linked).
import { addCatalog, t, applyI18n, api, esc, onLang, toast as showToast, dialog, formatTime, formatDate } from '/shared/khoj-os.js';

// One message at a time: a new one replaces the last (it fades out), so they never stack up.
let dropToast = null;
const toast = o => { dropToast?.(); dropToast = showToast(o); return dropToast; };

await addCatalog('/i18n/');

const $ = s => document.querySelector(s);
const view = $('#view');
const CHANNELS = ['stable', 'beta', 'canary'];
const SPEED = { stable: 0, beta: 1, canary: 2 };
let st = null, health = null, pick = null, timer = 0;

function ago(iso) {
  if (!iso) return null;
  const d = new Date(iso);
  if (isNaN(d)) return null;
  const min = Math.round((Date.now() - d) / 60000);
  if (min < 1) return t('ago.now');
  if (min < 60) return t('ago.min', { n: min });
  if (min < 6 * 60) return t('ago.hour', { n: Math.round(min / 60) });
  if (d.toDateString() === new Date().toDateString()) return t('ago.today', { t: formatTime(d) });
  return t('ago.date', { d: formatDate(d), t: formatTime(d) });
}

function stateLine(s) {
  let cls = 'is-ok', text;
  switch (s.state) {
    case 'checking': case 'downloading': case 'staging': case 'rebooting': case 'booting': cls = 'is-busy'; break;
    case 'staged': case 'paused': cls = 'is-warn'; break;
    case 'error': case 'rolled_back': cls = 'is-bad'; break;
    case 'unknown': cls = ''; break;
  }
  if (s.paused && s.state === 'idle') { s = { ...s, state: 'paused' }; cls = 'is-warn'; }
  text = t('st.' + s.state, { v: s.staged_version || '' });
  if (text === 'st.' + s.state) text = s.state;
  if (s.state === 'idle' && s.check_result && t('res.' + s.check_result) !== 'res.' + s.check_result) text = t('res.' + s.check_result);
  return `<span class="u-dot ${cls}"></span><span>${esc(text)}</span>`;
}

function pinLabel() { return t('pin.label'); }

function errText(e) {
  if (e.code === 'pin_wrong' && e.data?.attempts_left != null) return t('err.pin_wrong_left', { n: e.data.attempts_left });
  if (e.code === 'rate_limited') return t('err.pin_locked', { n: Math.max(1, Math.ceil((e.data?.retry_after || 60) / 60)) });
  const k = 'err.' + e.code;
  return t(k) !== k ? t(k) : t('err.generic');
}

// Like api(), but keeps the error body (attempts_left, retry_after).
async function call(path, body) {
  const res = await fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body), cache: 'no-store' });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw Object.assign(new Error(data.error || res.statusText), { code: data.error, data, status: res.status });
  return data;
}

function render() {
  if (!st) return;
  const checked = ago(st.checked_at);
  const busy = ['checking', 'downloading', 'staging', 'rebooting', 'booting'].includes(st.state);
  const locked = st.change_with === 'dashboard';
  const name = st.server_name || t('up.dashboard');
  view.innerHTML = `
    <section class="u-hero" aria-labelledby="ver-l">
      <span class="u-version-label" id="ver-l">${esc(t('up.version'))}</span>
      <span class="u-version k-selectable">${esc(st.version === 'unknown' ? t('up.unknown') : st.version)}</span>
      <div class="u-state" role="status">${stateLine(st)}</div>
      <span class="u-meta">${esc(checked ? t('up.last', { when: checked }) : t('up.never'))}${st.source && st.state === 'staged' ? ' · ' + esc(t('up.from', { source: t('src.' + st.source) })) : ''}</span>
      <div class="b-actions" style="margin-top:.25rem">
        <button type="button" class="k-btn ${st.state === 'staged' ? '' : 'k-btn--primary'}" id="check" ${busy || !st.available || st.paused ? 'disabled' : ''}>
          ${esc(t(busy ? 'up.checking' : 'up.check'))}</button>
        ${st.state === 'staged' ? `<button type="button" class="k-btn k-btn--primary" id="restart">${esc(t('up.restart'))}</button>` : ''}
      </div>
    </section>

    <section class="b-section" aria-labelledby="ch-l">
      <h2 class="k-h2" id="ch-l">${esc(t('up.channel'))}</h2>
      <p class="b-note" style="margin-top:.5rem">${esc(t('up.channel.lede'))}</p>
      <div class="u-lane" role="group" aria-labelledby="ch-l">
        ${CHANNELS.map(c => `<button type="button" class="u-stop ${c === st.channel ? 'is-current' : ''}" data-ch="${c}"
            aria-pressed="${pick === c}" ${locked || c === st.channel ? 'disabled' : ''}
            aria-describedby="pace-${c}">
          <span class="u-stop-here">${c === st.channel ? esc(t('up.here')) : ''}</span>
          <span class="u-stop-name">${esc(t('ch.plain.' + c))}</span>
          <span class="u-stop-pace" id="pace-${c}">${esc(t('pace.' + c))}</span>
        </button>`).join('')}
      </div>
      ${locked ? `<div class="b-banner" style="margin-top:1rem"><svg class="k-icon" aria-hidden="true"><use href="/shared/icons.svg#info"></use></svg>
        <span>${esc(t('up.by.dashboard', { name }))}</span></div>` : ''}
      ${!locked && st.change_with === 'admin_pin' ? `<p class="b-note" style="margin-top:1rem">${esc(t('up.by.admin'))}</p>` : ''}
      <div id="panel"></div>
    </section>

    <section class="b-section" id="health"></section>
    <p class="b-section"><a class="k-btn k-btn--quiet" href="/feedback/">
      <svg class="k-icon b-icon-sm" aria-hidden="true"><use href="/img/beta-icons.svg#send"></use></svg> ${esc(t('fb.link'))}</a></p>`;
  $('#check')?.addEventListener('click', checkNow);
  $('#restart')?.addEventListener('click', restart);
  view.querySelectorAll('.u-stop:not(:disabled)').forEach(b => b.addEventListener('click', () => {
    pick = pick === b.dataset.ch ? null : b.dataset.ch;
    render();
    $('#pin')?.focus();
  }));
  renderPanel();
  renderHealth();
}

function renderPanel() {
  const box = $('#panel');
  if (!pick || !box) return;
  const canary = pick === 'canary';
  const slower = SPEED[pick] < SPEED[st.channel];
  box.innerHTML = `
    <form class="u-panel" id="switch" novalidate>
      <h3 class="k-h2">${esc(t('up.switch', { ch: t('ch.' + pick) }))}</h3>
      <p class="b-note">${esc(slower ? t('up.slower', { ch: t('ch.' + pick) }) : t('up.faster'))}</p>
      ${canary ? `<div class="u-warn" role="alert">
        <h3><svg class="k-icon b-icon-sm" aria-hidden="true"><use href="/shared/icons.svg#alert"></use></svg>${esc(t('can.title'))}</h3>
        <ul><li>${esc(t('can.1'))}</li><li>${esc(t('can.2'))}</li><li>${esc(t('can.3'))}</li></ul>
        <label class="k-check"><input type="checkbox" id="risk"> <span>${esc(t('can.ok'))}</span></label>
      </div>` : ''}
      <label class="k-field"><span class="k-field-label">${esc(pinLabel())}</span>
        <input class="k-input" id="pin" type="password" inputmode="numeric" autocomplete="off" minlength="4" maxlength="64"></label>
      <p class="k-field-error" id="pin-err" role="alert" hidden></p>
      <div class="b-actions" style="margin-top:0">
        <button type="button" class="k-btn" id="cancel">${esc(t('up.cancel'))}</button>
        <button type="submit" class="k-btn ${canary ? 'k-btn--danger' : 'k-btn--primary'}" id="go" ${canary ? 'disabled' : ''}>
          ${esc(t('up.switch', { ch: t('ch.' + pick) }))}</button>
      </div>
    </form>`;
  $('#risk')?.addEventListener('change', e => { $('#go').disabled = !e.target.checked; });
  $('#cancel').addEventListener('click', () => { pick = null; render(); });
  $('#switch').addEventListener('submit', async e => {
    e.preventDefault();
    const err = $('#pin-err');
    const pin = $('#pin').value.trim();
    if (!pin) { err.textContent = t('err.pin_required'); err.hidden = false; return; }
    const go = $('#go');
    go.disabled = true; go.textContent = t('up.switching');
    try {
      st = await call('/api/updates/v1/channel', { guardian_pin: pin, channel: pick, accept_risk: !!$('#risk')?.checked });
      const ch = pick;
      pick = null;
      render();
      toast({ title: t('up.switched', { ch: t('ch.' + ch) }), kind: 'info' });
      poll(3000);
    } catch (x) {
      err.textContent = errText(x); err.hidden = false;
      go.disabled = canary && !$('#risk')?.checked; go.textContent = t('up.switch', { ch: t('ch.' + pick) });
      $('#pin').select();
    }
  });
}

function renderHealth() {
  const box = $('#health');
  if (!box || !health) return;
  const on = health.opt_in, policy = health.source === 'policy';
  box.innerHTML = `
    <div class="u-card" aria-labelledby="h-l">
      <div class="u-switch-row">
        <h2 class="k-h2" id="h-l">${esc(t('h.title'))}</h2>
        <span class="u-pill ${on ? 'is-on' : ''}">${esc(t(on ? 'h.on' : 'h.off'))}</span>
      </div>
      <p class="b-note">${esc(t('h.lede'))}</p>
      <div><p class="b-label" style="margin:0 0 .25rem">${esc(t('h.what'))}</p>
        <ul class="b-list"><li>${esc(t('h.1'))}</li><li>${esc(t('h.2'))}</li><li>${esc(t('h.3'))}</li></ul></div>
      <p class="b-note">${esc(t('h.never'))} ${esc(t('h.where'))}</p>
      <details class="b-more" style="margin-top:0"><summary>${esc(t('h.example'))}</summary>
        <pre class="b-raw b-mono k-selectable">${esc(JSON.stringify(health.example, null, 2))}</pre></details>
      ${!health.sending ? `<p class="b-note">${esc(t('h.nosend'))}</p>` : ''}
      ${policy ? `<p class="b-note">${esc(t('h.policy'))}</p>` : `<div class="b-actions" style="margin-top:0">
        <button type="button" class="k-btn ${on ? '' : 'k-btn--primary'}" id="h-toggle">${esc(t(on ? 'h.turn.off' : 'h.turn.on'))}</button></div>`}
    </div>`;
  $('#h-toggle')?.addEventListener('click', async () => {
    const want = !on;
    const r = await dialog({ title: t(want ? 'h.dialog.on' : 'h.dialog.off'), body: want ? t('h.never') : '', iconName: 'info',
      fields: [{ id: 'pin', label: pinLabel(), type: 'password' }],
      actions: [{ id: 'cancel', label: t('up.cancel') }, { id: 'ok', label: t(want ? 'h.turn.on' : 'h.turn.off'), kind: 'primary' }] });
    if (r.action !== 'ok') return;
    try {
      await call('/api/health/v1/opt-in', { guardian_pin: r.values.pin, opt_in: want });
      health = await api('/api/health/v1');
      renderHealth();
      toast({ title: t(want ? 'h.done.on' : 'h.done.off') });
    } catch (x) { toast({ title: errText(x), kind: 'error' }); }
  });
}

async function checkNow() {
  const b = $('#check');
  b.disabled = true; b.textContent = t('up.checking');
  try { await call('/api/updates/v1/check', {}); st.state = 'checking'; render(); poll(2000); }
  catch (x) { toast({ title: errText(x), kind: 'error' }); render(); }
}

async function restart() {
  const r = await dialog({ title: t('up.restart.title'), body: t('up.restart.body'), iconName: 'restart',
    fields: [{ id: 'pin', label: pinLabel(), type: 'password' }],
    actions: [{ id: 'cancel', label: t('up.cancel') }, { id: 'ok', label: t('up.restart'), kind: 'primary' }] });
  if (r.action !== 'ok') return;
  try { await call('/api/updates/v1/restart', { guardian_pin: r.values.pin }); toast({ title: t('up.restart.ok') }); }
  catch (x) { toast({ title: errText(x), kind: 'error' }); }
}

async function load() {
  try { st = await api('/api/updates/v1/status'); } catch { st = st || { state: 'unknown', version: 'unknown', channel: 'stable', change_with: 'guardian_pin' }; }
  try { health = await api('/api/health/v1'); } catch { health = null; }
  // Keep a half-typed PIN: only redraw when nothing is being typed.
  if (!pick) render(); else { const h = $('#health'); if (h) renderHealth(); }
}

function poll(ms) {
  clearTimeout(timer);
  timer = setTimeout(async () => {
    await load();
    const busy = ['checking', 'downloading', 'staging', 'rebooting', 'booting'].includes(st?.state);
    poll(busy ? 3000 : 30000);
  }, ms);
}

onLang(() => { render(); applyI18n(); });
load().then(() => poll(30000));
