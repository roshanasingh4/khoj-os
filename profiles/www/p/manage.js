// The guardian's profile manager: add, change and remove profiles, give extra time, and set fair turns.
// Every change sends the guardian PIN, which khoj-profiles checks with khoj-policyd.
import { t, esc, confirm, onLang, applyI18n, formatDuration } from '/shared/khoj-os.js';
import { ready, call, avatar, displayName, DAYS, APPS, hm } from '/p/common.js';
import { wirePage } from '/p/page.js';

await ready; // the strings (i18n catalogs)

wirePage();
const $ = (s, r = document) => r.querySelector(s);
const LIMITS = ['device', 'none', 30, 45, 60, 90, 120, 180, 240, 360];
const IDLE_MS = 5 * 60 * 1000;
let pin = '';
let data = null;
let rota = null;
let editing = null; // profile being changed, or {} for a new one
let idle = null;

function showMsg(el, text, kind = 'ok') { el.textContent = text || ''; el.className = 'kp-msg ' + (text ? kind : ''); }

function errText(r) {
  const d = r.data || {};
  switch (d.error) {
    case 'pin_wrong': return Number.isInteger(d.attempts_left) && d.attempts_left > 0 ? t('kp.pin.wrong', { n: d.attempts_left }) : t('kp.pin.wrong0');
    case 'rate_limited': return t('kp.pin.wait2', { s: d.retry_after || 30 });
    case 'bad_profile':
      if (d.field === 'window') return t('m.err.window');
      if (d.reason === 'overlap') return t('m.err.overlap');
      return t('m.err.bad_profile', { field: d.field || '', reason: d.reason || '' });
    case 'too_many_profiles': case 'user_failed': case 'linked': case 'extend_limit': return t('m.err.' + d.error);
    case 'unavailable': case 'policyd_unavailable': return t('kp.err.unavailable2');
    case 'state_error': return t('kp.err.state2');
    default: return t('kp.err.generic');
  }
}

function bumpIdle() { clearTimeout(idle); if (pin) idle = setTimeout(lockAgain, IDLE_MS); }
['pointerdown', 'keydown'].forEach(ev => document.addEventListener(ev, bumpIdle, { passive: true }));

function lockAgain() {
  pin = '';
  $('#panel').hidden = true;
  $('#lock').hidden = false;
  $('#lock-again').hidden = true;
  $('#gpin').focus();
}

$('#lock').addEventListener('submit', async (e) => {
  e.preventDefault();
  const v = $('#gpin').value;
  if (v.length < 4) { showMsg($('#lock-msg'), t('kp.pin.wrong0'), 'err'); return; }
  const btn = $('#unlock');
  btn.disabled = true; btn.textContent = t('m.checking');
  const r = await call('/guardian/check', { method: 'POST', body: { guardian_pin: v } });
  btn.disabled = false; btn.textContent = t('m.unlock');
  $('#gpin').value = '';
  if (!r.ok) { showMsg($('#lock-msg'), errText(r), 'err'); return; }
  showMsg($('#lock-msg'), '');
  pin = v;
  $('#lock').hidden = true;
  $('#panel').hidden = false;
  $('#lock-again').hidden = false;
  bumpIdle();
  await load();
  // From the picker's "Add a child": open the new-profile form straight away.
  if (location.hash === '#add') { history.replaceState(null, '', location.pathname); openEditor(null); }
});
$('#lock-again').addEventListener('click', lockAgain);
$('#to-picker').addEventListener('click', async () => {
  const r = await call('/profiles');
  if (r.ok && r.data.active) await call('/session/end', { method: 'POST', body: {} });
  else location.assign('/');
});

async function load() {
  const [a, b] = await Promise.all([call('/profiles'), call('/rota')]);
  if (a.ok) data = a.data;
  if (b.ok) rota = b.data;
  render();
}

function meta(p) {
  const bits = [];
  if (p.kind === 'parent') bits.push(t('m.meta.parent'));
  else if (p.daily_limit_minutes == null) bits.push(t('m.meta.nolimit', { used: formatDuration(p.used_minutes_today) }));
  else bits.push(t('m.meta.limit', { used: formatDuration(p.used_minutes_today), limit: formatDuration(p.daily_limit_minutes + (p.extra_minutes_today || 0)) }));
  if (p.has_pin) bits.push(t('m.meta.pin'));
  if (p.source === 'dashboard') bits.push(t('m.meta.dash'));
  return bits.join('. ');
}

