// A student's phone on the classroom hub: type the quiz code, pick your name, answer.
import { addStrings, t, esc, getLang, setLang, onLang, toast } from '/shared/khoj-os.js';

addStrings({
  en: {
    'j.title': 'Class quiz', 'j.lang': 'हिन्दी', 'j.code': 'Quiz code', 'j.code.lede': 'Type the 4-digit code on the board.', 'j.go': 'Join',
    'j.bad': 'No quiz with that code. Check the code on the board.', 'j.slow': 'Too many tries. Wait a minute and try again.',
    'j.offline': 'Can\'t reach the class. Check that this phone is on the classroom Wi-Fi.',
    'j.name': 'Who are you?', 'j.other': 'My name is not here', 'j.typename': 'Your name', 'j.start': 'Start',
    'j.of': 'Question {i} of {n}', 'j.number': 'Your answer', 'j.save': 'Save answer', 'j.prev': 'Previous', 'j.next': 'Next',
    'j.done': 'All done', 'j.done.body': 'Your teacher has your answers. You can change an answer until the quiz ends.',
    'j.closed': 'This quiz has ended.', 'j.notsent': 'The answer was not sent. Try again.',
  },
  hi: {
    'j.title': 'कक्षा क्विज़', 'j.lang': 'English', 'j.code': 'क्विज़ कोड', 'j.code.lede': 'बोर्ड पर लिखा 4 अंकों का कोड लिखें।', 'j.go': 'जुड़ें',
    'j.bad': 'इस कोड की कोई क्विज़ नहीं है। बोर्ड पर कोड देखें।', 'j.slow': 'बहुत बार कोशिश हुई। एक मिनट रुककर फिर कोशिश करें।',
    'j.offline': 'कक्षा नहीं मिल रही। देखें कि फ़ोन कक्षा के वाई-फ़ाई से जुड़ा है।',
    'j.name': 'आप कौन हैं?', 'j.other': 'मेरा नाम सूची में नहीं है', 'j.typename': 'आपका नाम', 'j.start': 'शुरू करें',
    'j.of': '{n} में से प्रश्न {i}', 'j.number': 'आपका जवाब', 'j.save': 'जवाब सहेजें', 'j.prev': 'पिछला', 'j.next': 'अगला',
    'j.done': 'हो गया', 'j.done.body': 'शिक्षक को आपके जवाब मिल गए। क्विज़ खत्म होने तक आप जवाब बदल सकते हैं।',
    'j.closed': 'यह क्विज़ खत्म हो गई है।', 'j.notsent': 'जवाब नहीं गया। फिर से कोशिश करें।',
  },
});

const root = document.getElementById('j');
const S = { code: '', quiz: null, student: '', name: '', other: false, i: 0, answers: {}, step: 'code', err: '' };
const txt = q => (getLang() === 'hi' && q.text_hi) || q.text || q.text_hi;
const otxt = o => (getLang() === 'hi' && o.text_hi) || o.text || o.text_hi;

function head() {
  document.getElementById('lang').textContent = t('j.lang');
  document.getElementById('title').textContent = S.quiz ? ((getLang() === 'hi' && S.quiz.title_hi) || S.quiz.title) : t('j.title');
}
document.getElementById('lang').addEventListener('click', () => setLang(getLang() === 'en' ? 'hi' : 'en'));

