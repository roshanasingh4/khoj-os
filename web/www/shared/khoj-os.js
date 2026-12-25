// Khoj OS shared runtime: language, system bar, dialogs, toasts, lock screen, time warnings and the browser-tell
// suppression. Every screen loads it:  <script type="module" src="/shared/khoj-os.js"></script>
// It also sets window.KhojOS for plain scripts. API: see README.md.

const ICONS = '/shared/icons.svg';
const LANG_KEY = 'khoj.lang';

const STRINGS = {
  en: {
    'bar.home': 'Home', 'bar.lang': 'हिन्दी', 'bar.lang.label': 'Switch to Hindi',
    'bar.wifi': 'Wi-Fi', 'bar.volume': 'Volume', 'bar.battery': 'Battery', 'bar.power': 'Power',
    'net.connected': 'Connected to {ssid}', 'net.cable': 'Connected by cable', 'net.limited': 'Connected, no internet',
    'net.connecting': 'Connecting…', 'net.off': 'Not connected', 'net.unknown': 'Network status not available',
    'net.offline_ok': 'Books work without internet.', 'net.none': 'No Wi-Fi networks found.', 'net.noadapter': 'This computer has no Wi-Fi.',
    'net.loading': 'Looking for networks…', 'net.join': 'Join {ssid}', 'net.password': 'Wi-Fi password',
    'net.show': 'Show password', 'net.connect': 'Connect', 'net.joining': 'Connecting to {ssid}…',
    'net.joined': 'Connected to {ssid}', 'net.failed': 'Couldn\'t connect to {ssid}. Check the password and try again.',
    'net.secure': 'Needs a password', 'net.open': 'Open network',
    'vol.mute': 'Mute', 'vol.unmute': 'Turn sound on', 'vol.none': 'Volume control not available',
    'bat.charging': '{n}%, charging', 'bat.left': '{n}%, about {h} left', 'bat.pct': '{n}%',
    'power.title': 'Power', 'power.off': 'Shut down', 'power.restart': 'Restart', 'help': 'Help', 'on': 'On', 'off': 'Off', 'sr': 'Screen reader', 'sr.on': 'Screen reader on', 'sr.off': 'Screen reader off', 'sr.none': 'The screen reader is not available on this computer.',
    'power.off.q': 'Shut down the computer?', 'power.restart.q': 'Restart the computer?',
    'power.body': 'Anything open will close.', 'power.failed': 'Couldn\'t do that. Hold the computer\'s power button instead.',
    'cancel': 'Cancel', 'ok': 'OK', 'close': 'Close', 'dismiss': 'Dismiss',
    'time.warn': '{n} minutes of computer time left', 'time.warn1': '1 minute of computer time left',
    'time.warn.body': 'Save what you\'re doing.',
    'time.ask': 'Ask for 30 more minutes', 'time.asked': 'Asked your guardian for 30 more minutes.',
    'time.askFailed': 'Couldn\'t ask right now. Try again in a minute.',
    'lock.title': 'Computer time is over', 'lock.body': 'You can use the computer again at {time}.',
    'lock.body2': 'Ask a parent or teacher for more time.',
    'ctx.cut': 'Cut', 'ctx.copy': 'Copy', 'ctx.all': 'Select all',
    'hours': '{h} h {m} min', 'minutes': '{m} min',
  },
  hi: {
    'bar.home': 'होम', 'bar.lang': 'English', 'bar.lang.label': 'अंग्रेज़ी में बदलें',
    'bar.wifi': 'वाई-फ़ाई', 'bar.volume': 'आवाज़', 'bar.battery': 'बैटरी', 'bar.power': 'पावर',
    'net.connected': '{ssid} से जुड़ा है', 'net.cable': 'तार से जुड़ा है', 'net.limited': 'जुड़ा है, पर इंटरनेट नहीं',
    'net.connecting': 'जुड़ रहा है…', 'net.off': 'जुड़ा नहीं है', 'net.unknown': 'नेटवर्क की जानकारी नहीं मिली',
    'net.offline_ok': 'किताबें बिना इंटरनेट के चलती हैं।', 'net.none': 'कोई वाई-फ़ाई नेटवर्क नहीं मिला।', 'net.noadapter': 'इस कंप्यूटर में वाई-फ़ाई नहीं है।',
    'net.loading': 'नेटवर्क ढूँढ रहे हैं…', 'net.join': '{ssid} से जुड़ें', 'net.password': 'वाई-फ़ाई पासवर्ड',
    'net.show': 'पासवर्ड दिखाएँ', 'net.connect': 'जोड़ें', 'net.joining': '{ssid} से जुड़ रहा है…',
    'net.joined': '{ssid} से जुड़ गया', 'net.failed': '{ssid} से नहीं जुड़ पाया। पासवर्ड जाँचकर फिर कोशिश करें।',
    'net.secure': 'पासवर्ड चाहिए', 'net.open': 'खुला नेटवर्क',
    'vol.mute': 'आवाज़ बंद करें', 'vol.unmute': 'आवाज़ चालू करें', 'vol.none': 'आवाज़ बदलने की सुविधा नहीं है',
    'bat.charging': '{n}%, चार्ज हो रही है', 'bat.left': '{n}%, लगभग {h} बाकी', 'bat.pct': '{n}%',
    'power.title': 'पावर', 'power.off': 'बंद करें', 'power.restart': 'फिर से चालू करें', 'help': 'मदद', 'on': 'चालू', 'off': 'बंद', 'sr': 'स्क्रीन रीडर', 'sr.on': 'स्क्रीन रीडर चालू', 'sr.off': 'स्क्रीन रीडर बंद', 'sr.none': 'इस कंप्यूटर पर स्क्रीन रीडर नहीं है।',
    'power.off.q': 'कंप्यूटर बंद करें?', 'power.restart.q': 'कंप्यूटर फिर से चालू करें?',
    'power.body': 'जो कुछ खुला है, वह बंद हो जाएगा।', 'power.failed': 'यह नहीं हो पाया। कंप्यूटर का पावर बटन दबाकर रखें।',
    'cancel': 'रहने दें', 'ok': 'ठीक है', 'close': 'बंद करें', 'dismiss': 'हटाएँ',
    'time.warn': 'कंप्यूटर का {n} मिनट समय बचा है', 'time.warn1': 'कंप्यूटर का 1 मिनट समय बचा है',
    'time.warn.body': 'अपना काम सहेज लें।',
    'time.ask': '30 मिनट और माँगें', 'time.asked': 'अभिभावक से 30 मिनट और माँगे।',
    'time.askFailed': 'अभी माँगा नहीं जा सका। एक मिनट बाद फिर कोशिश करें।',
    'lock.title': 'कंप्यूटर का समय खत्म', 'lock.body': 'आप {time} बजे फिर से कंप्यूटर चला सकते हैं।',
    'lock.body2': 'ज़्यादा समय के लिए माता-पिता या शिक्षक से पूछें।',
    'ctx.cut': 'काटें', 'ctx.copy': 'कॉपी करें', 'ctx.all': 'सब चुनें',
    'hours': '{h} घंटे {m} मिनट', 'minutes': '{m} मिनट',
  },
};

