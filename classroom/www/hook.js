// Classroom hook for every kiosk screen on a lab PC. khoj-os.js loads it (see docs/contracts.md); it does nothing
// when khoj-classroom-agent is not installed or the PC is not in a class.
//  - the lock screen, with the teacher's message, over everything;
//  - a page the teacher pushed opens once (the student can move on from it);
//  - a quiz the teacher starts opens the quiz screen once.
import { addStrings, t, esc } from '/shared/khoj-os.js';

addStrings({
  en: { 'cls.lock.default': 'Please look at your teacher.', 'cls.lock.from': 'Your teacher locked this screen. {cls}' },
  hi: { 'cls.lock.default': 'कृपया अपने शिक्षक की ओर देखें।', 'cls.lock.from': 'आपके शिक्षक ने यह स्क्रीन लॉक की है। {cls}' },
});

let lockEl = null;
let last = null;
let busy = false;

function swallow(e) { if (lockEl) { e.preventDefault(); e.stopImmediatePropagation(); } }

function lockScreen(message, cls) {
  if (!lockEl) {
    lockEl = document.createElement('div');
    lockEl.className = 'c-lockscreen';
    lockEl.setAttribute('role', 'alertdialog');
    lockEl.setAttribute('aria-modal', 'true');
    lockEl.tabIndex = -1;
    document.documentElement.append(lockEl);
    if (document.body) document.body.inert = true;
    for (const ev of ['keydown', 'keyup', 'keypress']) addEventListener(ev, swallow, true);
  }
  const html = `<div class="c-lockscreen-inner">
    <svg class="k-icon" aria-hidden="true"><use href="/classroom/lib/icons.svg#lock"></use></svg>
    <p class="c-lockscreen-msg" id="c-lock-msg">${esc(message || t('cls.lock.default'))}</p>
    <p class="c-lockscreen-from">${esc(t('cls.lock.from', { cls: cls || '' }))}</p></div>`;
  if (lockEl.dataset.html !== html) { lockEl.innerHTML = html; lockEl.dataset.html = html; lockEl.setAttribute('aria-labelledby', 'c-lock-msg'); }
  lockEl.focus();
}

function unlockScreen() {
  if (!lockEl) return;
  lockEl.remove();
  lockEl = null;
  if (document.body) document.body.inert = false;
  for (const ev of ['keydown', 'keyup', 'keypress']) removeEventListener(ev, swallow, true);
}

const post = (path, body) => fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });

function sameAsHere(url) {
  try { const u = new URL(url, location.href); return u.href === location.href; } catch { return false; }
}

async function apply(s) {
  last = s;
  if (!s || !s.paired) { unlockScreen(); return; }
  if (s.lock) { lockScreen(s.lock.message, s.class_name); return; }
  unlockScreen();
  if (busy) return;
  if (s.show && s.show.id !== s.show_applied) {
    busy = true;
    try { await post('/api/classroom/show/applied', { id: s.show.id }); } catch {}
    if (!sameAsHere(s.show.url)) { location.assign(s.show.url); return; }
    busy = false;
    return;
  }
  const q = s.quiz;
  if (q && q.open && !location.pathname.startsWith('/classroom/quiz') && sessionStorage.getItem('khoj.classroom.quiz') !== q.id) {
    sessionStorage.setItem('khoj.classroom.quiz', q.id);
    location.assign('/classroom/quiz/');
  }
}

/** The latest agent state (or null), for the classroom screens. */
export function classroomState() { return last; }
const listeners = new Set();
export function onClassroom(fn) { listeners.add(fn); if (last) fn(last); return () => listeners.delete(fn); }

async function start() {
  try {
    const r = await fetch('/api/classroom/state', { cache: 'no-store' });
    if (!r.ok) return;
    const s = await r.json();
    if (!s.installed) return;
    apply(s);
    listeners.forEach(fn => fn(s));
  } catch { return; }
  const es = new EventSource('/api/classroom/events');
  es.addEventListener('state', e => {
    try {
      const s = JSON.parse(e.data);
      apply(s);
      listeners.forEach(fn => fn(s));
    } catch {}
  });
}

if (!window.__khojClassroom) {
  window.__khojClassroom = true;
  if (!document.querySelector('link[href="/classroom/lib/classroom.css"]')) {
    const l = document.createElement('link');
    l.rel = 'stylesheet';
    l.href = '/classroom/lib/classroom.css';
    document.head.append(l);
  }
  start();
}
