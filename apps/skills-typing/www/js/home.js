// Typing home: choose a keyboard, follow the lesson path, see speed, weak keys and certificate.
import { boot, store, t, esc, icon, onLang, titleOf, layoutPicker, bindLayoutPicker } from './app.js';
import { lessonsFor, stagesFor } from './lessons.js';
import { weakKeys } from './engine.js';
import { LAYOUTS, layoutInfo } from './layouts.js';

// What the layout is, in a sentence. Phonetic shows a word of the language as the example.
export const EXAMPLE = { hi: ['kamal', 'कमल'], mr: ['shaaLaa', 'शाळा'], gu: ['ghar', 'ઘર'], bn: ['aami', 'আমি'], ta: ['maram', 'மரம்'],
  te: ['amma', 'అమ్మ'], kn: ['mane', 'ಮನೆ'] };
function about(id) {
  const { method, lang } = layoutInfo(id);
  if (method === 'en') return esc(t('layout.en.about'));
  const language = t('lang.' + lang);
  if (method === 'inscript') return esc(t('layout.inscript.about.x', { language }));
  const [roman, native] = EXAMPLE[lang];
  return esc(t('layout.phonetic.about.x', { language, roman, native: '\u0000' })).replace('\u0000', `<span lang="${lang}">${esc(native)}</span>`);
}

const q = new URLSearchParams(location.search);
let layout;

function render() {
  const l = store.learner();
  const { lang: script } = layoutInfo(layout);
  const list = lessonsFor(layout);
  const done = list.filter(x => (l.lessons[x.id]?.stars || 0) > 0);
  const next = list.find(x => !(l.lessons[x.id]?.stars > 0)) || list[list.length - 1];
  const tests = (l.tests || []).filter(x => x.layout === layout);
  const bestWpm = Math.max(0, ...tests.map(x => x.wpm), ...list.map(x => l.lessons[x.id]?.best_wpm || 0));
  const accs = list.map(x => l.lessons[x.id]?.best_acc).filter(Boolean);
  const acc = accs.length ? Math.round(accs.reduce((a, b) => a + b, 0) / accs.length) : null;
  const weak = weakKeys(l.keys[layout]);
  const best = store.bestTest(l, layout);
  let n = 0;
  const stages = stagesFor(layout).map(stage => {
    const items = list.filter(x => x.stage === stage);
    if (!items.length) return '';
    return `<li class="sk-stage">
      <h2 class="sk-stage-name">${esc(t('stage.' + stage))}</h2>
      <ol class="sk-lessons">${items.map(x => {
        n++;
        const rec = l.lessons[x.id];
        const s = rec?.stars || 0;
        const isNext = x === next;
        return `<li><a class="sk-lesson${isNext ? ' is-next' : ''}${s ? ' is-done' : ''}" href="practice.html?lesson=${x.id}" data-lesson="${x.id}"${isNext ? ' aria-current="step"' : ''}>
          <span class="sk-lesson-n">${x.kind === 'timed' ? icon('clock') : n}</span>
          <span class="sk-lesson-t">${esc(titleOf(x.title))}</span>
          <span class="sk-lesson-meta">${x.kind === 'timed' ? esc(t('lesson.timed', { m: x.minutes })) : ''}${rec ? `${rec.best_wpm} ${esc(t('unit.wpm'))}` : ''}</span>
          <span class="sk-lesson-stars" role="img" aria-label="${esc(t('lesson.stars', { n: s }))}">${[1, 2, 3].map(i => `<i class="${i <= s ? 'on' : ''}" aria-hidden="true">★</i>`).join('')}</span>
        </a></li>`;
      }).join('')}</ol></li>`;
  }).join('');

  document.getElementById('home').innerHTML = `
    <div class="sk-home">
      <section class="sk-home-main">
        ${layoutPicker(layout, t('nav.typing'))}
        <p class="sk-layout-about">${about(layout)}</p>
        <a class="sk-continue" href="practice.html?lesson=${next.id}" id="continue">
          <span class="sk-continue-k">${esc(t('home.next'))}</span>
          <span class="sk-continue-t">${esc(titleOf(next.title))}</span>
          <span class="k-btn k-btn--primary">${esc(t('home.start'))}</span>
        </a>
        <ol class="sk-path">${stages}</ol>
      </section>
      <aside class="sk-home-side">
        <div class="sk-panel">
          <dl class="sk-figures">
            <div><dt>${esc(t('home.best'))}</dt><dd><b>${Math.round(bestWpm)}</b> ${esc(t('unit.wpm'))}</dd></div>
            <div><dt>${esc(t('home.acc'))}</dt><dd><b>${acc ?? '–'}</b>${acc != null ? '%' : ''}</dd></div>
            <div><dt>${esc(t('home.lessons'))}</dt><dd><b>${done.length}</b> / ${list.length}</dd></div>
          </dl>
        </div>
        <div class="sk-panel">
          <h2 class="sk-panel-title">${esc(t('home.weak'))}</h2>
          ${weak.length ? `<p class="sk-weak">${weak.map(w => `<kbd class="sk-kbd" lang="${layoutInfo(layout).method === 'inscript' ? script : 'en'}">${esc(w.c)}</kbd>`).join('')}</p>
            <a class="k-btn" href="practice.html?weak=${layout}" id="weak">${esc(t('home.weak.go'))}</a>`
            : `<p class="sk-muted">${esc(t('home.weak.none'))}</p>`}
        </div>
        <div class="sk-panel">
          <h2 class="sk-panel-title">${esc(t('nav.cert'))}</h2>
          ${best ? `<p>${esc(t('home.cert.ready', { wpm: Math.round(best.wpm) }))}</p><a class="k-btn" href="certificate.html?layout=${layout}">${esc(t('result.cert.view'))}</a>`
            : `<p class="sk-muted">${esc(t('home.cert.howto'))}</p>`}
        </div>
      </aside>
    </div>`;
  bindLayoutPicker(document.getElementById('home'), layout, (id, focus) => {
    layout = id;
    store.update(x => { x.layout = layout; });
    history.replaceState(null, '', `?layout=${layout}`);
    render();
    document.querySelector(focus)?.focus();
  });
}

(async () => {
  const l = await boot('typing');
  layout = LAYOUTS.includes(q.get('layout')) ? q.get('layout') : (LAYOUTS.includes(l.layout) ? l.layout : 'en');
  render();
  onLang(render);
})();