function render() {
  if (!data || !pin) return;
  applyI18n();
  $('#rows').innerHTML = data.profiles.map(p => `<div class="kp-row" data-id="${esc(p.id)}" data-testid="row-${esc(p.id)}">
    ${avatar(p.avatar)}
    <div><div class="kp-row-name">${esc(displayName(p))}</div><div class="kp-row-meta">${esc(meta(p))}</div></div>
    <div class="kp-row-actions">
      ${p.kind === 'student' && p.daily_limit_minutes != null ? `<button type="button" class="k-btn" data-act="extend">${esc(t('m.extend'))}</button>` : ''}
      <button type="button" class="k-btn" data-act="edit">${esc(t('m.edit'))}</button>
      ${p.source !== 'dashboard' ? `<button type="button" class="k-btn k-btn--quiet" data-act="remove">${esc(t('m.remove'))}</button>` : ''}
    </div></div>`).join('');
  renderRota();
  if (editing) paintEditorLabels();
}

$('#rows').addEventListener('click', async (e) => {
  const b = e.target.closest('[data-act]');
  if (!b) return;
  const p = data.profiles.find(x => x.id === b.closest('[data-id]').dataset.id);
  const msg = $('#msg');
  if (b.dataset.act === 'edit') openEditor(p);
  if (b.dataset.act === 'extend') {
    const r = await call(`/profiles/${p.id}/extend`, { method: 'POST', body: { guardian_pin: pin, minutes: 30 } });
    showMsg(msg, r.ok ? t('m.extended', { name: displayName(p) }) : errText(r), r.ok ? 'ok' : 'err');
    load();
  }
  if (b.dataset.act === 'remove') {
    const ok = await confirm({ title: t('m.remove.ask', { name: displayName(p) }), body: t('m.remove.body'), ok: t('m.remove'), cancel: t('m.cancel'), danger: true });
    if (!ok) return;
    const r = await call(`/profiles/${p.id}`, { method: 'DELETE', body: { guardian_pin: pin } });
    showMsg(msg, r.ok ? '' : errText(r), 'err');
    load();
  }
});

// ---------- editor ----------
$('#add').addEventListener('click', () => openEditor(null));
$('#e-cancel').addEventListener('click', closeEditor);

function closeEditor() { editing = null; $('#editor-wrap').hidden = true; }

function kindOf() { return $('#e-kind [aria-checked="true"]').dataset.kind; }
function setKind(k) {
  $('#e-kind').querySelectorAll('[data-kind]').forEach(b => b.setAttribute('aria-checked', String(b.dataset.kind === k)));
  $('#e-child').hidden = k !== 'student';
  paintEditorLabels();
}
$('#e-kind').addEventListener('click', (e) => { const b = e.target.closest('[data-kind]'); if (b) setKind(b.dataset.kind); });

function paintEditorLabels() {
  const isNew = !editing?.id;
  $('#h-editor').textContent = isNew ? t('m.add') : displayName(editing);
  const parent = kindOf() === 'parent';
  $('#e-pin-label').textContent = parent ? t('m.f.parentpin') : t('m.f.pin');
  $('#e-pin-hint').textContent = !isNew && editing.has_pin ? t('m.f.pin.keep') : (parent ? t('m.f.parentpin.hint') : t('m.f.pin.hint'));
  $('#e-limit').innerHTML = LIMITS.map(v => `<option value="${v}">${esc(v === 'device' ? t('m.f.limit.device') : v === 'none' ? t('m.f.limit.none') : formatDuration(v))}</option>`).join('');
  $('#e-limit').value = editing._limit ?? 'device';
  $('#e-apps-list').innerHTML = APPS.map(a => `<label class="k-check"><input type="checkbox" value="${a}" ${editing._apps.includes(a) ? 'checked' : ''}><span>${esc(t('app.' + a))}</span></label>`).join('');
  paintHours();
}

