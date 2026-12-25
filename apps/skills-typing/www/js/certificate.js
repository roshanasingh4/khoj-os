// Certificates of typing speed: a printable page from the learner's best qualifying timed test.
import { boot, store, t, esc, icon, appMark } from './app.js';
import { getLang, onLang, formatDate } from '/shared/khoj-os.js';
import { LAYOUTS } from './layouts.js';
import { TASKS } from './tasks.js';

const q = new URLSearchParams(location.search);
let layout = LAYOUTS.includes(q.get('layout')) ? q.get('layout') : null;

function certNo(l, b) {
  let h = 0x811c9dc5;
  for (const ch of `${l.id}|${l.name}|${b.layout}|${b.wpm}|${b.accuracy}|${b.date}`) { h ^= ch.codePointAt(0); h = Math.imul(h, 0x01000193) >>> 0; }
  return 'KT-' + h.toString(36).toUpperCase().padStart(7, '0');
}
const level = (w) => (w < 15 ? 1 : w < 25 ? 2 : w < 35 ? 3 : 4);

function render() {
  const l = store.learner();
  const b = store.bestTest(l, layout);
  const tasksDone = TASKS.filter(x => l.tasks[x.id]?.done).length;
  const seg = `<div class="k-seg sk-noprint" role="radiogroup">${LAYOUTS.map(x =>
    `<button role="radio" aria-checked="${x === layout}" data-layout="${x}">${esc(t('layout.' + x))}</button>`).join('')}</div>`;
  let body;
  if (!b) {
    const test = { en: 'en-t1', inscript: 'is-t1', phonetic: 'ph-t1' }[layout];
    body = `<div class="sk-empty">${icon('clock')}<p>${esc(t('cert.none', { layout: t('layout.' + layout) }))}</p>
      <p class="sk-muted">${esc(t('home.cert.howto'))}</p>
      <a class="k-btn k-btn--primary" href="practice.html?lesson=${test}">${esc(t('cert.none.go'))}</a></div>`;
  } else {
    const date = formatDate(new Date(b.date), { day: 'numeric', month: 'long', year: 'numeric' });
    body = `<article class="sk-cert" lang="${getLang()}" data-wpm="${b.wpm}">
        <div class="sk-cert-edge" aria-hidden="true"></div>
        <header class="sk-cert-head">${appMark('sk-cert-mark')}<p>${esc(t('cert.issuer'))}</p></header>
        <h1 class="sk-cert-title">${esc(t('cert.heading'))}</h1>
        <p class="sk-cert-line">${esc(t('cert.awarded'))}</p>
        <p class="sk-cert-name">${esc(l.name)}</p>
        <p class="sk-cert-line">${esc(t('cert.achieved'))}</p>
        <p class="sk-cert-speed">${esc(t('cert.wpm', { wpm: Math.round(b.wpm) }))}</p>
        <p class="sk-cert-line">${esc(t('cert.with', { acc: Math.round(b.accuracy), m: b.minutes || 1 }))}</p>
        <p class="sk-cert-level">${esc(t('cert.level.' + level(b.wpm)))}</p>
        <dl class="sk-cert-facts">
          <div><dt>${esc(t('cert.layout', { layout: t('layout.' + b.layout) }))}</dt></div>
          <div><dt>${esc(t('cert.date', { date }))}</dt></div>
          <div><dt>${esc(t('cert.office', { n: tasksDone, total: TASKS.length }))}</dt></div>
        </dl>
        <footer class="sk-cert-foot"><span class="sk-cert-sign">${esc(t('cert.sign'))}</span><span class="sk-cert-no">${esc(t('cert.no', { no: certNo(l, b) }))}</span></footer>
      </article>
      <p class="sk-cert-actions sk-noprint"><button class="k-btn k-btn--primary" id="print">${esc(t('cert.print'))}</button></p>`;
  }
  document.getElementById('cert').innerHTML = `<div class="sk-noprint"><h1 class="k-h1">${esc(t('cert.title'))}</h1>
    <p class="k-lede">${esc(t('cert.lede'))}</p></div>${seg}${body}`;
  document.querySelectorAll('[data-layout]').forEach(x => x.addEventListener('click', () => {
    layout = x.dataset.layout;
    history.replaceState(null, '', `?layout=${layout}`);
    render();
  }));
  document.getElementById('print')?.addEventListener('click', () => window.print());
}

(async () => {
  const l = await boot('cert');
  layout ||= LAYOUTS.find(x => store.bestTest(l, x)) || l.layout || 'en';
  render();
  onLang(render);
})();
