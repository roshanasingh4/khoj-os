// Printable teacher cards (A4, two to a page): for each day-1 stop, the goal, a 60-second demo, three common
// mistakes with what to say, and a check; then the lesson plans for a 35 to 40 minute period. In the computer's
// language. Linked from the help hub and lab mode.
import { initI18n, t } from './lib/i18n.js';
import { sprite, tile, ic } from './lib/art.js';
import { DAY1 } from './lib/lessons.js';

const esc = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
const $ = id => document.getElementById(id);

await initI18n();
document.title = t('card.title');
$('sprite').innerHTML = sprite();
$('c-title').textContent = t('card.title');
$('c-back').innerHTML = `${ic('back')}<span>${esc(t('lab.title'))}</span>`;
$('c-print').innerHTML = `${ic('print')}<span>${esc(t('card.print'))}</span>`;
$('c-print').addEventListener('click', () => print());

const stops = DAY1.map(s => s.id).filter(id => t(`card.${id}.goal`) !== `card.${id}.goal`);
$('c-sheets').innerHTML = stops.map((id, i) => `<article class="c-card">
    <header class="c-card-head">${tile(DAY1.find(s => s.id === id).tile, 'c-tile')}<div><p class="c-step">${i + 1} / ${stops.length}</p><h2>${esc(t(`stop.${id}`))}</h2></div></header>
    <section><h3>${esc(t('card.goal'))}</h3><p>${esc(t(`card.${id}.goal`))}</p></section>
    <section><h3>${esc(t('card.demo'))}</h3><p>${esc(t(`card.${id}.demo`))}</p></section>
    <section><h3>${esc(t('card.mistakes'))}</h3><ul>${[1, 2, 3].map(n => `<li>${esc(t(`card.${id}.m${n}`))}</li>`).join('')}</ul></section>
    <section class="c-check"><h3>${ic('check')}<span>${esc(t('card.check'))}</span></h3><p>${esc(t(`card.${id}.check`))}</p></section>
  </article>`).join('') + `<article class="c-card c-card--plans"><header class="c-card-head">${tile('finish', 'c-tile')}<h2>${esc(t('card.lesson'))}</h2></header>
    <ol class="c-plans">${[1, 2, 3, 4, 5].map(n => `<li>${esc(t(`card.lp${n}`))}</li>`).join('')}</ol>
    <p class="c-note">${esc(t('lab.board.note'))}</p></article>`;
document.documentElement.classList.add('is-ready');