const langListeners = new Set();
let lang = localStorage.getItem(LANG_KEY);
if (lang !== 'en' && lang !== 'hi') lang = null;

/** Add a screen's own strings: addStrings({ en: {...}, hi: {...} }). */
export function addStrings(dict) {
  for (const l of Object.keys(dict)) Object.assign(STRINGS[l] ||= {}, dict[l]);
  applyI18n();
}

/** Translate a key, filling {placeholders}. */
export function t(key, vars = {}) {
  const s = STRINGS[getLang()]?.[key] ?? STRINGS.en[key] ?? key;
  return s.replace(/\{(\w+)\}/g, (_, k) => vars[k] ?? '');
}

export function getLang() { return lang || 'en'; }

/** Change the language for every screen; it is remembered on this computer. */
export function setLang(l, remember = true) {
  if (l !== 'en' && l !== 'hi') return;
  lang = l;
  if (remember) localStorage.setItem(LANG_KEY, l);
  document.documentElement.lang = l;
  applyI18n();
  langListeners.forEach(fn => fn(l));
}
export function onLang(fn) { langListeners.add(fn); return () => langListeners.delete(fn); }

const known = key => key in (STRINGS[getLang()] || {}) || key in STRINGS.en;

/** Fill [data-i18n] (text) and [data-i18n-attr="attr:key,attr:key"] elements. Keys this file does not know are left
 *  alone, so screens with their own strings (the setup screens) are not overwritten with raw keys. */
export function applyI18n(root = document) {
  root.querySelectorAll('[data-i18n]').forEach(el => { if (known(el.dataset.i18n)) el.textContent = t(el.dataset.i18n); });
  root.querySelectorAll('[data-i18n-attr]').forEach(el => {
    for (const pair of el.dataset.i18nAttr.split(',')) {
      const [attr, key] = pair.split(':').map(s => s.trim());
      if (attr && key && known(key)) el.setAttribute(attr, t(key));
    }
  });
}

export function icon(name, cls = '') {
  return `<svg class="k-icon ${cls}" aria-hidden="true" focusable="false"><use href="${ICONS}#${name}"></use></svg>`;
}

export function esc(s) {
  return String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
}

