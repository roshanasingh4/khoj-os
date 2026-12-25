// The teacher's phone: the class remote. Phone first; every call is signed (lib/remote-api.js).
import { addStrings, t, esc, getLang, setLang, onLang, toast, confirm, formatDate } from '/shared/khoj-os.js';
import { call, claimFromHash, session, forget, download } from '/classroom/lib/remote-api.js';
import { renderSeats, cicon } from '/classroom/lib/seats.js';

/** A count string, with the key's 1 form in English when n is 1. */
const tn = (k, n) => (n === 1 && getLang() === 'en' ? t(k + '1') : t(k, { n }));

addStrings({
  en: {
    'tab.show': 'Show', 'tab.lock': 'Lock', 'tab.quiz': 'Quiz', 'tab.register': 'Register', 'tab.week': 'Week',
    'lang': 'हिन्दी', 'seats.label': 'Computers in this class. Tap to choose.',
    'connect.title': 'Scan the code on the teacher screen',
    'connect.body': 'Open Classroom on the teacher computer or the hub, and scan its QR code with this phone. Then this phone runs the class. No app or mobile data is needed.',
    'connect.used': 'That code was already used, or it is too old. Show a new code on the teacher screen and scan it again.',
    'connect.lost': 'This phone is no longer connected to the class. Scan the code on the teacher screen again.',
    'offline': 'Can\'t reach the class computer. Check that this phone is on the classroom Wi-Fi.',
    'target.all': 'Send to all {n} computers', 'target.some': 'Send to {n} chosen computers', 'target.one': 'Send to 1 chosen computer', 'target.clear': 'Send to all',
    'target.hint': 'Tap desks on the board to send to some computers only.',
    'show.book': 'Book', 'show.web': 'Web page', 'show.class': 'Class {n}', 'show.nobooks': 'No books are installed on the class computer.',
    'show.pickclass': 'Choose a class', 'show.chapter': 'Chapter {n}', 'show.page': 'Page', 'show.go': 'Show on screens',
    'show.url': 'Web address or Khoj page', 'show.title': 'Name (optional)', 'show.quick': 'Khoj pages',
    'show.q.books': 'Books', 'show.q.coding': 'Coding', 'show.q.wiki': 'Wikipedia', 'show.q.home': 'Home',
    'show.sent': 'Showing on {n} computers', 'show.sent1': 'Showing on 1 computer', 'show.bad': 'That address can\'t be opened. Use a web address (http://…) or a Khoj page.',
    'show.back': 'Back',
    'lock.message': 'Message on the screens', 'lock.go': 'Lock screens',
    'lock.go.all': 'Lock all {n}', 'lock.go.some': 'Lock {n} chosen computers', 'lock.go.one': 'Lock 1 chosen computer', 'lock.off': 'Unlock',
    'lock.p1': 'Eyes on the board', 'lock.p2': 'Stop and listen', 'lock.p3': 'Time to pack up',
    'lock.done': 'Locked {n} computers', 'lock.done1': 'Locked 1 computer', 'lock.undone': 'Unlocked {n} computers', 'lock.undone1': 'Unlocked 1 computer', 'lock.count': '{n} computers locked now', 'lock.count1': '1 computer locked now',
    'quiz.new': 'Write a quiz', 'quiz.mine': 'Your quizzes', 'quiz.bank': 'Sample questions', 'quiz.past': 'Past results',
    'quiz.start': 'Start', 'quiz.print': 'Print', 'quiz.edit': 'Edit', 'quiz.copy': 'Copy and edit', 'quiz.delete': 'Delete',
    'quiz.delete.q': 'Delete this quiz?', 'quiz.n': '{n} questions', 'quiz.none': 'You have not written a quiz yet.',
    'quiz.join': 'Students with a phone: join the classroom Wi-Fi, open {url} and type this code.',
    'quiz.end': 'End quiz', 'quiz.end.q': 'End the quiz now?', 'quiz.end.body': 'Students can\'t answer after this. They see their score.',
    'quiz.answers': '{n} answers', 'quiz.right': '{n} right', 'quiz.who': 'Answers so far', 'quiz.answered': '{a} of {n} answered', 'quiz.answered.n': '{a} answered',
    'quiz.showall': 'Show all', 'quiz.hideall': 'Hide names', 'quiz.scores': 'Scores', 'quiz.nobody': 'No answers yet.',
    'quiz.result': 'Results', 'quiz.avg': 'Average score {p}%', 'quiz.back': 'Back to quizzes', 'quiz.started': 'Quiz started',
    'quiz.right.n': 'Right', 'quiz.wrong.n': 'Wrong', 'quiz.score': '{c} of {n}',
    'ed.title': 'Quiz name', 'ed.q': 'Question {n}', 'ed.text': 'Question', 'ed.mcq': 'Choice', 'ed.tf': 'True or false', 'ed.num': 'Number',
    'ed.opt': 'Answer {n}', 'ed.addopt': 'Add an answer', 'ed.right': 'Right answer', 'ed.true': 'True', 'ed.false': 'False',
    'ed.number': 'The right number', 'ed.addq': 'Add a question', 'ed.save': 'Save quiz', 'ed.cancel': 'Cancel', 'ed.remove': 'Remove question',
    'ed.saved': 'Quiz saved', 'ed.bad': 'Check question {n}: it needs text, answers and the right answer marked.', 'ed.badtitle': 'Give the quiz a name.',
    'reg.today': 'Today', 'reg.present': 'present', 'reg.of': 'of {n}', 'reg.p': 'Present', 'reg.a': 'Absent',
    'reg.seen': 'Signed in at a computer', 'reg.yours': 'Marked by you', 'reg.empty': 'Add your class list',
    'reg.empty.body': 'Type one student on each line, with the roll number first: "1, Asha Kumari". Students pick their name when they sit at a computer.',
    'reg.edit': 'Edit class list', 'reg.save': 'Save class list', 'reg.csv': 'Download this month (CSV)', 'reg.saved': 'Class list saved',
    'reg.prev': 'Day before', 'reg.next': 'Next day', 'reg.list': 'Class list',
    'reg.all': 'Mark everyone else present', 'reg.all.done': 'Everyone is marked present', 'reg.undo': 'Undo', 'reg.undone': 'Marks put back as they were',
    'reg.remove.title': 'Save the class list?', 'reg.remove.q': '{n} students will be removed: {names}. Their attendance stays in old downloads.',
    'reg.remove.q1': '1 student will be removed: {names}. Their attendance stays in old downloads.',
    'wk.title': 'Week of {d}', 'wk.met': 'Days the class met', 'wk.present': 'Average attendance', 'wk.shows': 'Pages shown',
    'wk.quizzes': 'Quizzes', 'wk.score': 'Average quiz score', 'wk.lessons': 'Chapters shown', 'wk.none': 'None this week.',
    'wk.note': 'Class totals only, for the head teacher. No student or teacher is named.', 'wk.csv': 'Download (CSV)', 'wk.print': 'Print',
    'wk.day': 'Day', 'wk.days': 'Day by day', 'wk.prev': 'Week before', 'wk.next': 'Next week', 'wk.dash': '–',
    'downloaded': 'Saved in Downloads: {f}', 'failed': 'That didn\'t work. Try again.',
  },
  hi: {
    'tab.show': 'दिखाएँ', 'tab.lock': 'लॉक', 'tab.quiz': 'क्विज़', 'tab.register': 'हाज़िरी', 'tab.week': 'हफ़्ता',
    'lang': 'English', 'seats.label': 'इस कक्षा के कंप्यूटर। चुनने के लिए छुएँ।',
    'connect.title': 'शिक्षक स्क्रीन पर दिया कोड स्कैन करें',
    'connect.body': 'शिक्षक कंप्यूटर या हब पर कक्षा खोलें और उसका QR कोड इस फ़ोन से स्कैन करें। फिर यही फ़ोन कक्षा चलाएगा। कोई ऐप या मोबाइल डेटा नहीं चाहिए।',
    'connect.used': 'यह कोड पहले ही इस्तेमाल हो चुका है या पुराना है। शिक्षक स्क्रीन पर नया कोड दिखाकर फिर स्कैन करें।',
    'connect.lost': 'यह फ़ोन अब कक्षा से जुड़ा नहीं है। शिक्षक स्क्रीन का कोड फिर से स्कैन करें।',
    'offline': 'कक्षा का कंप्यूटर नहीं मिल रहा। देखें कि फ़ोन कक्षा के वाई-फ़ाई से जुड़ा है।',
    'target.all': 'सभी {n} कंप्यूटरों पर भेजें', 'target.some': 'चुने गए {n} कंप्यूटरों पर भेजें', 'target.one': 'चुने गए 1 कंप्यूटर पर भेजें', 'target.clear': 'सब पर भेजें',
    'target.hint': 'कुछ ही कंप्यूटरों पर भेजने के लिए बोर्ड पर उनकी डेस्क छुएँ।',
    'show.book': 'किताब', 'show.web': 'वेब पेज', 'show.class': 'कक्षा {n}', 'show.nobooks': 'कक्षा के कंप्यूटर पर कोई किताब नहीं है।',
    'show.pickclass': 'कक्षा चुनें', 'show.chapter': 'अध्याय {n}', 'show.page': 'पेज', 'show.go': 'स्क्रीन पर दिखाएँ',
    'show.url': 'वेब पता या Khoj OS का पेज', 'show.title': 'नाम (ज़रूरी नहीं)', 'show.quick': 'Khoj OS के पेज',
    'show.q.books': 'किताबें', 'show.q.coding': 'कोडिंग', 'show.q.wiki': 'विकिपीडिया', 'show.q.home': 'होम',
    'show.sent': '{n} कंप्यूटरों पर दिखा रहे हैं', 'show.bad': 'यह पता नहीं खुल सकता। वेब पता (http://…) या Khoj का पेज दें।',
    'show.back': 'वापस',
    'lock.message': 'स्क्रीन पर संदेश', 'lock.go': 'स्क्रीन लॉक करें',
    'lock.go.all': 'सभी {n} लॉक करें', 'lock.go.some': 'चुने गए {n} कंप्यूटर लॉक करें', 'lock.go.one': 'चुना गया 1 कंप्यूटर लॉक करें', 'lock.off': 'अनलॉक करें',
    'lock.p1': 'बोर्ड की ओर देखें', 'lock.p2': 'रुकें और सुनें', 'lock.p3': 'सामान समेटने का समय',
    'lock.done': '{n} कंप्यूटर लॉक किए', 'lock.undone': '{n} कंप्यूटर अनलॉक किए', 'lock.count': 'अभी {n} कंप्यूटर लॉक हैं',
    'quiz.new': 'क्विज़ बनाएँ', 'quiz.mine': 'आपकी क्विज़', 'quiz.bank': 'नमूना प्रश्न', 'quiz.past': 'पिछले नतीजे',
    'quiz.start': 'शुरू करें', 'quiz.print': 'छापें', 'quiz.edit': 'बदलें', 'quiz.copy': 'कॉपी करके बदलें', 'quiz.delete': 'हटाएँ',
    'quiz.delete.q': 'यह क्विज़ हटाएँ?', 'quiz.n': '{n} प्रश्न', 'quiz.none': 'आपने अभी कोई क्विज़ नहीं बनाई है।',
    'quiz.join': 'जिन छात्रों के पास फ़ोन है: कक्षा के वाई-फ़ाई से जुड़ें, {url} खोलें और यह कोड लिखें।',
    'quiz.end': 'क्विज़ खत्म करें', 'quiz.end.q': 'क्विज़ अभी खत्म करें?', 'quiz.end.body': 'इसके बाद छात्र जवाब नहीं दे सकेंगे। उन्हें अपना स्कोर दिखेगा।',
    'quiz.answers': '{n} जवाब', 'quiz.right': '{n} सही', 'quiz.who': 'अब तक के जवाब', 'quiz.answered': '{n} में से {a} ने जवाब दिए', 'quiz.answered.n': '{a} ने जवाब दिए',
    'quiz.showall': 'सब दिखाएँ', 'quiz.hideall': 'नाम छिपाएँ', 'quiz.scores': 'अंक', 'quiz.nobody': 'अभी कोई जवाब नहीं।',
    'quiz.result': 'नतीजे', 'quiz.avg': 'औसत स्कोर {p}%', 'quiz.back': 'क्विज़ पर वापस', 'quiz.started': 'क्विज़ शुरू हुई',
    'quiz.right.n': 'सही', 'quiz.wrong.n': 'गलत', 'quiz.score': '{n} में से {c}',
    'ed.title': 'क्विज़ का नाम', 'ed.q': 'प्रश्न {n}', 'ed.text': 'प्रश्न', 'ed.mcq': 'विकल्प', 'ed.tf': 'सही या गलत', 'ed.num': 'संख्या',
    'ed.opt': 'जवाब {n}', 'ed.addopt': 'जवाब जोड़ें', 'ed.right': 'सही जवाब', 'ed.true': 'सही', 'ed.false': 'गलत',
    'ed.number': 'सही संख्या', 'ed.addq': 'प्रश्न जोड़ें', 'ed.save': 'क्विज़ सहेजें', 'ed.cancel': 'रहने दें', 'ed.remove': 'प्रश्न हटाएँ',
    'ed.saved': 'क्विज़ सहेजी गई', 'ed.bad': 'प्रश्न {n} देखें: उसमें प्रश्न, जवाब और सही जवाब का निशान चाहिए।', 'ed.badtitle': 'क्विज़ का नाम लिखें।',
    'reg.today': 'आज', 'reg.present': 'हाज़िर', 'reg.of': '/ {n}', 'reg.p': 'हाज़िर', 'reg.a': 'गैरहाज़िर',
    'reg.seen': 'कंप्यूटर पर नाम चुना', 'reg.yours': 'आपने लगाया', 'reg.empty': 'अपनी कक्षा की सूची जोड़ें',
    'reg.empty.body': 'हर पंक्ति में एक छात्र लिखें, पहले रोल नंबर: "1, आशा कुमारी"। कंप्यूटर पर बैठते समय छात्र अपना नाम चुनते हैं।',
    'reg.edit': 'कक्षा की सूची बदलें', 'reg.save': 'सूची सहेजें', 'reg.csv': 'इस महीने की हाज़िरी (CSV)', 'reg.saved': 'सूची सहेजी गई',
    'reg.prev': 'पिछला दिन', 'reg.next': 'अगला दिन', 'reg.list': 'कक्षा की सूची',
    'reg.all': 'बाकी सबको हाज़िर करें', 'reg.all.done': 'सबको हाज़िर लगा दिया', 'reg.undo': 'वापस लें', 'reg.undone': 'हाज़िरी पहले जैसी कर दी',
    'reg.remove.title': 'कक्षा की सूची सहेजें?', 'reg.remove.q': '{n} छात्र हटेंगे: {names}। उनकी पुरानी हाज़िरी डाउनलोड में रहेगी।',
    'reg.remove.q1': '1 छात्र हटेगा: {names}। उसकी पुरानी हाज़िरी डाउनलोड में रहेगी।',
    'wk.title': '{d} वाला हफ़्ता', 'wk.met': 'कक्षा कितने दिन लगी', 'wk.present': 'औसत हाज़िरी', 'wk.shows': 'दिखाए गए पेज',
    'wk.quizzes': 'क्विज़', 'wk.score': 'क्विज़ का औसत स्कोर', 'wk.lessons': 'दिखाए गए अध्याय', 'wk.none': 'इस हफ़्ते कोई नहीं।',
    'wk.note': 'प्रधानाध्यापक के लिए सिर्फ़ कक्षा के कुल आँकड़े। किसी छात्र या शिक्षक का नाम नहीं है।', 'wk.csv': 'डाउनलोड (CSV)', 'wk.print': 'छापें',
    'wk.day': 'दिन', 'wk.days': 'दिन के हिसाब से', 'wk.prev': 'पिछला हफ़्ता', 'wk.next': 'अगला हफ़्ता', 'wk.dash': '–',
    'downloaded': 'डाउनलोड में सहेजी गई: {f}', 'failed': 'यह नहीं हुआ। फिर से कोशिश करें।',
  },
});

