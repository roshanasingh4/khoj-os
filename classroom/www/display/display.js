// The teacher screen: on the teacher PC (or the hub), often on the projector.
// It shows the QR code that turns the teacher's phone into the remote, the code for adding lab PCs,
// the desks, and during a quiz the join code and the live results for the class to see.
import { addStrings, t, esc, getLang, onLang, confirm } from '/shared/khoj-os.js';
import { renderSeats } from '/classroom/lib/seats.js';

addStrings({
  en: {
    'd.scan': 'Scan with your phone to run this class', 'd.scan.note': 'Only the teacher should scan this. Your phone needs to be on this Wi-Fi.',
    'd.phone': 'Your phone is the remote', 'd.phone.n': '{n} phones connected', 'd.another': 'Connect another phone',
    'd.forget': 'Disconnect all phones', 'd.forget.q': 'Disconnect all phones?', 'd.forget.body': 'Each phone has to scan a new code to run the class again.',
    'd.add': 'Add computers', 'd.add.off': 'Stop adding computers', 'd.add.code': 'Open Classroom on each computer and type',
    'd.join': 'Have a phone? Join the classroom Wi-Fi and scan this. Or open {url} and type', 'd.quiz': 'Quiz: {title}', 'd.answers': '{n} answers',
    'd.unreachable': 'The class server is not running on this computer.',
  },
  hi: {
    'd.scan': 'यह कक्षा चलाने के लिए फ़ोन से स्कैन करें', 'd.scan.note': 'इसे सिर्फ़ शिक्षक स्कैन करें। फ़ोन इसी वाई-फ़ाई से जुड़ा होना चाहिए।',
    'd.phone': 'आपका फ़ोन रिमोट है', 'd.phone.n': '{n} फ़ोन जुड़े हैं', 'd.another': 'दूसरा फ़ोन जोड़ें',
    'd.forget': 'सारे फ़ोन हटाएँ', 'd.forget.q': 'सारे फ़ोन हटाएँ?', 'd.forget.body': 'कक्षा चलाने के लिए हर फ़ोन को नया कोड स्कैन करना होगा।',
    'd.add': 'कंप्यूटर जोड़ें', 'd.add.off': 'कंप्यूटर जोड़ना बंद करें', 'd.add.code': 'हर कंप्यूटर पर कक्षा खोलें और लिखें',
    'd.join': 'फ़ोन है? कक्षा के वाई-फ़ाई से जुड़कर इसे स्कैन करें। या {url} खोलकर लिखें', 'd.quiz': 'क्विज़: {title}', 'd.answers': '{n} जवाब',
    'd.unreachable': 'इस कंप्यूटर पर कक्षा का सर्वर नहीं चल रहा।',
  },
});

const root = document.getElementById('d');
const API = '/api/classroom/teacher/';
let D = null;

async function api(path, method = 'GET') {
  const r = await fetch(API + path, { method, cache: 'no-store', headers: method === 'POST' ? { 'Content-Type': 'application/json' } : {}, body: method === 'POST' ? '{}' : undefined });
  if (!r.ok) throw new Error(r.status);
  return r.json();
}

const pretty = c => String(c).replace(/(\d{3})(\d{3})/, '$1 $2');
const otxt = o => (getLang() === 'hi' && o.text_hi) || o.text || o.text_hi;
const qtxt = q => (getLang() === 'hi' && q.text_hi) || q.text || q.text_hi;

function render() {
  if (!D) { root.innerHTML = `<h1>${esc(t('d.unreachable'))}</h1>`; return; }
  const quiz = D.quiz;
  let left;
  if (quiz) {
    // The QR code leads: most phones scan it; the address and the code are for those that can't.
    left = `<div class="c-qrcard c-joincard"><div class="c-qr" id="join-qr">${quiz.join_qr_svg}</div>
      <h2>${esc(t('d.join', { url: D.join_url }))}</h2><span class="c-code">${esc(quiz.join_code)}</span></div>`;
  } else if (D.remote) {
    left = `<div class="c-qrcard"><h2>${esc(t('d.scan'))}</h2><div class="c-qr" id="remote-qr">${D.remote.qr_svg}</div><p>${esc(t('d.scan.note'))}</p></div>`;
  } else {
    left = `<div class="c-qrcard"><h2>${esc(t('d.phone'))}</h2><p>${esc(t('d.phone.n', { n: D.phones }))}</p>
      <button class="k-btn" type="button" data-a="another">${esc(t('d.another'))}</button></div>`;
  }
  left += D.phones ? `<p style="margin-top:var(--k-s4)"><button class="k-btn c-chalk-btn" type="button" data-a="forget">${esc(t('d.forget'))}</button></p>` : '';
  const pairing = D.pairing.open
    ? `<div class="c-pairing"><span>${esc(t('d.add.code'))}</span><b id="pair-code">${esc(pretty(D.pairing.code))}</b>
       <button class="k-btn c-chalk-btn" type="button" data-a="pair-off">${esc(t('d.add.off'))}</button></div>`
    : `<p style="margin-top:var(--k-s4)"><button class="k-btn c-chalk-btn" type="button" data-a="pair-on">${esc(t('d.add'))}</button></p>`;
  const live = quiz ? `<h2 class="c-h" style="margin-top:var(--k-s6)">${esc(t('d.quiz', { title: getLang() === 'hi' && quiz.title_hi ? quiz.title_hi : quiz.title }))}</h2>
    ${quiz.questions.map((q, k) => {
      const opts = q.kind === 'num' ? [] : (q.options || []).map((o, j) => [String(j), otxt(o)]);
      return `<div class="c-q"><p class="c-q-text">${k + 1}. ${esc(qtxt(q))}</p>
        ${opts.map(([j, l]) => { const n = q.counts?.[j] || 0; const w = q.answered ? Math.round(100 * n / q.answered) : 0;
          return `<div class="c-opt"><span class="c-opt-label">${esc(l)}</span><span class="c-track"><span style="--w:${w}%"></span></span><span class="c-opt-n">${n}</span></div>`; }).join('')}
        <p class="c-board-sub">${esc(t('d.answers', { n: q.answered }))}</p></div>`;
    }).join('')}` : '';
  root.innerHTML = `<div>${left}</div><div><h1>${esc(D.class_name)}</h1>
    <p class="c-board-sub">${esc(t('seats.online', { on: D.seats_online, n: D.seats.length }))}</p>
    ${pairing}<ul class="c-seats" id="seats"></ul>${live}</div>`;
  renderSeats(root.querySelector('#seats'), D.seats, { quizQuestions: quiz ? quiz.questions.length : 0 });
}

root.addEventListener('click', async e => {
  const a = e.target.closest('[data-a]')?.dataset.a;
  if (!a) return;
  try {
    if (a === 'another') D = await api('connect', 'POST');
    if (a === 'forget' && await confirm({ title: t('d.forget.q'), body: t('d.forget.body'), danger: true, ok: t('d.forget') })) D = await api('phones/forget', 'POST');
    if (a === 'pair-on' || a === 'pair-off') {
      const r = await fetch(API + 'pairing', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ open: a === 'pair-on' }) });
      D = await r.json();
    }
  } catch {}
  render();
});

async function poll() {
  try { D = await api('display'); } catch { D = null; }
  render();
}
onLang(render);
poll();
setInterval(poll, 2000);