/** fetch() for the local APIs: JSON in, JSON out. Throws {status, code} on errors. */
export async function api(path, { method = 'GET', body, timeout = 8000 } = {}) {
  const ctl = new AbortController();
  const timer = setTimeout(() => ctl.abort(), timeout);
  try {
    const res = await fetch(path, {
      method, signal: ctl.signal, cache: 'no-store',
      headers: body !== undefined ? { 'Content-Type': 'application/json' } : {},
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw Object.assign(new Error(data.error || res.statusText), { status: res.status, code: data.error });
    return data;
  } finally { clearTimeout(timer); }
}

const reduceMotion = matchMedia('(prefers-reduced-motion: reduce)');
export const motionOK = () => !reduceMotion.matches;

/* ---------- Navigation ---------- */
let router = null;
/** The shell registers its router so the bar's Home button switches views without a page load. */
export function setRouter(fn) { router = fn; }
export function go(path) {
  if (router && router(path)) return;
  location.assign(path);
}

/* ---------- Screen reader (a11y/: Orca, switched through khoj-web's /api/a11y/ proxy) ---------- */
let screenReader = null;   // last status: { enabled, running, available, ... }
async function readScreenReader() {
  try { screenReader = await api('/api/a11y/v1/screen-reader', { timeout: 4000 }); } catch { screenReader = { enabled: false, available: false }; }
  return screenReader;
}
/** Turn the screen reader on or off (Orca says so itself). */
export async function setScreenReader(enabled) {
  try {
    screenReader = await api('/api/a11y/v1/screen-reader', { method: 'POST', body: { enabled: !!enabled }, timeout: 15000 });
    toast({ title: t(screenReader.enabled ? 'sr.on' : 'sr.off'), iconName: 'eye', timeout: 3000 });
  } catch {
    toast({ kind: 'warn', title: t('sr.none'), iconName: 'eye' });
  }
  return screenReader;
}

/** Help (safety helplines and "Something made me uncomfortable"), reachable from every screen: Alt+Shift+H. */
export function openHelp() { location.assign('/safety/help/'); }

/* ---------- Dialogs ---------- */
/**
 * Show a modal dialog. Resolves with the id of the action chosen (or null for Esc/cancel) and the field values.
 * dialog({ title, body, icon, danger, fields: [{ id, label, type, hint }], actions: [{ id, label, kind }] })
 */
export function dialog({ title, body = '', iconName = 'info', danger = false, fields = [], actions = [] }) {
  return new Promise(resolve => {
    const d = document.createElement('dialog');
    d.className = 'k-dialog' + (danger ? ' k-dialog--danger' : '');
    const id = 'k-dlg-' + Math.random().toString(36).slice(2);
    d.setAttribute('aria-labelledby', id + '-t');
    if (body) d.setAttribute('aria-describedby', id + '-b');
    d.innerHTML = `${icon(iconName, 'k-dialog-icon')}
      <h2 class="k-dialog-title" id="${id}-t">${esc(title)}</h2>
      ${body ? `<p class="k-dialog-body" id="${id}-b">${esc(body)}</p>` : ''}
      ${fields.length ? `<div class="k-dialog-fields">${fields.map(f => `
        <label class="k-field"><span class="k-field-label">${esc(f.label)}</span>
          <input class="k-input" name="${esc(f.id)}" type="${esc(f.type || 'text')}" autocomplete="off" spellcheck="false" ${f.minlength ? `minlength="${f.minlength}"` : ''}>
          ${f.hint ? `<span class="k-field-hint">${esc(f.hint)}</span>` : ''}</label>
        ${f.type === 'password' ? `<label class="k-check"><input type="checkbox" data-show="${esc(f.id)}"> ${esc(t('net.show'))}</label>` : ''}`).join('')}</div>` : ''}
      <form method="dialog" class="k-dialog-actions">${actions.map(a =>
        `<button class="k-btn ${a.kind ? 'k-btn--' + a.kind : ''}" value="${esc(a.id)}">${esc(a.label)}</button>`).join('')}</form>`;
    d.querySelectorAll('[data-show]').forEach(cb => cb.addEventListener('change', () => {
      d.querySelector(`input[name="${cb.dataset.show}"]`).type = cb.checked ? 'text' : 'password';
    }));
    // Enter in a field picks the main action.
    d.querySelectorAll('.k-input').forEach(inp => inp.addEventListener('keydown', e => {
      if (e.key === 'Enter') { e.preventDefault(); const main = actions.find(a => a.kind === 'primary' || a.kind === 'danger'); if (main) d.close(main.id); }
    }));
    d.addEventListener('close', () => {
      const values = {};
      d.querySelectorAll('.k-input').forEach(i => { values[i.name] = i.value; });
      const v = d.returnValue && d.returnValue !== 'cancel' ? d.returnValue : null;
      d.remove();
      resolve({ action: v, values });
    });
    document.body.append(d);
    d.showModal();
    (d.querySelector('.k-input') || d.querySelector('.k-btn:not(.k-btn--danger)') || d.querySelector('.k-btn'))?.focus();
  });
}

/** Yes/no question. Resolves true if confirmed. */
export async function confirm({ title, body = '', ok = t('ok'), cancel = t('cancel'), danger = false, iconName }) {
  const r = await dialog({ title, body, danger, iconName: iconName || (danger ? 'alert' : 'info'),
    actions: [{ id: 'cancel', label: cancel }, { id: 'ok', label: ok, kind: danger ? 'danger' : 'primary' }] });
  return r.action === 'ok';
}

/* ---------- Toasts ---------- */
let toastBox;
/** Show a notification. kind: info | warn | error. timeout in ms (0 = stays until dismissed).
 *  action: { label, run } adds one button; run() is called and the toast closes. */
export function toast({ title, body = '', kind = 'info', timeout = 6000, iconName, action } = {}) {
  if (!toastBox) {
    toastBox = document.createElement('div');
    toastBox.className = 'k-toasts';
    toastBox.setAttribute('role', 'status');
    toastBox.setAttribute('aria-live', 'polite');
    document.body.append(toastBox);
  }
  const el = document.createElement('div');
  el.className = `k-toast k-toast--${kind}`;
  el.innerHTML = `${icon(iconName || { info: 'info', warn: 'clock', error: 'alert' }[kind] || 'info')}
    <div><p class="k-toast-title">${esc(title)}</p>${body ? `<p class="k-toast-body">${esc(body)}</p>` : ''}${action ? `<button class="k-btn k-toast-action" data-k-action>${esc(action.label)}</button>` : ''}</div>
    <button class="k-btn k-btn--quiet k-btn--icon" data-k-dismiss aria-label="${esc(t('dismiss'))}">${icon('close')}</button>`;
  const remove = () => {
    if (!el.isConnected) return;
    if (!motionOK()) { el.remove(); return; }
    el.classList.add('is-leaving'); setTimeout(() => el.remove(), 220);
  };
  el.querySelector('[data-k-dismiss]').addEventListener('click', remove);
  if (action) el.querySelector('[data-k-action]').addEventListener('click', () => { remove(); action.run(); });
  toastBox.append(el);
  if (timeout) setTimeout(remove, timeout);
  return remove;
}

/* ---------- Lock screen ---------- */
let lockEl;
/** Cover the screen (e.g. computer time is over). lock({ title, body }) ; unlock(). */
export function lock({ title = t('lock.title'), body = '', iconName = 'lock' } = {}) {
  if (!lockEl) {
    lockEl = document.createElement('div');
    lockEl.className = 'k-lock';
    lockEl.setAttribute('role', 'alertdialog');
    lockEl.setAttribute('aria-modal', 'true');
    document.body.append(lockEl);
  }
  lockEl.innerHTML = `<div class="k-lock-inner">${icon(iconName, 'k-lock-icon')}
    <p class="k-lock-clock" data-k-clock></p>
    <h1 class="k-lock-title" tabindex="-1">${esc(title)}</h1>${body ? `<p class="k-lock-body">${esc(body)}</p>` : ''}</div>`;
  tickClocks();
  lockEl.querySelector('h1').focus();
}
export function unlock() { lockEl?.remove(); lockEl = null; }

/* ---------- Clock helpers ---------- */
const locale = () => (getLang() === 'hi' ? 'hi-IN' : 'en-IN');
export function formatTime(d) { return d.toLocaleTimeString(locale(), { hour: 'numeric', minute: '2-digit' }); }
export function formatDate(d, opts = { weekday: 'short', day: 'numeric', month: 'short' }) { return d.toLocaleDateString(locale(), opts); }
export function formatDuration(min) {
  const h = Math.floor(min / 60), m = Math.round(min % 60);
  return h ? t('hours', { h, m }) : t('minutes', { m });
}
function tickClocks() {
  const now = new Date();
  document.querySelectorAll('[data-k-clock]').forEach(el => { el.textContent = formatTime(now); });
  document.querySelectorAll('[data-k-date]').forEach(el => { el.textContent = formatDate(now); });
}

/* ---------- policyd state: time warnings and the lock ---------- */
const stateListeners = new Set();
let lastState = null;
const warned = new Set();
/** Subscribe to khoj-policyd's /v1/state (polled every 30 s). The callback gets null when policyd is unreachable. */
export function onState(fn) { stateListeners.add(fn); if (lastState !== undefined) fn(lastState); return () => stateListeners.delete(fn); }
export function getState() { return lastState; }

/** Minutes of computer time left now, from time_left_minutes or the next change of allowed hours (null = no limit). */
export function minutesLeft(st) {
  if (!st || !st.now_allowed) return null;
  const c = [];
  if (Number.isFinite(st.time_left_minutes)) c.push(st.time_left_minutes);
  if (st.next_change) {
    const m = (new Date(st.next_change) - Date.now()) / 60000;
    if (m >= 0 && m < 24 * 60) c.push(m);
  }
  return c.length ? Math.max(0, Math.min(...c)) : null;
}

let earlyTries = 0;
async function pollState() {
  try { lastState = await api('/api/policyd/v1/state', { timeout: 4000 }); } catch { lastState = null; }
  // At first boot the page can open before khoj-policyd listens: ask again every 2 s for the first minute.
  if (!lastState && earlyTries++ < 30) setTimeout(pollState, 2000);
  // Pages marked data-khoj-setup-redirect (the home) go to onboarding while it isn't finished.
  if (lastState?.onboarded === false && document.documentElement.hasAttribute('data-khoj-setup-redirect') &&
      !location.pathname.startsWith('/setup/')) { location.replace('/setup/'); return; }
  if (!lang && lastState?.language) setLang(lastState.language, false);
  stateListeners.forEach(fn => fn(lastState));
  const st = lastState;
  const optOut = document.documentElement.hasAttribute('data-khoj-no-lock');
  if (st && st.onboarded && st.now_allowed === false && !optOut) {
    const when = st.next_change ? formatTime(new Date(st.next_change)) : '';
    lock({ body: when ? t('lock.body', { time: when }) : t('lock.body2') });
  } else if (lockEl && st && st.now_allowed) unlock();
  const left = minutesLeft(st);
  if (left != null) {
    for (const n of [10, 5, 1]) {
      if (left <= n && left > n - 1.5 && !warned.has(n)) {
        warned.add(n);
        const title = n === 1 ? t('time.warn1') : t('time.warn', { n });
        if (n === 5) warnWithAsk(title);
        else toast({ kind: 'warn', title, body: t('time.warn.body'), timeout: 15000 });
      }
    }
    if (left > 11) warned.clear();
  }
}

/* "Ask for more time" on the 5-minute warning: a request to a guardian
   through the Requests service on this computer (requests/, via khoj-web at
   /api/requests/v1/*; docs/contracts.md, "Guardian notifications"). The
   button only shows when that service is there and says the child may ask. */
const ASK = '/api/requests/v1/requests';
async function warnWithAsk(title) {
  let canAsk = false;
  try {
    const r = await fetch(ASK + '?kind=more_time', { cache: 'no-store' });
    if (r.ok) {
      const j = await r.json();
      canAsk = !!j.can_ask && !(j.requests || []).some(q => q.kind === 'more_time' && q.state === 'pending');
    }
  } catch { /* no Requests service: the plain warning */ }
  const action = canAsk ? { label: t('time.ask'), run: askMoreTime } : undefined;
  toast({ kind: 'warn', title, body: t('time.warn.body'), timeout: canAsk ? 30000 : 15000, action });
}
async function askMoreTime() {
  let ok = false;
  try {
    const r = await fetch(ASK, { method: 'POST', cache: 'no-store', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ kind: 'more_time', minutes: 30 }) });
    ok = r.ok;
  } catch { ok = false; }
  toast({ kind: ok ? 'info' : 'error', title: ok ? t('time.asked') : t('time.askFailed'), timeout: 8000 });
}