const $ = id => document.getElementById(id);
const main = $('main');
const S = {
  ov: null, tab: location.hash.slice(1) || 'show', selected: new Set(),
  books: null, show: { mode: 'book', cls: null, book: null, chapter: null },
  quizzes: null, editing: null, live: null, lastRun: null, whoOpen: false,
  reg: null, regDate: null, editingRoster: false, week: null, weekRef: null,
};
const TABS = ['show', 'lock', 'quiz', 'register', 'week'];
if (!TABS.includes(S.tab)) S.tab = 'show';

const fail = e => {
  if (e?.status === 401) { forget(); showConnect('connect.lost'); return; }
  toast({ kind: 'error', title: e?.status ? t('failed') : t('offline') });
};

function showConnect(key) {
  $('app').hidden = true;
  $('connect').hidden = false;
  $('connect-body').textContent = t(key || 'connect.body');
  $('connect-body').dataset.i18n = key || 'connect.body';
}

function langButtons() {
  for (const b of [$('lang'), $('connect-lang')]) b.textContent = t('lang');
  $('seats').setAttribute('aria-label', t('seats.label'));
  document.querySelectorAll('.c-tab').forEach(b => {
    const icons = { show: 'show', lock: 'lock', quiz: 'quiz', register: 'register', week: 'week' };
    b.innerHTML = `${cicon(icons[b.dataset.tab])}<span>${esc(t('tab.' + b.dataset.tab))}</span>`;
    b.toggleAttribute('aria-current', false);
    if (b.dataset.tab === S.tab) b.setAttribute('aria-current', 'page');
  });
}
for (const b of [$('lang'), $('connect-lang')]) b.addEventListener('click', () => setLang(getLang() === 'en' ? 'hi' : 'en'));
onLang(() => { langButtons(); renderBoard(); render(); });

