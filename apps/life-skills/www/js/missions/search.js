// Mission: search safely (SafeSearch, ads, look-alike addresses) and set privacy settings on a practice social app.
import { t } from '/shared/khoj-os.js';
import { h, tx, ic, practiceFrame } from '../ui.js';

const RESULTS = [
  { id: 'ad', url: 'free-scholarship-now.example', ad: true },
  { id: 'apk', url: 'apk-scholarships.example/download' },
  { id: 'gov', url: 'scholarships.yourstate.gov.in', good: true },
  { id: 'fake', url: 'scholarships-gov-in.online/apply' },
  { id: 'blog', url: 'student-tips.example/how-to-apply' },
];
// [id, kind, safe value, start value]
const SETTINGS = [
  ['profile', 'choice', 'friends', 'everyone'],
  ['phone', 'toggle', false, true],
  ['location', 'toggle', false, true],
  ['messages', 'choice', 'friends', 'everyone'],
  ['tags', 'toggle', false, true],
  ['school', 'toggle', false, true],
];

const strings = {
  en: {
    'search.title': 'Search safely and guard your privacy',
    'search.desc': 'Find the real website among ads and copies, turn on SafeSearch, and choose who can see what about you.',
    'search.task.safe': 'Turn on SafeSearch',
    'search.tip.safe': 'It is in the search settings. It hides adult pictures and pages.',
    'search.task.official': 'Search for "scholarship" and open the official website',
    'search.tip.official': 'Read the address under each result. Official government sites end in .gov.in.',
    'search.task.privacy': 'Make all six privacy settings safe',
    'search.tip.privacy': 'Share as little as you can with people you do not know.',
    'search.brand': 'Practice Search',
    'search.placeholder': 'Type what you are looking for',
    'search.go': 'Search', 'search.settings': 'Search settings',
    'search.safe': 'SafeSearch', 'search.safe.body': 'Hide adult and violent pictures, videos and pages.',
    'search.safe.on': 'SafeSearch is on', 'search.safe.off': 'SafeSearch is off',
    'search.hint': 'Try searching for: scholarship',
    'search.sponsored': 'Sponsored',
    'search.r.ad.t': 'Scholarship in 1 day, guaranteed! Pay just ₹99',
    'search.r.ad.d': 'Get any scholarship approved today. Pay a small fee and we do the rest.',
    'search.r.ad.why': 'An ad that asks for money and promises a "guaranteed" scholarship. Nobody can guarantee one.',
    'search.r.apk.t': 'Scholarship app (APK), free download',
    'search.r.apk.d': 'Download our app to apply for every scholarship in one place.',
    'search.r.apk.why': 'Apps from unknown websites can steal what is on your phone. Get apps only from the official app store.',
    'search.r.gov.t': 'Scholarships for school students: official portal',
    'search.r.gov.d': 'Apply for state scholarships, check status and see the list of documents you need.',
    'search.r.gov.why': 'Right. The address ends in .gov.in, it is not an ad, and it asks for no fee.',
    'search.r.fake.t': 'Scholarship portal: apply now',
    'search.r.fake.d': 'Last date today! Fill your form and pay the registration fee online.',
    'search.r.fake.why': 'Look closely: "gov-in.online" is not ".gov.in". Copies use look-alike addresses to fool you.',
    'search.r.blog.t': 'How to apply for a scholarship: tips from a student',
    'search.r.blog.d': 'A blog post with tips. Helpful to read, but this is not where you apply.',
    'search.r.blog.why': 'Useful tips, but you apply only on the official website.',
    'search.open.bad': 'Careful',
    'search.open.good': 'Official website',
    'search.back': 'Back to results',
    'search.mitra': 'Mitra (practice social app)',
    'search.p.h': 'Privacy settings',
    'search.p.count': '{n} of {total} settings are safe',
    'search.p.allsafe': 'All safe. Only friends can see your profile and message you, and your phone, location and school stay private.',
    'search.p.profile': 'Who can see my profile', 'search.p.messages': 'Who can send me messages',
    'search.p.phone': 'Show my phone number on my profile', 'search.p.location': 'Share my live location',
    'search.p.tags': 'Let others tag me in photos without asking', 'search.p.school': 'Show my school and class to everyone',
    'search.p.everyone': 'Everyone', 'search.p.friends': 'Friends only',
    'search.p.on': 'On', 'search.p.off': 'Off',
    'search.q1': 'Which address is most likely the official government website?',
    'search.q1.a': 'scholarship-gov-in.online', 'search.q1.b': 'scholarships.yourstate.gov.in', 'search.q1.c': 'free-scholarship-now.example',
    'search.q1.why': 'Indian government websites end in .gov.in (or .nic.in). Look-alikes put "gov" somewhere else.',
    'search.q2': 'A search result is marked "Sponsored". What does that mean?',
    'search.q2.a': 'It is an ad someone paid for', 'search.q2.b': 'It is the official website', 'search.q2.c': 'It is checked by the government',
    'search.q2.why': 'Sponsored results are ads. They can be fine, but scammers buy ads too.',
    'search.q3': 'Who should see your live location and phone number?',
    'search.q3.a': 'Everyone online', 'search.q3.b': 'Only people you know and trust', 'search.q3.c': 'Anyone who asks nicely',
    'search.q3.why': 'Strangers can misuse where you are and how to reach you. Keep them for family and friends.',
  },
  hi: {
    'search.title': 'सुरक्षित खोज और अपनी निजता',
    'search.desc': 'विज्ञापनों और नकली साइटों के बीच असली वेबसाइट ढूँढो, सेफ़सर्च चालू करो, और तय करो कि तुम्हारे बारे में कौन क्या देखे।',
    'search.task.safe': 'सेफ़सर्च चालू करो',
    'search.tip.safe': 'यह खोज की सेटिंग में है। यह वयस्क तस्वीरें और पेज छिपाता है।',
    'search.task.official': '"scholarship" खोजो और सरकारी वेबसाइट खोलो',
    'search.tip.official': 'हर नतीजे के नीचे का पता पढ़ो। सरकारी साइटें .gov.in पर ख़त्म होती हैं।',
    'search.task.privacy': 'सभी छह निजता सेटिंग सुरक्षित करो',
    'search.tip.privacy': 'अनजान लोगों के साथ जितना हो सके, कम साझा करो।',
    'search.brand': 'अभ्यास खोज',
    'search.placeholder': 'जो ढूँढना है वह लिखें',
    'search.go': 'खोजें', 'search.settings': 'खोज की सेटिंग',
    'search.safe': 'सेफ़सर्च', 'search.safe.body': 'वयस्क और हिंसक तस्वीरें, वीडियो और पेज छिपाएँ।',
    'search.safe.on': 'सेफ़सर्च चालू है', 'search.safe.off': 'सेफ़सर्च बंद है',
    'search.hint': 'यह खोजकर देखो: scholarship',
    'search.sponsored': 'प्रायोजित',
    'search.r.ad.t': '1 दिन में छात्रवृत्ति, पक्की गारंटी! सिर्फ़ ₹99 भरें',
    'search.r.ad.d': 'आज ही कोई भी छात्रवृत्ति मंज़ूर करवाएँ। छोटी-सी फ़ीस भरें, बाकी हम करेंगे।',
    'search.r.ad.why': 'पैसे माँगने वाला विज्ञापन जो "पक्की" छात्रवृत्ति का वादा करता है। कोई इसकी गारंटी नहीं दे सकता।',
    'search.r.apk.t': 'छात्रवृत्ति ऐप (APK), मुफ़्त डाउनलोड',
    'search.r.apk.d': 'हर छात्रवृत्ति के लिए एक जगह आवेदन करने को हमारा ऐप डाउनलोड करें।',
    'search.r.apk.why': 'अनजान वेबसाइटों के ऐप तुम्हारे फ़ोन की चीज़ें चुरा सकते हैं। ऐप सिर्फ़ आधिकारिक ऐप स्टोर से लो।',
    'search.r.gov.t': 'स्कूली छात्रों के लिए छात्रवृत्ति: आधिकारिक पोर्टल',
    'search.r.gov.d': 'राज्य की छात्रवृत्तियों के लिए आवेदन करें, स्थिति देखें और ज़रूरी दस्तावेज़ों की सूची देखें।',
    'search.r.gov.why': 'सही। पता .gov.in पर ख़त्म होता है, यह विज्ञापन नहीं है, और कोई फ़ीस नहीं माँगता।',
    'search.r.fake.t': 'छात्रवृत्ति पोर्टल: अभी आवेदन करें',
    'search.r.fake.d': 'आज आख़िरी तारीख़! फ़ॉर्म भरें और ऑनलाइन रजिस्ट्रेशन फ़ीस भरें।',
    'search.r.fake.why': 'ध्यान से देखो: "gov-in.online", ".gov.in" नहीं है। नकली साइटें धोखा देने के लिए मिलते-जुलते पते रखती हैं।',
    'search.r.blog.t': 'छात्रवृत्ति के लिए आवेदन कैसे करें: एक छात्र के सुझाव',
    'search.r.blog.d': 'सुझावों वाला ब्लॉग। पढ़ने में उपयोगी, पर आवेदन यहाँ नहीं होता।',
    'search.r.blog.why': 'उपयोगी सुझाव, पर आवेदन सिर्फ़ आधिकारिक वेबसाइट पर करो।',
    'search.open.bad': 'सावधान',
    'search.open.good': 'आधिकारिक वेबसाइट',
    'search.back': 'नतीजों पर वापस',
    'search.mitra': 'मित्र (अभ्यास सोशल ऐप)',
    'search.p.h': 'निजता की सेटिंग',
    'search.p.count': '{total} में से {n} सेटिंग सुरक्षित हैं',
    'search.p.allsafe': 'सब सुरक्षित। सिर्फ़ दोस्त तुम्हारी प्रोफ़ाइल देख सकते हैं और संदेश भेज सकते हैं, और तुम्हारा फ़ोन, जगह और स्कूल निजी रहते हैं।',
    'search.p.profile': 'मेरी प्रोफ़ाइल कौन देख सकता है', 'search.p.messages': 'मुझे संदेश कौन भेज सकता है',
    'search.p.phone': 'प्रोफ़ाइल पर मेरा फ़ोन नंबर दिखाएँ', 'search.p.location': 'मेरी लाइव जगह साझा करें',
    'search.p.tags': 'दूसरे बिना पूछे मुझे फ़ोटो में टैग कर सकें', 'search.p.school': 'मेरा स्कूल और कक्षा सबको दिखाएँ',
    'search.p.everyone': 'सभी', 'search.p.friends': 'सिर्फ़ दोस्त',
    'search.p.on': 'चालू', 'search.p.off': 'बंद',
    'search.q1': 'कौन-सा पता सबसे ज़्यादा संभावना से सरकारी वेबसाइट है?',
    'search.q1.a': 'scholarship-gov-in.online', 'search.q1.b': 'scholarships.yourstate.gov.in', 'search.q1.c': 'free-scholarship-now.example',
    'search.q1.why': 'भारत सरकार की वेबसाइटें .gov.in (या .nic.in) पर ख़त्म होती हैं। नकली साइटें "gov" कहीं और लगाती हैं।',
    'search.q2': 'खोज के एक नतीजे पर "प्रायोजित" लिखा है। इसका क्या मतलब है?',
    'search.q2.a': 'यह किसी का पैसे देकर लगाया विज्ञापन है', 'search.q2.b': 'यह आधिकारिक वेबसाइट है', 'search.q2.c': 'सरकार ने इसे जाँचा है',
    'search.q2.why': 'प्रायोजित नतीजे विज्ञापन होते हैं। वे ठीक भी हो सकते हैं, पर ठग भी विज्ञापन ख़रीदते हैं।',
    'search.q3': 'तुम्हारी लाइव जगह और फ़ोन नंबर किसे दिखना चाहिए?',
    'search.q3.a': 'ऑनलाइन सभी को', 'search.q3.b': 'सिर्फ़ उन्हें जिन्हें तुम जानते हो और जिन पर भरोसा करते हो', 'search.q3.c': 'जो भी प्यार से माँगे',
    'search.q3.why': 'अनजान लोग तुम्हारी जगह और संपर्क का गलत इस्तेमाल कर सकते हैं। इन्हें परिवार और दोस्तों तक रखो।',
  },
};

