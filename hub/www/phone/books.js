// Books on a phone: khoj-web's books UI (/books/books.js), in a page of its own instead of the desktop shell.
// On phones it searches by words: the hub doesn't send the search model to every phone.
import { setRouter, onLang, motionOK } from '/shared/khoj-os.js';
import * as books from '/books/books.js';
import { bindLang, phoneBooksCopy } from './strings.js';

bindLang(document.getElementById('lang'));
const views = { books: document.querySelector('[data-view="books"]'), reader: document.querySelector('[data-view="reader"]') };
const OWN = ['/books/', '/books/page'];

function render(focus) {
  const u = new URL(location.href);
  const v = u.pathname === '/books/page' ? 'reader' : 'books';
  const swap = () => {
    views.books.hidden = v !== 'books';
    views.reader.hidden = v !== 'reader';
    if (v === 'books') books.showBooks(u.searchParams); else books.showReader(u.searchParams);
    scrollTo(0, 0);
  };
  if (document.startViewTransition && motionOK() && focus) document.startViewTransition(swap); else swap();
  if (focus) views[v].querySelector('h1')?.focus({ preventScroll: true });
}

function navigate(path, { replace = false } = {}) {
  const u = new URL(path, location.href);
  if (u.origin !== location.origin || !OWN.includes(u.pathname)) return false;
  if (replace) history.replaceState(null, '', u.pathname + u.search);
  else if (u.pathname + u.search !== location.pathname + location.search) history.pushState(null, '', u.pathname + u.search);
  render(true);
  return true;
}

// The books UI loads its own catalog (which says "on this computer") after strings.js has run, so the phone's line
// goes in again here, once everything is loaded, and after every language change below.
phoneBooksCopy();
books.init({ books: views.books, reader: views.reader, navigate });
setRouter(p => navigate(p));
addEventListener('popstate', () => render(true));
document.addEventListener('click', e => {
  const a = e.target.closest('a[data-route]');
  if (!a || e.ctrlKey || e.metaKey || e.shiftKey || e.button !== 0) return;
  if (navigate(a.getAttribute('href'))) e.preventDefault();
});
onLang(() => { phoneBooksCopy(); render(false); });
render(false);