/* ---------- the board ---------- */

function renderBoard() {
  const ov = S.ov;
  if (!ov) return;
  $('cls').textContent = ov.class_name;
  const on = ov.seats.filter(s => s.online).length;
  $('sub').textContent = t('seats.online', { on, n: ov.seats.length });
  for (const id of [...S.selected]) if (!ov.seats.some(s => s.id === id)) S.selected.delete(id);
  renderSeats($('seats'), ov.seats, { selected: S.selected, quizQuestions: ov.quiz ? ov.quiz.questions : 0 });
  const p = $('pairing');
  p.hidden = !ov.pairing.open;
  if (ov.pairing.open) p.innerHTML = `<span>${esc(t('pair.code'))}</span><b>${esc(ov.pairing.code.replace(/(\d{3})(\d{3})/, '$1 $2'))}</b>`;
}

$('seats').addEventListener('click', e => {
  const b = e.target.closest('.c-seat');
  if (!b) return;
  const id = b.dataset.id;
  if (S.selected.has(id)) S.selected.delete(id); else S.selected.add(id);
  renderBoard();
  renderTarget();
  renderLockButton();
});

async function refresh() {
  try {
    S.ov = await call('GET', '/classroom/api/remote/overview');
    renderBoard();
    if (S.tab === 'lock') { renderLockCount(); renderLockButton(); }
  } catch (e) { if (e?.status === 401) fail(e); }
}

/* ---------- tabs ---------- */

$('tabs').addEventListener('click', e => {
  const b = e.target.closest('[data-tab]');
  if (!b) return;
  // Desks chosen for one action don't carry over to the next tab: each tab starts with every computer.
  if (b.dataset.tab !== S.tab && S.selected.size) { S.selected.clear(); renderBoard(); }
  S.tab = b.dataset.tab;
  history.replaceState(null, '', '#' + S.tab);
  langButtons();
  render(true);
});

function render(fresh = false) {
  ({ show: renderShow, lock: renderLock, quiz: renderQuiz, register: renderRegister, week: renderWeek })[S.tab](fresh);
}

function targetHTML() {
  const n = S.selected.size;
  const total = S.ov ? S.ov.seats.length : 0;
  return `<div class="c-target" id="target"><span>${cicon('seat')}</span><strong>${esc(n === 1 ? t('target.one') : n ? t('target.some', { n }) : t('target.all', { n: total }))}</strong>
    ${n ? `<button class="k-btn k-btn--quiet" type="button" data-act="clear">${esc(t('target.clear'))}</button>` : ''}</div>
    ${n ? '' : `<p class="c-note" id="target-hint">${esc(t('target.hint'))}</p>`}`;
}
function renderTarget() {
  const el = $('target');
  if (!el) return;
  const hint = $('target-hint');
  hint?.remove();
  el.outerHTML = targetHTML();
}
const targets = () => [...S.selected];
main.addEventListener('click', e => {
  if (e.target.closest('[data-act="clear"]')) { S.selected.clear(); renderBoard(); renderTarget(); renderLockButton(); }
});

/* ---------- Show ---------- */

