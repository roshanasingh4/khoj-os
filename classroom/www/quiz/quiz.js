// The quiz on a lab PC. Questions come from the agent's state; each answer is sent to the teacher at once.
import { addStrings, t, esc, getLang, onLang, toast } from '/shared/khoj-os.js';
import { onClassroom } from '/classroom/hook.js';

addStrings({
  en: {
    'qz.none': 'No quiz right now', 'qz.none.body': 'When your teacher starts a quiz, it opens here.', 'qz.home': 'Go home',
    'qz.of': 'Question {i} of {n}', 'qz.prev': 'Previous', 'qz.next': 'Next', 'qz.number': 'Your answer', 'qz.save': 'Save answer',
    'qz.who': 'Answering: {names}', 'qz.whoset': 'Tap your names', 'qz.sent': 'Answer sent', 'qz.notsent': 'The answer was not sent. Try again.',
    'qz.all': 'All your answers are with your teacher.', 'qz.all.body': 'You can still change an answer until the teacher ends the quiz.',
    'qz.over': 'Quiz over', 'qz.score': 'You got {c} of {n} right', 'qz.yours': 'Your answer: {a}', 'qz.right': 'Right answer: {a}',
    'qz.noanswer': 'not answered', 'qz.true': 'True', 'qz.false': 'False', 'qz.locked': 'This quiz has ended.',
  },
  hi: {
    'qz.none': 'अभी कोई क्विज़ नहीं', 'qz.none.body': 'जब शिक्षक क्विज़ शुरू करेंगे, वह यहाँ खुलेगी।', 'qz.home': 'होम पर जाएँ',
    'qz.of': '{n} में से प्रश्न {i}', 'qz.prev': 'पिछला', 'qz.next': 'अगला', 'qz.number': 'आपका जवाब', 'qz.save': 'जवाब सहेजें',
    'qz.who': 'जवाब दे रहे हैं: {names}', 'qz.whoset': 'अपने नाम छुएँ', 'qz.sent': 'जवाब भेजा गया', 'qz.notsent': 'जवाब नहीं गया। फिर से कोशिश करें।',
    'qz.all': 'आपके सारे जवाब शिक्षक के पास हैं।', 'qz.all.body': 'जब तक शिक्षक क्विज़ खत्म नहीं करते, आप जवाब बदल सकते हैं।',
    'qz.over': 'क्विज़ खत्म', 'qz.score': '{n} में से {c} सही', 'qz.yours': 'आपका जवाब: {a}', 'qz.right': 'सही जवाब: {a}',
    'qz.noanswer': 'जवाब नहीं दिया', 'qz.true': 'सही', 'qz.false': 'गलत', 'qz.locked': 'यह क्विज़ खत्म हो गई है।',
  },
});

const root = document.getElementById('quiz');
let S = null;
let i = 0;
let shownAll = false;
const txt = q => (getLang() === 'hi' && q.text_hi) || q.text || q.text_hi;
const otxt = o => (getLang() === 'hi' && o.text_hi) || o.text || o.text_hi;
const label = (q, a) => {
  if (a == null || a === '') return t('qz.noanswer');
  if (q.kind === 'num') return a;
  const o = q.options?.[+a];
  return o ? otxt(o) : a;
};

