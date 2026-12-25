// Learn letters: Hindi vowels and consonants, English letters and numbers, each with a word and (if the computer
// has an offline voice) its sound. Works with no internet.
import { esc, onLang, t } from '/shared/khoj-os.js';
import { speak, hasVoice } from '/p/common.js';
import { wirePage } from '/p/page.js';

wirePage();
const $ = (s) => document.querySelector(s);

// [letter, word, how it sounds in Latin letters]
const SETS = {
  'lt.hindi': ['hi', [['अ', 'अनार', 'anaar'], ['आ', 'आम', 'aam'], ['इ', 'इमली', 'imli'], ['ई', 'ईख', 'eekh'], ['उ', 'उल्लू', 'ullu'],
    ['ऊ', 'ऊन', 'oon'], ['ऋ', 'ऋषि', 'rishi'], ['ए', 'एड़ी', 'edi'], ['ऐ', 'ऐनक', 'ainak'], ['ओ', 'ओखली', 'okhli'], ['औ', 'औरत', 'aurat'],
    ['अं', 'अंगूर', 'angoor']]],
  'lt.hindiC': ['hi', [['क', 'कमल', 'kamal'], ['ख', 'खरगोश', 'khargosh'], ['ग', 'गमला', 'gamla'], ['घ', 'घर', 'ghar'], ['च', 'चम्मच', 'chammach'],
    ['छ', 'छतरी', 'chhatri'], ['ज', 'जहाज़', 'jahaaz'], ['झ', 'झंडा', 'jhanda'], ['ट', 'टमाटर', 'tamatar'], ['ठ', 'ठठेरा', 'thathera'],
    ['ड', 'डमरू', 'damroo'], ['ढ', 'ढोल', 'dhol'], ['ण', 'बाण', 'baan'], ['त', 'तरबूज़', 'tarbooz'], ['थ', 'थाली', 'thaali'], ['द', 'दवात', 'davaat'],
    ['ध', 'धनुष', 'dhanush'], ['न', 'नल', 'nal'], ['प', 'पतंग', 'patang'], ['फ', 'फल', 'phal'], ['ब', 'बतख', 'batakh'], ['भ', 'भालू', 'bhaalu'],
    ['म', 'मछली', 'machhli'], ['य', 'यान', 'yaan'], ['र', 'रथ', 'rath'], ['ल', 'लट्टू', 'lattu'], ['व', 'वन', 'van'], ['श', 'शलगम', 'shalgam'],
    ['ष', 'षट्कोण', 'shatkon'], ['स', 'सेब', 'seb'], ['ह', 'हाथी', 'haathi'], ['क्ष', 'क्षत्रिय', 'kshatriya'], ['त्र', 'त्रिशूल', 'trishool'], ['ज्ञ', 'ज्ञानी', 'gyaani']]],
  'lt.english': ['en', 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'.split('').map((c, i) => [c, ['Apple', 'Ball', 'Cat', 'Dog', 'Egg', 'Fish', 'Goat', 'Hat',
    'Ink', 'Jug', 'Kite', 'Lamp', 'Mango', 'Nest', 'Orange', 'Pen', 'Queen', 'Rose', 'Sun', 'Tree', 'Umbrella', 'Van', 'Water', 'X-ray', 'Yak', 'Zebra'][i], ''])],
  'lt.numbers': ['hi', [['१', 'एक', '1 one'], ['२', 'दो', '2 two'], ['३', 'तीन', '3 three'], ['४', 'चार', '4 four'], ['५', 'पाँच', '5 five'],
    ['६', 'छह', '6 six'], ['७', 'सात', '7 seven'], ['८', 'आठ', '8 eight'], ['९', 'नौ', '9 nine'], ['१०', 'दस', '10 ten']]],
};
let set = 'lt.hindi';
let cur = SETS[set][1][0];

function show(item, lang) {
  cur = item;
  $('#glyph').textContent = item[0];
  $('#glyph').lang = lang;
  $('#word').textContent = item[1];
  $('#word').lang = lang;
  $('#hint').textContent = item[2];
  document.querySelectorAll('#grid button').forEach(b => b.setAttribute('aria-pressed', String(b.textContent === item[0])));
}

function render() {
  $('#sets').innerHTML = Object.keys(SETS).map(k => `<button type="button" role="radio" aria-checked="${k === set}" data-set="${k}">${esc(t(k))}</button>`).join('');
  const [lang, items] = SETS[set];
  $('#grid').innerHTML = items.map((it, i) => `<button type="button" lang="${lang}" data-i="${i}" aria-pressed="false">${esc(it[0])}</button>`).join('');
  show(items.includes(cur) ? cur : items[0], lang);
}

$('#sets').addEventListener('click', (e) => {
  const b = e.target.closest('[data-set]');
  if (!b) return;
  set = b.dataset.set;
  cur = SETS[set][1][0];
  render();
});
$('#grid').addEventListener('click', (e) => {
  const b = e.target.closest('[data-i]');
  if (!b) return;
  const [lang, items] = SETS[set];
  show(items[+b.dataset.i], lang);
  speak(`${items[+b.dataset.i][0]}. ${items[+b.dataset.i][1]}`, lang);
});
$('#listen').addEventListener('click', () => speak(`${cur[0]}. ${cur[1]}`, SETS[set][0]));
Promise.all([hasVoice('hi'), hasVoice('en')]).then(([h, e]) => { $('#listen').hidden = !(h || e); });
onLang(render);
render();