async function renderShow() {
  const sh = S.show;
  let body = '';
  if (sh.mode === 'book') {
    if (!S.books) {
      try { S.books = (await call('GET', '/classroom/api/remote/books')).classes; } catch (e) { fail(e); S.books = []; }
    }
    if (!S.books.length) body = `<p class="c-note">${esc(t('show.nobooks'))}</p>`;
    else if (sh.chapter) {
      const c = sh.chapter;
      body = `<div class="c-crumbs"><button class="k-btn k-btn--quiet" type="button" data-show="back-chapters">${esc(t('show.back'))}</button></div>
        <h2 class="c-h">${esc(sh.book.title)}</h2>
        <p>${esc(chapterLabel(c))}</p>
        <div class="c-stack">
          <label class="k-field"><span class="k-field-label">${esc(t('show.page'))}</span>
            <input class="k-input" id="page" type="number" inputmode="numeric" min="1" value="1" style="max-width:8rem"></label>
          <button class="k-btn k-btn--primary c-big" type="button" data-show="go-book">${cicon('show')}${esc(t('show.go'))}</button>
        </div>`;
    } else if (sh.book) {
      body = `<div class="c-crumbs"><button class="k-btn k-btn--quiet" type="button" data-show="back-books">${esc(t('show.back'))}</button></div>
        <h2 class="c-h">${esc(sh.book.title)}</h2>
        <ul class="c-list">${sh.book.chapters.map((c, i) => `<li><button class="c-item" type="button" data-chapter="${i}">
          <span class="c-item-main"><span class="c-item-title">${esc(chapterLabel(c))}</span></span>${cicon('show')}</button></li>`).join('')}</ul>`;
    } else {
      const cls = sh.cls ?? S.books[0].cls;
      const group = S.books.find(b => b.cls === cls) || S.books[0];
      body = `<div class="k-seg" role="radiogroup" aria-label="${esc(t('show.pickclass'))}">${S.books.map(b =>
        `<button type="button" role="radio" aria-checked="${b.cls === group.cls}" data-cls="${b.cls}">${esc(t('show.class', { n: b.cls }))}</button>`).join('')}</div>
        <ul class="c-list" style="margin-top:var(--k-s4)">${group.books.map((b, i) => `<li><button class="c-item" type="button" data-book="${i}">
          ${cicon('book')}<span class="c-item-main"><span class="c-item-title">${esc(b.title)}</span><span class="c-item-sub">${esc(b.subject)}</span></span></button></li>`).join('')}</ul>`;
    }
  } else {
    body = `<div class="c-stack">
      <label class="k-field"><span class="k-field-label">${esc(t('show.url'))}</span>
        <input class="k-input" id="url" type="url" inputmode="url" autocomplete="off" spellcheck="false" placeholder="https://"></label>
      <label class="k-field"><span class="k-field-label">${esc(t('show.title'))}</span><input class="k-input" id="url-title" autocomplete="off"></label>
      <button class="k-btn k-btn--primary c-big" type="button" data-show="go-url">${cicon('show')}${esc(t('show.go'))}</button>
      <h2 class="c-h">${esc(t('show.quick'))}</h2>
      <div class="c-row-actions">${[['/books/', 'show.q.books'], ['/coding/', 'show.q.coding'], ['/wiki/', 'show.q.wiki'], ['/', 'show.q.home']]
        .map(([u, k]) => `<button class="k-chip" type="button" data-quick="${u}" data-title="${esc(t(k))}">${esc(t(k))}</button>`).join('')}</div>
    </div>`;
  }
  main.innerHTML = `${targetHTML()}
    <div class="k-seg" role="radiogroup" style="margin-bottom:var(--k-s4)">
      <button type="button" role="radio" aria-checked="${sh.mode === 'book'}" data-mode="book">${esc(t('show.book'))}</button>
      <button type="button" role="radio" aria-checked="${sh.mode === 'web'}" data-mode="web">${esc(t('show.web'))}</button>
    </div>${body}`;
}

function chapterLabel(c) {
  const n = typeof c.chapter === 'number' ? t('show.chapter', { n: c.chapter }) : String(c.chapter ?? '');
  return c.title ? `${n}: ${c.title}` : n;
}

async function sendShow(kind, url, title) {
  try {
    const r = await call('POST', '/classroom/api/remote/show', { kind, url, title, targets: targets() });
    toast({ title: tn('show.sent', r.sent), timeout: 3000 });
    refresh();
  } catch (e) {
    if (e?.code === 'bad_url') toast({ kind: 'error', title: t('show.bad') }); else fail(e);
  }
}

main.addEventListener('click', e => {
  if (S.tab !== 'show') return;
  const sh = S.show;
  const m = e.target.closest('[data-mode]');
  if (m) { sh.mode = m.dataset.mode; renderShow(); return; }
  const c = e.target.closest('[data-cls]');
  if (c) { sh.cls = +c.dataset.cls; renderShow(); return; }
  const b = e.target.closest('[data-book]');
  if (b) {
    const group = S.books.find(x => x.cls === (sh.cls ?? S.books[0].cls)) || S.books[0];
    sh.book = group.books[+b.dataset.book]; renderShow(); return;
  }
  const ch = e.target.closest('[data-chapter]');
  if (ch) { sh.chapter = sh.book.chapters[+ch.dataset.chapter]; renderShow(); return; }
  const q = e.target.closest('[data-quick]');
  if (q) { sendShow('url', q.dataset.quick, q.dataset.title); return; }
  const a = e.target.closest('[data-show]')?.dataset.show;
  if (a === 'back-books') { sh.book = null; renderShow(); }
  if (a === 'back-chapters') { sh.chapter = null; renderShow(); }
  if (a === 'go-book') {
    const page = Math.max(1, parseInt($('page').value, 10) || 1);
    const url = sh.chapter.url.replace(/([?&])p=\d+/, `$1p=${page}`);
    sendShow('book', url, `${sh.book.title}, ${chapterLabel(sh.chapter)}`);
  }
  if (a === 'go-url') {
    let u = $('url').value.trim();
    if (u && !/^(https?:\/\/|\/)/i.test(u)) u = 'https://' + u;
    sendShow('url', u, $('url-title').value.trim() || u);
  }
});

/* ---------- Lock ---------- */

