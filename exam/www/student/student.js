// Khoj OS exam page, served by the exam agent on this lab PC (127.0.0.1:8760). It polls the agent every second,
// saves every answer to the agent at once (the agent writes it to disk, then sends it to the exam server), and
// reports focus loss and idle time when the exam profile asks for them. There is no camera and no microphone.
import { addStrings, t, getLang, setLang, onLang, applyI18n, esc, icon, confirm } from '/shared/khoj-os.js';
import { mount as mountCalc } from './calc.js';

addStrings({
  en: {
    'ex.lang': 'हिन्दी', 'ex.lang.label': 'Show the page in Hindi',
    'ex.idle.title': 'No exam on this computer right now', 'ex.idle.body': 'When the invigilator starts the exam, it opens here.',
    'ex.noserver.title': 'This computer is not set up for exams', 'ex.noserver.body': 'Ask the school admin to add the exam server.',
    'ex.notinplan.title': 'This computer is not in the seat plan', 'ex.notinplan.body': 'Tell the invigilator the name of this computer: {host}.',
    'ex.seat': 'Seat {seat}', 'ex.computer': 'Computer {host}',
    'ex.roll': 'Your roll number', 'ex.roll.hint': 'Type it exactly as it is on your admit card.',
    'ex.start': 'Start the exam', 'ex.checking': 'Checking…', 'ex.badroll': 'Use only letters, digits, / and -.',
    'ex.pending.title': 'Waiting for the invigilator', 'ex.pending.roll_mismatch': 'Roll number {roll} is not the one on this seat. The invigilator will check it.',
    'ex.pending.other_device': 'Roll number {roll} has started on another computer. The invigilator will move you here.',
    'ex.pending.too_late': 'The time to start has passed. The invigilator can still let you in.',
    'ex.notmine': 'Not your roll number?', 'ex.notmine.btn': 'Go back and type it again',
    'ex.refused.title': 'You can’t start here', 'ex.refused.already_submitted': 'Roll number {roll} has already submitted.',
    'ex.refused.key_changed': 'This computer’s exam key changed. Ask the school admin to accept it.',
    'ex.refused.other': 'Ask the invigilator.',
    'ex.rules': 'In this exam', 'ex.r.minutes': '{n} minutes', 'ex.r.extra': '{n} extra minutes for you',
    'ex.r.internet.off': 'No internet', 'ex.r.internet.list': 'Only these websites: {sites}',
    'ex.r.apps.none': 'No other apps', 'ex.r.apps': 'Apps you may use: {apps}',
    'ex.r.calc.none': 'No calculator', 'ex.r.calc.basic': 'A basic calculator on this page', 'ex.r.calc.scientific': 'A scientific calculator on this page',
    'ex.r.pad': 'A rough-work pad on this page', 'ex.r.usb': 'USB drives don’t work', 'ex.r.clip': 'Pasting from other apps doesn’t work',
    'ex.r.back.no': 'You can’t go back to a question once you move on', 'ex.r.focus': 'Leaving this page is noted for the invigilator',
    'ex.r.save': 'Your answers are saved on this computer as you type, and sent to the teacher every {n} seconds',
    'app.khoj-books': 'Books', 'app.khoj-wiki': 'Wikipedia', 'app.khoj-coding': 'Coding', 'app.libreoffice-writer': 'Writer', 'app.libreoffice-calc': 'Calc',
    'ex.q': 'Question {n} of {total}', 'ex.marks': '{n} marks', 'ex.mark1': '1 mark', 'ex.flag': 'Mark for review', 'ex.unflag': 'Remove the review mark',
    'ex.flagged': 'Marked for review',
    'ex.prev': 'Previous', 'ex.next': 'Next', 'ex.review': 'Review answers', 'ex.submit': 'Submit',
    'ex.answer': 'Your answer', 'ex.number': 'Your answer (a number)', 'ex.code': 'Your program',
    'ex.rubric': 'What the marker looks for',
    'ex.saved': 'Saved', 'ex.saving': 'Saving…', 'ex.local': 'Saved on this computer', 'ex.left': 'left', 'ex.paused.short': 'paused',
    'ex.paused.title': 'The exam is paused', 'ex.paused.body': 'Your time is stopped. Wait for the invigilator.',
    'ex.break.title': 'Break', 'ex.break.body': 'Your time is stopped. The exam comes back by itself.',
    'ex.offline': 'The teacher’s computer can’t be reached. Keep going: your answers are safe on this computer.',
    'ex.time5': '5 minutes left.', 'ex.time1': '1 minute left. Your answers are saved.',
    'ex.review.title': 'Check your answers', 'ex.review.body': '{done} of {total} answered.',
    'ex.review.blank': 'Not answered', 'ex.review.done': 'Answered', 'ex.review.back': 'Back to the paper',
    'ex.submit.q': 'Submit your answers?', 'ex.submit.body': 'You can’t change them after this.',
    'ex.submit.blank': '{n} questions are not answered. You can’t change your answers after this.',
    'ex.submitting.title': 'Sending your answers…', 'ex.submitting.body': 'They are saved on this computer. Don’t switch it off.',
    'ex.submitted.title': 'Your answers are submitted', 'ex.submitted.body': 'You can leave your seat when the invigilator says so.',
    'ex.timeup': 'Time is up. Your answers were submitted.',
    'ex.score': 'Your score', 'ex.score.pending': '{n} answers are still to be marked by your teacher.',
    'ex.ended.title': 'The exam has ended', 'ex.ended.body': 'This computer goes back to normal in a moment.',
    'ex.tools.calc': 'Calculator', 'ex.tools.pad': 'Rough work', 'ex.pad.hint': 'Only on this computer. Not marked.',
    'ex.read': 'Read aloud', 'ex.read.none': 'No voice is installed for reading aloud.',
    'ex.larger': 'Larger text', 'ex.smaller': 'Normal text',
    'calc.error': 'Can’t work that out',
    'ex.paste': 'Pasting from outside the exam is turned off.',
    'ex.locked': 'You have moved past this question.',
  },
  hi: {
    'ex.lang': 'English', 'ex.lang.label': 'पेज अंग्रेज़ी में दिखाएँ',
    'ex.idle.title': 'अभी इस कंप्यूटर पर कोई परीक्षा नहीं है', 'ex.idle.body': 'निरीक्षक परीक्षा शुरू करेंगे, तब वह यहीं खुलेगी।',
    'ex.noserver.title': 'यह कंप्यूटर परीक्षा के लिए तैयार नहीं है', 'ex.noserver.body': 'स्कूल एडमिन से परीक्षा सर्वर जोड़ने को कहें।',
    'ex.notinplan.title': 'यह कंप्यूटर सीट योजना में नहीं है', 'ex.notinplan.body': 'निरीक्षक को इस कंप्यूटर का नाम बताएँ: {host}।',
    'ex.seat': 'सीट {seat}', 'ex.computer': 'कंप्यूटर {host}',
    'ex.roll': 'आपका रोल नंबर', 'ex.roll.hint': 'ठीक वैसे ही लिखें जैसा आपके प्रवेश पत्र पर है।',
    'ex.start': 'परीक्षा शुरू करें', 'ex.checking': 'जाँच हो रही है…', 'ex.badroll': 'केवल अक्षर, अंक, / और - लिखें।',
    'ex.pending.title': 'निरीक्षक का इंतज़ार करें', 'ex.pending.roll_mismatch': 'रोल नंबर {roll} इस सीट का नहीं है। निरीक्षक इसे जाँचेंगे।',
    'ex.pending.other_device': 'रोल नंबर {roll} किसी दूसरे कंप्यूटर पर शुरू हो चुका है। निरीक्षक आपको यहाँ ले आएँगे।',
    'ex.pending.too_late': 'शुरू करने का समय निकल गया है। निरीक्षक अब भी आपको अनुमति दे सकते हैं।',
    'ex.notmine': 'यह आपका रोल नंबर नहीं है?', 'ex.notmine.btn': 'वापस जाकर फिर से लिखें',
    'ex.refused.title': 'आप यहाँ शुरू नहीं कर सकते', 'ex.refused.already_submitted': 'रोल नंबर {roll} के उत्तर पहले ही जमा हो चुके हैं।',
    'ex.refused.key_changed': 'इस कंप्यूटर की परीक्षा कुंजी बदल गई है। स्कूल एडमिन से इसे स्वीकार करने को कहें।',
    'ex.refused.other': 'निरीक्षक से पूछें।',
    'ex.rules': 'इस परीक्षा में', 'ex.r.minutes': '{n} मिनट', 'ex.r.extra': 'आपके लिए {n} मिनट ज़्यादा',
    'ex.r.internet.off': 'इंटरनेट नहीं', 'ex.r.internet.list': 'केवल ये वेबसाइटें: {sites}',
    'ex.r.apps.none': 'कोई और ऐप नहीं', 'ex.r.apps': 'इन ऐप का उपयोग कर सकते हैं: {apps}',
    'ex.r.calc.none': 'कैलकुलेटर नहीं', 'ex.r.calc.basic': 'इसी पेज पर साधारण कैलकुलेटर', 'ex.r.calc.scientific': 'इसी पेज पर वैज्ञानिक कैलकुलेटर',
    'ex.r.pad': 'इसी पेज पर रफ़ काम की जगह', 'ex.r.usb': 'यूएसबी ड्राइव काम नहीं करेगी', 'ex.r.clip': 'दूसरे ऐप से पेस्ट नहीं होगा',
    'ex.r.back.no': 'आगे बढ़ने के बाद पिछले प्रश्न पर नहीं लौट सकते', 'ex.r.focus': 'यह पेज छोड़ने पर निरीक्षक को पता चलता है',
    'ex.r.save': 'आपके उत्तर लिखते ही इस कंप्यूटर पर सहेजे जाते हैं, और हर {n} सेकंड में शिक्षक के पास भेजे जाते हैं',
    'app.khoj-books': 'किताबें', 'app.khoj-wiki': 'विकिपीडिया', 'app.khoj-coding': 'कोडिंग', 'app.libreoffice-writer': 'राइटर', 'app.libreoffice-calc': 'कैल्क',
    'ex.q': 'प्रश्न {n} / {total}', 'ex.marks': '{n} अंक', 'ex.mark1': '1 अंक', 'ex.flag': 'दोबारा देखने के लिए चिह्नित करें', 'ex.unflag': 'चिह्न हटाएँ',
    'ex.flagged': 'दोबारा देखना है',
    'ex.prev': 'पिछला', 'ex.next': 'अगला', 'ex.review': 'उत्तर जाँचें', 'ex.submit': 'जमा करें',
    'ex.answer': 'आपका उत्तर', 'ex.number': 'आपका उत्तर (एक संख्या)', 'ex.code': 'आपका प्रोग्राम',
    'ex.rubric': 'जाँचने वाले क्या देखेंगे',
    'ex.saved': 'सहेजा गया', 'ex.saving': 'सहेज रहे हैं…', 'ex.local': 'इस कंप्यूटर पर सहेजा गया', 'ex.left': 'बाकी', 'ex.paused.short': 'रुका हुआ',
    'ex.paused.title': 'परीक्षा रुकी हुई है', 'ex.paused.body': 'आपका समय रुका है। निरीक्षक का इंतज़ार करें।',
    'ex.break.title': 'विराम', 'ex.break.body': 'आपका समय रुका है। परीक्षा अपने आप लौट आएगी।',
    'ex.offline': 'शिक्षक के कंप्यूटर से संपर्क नहीं हो पा रहा। लिखते रहें: आपके उत्तर इस कंप्यूटर पर सुरक्षित हैं।',
    'ex.time5': '5 मिनट बचे हैं।', 'ex.time1': '1 मिनट बचा है। आपके उत्तर सहेजे जा चुके हैं।',
    'ex.review.title': 'अपने उत्तर जाँचें', 'ex.review.body': '{total} में से {done} के उत्तर दिए।',
    'ex.review.blank': 'उत्तर नहीं दिया', 'ex.review.done': 'उत्तर दिया', 'ex.review.back': 'प्रश्न-पत्र पर लौटें',
    'ex.submit.q': 'अपने उत्तर जमा करें?', 'ex.submit.body': 'इसके बाद आप उन्हें बदल नहीं सकेंगे।',
    'ex.submit.blank': '{n} प्रश्नों के उत्तर नहीं दिए गए। इसके बाद आप उत्तर बदल नहीं सकेंगे।',
    'ex.submitting.title': 'आपके उत्तर भेजे जा रहे हैं…', 'ex.submitting.body': 'वे इस कंप्यूटर पर सहेजे हुए हैं। कंप्यूटर बंद न करें।',
    'ex.submitted.title': 'आपके उत्तर जमा हो गए', 'ex.submitted.body': 'निरीक्षक के कहने पर आप अपनी सीट छोड़ सकते हैं।',
    'ex.timeup': 'समय पूरा हुआ। आपके उत्तर जमा कर दिए गए।',
    'ex.score': 'आपके अंक', 'ex.score.pending': '{n} उत्तर अभी शिक्षक जाँचेंगे।',
    'ex.ended.title': 'परीक्षा समाप्त हो गई', 'ex.ended.body': 'यह कंप्यूटर कुछ ही देर में सामान्य हो जाएगा।',
    'ex.tools.calc': 'कैलकुलेटर', 'ex.tools.pad': 'रफ़ काम', 'ex.pad.hint': 'केवल इसी कंप्यूटर पर। इसके अंक नहीं मिलते।',
    'ex.read': 'पढ़कर सुनाएँ', 'ex.read.none': 'पढ़कर सुनाने के लिए कोई आवाज़ इंस्टॉल नहीं है।',
    'ex.larger': 'बड़े अक्षर', 'ex.smaller': 'सामान्य अक्षर',
    'calc.error': 'यह हल नहीं हो सका',
    'ex.paste': 'परीक्षा के बाहर से पेस्ट करना बंद है।',
    'ex.locked': 'आप इस प्रश्न से आगे बढ़ चुके हैं।',
  },
});

