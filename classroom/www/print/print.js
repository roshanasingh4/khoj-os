// The quiz on paper, for students without a computer or phone: the questions, and the answer key on a page of its
// own only when the teacher ticks it (so a copy handed out never has the answers on the back).
import { addStrings, t, esc, getLang, setLang, onLang } from '/shared/khoj-os.js';
import { call, session } from '/classroom/lib/remote-api.js';

addStrings({
  en: {
    'p.print': 'Print', 'p.back': 'Back', 'p.lang': 'हिन्दी', 'p.name': 'Name', 'p.roll': 'Roll no.', 'p.date': 'Date',
    'p.key': 'Answer key', 'p.answer': 'Answer:', 'p.true': 'True', 'p.false': 'False', 'p.missing': 'This quiz was not found.',
    'p.tick': 'Tick one answer for each question.', 'p.withkey': 'Print answer key',
  },
  hi: {
    'p.print': 'छापें', 'p.back': 'वापस', 'p.lang': 'English', 'p.name': 'नाम', 'p.roll': 'रोल नंबर', 'p.date': 'तारीख',
    'p.key': 'उत्तर कुंजी', 'p.answer': 'उत्तर:', 'p.true': 'सही', 'p.false': 'गलत', 'p.missing': 'यह क्विज़ नहीं मिली।',
    'p.tick': 'हर प्रश्न का एक उत्तर चुनें।', 'p.withkey': 'उत्तर कुंजी भी छापें',
  },
});

const root = document.getElementById('p');
const id = new URLSearchParams(location.search).get('id') || '';
let data = null;
let withKey = false;
const txt = q => (getLang() === 'hi' && q.text_hi) || q.text || q.text_hi;
const otxt = o => (getLang() === 'hi' && o.text_hi) || o.text || o.text_hi;

async function load() {
  try {
    // On the class LAN (the teacher's phone) the call is signed; on the teacher PC it goes to the loopback API.
    if (session() && location.port !== '8730' && location.port !== '8745') data = await call('GET', '/classroom/api/remote/quiz/print?id=' + encodeURIComponent(id));
    else {
      const r = await fetch('/api/classroom/teacher/quiz/print?id=' + encodeURIComponent(id), { cache: 'no-store' });
      if (!r.ok) throw new Error();
      data = await r.json();
    }
  } catch { data = null; }
  render();
}

function render() {
  const bar = `<div class="c-noprint c-row-actions"><button class="k-btn k-btn--primary" type="button" data-print>${esc(t('p.print'))}</button>
    <button class="k-btn" type="button" data-back>${esc(t('p.back'))}</button><button class="k-btn k-btn--quiet" type="button" data-lang>${esc(t('p.lang'))}</button>
    ${data ? `<label class="c-check"><input type="checkbox" id="withkey" ${withKey ? 'checked' : ''}><span>${esc(t('p.withkey'))}</span></label>` : ''}</div>`;
  if (!data) { root.innerHTML = bar + `<p>${esc(t('p.missing'))}</p>`; return; }
  const q = data.quiz;
  const title = (getLang() === 'hi' && q.title_hi) || q.title;
  const ans = x => x.kind === 'num' ? x.answer : otxt(x.options[+x.answer] || {});
  root.innerHTML = `${bar}<h1>${esc(title)}</h1><p class="c-note">${esc(data.class_name)}</p>
    <div class="c-paper-fill"><span>${esc(t('p.name'))}</span><span>${esc(t('p.roll'))}</span><span>${esc(t('p.date'))}</span></div>
    <p class="c-note">${esc(t('p.tick'))}</p>
    <ol>${q.questions.map(x => `<li><b>${esc(txt(x))}</b>
      ${x.kind === 'num' ? `<div style="margin-top:var(--k-s2)">${esc(t('p.answer'))}<span class="c-box"></span></div>`
        : `<ul class="c-opts">${x.options.map(o => `<li>${esc(otxt(o))}</li>`).join('')}</ul>`}</li>`).join('')}</ol>
    ${withKey ? `<section class="c-key"><h2 class="c-h">${esc(t('p.key'))}: ${esc(title)}</h2>
      <ol>${q.questions.map(x => `<li style="margin-bottom:var(--k-s2)">${esc(ans(x))}</li>`).join('')}</ol></section>` : ''}`;
}

root.addEventListener('click', e => {
  if (e.target.closest('[data-print]')) window.print();
  if (e.target.closest('[data-back]')) history.length > 1 ? history.back() : location.assign('/classroom/remote/#quiz');
  if (e.target.closest('[data-lang]')) setLang(getLang() === 'en' ? 'hi' : 'en');
});
root.addEventListener('change', e => {
  if (e.target.id === 'withkey') { withKey = e.target.checked; render(); root.querySelector('#withkey')?.focus(); }
});
onLang(render);
load();