function renderLock() {
  main.innerHTML = `${targetHTML()}
    <div class="c-stack">
      <label class="k-field"><span class="k-field-label">${esc(t('lock.message'))}</span>
        <textarea class="k-input" id="lock-msg" rows="2" maxlength="160">${esc(localStorage.getItem('khoj.classroom.lockmsg') ?? t('lock.p1'))}</textarea></label>
      <div class="c-row-actions">${['lock.p1', 'lock.p2', 'lock.p3'].map(k => `<button class="k-chip" type="button" data-preset="${esc(t(k))}">${esc(t(k))}</button>`).join('')}</div>
      <div class="c-stack">
        <button class="k-btn k-btn--primary c-big" type="button" data-lock="on">${lockLabel()}</button>
        <button class="k-btn c-big" type="button" data-lock="off">${cicon('unlock')}${esc(t('lock.off'))}</button>
      </div>
      <p class="c-note" id="lock-count" aria-live="polite"></p>
    </div>`;
  renderLockCount();
}
/** The lock button says which computers it locks. */
function lockLabel() {
  const n = S.selected.size;
  const total = S.ov ? S.ov.seats.length : 0;
  const k = n === 1 ? t('lock.go.one') : n ? t('lock.go.some', { n }) : total ? t('lock.go.all', { n: total }) : t('lock.go');
  return `${cicon('lock')}${esc(k)}`;
}
function renderLockButton() {
  const b = S.tab === 'lock' && main.querySelector('[data-lock="on"]');
  if (b) b.innerHTML = lockLabel();
}
function renderLockCount() {
  const el = $('lock-count');
  if (el && S.ov) el.textContent = tn('lock.count', S.ov.seats.filter(s => s.lock_wanted).length);
}
main.addEventListener('click', async e => {
  if (S.tab !== 'lock') return;
  const p = e.target.closest('[data-preset]');
  if (p) { $('lock-msg').value = p.dataset.preset; return; }
  const l = e.target.closest('[data-lock]')?.dataset.lock;
  if (!l) return;
  try {
    if (l === 'on') {
      const message = $('lock-msg').value.trim();
      localStorage.setItem('khoj.classroom.lockmsg', message);
      const r = await call('POST', '/classroom/api/remote/lock', { message, targets: targets() });
      toast({ title: tn('lock.done', r.sent), timeout: 3000 });
    } else {
      const r = await call('POST', '/classroom/api/remote/unlock', { targets: targets() });
      toast({ title: tn('lock.undone', r.sent), timeout: 3000 });
    }
    await refresh();
  } catch (err) { fail(err); }
});

/* ---------- Quiz ---------- */

const qTitle = q => (getLang() === 'hi' && q.title_hi) || q.title;
const qText = q => (getLang() === 'hi' && q.text_hi) || q.text || q.text_hi;
const oText = o => (getLang() === 'hi' && o.text_hi) || o.text || o.text_hi;

async function renderQuiz(fresh) {
  if (S.editing) { renderEditor(); return; }
  if (S.ov?.quiz || S.live?.active) { await renderLive(); return; }
  if (S.lastRun) { renderRun(S.lastRun); return; }
  if (fresh || !S.quizzes) {
    try {
      const [q, r] = await Promise.all([call('GET', '/classroom/api/remote/quizzes'), call('GET', '/classroom/api/remote/runs')]);
      S.quizzes = q; S.runs = r.runs;
    } catch (e) { fail(e); return; }
  }
  const item = (q, saved) => `<li class="c-reg-row" style="flex-wrap:wrap">
      <span class="c-item-main"><span class="c-item-title">${esc(qTitle(q))}</span><span class="c-item-sub">${esc(t('quiz.n', { n: q.questions.length }))}</span></span>
      <span class="c-row-actions">
        <button class="k-btn k-btn--primary" type="button" data-start="${esc(q.id)}">${cicon('play')}${esc(t('quiz.start'))}</button>
        <button class="k-btn k-btn--icon" type="button" data-print="${esc(q.id)}" aria-label="${esc(t('quiz.print'))}">${cicon('print')}</button>
        <button class="k-btn k-btn--icon" type="button" data-edit="${esc(q.id)}" aria-label="${esc(saved ? t('quiz.edit') : t('quiz.copy'))}">${cicon('edit')}</button>
        ${saved ? `<button class="k-btn k-btn--icon" type="button" data-delete="${esc(q.id)}" aria-label="${esc(t('quiz.delete'))}">${cicon('trash')}</button>` : ''}
      </span></li>`;
  main.innerHTML = `<button class="k-btn c-big" type="button" data-new>${cicon('plus')}${esc(t('quiz.new'))}</button>
    <h2 class="c-h">${esc(t('quiz.mine'))}</h2>
    ${S.quizzes.saved.length ? `<ul class="c-list">${S.quizzes.saved.map(q => item(q, true)).join('')}</ul>` : `<p class="c-note">${esc(t('quiz.none'))}</p>`}
    <h2 class="c-h">${esc(t('quiz.bank'))}</h2>
    <ul class="c-list">${S.quizzes.bank.map(q => item(q, false)).join('')}</ul>
    ${S.runs?.length ? `<h2 class="c-h">${esc(t('quiz.past'))}</h2><ul class="c-list">${S.runs.map((r, i) => `<li><button class="c-item" type="button" data-run="${i}">
      <span class="c-item-main"><span class="c-item-title">${esc(r.title)}</span><span class="c-item-sub">${esc(formatDate(new Date(r.ended)))}, ${esc(t('quiz.avg', { p: r.avg_pct }))}</span></span></button></li>`).join('')}</ul>` : ''}`;
}

function bars(q, total) {
  const kinds = q.kind === 'num'
    ? [['right', t('quiz.right.n'), true], ['wrong', t('quiz.wrong.n'), false]]
    : (q.options || []).map((o, i) => [String(i), oText(o), String(i) === q.answer]);
  return kinds.map(([k, label, right]) => {
    const n = q.counts?.[k] || 0;
    const w = total ? Math.round(100 * n / total) : 0;
    return `<div class="c-opt"><span class="c-opt-label${right ? ' is-right' : ''}">${right ? '✓ ' : ''}${esc(label)}</span>
      <span class="c-track${right ? ' is-right' : ''}"><span style="--w:${w}%"></span></span><span class="c-opt-n">${n}</span></div>`;
  }).join('');
}

function questionsHTML(qs) {
  return qs.map((q, i) => `<div class="c-q"><p class="c-q-text">${i + 1}. ${esc(qText(q))}</p>
    ${bars(q, q.answered)}<p class="c-note">${esc(t('quiz.answers', { n: q.answered }))}, ${esc(t('quiz.right', { n: q.correct }))}</p></div>`).join('');
}

function whoHTML(rs, n) {
  if (!rs.length) return `<p class="c-note">${esc(t('quiz.nobody'))}</p>`;
  return `<ul class="c-who">${rs.map(r => `<li>${esc(r.students?.length ? r.students.join(', ') : r.name)} <b>${esc(t('quiz.score', { c: r.correct, n }))}</b></li>`).join('')}</ul>`;
}

async function renderLive() {
  try { S.live = await call('GET', '/classroom/api/remote/quiz/live'); } catch (e) { fail(e); return; }
  if (S.tab !== 'quiz' || S.editing) return;
  const L = S.live;
  if (!L.active) { S.ov && (S.ov.quiz = null); if (L.last) { S.lastRun = L.last; renderRun(L.last); } else renderQuiz(true); return; }
  const n = L.questions.length;
  const a = L.respondents.reduce((k, r) => k + Math.max(1, r.students?.length || 0), 0); // a shared PC answers for each student at it
  const of = S.ov?.roster_count || 0;
  // Who answered is one line; the names open only when the teacher asks, so the questions stay near the top.
  const who = `<div class="c-whohead"><p class="c-whocount">${esc(of ? t('quiz.answered', { a, n: of }) : t('quiz.answered.n', { a }))}</p>
      ${a ? `<button class="k-btn k-btn--quiet" type="button" data-who aria-expanded="${S.whoOpen}">${esc(S.whoOpen ? t('quiz.hideall') : t('quiz.showall'))}</button>` : ''}</div>
    ${S.whoOpen && a ? whoHTML(L.respondents, n) : ''}`;
  main.innerHTML = `<h2 class="c-h">${esc(L.title_hi && getLang() === 'hi' ? L.title_hi : L.title)}</h2>
    <div class="k-card c-stack" style="padding:var(--k-s4)"><p class="c-note" style="margin:0">${esc(t('quiz.join', { url: L.join_url }))}</p>
      <span class="c-code">${esc(L.join_code)}</span></div>
    <h2 class="c-h">${esc(t('quiz.who'))}</h2>${who}
    ${questionsHTML(L.questions)}
    <div class="c-endbar"><button class="k-btn k-btn--danger c-big" type="button" data-end>${cicon('stop')}${esc(t('quiz.end'))}</button></div>`;
}