/* ---------- System bar ---------- */
let sys = null, openPop = null;

function closePop(focusBack = true) {
  if (!openPop) return;
  const { el, btn } = openPop;
  el.remove(); btn.setAttribute('aria-expanded', 'false');
  openPop = null;
  if (focusBack) btn.focus();
}

function showPop(btn, render) {
  if (openPop?.btn === btn) { closePop(); return; }
  closePop(false);
  const el = document.createElement('div');
  el.className = 'k-pop';
  el.setAttribute('role', 'dialog');
  el.setAttribute('aria-label', btn.getAttribute('aria-label') || '');
  document.body.append(el);
  openPop = { el, btn, render };
  btn.setAttribute('aria-expanded', 'true');
  render(el);
  const r = btn.getBoundingClientRect();
  el.style.top = `${r.bottom + 6}px`;
  el.style.right = `${Math.max(8, innerWidth - r.right)}px`;
  el.querySelector('button, input, [tabindex]')?.focus();
}

function wifiIcon(n) {
  if (!n || n.state === 'unavailable') return 'wifi-off';
  if (n.kind === 'ethernet') return 'ethernet';
  if (n.state === 'disconnected' || n.state === 'connecting') return 'wifi-off';
  const s = n.strength ?? 100;
  return s > 66 ? 'wifi-3' : s > 33 ? 'wifi-2' : 'wifi-1';
}
function netText(n) {
  if (!n || n.state === 'unavailable') return t('net.unknown');
  if (n.state === 'connecting') return t('net.connecting');
  if (n.state === 'disconnected') return t('net.off');
  if (n.kind === 'ethernet') return t('net.cable');
  if (n.state === 'limited') return t('net.limited');
  return t('net.connected', { ssid: n.ssid || '' });
}
function batteryText(b) {
  if (b.charging) return t('bat.charging', { n: b.percent });
  if (b.minutes_left) return t('bat.left', { n: b.percent, h: formatDuration(b.minutes_left) });
  return t('bat.pct', { n: b.percent });
}