const app = document.getElementById('app');
const KEYS = 'ABCDEFGH';
let st = null;          // the agent's latest view
let paper = null;       // the paper (kept between polls)
let answers = {};       // our working copy
let cur = 0;            // current question (layout "one")
let screen = '';        // what is drawn, so typing is never interrupted by a redraw
let reviewing = false;
let large = localStorage.getItem('khoj.exam.large') === '1';
let saving = 0;
let warned = new Set();
const timers = new Map();

async function call(path, body, method = 'POST') {
  const res = await fetch(path, { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body ?? {}), cache: 'no-store' });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw Object.assign(new Error(data.error || res.statusText), { code: data.error, status: res.status });
  return data;
}
const event = (kind, detail = '') => call('/api/v1/event', { kind, detail }).catch(() => {});

// Both languages side by side, or one, as the paper says.
function langs() {
  const l = paper?.profile?.language || 'both';
  return l === 'both' ? ['en', 'hi'] : [l];
}
function bi(text, cls = 'ex-text') {
  const ls = langs();
  const parts = ls.map(l => (text?.[l] ? `<div lang="${l}" class="${cls}">${esc(text[l])}</div>` : '')).filter(Boolean);
  if (!parts.length) { const any = text?.en || text?.hi || ''; return `<div class="${cls}">${esc(any)}</div>`; }
  return parts.length > 1 ? `<div class="ex-pair">${parts.join('')}</div>` : parts[0];
}
const title = (x) => (getLang() === 'hi' ? (x?.hi || x?.en) : (x?.en || x?.hi)) || '';

