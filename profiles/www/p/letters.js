// Learn letters: the vowels, consonants and numbers of the eight Khoj languages (English: letters and numbers), each
// with a word and, when this computer can read the language aloud (khoj-tts: Piper, or eSpeak NG), its sound.
// Works with no internet.
import { esc, onLang, t } from '/shared/khoj-os.js';
import { LANGUAGES } from '/shared/i18n/i18n.js';
import { ready, call, speak, hasVoice, uiLang } from '/p/common.js';
import { wirePage } from '/p/page.js';
import { LETTERS } from '/p/letters-data.js';

await ready; // the strings (i18n catalogs)

wirePage();
const $ = (s) => document.querySelector(s);
const KEY = 'khoj.parent.letters';
const SET_KEYS = { vowels: 'lt.vowels', consonants: 'lt.consonants', letters: 'lt.letters', numbers: 'lt.numbers' };

// The first language shown: the one picked here before, else the computer's language (set at setup, from
// khoj-policyd), else the screen's language, else Hindi. English is always one chip away.
let lang = localStorage.getItem(KEY);
if (!LETTERS[lang]) {
  const r = await call('/profiles', { timeout: 4000 });
  const device = r.ok ? r.data?.device?.language : null;
  lang = [device, uiLang()].find(l => l && LETTERS[l]) || 'hi';
}
let set = Object.keys(LETTERS[lang])[0];
let cur = LETTERS[lang][set][0];

function show(item) {
  cur = item;
  for (const id of ['glyph', 'word']) $('#' + id).lang = lang;
  $('#glyph').textContent = item[0];
  $('#word').textContent = item[1];
  $('#hint').textContent = item[2];
  $('#hint').hidden = !item[2];
  document.querySelectorAll('#grid button').forEach(b => b.setAttribute('aria-pressed', String(b.dataset.i === String(LETTERS[lang][set].indexOf(item)))));
}

async function render() {
  $('#langs').innerHTML = LANGUAGES.filter(l => LETTERS[l.code]).map(l =>
    `<button type="button" role="radio" class="k-chip" lang="${l.code}" aria-checked="${l.code === lang}" data-lang="${l.code}" data-testid="lt-${l.code}">${esc(l.name)}</button>`).join('');
  $('#sets').innerHTML = Object.keys(LETTERS[lang]).map(k =>
    `<button type="button" role="radio" aria-checked="${k === set}" data-set="${k}">${esc(t(SET_KEYS[k]))}</button>`).join('');
  const items = LETTERS[lang][set];
  $('#grid').innerHTML = items.map((it, i) => `<button type="button" lang="${lang}" data-i="${i}" aria-pressed="false">${esc(it[0])}</button>`).join('');
  show(items.includes(cur) ? cur : items[0]);
  const want = lang;
  const ok = await hasVoice(lang);
  if (want === lang) $('#listen').hidden = !ok;
}

const say = (item) => speak(`${item[0]}. ${item[1]}`, lang);

$('#langs').addEventListener('click', (e) => {
  const b = e.target.closest('[data-lang]');
  if (!b || b.dataset.lang === lang) return;
  lang = b.dataset.lang;
  localStorage.setItem(KEY, lang);
  set = Object.keys(LETTERS[lang])[0];
  cur = LETTERS[lang][set][0];
  render();
});
$('#sets').addEventListener('click', (e) => {
  const b = e.target.closest('[data-set]');
  if (!b) return;
  set = b.dataset.set;
  cur = LETTERS[lang][set][0];
  render();
});
$('#grid').addEventListener('click', (e) => {
  const b = e.target.closest('[data-i]');
  if (!b) return;
  const item = LETTERS[lang][set][+b.dataset.i];
  show(item);
  say(item);
});
$('#listen').addEventListener('click', () => say(cur));
onLang(render);
render();
