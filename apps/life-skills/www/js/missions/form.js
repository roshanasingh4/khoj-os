// Mission: fill a scholarship-style application form, read its errors, fix them and keep the application number.
import { t, formatDate } from '/shared/khoj-os.js';
import { h, tx, ic, practiceFrame, looksLikeID } from '../ui.js';

const strings = {
  en: {
    'form.title': 'Fill an application form',
    'form.desc': 'Apply for a practice scholarship. See what happens when something is missing, fix it, and keep your application number.',
    'form.task.empty': 'Press "Apply now" before filling anything',
    'form.tip.empty': 'Websites show red messages for what is missing. Read them.',
    'form.task.fix': 'Fix every error and apply',
    'form.tip.fix': 'Use made-up details. Each message says exactly what to change.',
    'form.task.number': 'Save your application number',
    'form.tip.number': 'Type it in the box on the last page, as if writing it in your notebook.',
    'form.brand': 'Abhyas Scholarship (practice portal)',
    'form.h': 'Scholarship application 2026–27',
    'form.intro': 'Fields marked * are required. Use made-up details: this is practice.',
    'form.idnote': 'Real forms may ask for an ID number. Type a real ID number only on an official website you opened yourself, never on a link someone sent you, and never here.',
    'form.f.name': 'Student\'s full name *', 'form.f.parent': 'Parent or guardian\'s name *',
    'form.f.dob': 'Date of birth *', 'form.f.dob.d': 'Day', 'form.f.dob.m': 'Month', 'form.f.dob.y': 'Year', 'form.f.gender': 'Gender *', 'form.f.class': 'Class *',
    'form.f.school': 'School name *', 'form.f.mobile': 'Mobile number *', 'form.f.mobile.hint': '10 digits, without +91. For practice, make one up.',
    'form.f.email': 'Email (optional)', 'form.f.income': 'Family income per year, in rupees *',
    'form.f.income.hint': 'Digits only, like 120000', 'form.f.marks': 'Marks in your last exam, in percent *',
    'form.f.declare': 'I confirm the details above are correct. *',
    'form.choose': 'Choose…', 'form.g.f': 'Female', 'form.g.m': 'Male', 'form.g.o': 'Other',
    'form.class.n': 'Class {n}',
    'form.apply': 'Apply now',
    'form.summary': 'Fix {n} things before you apply:',
    'form.e.required': 'This is required.',
    'form.e.letters': 'Use letters only (at least 3).',
    'form.e.dob': 'Students aged 10 to 25 can apply. Check the year.',
    'form.e.dob.part': 'Choose the day, the month and the year.',
    'form.e.dob.day': 'That month does not have so many days. Check the day.',
    'form.e.mobile.digits': 'Type digits only, with no spaces or +91.',
    'form.e.mobile.len': 'A mobile number has 10 digits. You typed {n}.',
    'form.e.mobile.start': 'Indian mobile numbers start with 6, 7, 8 or 9.',
    'form.e.email': 'This is not an email address. It looks like name@example.com.',
    'form.e.income': 'Type the amount in digits only. No commas, spaces or ₹.',
    'form.e.marks': 'Type a number from 0 to 100, like 72.5.',
    'form.e.declare': 'Tick the box to confirm.',
    'form.e.id': 'That looks like an ID number. Never type real ID numbers on practice websites.',
    'form.ok.h': 'Application submitted',
    'form.ok.body': 'Your application number is:',
    'form.ok.keep': 'Real portals show this only once. Write it down or take a screenshot. You need it to check your status.',
    'form.ok.type': 'Type your application number to show you saved it',
    'form.ok.check': 'Check',
    'form.ok.right': 'Saved correctly. You can now check your status any time with this number.',
    'form.ok.wrong': 'That does not match. Look at the number again, character by character.',
    'form.q1': 'You press Submit and the page shows red messages. What should you do?',
    'form.q1.a': 'Close the website and try another day',
    'form.q1.b': 'Read each message and fix that field',
    'form.q1.c': 'Fill every box with any text',
    'form.q1.why': 'Error messages tell you exactly which box is wrong and how to fix it.',
    'form.q2': 'A form asks for your mobile number. Which is written the right way?',
    'form.q2.a': 'with +91 and spaces between the digits',
    'form.q2.b': 'ten digits, with no spaces or +91',
    'form.q2.c': 'your name',
    'form.q2.why': 'Most Indian forms want exactly 10 digits, with no country code or spaces.',
    'form.q3': 'After you apply, the page shows an application number. What do you do?',
    'form.q3.a': 'Nothing, the website will remember',
    'form.q3.b': 'Share it on social media',
    'form.q3.c': 'Write it down or take a screenshot',
    'form.q3.why': 'You need the application number to check your status or fix mistakes later.',
  },
  hi: {
    'form.title': 'आवेदन फ़ॉर्म भरें',
    'form.desc': 'एक अभ्यास छात्रवृत्ति के लिए आवेदन करें। देखें कि कुछ छूट जाए तो क्या होता है, उसे ठीक करें, और आवेदन संख्या सँभालकर रखें।',
    'form.task.empty': 'कुछ भरे बिना "आवेदन करें" दबाएँ',
    'form.tip.empty': 'वेबसाइट लाल संदेशों में बताती है कि क्या छूटा है। उन्हें पढ़ें।',
    'form.task.fix': 'हर गलती ठीक करें और आवेदन करें',
    'form.tip.fix': 'अपने मन से कोई भी नाम-नंबर भरें। हर संदेश बताता है कि क्या बदलना है।',
    'form.task.number': 'अपनी आवेदन संख्या सँभालें',
    'form.tip.number': 'आख़िरी पेज पर उसे डिब्बे में लिखें, जैसे कॉपी में लिखते हैं।',
    'form.brand': 'अभ्यास छात्रवृत्ति (अभ्यास पोर्टल)',
    'form.h': 'छात्रवृत्ति आवेदन 2026–27',
    'form.intro': '* वाले खाने ज़रूरी हैं। अपने मन से कोई भी नाम-नंबर भरें: यह अभ्यास है।',
    'form.idnote': 'असली फ़ॉर्म में पहचान संख्या माँगी जा सकती है। असली पहचान संख्या सिर्फ़ उसी सरकारी वेबसाइट पर लिखें जो आपने ख़ुद खोली हो। किसी के भेजे लिंक पर कभी नहीं, और यहाँ कभी नहीं।',
    'form.f.name': 'छात्र का पूरा नाम *', 'form.f.parent': 'माता-पिता या अभिभावक का नाम *',
    'form.f.dob': 'जन्म तिथि *', 'form.f.dob.d': 'दिन', 'form.f.dob.m': 'महीना', 'form.f.dob.y': 'साल', 'form.f.gender': 'लिंग *', 'form.f.class': 'कक्षा *',
    'form.f.school': 'स्कूल का नाम *', 'form.f.mobile': 'मोबाइल नंबर *', 'form.f.mobile.hint': '10 अंक, +91 के बिना। अभ्यास के लिए कोई भी बना लें।',
    'form.f.email': 'ईमेल (ज़रूरी नहीं)', 'form.f.income': 'परिवार की सालाना आय, रुपयों में *',
    'form.f.income.hint': 'सिर्फ़ अंक, जैसे 120000', 'form.f.marks': 'पिछली परीक्षा के अंक, प्रतिशत में *',
    'form.f.declare': 'मैं पुष्टि करता/करती हूँ कि ऊपर की जानकारी सही है। *',
    'form.choose': 'चुनें…', 'form.g.f': 'महिला', 'form.g.m': 'पुरुष', 'form.g.o': 'अन्य',
    'form.class.n': 'कक्षा {n}',
    'form.apply': 'आवेदन करें',
    'form.summary': 'आवेदन से पहले ये {n} चीज़ें ठीक करें:',
    'form.e.required': 'यह भरना ज़रूरी है।',
    'form.e.letters': 'सिर्फ़ अक्षर लिखें (कम से कम 3)।',
    'form.e.dob': '10 से 25 साल के छात्र आवेदन कर सकते हैं। साल जाँचें।',
    'form.e.dob.part': 'दिन, महीना और साल, तीनों चुनें।',
    'form.e.dob.day': 'उस महीने में इतने दिन नहीं होते। दिन जाँचें।',
    'form.e.mobile.digits': 'सिर्फ़ अंक लिखें, बिना स्पेस या +91 के।',
    'form.e.mobile.len': 'मोबाइल नंबर में 10 अंक होते हैं। आपने {n} लिखे।',
    'form.e.mobile.start': 'भारत के मोबाइल नंबर 6, 7, 8 या 9 से शुरू होते हैं।',
    'form.e.email': 'यह ईमेल पता नहीं है। ईमेल ऐसा दिखता है: name@example.com',
    'form.e.income': 'रकम सिर्फ़ अंकों में लिखें। कॉमा, स्पेस या ₹ नहीं।',
    'form.e.marks': '0 से 100 तक की संख्या लिखें, जैसे 72.5',
    'form.e.declare': 'पुष्टि के लिए डिब्बे पर सही का निशान लगाएँ।',
    'form.e.id': 'यह पहचान संख्या जैसा दिखता है। अभ्यास वेबसाइटों पर असली पहचान संख्या कभी न लिखें।',
    'form.ok.h': 'आवेदन जमा हो गया',
    'form.ok.body': 'आपकी आवेदन संख्या है:',
    'form.ok.keep': 'असली पोर्टल यह सिर्फ़ एक बार दिखाते हैं। इसे लिख लें या स्क्रीनशॉट ले लें। स्थिति देखने के लिए यह चाहिए।',
    'form.ok.type': 'दिखाएँ कि आपने आवेदन संख्या सँभाली है: उसे यहाँ लिखें',
    'form.ok.check': 'जाँचें',
    'form.ok.right': 'सही सँभाली। अब इस संख्या से आप कभी भी अपनी स्थिति देख सकते हैं।',
    'form.ok.wrong': 'यह मेल नहीं खाता। संख्या को एक-एक अक्षर करके फिर देखें।',
    'form.q1': 'आपने सबमिट दबाया और पेज पर लाल संदेश आ गए। अब क्या करें?',
    'form.q1.a': 'वेबसाइट बंद करें और किसी और दिन कोशिश करें',
    'form.q1.b': 'हर संदेश पढ़ें और वह खाना ठीक करें',
    'form.q1.c': 'हर डिब्बे में कुछ भी भर दें',
    'form.q1.why': 'गलती के संदेश ठीक-ठीक बताते हैं कि कौन-सा खाना गलत है और कैसे ठीक करें।',
    'form.q2': 'फ़ॉर्म में मोबाइल नंबर माँगा है। सही तरीका कौन-सा है?',
    'form.q2.a': '+91 के साथ, अंकों के बीच स्पेस देकर',
    'form.q2.b': 'दस अंक, बिना स्पेस या +91 के',
    'form.q2.c': 'अपना नाम',
    'form.q2.why': 'ज़्यादातर भारतीय फ़ॉर्म ठीक 10 अंक माँगते हैं, बिना देश कोड या स्पेस के।',
    'form.q3': 'आवेदन के बाद पेज पर आवेदन संख्या दिखती है। आप क्या करेंगे?',
    'form.q3.a': 'कुछ नहीं, वेबसाइट याद रखेगी',
    'form.q3.b': 'सोशल मीडिया पर शेयर करें',
    'form.q3.c': 'लिख लें या स्क्रीनशॉट ले लें',
    'form.q3.why': 'स्थिति देखने या बाद में गलती सुधारने के लिए आवेदन संख्या चाहिए।',
  },
};

