// The Classroom screen on a lab PC: join a class with the teacher's code, and say who is sitting here.
import { addStrings, t, esc, onLang, dialog, toast } from '/shared/khoj-os.js';
import { onClassroom, watchClassroom } from '/classroom/hook.js';

addStrings({
  en: {
    'pc.none': 'Classroom is not running on this computer.',
    'pc.home': 'Classroom is for school computers. This computer is set up for home use.',
    'pc.join': 'Join a class', 'pc.join.lede': 'Your teacher shows a 6-digit code on the teacher screen or phone. Type it here once; this computer stays in the class.',
    'pc.found': 'Classes on this network', 'pc.looking': 'Looking for classes…', 'pc.nofound': 'No class found yet. Check that the teacher computer or hub is on.',
    'pc.code': 'Class code', 'pc.go': 'Join class', 'pc.joining': 'Joining…',
    'pc.err.code_wrong': 'That code is not right. Check the code on the teacher screen.',
    'pc.err.bad_code': 'Type the 6 digits of the class code.',
    'pc.err.pairing_closed': 'The teacher is not adding computers now. Ask your teacher to turn on "Add computers".',
    'pc.err.no_class_found': 'No class found on this network.', 'pc.err.several_classes': 'There are several classes here. Choose yours first.',
    'pc.err.teacher_unreachable': 'Can\'t reach the teacher computer.', 'pc.err.teacher_proof': 'That computer is not the class computer. Ask your teacher.',
    'pc.err.other': 'Could not join the class. Try again.',
    'pc.in': 'This computer is in {cls}', 'pc.on': 'Connected to the class', 'pc.off': 'Looking for the teacher\'s computer…',
    'pc.who': 'Who is at this computer?', 'pc.who.lede': 'Tap your name. If you share the computer, tap every name.',
    'pc.done': 'Done, that is me', 'pc.saved': 'Thank you. Your teacher can see you are here.', 'pc.noroster': 'Your teacher has not added the class list yet.',
    'pc.here': 'At this computer: {names}', 'pc.quiz': 'Go to the quiz', 'pc.leave': 'Leave this class',
    'pc.leave.q': 'Leave this class?', 'pc.leave.body': 'Only your teacher or the lab in-charge can do this. They type the parent or teacher PIN.', 'pc.pin': 'Parent or teacher PIN',
    'pc.leave.wrong': 'That PIN is not right.', 'pc.six': 'Up to 6 names on one computer', 'pc.exam': 'Exam mode is on. The class can only lock this screen.',
  },
  hi: {
    'pc.none': 'इस कंप्यूटर पर कक्षा नहीं चल रही है।',
    'pc.home': 'कक्षा स्कूल के कंप्यूटरों के लिए है। यह कंप्यूटर घर के लिए सेट है।',
    'pc.join': 'कक्षा से जुड़ें', 'pc.join.lede': 'शिक्षक स्क्रीन या फ़ोन पर 6 अंकों का कोड दिखाते हैं। उसे यहाँ एक बार लिखें; यह कंप्यूटर कक्षा में बना रहेगा।',
    'pc.found': 'इस नेटवर्क की कक्षाएँ', 'pc.looking': 'कक्षाएँ ढूँढ रहे हैं…', 'pc.nofound': 'अभी कोई कक्षा नहीं मिली। देखें कि शिक्षक कंप्यूटर या हब चालू है।',
    'pc.code': 'कक्षा का कोड', 'pc.go': 'कक्षा से जुड़ें', 'pc.joining': 'जुड़ रहे हैं…',
    'pc.err.code_wrong': 'यह कोड सही नहीं है। शिक्षक स्क्रीन पर कोड देखें।',
    'pc.err.bad_code': 'कक्षा कोड के 6 अंक लिखें।',
    'pc.err.pairing_closed': 'शिक्षक अभी कंप्यूटर नहीं जोड़ रहे। उनसे "कंप्यूटर जोड़ें" चालू करने को कहें।',
    'pc.err.no_class_found': 'इस नेटवर्क पर कोई कक्षा नहीं मिली।', 'pc.err.several_classes': 'यहाँ कई कक्षाएँ हैं। पहले अपनी कक्षा चुनें।',
    'pc.err.teacher_unreachable': 'शिक्षक का कंप्यूटर नहीं मिल रहा।', 'pc.err.teacher_proof': 'यह कक्षा का कंप्यूटर नहीं है। शिक्षक से पूछें।',
    'pc.err.other': 'कक्षा से नहीं जुड़ पाए। फिर से कोशिश करें।',
    'pc.in': 'यह कंप्यूटर {cls} में है', 'pc.on': 'कक्षा से जुड़ा है', 'pc.off': 'शिक्षक का कंप्यूटर ढूँढ रहे हैं…',
    'pc.who': 'इस कंप्यूटर पर कौन है?', 'pc.who.lede': 'अपना नाम छुएँ। अगर कंप्यूटर साझा कर रहे हैं, तो सबके नाम छुएँ।',
    'pc.done': 'हो गया, यही मैं हूँ', 'pc.saved': 'धन्यवाद। शिक्षक देख सकते हैं कि आप यहाँ हैं।', 'pc.noroster': 'शिक्षक ने अभी कक्षा की सूची नहीं जोड़ी है।',
    'pc.here': 'इस कंप्यूटर पर: {names}', 'pc.quiz': 'क्विज़ पर जाएँ', 'pc.leave': 'यह कक्षा छोड़ें',
    'pc.leave.q': 'यह कक्षा छोड़ें?', 'pc.leave.body': 'यह सिर्फ़ शिक्षक या लैब प्रभारी कर सकते हैं। वे माता-पिता या टीचर का पिन लिखें।', 'pc.pin': 'माता-पिता या टीचर का पिन',
    'pc.leave.wrong': 'यह पिन सही नहीं है।', 'pc.six': 'एक कंप्यूटर पर 6 नाम तक', 'pc.exam': 'परीक्षा मोड चालू है। कक्षा सिर्फ़ यह स्क्रीन लॉक कर सकती है।',
  },
});

