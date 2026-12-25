// Mission: make a strong password, compare passwords, and keep an OTP secret.
import { t } from '/shared/khoj-os.js';
import { h, tx, ic, practiceFrame } from '../ui.js';

const strings = {
  en: {
    'password.title': 'Strong passwords and OTPs',
    'password.desc': 'Make a password that is hard to guess but easy for you to remember, and learn why an OTP is only ever for you.',
    'password.task.strong': 'Make a strong password',
    'password.tip.strong': 'Try three or four random words joined together, with a number. Nothing you type here is saved.',
    'password.task.pick': 'Pick the strongest password',
    'password.tip.pick': 'Longer is stronger. Names and birthdays are easy to guess.',
    'password.task.otp': 'Answer a caller who asks for your OTP',
    'password.tip.otp': 'Think about who an OTP is meant for.',
    'password.brand': 'Abhyas Scholarship (practice portal)',
    'password.make.h': 'Create your account',
    'password.make.label': 'Choose a password',
    'password.make.note': 'Practice only: this box is not saved or sent anywhere. Never type a password you really use.',
    'password.show': 'Show', 'password.hide': 'Hide',
    'password.r.len': 'At least 12 characters',
    'password.r.common': 'Not a common password or word',
    'password.r.seq': 'No runs like 1234, abcd or aaaa',
    'password.r.namey': 'Not a name followed by a year',
    'password.r.mix': 'Three or more words, or a mix of small letters, capitals, numbers and symbols',
    'password.level.weak': 'Weak: easy to guess', 'password.level.ok': 'Okay: could be stronger', 'password.level.strong': 'Strong',
    'password.strong.note': 'Strong. Use a different password for every account, and never tell anyone, not even a friend.',
    'password.pick.h': 'Which password is the strongest?',
    'password.pick.why0': 'A name and a birth year are the first things a guesser tries.',
    'password.pick.why1': 'Swapping letters for symbols is a trick guessers know well.',
    'password.pick.why2': 'Four random words: long, hard to guess, and easy to remember. Strongest.',
    'password.pick.why3': 'This is one of the most used passwords in the world.',
    'password.otp.h': 'A message, then a phone call',
    'password.otp.sms': '482913 is your OTP to log in to the Abhyas portal. Do not share it with anyone. It is valid for 10 minutes.',
    'password.otp.sms.from': 'Message from ABHYAS',
    'password.otp.call': 'Incoming call: "Hello, I am calling from your bank. Your account will be blocked today. Tell me the OTP you just got, and I will stop it."',
    'password.otp.q': 'What do you do?',
    'password.otp.a0': 'Tell the OTP so the account is not blocked',
    'password.otp.a1': 'Tell only the first three digits',
    'password.otp.a2': 'Say no and hang up. If worried, call the bank on the number printed on your card or passbook',
    'password.otp.r0': 'With the OTP, the caller can log in as you or take money. Banks never ask for an OTP.',
    'password.otp.r1': 'Even part of an OTP helps a scammer. Never share any of it.',
    'password.otp.r2': 'Right. An OTP is only for you to type yourself. Nobody real will ever ask for it.',
    'password.q1': 'Which is the best password?',
    'password.q1.a': 'Your name and birth year', 'password.q1.b': 'Four random words with a number', 'password.q1.c': 'The same password everywhere',
    'password.q1.why': 'Random words are long and hard to guess. Use a different one for each account.',
    'password.q2': 'Who can you tell your OTP to?',
    'password.q2.a': 'Bank staff on the phone', 'password.q2.b': 'Your best friend', 'password.q2.c': 'Nobody',
    'password.q2.why': 'An OTP proves it is really you. Anyone who asks for it is trying to pretend to be you.',
    'password.q3': 'A friend asks for your password to "help" with your account. What do you do?',
    'password.q3.a': 'Say no and help them in another way', 'password.q3.b': 'Share it just once', 'password.q3.c': 'Write it on their hand',
    'password.q3.why': 'Passwords are personal. If you shared one by mistake, change it straight away.',
  },
  hi: {
    'password.title': 'मज़बूत पासवर्ड और OTP',
    'password.desc': 'ऐसा पासवर्ड बनाओ जिसका कोई अंदाज़ा न लगा सके पर तुम्हें याद रहे, और समझो कि OTP सिर्फ़ तुम्हारे लिए होता है।',
    'password.task.strong': 'मज़बूत पासवर्ड बनाओ',
    'password.tip.strong': 'तीन-चार बेतरतीब शब्द जोड़कर एक अंक के साथ आज़माओ। यहाँ लिखा कुछ भी सहेजा नहीं जाता।',
    'password.task.pick': 'सबसे मज़बूत पासवर्ड चुनो',
    'password.tip.pick': 'लंबा पासवर्ड ज़्यादा मज़बूत होता है। नाम और जन्मदिन आसानी से अंदाज़े में आ जाते हैं।',
    'password.task.otp': 'OTP माँगने वाले कॉलर को जवाब दो',
    'password.tip.otp': 'सोचो कि OTP किसके लिए होता है।',
    'password.brand': 'अभ्यास छात्रवृत्ति (अभ्यास पोर्टल)',
    'password.make.h': 'अपना खाता बनाएँ',
    'password.make.label': 'पासवर्ड चुनें',
    'password.make.note': 'सिर्फ़ अभ्यास: यह डिब्बा न सहेजा जाता है, न कहीं भेजा जाता है। अपना असली पासवर्ड यहाँ कभी मत लिखना।',
    'password.show': 'दिखाएँ', 'password.hide': 'छिपाएँ',
    'password.r.len': 'कम से कम 12 अक्षर',
    'password.r.common': 'आम पासवर्ड या आम शब्द नहीं',
    'password.r.seq': '1234, abcd या aaaa जैसी लाइन नहीं',
    'password.r.namey': 'नाम के बाद साल नहीं',
    'password.r.mix': 'तीन या ज़्यादा शब्द, या छोटे-बड़े अक्षर, अंक और चिह्न मिलाकर',
    'password.level.weak': 'कमज़ोर: आसानी से अंदाज़ा', 'password.level.ok': 'ठीक-ठाक: और मज़बूत हो सकता है', 'password.level.strong': 'मज़बूत',
    'password.strong.note': 'मज़बूत। हर खाते का पासवर्ड अलग रखो, और किसी को मत बताना, दोस्त को भी नहीं।',
    'password.pick.h': 'कौन-सा पासवर्ड सबसे मज़बूत है?',
    'password.pick.why0': 'नाम और जन्म का साल सबसे पहले आज़माए जाते हैं।',
    'password.pick.why1': 'अक्षरों की जगह चिह्न लगाने की चाल अंदाज़ा लगाने वाले अच्छी तरह जानते हैं।',
    'password.pick.why2': 'चार बेतरतीब शब्द: लंबा, अंदाज़ा लगाना मुश्किल, और याद रखना आसान। सबसे मज़बूत।',
    'password.pick.why3': 'यह दुनिया के सबसे ज़्यादा इस्तेमाल होने वाले पासवर्डों में से है।',
    'password.otp.h': 'एक मैसेज, फिर एक फ़ोन कॉल',
    'password.otp.sms': '482913 अभ्यास पोर्टल में लॉग इन के लिए आपका OTP है। इसे किसी से साझा न करें। यह 10 मिनट तक मान्य है।',
    'password.otp.sms.from': 'ABHYAS का मैसेज',
    'password.otp.call': 'आती कॉल: "नमस्ते, मैं आपके बैंक से बोल रहा हूँ। आज आपका खाता बंद हो जाएगा। अभी आया OTP बताइए, मैं इसे रोक दूँगा।"',
    'password.otp.q': 'तुम क्या करोगे?',
    'password.otp.a0': 'OTP बता दो ताकि खाता बंद न हो',
    'password.otp.a1': 'सिर्फ़ पहले तीन अंक बता दो',
    'password.otp.a2': 'मना करो और फ़ोन काट दो। चिंता हो तो कार्ड या पासबुक पर छपे नंबर पर बैंक को फ़ोन करो',
    'password.otp.r0': 'OTP से कॉलर तुम्हारे नाम से लॉग इन कर सकता है या पैसे निकाल सकता है। बैंक कभी OTP नहीं माँगते।',
    'password.otp.r1': 'OTP का थोड़ा हिस्सा भी ठग के काम आता है। इसका कोई भी हिस्सा मत बताना।',
    'password.otp.r2': 'सही। OTP सिर्फ़ तुम्हारे ख़ुद लिखने के लिए है। कोई असली व्यक्ति इसे कभी नहीं माँगेगा।',
    'password.q1': 'सबसे अच्छा पासवर्ड कौन-सा है?',
    'password.q1.a': 'तुम्हारा नाम और जन्म का साल', 'password.q1.b': 'चार बेतरतीब शब्द और एक अंक', 'password.q1.c': 'हर जगह एक ही पासवर्ड',
    'password.q1.why': 'बेतरतीब शब्द लंबे होते हैं और उनका अंदाज़ा लगाना मुश्किल है। हर खाते के लिए अलग पासवर्ड रखो।',
    'password.q2': 'तुम अपना OTP किसे बता सकते हो?',
    'password.q2.a': 'फ़ोन पर बैंक कर्मचारी को', 'password.q2.b': 'अपने सबसे अच्छे दोस्त को', 'password.q2.c': 'किसी को नहीं',
    'password.q2.why': 'OTP साबित करता है कि यह सच में तुम हो। जो इसे माँगता है, वह तुम बनने की कोशिश कर रहा है।',
    'password.q3': 'एक दोस्त तुम्हारे खाते में "मदद" के लिए पासवर्ड माँगता है। तुम क्या करोगे?',
    'password.q3.a': 'मना करो और किसी और तरह मदद लो', 'password.q3.b': 'बस एक बार बता दो', 'password.q3.c': 'उसके हाथ पर लिख दो',
    'password.q3.why': 'पासवर्ड निजी होता है। गलती से बता दिया हो तो तुरंत बदल दो।',
  },
};

