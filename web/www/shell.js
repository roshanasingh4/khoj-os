// The Khoj OS shell: one page holding the home, books, book reader and "coming soon" views.
// Views switch without page loads (History API + View Transitions).
import { KhojOS, t, addStrings, onLang, onState, minutesLeft, formatDate, formatDuration, setRouter, motionOK } from '/shared/khoj-os.js';

addStrings({
  en: {
    'home.apps': 'Apps', 'home.sub': 'What would you like to learn today?',
    'home.morning': 'Good morning!', 'home.afternoon': 'Good afternoon!', 'home.evening': 'Good evening!',
    'home.device': 'This is {name}', 'home.left': '{t} of computer time left today', 'home.ends': 'Computer time ends at {time}',
    'home.limit': 'Daily computer time: {t}',
    'app.books': 'Books', 'app.books.desc': 'Read your NCERT textbooks and search any topic. Works without internet.',
    'app.ask': 'Ask a question', 'app.wiki': 'Wikipedia', 'app.coding': 'Coding',
    'app.settings': 'Settings', 'app.settings.desc': 'For parents and teachers',
    'app.help': 'Help', 'app.help.desc': 'Guides, fixes and helplines',
    'soon': 'Coming soon', 'soon.home': 'Back to home',
    'soon.ask.title': 'Ask a question is coming soon', 'soon.ask.body': 'You will be able to ask about your books and get an answer from the right page.',
    'soon.wiki.title': 'Wikipedia is coming soon', 'soon.wiki.body': 'You will be able to read Wikipedia on this computer, even without internet.',
    'soon.coding.title': 'Coding is coming soon', 'soon.coding.body': 'You will be able to learn to code and make your own programs.',
  },
  hi: {
    'home.apps': 'ऐप', 'home.sub': 'आज आप क्या सीखना चाहेंगे?',
    'home.morning': 'सुप्रभात!', 'home.afternoon': 'नमस्ते!', 'home.evening': 'शुभ संध्या!',
    'home.device': 'यह {name} है', 'home.left': 'आज कंप्यूटर का {t} समय बचा है', 'home.ends': 'कंप्यूटर का समय {time} बजे खत्म होगा',
    'home.limit': 'रोज़ का कंप्यूटर समय: {t}',
    'app.books': 'किताबें', 'app.books.desc': 'अपनी NCERT किताबें पढ़ें और कोई भी विषय खोजें। बिना इंटरनेट के चलती हैं।',
    'app.ask': 'सवाल पूछें', 'app.wiki': 'विकिपीडिया', 'app.coding': 'कोडिंग',
    'app.settings': 'सेटिंग्स', 'app.settings.desc': 'माता-पिता और शिक्षकों के लिए',
    'app.help': 'मदद', 'app.help.desc': 'गाइड, हल और हेल्पलाइन',
    'soon': 'जल्द आ रहा है', 'soon.home': 'होम पर लौटें',
    'soon.ask.title': '"सवाल पूछें" जल्द आ रहा है', 'soon.ask.body': 'आप अपनी किताबों के बारे में पूछ सकेंगे और सही पेज से जवाब पाएँगे।',
    'soon.wiki.title': 'विकिपीडिया जल्द आ रहा है', 'soon.wiki.body': 'आप इस कंप्यूटर पर विकिपीडिया पढ़ सकेंगे, बिना इंटरनेट के भी।',
    'soon.coding.title': 'कोडिंग जल्द आ रही है', 'soon.coding.body': 'आप कोडिंग सीख सकेंगे और अपने प्रोग्राम बना सकेंगे।',
  },
});

const $ = id => document.getElementById(id);
const views = [...document.querySelectorAll('[data-view]')];
let books = null;           // the books module, loaded on first use
let current = null;
let state = null;

function viewFor(path) {
  if (path === '/books/') return { view: 'books' };
  if (path === '/books/page') return { view: 'reader' };
  const soon = { '/ask/': 'ask', '/wiki/': 'wiki', '/coding/': 'coding' }[path];
  if (soon) return { view: 'soon', soon };
  return { view: 'home' };
}

async function loadBooks() {
  if (!books) {
    books = await import('/books/books.js');
    books.init({ books: document.querySelector('[data-view="books"]'), reader: document.querySelector('[data-view="reader"]'), navigate });
  }
  return books;
}