function hoursRow(r, i) {
  return `<div class="kp-hours-row" data-i="${i}">
    <span class="kp-days">${DAYS.map(d => `<button type="button" class="k-chip" data-day="${d}" aria-pressed="${r.days.includes(d)}">${esc(t('day.' + d))}</button>`).join('')}</span>
    <label>${esc(t('m.f.hours.from'))} <input class="k-input" type="time" step="300" data-f="start" value="${esc(r.start)}"></label>
    <label>${esc(t('m.f.hours.to'))} <input class="k-input" type="time" step="300" data-f="end" value="${esc(r.end === '24:00' ? '23:59' : r.end)}"></label>
    <button type="button" class="k-btn k-btn--icon k-btn--quiet" data-del aria-label="${esc(t('m.f.hours.remove'))}"><svg class="k-icon" aria-hidden="true"><use href="/shared/icons.svg#close"></use></svg></button>
  </div>`;
}
function paintHours() { $('#e-hours-list').innerHTML = editing._hours.map(hoursRow).join(''); }
$('#e-hours-add').addEventListener('click', () => {
  readHours();
  editing._hours.push({ days: ['mon', 'tue', 'wed', 'thu', 'fri'], start: '16:00', end: '20:00' });
  document.querySelector('input[name="e-hours"][value="own"]').checked = true;
  paintHours();
});
$('#e-hours-list').addEventListener('click', (e) => {
  const chip = e.target.closest('[data-day]');
  if (chip) chip.setAttribute('aria-pressed', String(chip.getAttribute('aria-pressed') !== 'true'));
  if (e.target.closest('[data-del]')) { readHours(); editing._hours.splice(+e.target.closest('[data-i]').dataset.i, 1); paintHours(); }
});
function readHours() {
  editing._hours = [...document.querySelectorAll('#e-hours-list [data-i]')].map(row => ({
    days: [...row.querySelectorAll('[data-day][aria-pressed="true"]')].map(b => b.dataset.day),
    start: row.querySelector('[data-f="start"]').value || '00:00',
    end: row.querySelector('[data-f="end"]').value || '23:59',
  }));
  return editing._hours;
}

function openEditor(p) {
  editing = p ? { ...p } : { kind: 'student', avatar: data.avatars[data.profiles.length % data.avatars.length], _new: true };
  const own = editing.own_rules || {};
  editing._limit = own.daily_limit_minutes == null ? 'device' : own.daily_limit_minutes === 0 ? 'none' : String(own.daily_limit_minutes);
  editing._hours = own.run_hours ? own.run_hours.map(r => ({ ...r, days: [...r.days] })) : [];
  editing._apps = own.allowed_apps || APPS;
  $('#e-name').value = editing.name || '';
  $('#e-pin').value = '';
  $('#e-session-wrap').hidden = !data.desktop;
  $('#e-session').value = editing.session_set || '';
  $('#e-pin-clear').checked = false;
  $('#e-pin-clear-wrap').hidden = !editing.has_pin;
  $('#e-avatars').innerHTML = data.avatars.map(a => `<label><input type="radio" name="e-av" value="${a}" ${a === editing.avatar ? 'checked' : ''} aria-label="${esc(t('av.' + a))}">${avatar(a)}</label>`).join('');
  document.querySelector(`input[name="e-hours"][value="${own.run_hours ? 'own' : 'device'}"]`).checked = true;
  document.querySelector(`input[name="e-apps"][value="${own.allowed_apps ? 'own' : 'device'}"]`).checked = true;
  const dash = editing.source === 'dashboard';
  $('#e-kind').querySelectorAll('button').forEach(b => { b.disabled = dash; });
  $('#e-child').querySelectorAll('input, select, button').forEach(el => { el.disabled = dash; });
  showMsg($('#e-msg'), dash ? t('m.err.linked') : '', 'err');
  $('#editor-wrap').hidden = false;
  setKind(editing.kind);
  $('#e-name').focus();
  $('#editor-wrap').scrollIntoView({ block: 'start' });
}