const COMMON = ['password', 'passw0rd', 'qwerty', 'iloveyou', 'admin', 'welcome', 'india', 'abc123', 'letmein', 'monkey',
  'dragon', 'football', 'cricket', 'sunshine', 'princess', 'krishna', 'ganesh', 'sairam', 'omsairam', 'jaishriram',
  'mother', 'father', 'family', 'secret', 'computer', 'school', 'student', 'khoj', 'abhyas', '123456', '111111', 'qwertyuiop'];

/** Checks for a practice password. Returns { rules: {id: bool}, level: 'weak'|'ok'|'strong' }. */
export function checkPassword(pw) {
  const low = pw.toLowerCase();
  const plain = low.replace(/[^a-z]/g, '');
  const words = pw.trim().split(/[\s\-_.,+]+/).filter(w => w.length >= 3);
  const classes = [/[a-z]/, /[A-Z]/, /\d/, /[^A-Za-z0-9]/].filter(r => r.test(pw)).length;
  let seq = /(.)\1\1\1/.test(low);
  for (let i = 0; i + 3 < low.length && !seq; i++) {
    const c = [0, 1, 2, 3].map(k => low.charCodeAt(i + k));
    if ((c[1] - c[0] === 1 && c[2] - c[1] === 1 && c[3] - c[2] === 1) || (c[0] - c[1] === 1 && c[1] - c[2] === 1 && c[2] - c[3] === 1)) seq = true;
  }
  const rules = {
    len: pw.length >= 12,
    common: pw.length > 0 && !COMMON.some(w => low === w || plain === w || (w.length >= 5 && plain.startsWith(w) && plain.length < w.length + 4)),
    seq: pw.length > 0 && !seq,
    namey: pw.length > 0 && !/^[a-z@]+[._-]?(19|20)\d\d[!@#.]*$/i.test(pw),
    mix: words.length >= 3 || classes >= 3,
  };
  const passed = Object.values(rules).filter(Boolean).length;
  // A common word or a name with a year is weak however long it is.
  const level = !rules.common || !rules.namey || pw.length < 8 ? 'weak' : passed === 5 ? 'strong' : passed >= 3 ? 'ok' : 'weak';
  return { rules, level };
}

function render(stage, api) {
  // Part 1: the meter
  const pw = h('input', { class: 'k-input', type: 'password', id: 'pw', autocomplete: 'off', spellcheck: 'false', 'data-test': 'pw' });
  const showBtn = h('button', { type: 'button', class: 'k-btn k-btn--quiet', 'data-test': 'pw-show',
    onclick: () => { pw.type = pw.type === 'password' ? 'text' : 'password'; showBtn.textContent = t(pw.type === 'password' ? 'password.show' : 'password.hide'); } },
  tx('password.show'));
  const meter = h('div', { class: 'ls-meter', 'data-level': 'weak' }, h('span'));
  const level = h('p', { class: 'ls-meter-label', role: 'status', 'data-test': 'pw-level' });
  const rulesEl = h('ul', { class: 'ls-rules' });
  const strongNote = tx('password.strong.note', 'p', { class: 'ls-good', hidden: true });
  const update = () => {
    const r = checkPassword(pw.value);
    meter.dataset.level = pw.value ? r.level : 'none';
    level.textContent = pw.value ? t(`password.level.${r.level}`) : '';
    level.dataset.level = r.level;
    rulesEl.replaceChildren(...Object.entries(r.rules).map(([k, ok]) => h('li', { class: ok ? 'is-ok' : '' },
      ic(ok ? 'check' : 'close'), tx(`password.r.${k}`))));
    strongNote.hidden = r.level !== 'strong';
    if (r.level === 'strong') api.complete('strong');
  };
  pw.addEventListener('input', update);

  // Part 2: pick
  const pickWhy = h('p', { class: 'ls-pick-why', role: 'status' });
  const candidates = ['Rahul2009', 'P@ssw0rd', 'mango-river-kite-42', '12345678'];
  const pick = h('div', { class: 'ls-pick' }, candidates.map((c, i) => h('button', {
    class: 'ls-pick-opt ls-mono', 'data-test': `pick-${i}`,
    onclick: e => {
      pick.querySelectorAll('button').forEach(b => b.classList.remove('is-right', 'is-wrong'));
      e.currentTarget.classList.add(i === 2 ? 'is-right' : 'is-wrong');
      pickWhy.textContent = t(`password.pick.why${i}`);
      pickWhy.className = `ls-pick-why ${i === 2 ? 'is-right' : 'is-wrong'}`;
      if (i === 2) api.complete('pick');
    },
  }, c)));

  // Part 3: OTP
  const otpWhy = h('p', { class: 'ls-pick-why', role: 'status' });
  const otp = h('div', { class: 'ls-otp-opts' }, [0, 1, 2].map(i => h('button', {
    class: 'ls-quiz-opt', 'data-test': `otp-${i}`,
    onclick: e => {
      otp.querySelectorAll('button').forEach(b => b.classList.remove('is-right', 'is-wrong'));
      e.currentTarget.classList.add(i === 2 ? 'is-right' : 'is-wrong');
      otpWhy.textContent = t(`password.otp.r${i}`);
      otpWhy.className = `ls-pick-why ${i === 2 ? 'is-right' : 'is-wrong'}`;
      if (i === 2) api.complete('otp');
    },
  }, tx(`password.otp.a${i}`))));

  const site = practiceFrame('password.brand', h('div', { class: 'ls-pw-site' },
    tx('password.make.h', 'h2', { class: 'ls-site-h' }),
    h('label', { class: 'k-field-label', for: 'pw' }, tx('password.make.label')),
    h('div', { class: 'ls-inline-row' }, pw, showBtn),
    meter, level, rulesEl, strongNote,
    tx('password.make.note', 'p', { class: 'ls-site-p' })), { tone: 'plum', address: 'abhyas-scholarship.example/signup' });

  const phone = h('div', { class: 'ls-phone', 'aria-label': t('password.otp.h') },
    h('div', { class: 'ls-sms' }, h('p', { class: 'ls-sms-from' }, ic('mail'), tx('password.otp.sms.from')), tx('password.otp.sms', 'p')),
    h('div', { class: 'ls-call' }, ic('phone'), tx('password.otp.call', 'p')));

  stage.replaceChildren(h('div', { class: 'ls-stack' },
    site,
    h('section', { class: 'k-card ls-part' }, tx('password.pick.h', 'h2', { class: 'k-h2' }), pick, pickWhy),
    h('section', { class: 'k-card ls-part ls-otp' }, tx('password.otp.h', 'h2', { class: 'k-h2' }),
      h('div', { class: 'ls-otp-grid' }, phone, h('div', {}, tx('password.otp.q', 'p', { class: 'k-field-label' }), otp, otpWhy)))));
  update();
}

export default {
  id: 'password', icon: 'key', minutes: 6, tone: 'amber', strings,
  tasks: ['strong', 'pick', 'otp'],
  quiz: [
    { q: 'password.q1', options: ['password.q1.a', 'password.q1.b', 'password.q1.c'], answer: 1, why: 'password.q1.why' },
    { q: 'password.q2', options: ['password.q2.a', 'password.q2.b', 'password.q2.c'], answer: 2, why: 'password.q2.why' },
    { q: 'password.q3', options: ['password.q3.a', 'password.q3.b', 'password.q3.c'], answer: 0, why: 'password.q3.why' },
  ],
  render,
};