const root = document.getElementById('pc');
let S = null;
let picked = null;       // names being chosen (Set of ids), null when not editing
let classes = null;
let chosenClass = '';
let joining = false;

async function post(path, body) {
  const r = await fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
  const d = await r.json().catch(() => ({}));
  if (!r.ok) throw Object.assign(new Error(d.error), { status: r.status, code: d.error });
  return d;
}

async function discover() {
  classes = null;
  render();
  try { classes = (await (await fetch('/api/classroom/discover')).json()).classes; } catch { classes = []; }
  if (classes.length === 1) chosenClass = classes[0].class_id;
  render();
}

function render() {
  if (!S) { root.innerHTML = `<div class="c-empty"><h1 class="k-h1">${esc(t('pc.none'))}</h1></div>`; return; }
  if (!S.school) { root.innerHTML = `<div class="c-empty"><h1 class="k-h1">${esc(t('pc.home'))}</h1></div>`; return; }
  if (!S.paired) { renderJoin(); return; }
  renderClass();
}

function renderJoin() {
  const typed = root.querySelector('#code')?.value || '';
  const list = classes === null ? `<p class="c-note">${esc(t('pc.looking'))}</p>`
    : !classes.length ? `<p class="c-note">${esc(t('pc.nofound'))}</p>`
    : `<div class="k-seg" role="radiogroup" aria-label="${esc(t('pc.found'))}">${classes.map(c =>
      `<button type="button" role="radio" aria-checked="${c.class_id === chosenClass}" data-class="${esc(c.class_id)}">${esc(c.class_name || c.host)}</button>`).join('')}</div>`;
  root.innerHTML = `<h1 class="k-h1">${esc(t('pc.join'))}</h1><p class="k-lede">${esc(t('pc.join.lede'))}</p>
    <h2 class="c-h" style="margin-top:var(--k-s5)">${esc(t('pc.found'))}</h2>${list}
    <form id="join" class="c-stack" style="margin-top:var(--k-s5);max-width:22rem">
      <label class="k-field"><span class="k-field-label">${esc(t('pc.code'))}</span>
        <input class="k-input c-codebox" id="code" inputmode="numeric" autocomplete="off" maxlength="6" pattern="[0-9 ]*" value="${esc(typed)}"></label>
      <p class="k-field-error" id="err" role="alert"></p>
      <button class="k-btn k-btn--primary c-big" type="submit" ${joining ? 'disabled' : ''}>${esc(joining ? t('pc.joining') : t('pc.go'))}</button>
    </form>`;
}

