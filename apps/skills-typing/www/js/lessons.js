// Typing lessons: English QWERTY, Hindi InScript and Hindi phonetic. All text here is written for Khoj OS.
// Drill text is made from the keys learned so far, the same every time for a lesson (seeded), so a student can
// compare tries. Pure module, no DOM: the tests import it to check that every drill only uses keys already taught.
import { QWERTY, INSCRIPT, transliterate } from './layouts.js';

function rng(seed) {
  let a = 0;
  for (const ch of String(seed)) a = (a * 31 + ch.codePointAt(0)) | 0;
  return () => {
    a = (a + 0x6D2B79F5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}
const pick = (r, arr) => arr[Math.floor(r() * arr.length)];

// ---------- English ----------
const EN_WORDS = `a an and as at ask all add ads lad sad dad fad had has hall half glass flask salad lass jag gash
dash flash shall gall gala alfa sash fall kale lake leak deal seal heal sale fail fig gift field shield
the of to in is it its on or for are was with his her they this that from have not but what were when your
said there use each which she do how their will up other about out many then them these so some would make
like him into time look two more write go see number no way could people my than first water been call who
oil now find long down day did get come made may part over new sound take only little work know place year
live me back give most very after thing our just name good sentence man think say great where help through
much before line right too mean old any same tell boy follow came want show also around form three small set
put end does another well large must big even such because turn here why ask went men read need land different
home us move try kind hand picture again change off play spell air away animal house point page letter mother
answer found study still learn should india world high every near food between own below country plant last
school father keep tree never start city earth eye light thought head under story saw left few while along
might close something seem next hard open example begin life always those both paper together got group often
run important until children side feet car mile night walk white sea began grow took river four carry state
once book hear stop without second later miss idea enough eat face watch far real almost let above girl
sometimes mountain cut young talk soon list song being leave family quick quiet zebra zero jump jungle quiz
queen box fox mix six lazy jazz value voice visit village vote every seven never over very give`.split(/\s+/);

const EN_SENTENCES = [
  'The sun rises in the east. We drink water from the well. My bag is blue and red. The cat sleeps on the warm wall. Ravi plays the flute at dusk.',
  'Please close the door when you leave. Our teacher gave us a map of India. The train to Patna is late again today. Anita won the first prize in the quiz.',
  'Class 9 has 42 students, and 21 of them are girls. The fair opens at 10:30 and closes at 6:00. Can you finish the test in 15 minutes? Yes, I can!',
];

export const EN_PARAGRAPHS = [
  'Every morning the school bus stops at the end of our lane. Meena waves to the driver and climbs in with her friends. They talk about the science fair, the cricket match and the new library books. By the time the bus reaches the gate, everyone has a plan for the day.',
  'A computer is a patient teacher. It does not mind if you make a mistake ten times. Keep your fingers on the home row, look at the screen and not at the keys, and type slowly at first. Speed comes later, on its own, once your hands know the way.',
  'Our village has a small pond near the temple. In the rainy season frogs sing all night and the water rises up to the steps. In summer the pond shrinks and the buffaloes stand in the mud to stay cool. Grandfather says the pond has seen a hundred summers.',
  'Rohan saved two rupees every day for a whole year. When the fair came to town he had seven hundred and thirty rupees in his tin box. He bought a kite, a book of puzzles and a gift for his sister, and he still had money left for next year.',
  'The weather report said there would be heavy rain in the evening. Farmers covered the harvested wheat with plastic sheets, shopkeepers moved their goods inside and children ran home early. The storm came at six, with thunder that shook the windows.',
];

// ---------- Hindi ----------
const HI_WORDS = `कर तक पर रोक पेट चोर टोक केतु पुर कप तप टिकट करते रुको चुप करो पिट कुटी तोप कोट चुटकी टोपी
पिता माता काम नाम राम दिन रात घर जल कल आज बात हाथ पानी खाना गाना सब अब जब तब कब बहुत हम तुम वह यह
है हैं था थी थे को से में की का के लोग देश भारत गाँव शहर पेड़ फूल फल किताब कलम बच्चे शिक्षक छात्र कक्षा
परीक्षा गणित विज्ञान हिंदी खेल मैदान सुबह शाम नदी पहाड़ बादल बारिश सूरज चाँद तारे हवा मिट्टी किसान खेत
अनाज दूध रोटी दाल चावल मेला त्योहार दीवाली होली मित्र परिवार दादी नानी भाई बहन सीखना लिखना पढ़ना पढ़ाई
अभ्यास समय सही गलत धीरे अच्छा सुंदर बड़ा छोटा नया पुराना पहला दूसरा तीसरा एक दो तीन चार पाँच ऊपर नीचे
ओर इधर उधर उत्तर प्रश्न ज्ञान क्षेत्र श्रम त्रिकोण ऋतु ठंडा ढोल झरना घंटा धन छत फसल भोजन ईमानदार ऐनक औरत
ओस इमली एकता उड़ान आम ईख ऊन ऐसा औजार इतना उठो आओ जाओ पाठ बाग दरवाज़ा कमरा मेज़ कुरसी बोतल डिब्बा
गुड़िया रेल बस साइकिल डाक टिकट पोस्ट कागज़ रंग लाल पीला नीला हरा काला सफ़ेद गुलाबी तोता मोर कोयल कौआ
चिड़िया गाय भैंस बकरी घोड़ा हाथी शेर बंदर मछली कछुआ तितली कमल गुलाब गेंदा तुलसी नीम पीपल आम केला`.split(/\s+/).map(w => w.normalize('NFD'));

const HI_SENTENCES = [
  'हम रोज़ सुबह विद्यालय जाते हैं। मेरी कक्षा में चालीस बच्चे पढ़ते हैं। किसान खेत में गेहूँ बोता है।',
  'बारिश के बाद आसमान में इंद्रधनुष निकला। दादी हमें रात को कहानी सुनाती हैं। कंप्यूटर पर रोज़ दस मिनट अभ्यास करो।',
].map(s => s.normalize('NFD'));

const HI_PARAGRAPHS = [
  'हमारे गाँव के पास एक छोटी नदी बहती है। गर्मी में उसका पानी कम हो जाता है, पर बरसात में वह किनारों तक भर जाती है। शाम को बच्चे नदी के किनारे खेलते हैं और बड़े लोग पेड़ की छाँव में बैठकर बातें करते हैं।',
  'टाइप करना सीखने में धीरज चाहिए। पहले दिन उँगलियाँ धीरे चलती हैं और गलतियाँ भी होती हैं। रोज़ थोड़ा अभ्यास करो, स्क्रीन पर देखो और कीबोर्ड पर नहीं। कुछ ही हफ़्तों में हाथ अपने आप सही अक्षर पर पहुँचने लगेंगे।',
  'विद्यालय के पुस्तकालय में अब नई किताबें आई हैं। उनमें कहानियाँ, कविताएँ, विज्ञान के प्रयोग और भारत के इतिहास की बातें हैं। हर बच्चा हफ़्ते में दो किताबें घर ले जा सकता है।',
].map(s => s.normalize('NFD'));

// Phonetic: [roman as typed, Devanagari it makes]. The tests check transliterate(roman) === Devanagari.
const PH = {
  p1: [['kamal', 'कमल'], ['nagar', 'नगर'], ['jab', 'जब'], ['tab', 'तब'], ['kab', 'कब'], ['sab', 'सब'], ['kal', 'कल'],
    ['jal', 'जल'], ['pal', 'पल'], ['man', 'मन'], ['bas', 'बस'], ['mat', 'मत'], ['namak', 'नमक'], ['kalam', 'कलम'],
    ['kasam', 'कसम'], ['gagan', 'गगन']],
  p2: [['naam', 'नाम'], ['kaam', 'काम'], ['raat', 'रात'], ['baat', 'बात'], ['paanee', 'पानी'], ['deepak', 'दीपक'],
    ['sooraj', 'सूरज'], ['kitaab', 'किताब'], ['dukaan', 'दुकान'], ['pustak', 'पुस्तक'], ['mitra', 'मित्र'], ['tum', 'तुम'],
    ['gulaab', 'गुलाब'], ['jaadoo', 'जादू'], ['neelaa', 'नीला'], ['peelaa', 'पीला']],
  p3: [['melaa', 'मेला'], ['ret', 'रेत'], ['sev', 'सेव'], ['pair', 'पैर'], ['mor', 'मोर'], ['log', 'लोग'], ['bol', 'बोल'],
    ['roz', 'रोज़'], ['kaun', 'कौन'], ['aur', 'और'], ['nau', 'नौ'], ['sau', 'सौ'], ['ek', 'एक'], ['do', 'दो'],
    ['os', 'ओस'], ['aisaa', 'ऐसा']],
  p4: [['khel', 'खेल'], ['ghar', 'घर'], ['chhat', 'छत'], ['jharanaa', 'झरना'], ['thaalee', 'थाली'], ['dhan', 'धन'],
    ['phool', 'फूल'], ['bhaarat', 'भारत'], ['bhaaee', 'भाई'], ['dhoop', 'धूप'], ['khaanaa', 'खाना'], ['kachchaa', 'कच्चा']],
  p5: [['pyaar', 'प्यार'], ['namaste', 'नमस्ते'], ['prashn', 'प्रश्न'], ['vidyaalay', 'विद्यालय'], ['shikshak', 'शिक्षक'],
    ['kshetra', 'क्षेत्र'], ['gyaan', 'ज्ञान'], ['chhaatra', 'छात्र'], ['satya', 'सत्य'], ['svaagat', 'स्वागत'],
    ['kRipayaa', 'कृपया']],
  p6: [['hiMdee', 'हिंदी'], ['aMk', 'अंक'], ['saMsaar', 'संसार'], ['TamaaTar', 'टमाटर'], ['Dibbaa', 'डिब्बा'],
    ['ghaMTaa', 'घंटा'], ['ThaMDaa', 'ठंडा'], ['maa~', 'माँ'], ['gaa~v', 'गाँव'], ['aa~kh', 'आँख'], ['kaaraN', 'कारण']],
  p7: [['ham', 'हम'], ['roz', 'रोज़'], ['vidyaalay', 'विद्यालय'], ['jaate', 'जाते'], ['haiM.', 'हैं।'],
    ['meraa', 'मेरा'], ['naam', 'नाम'], ['roohee', 'रूही'], ['hai.', 'है।'],
    ['kisaan', 'किसान'], ['khet', 'खेत'], ['meM', 'में'], ['kaam', 'काम'], ['karataa', 'करता'], ['hai.', 'है।'],
    ['aaj', 'आज'], ['mausam', 'मौसम'], ['bahut', 'बहुत'], ['achchhaa', 'अच्छा'], ['hai.', 'है।'],
    ['kRipayaa', 'कृपया'], ['dheere', 'धीरे'], ['boliye.', 'बोलिये।']],
};
export const PHONETIC_PAIRS = PH;

// ---------- Lesson lists ----------
const T = (en, hi) => ({ en, hi });

// English drills: each step adds keys (as characters).
const EN_STEPS = [
  ['home', 'fj', T('F and J', 'F और J')], ['home', 'dk', T('D and K', 'D और K')], ['home', 'sl', T('S and L', 'S और L')],
  ['home', 'a;', T('A and ;', 'A और ;')], ['home', 'gh', T('G and H', 'G और H')], ['home', '', T('Home row words', 'होम रो के शब्द')],
  ['top', 'ei', T('E and I', 'E और I')], ['top', 'ru', T('R and U', 'R और U')], ['top', 'ty', T('T and Y', 'T और Y')],
  ['top', 'wo', T('W and O', 'W और O')], ['top', 'qp', T('Q and P', 'Q और P')], ['top', '', T('Top row words', 'ऊपर की पंक्ति के शब्द')],
  ['bottom', 'vm', T('V and M', 'V और M')], ['bottom', 'c,', T('C and comma', 'C और कॉमा')], ['bottom', 'x.', T('X and full stop', 'X और फ़ुल स्टॉप')],
  ['bottom', 'z/', T('Z and /', 'Z और /')], ['bottom', 'bn', T('B and N', 'B और N')], ['bottom', '', T('All letters', 'सभी अक्षर')],
];

function enDrill(id, allowed, fresh) {
  const r = rng(id), out = [];
  const letters = [...allowed].filter(c => /[a-z]/.test(c));
  const fr = [...fresh].filter(c => c !== ' ');
  if (fr.length) {
    for (const c of fr) out.push(c.repeat(3));
    for (let i = 0; i < 6; i++) out.push(Array.from({ length: 3 }, () => pick(r, fr)).join(''));
    for (let i = 0; i < 6; i++) out.push(Array.from({ length: 2 + Math.floor(r() * 3) }, () => pick(r, i % 2 ? fr : letters)).join(''));
  }
  const words = EN_WORDS.filter(w => [...w].every(c => allowed.has(c)));
  const fav = words.filter(w => fr.some(c => w.includes(c)));
  for (let i = 0; i < 14 && words.length; i++) out.push(pick(r, fav.length && i % 3 !== 2 ? fav : words));
  while (out.length < 24) out.push(Array.from({ length: 3 + Math.floor(r() * 3) }, () => pick(r, letters)).join(''));
  return out.join(' ');
}

function buildEnglish() {
  const list = [];
  const allowed = new Set([' ']);
  EN_STEPS.forEach(([stage, keys, title], i) => {
    for (const c of keys) allowed.add(c);
    const id = `en-${String(i + 1).padStart(2, '0')}`;
    list.push({ id, layout: 'en', stage, title, kind: 'drill', keys: [...keys], allowed: new Set(allowed),
      text: enDrill(id, allowed, keys) });
  });
  const r = rng('en-caps');
  const names = ['India', 'Delhi', 'Asha', 'Kiran', 'Mumbai', 'Ganga', 'Hindi', 'Monday', 'Patna', 'Ravi', 'Lucknow',
    'Kerala', 'Sunday', 'Omar', 'Bihar', 'Jaipur', 'Zoya', 'Varanasi', 'Quila', 'Yamuna'];
  list.push({ id: 'en-19', layout: 'en', stage: 'shift', kind: 'drill', title: T('Capital letters', 'बड़े अक्षर (कैपिटल)'),
    keys: ['Shift'], text: Array.from({ length: 22 }, () => pick(r, names)).join(' ') });
  const r2 = rng('en-num');
  list.push({ id: 'en-20', layout: 'en', stage: 'shift', kind: 'drill', title: T('Numbers 1 to 5', 'अंक 1 से 5'), keys: [...'12345'],
    text: ['111 222 333 444 555', ...Array.from({ length: 18 }, () => Array.from({ length: 1 + Math.floor(r2() * 3) }, () => pick(r2, [...'12345'])).join(''))].join(' ') });
  list.push({ id: 'en-21', layout: 'en', stage: 'shift', kind: 'drill', title: T('Numbers 6 to 0', 'अंक 6 से 0'), keys: [...'67890'],
    text: ['666 777 888 999 000', ...Array.from({ length: 18 }, () => Array.from({ length: 1 + Math.floor(r2() * 3) }, () => pick(r2, [...'1234567890'])).join(''))].join(' ') });
  list.push({ id: 'en-22', layout: 'en', stage: 'shift', kind: 'drill', title: T('Punctuation', 'विराम चिह्न'), keys: [...'\'"?!-:'],
    text: 'yes? no! well-known don\'t it\'s "hello" time: 10:30 why? stop! twenty-one "quick" can\'t "done" ready? go! up-to-date note: we\'re here.' });
  const rw = rng('en-words');
  list.push({ id: 'en-23', layout: 'en', stage: 'words', kind: 'words', title: T('Common words 1', 'आम शब्द 1'),
    text: Array.from({ length: 30 }, (_, i) => EN_WORDS[40 + ((i * 7) % 120)]).join(' ') });
  list.push({ id: 'en-24', layout: 'en', stage: 'words', kind: 'words', title: T('Common words 2', 'आम शब्द 2'),
    text: Array.from({ length: 30 }, () => pick(rw, EN_WORDS.slice(160))).join(' ') });
  EN_SENTENCES.forEach((s, i) => list.push({ id: `en-${25 + i}`, layout: 'en', stage: 'sentences', kind: 'sentences',
    title: T(`Sentences ${i + 1}`, `वाक्य ${i + 1}`), text: s }));
  for (const [i, m] of [[1, 1], [2, 3], [3, 5]]) {
    list.push({ id: `en-t${i}`, layout: 'en', stage: 'timed', kind: 'timed', minutes: m,
      title: T(`${m}-minute test`, `${m} मिनट की परीक्षा`), text: timedText(EN_PARAGRAPHS, i, m) });
  }
  return list;
}

function timedText(paras, seed, minutes) {
  // Enough text for 80 words a minute; the test stops on time, not at the end.
  const out = [];
  let n = 0, i = seed;
  while (n < minutes * 80 * 6 + 200) { const p = paras[i++ % paras.length]; out.push(p); n += p.length + 1; }
  return out.join(' ');
}

// InScript: steps add (code, shifted) pairs.
const IS_STEPS = [
  ['home', 'KeyK KeyJ', T('क and र', 'क और र')], ['home', 'KeyL KeyH', T('त and प', 'त और प')],
  ['home', 'Semicolon Quote', T('च and ट', 'च और ट')], ['home', 'KeyF KeyD', T('ि and ्', 'ि और ्')],
  ['home', 'KeyA KeyS KeyG', T('ो, े and ु', 'ो, े और ु')], ['home', '', T('Home row words', 'होम रो के शब्द')],
  ['top', 'KeyE KeyR KeyT', T('ा, ी and ू', 'ा, ी और ू')], ['top', 'KeyY KeyU', T('ब and ह', 'ब और ह')],
  ['top', 'KeyI KeyO', T('ग and द', 'ग और द')], ['top', 'KeyP BracketLeft BracketRight', T('ज, ड and ़', 'ज, ड और ़')],
  ['top', 'KeyQ KeyW', T('ौ and ै', 'ौ और ै')], ['top', '', T('Top row words', 'ऊपर की पंक्ति के शब्द')],
  ['bottom', 'KeyC KeyV', T('म and न', 'म और न')], ['bottom', 'KeyB KeyN', T('व and ल', 'व और ल')],
  ['bottom', 'KeyM Slash', T('स and य', 'स और य')], ['bottom', 'KeyX', T('Anusvara ं', 'अनुस्वार ं')],
  ['shift', '+KeyD +KeyE +KeyF +KeyR +KeyG +KeyT +KeyS +KeyW +KeyA +KeyQ +KeyX', T('Vowels (Shift)', 'स्वर (Shift)')],
  ['shift', '+KeyK +KeyL +KeyH +KeyY +Period', T('ख थ फ भ and ।', 'ख थ फ भ और ।')],
  ['shift', '+KeyI +KeyO +KeyP +Semicolon +Quote +BracketLeft', T('घ ध झ छ ठ ढ', 'घ ध झ छ ठ ढ')],
  ['shift', '+KeyM +Comma +KeyC +Digit3 +Digit5 +Digit6 +Digit7 +Digit8', T('श ष ण and joined letters', 'श ष ण और संयुक्त अक्षर')],
];

function hiDrill(id, allowed, freshChars) {
  const r = rng(id), out = [];
  const cons = [...allowed].filter(c => /[\u0915-\u0939]/.test(c));
  const matras = [...allowed].filter(c => /[\u093E-\u094C]/.test(c));
  const fresh = freshChars.filter(c => c !== ' ');
  const syl = (c) => c + (matras.length && r() < 0.6 ? pick(r, matras) : '');
  if (fresh.length) {
    for (const c of fresh) {
      const isCons = /[\u0915-\u0939]/.test(c), isMark = /[\u093E-\u094D\u0901-\u0903\u093C]/.test(c);
      if (isCons) out.push(c + c, c + pick(r, cons));
      else if (isMark && cons.length) out.push(pick(r, cons) + c, pick(r, cons) + c + pick(r, cons));
      else out.push(c, c);
    }
    for (let i = 0; i < 6 && cons.length; i++) out.push(syl(pick(r, cons)) + syl(pick(r, cons)));
  }
  const words = HI_WORDS.filter(w => [...w].every(c => allowed.has(c)));
  const fav = words.filter(w => fresh.some(c => w.includes(c)));
  for (let i = 0; i < 14 && words.length; i++) out.push(pick(r, fav.length && i % 3 !== 2 ? fav : words));
  while (out.length < 22 && cons.length) out.push(syl(pick(r, cons)) + syl(pick(r, cons)));
  return out.join(' ');
}

function buildInscript() {
  const list = [];
  const allowed = new Set([' ']);
  IS_STEPS.forEach(([stage, keys, title], i) => {
    const fresh = [];
    for (const k of keys.split(' ').filter(Boolean)) {
      const shift = k.startsWith('+'), code = k.replace('+', '');
      const s = INSCRIPT[code][shift ? 1 : 0];
      for (const c of s) { allowed.add(c); fresh.push(c); }
    }
    const id = `is-${String(i + 1).padStart(2, '0')}`;
    list.push({ id, layout: 'inscript', stage, title, kind: 'drill', keys: fresh, allowed: new Set(allowed),
      text: hiDrill(id, allowed, fresh) });
  });
  const rw = rng('is-words');
  list.push({ id: 'is-21', layout: 'inscript', stage: 'words', kind: 'words', title: T('Common words', 'आम शब्द'),
    text: Array.from({ length: 26 }, () => pick(rw, HI_WORDS)).join(' ') });
  HI_SENTENCES.forEach((s, i) => list.push({ id: `is-${22 + i}`, layout: 'inscript', stage: 'sentences', kind: 'sentences',
    title: T(`Sentences ${i + 1}`, `वाक्य ${i + 1}`), text: s }));
  for (const [i, m] of [[1, 1], [2, 3]]) {
    list.push({ id: `is-t${i}`, layout: 'inscript', stage: 'timed', kind: 'timed', minutes: m,
      title: T(`${m}-minute test`, `${m} मिनट की परीक्षा`), text: timedText(HI_PARAGRAPHS, i, m) });
  }
  return list;
}

function buildPhonetic() {
  const titles = {
    p1: T('Letters with a', '"अ" वाले अक्षर'), p2: T('Long vowels aa, ee, oo', 'लंबे स्वर aa, ee, oo'),
    p3: T('e, ai, o, au', 'e, ai, o, au'), p4: T('kh, gh, chh, bh…', 'kh, gh, chh, bh…'),
    p5: T('Joined letters', 'संयुक्त अक्षर'), p6: T('Bindu, chandrabindu, T and D', 'बिंदु, चंद्रबिंदु, ट और ड'),
    p7: T('Sentences', 'वाक्य'),
  };
  const stage = { p1: 'basics', p2: 'basics', p3: 'basics', p4: 'letters', p5: 'letters', p6: 'letters', p7: 'sentences' };
  const list = Object.entries(PH).map(([k, pairs]) => {
    const r = rng('ph-' + k);
    const seq = k === 'p7' ? pairs : Array.from({ length: 18 }, (_, i) => (i < pairs.length ? pairs[i] : pick(r, pairs)));
    return { id: 'ph-0' + k.slice(1), layout: 'phonetic', stage: stage[k], kind: k === 'p7' ? 'sentences' : 'words',
      title: titles[k], words: seq.map(([ro, de]) => ({ roman: ro, deva: de.normalize('NFD') })) };
  });
  const all = Object.values(PH).flat();
  const r = rng('ph-t1');
  const words = [...PH.p7, ...Array.from({ length: 160 }, () => pick(r, all))];
  list.push({ id: 'ph-t1', layout: 'phonetic', stage: 'timed', kind: 'timed', minutes: 1, title: T('1-minute test', '1 मिनट की परीक्षा'),
    words: words.map(([ro, de]) => ({ roman: ro, deva: de.normalize('NFD') })) });
  for (const l of list) l.text = l.words.map(w => w.roman).join(' ');
  return list;
}

export const LESSONS = [...buildEnglish(), ...buildInscript(), ...buildPhonetic()];
export const byId = (id) => LESSONS.find(l => l.id === id);
export const lessonsFor = (layout) => LESSONS.filter(l => l.layout === layout);

export const STAGES = {
  en: ['home', 'top', 'bottom', 'shift', 'words', 'sentences', 'timed'],
  inscript: ['home', 'top', 'bottom', 'shift', 'words', 'sentences', 'timed'],
  phonetic: ['basics', 'letters', 'sentences', 'timed'],
};

/** A drill made from the keys a student misses or is slow on. `weak` is a list of characters. */
export function weakDrill(layout, weak) {
  const r = rng('weak-' + weak.join(''));
  const out = [];
  if (layout === 'en') {
    const pool = EN_WORDS.filter(w => weak.some(c => w.includes(c.toLowerCase())));
    for (const c of weak) out.push(c.repeat(3), c + ' ' + c);
    for (let i = 0; i < 24 && pool.length; i++) out.push(pick(r, pool));
    return out.join(' ');
  }
  if (layout === 'inscript') {
    const pool = HI_WORDS.filter(w => weak.some(c => w.includes(c)));
    for (const c of weak) out.push(/[\u0915-\u0939]/.test(c) ? c + c : 'क' + c);
    for (let i = 0; i < 22 && pool.length; i++) out.push(pick(r, pool));
    return out.join(' ');
  }
  const all = Object.values(PH).flat();
  const pool = all.filter(([ro]) => weak.some(c => ro.includes(c)));
  return { words: Array.from({ length: 20 }, () => pick(r, pool.length ? pool : all)).map(([ro, de]) => ({ roman: ro, deva: de.normalize('NFD') })) };
}

export { transliterate, QWERTY };