function fmtTime(ms) {
  const s = Math.max(0, Math.ceil(ms / 1000));
  const h = Math.floor(s / 3600), m = Math.floor((s % 3600) / 60), sec = s % 60;
  const two = n => String(n).padStart(2, '0');
  return h ? `${h}:${two(m)}:${two(sec)}` : `${two(m)}:${two(sec)}`;
}

function langButton() {
  return `<button class="k-btn k-btn--quiet" type="button" data-act="lang" aria-label="${esc(t('ex.lang.label'))}">${esc(t('ex.lang'))}</button>`;
}

// ---------- Full-page states ----------

function panel(inner, { lang = true } = {}) {
  return `<div class="ex-center"><div class="ex-panel">${lang ? `<div class="ex-langs">${langButton()}</div>` : ''}<div class="ex-card">${inner}</div></div></div>`;
}

function rulesList(p, extra) {
  if (!p) return '';
  const r = [];
  r.push(['clock', t('ex.r.minutes', { n: p.timing.duration_minutes })]);
  if (extra > 0) r.push(['clock', t('ex.r.extra', { n: extra })]);
  r.push([p.internet.mode === 'allowlist' ? 'globe' : 'wifi-off', p.internet.mode === 'allowlist' ? t('ex.r.internet.list', { sites: p.internet.sites.join(', ') }) : t('ex.r.internet.off')]);
  r.push(['grid', p.apps.length ? t('ex.r.apps', { apps: p.apps.map(a => t('app.' + a)).join(', ') }) : t('ex.r.apps.none')]);
  r.push([p.calculator === 'none' ? 'close' : 'plus', t('ex.r.calc.' + p.calculator)]);
  if (p.rough_pad) r.push(['edit', t('ex.r.pad')]);
  if (!p.devices.usb_storage) r.push(['shield', t('ex.r.usb')]);
  if (!p.devices.clipboard) r.push(['copy', t('ex.r.clip')]);
  if (p.navigation.layout === 'one' && !p.navigation.back) r.push(['back', t('ex.r.back.no')]);
  if (p.proctoring.focus_loss) r.push(['eye', t('ex.r.focus')]);
  r.push(['save', t('ex.r.save', { n: p.autosave_seconds })]);
  return `<h2 class="ex-rules-h">${esc(t('ex.rules'))}</h2>
    <ul class="ex-rules">${r.map(([i, s]) => `<li>${icon(i)}<span>${esc(s)}</span></li>`).join('')}</ul>`;
}