function render() {
  head();
  if (S.step === 'code') {
    root.innerHTML = `<form id="f-code" class="c-stack"><p class="k-lede">${esc(t('j.code.lede'))}</p>
      <label class="k-field"><span class="k-field-label">${esc(t('j.code'))}</span>
      <input class="k-input c-codebox" id="code" inputmode="numeric" autocomplete="off" maxlength="4" value="${esc(S.code)}"></label>
      <p class="k-field-error" role="alert">${esc(S.err)}</p>
      <button class="k-btn k-btn--primary c-big" type="submit">${esc(t('j.go'))}</button></form>`;
  } else if (S.step === 'name') {
    const r = S.quiz.roster || [];
    root.innerHTML = `<h2 class="c-h">${esc(t('j.name'))}</h2>
      ${r.length && !S.other ? `<div class="c-names">${r.map(s => `<button class="k-chip" type="button" data-sid="${esc(s.id)}" aria-pressed="${S.student === s.id}">${esc(s.name)}</button>`).join('')}</div>
        <p><button class="k-btn k-btn--quiet" type="button" data-other>${esc(t('j.other'))}</button></p>`
      : `<label class="k-field"><span class="k-field-label">${esc(t('j.typename'))}</span><input class="k-input" id="name" autocomplete="off" maxlength="48" value="${esc(S.name)}"></label>`}
      <p style="margin-top:var(--k-s4)"><button class="k-btn k-btn--primary c-big" type="button" data-start>${esc(t('j.start'))}</button></p>`;
  } else if (S.step === 'quiz') {
    const qs = S.quiz.questions;
    const x = qs[S.i];
    const a = S.answers[x.id];
    root.innerHTML = `<div class="c-dots">${qs.map((y, k) => `<button class="c-dot" type="button" data-go="${k}" data-done="${S.answers[y.id] != null}" ${k === S.i ? 'aria-current="step"' : ''}>${k + 1}</button>`).join('')}</div>
      <p class="c-note" style="margin-top:var(--k-s4)">${esc(t('j.of', { i: S.i + 1, n: qs.length }))}</p>
      <h2 class="c-quiz-q" style="font-size:var(--k-t-xl)">${esc(txt(x))}</h2>
      ${x.kind === 'num' ? `<form id="f-num" class="c-stack"><label class="k-field"><span class="k-field-label">${esc(t('j.number'))}</span>
          <input class="k-input" id="num" inputmode="decimal" autocomplete="off" value="${esc(a ?? '')}"></label>
          <button class="k-btn k-btn--primary c-big" type="submit">${esc(t('j.save'))}</button></form>`
        : `<div class="c-choices">${(x.options || []).map((o, k) => `<button class="k-btn c-choice" type="button" data-choice="${k}" aria-pressed="${a === String(k)}">${esc(otxt(o))}</button>`).join('')}</div>`}
      <div class="c-split" style="margin-top:var(--k-s5)"><button class="k-btn" type="button" data-step="-1" ${S.i ? '' : 'disabled'}>${esc(t('j.prev'))}</button>
        <button class="k-btn" type="button" data-step="1" ${S.i < qs.length - 1 ? '' : 'disabled'}>${esc(t('j.next'))}</button></div>`;
  } else if (S.step === 'done') {
    root.innerHTML = `<div class="c-empty"><h2 class="k-h1">${esc(t('j.done'))}</h2><p class="k-lede">${esc(t('j.done.body'))}</p>
      <div class="c-dots" style="justify-content:center">${S.quiz.questions.map((y, k) => `<button class="c-dot" type="button" data-go="${k}" data-done="true">${k + 1}</button>`).join('')}</div></div>`;
  } else if (S.step === 'closed') {
    root.innerHTML = `<div class="c-empty"><h2 class="k-h1">${esc(t('j.closed'))}</h2></div>`;
  }
}

async function join(code) {
  S.err = '';
  try {
    const r = await fetch('/classroom/api/join/' + encodeURIComponent(code), { cache: 'no-store' });
    if (r.status === 404) { S.err = t('j.bad'); render(); return; }
    if (r.status === 429) { S.err = t('j.slow'); render(); return; }
    if (!r.ok) throw new Error();
    S.quiz = await r.json();
    S.code = code;
    S.step = 'name';
    sessionStorage.setItem('khoj.join', JSON.stringify({ code, run: S.quiz.run_id }));
  } catch { S.err = t('j.offline'); }
  render();
}

async function send(choice) {
  const x = S.quiz.questions[S.i];
  try {
    const r = await fetch(`/classroom/api/join/${encodeURIComponent(S.code)}/answer`, { method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ student: S.student, name: S.name, answers: { [x.id]: choice } }) });
    if (r.status === 404 || r.status === 409) { S.step = 'closed'; render(); return; }
    if (!r.ok) throw new Error();
    S.answers[x.id] = choice;
    const qs = S.quiz.questions;
    const next = qs.findIndex(y => S.answers[y.id] == null);
    if (next < 0) S.step = 'done'; else S.i = next;
    render();
  } catch { toast({ kind: 'error', title: t('j.notsent') }); }
}

root.addEventListener('submit', e => {
  e.preventDefault();
  if (e.target.id === 'f-code') join(root.querySelector('#code').value.trim());
  if (e.target.id === 'f-num') { const v = root.querySelector('#num').value.trim(); if (v) send(v); }
});
root.addEventListener('input', e => { if (e.target.id === 'name') S.name = e.target.value; });
root.addEventListener('click', e => {
  const s = e.target.closest('[data-sid]');
  if (s) { S.student = s.dataset.sid; render(); return; }
  if (e.target.closest('[data-other]')) { S.other = true; S.student = ''; render(); return; }
  if (e.target.closest('[data-start]')) { if (S.student || S.name.trim()) { S.step = 'quiz'; S.i = 0; render(); } return; }
  const c = e.target.closest('[data-choice]');
  if (c) { send(c.dataset.choice); return; }
  const st = e.target.closest('[data-step]');
  if (st) { S.i += +st.dataset.step; render(); return; }
  const g = e.target.closest('[data-go]');
  if (g) { S.i = +g.dataset.go; S.step = 'quiz'; render(); }
});
onLang(render);
const code = new URLSearchParams(location.search).get('code');
if (code) join(code); else render();
