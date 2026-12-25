// Lays the story out as a book page, which the tests print to PDF (so no PDF is kept in the repo).
const lang = new URLSearchParams(location.search).get('lang') === 'hi' ? 'hi' : 'en';
const s = (await (await fetch('/fixtures/story.json')).json())[lang];
document.documentElement.lang = lang;
const h = document.createElement('h1'); h.textContent = s.title; document.body.append(h);
for (const t of s.paragraphs) { const p = document.createElement('p'); p.textContent = t; document.body.append(p); }
await document.fonts.ready;
document.documentElement.dataset.ready = '1';