function drawLogin() {
  const p = st.profile;
  app.innerHTML = panel(`
    <p class="ex-school">${esc(t('ex.seat', { seat: st.seat || '–' }))}, ${esc(t('ex.computer', { host: st.host }))}</p>
    <h1 class="ex-title">${esc(title(st.title))}</h1>
    <form class="ex-roll" novalidate>
      <label for="roll">${esc(t('ex.roll'))}</label>
      <input id="roll" name="roll" autocomplete="off" autocapitalize="characters" spellcheck="false" inputmode="text" maxlength="24" required>
      <p class="ex-hint">${esc(t('ex.roll.hint'))}</p>
      <p class="ex-error" role="alert"></p>
      ${rulesList(p, 0)}
      <button class="k-btn k-btn--primary" type="submit">${esc(t('ex.start'))}</button>
    </form>`);
  const form = app.querySelector('form'), input = form.roll, err = form.querySelector('.ex-error');
  input.focus();
  form.addEventListener('submit', async e => {
    e.preventDefault();
    const roll = input.value.trim().toUpperCase();
    if (!/^[A-Za-z0-9/-]{1,24}$/.test(roll)) { err.textContent = t('ex.badroll'); return; }
    form.querySelector('button').disabled = true;
    form.querySelector('button').textContent = t('ex.checking');
    try { await call('/api/v1/login', { roll }); } catch (x) { err.textContent = x.code === 'bad_roll' ? t('ex.badroll') : x.message; form.querySelector('button').disabled = false; }
  });
}

function drawPending() {
  const reason = st.reason || 'roll_mismatch';
  const back = reason !== 'too_late';
  app.innerHTML = panel(`<h1 class="ex-title">${esc(t('ex.pending.title'))}</h1>
    <p class="ex-sub">${esc(t('ex.pending.' + reason, { roll: st.roll || st.login_roll || '' }))}</p>
    ${back ? `<div class="ex-back"><p>${esc(t('ex.notmine'))}</p>
      <button class="k-btn k-btn--primary" type="button" data-act="cancel">${esc(t('ex.notmine.btn'))}</button></div>` : ''}`);
  app.querySelector('[data-act="cancel"]')?.addEventListener('click', async e => {
    e.currentTarget.disabled = true;
    try { await call('/api/v1/login/cancel'); } catch { /* the next poll shows the state */ }
    screen = ''; poll();
  });
}

function drawMessage(h, body, big = '') {
  app.innerHTML = panel(`<h1 class="ex-title">${esc(h)}</h1>${big ? `<p class="ex-big" data-live="big">${esc(big)}</p>` : ''}<p class="ex-sub">${esc(body)}</p>`);
}

function drawSubmitted() {
  const r = st.results;
  let score = '';
  if (r) {
    score = `<h2 class="k-h2" style="margin-top:var(--k-s6)">${esc(t('ex.score'))}</h2>
      <p class="ex-score"><b>${r.total}</b><span>/ ${r.max} (${r.percent}%)</span></p>
      ${r.unmarked ? `<p class="ex-note">${esc(t('ex.score.pending', { n: r.unmarked }))}</p>` : ''}
      <ul class="ex-scores">${r.questions.map((q, i) => `<li>${i + 1}: ${q.score == null ? '…' : q.score} / ${q.marks}</li>`).join('')}</ul>`;
  }
  app.innerHTML = panel(`<h1 class="ex-title">${esc(t('ex.submitted.title'))}</h1>
    ${st.reason === 'time' ? `<p class="ex-sub">${esc(t('ex.timeup'))}</p>` : ''}
    <p class="ex-sub">${esc(t('ex.submitted.body'))}</p>
    <p class="ex-note">${esc(t('ex.seat', { seat: st.seat }))}, ${esc(st.roll || '')}</p>${score}`);
}