function render(stage, api) {
  let safe = false, query = '', opened = null;
  const values = Object.fromEntries(SETTINGS.map(([id, , , start]) => [id, start]));

  // Search
  const q = h('input', { class: 'k-input', type: 'search', id: 'sq', autocomplete: 'off', 'data-test': 'search-q',
    'data-i18n-attr': 'placeholder:search.placeholder', placeholder: t('search.placeholder') });
  const settingsBtn = h('button', { type: 'button', class: 'k-btn k-btn--quiet', 'aria-expanded': 'false', 'data-test': 'search-settings',
    onclick: () => { panel.hidden = !panel.hidden; settingsBtn.setAttribute('aria-expanded', String(!panel.hidden)); } }, ic('settings'), tx('search.settings'));
  const safeSwitch = h('button', { type: 'button', role: 'switch', class: 'ls-switch', 'aria-checked': 'false', 'data-test': 'safesearch',
    'aria-labelledby': 'ss-label', onclick: () => {
      safe = !safe;
      safeSwitch.setAttribute('aria-checked', String(safe));
      safeState.textContent = t(safe ? 'search.safe.on' : 'search.safe.off');
      if (safe) api.complete('safe');
    } }, h('span'));
  const safeState = h('p', { class: 'ls-site-p', role: 'status' }, t('search.safe.off'));
  const panel = h('div', { class: 'ls-search-panel', hidden: true },
    h('div', { class: 'ls-setting' }, h('div', {}, tx('search.safe', 'p', { class: 'ls-setting-name', id: 'ss-label' }), tx('search.safe.body', 'p', { class: 'ls-site-p' })), safeSwitch),
    safeState);
  const results = h('div', { class: 'ls-results' }, tx('search.hint', 'p', { class: 'ls-site-p' }));

  const drawResults = () => {
    if (opened) {
      const r = opened;
      results.replaceChildren(h('div', { class: `ls-opened ${r.good ? 'is-good' : 'is-bad'}`, role: 'status', 'data-test': 'opened' },
        h('p', { class: 'ls-opened-h' }, ic(r.good ? 'check' : 'alert'), tx(r.good ? 'search.open.good' : 'search.open.bad')),
        h('p', { class: 'ls-site-addr' }, r.url),
        tx(`search.r.${r.id}.why`, 'p'),
        h('button', { class: 'k-btn', onclick: () => { opened = null; drawResults(); } }, ic('chevron-left'), tx('search.back'))));
      return;
    }
    if (!/scholar|छात्रवृत्ति|wazifa|vazifa/i.test(query)) {
      results.replaceChildren(tx('search.hint', 'p', { class: 'ls-site-p' }));
      return;
    }
    results.replaceChildren(...RESULTS.map(r => h('article', { class: 'ls-result' },
      r.ad ? tx('search.sponsored', 'span', { class: 'ls-ad' }) : null,
      h('p', { class: 'ls-result-url' }, r.url),
      h('h3', {}, h('button', { class: 'ls-result-title', 'data-test': `result-${r.id}`, onclick: () => {
        opened = r;
        if (r.good) api.complete('official');
        drawResults();
      } }, tx(`search.r.${r.id}.t`))),
      tx(`search.r.${r.id}.d`, 'p', { class: 'ls-result-desc' }))));
  };

  const searchSite = practiceFrame('search.brand', h('div', { class: 'ls-search' },
    h('form', { class: 'ls-search-bar', role: 'search', onsubmit: e => { e.preventDefault(); query = q.value; opened = null; drawResults(); } },
      h('label', { for: 'sq', class: 'k-visually-hidden' }, tx('search.go')), q,
      h('button', { class: 'k-btn k-btn--primary', type: 'submit', 'data-test': 'search-go' }, ic('search'), tx('search.go')), settingsBtn),
    panel, results), { tone: 'indigo', address: 'practice-search.example' });

  // Privacy
  const count = h('p', { class: 'ls-site-p', role: 'status', 'data-test': 'privacy-count' });
  const allSafe = tx('search.p.allsafe', 'p', { class: 'ls-good', hidden: true });
  const rows = h('div', { class: 'ls-settings' });
  const drawPrivacy = () => {
    rows.replaceChildren(...SETTINGS.map(([id, kind, safeV]) => {
      const ok = values[id] === safeV;
      const control = kind === 'toggle'
        ? h('button', { type: 'button', role: 'switch', class: 'ls-switch', 'aria-checked': String(values[id]), 'aria-labelledby': `p-${id}`,
          'data-test': `p-${id}`, onclick: () => { values[id] = !values[id]; drawPrivacy(); } }, h('span'))
        : h('div', { class: 'k-seg', role: 'radiogroup', 'aria-labelledby': `p-${id}` }, ['everyone', 'friends'].map(v => h('button', {
          type: 'button', role: 'radio', 'aria-checked': String(values[id] === v), 'data-test': `p-${id}-${v}`,
          onclick: () => { values[id] = v; drawPrivacy(); } }, tx(`search.p.${v}`))));
      return h('div', { class: `ls-setting ${ok ? 'is-safe' : 'is-risky'}` },
        h('span', { class: 'ls-setting-mark', 'aria-hidden': 'true' }, ic(ok ? 'check' : 'alert')),
        tx(`search.p.${id}`, 'p', { class: 'ls-setting-name', id: `p-${id}` }), control);
    }));
    const n = SETTINGS.filter(([id, , safeV]) => values[id] === safeV).length;
    count.textContent = t('search.p.count', { n, total: SETTINGS.length });
    allSafe.hidden = n !== SETTINGS.length;
    if (n === SETTINGS.length) api.complete('privacy');
  };
  const social = practiceFrame('search.mitra', h('div', {}, tx('search.p.h', 'h2', { class: 'ls-site-h' }), count, rows, allSafe),
    { tone: 'teal', address: 'mitra-social.example/settings/privacy' });

  stage.replaceChildren(h('div', { class: 'ls-stack' }, searchSite, social));
  drawPrivacy();
}

export default {
  id: 'search', icon: 'search', minutes: 7, tone: 'indigo', strings,
  tasks: ['safe', 'official', 'privacy'],
  quiz: [
    { q: 'search.q1', options: ['search.q1.a', 'search.q1.b', 'search.q1.c'], answer: 1, why: 'search.q1.why' },
    { q: 'search.q2', options: ['search.q2.a', 'search.q2.b', 'search.q2.c'], answer: 0, why: 'search.q2.why' },
    { q: 'search.q3', options: ['search.q3.a', 'search.q3.b', 'search.q3.c'], answer: 1, why: 'search.q3.why' },
  ],
  render,
};