// repaint: also redraw the open panel (a language change, mute). Status polls don't, so the Wi-Fi panel isn't
// rescanned every 15 s and keyboard focus stays where it is.
function renderBar(bar, repaint = false) {
  const n = sys?.network, b = sys?.battery, v = sys?.volume;
  bar.querySelector('[data-k="wifi"]').innerHTML = icon(wifiIcon(n));
  bar.querySelector('[data-k="wifi"]').setAttribute('aria-label', `${t('bar.wifi')}: ${netText(n)}`);
  const vb = bar.querySelector('[data-k="volume"]');
  vb.hidden = !v;
  if (v) {
    vb.innerHTML = icon(v.muted || v.percent === 0 ? 'volume-mute' : v.percent < 50 ? 'volume-low' : 'volume');
    vb.setAttribute('aria-label', `${t('bar.volume')}: ${v.muted ? t('vol.mute') : v.percent + '%'}`);
  }
  const bb = bar.querySelector('[data-k="battery"]');
  bb.hidden = !b;
  if (b) {
    const w = Math.max(1, Math.round(12 * b.percent / 100));
    bb.innerHTML = `<span class="k-battery ${b.percent <= 15 && !b.plugged ? 'is-low' : ''}">${icon('battery')}
      <span class="k-battery-level" style="width:${w}px"></span>${b.charging ? icon('bolt', 'k-battery-bolt') : ''}</span><span>${b.percent}%</span>`;
    bb.setAttribute('aria-label', `${t('bar.battery')}: ${batteryText(b)}`);
  }
  bar.querySelector('[data-k="lang"]').textContent = t('bar.lang');
  bar.querySelector('[data-k="lang"]').setAttribute('aria-label', t('bar.lang.label'));
  bar.querySelector('[data-k="home"] span').textContent = t('bar.home');
  bar.querySelector('[data-k="power"]').setAttribute('aria-label', t('bar.power'));
  if (openPop && repaint) openPop.render(openPop.el);
}

async function pollSystem(bar) {
  try { sys = await api('/api/system/status', { timeout: 5000 }); } catch { sys = null; }
  renderBar(bar);
}