// ---------- The paper ----------

function strip() {
  const p = paper.profile;
  const tools = [];
  if (p.calculator !== 'none') tools.push(`<button class="k-btn" type="button" data-act="calc" aria-pressed="false">${esc(t('ex.tools.calc'))}</button>`);
  if (p.rough_pad) tools.push(`<button class="k-btn" type="button" data-act="pad" aria-pressed="false">${esc(t('ex.tools.pad'))}</button>`);
  if (p.accessibility.large_text || paper.large_text) tools.push(`<button class="k-btn k-btn--quiet" type="button" data-act="large">${esc(t(large ? 'ex.smaller' : 'ex.larger'))}</button>`);
  if (paper.read_aloud) tools.push(`<button class="k-btn k-btn--quiet" type="button" data-act="read">${esc(t('ex.read'))}</button>`);
  tools.push(langButton());
  return `<header class="ex-strip">
    <div class="ex-who"><b>${esc(title(paper.title))}</b><span>${esc(t('ex.seat', { seat: st.seat }))}, ${esc(st.roll)}</span></div>
    <div class="ex-tools">${tools.join('')}</div>
    <div class="ex-save" data-live="save" role="status"></div>
    <div class="ex-time" data-live="time"><b>--:--</b><span>${esc(t('ex.left'))}</span></div>
    <div class="ex-needle" data-live="needle"><i></i></div>
  </header>`;
}

function questionCard(q, i, total) {
  const a = answers[q.id] || {};
  const locked = isLocked(i);
  const marks = q.marks === 1 ? t('ex.mark1') : t('ex.marks', { n: q.marks });
  let body = '';
  if (q.type === 'mcq') {
    body = `<ul class="ex-opts" role="radiogroup" aria-label="${esc(t('ex.q', { n: i + 1, total }))}">${q.options.map((o, k) => `
      <li><label class="ex-opt" ${locked ? 'aria-disabled="true"' : ''}>
        <input type="radio" name="q-${esc(q.id)}" value="${o.i}" ${a.choice === o.i ? 'checked' : ''} ${locked ? 'disabled' : ''} data-q="${esc(q.id)}" data-i="${i}">
        <span class="ex-key" aria-hidden="true">${KEYS[k]}</span>${bi(o.text, '')}
      </label></li>`).join('')}</ul>`;
  } else if (q.type === 'numeric') {
    body = `<div class="ex-answer"><label for="a-${esc(q.id)}">${esc(t('ex.number'))}</label>
      <input id="a-${esc(q.id)}" inputmode="decimal" autocomplete="off" spellcheck="false" value="${esc(a.text || '')}" ${locked ? 'disabled' : ''} data-q="${esc(q.id)}" data-i="${i}"></div>`;
  } else {
    const code = q.type === 'practical';
    const val = a.text ?? (code ? q.starter || '' : '');
    body = `<div class="ex-answer"><label for="a-${esc(q.id)}">${esc(t(code ? 'ex.code' : 'ex.answer'))}</label>
      <textarea id="a-${esc(q.id)}" class="${code ? 'ex-code' : ''}" spellcheck="${code ? 'false' : 'true'}" autocomplete="off" ${code ? 'wrap="off"' : ''}
        ${locked ? 'disabled' : ''} data-q="${esc(q.id)}" data-i="${i}">${esc(val)}</textarea></div>`;
    if (q.rubric?.length) {
      body += `<div class="ex-rubric">${esc(t('ex.rubric'))}<ul>${q.rubric.map(r => `<li>${esc(title(r))}</li>`).join('')}</ul></div>`;
    }
  }
  return `<article class="ex-card" data-card="${i}">
    <div class="ex-qhead"><b>${esc(t('ex.q', { n: i + 1, total }))}</b><span>${esc(marks)}</span><span class="ex-grow"></span>
      ${a.flag ? `<span class="ex-flagged">${esc(t('ex.flagged'))}</span>` : ''}
      <button class="k-btn k-btn--quiet" type="button" data-act="flag" data-q="${esc(q.id)}" ${locked ? 'disabled' : ''}>${esc(t(a.flag ? 'ex.unflag' : 'ex.flag'))}</button></div>
    ${bi(q.text)}
    ${q.image ? `<img class="ex-img" src="/media/${esc(q.image)}" alt="">` : ''}
    ${locked ? `<p class="ex-hint">${esc(t('ex.locked'))}</p>` : ''}
    ${body}
  </article>`;
}

const oneAtATime = () => paper.profile.navigation.layout === 'one';
const noBack = () => oneAtATime() && !paper.profile.navigation.back;
const isLocked = (i) => noBack() && i < (st.locked_up_to || 0);
const answered = (q) => { const a = answers[q.id]; return !!a && (a.choice != null || (a.text || '').trim() !== ''); };