async function render(url, focus) {
  const u = new URL(url, location.href);
  const v = viewFor(u.pathname);
  if (v.view === 'books' || v.view === 'reader') await loadBooks();
  const swap = () => {
    for (const el of views) el.hidden = el.dataset.view !== v.view;
    if (v.view === 'soon') {
      $('soon-title').textContent = t(`soon.${v.soon}.title`);
      $('soon-body').textContent = t(`soon.${v.soon}.body`);
      $('soon-icon').setAttribute('href', `/shared/icons.svg#${v.soon === 'coding' ? 'code' : v.soon}`);
    }
    if (v.view === 'books') books.showBooks(u.searchParams);
    if (v.view === 'reader') books.showReader(u.searchParams);
    current = v;
    KhojOS.setTitle(v.view === 'home' ? 'Khoj' : t(v.view === 'soon' ? `app.${v.soon}` : 'app.books'));
    scrollTo(0, 0);
  };
  if (document.startViewTransition && motionOK() && current) await document.startViewTransition(swap).updateCallbackDone;
  else swap();
  if (focus) document.querySelector(`[data-view="${v.view}"] h1`)?.focus({ preventScroll: true });
}

/** Go to a shell path without a page load. Returns false for paths the shell doesn't own. */
function navigate(path, { replace = false } = {}) {
  const u = new URL(path, location.href);
  if (u.origin !== location.origin || !['/', '/books/', '/books/page', '/ask/', '/wiki/', '/coding/'].includes(u.pathname)) return false;
  if (replace) history.replaceState(null, '', u.pathname + u.search);
  else if (u.pathname + u.search !== location.pathname + location.search) history.pushState(null, '', u.pathname + u.search);
  render(u.href, true);
  return true;
}
setRouter(path => navigate(path));
addEventListener('popstate', () => render(location.href, true));
document.addEventListener('click', e => {
  const a = e.target.closest('a[data-route]');
  if (!a || e.ctrlKey || e.metaKey || e.shiftKey || e.button !== 0) return;
  if (navigate(a.getAttribute('href'))) e.preventDefault();
});

function renderHome() {
  const h = new Date().getHours();
  $('home-title').textContent = t(h < 12 ? 'home.morning' : h < 17 ? 'home.afternoon' : 'home.evening');
  $('home-device').textContent = state?.device_name ? t('home.device', { name: state.device_name }) : formatDate(new Date(), { weekday: 'long', day: 'numeric', month: 'long' });
  const el = $('home-time');
  const left = minutesLeft(state);
  const limit = state?.policy?.daily_limit_minutes;
  let text = '';
  if (Number.isFinite(state?.time_left_minutes)) text = t('home.left', { t: formatDuration(left ?? state.time_left_minutes) });
  else if (Number.isFinite(limit)) text = t('home.limit', { t: formatDuration(limit) });
  else if (left != null && state?.next_change) text = t('home.ends', { time: KhojOS.formatTime(new Date(state.next_change)) });
  el.hidden = !text;
  el.innerHTML = text ? `${KhojOS.icon('clock')}<span></span>` : '';
  if (text) el.querySelector('span').textContent = text;
}

onState(st => { state = st; renderHome(); });
onLang(() => { renderHome(); if (current) render(location.href, false); });
/* Apps installed with a launcher entry (/usr/share/khoj-os/apps.d/*.json, served as /api/apps) get a tile.
   An app that is the real version of a "coming soon" tile replaces it. */
const SOON_FOR = { 'khoj-wiki': '/wiki/', 'khoj-coding': '/coding/', 'khoj-tutor': '/ask/' };
let apps = [];
function renderApps() {
  const nav = document.querySelector('.tiles');
  nav.querySelectorAll('[data-app]').forEach(a => a.remove());
  nav.querySelectorAll('.tile--soon').forEach(a => { a.hidden = false; });
  const lang = KhojOS.getLang();
  for (const a of apps) {
    const href = a.shell_path || a.url;
    const el = document.createElement('a');
    el.className = 'tile';
    el.dataset.app = a.id;
    el.href = href;
    const icon = (a.app_icon || a.icon || '').startsWith('/') && !(a.app_icon || a.icon).startsWith('//') ? (a.app_icon || a.icon) : '';
    el.innerHTML = `${icon ? '<img class="tile-icon" alt="" draggable="false">' : KhojOS.icon('khoj', 'tile-icon')}
      <span class="tile-name"></span><span class="tile-desc"></span>`;
    if (icon) el.querySelector('img').src = icon;
    el.querySelector('.tile-name').textContent = a.name[lang] || a.name.en;
    el.querySelector('.tile-desc').textContent = (a.description && (a.description[lang] || a.description.en)) || '';
    const soon = SOON_FOR[a.id] && nav.querySelector(`.tile--soon[href="${SOON_FOR[a.id]}"]`);
    if (soon) { soon.hidden = true; soon.before(el); } else nav.querySelector('.tile--settings').before(el);
  }
}
fetch('/api/apps', { cache: 'no-store' }).then(r => r.ok ? r.json() : []).then(list => { apps = Array.isArray(list) ? list : []; renderApps(); }).catch(() => {});
onLang(renderApps);

renderHome();
render(location.href, false);
// Prepare downloaded books for search in the background, a little after start-up.
setTimeout(() => import('/books/getbooks.js').then(m => m.startIndexer()).catch(() => {}), 8000);