function wifiPanel(el) {
  const n = sys?.network;
  el.innerHTML = `<p class="k-pop-title">${esc(t('bar.wifi'))}</p><p class="k-pop-note">${esc(netText(n))}. ${esc(t('net.offline_ok'))}</p>
    <ul class="k-menu" data-list><li class="k-pop-note">${esc(t('net.loading'))}</li></ul>`;
  api('/api/system/wifi', { timeout: 10000 }).then(w => {
    const list = el.querySelector('[data-list]');
    if (!list) return;
    if (!w.available) { list.innerHTML = `<li class="k-pop-note">${esc(t('net.noadapter'))}</li>`; return; }
    if (!w.networks.length) { list.innerHTML = `<li class="k-pop-note">${esc(t('net.none'))}</li>`; return; }
    list.innerHTML = w.networks.slice(0, 12).map(x => `<li><button class="k-menu-item" data-ssid="${esc(x.ssid)}" data-secure="${x.secure ? 1 : ''}" ${x.active ? 'aria-current="true"' : ''}>
      ${icon(x.strength > 66 ? 'wifi-3' : x.strength > 33 ? 'wifi-2' : 'wifi-1')}<span>${esc(x.ssid)}</span>
      <span class="k-menu-end">${x.active ? icon('check') : x.secure ? `<span class="k-visually-hidden">${esc(t('net.secure'))}</span>${icon('lock')}` : ''}</span></button></li>`).join('');
    list.querySelectorAll('[data-ssid]').forEach(btn => btn.addEventListener('click', () => joinWifi(btn.dataset.ssid, !!btn.dataset.secure)));
  }).catch(() => {
    const list = el.querySelector('[data-list]');
    if (list) list.innerHTML = `<li class="k-pop-note">${esc(t('net.unknown'))}</li>`;
  });
}

async function joinWifi(ssid, secure) {
  closePop(false);
  let password = '';
  if (secure) {
    const r = await dialog({ title: t('net.join', { ssid }), iconName: 'wifi-3',
      fields: [{ id: 'pw', label: t('net.password'), type: 'password', minlength: 8 }],
      actions: [{ id: 'cancel', label: t('cancel') }, { id: 'ok', label: t('net.connect'), kind: 'primary' }] });
    if (r.action !== 'ok') return;
    password = r.values.pw || '';
  }
  toast({ title: t('net.joining', { ssid }), iconName: 'wifi-2' });
  try {
    await api('/api/system/wifi/connect', { method: 'POST', body: { ssid, password }, timeout: 30000 });
    for (let i = 0; i < 15; i++) {
      await new Promise(r => setTimeout(r, 2000));
      const st = await api('/api/system/status').catch(() => null);
      if (st?.network?.state === 'connected' || st?.network?.state === 'limited') {
        if (st.network.ssid === ssid) { toast({ title: t('net.joined', { ssid }), iconName: 'wifi-3' }); return; }
      }
    }
    throw new Error('timeout');
  } catch {
    toast({ kind: 'error', title: t('net.failed', { ssid }), timeout: 10000 });
  }
}

function volumePanel(el) {
  const v = sys?.volume;
  if (!v) { el.innerHTML = `<p class="k-pop-note">${esc(t('vol.none'))}</p>`; return; }
  if (el.querySelector('input')) return; // keep the slider while it is being dragged
  el.innerHTML = `<p class="k-pop-title">${esc(t('bar.volume'))}</p>
    <div style="display:flex;align-items:center;gap:var(--k-s2)">
      <button class="k-btn k-btn--quiet k-btn--icon" data-mute aria-label="${esc(v.muted ? t('vol.unmute') : t('vol.mute'))}">${icon(v.muted ? 'volume-mute' : 'volume')}</button>
      <input class="k-range" type="range" min="0" max="100" step="5" value="${v.percent}" aria-label="${esc(t('bar.volume'))}" style="--k-fill:${v.percent}%">
    </div>`;
  const range = el.querySelector('input');
  let timer;
  range.addEventListener('input', () => {
    range.style.setProperty('--k-fill', range.value + '%');
    clearTimeout(timer);
    timer = setTimeout(async () => {
      try { sys.volume = await api('/api/system/volume', { method: 'POST', body: { percent: +range.value, muted: false } }); } catch {}
      renderBar(document.querySelector('.k-bar'));
    }, 120);
  });
  el.querySelector('[data-mute]').addEventListener('click', async () => {
    try { sys.volume = await api('/api/system/volume', { method: 'POST', body: { muted: !sys.volume.muted } }); } catch {}
    el.innerHTML = ''; renderBar(document.querySelector('.k-bar'), true);
  });
}

function batteryPanel(el) {
  const b = sys?.battery;
  el.innerHTML = b ? `<p class="k-pop-title">${esc(t('bar.battery'))}</p><p class="k-pop-note">${esc(batteryText(b))}</p>` : '';
}