function drawPaper() {
  const qs = paper.questions, total = qs.length;
  const both = langs().length > 1;
  let main;
  if (reviewing) {
    const done = qs.filter(answered).length;
    main = `<article class="ex-card"><h1 class="ex-title">${esc(t('ex.review.title'))}</h1>
      <p class="ex-sub">${esc(t('ex.review.body', { done, total }))}</p>
      <ul class="ex-review">${qs.map((q, i) => `<li><button type="button" data-go="${i}" ${isLocked(i) ? 'disabled' : ''}>
        <span class="k-num">${i + 1}</span><span class="tx">${esc(title(q.text))}</span>
        <span class="st" ${answered(q) ? '' : 'data-blank'}>${esc(t(answered(q) ? 'ex.review.done' : 'ex.review.blank'))}${answers[q.id]?.flag ? `, ${esc(t('ex.flagged'))}` : ''}</span></button></li>`).join('')}</ul></article>`;
  } else if (oneAtATime()) {
    main = questionCard(qs[cur], cur, total);
  } else {
    main = qs.map((q, i) => questionCard(q, i, total)).join('');
  }
  const side = `<aside class="ex-side" data-live="side" hidden>
    ${paper.profile.calculator !== 'none' ? `<section class="ex-card" data-tool="calc" hidden><h2>${esc(t('ex.tools.calc'))}</h2><div data-calc></div></section>` : ''}
    ${paper.profile.rough_pad ? `<section class="ex-card" data-tool="pad" hidden><h2>${esc(t('ex.tools.pad'))}</h2>
      <textarea class="ex-pad" data-pad aria-label="${esc(t('ex.tools.pad'))}" spellcheck="false"></textarea><p class="ex-hint">${esc(t('ex.pad.hint'))}</p></section>` : ''}
  </aside>`;
  const last = cur === total - 1;
  const moves = reviewing
    ? `<button class="k-btn" type="button" data-act="unreview">${esc(t('ex.review.back'))}</button><button class="k-btn k-btn--primary" type="button" data-act="submit">${esc(t('ex.submit'))}</button>`
    : oneAtATime()
      ? `${!noBack() ? `<button class="k-btn" type="button" data-act="prev" ${cur === 0 ? 'disabled' : ''}>${esc(t('ex.prev'))}</button>` : ''}
         ${last ? '' : `<button class="k-btn k-btn--primary" type="button" data-act="next">${esc(t('ex.next'))}</button>`}
         ${last ? `<button class="k-btn k-btn--primary" type="button" data-act="${paper.profile.navigation.review ? 'review' : 'submit'}">${esc(t(paper.profile.navigation.review ? 'ex.review' : 'ex.submit'))}</button>` : ''}`
      : `<button class="k-btn k-btn--primary" type="button" data-act="${paper.profile.navigation.review ? 'review' : 'submit'}">${esc(t(paper.profile.navigation.review ? 'ex.review' : 'ex.submit'))}</button>`;
  app.innerHTML = `${strip()}
    <div class="ex-body ${both ? 'ex-both' : ''}"><div class="ex-col">
      <p class="ex-banner" data-live="banner" hidden></p>
      ${main}</div>${side}</div>
    <footer class="ex-foot"><nav class="ex-map" aria-label="Questions" data-live="map"></nav><div class="ex-moves">${moves}</div></footer>`;
  const calc = app.querySelector('[data-calc]');
  if (calc) mountCalc(calc, paper.profile.calculator, t);
  const pad = app.querySelector('[data-pad]');
  if (pad) {
    pad.value = localStorage.getItem('khoj.exam.pad.' + paper.exam) || '';
    pad.addEventListener('input', () => localStorage.setItem('khoj.exam.pad.' + paper.exam, pad.value));
  }
  drawMap();
  live();
}

function drawMap() {
  const nav = app.querySelector('[data-live="map"]');
  if (!nav) return;
  nav.innerHTML = paper.questions.map((q, i) => `<button type="button" data-go="${i}" ${answered(q) ? 'data-done' : ''} ${answers[q.id]?.flag ? 'data-flag' : ''}
    ${!reviewing && oneAtATime() && i === cur ? 'aria-current="true"' : ''} ${isLocked(i) || (noBack() && i > cur) ? 'disabled' : ''}
    aria-label="${esc(t('ex.q', { n: i + 1, total: paper.questions.length }))}">${i + 1}</button>`).join('');
}

// live updates the parts that change every second without redrawing the paper.
function live() {
  const time = app.querySelector('[data-live="time"]');
  if (time && st) {
    const left = st.remaining_ms;
    time.querySelector('b').textContent = fmtTime(left);
    time.querySelector('span').textContent = st.running || st.phase !== 'answering' ? t('ex.left') : t('ex.paused.short');
    const low = left < 5 * 60000;
    time.toggleAttribute('data-low', low);
    const n = app.querySelector('[data-live="needle"]');
    if (n) { n.style.setProperty('--left', `${st.limit_ms ? Math.max(0, Math.min(100, 100 * left / st.limit_ms)) : 100}%`); n.toggleAttribute('data-low', low); }
    for (const [mins, key] of [[5, 'ex.time5'], [1, 'ex.time1']]) {
      if (left <= mins * 60000 && left > (mins - 0.5) * 60000 && !warned.has(mins)) { warned.add(mins); banner(t(key)); }
    }
  }
  const save = app.querySelector('[data-live="save"]');
  if (save && st) {
    const state = saving ? 'saving' : (!st.online || st.unsent) ? 'local' : 'saved';
    save.dataset.state = state;
    save.textContent = t(state === 'saving' ? 'ex.saving' : state === 'local' ? 'ex.local' : 'ex.saved');
  }
  const b = app.querySelector('[data-live="banner"]');
  if (b && st && !st.online && !b.dataset.sticky) { b.hidden = false; b.textContent = t('ex.offline'); }
  else if (b && st?.online && !b.dataset.sticky) b.hidden = true;
}