$('#editor').addEventListener('submit', async (e) => {
  e.preventDefault();
  const kind = kindOf();
  const prof = { name: $('#e-name').value.trim(), kind, avatar: (document.querySelector('input[name="e-av"]:checked') || {}).value };
  const newPin = $('#e-pin').value;
  if (newPin && !/^\d{4}$/.test(newPin)) { showMsg($('#e-msg'), t('m.err.bad_profile', { field: t('m.f.pin'), reason: '0000-9999' }), 'err'); return; }
  if (newPin) prof.pin = newPin; else if ($('#e-pin-clear').checked) prof.pin = '';
  if (data.desktop) prof.session = $('#e-session').value;
  if (kind === 'student' && editing.source !== 'dashboard') {
    const lv = $('#e-limit').value;
    prof.daily_limit_minutes = lv === 'device' ? null : lv === 'none' ? 0 : +lv;
    const ownHours = document.querySelector('input[name="e-hours"]:checked').value === 'own';
    prof.run_hours = ownHours ? readHours().map(r => ({ ...r, end: r.end === '23:59' ? '24:00' : r.end })) : null;
    const ownApps = document.querySelector('input[name="e-apps"]:checked').value === 'own';
    prof.allowed_apps = ownApps ? ['khoj-browser', ...[...document.querySelectorAll('#e-apps-list input:checked')].map(i => i.value)] : null;
  }
  if (editing.source === 'dashboard') { delete prof.kind; }
  const r = editing._new
    ? await call('/profiles', { method: 'POST', body: { guardian_pin: pin, profile: prof } })
    : await call(`/profiles/${editing.id}`, { method: 'PUT', body: { guardian_pin: pin, profile: prof } });
  if (!r.ok) { showMsg($('#e-msg'), errText(r), 'err'); return; }
  closeEditor();
  showMsg($('#msg'), t('m.saved'));
  await load();
});

// ---------- rota ----------
function renderRota() {
  const students = data.profiles.filter(p => p.kind === 'student');
  const byId = (id) => data.profiles.find(p => p.id === id);
  const today = rota?.today || [];
  const now = rota?.turn;
  $('#rota-today').innerHTML = today.length ? today.map(s => {
    const p = byId(s.profile);
    const isNow = now && now.profile === s.profile && hm(now.end) === hm(todayAt(s.end));
    return `<li class="${isNow ? 'now' : ''}">${avatar(p?.avatar)}<span class="kp-rota-time">${esc(hm(todayAt(s.start)))} \u2013 ${esc(hm(todayAt(s.end)))}</span><span>${esc(p ? displayName(p) : s.profile)}</span></li>`;
  }).join('') : `<li>${esc(t('m.rota.none'))}</li>`;
  const kids = $('#r-kids');
  const picked = new Set([...kids.querySelectorAll('[aria-pressed="true"]')].map(b => b.dataset.id));
  const fresh = kids.children.length === 0;
  kids.innerHTML = students.map(p => `<button type="button" class="k-chip" data-id="${esc(p.id)}" aria-pressed="${fresh || picked.has(p.id)}">${esc(displayName(p))}</button>`).join('');
  const days = $('#r-days');
  if (!days.children.length) days.innerHTML = DAYS.map(d => `<button type="button" class="k-chip" data-day="${d}" aria-pressed="true">${esc(t('day.' + d))}</button>`).join('');
  else days.querySelectorAll('[data-day]').forEach(b => { b.textContent = t('day.' + b.dataset.day); });
  if (rota?.rota) $('#r-strict').checked = rota.rota.slots.length ? rota.rota.strict : $('#r-strict').checked;
}
function todayAt(hhmm) {
  const [h, m] = hhmm.split(':').map(Number);
  const d = new Date(); d.setHours(h, m, 0, 0); return d.toISOString();
}
for (const id of ['#r-kids', '#r-days']) {
  $(id).addEventListener('click', (e) => {
    const b = e.target.closest('.k-chip');
    if (b) b.setAttribute('aria-pressed', String(b.getAttribute('aria-pressed') !== 'true'));
  });
}
$('#rota').addEventListener('submit', async (e) => {
  e.preventDefault();
  const profiles = [...document.querySelectorAll('#r-kids [aria-pressed="true"]')].map(b => b.dataset.id);
  if (profiles.length < 2) { showMsg($('#r-msg'), t('m.rota.needTwo'), 'err'); return; }
  const days = [...document.querySelectorAll('#r-days [aria-pressed="true"]')].map(b => b.dataset.day);
  const r = await call('/rota/fair', { method: 'POST', body: { guardian_pin: pin, start: $('#r-from').value, end: $('#r-to').value, days, profiles, strict: $('#r-strict').checked } });
  showMsg($('#r-msg'), r.ok ? t('m.rota.each', { m: r.data.minutes_each }) : errText(r), r.ok ? 'ok' : 'err');
  await load();
});
$('#r-clear').addEventListener('click', async () => {
  const r = await call('/rota', { method: 'PUT', body: { guardian_pin: pin, rota: { strict: false, slots: [] } } });
  showMsg($('#r-msg'), r.ok ? '' : errText(r), 'err');
  await load();
});

onLang(render);
$('#gpin').focus();