function powerPanel(el) {
  const p = sys?.power || {};
  el.innerHTML = `<p class="k-pop-title">${esc(t('power.title'))}</p><ul class="k-menu">
    <li><button class="k-menu-item" data-act="reboot" ${p.can_reboot === false ? 'disabled' : ''}>${icon('restart')}<span>${esc(t('power.restart'))}</span></button></li>
    <li><button class="k-menu-item" data-act="poweroff" ${p.can_poweroff === false ? 'disabled' : ''}>${icon('power')}<span>${esc(t('power.off'))}</span></button></li>
    <li><button class="k-menu-item" role="menuitemcheckbox" aria-checked="${screenReader?.enabled ? 'true' : 'false'}" data-sr ${screenReader && screenReader.available === false ? 'disabled' : ''}>${icon('eye')}<span>${esc(t('sr'))}</span><span class="k-kbd">${esc(screenReader?.enabled ? t('on') : t('off'))}</span></button></li>
    <li><button class="k-menu-item" data-help>${icon('info')}<span>${esc(t('help'))}</span><kbd class="k-kbd">Alt+Shift+H</kbd></button></li></ul>`;
  el.querySelector('[data-help]').addEventListener('click', () => { closePop(); openHelp(); });
  el.querySelector('[data-sr]').addEventListener('click', async () => { await setScreenReader(!screenReader?.enabled); powerPanel(el); });
  if (!screenReader) readScreenReader().then(() => { if (el.isConnected) powerPanel(el); });
  el.querySelectorAll('[data-act]').forEach(btn => btn.addEventListener('click', async () => {
    const act = btn.dataset.act;
    closePop(false);
    const ok = await confirm({ title: t(act === 'poweroff' ? 'power.off.q' : 'power.restart.q'), body: t('power.body'),
      ok: t(act === 'poweroff' ? 'power.off' : 'power.restart'), danger: true, iconName: act === 'poweroff' ? 'power' : 'restart' });
    if (!ok) return;
    try { await api('/api/system/power', { method: 'POST', body: { action: act } }); }
    catch { toast({ kind: 'error', title: t('power.failed'), timeout: 10000 }); }
  }));
}

function mountBar() {
  if (document.querySelector('.k-bar')) return;
  const bar = document.createElement('header');
  bar.className = 'k-bar';
  bar.innerHTML = `<div class="k-bar-start">
      <button class="k-bar-btn k-bar-home" data-k="home">${icon('khoj')}<span></span></button>
    </div>
    <div class="k-bar-end">
      <button class="k-bar-btn k-bar-lang" data-k="lang"></button>
      <button class="k-bar-btn" data-k="wifi" aria-haspopup="dialog" aria-expanded="false"></button>
      <button class="k-bar-btn" data-k="volume" aria-haspopup="dialog" aria-expanded="false" hidden></button>
      <button class="k-bar-btn" data-k="battery" aria-haspopup="dialog" aria-expanded="false" hidden></button>
      <span class="k-bar-clock"><span class="k-bar-date" data-k-date></span> <span data-k-clock></span></span>
      <button class="k-bar-btn" data-k="power" aria-haspopup="dialog" aria-expanded="false">${icon('power')}</button>
    </div>`;
  document.body.prepend(bar);
  bar.querySelector('[data-k="home"]').addEventListener('click', () => go('/'));
  bar.querySelector('[data-k="lang"]').addEventListener('click', () => setLang(getLang() === 'en' ? 'hi' : 'en'));
  const pops = { wifi: wifiPanel, volume: volumePanel, battery: batteryPanel, power: powerPanel };
  for (const [k, fn] of Object.entries(pops)) bar.querySelector(`[data-k="${k}"]`).addEventListener('click', e => showPop(e.currentTarget, fn));
  onLang(() => { renderBar(bar, true); tickClocks(); });
  renderBar(bar);
  pollSystem(bar);
  setInterval(() => pollSystem(bar), 15000);
}

/* ---------- No browser tells ---------- */
function suppressBrowser() {
  // Shortcuts that would show browser features (print, save, view source, address bar, dev tools, zoom, find).
  addEventListener('keydown', e => {
    const k = e.key.toLowerCase(), mod = e.ctrlKey || e.metaKey;
    if (e.key === 'F12' || e.key === 'F5' || e.key === 'F7' || e.key === 'F3' ||
        (mod && ['p', 's', 'u', 'l', 'o', 'j', 'h', 'd', 'e', 'k', 'g', 'f', 'r', '=', '+', '-', '0'].includes(k)) ||
        (mod && e.shiftKey && ['i', 'j', 'c', 'delete', 'b', 'o'].includes(k)) ||
        (e.altKey && (k === 'd' || k === 'home'))) {
      if (mod && !e.shiftKey && ['f'].includes(k) && e.target.closest?.('[data-allow-find]')) return;
      e.preventDefault();
    }
    if (e.key === 'Escape' && openPop) { e.preventDefault(); closePop(); }
    if (e.altKey && e.shiftKey && !mod && e.code === 'KeyH') { e.preventDefault(); openHelp(); }
    // Screen reader keys (the kiosk has no compositor bindings): Ctrl+Alt+N turns it on, Super+Alt+S toggles it.
    if (e.ctrlKey && e.altKey && !e.shiftKey && e.code === 'KeyN') { e.preventDefault(); setScreenReader(true); }
    if (e.metaKey && e.altKey && !e.ctrlKey && e.code === 'KeyS') {
      e.preventDefault();
      (screenReader ? Promise.resolve(screenReader) : readScreenReader()).then(st => setScreenReader(!st?.enabled));
    }
  }, true);
  addEventListener('wheel', e => { if (e.ctrlKey) e.preventDefault(); }, { passive: false });
  ['gesturestart', 'gesturechange'].forEach(ev => addEventListener(ev, e => e.preventDefault()));
  addEventListener('dragstart', e => { if (!e.target.closest?.('[draggable="true"]')) e.preventDefault(); });
  addEventListener('pointerdown', e => {
    if (openPop && !openPop.el.contains(e.target) && !openPop.btn.contains(e.target)) closePop(false);
    const cm = document.querySelector('.k-context');
    if (cm && !cm.contains(e.target)) cm.remove();
  }, true);
  // Our own context menu, only in text fields; nothing elsewhere.
  addEventListener('contextmenu', e => {
    e.preventDefault();
    document.querySelector('.k-context')?.remove();
    const field = e.target.closest?.('input, textarea');
    if (!field || field.type === 'password') return;
    const m = document.createElement('div');
    m.className = 'k-context';
    m.setAttribute('role', 'menu');
    m.innerHTML = [['cut', 'ctx.cut'], ['copy', 'ctx.copy'], ['selectAll', 'ctx.all']]
      .map(([c, k]) => `<button class="k-menu-item" role="menuitem" data-cmd="${c}">${esc(t(k))}</button>`).join('');
    m.style.left = Math.min(e.clientX, innerWidth - 200) + 'px';
    m.style.top = Math.min(e.clientY, innerHeight - 150) + 'px';
    m.addEventListener('mousedown', ev => ev.preventDefault());
    m.addEventListener('click', ev => {
      const c = ev.target.closest('[data-cmd]')?.dataset.cmd;
      if (c === 'selectAll') field.select(); else if (c) document.execCommand(c);
      m.remove(); field.focus();
    });
    document.body.append(m);
  });
  // Links never open new windows; the OS has no tabs.
  addEventListener('click', e => { const a = e.target.closest?.('a[target]'); if (a) a.removeAttribute('target'); }, true);
}