function banner(text) {
  const b = app.querySelector('[data-live="banner"]');
  if (!b) return;
  b.hidden = false; b.textContent = text; b.dataset.sticky = '1';
  setTimeout(() => { delete b.dataset.sticky; live(); }, 15000);
}

// ---------- Saving ----------

function save(qid, idx, patch, delay = 0) {
  answers[qid] = { ...(answers[qid] || {}), ...patch };
  clearTimeout(timers.get(qid));
  const go = async () => {
    saving++; live();
    try { await call('/api/v1/answer', { qid, index: idx, answer: answers[qid] }, 'PUT'); }
    catch (e) { if (e.code === 'locked') banner(t('ex.locked')); }
    finally { saving--; live(); drawMap(); }
  };
  if (delay) timers.set(qid, setTimeout(go, delay)); else go();
}

async function flush() {
  const pending = [...timers.entries()];
  timers.clear();
  for (const [qid, h] of pending) {
    clearTimeout(h);
    try { await call('/api/v1/answer', { qid, index: paper.questions.findIndex(q => q.id === qid), answer: answers[qid] }, 'PUT'); } catch {}
  }
}

async function move(to) {
  await flush();
  if (noBack() && to > cur) await call('/api/v1/nav', { index: to }).catch(() => {});
  cur = Math.max(0, Math.min(paper.questions.length - 1, to));
  if (st) st.locked_up_to = Math.max(st.locked_up_to || 0, noBack() ? cur : 0);
  drawPaper();
  scrollTo(0, 0);
  app.querySelector('.ex-opts input, .ex-answer textarea, .ex-answer input')?.focus({ preventScroll: true });
}

async function submit() {
  await flush();
  const blank = paper.questions.filter(q => !answered(q)).length;
  const ok = await confirm({ title: t('ex.submit.q'), body: blank ? t('ex.submit.blank', { n: blank }) : t('ex.submit.body'), ok: t('ex.submit') });
  if (!ok) return;
  try { await call('/api/v1/submit'); } catch {}
  poll();
}

// ---------- Events ----------

app.addEventListener('change', e => {
  const el = e.target;
  if (el.type === 'radio' && el.dataset.q) save(el.dataset.q, +el.dataset.i, { choice: +el.value });
});
app.addEventListener('input', e => {
  const el = e.target;
  if ((el.tagName === 'TEXTAREA' || el.tagName === 'INPUT') && el.dataset.q && el.type !== 'radio') save(el.dataset.q, +el.dataset.i, { text: el.value }, 500);
});
app.addEventListener('keydown', e => {
  // Tab in a program answer indents instead of leaving the box.
  const el = e.target;
  if (e.key === 'Tab' && el.classList?.contains('ex-code') && !e.shiftKey) {
    e.preventDefault();
    const s = el.selectionStart;
    el.setRangeText('    ', s, el.selectionEnd, 'end');
    el.dispatchEvent(new Event('input', { bubbles: true }));
  }
});
app.addEventListener('click', async e => {
  const go = e.target.closest('[data-go]');
  if (go && !go.disabled) { reviewing = false; await move(+go.dataset.go); return; }
  const btn = e.target.closest('[data-act]');
  if (!btn) return;
  switch (btn.dataset.act) {
    case 'lang': setLang(getLang() === 'hi' ? 'en' : 'hi'); event('language', getLang()); screen = ''; render(); break;
    case 'prev': await move(cur - 1); break;
    case 'next': await move(cur + 1); break;
    case 'review': await flush(); reviewing = true; drawPaper(); scrollTo(0, 0); break;
    case 'unreview': reviewing = false; drawPaper(); break;
    case 'submit': await submit(); break;
    case 'flag': {
      const q = btn.dataset.q;
      save(q, paper.questions.findIndex(x => x.id === q), { flag: !answers[q]?.flag });
      drawPaper();
      break;
    }
    case 'calc': case 'pad': {
      const on = btn.getAttribute('aria-pressed') !== 'true';
      btn.setAttribute('aria-pressed', String(on));
      app.querySelector(`[data-tool="${btn.dataset.act}"]`).hidden = !on;
      const side = app.querySelector('[data-live="side"]');
      side.hidden = !side.querySelector('[data-tool]:not([hidden])');
      break;
    }
    case 'large': large = !large; localStorage.setItem('khoj.exam.large', large ? '1' : '0'); document.documentElement.classList.toggle('ex-large', large); drawPaper(); break;
    case 'read': readAloud(); break;
  }
});

function readAloud() {
  const synth = window.speechSynthesis;
  const q = oneAtATime() ? paper.questions[cur] : null;
  if (!synth || !synth.getVoices().length) { banner(t('ex.read.none')); return; }
  synth.cancel();
  const items = q ? [q] : paper.questions;
  for (const x of items) {
    for (const l of langs()) {
      const parts = [x.text?.[l], ...(x.options || []).map((o, k) => `${KEYS[k]}. ${o.text?.[l] || ''}`)].filter(Boolean);
      const u = new SpeechSynthesisUtterance(parts.join('. '));
      u.lang = l === 'hi' ? 'hi-IN' : 'en-IN';
      synth.speak(u);
    }
  }
}