function render() {
  const q = S?.quiz;
  if (q) q.questions ||= [];
  if (!q) {
    root.innerHTML = `<div class="c-empty"><h1 class="k-h1">${esc(t('qz.none'))}</h1><p class="k-lede">${esc(t('qz.none.body'))}</p>
      <p><a class="k-btn" href="/">${esc(t('qz.home'))}</a></p></div>`;
    return;
  }
  const n = q.questions.length;
  const mine = S.my_answers || {};
  if (!q.open) {
    root.innerHTML = `<h1 class="k-h1">${esc(t('qz.over'))}: ${esc(q.title)}</h1>
      ${q.score != null ? `<p class="c-score">${esc(t('qz.score', { c: q.score, n }))}</p>` : `<p class="k-lede">${esc(t('qz.locked'))}</p>`}
      <ol class="c-list" style="list-style:decimal inside">${q.questions.map((x, k) => {
        const a = mine[x.id];
        const right = q.answers?.[k];
        return `<li style="padding:var(--k-s3) 0"><b>${esc(txt(x))}</b><br>
          <span class="c-note">${esc(t('qz.yours', { a: label(x, a) }))}</span><br>
          ${right != null ? `<span>${esc(t('qz.right', { a: label(x, right) }))}</span>` : ''}</li>`;
      }).join('')}</ol>
      <p><a class="k-btn" href="/">${esc(t('qz.home'))}</a></p>`;
    return;
  }
  const done = q.questions.filter(x => mine[x.id] != null).length;
  if (done === n && !shownAll) {
    root.innerHTML = `<div class="c-empty"><h1 class="k-h1">${esc(t('qz.all'))}</h1><p class="k-lede">${esc(t('qz.all.body'))}</p>
      <div class="c-dots" style="justify-content:center">${dots(q, mine)}</div></div>`;
    return;
  }
  i = Math.min(i, n - 1);
  const x = q.questions[i];
  const a = mine[x.id];
  const names = S.students.map(s => s.name).join(', ');
  const opts = x.kind === 'num'
    ? `<form id="numf" class="c-stack" style="max-width:20rem"><label class="k-field"><span class="k-field-label">${esc(t('qz.number'))}</span>
        <input class="k-input" id="num" inputmode="decimal" autocomplete="off" value="${esc(a ?? '')}" style="font-size:var(--k-t-xl)"></label>
        <button class="k-btn k-btn--primary c-big" type="submit">${esc(t('qz.save'))}</button></form>`
    : `<div class="c-choices">${(x.options || []).map((o, k) => `<button class="k-btn c-choice" type="button" data-choice="${k}" aria-pressed="${a === String(k)}">${esc(otxt(o))}</button>`).join('')}</div>`;
  root.innerHTML = `<p class="c-note">${esc(q.title)}</p>
    <p class="c-note">${names ? esc(t('qz.who', { names })) : `<a href="/classroom/">${esc(t('qz.whoset'))}</a>`}</p>
    <div class="c-dots">${dots(q, mine)}</div>
    <p class="c-note" style="margin-top:var(--k-s4)">${esc(t('qz.of', { i: i + 1, n }))}</p>
    <h1 class="c-quiz-q">${esc(txt(x))}</h1>${opts}
    <div class="c-row-actions" style="margin-top:var(--k-s5)">
      <button class="k-btn" type="button" data-step="-1" ${i === 0 ? 'disabled' : ''}>${esc(t('qz.prev'))}</button>
      <button class="k-btn" type="button" data-step="1" ${i === n - 1 ? 'disabled' : ''}>${esc(t('qz.next'))}</button></div>`;
}

function dots(q, mine) {
  return q.questions.map((x, k) => `<button class="c-dot" type="button" data-go="${k}" data-done="${mine[x.id] != null}" ${k === i ? 'aria-current="step"' : ''}>${k + 1}</button>`).join('');
}

async function answer(choice) {
  const q = S.quiz;
  const x = q.questions[i];
  try {
    const r = await fetch('/api/classroom/answer', { method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ quiz: q.id, question: x.id, choice }) });
    if (!r.ok) throw new Error();
    S = await r.json();
    const next = S.quiz?.questions.findIndex((y, k) => k > i && S.my_answers[y.id] == null);
    if (next > i) setTimeout(() => { i = next; render(); }, 350);
    render();
  } catch { toast({ kind: 'error', title: t('qz.notsent') }); }
}

root.addEventListener('click', e => {
  const c = e.target.closest('[data-choice]');
  if (c) { answer(c.dataset.choice); return; }
  const s = e.target.closest('[data-step]');
  if (s) { i += +s.dataset.step; render(); return; }
  const g = e.target.closest('[data-go]');
  if (g) { i = +g.dataset.go; shownAll = true; render(); }
});
root.addEventListener('submit', e => {
  e.preventDefault();
  const v = root.querySelector('#num').value.trim();
  if (v) answer(v);
});

let lastQuiz = null;
onClassroom(s => {
  if (s.quiz?.id !== lastQuiz) { i = 0; shownAll = false; lastQuiz = s.quiz?.id; }
  S = s;
  if (document.activeElement?.id === 'num') return;
  render();
});
onLang(render);
setTimeout(() => { if (!S) render(); }, 1500);