/* ---------- Theme and effects ---------- */
// Theme: localStorage['khoj.theme'] is 'light' or 'dark'; unset follows prefers-color-scheme (CSS does that).
// Effects: solid surfaces (no live blur, short fades) on machines with 4 GB or less, or when
// localStorage['khoj.effects'] is 'solid'. 'full' forces blur on.
const THEME_KEY = 'khoj.theme';
const FX_KEY = 'khoj.effects';

// Desktop session: app windows of the desktop shell open pages with ?khoj-session=desktop (and may add
// &khoj-theme=light|dark). The window keeps that for later navigation (sessionStorage is per window). In that mode the
// page has no system bar (the taskbar is the shell's) and follows the OS theme, not the kiosk's stored one.
const SESSION_KEY = 'khoj.session', SESSION_THEME_KEY = 'khoj.session.theme';
(() => {
  const q = new URLSearchParams(location.search);
  try {
    if (q.get('khoj-session') === 'desktop') sessionStorage.setItem(SESSION_KEY, 'desktop');
    if (q.get('khoj-session') === 'kiosk') sessionStorage.removeItem(SESSION_KEY);
    const th = q.get('khoj-theme');
    if (th === 'light' || th === 'dark') sessionStorage.setItem(SESSION_THEME_KEY, th);
  } catch {}
})();
/** 'desktop' inside a desktop-shell app window, else 'kiosk'. */
export function session() {
  try { return sessionStorage.getItem(SESSION_KEY) === 'desktop' ? 'desktop' : 'kiosk'; } catch { return 'kiosk'; }
}
if (session() === 'desktop') {
  document.documentElement.dataset.session = 'desktop';
  document.documentElement.setAttribute('data-khoj-no-bar', '');
}

/** The window title: the app's name ("Books"), as the desktop's taskbar shows it. */
export function setTitle(name) { document.title = name || 'Khoj'; }

function applyTheme() {
  const root = document.documentElement;
  let theme = localStorage.getItem(THEME_KEY);
  if (session() === 'desktop') { try { theme = sessionStorage.getItem(SESSION_THEME_KEY); } catch { theme = null; } }
  if (theme === 'light' || theme === 'dark') root.dataset.theme = theme; else delete root.dataset.theme;
  const fx = localStorage.getItem(FX_KEY);
  const mem = navigator.deviceMemory;
  root.classList.toggle('k-solid', fx === 'solid' || (fx !== 'full' && typeof mem === 'number' && mem <= 4));
}
function setTheme(theme) {
  if (theme === 'light' || theme === 'dark') localStorage.setItem(THEME_KEY, theme); else localStorage.removeItem(THEME_KEY);
  applyTheme();
}
function setEffects(fx) {
  if (fx === 'solid' || fx === 'full') localStorage.setItem(FX_KEY, fx); else localStorage.removeItem(FX_KEY);
  applyTheme();
}
applyTheme();
addEventListener('storage', e => { if (e.key === THEME_KEY || e.key === FX_KEY) applyTheme(); });

/* ---------- Start ---------- */
function start() {
  document.documentElement.lang = getLang();
  suppressBrowser();
  if (!document.documentElement.hasAttribute('data-khoj-no-bar')) mountBar();
  applyI18n();
  tickClocks();
  setInterval(tickClocks, 10000);
  pollState();
  setInterval(pollState, 30000);
  // Classroom (lab PCs): the teacher's lock, pushed pages and quizzes. khoj-web serves an empty module without it.
  import('/classroom/hook.js').catch(() => {});
}

export const KhojOS = { t, getLang, setLang, onLang, addStrings, applyI18n, icon, esc, api, dialog, confirm, toast, lock, unlock,
  onState, getState, minutesLeft, formatTime, formatDate, formatDuration, go, setRouter, motionOK, setTheme, setEffects, openHelp, session, setTitle, setScreenReader };
window.KhojOS = KhojOS;
if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start); else start();
