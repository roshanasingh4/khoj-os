// Typing lessons: English QWERTY, and InScript and phonetic for Hindi, Marathi, Gujarati, Bengali, Tamil, Telugu and
// Kannada. All text here is written for Khoj OS (the other languages' text is in indic.js). Drill text is made from
// the keys learned so far, the same every time for a lesson (seeded), so a student can compare tries. Pure module, no
// DOM: the tests import it to check that every drill only uses keys already taught.
// Titles are { key, vars } (a catalog message, i18n/<locale>.json) or { text } (letters, the same in every language).
import { QWERTY, INSCRIPT, INDIC, SCRIPT, inscriptTable, layoutId, layoutInfo, transliterate } from './layouts.js';
import { INDIC_TEXT } from './indic.js';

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
const K = (key, vars = {}) => ({ key, vars });
const X = (text) => ({ text });

// English drills: each step adds keys (as characters).
const EN_STEPS = [
  ['home', 'fj', K('lesson.and2', { a: 'F', b: 'J' })], ['home', 'dk', K('lesson.and2', { a: 'D', b: 'K' })],
  ['home', 'sl', K('lesson.and2', { a: 'S', b: 'L' })], ['home', 'a;', K('lesson.and2', { a: 'A', b: ';' })],
  ['home', 'gh', K('lesson.and2', { a: 'G', b: 'H' })], ['home', '', K('lesson.homewords')],
  ['top', 'ei', K('lesson.and2', { a: 'E', b: 'I' })], ['top', 'ru', K('lesson.and2', { a: 'R', b: 'U' })],
  ['top', 'ty', K('lesson.and2', { a: 'T', b: 'Y' })], ['top', 'wo', K('lesson.and2', { a: 'W', b: 'O' })],
  ['top', 'qp', K('lesson.and2', { a: 'Q', b: 'P' })], ['top', '', K('lesson.topwords')],
  ['bottom', 'vm', K('lesson.and2', { a: 'V', b: 'M' })], ['bottom', 'c,', K('lesson.comma', { a: 'C' })],
  ['bottom', 'x.', K('lesson.stop', { a: 'X' })], ['bottom', 'z/', K('lesson.and2', { a: 'Z', b: '/' })],
  ['bottom', 'bn', K('lesson.and2', { a: 'B', b: 'N' })], ['bottom', '', K('lesson.allletters')],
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
  list.push({ id: 'en-19', layout: 'en', stage: 'shift', kind: 'drill', title: K('lesson.caps'),
    keys: ['Shift'], text: Array.from({ length: 22 }, () => pick(r, names)).join(' ') });
  const r2 = rng('en-num');
  list.push({ id: 'en-20', layout: 'en', stage: 'shift', kind: 'drill', title: K('lesson.numbers', { from: 1, to: 5 }), keys: [...'12345'],
    text: ['111 222 333 444 555', ...Array.from({ length: 18 }, () => Array.from({ length: 1 + Math.floor(r2() * 3) }, () => pick(r2, [...'12345'])).join(''))].join(' ') });
  list.push({ id: 'en-21', layout: 'en', stage: 'shift', kind: 'drill', title: K('lesson.numbers', { from: 6, to: 0 }), keys: [...'67890'],
    text: ['666 777 888 999 000', ...Array.from({ length: 18 }, () => Array.from({ length: 1 + Math.floor(r2() * 3) }, () => pick(r2, [...'1234567890'])).join(''))].join(' ') });
  list.push({ id: 'en-22', layout: 'en', stage: 'shift', kind: 'drill', title: K('lesson.punct'), keys: [...'\'"?!-:'],
    text: 'yes? no! well-known don\'t it\'s "hello" time: 10:30 why? stop! twenty-one "quick" can\'t "done" ready? go! up-to-date note: we\'re here.' });
  const rw = rng('en-words');
  list.push({ id: 'en-23', layout: 'en', stage: 'words', kind: 'words', title: K('lesson.common', { no: 1 }),
    text: Array.from({ length: 30 }, (_, i) => EN_WORDS[40 + ((i * 7) % 120)]).join(' ') });
  list.push({ id: 'en-24', layout: 'en', stage: 'words', kind: 'words', title: K('lesson.common', { no: 2 }),
    text: Array.from({ length: 30 }, () => pick(rw, EN_WORDS.slice(160))).join(' ') });
  EN_SENTENCES.forEach((s, i) => list.push({ id: `en-${25 + i}`, layout: 'en', stage: 'sentences', kind: 'sentences',
    title: K('lesson.sentences', { no: i + 1 }), text: s }));
  for (const [i, m] of [[1, 1], [2, 3], [3, 5]]) {
    list.push({ id: `en-t${i}`, layout: 'en', stage: 'timed', kind: 'timed', minutes: m,
      title: K('lesson.test', { m }), text: timedText(EN_PARAGRAPHS, i, m) });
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

// InScript: steps add keys (code, or +code for Shift). The key positions are the same in every InScript layout, so
// the other languages use the same steps with their own letters (titles then list the letters).
const IS_STEPS = [
  ['home', 'KeyK KeyJ', K('lesson.and2', { a: 'क', b: 'र' })], ['home', 'KeyL KeyH', K('lesson.and2', { a: 'त', b: 'प' })],
  ['home', 'Semicolon Quote', K('lesson.and2', { a: 'च', b: 'ट' })], ['home', 'KeyF KeyD', K('lesson.and2', { a: 'ि', b: '्' })],
  ['home', 'KeyA KeyS KeyG', K('lesson.andN', { list: 'ो, े', last: 'ु' })], ['home', '', K('lesson.homewords')],
  ['top', 'KeyE KeyR KeyT', K('lesson.andN', { list: 'ा, ी', last: 'ू' })], ['top', 'KeyY KeyU', K('lesson.and2', { a: 'ब', b: 'ह' })],
  ['top', 'KeyI KeyO', K('lesson.and2', { a: 'ग', b: 'द' })], ['top', 'KeyP BracketLeft BracketRight', K('lesson.andN', { list: 'ज, ड', last: '़' })],
  ['top', 'KeyQ KeyW', K('lesson.and2', { a: 'ौ', b: 'ै' })], ['top', '', K('lesson.topwords')],
  ['bottom', 'KeyC KeyV', K('lesson.and2', { a: 'म', b: 'न' })], ['bottom', 'KeyB KeyN', K('lesson.and2', { a: 'व', b: 'ल' })],
  ['bottom', 'KeyM Slash', K('lesson.and2', { a: 'स', b: 'य' })], ['bottom', 'KeyX', K('lesson.anusvara', { a: 'ं' })],
  ['shift', '+KeyD +KeyE +KeyF +KeyR +KeyG +KeyT +KeyS +KeyW +KeyA +KeyQ +KeyX', K('lesson.vowels.shift')],
  ['shift', '+KeyK +KeyL +KeyH +KeyY +Period', K('lesson.andN', { list: 'ख थ फ भ', last: '।' })],
  ['shift', '+KeyI +KeyO +KeyP +Semicolon +Quote +BracketLeft', X('घ ध झ छ ठ ढ')],
  // Joined letters are typed as the OS types them (xkb in(deva)): letter, virama (्), letter.
  ['shift', '+KeyM +Comma +KeyC', K('lesson.joined.with', { list: 'श ष ण' }), ['क्ष', 'त्र', 'श्र', 'प्र', 'क्र', 'स्त', 'द्य', 'न्ह']],
];
// Steps whose title names Hindi letters; for other languages the title is made from their letters.
const GENERIC_TITLE = new Set(['lesson.homewords', 'lesson.topwords', 'lesson.vowels.shift']);

// Letters of a script by their offset in its Unicode block (the same offsets in every Indian script).
const isCons = (base, c) => { const o = c.codePointAt(0) - base; return (o >= 0x15 && o <= 0x39) || (o >= 0x58 && o <= 0x5F); };
const isMatra = (base, c) => { const o = c.codePointAt(0) - base; return o >= 0x3E && o <= 0x4C; };
const isMark = (base, c) => { const o = c.codePointAt(0) - base; return (o >= 0x3E && o <= 0x4D) || (o >= 0x01 && o <= 0x03) || o === 0x3C || o === 0x55 || o === 0x56; };

function indicDrill(id, lang, allowed, freshChars, wordList) {
  const base = SCRIPT[lang].base;
  const r = rng(id), out = [];
  const cons = [...allowed].filter(c => isCons(base, c));
  const matras = [...allowed].filter(c => isMatra(base, c));
  const fresh = freshChars.filter(c => c !== ' ');
  const syl = (c) => c + (matras.length && r() < 0.6 ? pick(r, matras) : '');
  if (fresh.length) {
    for (const c of fresh) {
      const first = [...c][0];
      if (isCons(base, first)) out.push(c + c, c + (cons.length ? pick(r, cons) : ''));
      else if (isMark(base, first) && cons.length) out.push(pick(r, cons) + c, pick(r, cons) + c + pick(r, cons));
      else out.push(c, c);
    }
    for (let i = 0; i < 6 && cons.length; i++) out.push(syl(pick(r, cons)) + syl(pick(r, cons)));
  }
  const words = wordList.filter(w => [...w].every(c => allowed.has(c)));
  const fav = words.filter(w => fresh.some(c => w.includes(c.normalize('NFD'))));
  for (let i = 0; i < 14 && words.length; i++) out.push(pick(r, fav.length && i % 3 !== 2 ? fav : words));
  while (out.length < 22 && cons.length) out.push(syl(pick(r, cons)) + syl(pick(r, cons)));
  return out.join(' ').normalize('NFD');
}

/** The words, sentences and timed-test paragraphs of a language, in its script (NFD). */
function textOf(lang) {
  const nfd = (a) => a.map(x => x.normalize('NFD'));
  if (lang === 'hi') return { words: nfd(HI_WORDS), sentences: nfd(HI_SENTENCES), paragraphs: nfd(HI_PARAGRAPHS) };
  const t = INDIC_TEXT[lang];
  const sent = t.sentences.map(([, n]) => n.normalize('NFD'));
  return {
    words: t.words.map(([, n]) => n.normalize('NFD')),
    sentences: [sent.slice(0, 3).join(' '), sent.slice(3).join(' ')],
    paragraphs: [sent.join(' '), [...sent.slice(2), ...sent.slice(0, 2)].join(' ')],
  };
}

function lettersTitle(chars) {
  const c = chars.filter(x => x !== ' ');
  if (c.length === 1) return X(c[0]);
  if (c.length === 2) return K('lesson.and2', { a: c[0], b: c[1] });
  if (c.length <= 4) return K('lesson.andN', { list: c.slice(0, -1).join(', '), last: c[c.length - 1] });
  return X(c.join(' '));
}

function buildInscript(lang) {
  const list = [];
  const layout = layoutId('inscript', lang);
  const pre = lang === 'hi' ? 'is' : `${lang}-is`;
  const table = inscriptTable(lang);
  const base = SCRIPT[lang].base;
  const { words, sentences, paragraphs } = textOf(lang);
  const usable = (s) => s && [...s].some(c => { const o = c.codePointAt(0) - base; return (o >= 0 && o < 0x80) || c === '।'; });
  const allowed = new Set([' ']);
  let n = 0;
  IS_STEPS.forEach(([stage, keys, title, joined]) => {
    const fresh = [];
    for (const k of keys.split(' ').filter(Boolean)) {
      const shift = k.startsWith('+'), code = k.replace('+', '');
      const s = table[code]?.[shift ? 1 : 0];
      if (!usable(s)) continue;
      fresh.push(s);
      for (const c of s.normalize('NFD')) allowed.add(c);
    }
    if (keys && !fresh.length) return; // this layout has nothing on these keys
    const id = `${pre}-${String(++n).padStart(2, '0')}`;
    const t = lang === 'hi' || GENERIC_TITLE.has(title.key) ? title : (fresh.length ? lettersTitle(fresh) : title);
    // Devanagari (hi, mr): the joined-letters step starts with the common conjuncts, made with the virama key.
    const extra = joined && base === 0x0900 ? joined.flatMap(j => [j, j + 'ा']).join(' ').normalize('NFD') + ' ' : '';
    list.push({ id, layout, stage, title: t, kind: 'drill', keys: fresh, allowed: new Set(allowed),
      text: extra + indicDrill(id, lang, allowed, fresh, words) });
  });
  const rw = rng(`${pre}-words`);
  list.push({ id: `${pre}-${String(++n).padStart(2, '0')}`, layout, stage: 'words', kind: 'words', title: K('lesson.commonwords'),
    text: Array.from({ length: 26 }, () => pick(rw, words)).join(' ') });
  sentences.forEach((s, i) => list.push({ id: `${pre}-${String(++n).padStart(2, '0')}`, layout, stage: 'sentences', kind: 'sentences',
    title: K('lesson.sentences', { no: i + 1 }), text: s }));
  for (const [i, m] of [[1, 1], [2, 3]]) {
    list.push({ id: `${pre}-t${i}`, layout, stage: 'timed', kind: 'timed', minutes: m,
      title: K('lesson.test', { m }), text: timedText(paragraphs, i, m) });
  }
  return list;
}

const word = (lang) => ([ro, na]) => ({ roman: ro, deva: na.normalize('NFD'), lang });

function buildPhoneticHindi() {
  const titles = {
    p1: K('lesson.ph.a'), p2: K('lesson.ph.long', { list: 'aa, ee, oo' }), p3: X('e, ai, o, au'), p4: X('kh, gh, chh, bh…'),
    p5: K('lesson.ph.joined'), p6: K('lesson.ph.bindu'), p7: K('lesson.ph.sentences'),
  };
  const stage = { p1: 'basics', p2: 'basics', p3: 'basics', p4: 'letters', p5: 'letters', p6: 'letters', p7: 'sentences' };
  const w = word('hi');
  const list = Object.entries(PH).map(([k, pairs]) => {
    const r = rng('ph-' + k);
    const seq = k === 'p7' ? pairs : Array.from({ length: 18 }, (_, i) => (i < pairs.length ? pairs[i] : pick(r, pairs)));
    return { id: 'ph-0' + k.slice(1), layout: 'phonetic', stage: stage[k], kind: k === 'p7' ? 'sentences' : 'words',
      title: titles[k], words: seq.map(w) };
  });
  const all = Object.values(PH).flat();
  const r = rng('ph-t1');
  const words = [...PH.p7, ...Array.from({ length: 160 }, () => pick(r, all))];
  list.push({ id: 'ph-t1', layout: 'phonetic', stage: 'timed', kind: 'timed', minutes: 1, title: K('lesson.test', { m: 1 }),
    words: words.map(w) });
  return list;
}

/** Phonetic word pairs of a language: { simple, joined, sentences: [[pairs]] }. */
export function phoneticPairs(lang) {
  if (lang === 'hi') return { all: Object.values(PH).flat(), sentences: [PH.p7] };
  const t = INDIC_TEXT[lang];
  const split = ([ro, na]) => { const a = ro.split(' '), b = na.split(' '); return a.map((x, i) => [x, b[i] ?? '']); };
  const sentences = t.sentences.map(split);
  return { all: t.words, sentences: [sentences.slice(0, 3).flat(), sentences.slice(3).flat()] };
}

function buildPhoneticOther(lang) {
  const layout = layoutId('phonetic', lang), pre = `${lang}-ph`, w = word(lang);
  const { all, sentences } = phoneticPairs(lang);
  const virama = String.fromCodePoint(SCRIPT[lang].base + 0x4D);
  const simple = all.filter(([, n]) => !n.includes(virama)), joined = all.filter(([, n]) => n.includes(virama));
  const list = [];
  let n = 0;
  const words18 = (seed, pool) => { const r = rng(seed); return Array.from({ length: 18 }, (_, i) => (i < pool.length ? pool[i] : pick(r, pool))); };
  const id = () => `${pre}-${String(++n).padStart(2, '0')}`;
  const half = Math.ceil(simple.length / 2);
  list.push({ id: id(), layout, stage: 'words', kind: 'words', title: K('lesson.words', { no: 1 }), words: words18(pre + 1, simple.slice(0, half)).map(w) });
  list.push({ id: id(), layout, stage: 'words', kind: 'words', title: K('lesson.words', { no: 2 }), words: words18(pre + 2, simple.slice(half)).map(w) });
  list.push({ id: id(), layout, stage: 'letters', kind: 'words', title: K('lesson.ph.joined'), words: words18(pre + 3, joined).map(w) });
  sentences.forEach((s, i) => list.push({ id: id(), layout, stage: 'sentences', kind: 'sentences', title: K('lesson.sentences', { no: i + 1 }), words: s.map(w) }));
  const r = rng(pre + '-t1');
  list.push({ id: `${pre}-t1`, layout, stage: 'timed', kind: 'timed', minutes: 1, title: K('lesson.test', { m: 1 }),
    words: [...sentences.flat(), ...Array.from({ length: 160 }, () => pick(r, all))].map(w) });
  return list;
}

function buildPhonetic(lang) {
  const list = lang === 'hi' ? buildPhoneticHindi() : buildPhoneticOther(lang);
  for (const l of list) l.text = l.words.map(x => x.roman).join(' ');
  return list;
}

export const LESSONS = [...buildEnglish(), ...INDIC.flatMap(l => [...buildInscript(l), ...buildPhonetic(l)])];
export const byId = (id) => LESSONS.find(l => l.id === id);
export const lessonsFor = (layout) => LESSONS.filter(l => l.layout === layout);

export const STAGES = {
  en: ['home', 'top', 'bottom', 'shift', 'words', 'sentences', 'timed'],
  inscript: ['home', 'top', 'bottom', 'shift', 'words', 'sentences', 'timed'],
  phonetic: ['basics', 'words', 'letters', 'sentences', 'timed'],
};
export const stagesFor = (layout) => STAGES[layoutInfo(layout).method];

/** The first timed test of a layout (for the certificate page). */
export const firstTest = (layout) => lessonsFor(layout).find(l => l.kind === 'timed');

/** Letters to start a weak-key drill with when the learner has no weak keys yet. */
export function starterKeys(layout) {
  const { method, lang } = layoutInfo(layout);
  if (method !== 'inscript') return ['f', 'j'];
  const t = inscriptTable(lang);
  return [t.KeyK?.[0], t.KeyJ?.[0]].filter(Boolean);
}

/** A drill made from the keys a student misses or is slow on. `weak` is a list of characters. */
export function weakDrill(layout, weak) {
  const { method, lang } = layoutInfo(layout);
  const r = rng('weak-' + layout + weak.join(''));
  const out = [];
  if (method === 'en') {
    const pool = EN_WORDS.filter(w => weak.some(c => w.includes(c.toLowerCase())));
    for (const c of weak) out.push(c.repeat(3), c + ' ' + c);
    for (let i = 0; i < 24 && pool.length; i++) out.push(pick(r, pool));
    return out.join(' ');
  }
  if (method === 'inscript') {
    const base = SCRIPT[lang].base, ka = inscriptTable(lang).KeyK?.[0] || '';
    const pool = textOf(lang).words.filter(w => weak.some(c => w.includes(c)));
    for (const c of weak) out.push(isCons(base, c) ? c + c : ka + c);
    for (let i = 0; i < 22 && pool.length; i++) out.push(pick(r, pool));
    return out.join(' ').normalize('NFD');
  }
  const { all } = phoneticPairs(lang);
  const pool = all.filter(([ro]) => weak.some(c => ro.includes(c)));
  return { words: Array.from({ length: 20 }, () => pick(r, pool.length ? pool : all)).map(word(lang)) };
}

export { transliterate, QWERTY, INSCRIPT };