function renderRun(r) {
  main.innerHTML = `<h2 class="c-h">${esc(t('quiz.result'))}: ${esc(r.title)}</h2>
    <p class="c-count">${esc(t('quiz.avg', { p: r.avg_pct }))}</p>
    <h2 class="c-h">${esc(t('quiz.scores'))}</h2>${whoHTML(r.scores || [], r.questions)}
    ${questionsHTML(r.per_question || [])}
    <p style="margin-top:var(--k-s5)" class="c-row-actions"><button class="k-btn c-big" type="button" data-back>${esc(t('quiz.back'))}</button></p>`;
}

function findQuiz(id) { return [...S.quizzes.saved, ...S.quizzes.bank].find(q => q.id === id); }

main.addEventListener('click', async e => {
  if (S.tab !== 'quiz' || S.editing) return;
  const el = e.target.closest('[data-start],[data-print],[data-edit],[data-delete],[data-new],[data-end],[data-back],[data-run],[data-who]');
  if (!el) return;
  const d = el.dataset;
  try {
    if ('start' in d) {
      await call('POST', '/classroom/api/remote/quiz/start', { id: d.start });
      S.lastRun = null;
      toast({ title: t('quiz.started'), timeout: 2500 });
      await refresh();
      renderQuiz();
    } else if ('print' in d) {
      location.assign('/classroom/print/?id=' + encodeURIComponent(d.print));
    } else if ('edit' in d) {
      const q = JSON.parse(JSON.stringify(findQuiz(d.edit)));
      if (q.bank) { delete q.id; q.bank = false; }
      S.editing = q; renderEditor();
    } else if ('delete' in d) {
      if (await confirm({ title: t('quiz.delete.q'), danger: true, ok: t('quiz.delete') })) {
        await call('POST', '/classroom/api/remote/quiz/delete', { id: d.delete });
        renderQuiz(true);
      }
    } else if ('new' in d) {
      S.editing = { title: '', questions: [blankQ('mcq')] }; renderEditor();
    } else if ('end' in d) {
      if (await confirm({ title: t('quiz.end.q'), body: t('quiz.end.body'), ok: t('quiz.end'), danger: true })) {
        S.lastRun = await call('POST', '/classroom/api/remote/quiz/end', {});
        S.live = null;
        await refresh();
        renderRun(S.lastRun);
      }
    } else if ('back' in d) {
      S.lastRun = null; S.live = null; renderQuiz(true);
    } else if ('who' in d) {
      S.whoOpen = !S.whoOpen; renderLive();
    } else if ('run' in d) {
      S.lastRun = S.runs[+d.run]; renderRun(S.lastRun);
    }
  } catch (err) { fail(err); }
});

/* Quiz editor */

const blankQ = kind => ({ kind, text: '', options: kind === 'mcq' ? [{ text: '' }, { text: '' }, { text: '' }] : [], answer: kind === 'tf' ? '0' : kind === 'mcq' ? '0' : '' });

function renderEditor() {
  const q = S.editing;
  main.innerHTML = `<div class="c-stack">
    <label class="k-field"><span class="k-field-label">${esc(t('ed.title'))}</span><input class="k-input" data-f="title" value="${esc(q.title)}" maxlength="120"></label>
    ${q.questions.map((x, i) => `<section class="c-qedit" data-q="${i}">
      <div class="c-qedit-head"><div class="k-seg" role="radiogroup" aria-label="${esc(t('ed.q', { n: i + 1 }))}">
        ${['mcq', 'tf', 'num'].map(k => `<button type="button" role="radio" aria-checked="${x.kind === k}" data-kind="${k}">${esc(t('ed.' + k))}</button>`).join('')}</div>
        <button class="k-btn k-btn--icon k-btn--quiet" type="button" data-rmq aria-label="${esc(t('ed.remove'))}">${cicon('trash')}</button></div>
      <label class="k-field"><span class="k-field-label">${esc(t('ed.q', { n: i + 1 }))}</span>
        <textarea class="k-input" rows="2" data-f="text" maxlength="500">${esc(x.text || x.text_hi || '')}</textarea></label>
      ${x.kind === 'mcq' ? `<fieldset style="border:0;padding:0;margin:0" class="c-stack"><legend class="k-field-label">${esc(t('ed.right'))}</legend>
        ${x.options.map((o, j) => `<div class="c-optedit"><input type="radio" name="right-${i}" value="${j}" ${String(j) === x.answer ? 'checked' : ''} aria-label="${esc(t('ed.right'))} ${j + 1}">
          <input class="k-input" data-opt="${j}" value="${esc(o.text || o.text_hi || '')}" placeholder="${esc(t('ed.opt', { n: j + 1 }))}" maxlength="200">
          ${x.options.length > 2 ? `<button class="k-btn k-btn--icon k-btn--quiet" type="button" data-rmopt="${j}" aria-label="${esc(t('quiz.delete'))}">${cicon('trash')}</button>` : ''}</div>`).join('')}
        ${x.options.length < 6 ? `<button class="k-btn k-btn--quiet" type="button" data-addopt>${cicon('plus')}${esc(t('ed.addopt'))}</button>` : ''}</fieldset>` : ''}
      ${x.kind === 'tf' ? `<div class="k-seg" role="radiogroup" aria-label="${esc(t('ed.right'))}">
        <button type="button" role="radio" aria-checked="${x.answer === '0'}" data-tf="0">${esc(t('ed.true'))}</button>
        <button type="button" role="radio" aria-checked="${x.answer === '1'}" data-tf="1">${esc(t('ed.false'))}</button></div>` : ''}
      ${x.kind === 'num' ? `<label class="k-field"><span class="k-field-label">${esc(t('ed.number'))}</span>
        <input class="k-input" data-f="answer" inputmode="decimal" value="${esc(x.answer)}" style="max-width:10rem"></label>` : ''}
    </section>`).join('')}
    <button class="k-btn" type="button" data-addq>${cicon('plus')}${esc(t('ed.addq'))}</button>
    <div class="c-split"><button class="k-btn" type="button" data-cancel>${esc(t('ed.cancel'))}</button>
      <button class="k-btn k-btn--primary" type="button" data-save>${esc(t('ed.save'))}</button></div></div>`;
}

