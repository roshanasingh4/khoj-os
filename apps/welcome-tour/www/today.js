// For the home screen and the desktop shell (docs/contracts.md, "Welcome tour"): after day 1, one small card a day
// with the next lesson ("One new thing today"), and whether Help has something new.
//
//   import { mountToday, hasNews } from '/tour/today.js';
//   mountToday(document.getElementById('today'));   // renders nothing on day 1, in lab mode, or once dismissed today
//   if (await hasNews()) helpTile.classList.add('has-dot');
import { initI18n, t } from './lib/i18n.js';
import { progress, touchDay, isLab, count } from './lib/store.js';
import { DAYS, titleOf } from './lib/lessons.js';
import { tile, ic, sprite } from './lib/art.js';

const SEEN = 'khoj.tour.news';
const LATER = 'khoj.tour.today';

/** The lesson for today: the first one not done whose day has come. */
export function todayLesson() {
  const p = progress();
  if (!p.day1) return null;
  const day = touchDay();
  if (day < 2) return null;                      // nothing new on the day of the first tour
  return DAYS.find(l => !p.done.includes(l.id) && l.day <= day) || null;
}

export async function news() {
  try {
    const res = await fetch(new URL('./news.json', import.meta.url), { cache: 'no-cache' });
    const seen = JSON.parse(localStorage.getItem(SEEN) || '[]');
    return ((await res.json()).items || []).filter(i => !seen.includes(i.id));
  } catch (_) { return []; }
}
export async function hasNews() { return progress().day1 && (await news()).length > 0; }
export async function markNewsSeen(ids) {
  const seen = new Set(JSON.parse(localStorage.getItem(SEEN) || '[]'));
  for (const id of ids || (await news()).map(i => i.id)) seen.add(id);
  localStorage.setItem(SEEN, JSON.stringify([...seen]));
}

export async function mountToday(host) {
  if (!host || isLab()) return null;
  const l = todayLesson();
  const day = new Date().toLocaleDateString('en-CA');
  if (!l || localStorage.getItem(LATER) === day) { host.hidden = true; return null; }
  await initI18n();
  if (!document.getElementById('khoj-tour-sprite')) {
    const s = document.createElement('div'); s.id = 'khoj-tour-sprite'; s.innerHTML = sprite(); document.body.prepend(s);
  }
  if (!document.querySelector('link[href="/tour/tips.css"]')) document.head.insertAdjacentHTML('beforeend', '<link rel="stylesheet" href="/tour/tips.css">');
  host.hidden = false;
  host.innerHTML = `<section class="khoj-today k-sheet" aria-labelledby="khoj-today-t">
    ${tile(l.tile, 'khoj-today-tile')}<div class="khoj-today-words"><p class="khoj-today-kicker">${t('today.title')}</p>
    <h2 id="khoj-today-t" class="khoj-today-title">${t(titleOf(l.id))}</h2></div>
    <div class="khoj-today-actions"><a class="k-btn k-btn--primary" href="/tour/?lesson=${l.id}">${ic('play')}<span>${t('today.go')}</span></a>
    <button type="button" class="k-btn k-btn--quiet khoj-today-later">${t('today.later')}</button></div></section>`;
  host.querySelector('.khoj-today-later').addEventListener('click', () => { localStorage.setItem(LATER, day); count('today.later'); host.hidden = true; });
  host.querySelector('a').addEventListener('click', () => count('today.go'));
  count('today.shown');
  return l;
}