function renderClass() {
  const names = S.students.map(s => s.name).join(', ');
  const ids = picked || new Set(S.students.map(s => s.id));
  // In roll-number order, the way the register is read out; the roll number is its own quiet part of the chip.
  const roster = [...S.roster].sort((a, b) => (a.roll || '').localeCompare(b.roll || '', undefined, { numeric: true }));
  root.innerHTML = `<h1 class="k-h1">${esc(t('pc.in', { cls: S.class_name }))}</h1>
    <p class="k-lede">${esc(S.connected ? t('pc.on') : t('pc.off'))}</p>
    ${S.exam ? `<p class="c-note">${esc(t('pc.exam'))}</p>` : ''}
    ${S.quiz?.open ? `<p><a class="k-btn k-btn--primary" href="/classroom/quiz/">${esc(t('pc.quiz'))}</a></p>` : ''}
    <h2 class="c-h" style="margin-top:var(--k-s6)">${esc(t('pc.who'))}</h2>
    ${S.roster.length ? `<p class="c-note">${esc(t('pc.who.lede'))}</p>
      <div class="c-names">${roster.map(s => `<button class="k-chip" type="button" data-sid="${esc(s.id)}" aria-pressed="${ids.has(s.id)}">${
        s.roll ? `<span class="c-name-roll">${esc(s.roll)}</span> ` : ''}<span class="c-name-name">${esc(s.name)}</span></button>`).join('')}</div>
      <p class="c-done"><button class="k-btn k-btn--primary c-big" type="button" id="done" ${picked ? '' : 'disabled'}>${esc(t('pc.done'))}</button></p>
      ${names && !picked ? `<p class="c-note">${esc(t('pc.here', { names }))}</p>` : ''}`
      : `<p class="c-note">${esc(t('pc.noroster'))}</p>`}
    <p style="margin-top:var(--k-s7)"><button class="k-btn k-btn--quiet" type="button" id="leave">${esc(t('pc.leave'))}</button></p>`;
}

root.addEventListener('click', async e => {
  const c = e.target.closest('[data-class]');
  if (c) { chosenClass = c.dataset.class; render(); return; }
  const n = e.target.closest('[data-sid]');
  if (n) {
    picked ||= new Set(S.students.map(s => s.id));
    if (picked.has(n.dataset.sid)) picked.delete(n.dataset.sid);
    else if (picked.size < 6) picked.add(n.dataset.sid);
    else { toast({ kind: 'warn', title: t('pc.six'), timeout: 3000 }); return; }
    render();
    return;
  }
  if (e.target.closest('#done') && picked) {
    try {
      S = await post('/api/classroom/signin', { students: [...picked] });
      picked = null;
      toast({ title: t('pc.saved'), timeout: 4000 });
    } catch { toast({ kind: 'error', title: t('pc.err.other') }); }
    render();
    return;
  }
  if (e.target.closest('#leave')) {
    const r = await dialog({ title: t('pc.leave.q'), body: t('pc.leave.body'), iconName: 'lock',
      fields: [{ id: 'pin', label: t('pc.pin'), type: 'password' }],
      actions: [{ id: 'cancel', label: t('cancel') }, { id: 'ok', label: t('pc.leave'), kind: 'danger' }] });
    if (r.action !== 'ok') return;
    try { S = await post('/api/classroom/unpair', { guardian_pin: r.values.pin || '' }); render(); discover(); }
    catch { toast({ kind: 'error', title: t('pc.leave.wrong') }); }
  }
});

root.addEventListener('submit', async e => {
  e.preventDefault();
  const code = root.querySelector('#code').value.replace(/\s/g, '');
  joining = true;
  render();
  try {
    S = await post('/api/classroom/pair', { code, class_id: chosenClass });
    joining = false;
    render();
  } catch (err) {
    joining = false;
    render();
    root.querySelector('#code').value = code;
    const k = 'pc.err.' + err.code;
    root.querySelector('#err').textContent = t(k) === k ? t('pc.err.other') : t(k);
  }
});

onClassroom(s => {
  const wasPaired = S?.paired;
  S = s;
  if (root.querySelector('#code') === document.activeElement || joining) return; // don't redraw under typing
  render();
  if (!s.paired && (wasPaired || classes === null)) discover();
});
// This page follows the agent live, paired or not: after joining it shows the class, the roster and the lock.
watchClassroom();
onLang(render);
setTimeout(() => { if (!S) render(); }, 1500);
