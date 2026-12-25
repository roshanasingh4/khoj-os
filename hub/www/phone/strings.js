// Strings shared by the phone pages (English and Hindi; the other languages come from i18n/<code>.json).
import { addStrings, addCatalog, getLang, onLang, t, openLanguagePicker, LANGUAGES } from '/shared/khoj-os.js';

// The books UI says its books are "on this computer"; on a phone they come from the classroom computer.
const BOOKS_SUB_EN = 'Your NCERT textbooks, from the classroom computer.';
const BOOKS_SUB_HI = 'आपकी NCERT किताबें, कक्षा के कंप्यूटर से।';

addStrings({
  en: {
    'home.apps': 'Apps', 'home.room': 'Classroom computer',
    'home.title': 'What shall we learn today?',
    'home.sub': 'Everything here comes from the computer in your classroom. No internet or mobile data needed.',
    'home.back': 'To open this again, type this in your phone\'s browser:', 'home.private': 'Nothing you read or ask here leaves the classroom, and no one sees which phone it came from.',
    'app.books': 'Books', 'app.books.desc': 'NCERT textbooks for every class',
    'app.ask': 'Ask the tutor', 'app.ask.desc': 'Answers from your textbooks, with the page',
    'app.ask.exam': 'Off during the exam',
    'app.wiki': 'Wikipedia', 'app.wiki.desc': 'Read articles, in Hindi and English',
    'app.coding': 'Coding', 'app.coding.desc': 'Make programs with Python or blocks',
    'nav.home': 'Home', 'books.sub': BOOKS_SUB_EN,
  },
  hi: {
    'home.apps': 'ऐप', 'home.room': 'कक्षा का कंप्यूटर',
    'home.title': 'आज हम क्या सीखें?',
    'home.sub': 'यहाँ सब कुछ आपकी कक्षा के कंप्यूटर से आता है। इंटरनेट या मोबाइल डेटा की ज़रूरत नहीं।',
    'home.back': 'दोबारा खोलने के लिए फ़ोन के ब्राउज़र में लिखें:', 'home.private': 'आप यहाँ जो पढ़ते या पूछते हैं, वह कक्षा से बाहर नहीं जाता, और कोई नहीं देखता कि यह किस फ़ोन से आया।',
    'app.books': 'किताबें', 'app.books.desc': 'हर कक्षा की NCERT किताबें',
    'app.ask': 'ट्यूटर से पूछें', 'app.ask.desc': 'आपकी किताबों से जवाब, पेज के साथ',
    'app.ask.exam': 'परीक्षा के दौरान बंद है',
    'app.wiki': 'विकिपीडिया', 'app.wiki.desc': 'हिंदी और अंग्रेज़ी में लेख पढ़ें',
    'app.coding': 'कोडिंग', 'app.coding.desc': 'Python या ब्लॉक से प्रोग्राम बनाएँ',
    'nav.home': 'होम', 'books.sub': BOOKS_SUB_HI,
  },
});

// The phone pages' catalogs for the other six languages (en and hi are the table above, extracted to the same folder).
await addCatalog('/phone/i18n/');

/** Put the phone's books line back after a language change loads the books UI's own catalog again. */
export function phoneBooksCopy() {
  addStrings({ en: { 'books.sub': BOOKS_SUB_EN }, hi: { 'books.sub': BOOKS_SUB_HI } });
}

/** The language button on every phone page: it names the current language in its own script and opens the
 *  shared picker of all eight languages (it never toggles between two). Its label is the shared 'bar.lang.pick'. */
export function bindLang(btn) {
  if (!btn) return;
  btn.addEventListener('click', () => openLanguagePicker(btn));
  const sync = () => {
    const l = LANGUAGES.find(x => x.code === getLang()) || LANGUAGES[0];
    const name = btn.querySelector('span');
    name.textContent = l.name;
    name.setAttribute('lang', l.code);
    btn.setAttribute('aria-label', `${t('bar.lang.pick')}: ${l.name}`);
  };
  sync();
  onLang(sync);
}
