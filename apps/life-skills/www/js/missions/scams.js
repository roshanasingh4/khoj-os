// Mission: safe or scam? UPI requests, QR codes, fake scholarship calls, lottery messages and job offers.
import { t } from '/shared/khoj-os.js';
import { h, tx, ic } from '../ui.js';

// [id, icon, safe]
const CASES = [
  ['upi', 'phone', false], ['shop', 'qr', true], ['call', 'phone', false], ['lottery', 'mail', false],
  ['school', 'mail', true], ['qr', 'qr', false], ['bank', 'mail', true], ['job', 'mail', false],
];

const strings = {
  en: {
    'scams.title': 'Spot the scam',
    'scams.desc': 'Real messages and fake ones can look alike. Decide whether each one is safe or a scam, and learn the warning signs.',
    'scams.task.all': 'Decide on all 8 messages',
    'scams.tip.all': 'Look for: a rush, a prize you never entered, a fee to get money, or a request for a PIN or OTP.',
    'scams.task.score': 'Get at least 6 right',
    'scams.tip.score': 'You can go round again if you miss some.',
    'scams.n': 'Message {n} of {total}',
    'scams.safe': 'Safe', 'scams.scam': 'Scam',
    'scams.right': 'Right, this is {verdict}.', 'scams.wrong': 'Careful: this is {verdict}.',
    'scams.v.safe': 'safe', 'scams.v.scam': 'a scam',
    'scams.next': 'Next message', 'scams.done': 'See your score',
    'scams.score': 'You got {n} of {total} right.',
    'scams.score.good': 'Well spotted. You know the warning signs.',
    'scams.score.again': 'Go round again and read the warning signs on each one.',
    'scams.again': 'Go round again',
    'scams.flags': 'Warning signs',
    'scams.upi.who': 'Abhyas Pay (practice payment app)',
    'scams.upi.text': 'Money request from "Ravi Kumar": Ravi wants to send you ₹2,000. Enter your UPI PIN to receive the money.',
    'scams.upi.why': 'You never need a PIN to receive money. Entering your PIN here sends ₹2,000 from you.',
    'scams.upi.f': 'PIN to receive|Stranger|Unexpected money',
    'scams.shop.who': 'At the shop counter',
    'scams.shop.text': 'You buy notebooks for ₹120. The shopkeeper shows their shop\'s QR code. You scan it, check the shop name and ₹120, then enter your PIN to pay.',
    'scams.shop.why': 'Paying is the only time you enter your PIN. Check the name and the amount before you do.',
    'scams.shop.f': '',
    'scams.call.who': 'Phone call from an unknown number',
    'scams.call.text': '"I am calling from the scholarship office. You have won a ₹15,000 scholarship. Pay a ₹499 processing fee on this number today, or you will lose it."',
    'scams.call.why': 'Real scholarships never ask you to pay a fee by phone to release money. Hang up and check on the official website yourself.',
    'scams.call.f': 'Fee to get money|Deadline today|Unknown caller',
    'scams.lottery.who': 'SMS',
    'scams.lottery.text': 'Congratulations!! Your number has won ₹25 lakh in the lucky draw. Message us your bank details and pay ₹2,500 tax to claim.',
    'scams.lottery.why': 'You cannot win a draw you never entered. Asking for "tax" first is how the scam takes your money.',
    'scams.lottery.f': 'Prize you never entered|Pay first|Bank details',
    'scams.school.who': 'Class 9 parents group',
    'scams.school.text': 'Class teacher: School will stay closed tomorrow because of heavy rain. Classes start again on Thursday.',
    'scams.school.why': 'It comes from someone you know, asks for nothing, and has no link or money. This is a normal message.',
    'scams.school.f': '',
    'scams.qr.who': 'Chat about selling your old cycle',
    'scams.qr.text': 'Buyer: "I will pay ₹3,500 for the cycle. I am sending you a QR code. Scan it and enter your PIN to receive the money."',
    'scams.qr.why': 'Scanning a QR code and entering your PIN always sends money. To receive, you only share your UPI ID.',
    'scams.qr.f': 'Scan to receive|PIN to receive|Buyer in a hurry',
    'scams.bank.who': 'SMS from your bank',
    'scams.bank.text': '₹500 was paid from your account at a shop. If this was not you, call the number on the back of your card.',
    'scams.bank.why': 'A normal alert. It has no link and tells you to use the number you already have, not one in the message.',
    'scams.bank.f': '',
    'scams.job.who': 'WhatsApp message',
    'scams.job.text': 'Work from home! Earn ₹3,000 a day just by liking videos. Pay a ₹200 joining fee to start today.',
    'scams.job.why': 'Real jobs never ask you to pay to join, and nobody pays thousands for likes.',
    'scams.job.f': 'Too good to be true|Joining fee|Easy money',
    'scams.q1': 'Someone wants to "send" you money and asks you to enter your UPI PIN. What is true?',
    'scams.q1.a': 'You need a PIN to receive money', 'scams.q1.b': 'Entering the PIN sends money from you', 'scams.q1.c': 'It is safe if the amount is small',
    'scams.q1.why': 'The UPI PIN is only for paying. Receiving money never needs it.',
    'scams.q2': 'A caller says you won a scholarship but must pay a fee first. What do you do?',
    'scams.q2.a': 'Pay quickly before the deadline', 'scams.q2.b': 'Hang up and check on the official website yourself', 'scams.q2.c': 'Give them your bank details',
    'scams.q2.why': 'Scammers rush you. Real offices let you check, and never ask for fees by phone.',
    'scams.q3': 'You were cheated online. What can you do?',
    'scams.q3.a': 'Tell a parent or teacher and report it on the national cybercrime helpline, 1930', 'scams.q3.b': 'Keep it a secret', 'scams.q3.c': 'Pay the scammer more to get the money back',
    'scams.q3.why': 'Reporting fast, on 1930 or the government cybercrime website, gives the best chance to stop the money.',
  },
  hi: {
    'scams.title': 'ठगी पहचानो',
    'scams.desc': 'असली और नकली संदेश एक जैसे दिख सकते हैं। हर एक के लिए तय करो कि वह सुरक्षित है या ठगी, और ख़तरे के निशान सीखो।',
    'scams.task.all': 'सभी 8 संदेशों पर फ़ैसला करो',
    'scams.tip.all': 'देखो: जल्दबाज़ी, बिना भाग लिए इनाम, पैसे पाने के लिए फ़ीस, या पिन या OTP की माँग।',
    'scams.task.score': 'कम से कम 6 सही करो',
    'scams.tip.score': 'कुछ गलत हों तो फिर से कर सकते हैं।',
    'scams.n': '{total} में से संदेश {n}',
    'scams.safe': 'सुरक्षित', 'scams.scam': 'ठगी',
    'scams.right': 'सही, यह {verdict} है।', 'scams.wrong': 'ध्यान दो: यह {verdict} है।',
    'scams.v.safe': 'सुरक्षित', 'scams.v.scam': 'ठगी',
    'scams.next': 'अगला संदेश', 'scams.done': 'अपना स्कोर देखो',
    'scams.score': '{total} में से {n} सही।',
    'scams.score.good': 'बढ़िया पहचाना। तुम ख़तरे के निशान जानते हो।',
    'scams.score.again': 'फिर से करो और हर एक के ख़तरे के निशान पढ़ो।',
    'scams.again': 'फिर से करो',
    'scams.flags': 'ख़तरे के निशान',
    'scams.upi.who': 'अभ्यास पे (अभ्यास पेमेंट ऐप)',
    'scams.upi.text': '"रवि कुमार" की पैसे की माँग: रवि आपको ₹2,000 भेजना चाहते हैं। पैसे पाने के लिए अपना UPI पिन डालें।',
    'scams.upi.why': 'पैसे पाने के लिए कभी पिन नहीं लगता। यहाँ पिन डालने से ₹2,000 तुम्हारे खाते से चले जाएँगे।',
    'scams.upi.f': 'पैसे पाने के लिए पिन|अनजान व्यक्ति|अचानक पैसे',
    'scams.shop.who': 'दुकान के काउंटर पर',
    'scams.shop.text': 'तुम ₹120 की कॉपियाँ लेते हो। दुकानदार दुकान का QR कोड दिखाता है। तुम स्कैन करते हो, दुकान का नाम और ₹120 जाँचते हो, फिर पैसे देने के लिए पिन डालते हो।',
    'scams.shop.why': 'पिन सिर्फ़ पैसे देते समय डाला जाता है। उससे पहले नाम और रकम जाँच लो।',
    'scams.shop.f': '',
    'scams.call.who': 'अनजान नंबर से फ़ोन',
    'scams.call.text': '"मैं छात्रवृत्ति ऑफ़िस से बोल रहा हूँ। आपको ₹15,000 की छात्रवृत्ति मिली है। आज ही इस नंबर पर ₹499 प्रोसेसिंग फ़ीस भरें, वरना यह चली जाएगी।"',
    'scams.call.why': 'असली छात्रवृत्ति पैसे देने के लिए फ़ोन पर फ़ीस कभी नहीं माँगती। फ़ोन काटो और सरकारी वेबसाइट पर ख़ुद जाँचो।',
    'scams.call.f': 'पैसे पाने के लिए फ़ीस|आज ही की जल्दी|अनजान कॉलर',
    'scams.lottery.who': 'SMS',
    'scams.lottery.text': 'बधाई हो!! आपके नंबर ने लकी ड्रॉ में ₹25 लाख जीते हैं। इनाम के लिए अपने बैंक की जानकारी भेजें और ₹2,500 टैक्स भरें।',
    'scams.lottery.why': 'जिस ड्रॉ में तुमने भाग ही नहीं लिया, उसे तुम जीत नहीं सकते। पहले "टैक्स" माँगना ही ठगी का तरीका है।',
    'scams.lottery.f': 'बिना भाग लिए इनाम|पहले पैसे भरें|बैंक की जानकारी',
    'scams.school.who': 'कक्षा 9 के अभिभावकों का ग्रुप',
    'scams.school.text': 'कक्षा शिक्षक: भारी बारिश के कारण कल स्कूल बंद रहेगा। कक्षाएँ गुरुवार से फिर शुरू होंगी।',
    'scams.school.why': 'यह किसी जान-पहचान वाले से है, कुछ नहीं माँगता, और इसमें न लिंक है न पैसे की बात। यह सामान्य संदेश है।',
    'scams.school.f': '',
    'scams.qr.who': 'पुरानी साइकिल बेचने की चैट',
    'scams.qr.text': 'ख़रीदार: "मैं साइकिल के ₹3,500 दूँगा। आपको QR कोड भेज रहा हूँ। पैसे पाने के लिए स्कैन करके पिन डालें।"',
    'scams.qr.why': 'QR कोड स्कैन करके पिन डालने से हमेशा पैसे जाते हैं। पैसे पाने के लिए सिर्फ़ अपनी UPI ID बताई जाती है।',
    'scams.qr.f': 'पाने के लिए स्कैन|पाने के लिए पिन|जल्दबाज़ ख़रीदार',
    'scams.bank.who': 'तुम्हारे बैंक का SMS',
    'scams.bank.text': 'आपके खाते से एक दुकान पर ₹500 दिए गए। अगर यह आपने नहीं किया, तो अपने कार्ड के पीछे लिखे नंबर पर फ़ोन करें।',
    'scams.bank.why': 'सामान्य सूचना। इसमें कोई लिंक नहीं है और यह तुम्हारे पास पहले से मौजूद नंबर पर फ़ोन करने को कहता है, संदेश के किसी नंबर पर नहीं।',
    'scams.bank.f': '',
    'scams.job.who': 'व्हाट्सऐप संदेश',
    'scams.job.text': 'घर बैठे काम! सिर्फ़ वीडियो लाइक करके रोज़ ₹3,000 कमाएँ। आज ही शुरू करने के लिए ₹200 जॉइनिंग फ़ीस भरें।',
    'scams.job.why': 'असली नौकरी में जुड़ने के लिए पैसे नहीं देने पड़ते, और लाइक के हज़ारों रुपये कोई नहीं देता।',
    'scams.job.f': 'सच होने के लिए बहुत अच्छा|जॉइनिंग फ़ीस|आसान पैसा',
    'scams.q1': 'कोई तुम्हें पैसे "भेजना" चाहता है और UPI पिन डालने को कहता है। क्या सच है?',
    'scams.q1.a': 'पैसे पाने के लिए पिन लगता है', 'scams.q1.b': 'पिन डालने से तुम्हारे पैसे जाते हैं', 'scams.q1.c': 'रकम छोटी हो तो सुरक्षित है',
    'scams.q1.why': 'UPI पिन सिर्फ़ पैसे देने के लिए है। पैसे पाने में इसकी कभी ज़रूरत नहीं होती।',
    'scams.q2': 'कॉलर कहता है तुम्हें छात्रवृत्ति मिली है, पर पहले फ़ीस भरनी होगी। तुम क्या करोगे?',
    'scams.q2.a': 'समय-सीमा से पहले जल्दी भर दो', 'scams.q2.b': 'फ़ोन काटो और सरकारी वेबसाइट पर ख़ुद जाँचो', 'scams.q2.c': 'अपने बैंक की जानकारी दे दो',
    'scams.q2.why': 'ठग जल्दबाज़ी करवाते हैं। असली दफ़्तर जाँचने देते हैं और फ़ोन पर फ़ीस नहीं माँगते।',
    'scams.q3': 'ऑनलाइन तुम्हारे साथ ठगी हो गई। तुम क्या कर सकते हो?',
    'scams.q3.a': 'माता-पिता या शिक्षक को बताओ और राष्ट्रीय साइबर अपराध हेल्पलाइन 1930 पर शिकायत करो', 'scams.q3.b': 'किसी को मत बताओ', 'scams.q3.c': 'पैसे वापस पाने के लिए ठग को और पैसे दो',
    'scams.q3.why': '1930 या सरकारी साइबर अपराध वेबसाइट पर जल्दी शिकायत करने से पैसे रुकने की सबसे ज़्यादा संभावना होती है।',
  },
};