// Keep typed text in the model as the teacher types.
main.addEventListener('input', e => {
  if (!S.editing) return;
  const q = S.editing;
  const sec = e.target.closest('[data-q]');
  if (e.target.dataset.f === 'title') q.title = e.target.value;
  if (!sec) return;
  const x = q.questions[+sec.dataset.q];
  if (e.target.dataset.f === 'text') { x.text = e.target.value; delete x.text_hi; }
  if (e.target.dataset.f === 'answer') x.answer = e.target.value;
  if (e.target.dataset.opt) { x.options[+e.target.dataset.opt] = { text: e.target.value }; }
  if (e.target.type === 'radio') x.answer = e.target.value;
});

main.addEventListener('click', async e => {
  if (!S.editing || S.tab !== 'quiz') return;
  const q = S.editing;
  const sec = e.target.closest('[data-q]');
  const x = sec ? q.questions[+sec.dataset.q] : null;
  const el = e.target.closest('button');
  if (!el) return;
  const d = el.dataset;
  if (x && d.kind) { Object.assign(x, blankQ(d.kind), { text: x.text }); renderEditor(); }
  else if (x && 'rmq' in d) { q.questions.splice(+sec.dataset.q, 1); if (!q.questions.length) q.questions.push(blankQ('mcq')); renderEditor(); }
  else if (x && 'addopt' in d) { x.options.push({ text: '' }); renderEditor(); }
  else if (x && d.rmopt) { x.options.splice(+d.rmopt, 1); if (+x.answer >= x.options.length) x.answer = '0'; renderEditor(); }
  else if (x && d.tf) { x.answer = d.tf; renderEditor(); }
  else if ('addq' in d) { q.questions.push(blankQ(q.questions.at(-1)?.kind || 'mcq')); renderEditor(); main.querySelector('[data-q]:last-of-type textarea')?.focus(); }
  else if ('cancel' in d) { S.editing = null; renderQuiz(); }
  else if ('save' in d) {
    try {
      await call('POST', '/classroom/api/remote/quiz/save', q);
      S.editing = null;
      toast({ title: t('ed.saved'), timeout: 2500 });
      renderQuiz(true);
    } catch (err) {
      if (err?.code === 'bad_quiz') {
        const n = /_(\d+)$/.exec(err.field || '')?.[1];
        toast({ kind: 'error', title: n ? t('ed.bad', { n }) : err.field === 'title' ? t('ed.badtitle') : t('failed') });
      } else fail(err);
    }
  }
});

/* ---------- Register ---------- */

const isoDay = d => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
const parseDay = s => { const [y, m, d] = s.split('-').map(Number); return new Date(y, m - 1, d); };

async function renderRegister() {
  try {
    S.reg = await call('GET', '/classroom/api/remote/register' + (S.regDate ? '?date=' + S.regDate : ''));
  } catch (e) { fail(e); return; }
  const R = S.reg;
  if (!R.total || S.editingRoster) { renderRosterEditor(); return; }
  const isToday = R.date === R.today;
  const day = parseDay(R.date);
  main.innerHTML = `<div class="c-board-head" style="margin-bottom:var(--k-s3)">
      <button class="k-btn k-btn--icon" type="button" data-day="-1" aria-label="${esc(t('reg.prev'))}"><svg class="k-icon" aria-hidden="true"><use href="/shared/icons.svg#chevron-left"></use></svg></button>
      <h2 class="c-h" style="margin:0;flex:1;text-align:center">${esc(isToday ? t('reg.today') : formatDate(day))}</h2>
      <button class="k-btn k-btn--icon" type="button" data-day="1" ${isToday ? 'disabled' : ''} aria-label="${esc(t('reg.next'))}"><svg class="k-icon" aria-hidden="true"><use href="/shared/icons.svg#chevron-right"></use></svg></button></div>
    <p><span class="c-count" id="reg-count">${R.present}</span> ${esc(t('reg.of', { n: R.total }))} ${esc(t('reg.present'))}</p>
    ${R.present < R.total ? `<button class="k-btn c-big c-reg-all" type="button" data-all>${cicon('register')}${esc(t('reg.all'))}</button>` : ''}
    <ul class="c-list">${R.students.map(s => `<li class="c-reg-row"><span class="c-reg-roll">${esc(s.roll)}</span>
      <span class="c-reg-name">${esc(s.name)}<span class="c-reg-how">${s.mark ? esc(t('reg.yours')) : s.seen ? esc(t('reg.seen')) : ''}</span></span>
      <button class="c-mark" type="button" data-mark="${esc(s.id)}" data-present="${s.present}" aria-pressed="${s.present}">${esc(s.present ? t('reg.p') : t('reg.a'))}</button></li>`).join('')}</ul>
    <div class="c-stack" style="margin-top:var(--k-s5)">
      <button class="k-btn" type="button" data-csv>${cicon('download')}${esc(t('reg.csv'))}</button>
      <button class="k-btn k-btn--quiet" type="button" data-roster>${cicon('edit')}${esc(t('reg.edit'))}</button></div>`;
}

function renderRosterEditor() {
  const list = (S.reg?.students || []).map(s => (s.roll ? `${s.roll}, ` : '') + s.name).join('\n');
  main.innerHTML = `${S.reg?.total ? '' : `<div class="c-empty" style="padding-top:var(--k-s3)">${cicon('register')}<h2 class="c-h">${esc(t('reg.empty'))}</h2></div>`}
    <div class="c-stack"><p class="c-note">${esc(t('reg.empty.body'))}</p>
    <label class="k-field"><span class="k-field-label">${esc(t('reg.list'))}</span>
      <textarea class="k-input" id="roster" rows="12" spellcheck="false">${esc(list)}</textarea></label>
    <div class="c-split">${S.reg?.total ? `<button class="k-btn" type="button" data-roster-cancel>${esc(t('ed.cancel'))}</button>` : '<span></span>'}
      <button class="k-btn k-btn--primary" type="button" data-roster-save>${esc(t('reg.save'))}</button></div></div>`;
}

/** A toast with an Undo button (the shared toast only links to pages, so the button is added here). */
function undoToast(title, undo) {
  const remove = toast({ title, timeout: 10000 });
  const box = document.querySelector('.k-toasts')?.lastElementChild?.querySelector('div');
  if (!box) return;
  const b = document.createElement('button');
  b.type = 'button';
  b.className = 'k-btn k-toast-action';
  b.dataset.undo = '';
  b.textContent = t('reg.undo');
  b.addEventListener('click', async () => {
    b.disabled = true;
    try { await undo(); remove(); } catch (err) { b.disabled = false; fail(err); }
  });
  box.append(b);
}

