// Test page: a story with the reading tools attached. ?lang=en|hi
import { ReaderMode, openReaderView, setLang } from '/reader-mode/reader-mode.js';
import '/reader-mode/theme.js';

const q = new URLSearchParams(location.search);
const lang = q.get('lang') === 'hi' ? 'hi' : 'en';
if (window.KhojOS) await window.KhojOS.setLang(lang, false);
await setLang(lang);
document.documentElement.lang = lang;

const story = (await (await fetch('/fixtures/story.json')).json())[lang];
document.title = story.title;
document.getElementById('title').textContent = story.title;
document.getElementById('title').lang = lang;
document.getElementById('by').textContent = story.author + (story.collection ? ', ' + story.collection : '');
const art = document.getElementById('story');
art.lang = lang;
art.setAttribute('aria-labelledby', 'title');
art.innerHTML = '';
for (const t of story.paragraphs) { const p = document.createElement('p'); p.textContent = t; art.append(p); }
const credit = document.getElementById('credit');
credit.lang = 'en';
credit.innerHTML = '';
credit.append(`“${story.title}” by ${story.author}${story.translator ? ', from ' + story.translator : ''}. ${story.licence}. Text from Wikisource: `);
const a = document.createElement('a'); a.href = story.source; a.textContent = story.source; credit.append(a, '.');

window.events = [];
for (const ev of ['rm:mark', 'rm:chunk', 'rm:start', 'rm:end', 'rm:error', 'rm:gloss']) {
  art.addEventListener(ev, e => window.events.push({ type: ev, t: performance.now(), ...(e.detail || {}) }));
}
window.rm = ReaderMode.attach(art, {
  onOpenView: async () => { window.view = await openReaderView({ paragraphs: story.paragraphs, title: story.title, lang }); },
});
document.documentElement.dataset.ready = '1';