function render(stage, api) {
  let i = 0, right = 0;
  const answered = new Set();
  const box = h('div', { class: 'ls-scams' });

  function card() {
    const [id, icon, safe] = CASES[i];
    const result = h('div', { class: 'ls-scam-result', role: 'status' });
    const nextBtn = h('button', { class: 'k-btn k-btn--primary', hidden: true, 'data-test': 'scam-next',
      onclick: () => { i++; if (i < CASES.length) card(); else score(); } }, tx(i + 1 < CASES.length ? 'scams.next' : 'scams.done'));
    const choose = saidSafe => {
      const ok = saidSafe === safe;
      if (ok) right++;
      answered.add(id);
      // Both buttons lock, but the one the student pressed stays marked, so the answer is still visible.
      btns.forEach((b, n) => { b.disabled = true; const mine = n === (saidSafe ? 0 : 1); b.classList.toggle('is-chosen', mine); b.setAttribute('aria-pressed', String(mine)); });
      const flags = t(`scams.${id}.f`).split('|').filter(Boolean);
      result.className = `ls-scam-result ${ok ? 'is-right' : 'is-wrong'}`;
      result.replaceChildren(
        h('p', { class: 'ls-scam-verdict' }, ic(ok ? 'check' : 'alert'), t(ok ? 'scams.right' : 'scams.wrong', { verdict: t(safe ? 'scams.v.safe' : 'scams.v.scam') })),
        tx(`scams.${id}.why`, 'p'),
        flags.length ? h('div', { class: 'ls-flags' }, tx('scams.flags', 'span', { class: 'k-field-label' }), flags.map(f => h('span', { class: 'ls-flag' }, f))) : null);
      if (answered.size === CASES.length) api.complete('all');
      nextBtn.hidden = false;
      nextBtn.focus();
    };
    const btns = [
      h('button', { class: 'k-btn ls-verdict ls-verdict--safe', 'data-test': 'say-safe', onclick: () => choose(true) }, ic('check'), tx('scams.safe')),
      h('button', { class: 'k-btn ls-verdict ls-verdict--scam', 'data-test': 'say-scam', onclick: () => choose(false) }, ic('alert'), tx('scams.scam')),
    ];
    box.replaceChildren(
      h('p', { class: 'ls-quiz-count' }, t('scams.n', { n: i + 1, total: CASES.length })),
      h('div', { class: 'ls-scam-card', 'data-case': id, 'data-safe': safe ? '1' : '0', 'data-test': 'scam-card' },
        h('div', { class: 'ls-phone ls-phone--msg' },
          h('p', { class: 'ls-sms-from' }, ic(icon), tx(`scams.${id}.who`)),
          tx(`scams.${id}.text`, 'p', { class: 'ls-scam-text' })),
        h('div', { class: 'ls-scam-side' }, h('div', { class: 'ls-verdicts' }, btns), result, nextBtn)));
  }

  function score() {
    const good = right >= 6;
    if (good) api.complete('score');
    box.replaceChildren(h('div', { class: 'ls-scam-score', 'data-test': 'scam-score', 'data-right': String(right) },
      h('p', { class: 'ls-score-big' }, t('scams.score', { n: right, total: CASES.length })),
      tx(good ? 'scams.score.good' : 'scams.score.again', 'p', { class: 'k-lede' }),
      h('button', { class: 'k-btn', onclick: () => { i = 0; right = 0; card(); } }, tx('scams.again'))));
  }

  stage.replaceChildren(h('section', { class: 'k-card ls-part' }, box));
  card();
}

export default {
  id: 'scams', icon: 'shield', minutes: 8, tone: 'red', strings,
  tasks: ['all', 'score'],
  quiz: [
    { q: 'scams.q1', options: ['scams.q1.a', 'scams.q1.b', 'scams.q1.c'], answer: 1, why: 'scams.q1.why' },
    { q: 'scams.q2', options: ['scams.q2.a', 'scams.q2.b', 'scams.q2.c'], answer: 1, why: 'scams.q2.why' },
    { q: 'scams.q3', options: ['scams.q3.a', 'scams.q3.b', 'scams.q3.c'], answer: 0, why: 'scams.q3.why' },
  ],
  cases: CASES,
  render,
};