main.addEventListener('click', async e => {
  if (S.tab !== 'register') return;
  const el = e.target.closest('button');
  if (!el) return;
  const d = el.dataset;
  try {
    if (d.day) {
      const day = parseDay(S.reg.date);
      day.setDate(day.getDate() + +d.day);
      S.regDate = isoDay(day) >= S.reg.today ? null : isoDay(day);
      renderRegister();
    } else if (d.mark) {
      const now = el.dataset.present === 'true';
      const r = await call('POST', '/classroom/api/remote/register', { date: S.reg.date, id: d.mark, mark: now ? 'A' : 'P' });
      el.dataset.present = r.present; el.setAttribute('aria-pressed', r.present);
      el.textContent = r.present ? t('reg.p') : t('reg.a');
      el.closest('li').querySelector('.c-reg-how').textContent = t('reg.yours');
      if (r.present !== now) { const c = $('reg-count'); c.textContent = +c.textContent + (r.present ? 1 : -1); }
    } else if ('all' in d) {
      const date = S.reg.date;
      const r = await call('POST', '/classroom/api/remote/register/all', { date });
      await renderRegister();
      const marks = r.previous || {};
      if (Object.keys(marks).length) undoToast(t('reg.all.done'), async () => {
        await call('POST', '/classroom/api/remote/register/restore', { date, marks });
        toast({ title: t('reg.undone'), timeout: 2500 });
        if (S.tab === 'register') renderRegister();
      });
    } else if ('csv' in d) {
      const f = await download('/classroom/api/remote/register.csv?month=' + S.reg.date.slice(0, 7), 'register.csv');
      toast({ title: t('downloaded', { f }), timeout: 3000 });
    } else if ('roster' in d) { S.editingRoster = true; renderRosterEditor(); }
    else if ('rosterCancel' in d) { S.editingRoster = false; renderRegister(); }
    else if ('rosterSave' in d) {
      // Match each line to a student already on the list (roll number first, then name) so a renamed student
      // keeps their attendance. The server matches the same way for lines sent without an ID.
      const before = S.reg?.students || [];
      const taken = new Set();
      const lines = $('roster').value.split('\n').map(l => l.trim()).filter(Boolean).map(l => {
        const m = /^([0-9A-Za-z-]{1,12})\s*[,.)\t]\s*(.+)$/.exec(l);
        return { roll: m ? m[1] : '', name: (m ? m[2] : l).trim() };
      });
      const pick = f => { const o = before.find(s => !taken.has(s.id) && f(s)); if (o) taken.add(o.id); return o?.id || ''; };
      for (const x of lines) x.id = x.roll ? pick(s => s.roll === x.roll) : '';
      for (const x of lines) if (!x.id) x.id = pick(s => s.name.toLowerCase() === x.name.toLowerCase());
      const gone = before.filter(s => !taken.has(s.id));
      if (gone.length) {
        const names = gone.map(s => s.name).join(', ');
        const body = gone.length === 1 && getLang() === 'en' ? t('reg.remove.q1', { names }) : t('reg.remove.q', { n: gone.length, names });
        if (!await confirm({ title: t('reg.remove.title'), body, ok: t('reg.save'), danger: true })) return;
      }
      await call('POST', '/classroom/api/remote/roster', { students: lines });
      S.editingRoster = false;
      toast({ title: t('reg.saved'), timeout: 2500 });
      renderRegister();
    }
  } catch (err) { fail(err); }
});

/* ---------- Week (summary for the head teacher) ---------- */

async function renderWeek() {
  try { S.week = await call('GET', '/classroom/api/remote/summary' + (S.weekRef ? '?week=' + S.weekRef : '')); } catch (e) { fail(e); return; }
  const W = S.week;
  const dash = t('wk.dash');
  const pct = v => v == null ? dash : `${v}%`;
  const start = parseDay(W.week_start);
  main.innerHTML = `<div class="c-board-head" style="margin-bottom:var(--k-s3)">
      <button class="k-btn k-btn--icon c-print-hide" type="button" data-wk="-7" aria-label="${esc(t('wk.prev'))}"><svg class="k-icon" aria-hidden="true"><use href="/shared/icons.svg#chevron-left"></use></svg></button>
      <h2 class="c-h" style="margin:0;flex:1;text-align:center">${esc(t('wk.title', { d: formatDate(start, { day: 'numeric', month: 'long' }) }))}</h2>
      <button class="k-btn k-btn--icon c-print-hide" type="button" data-wk="7" aria-label="${esc(t('wk.next'))}"><svg class="k-icon" aria-hidden="true"><use href="/shared/icons.svg#chevron-right"></use></svg></button></div>
    <p class="c-note">${esc(W.class_name)}</p>
    <dl class="c-stats">
      <div class="c-stat"><dt>${esc(t('wk.met'))}</dt><dd>${W.days_met}</dd></div>
      <div class="c-stat"><dt>${esc(t('wk.present'))}</dt><dd>${pct(W.avg_present_pct)}</dd></div>
      <div class="c-stat"><dt>${esc(t('wk.shows'))}</dt><dd>${W.shows}</dd></div>
      <div class="c-stat"><dt>${esc(t('wk.quizzes'))}</dt><dd>${W.quizzes}</dd></div>
      <div class="c-stat" style="grid-column:1/-1"><dt>${esc(t('wk.score'))}</dt><dd>${pct(W.avg_score_pct)}</dd></div>
    </dl>
    <h2 class="c-h">${esc(t('wk.days'))}</h2>
    <table class="c-table"><thead><tr><th>${esc(t('wk.day'))}</th><th>${esc(t('wk.present'))}</th><th>${esc(t('wk.shows'))}</th><th>${esc(t('wk.quizzes'))}</th></tr></thead>
    <tbody>${W.days.map(d => `<tr><td class="${d.met ? '' : 'is-off'}">${esc(formatDate(parseDay(d.date), { weekday: 'short', day: 'numeric' }))}</td>
      <td>${d.met ? pct(d.present_pct) : dash}</td><td>${d.shows || dash}</td><td>${d.quizzes || dash}</td></tr>`).join('')}</tbody></table>
    <h2 class="c-h">${esc(t('wk.lessons'))}</h2>
    ${W.lessons.length ? `<ul class="c-list">${W.lessons.map(l => `<li class="c-reg-row">${esc(l)}</li>`).join('')}</ul>` : `<p class="c-note">${esc(t('wk.none'))}</p>`}
    <p class="c-note">${esc(t('wk.note'))}</p>
    <div class="c-split c-print-hide"><button class="k-btn" type="button" data-wcsv>${cicon('download')}${esc(t('wk.csv'))}</button>
      <button class="k-btn" type="button" data-wprint>${cicon('print')}${esc(t('wk.print'))}</button></div>`;
}

main.addEventListener('click', async e => {
  if (S.tab !== 'week') return;
  const el = e.target.closest('button');
  if (!el) return;
  try {
    if (el.dataset.wk) {
      const d = parseDay(S.week.week_start);
      d.setDate(d.getDate() + +el.dataset.wk);
      S.weekRef = isoDay(d);
      renderWeek();
    } else if ('wcsv' in el.dataset) {
      const f = await download('/classroom/api/remote/summary.csv?week=' + S.week.week_start, 'summary.csv');
      toast({ title: t('downloaded', { f }), timeout: 3000 });
    } else if ('wprint' in el.dataset) window.print();
  } catch (err) { fail(err); }
});

/* ---------- start ---------- */

async function start() {
  langButtons();
  try { await claimFromHash(); } catch (e) {
    showConnect(e?.status ? 'connect.used' : 'connect.body');
    if (!session()) return;
  }
  if (!session()) { showConnect(); return; }
  $('connect').hidden = true;
  $('app').hidden = false;
  await refresh();
  if (!session()) return;
  render(true);
  setInterval(refresh, 3000);
  setInterval(() => { if (S.tab === 'quiz' && !S.editing && (S.ov?.quiz || S.live?.active)) renderLive(); }, 2000);
}
start();