const NAME = /^[\p{L}\p{M} .'-]{3,60}$/u;

function validate(v) {
  const e = {};
  const text = ['name', 'parent', 'school', 'email'];
  for (const k of text) if (v[k] && looksLikeID(v[k])) e[k] = 'form.e.id';
  if (!e.name) { if (!v.name.trim()) e.name = 'form.e.required'; else if (!NAME.test(v.name.trim())) e.name = 'form.e.letters'; }
  if (!e.parent) { if (!v.parent.trim()) e.parent = 'form.e.required'; else if (!NAME.test(v.parent.trim())) e.parent = 'form.e.letters'; }
  const [y, mo, d] = v.dob.split('-').map(Number);
  if (!y && !mo && !d) e.dob = 'form.e.required';
  else if (!y || !mo || !d) e.dob = 'form.e.dob.part';
  else if (new Date(y, mo, 0).getDate() < d) e.dob = 'form.e.dob.day';
  else {
    const age = (Date.now() - new Date(y, mo - 1, d).getTime()) / (365.25 * 864e5);
    if (!(age >= 10 && age <= 25)) e.dob = 'form.e.dob';
  }
  if (!v.gender) e.gender = 'form.e.required';
  if (!v.cls) e.cls = 'form.e.required';
  if (!e.school && v.school.trim().length < 3) e.school = 'form.e.required';
  const m = v.mobile.trim();
  if (!m) e.mobile = 'form.e.required';
  else if (!/^\d+$/.test(m)) e.mobile = 'form.e.mobile.digits';
  else if (m.length !== 10) e.mobile = ['form.e.mobile.len', { n: m.length }];
  else if (!/^[6-9]/.test(m)) e.mobile = 'form.e.mobile.start';
  if (!e.email && v.email.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(v.email.trim())) e.email = 'form.e.email';
  if (!v.income.trim()) e.income = 'form.e.required';
  else if (!/^\d{1,8}$/.test(v.income.trim())) e.income = 'form.e.income';
  if (!v.marks.trim()) e.marks = 'form.e.required';
  else if (!/^\d{1,3}(\.\d{1,2})?$/.test(v.marks.trim()) || Number(v.marks) > 100) e.marks = 'form.e.marks';
  if (!v.declare) e.declare = 'form.e.declare';
  return e;
}

function render(stage, api) {
  const fields = {};
  const err = {};
  const field = (id, labelKey, control, hintKey) => {
    control.id = `f-${id}`;
    control.name = id;
    fields[id] = control;
    err[id] = h('p', { class: 'k-field-error', id: `f-${id}-err`, hidden: true });
    const hint = hintKey ? tx(hintKey, 'p', { class: 'k-field-hint', id: `f-${id}-hint` }) : null;
    control.setAttribute('aria-describedby', [hintKey && `f-${id}-hint`, `f-${id}-err`].filter(Boolean).join(' '));
    return h('div', { class: `k-field ls-f-${id}` }, h('label', { class: 'k-field-label', for: control.id }, tx(labelKey)), control, hint, err[id]);
  };
  const input = (type, extra = {}) => h('input', { class: 'k-input', type, autocomplete: 'off', ...extra });
  const select = (opts) => h('select', { class: 'k-input' }, h('option', { value: '', i18n: 'form.choose' }), opts);

  // Date of birth: three lists (day, month, year), so nobody has to guess a mm/dd/yyyy order. Month names follow the language.
  const top = new Date().getFullYear();
  const dobDay = select(Array.from({ length: 31 }, (_, i) => h('option', { value: String(i + 1) }, String(i + 1))));
  const dobMonth = select(Array.from({ length: 12 }, (_, i) => h('option', { value: String(i + 1) }, formatDate(new Date(2000, i, 1), { month: 'long' }))));
  const dobYear = select(Array.from({ length: 36 }, (_, i) => h('option', { value: String(top - i) }, String(top - i))));
  dobMonth.id = 'f-dob-m';
  dobYear.id = 'f-dob-y';
  for (const el of [dobMonth, dobYear]) el.setAttribute('aria-describedby', 'f-dob-err');
  const dobPart = (key, el, forId) => h('div', { class: 'ls-dob-part' },
    h('label', { class: 'ls-dob-label', for: forId }, tx(key)), el);
  const dobField = () => {
    const f = field('dob', 'form.f.dob', dobDay);
    // field() put the day list straight under the main label; put it in the row with the other two instead.
    f.insertBefore(h('div', { class: 'ls-dob' }, dobPart('form.f.dob.d', dobDay, 'f-dob'), dobPart('form.f.dob.m', dobMonth, 'f-dob-m'),
      dobPart('form.f.dob.y', dobYear, 'f-dob-y')), err.dob);
    return f;
  };

  const summary = h('div', { class: 'ls-summary', role: 'alert', hidden: true, tabindex: '-1', 'data-test': 'form-summary' });
  const declare = h('input', { type: 'checkbox', id: 'f-declare' });
  fields.declare = declare;
  err.declare = h('p', { class: 'k-field-error', hidden: true });

  const form = h('form', { class: 'ls-form', novalidate: true, onsubmit: submit },
    tx('form.h', 'h2', { class: 'ls-site-h' }),
    tx('form.intro', 'p', { class: 'ls-site-p' }),
    summary,
    h('div', { class: 'ls-form-grid' },
      field('name', 'form.f.name', input('text')),
      field('parent', 'form.f.parent', input('text')),
      dobField(),
      field('gender', 'form.f.gender', select(['f', 'm', 'o'].map(g => h('option', { value: g, i18n: `form.g.${g}` })))),
      field('cls', 'form.f.class', select([6, 7, 8, 9, 10, 11, 12].map(n => h('option', { value: String(n) }, t('form.class.n', { n }))))),
      field('school', 'form.f.school', input('text')),
      field('mobile', 'form.f.mobile', input('text', { inputmode: 'numeric', maxlength: '14' }), 'form.f.mobile.hint'),
      field('email', 'form.f.email', input('text', { inputmode: 'email' })),
      field('income', 'form.f.income', input('text', { inputmode: 'numeric' }), 'form.f.income.hint'),
      field('marks', 'form.f.marks', input('text', { inputmode: 'decimal' }))),
    h('div', { class: 'ls-idnote' }, ic('shield'), tx('form.idnote')),
    h('label', { class: 'k-check' }, declare, tx('form.f.declare')),
    err.declare,
    h('div', { class: 'ls-form-actions' }, h('button', { class: 'k-btn k-btn--primary ls-site-btn', type: 'submit', 'data-test': 'form-apply' }, tx('form.apply'))));

  const values = () => ({
    name: fields.name.value, parent: fields.parent.value, dob: dobDay.value || dobMonth.value || dobYear.value ? `${dobYear.value}-${dobMonth.value}-${dobDay.value}` : '', gender: fields.gender.value,
    cls: fields.cls.value, school: fields.school.value, mobile: fields.mobile.value, email: fields.email.value,
    income: fields.income.value, marks: fields.marks.value, declare: declare.checked,
  });
  const allEmpty = v => !Object.entries(v).some(([, x]) => x === true || (typeof x === 'string' && x.trim()));

  function show(e) {
    for (const k of Object.keys(fields)) {
      const m = e[k];
      const el = err[k];
      el.hidden = !m;
      el.textContent = m ? (Array.isArray(m) ? t(m[0], m[1]) : t(m)) : '';
      fields[k].setAttribute('aria-invalid', m ? 'true' : 'false');
      if (k === 'dob') for (const el of [dobMonth, dobYear]) el.setAttribute('aria-invalid', m ? 'true' : 'false');
      fields[k].closest('.k-field')?.classList.toggle('is-invalid', Boolean(m));
    }
    const keys = Object.keys(e);
    summary.hidden = !keys.length;
    if (keys.length) {
      summary.replaceChildren(h('p', { class: 'ls-summary-h' }, ic('alert'), t('form.summary', { n: keys.length })),
        h('ul', {}, keys.map(k => {
          const label = (document.querySelector(`label[for="f-${k}"]`)?.textContent || t('form.f.declare')).replace(/\s*\*\s*$/, '');
          return h('li', {}, h('button', { type: 'button', class: 'ls-linkbtn', onclick: () => fields[k].focus() }, label));
        })));
      summary.focus();
    }
  }

  function submit(ev) {
    ev.preventDefault();
    const v = values();
    const e = validate(v);
    if (Object.keys(e).length) {
      if (allEmpty(v)) api.complete('empty');
      show(e);
      return;
    }
    show({});
    api.complete('fix');
    done();
  }

  function done() {
    const num = `ABH-26-${String(Math.floor(10000 + Math.random() * 89999))}`;
    const box = h('input', { class: 'k-input ls-mono', id: 'f-appno', autocomplete: 'off', 'data-test': 'appno-input' });
    const msg = h('p', { role: 'status', class: 'ls-check-msg' });
    const site = h('div', { class: 'ls-done' },
      h('div', { class: 'ls-done-h' }, ic('check'), tx('form.ok.h', 'h2', { class: 'ls-site-h' })),
      tx('form.ok.body', 'p'),
      h('p', { class: 'ls-appno ls-mono k-selectable', 'data-test': 'appno' }, num),
      tx('form.ok.keep', 'p', { class: 'ls-site-p' }),
      h('form', { class: 'ls-inline', onsubmit: e => {
        e.preventDefault();
        const ok = box.value.trim().toUpperCase().replace(/\s+/g, '') === num;
        msg.className = `ls-check-msg ${ok ? 'is-ok' : 'is-bad'}`;
        msg.textContent = t(ok ? 'form.ok.right' : 'form.ok.wrong');
        if (ok) api.complete('number');
      } }, h('label', { class: 'k-field-label', for: 'f-appno' }, tx('form.ok.type')),
      h('div', { class: 'ls-inline-row' }, box, h('button', { class: 'k-btn', type: 'submit', 'data-test': 'appno-check' }, tx('form.ok.check')))),
      msg);
    frame.querySelector('.ls-site-body').replaceChildren(site);
  }

  const frame = practiceFrame('form.brand', form, { tone: 'plum', address: 'abhyas-scholarship.example/apply' });
  stage.replaceChildren(frame);
  if (api.isDone('fix') && !api.isDone('number')) done();
}

export default {
  id: 'form', icon: 'form', minutes: 10, tone: 'plum', strings,
  tasks: ['empty', 'fix', 'number'],
  quiz: [
    { q: 'form.q1', options: ['form.q1.a', 'form.q1.b', 'form.q1.c'], answer: 1, why: 'form.q1.why' },
    { q: 'form.q2', options: ['form.q2.a', 'form.q2.b', 'form.q2.c'], answer: 1, why: 'form.q2.why' },
    { q: 'form.q3', options: ['form.q3.a', 'form.q3.b', 'form.q3.c'], answer: 2, why: 'form.q3.why' },
  ],
  render,
};