// Focus loss and idle time, only when the profile asks for them.
let away = false, lastInput = Date.now(), idle = false;
function proctor() { return paper?.profile?.proctoring || {}; }
function lost(why) { if (!away && st?.phase === 'answering' && proctor().focus_loss) { away = true; event('focus_lost', why); } }
function back() { if (away) { away = false; event('focus_back'); } }
document.addEventListener('visibilitychange', () => (document.hidden ? lost('hidden') : back()));
addEventListener('blur', () => lost('blur'));
addEventListener('focus', back);
for (const ev of ['keydown', 'pointerdown', 'pointermove', 'wheel']) {
  addEventListener(ev, () => { lastInput = Date.now(); if (idle) { idle = false; event('active'); } }, { passive: true, capture: true });
}
setInterval(() => {
  const p = proctor();
  if (p.idle && st?.phase === 'answering' && !idle && Date.now() - lastInput > (p.idle_seconds || 180) * 1000) { idle = true; event('idle', `${p.idle_seconds}s`); }
}, 5000);

// Copy and paste between the exam and other apps, when the profile turns it off: text copied inside the page may
// be pasted inside it; anything else is refused and noted.
let inside = '';
document.addEventListener('copy', () => { inside = String(getSelection() || '') || document.activeElement?.value?.slice(document.activeElement.selectionStart, document.activeElement.selectionEnd) || ''; }, true);
document.addEventListener('cut', () => { inside = document.activeElement?.value?.slice(document.activeElement.selectionStart, document.activeElement.selectionEnd) || ''; }, true);
document.addEventListener('paste', e => {
  if (paper?.profile?.devices?.clipboard) return;
  const text = e.clipboardData?.getData('text/plain') || '';
  if (text && text === inside) return;
  e.preventDefault();
  banner(t('ex.paste'));
  event('paste_blocked', `${text.length} chars`);
}, true);
document.addEventListener('drop', e => { if (!paper?.profile?.devices?.clipboard) { e.preventDefault(); event('paste_blocked', 'drop'); } }, true);
document.addEventListener('dragover', e => { if (!paper?.profile?.devices?.clipboard) e.preventDefault(); }, true);

// ---------- Polling and drawing ----------

function render() {
  if (!st) return;
  document.documentElement.classList.toggle('ex-large', large || !!paper?.large_text && localStorage.getItem('khoj.exam.large') !== '0');
  const ph = st.phase;
  let key = ph + '|' + getLang();
  if (ph === 'answering') key += '|' + (paper?.hash || '');
  if (ph === 'pending' || ph === 'refused') key += '|' + st.reason;
  if (ph === 'submitted') key += '|' + JSON.stringify(st.results || null);
  if (ph === 'break' || ph === 'paused') key += '|';
  if (key === screen) { live(); tickBig(); return; }
  screen = key;
  switch (ph) {
    case 'answering': if (paper) drawPaper(); break;
    case 'login': drawLogin(); break;
    case 'pending': drawPending(); break;
    case 'refused': drawMessage(t('ex.refused.title'), t('ex.refused.' + (['already_submitted', 'key_changed'].includes(st.reason) ? st.reason : 'other'), { roll: st.login_roll || st.roll || '' })); break;
    case 'paused': drawMessage(t('ex.paused.title'), t('ex.paused.body'), fmtTime(st.remaining_ms)); break;
    case 'break': drawMessage(t('ex.break.title'), t('ex.break.body'), st.break_until ? fmtTime(new Date(st.break_until) - Date.now()) : ''); break;
    case 'submitting': drawMessage(t('ex.submitting.title'), t('ex.submitting.body')); break;
    case 'submitted': drawSubmitted(); break;
    case 'ended': drawMessage(t('ex.ended.title'), t('ex.ended.body')); break;
    case 'not_in_plan': drawMessage(t('ex.notinplan.title'), t('ex.notinplan.body', { host: st.host })); break;
    case 'no_server': drawMessage(t('ex.noserver.title'), t('ex.noserver.body')); break;
    case 'loading': drawMessage(t('ex.checking'), ''); break;
    default: drawMessage(t('ex.idle.title'), t('ex.idle.body'));
  }
  app.dataset.phase = ph;
  applyI18n(app);
}

function tickBig() {
  const big = app.querySelector('[data-live="big"]');
  if (!big) return;
  if (st.phase === 'paused') big.textContent = fmtTime(st.remaining_ms);
  if (st.phase === 'break' && st.break_until) big.textContent = fmtTime(new Date(st.break_until) - Date.now());
}

let polling = false;
async function poll() {
  if (polling) return;
  polling = true;
  try {
    const res = await fetch('/api/v1/state?have=' + encodeURIComponent(paper?.hash || ''), { cache: 'no-store' });
    const next = await res.json();
    if (next.paper) {
      paper = next.paper;
      if (screen.startsWith('answering')) screen = '';
    }
    if (next.answers && (!st || next.paper || st.exam !== next.exam)) {
      answers = { ...next.answers };
      if (noBackSafe(next)) cur = Math.min(Math.max(cur, next.locked_up_to || 0), (paper?.questions.length || 1) - 1);
    }
    if (!paper && next.phase === 'answering') next.phase = 'loading';
    st = next;
    render();
  } catch {
    // The agent restarts in a moment (it is a system service); keep the page as it is.
  } finally { polling = false; }
}
function noBackSafe(n) { return paper && paper.profile.navigation.layout === 'one' && !paper.profile.navigation.back; }

onLang(() => { screen = ''; render(); });
event('page_open');
poll();
setInterval(poll, 1000);
