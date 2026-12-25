// Tips at the moment of need (docs/contracts.md, "Welcome tour"; the onboarding brief's T1 to T14).
//
//   import { watch, tip } from '/tour/tips.js';
//   watch();                         // any Khoj page: T1 double-clicks, T2 long scrolling by keys, T3 menus, T6 Caps Lock
//   watch({ home: true });           // the home screen also: T12 idle in the first sessions, T13 Help never opened
//   tip('t7', { anchor: askBox });   // app-specific moments (T4, T5, T7 to T11, T14), from the app that sees them
//   helpOpened();                    // the home screen, when Help is opened
//
// Rules, enforced here: each tip shows once per person (this browser profile), at most one tip a session, and none
// in the session right after the first tour. Every tip is a voiced card with a picture, a caption of a few words,
// "Show me" (that one lesson) and "Got it". Counters are whole numbers on this computer only.
import { initI18n, t, spoken } from './lib/i18n.js';
import { say } from './lib/voice.js';
import { tipState, count, progress } from './lib/store.js';
import { needle, ic, sprite } from './lib/art.js';

const TIPS = {
  t1: { icon: 'mouse', lesson: 'point' }, t2: { icon: 'scroll', lesson: 'scroll' }, t3: { icon: 'mouse', lesson: 'x.right' },
  t4: { icon: 'minus', lesson: 'd6' }, t5: { icon: 'keyboard', lesson: 'type' }, t6: { icon: 'keyboard', lesson: 'x.shift' },
  t7: { icon: 'ask' }, t8: { icon: 'search' }, t9: { icon: 'files', lesson: 'd5' }, t10: { icon: 'check' },
  t11: { icon: 'files' }, t12: { icon: 'books', lesson: 'chapter' }, t13: { icon: 'help', lesson: 'help' }, t14: { icon: 'news', href: '/tour/?view=hub' },
};
const KEY = 'khoj.tour.tips';
const SESSION = 'khoj.tour.tip.session';

function state() {
  const s = tipState();
  if (!sessionStorage.getItem(SESSION)) {          // a new session (a new sign-in, or the browser restarted)
    s.session += 1;
    sessionStorage.setItem(SESSION, '0');
    localStorage.setItem(KEY, JSON.stringify(s));
  }
  return s;
}
export function canShow(id) {
  const s = state();
  return !!TIPS[id] && !s.shown.includes(id) && sessionStorage.getItem(SESSION) === '0' && s.session > s.quietUntil;
}

let card = null;
export async function tip(id, { anchor } = {}) {
  if (!canShow(id)) return false;
  const s = state();
  s.shown.push(id);
  localStorage.setItem(KEY, JSON.stringify(s));
  sessionStorage.setItem(SESSION, '1');
  count(`tip.${id}.shown`);
  await initI18n();
  ensureAssets();
  card?.remove();
  const def = TIPS[id];
  card = document.createElement('aside');
  card.className = 'khoj-tip k-sheet';
  card.setAttribute('role', 'status');
  card.innerHTML = `<span class="khoj-tip-mark">${needle('', 35)}</span>
    <div class="khoj-tip-words"><p class="khoj-tip-title">${t(`tip.${id}`)}</p><p class="khoj-tip-line">${t(`tip.${id}.say`)}</p></div>
    <div class="khoj-tip-actions">${def.lesson || def.href ? `<a class="k-btn k-btn--primary" href="${def.href || `/tour/?lesson=${def.lesson}&from=tip`}">${ic('play')}<span>${t('tip.show')}</span></a>` : ''}
    <button type="button" class="k-btn khoj-tip-ok">${ic('check')}<span>${t('tip.got')}</span></button></div>`;
  document.body.append(card);
  if (anchor?.getBoundingClientRect) {
    const r = anchor.getBoundingClientRect();
    card.style.setProperty('--tip-x', `${Math.max(16, Math.min(innerWidth - 400, r.left))}px`);
    card.style.setProperty('--tip-y', `${Math.max(16, Math.min(innerHeight - 180, r.bottom + 12))}px`);
    card.classList.add('is-anchored');
  }
  const close = () => { card?.remove(); card = null; };
  card.querySelector('.khoj-tip-ok').addEventListener('click', () => { count(`tip.${id}.got`); close(); });
  card.querySelector('a')?.addEventListener('click', () => count(`tip.${id}.showme`));
  const sp = spoken(`tip.${id}.say`);
  if (sp.voice) say(sp.text, sp.voice);
  return true;
}
function ensureAssets() {
  if (!document.querySelector('link[href="/tour/tips.css"]')) document.head.insertAdjacentHTML('beforeend', '<link rel="stylesheet" href="/tour/tips.css">');
  if (!document.getElementById('khoj-tour-sprite')) { const s = document.createElement('div'); s.id = 'khoj-tour-sprite'; s.innerHTML = sprite(); document.body.prepend(s); }
}

export function helpOpened() { localStorage.setItem('khoj.tour.helpOpened', '1'); count('help.opened'); }

let watching = false;
export function watch({ home = false } = {}) {
  if (watching) return;
  watching = true;
  // T1: two slow clicks on the same thing, twice within 10 s, and nothing opened (a double-click that didn't land).
  let lastEl = null, lastAt = 0, slow = [];
  addEventListener('click', e => {
    const now = performance.now();
    if (e.target === lastEl && now - lastAt > 500 && now - lastAt < 1500) { slow = slow.filter(x => now - x < 10000); slow.push(now); if (slow.length >= 2) tip('t1', { anchor: e.target }); }
    lastEl = e.target; lastAt = now;
  }, true);
  // T2: Down or Page Down pressed more than 15 times on one page.
  let downs = 0;
  addEventListener('keydown', e => {
    if (e.key === 'ArrowDown' || e.key === 'PageDown') { downs++; if (downs > 15) tip('t2'); }
    // T6: Caps Lock on while typing letters.
    if (e.getModifierState?.('CapsLock') && /^[a-zA-Z]$/.test(e.key)) tip('t6', { anchor: document.activeElement });
  }, true);
  // T3: a right-click menu opened twice by accident.
  let menus = 0;
  addEventListener('contextmenu', () => { menus++; if (menus >= 2) tip('t3'); }, true);
  if (home) {
    const p = progress();
    const s = state();
    // T12: idle 45 s on the home screen during the first three sessions.
    if (s.session <= 3) {
      let idle = setTimeout(() => tip('t12'), 45000);
      for (const ev of ['pointerdown', 'keydown']) addEventListener(ev, () => { clearTimeout(idle); idle = setTimeout(() => tip('t12'), 45000); }, true);
    }
    // T13: Help never opened by the fifth session.
    if (p.day1 && s.session >= 5 && !localStorage.getItem('khoj.tour.helpOpened')) setTimeout(() => tip('t13'), 3000);
  }
}
