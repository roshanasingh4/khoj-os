// Resume maker: a form and a live, printable page. What is typed stays in this profile's browser storage only.
import { esc, t, confirm, onLang } from '/shared/khoj-os.js';
import { wirePage } from '/p/page.js';
import { ready, stringsFor } from '/p/common.js';

await ready; // the strings (i18n catalogs)

wirePage();
const KEY = 'khoj.parent.resume';
const form = document.getElementById('form');
const paper = document.getElementById('paper');
// The resume's own headings are in the resume's language (English or Hindi), not the screen's.
const [hEn, hHi] = await Promise.all([stringsFor('en'), stringsFor('hi')]);
const H = {};
for (const [l, tr] of [['en', hEn], ['hi', hHi]]) {
  H[l] = Object.fromEntries(['goal', 'skills', 'work', 'edu', 'langs', 'phone', 'email'].map(k => [k, tr(k)]));
}
let saved = {};
try { saved = JSON.parse(localStorage.getItem(KEY) || '{}'); } catch { saved = {}; }
for (const el of form.elements) if (el.name && typeof saved[el.name] === 'string') el.value = saved[el.name];
let hl = saved.hl === 'hi' ? 'hi' : 'en';

const lines = (s) => s.split('\n').map(x => x.trim()).filter(Boolean);

function render() {
  const v = Object.fromEntries([...form.elements].filter(e => e.name).map(e => [e.name, e.value.trim()]));
  localStorage.setItem(KEY, JSON.stringify({ ...v, hl }));
  document.querySelectorAll('#hlang [data-l]').forEach(b => b.setAttribute('aria-checked', String(b.dataset.l === hl)));
  const h = H[hl];
  if (!Object.values(v).some(Boolean)) { paper.innerHTML = `<p class="kp-empty">${esc(t('rs.empty'))}</p>`; return; }
  const contact = [v.phone && `${h.phone}: ${v.phone}`, v.email && `${h.email}: ${v.email}`, v.place].filter(Boolean);
  const list = (title, s) => lines(s).length ? `<h3 lang="${hl}">${esc(title)}</h3><ul>${lines(s).map(x => `<li>${esc(x)}</li>`).join('')}</ul>` : '';
  paper.innerHTML = `<h2>${esc(v.name)}</h2>
    ${contact.length ? `<p class="kp-contact">${contact.map(esc).join('<br>')}</p>` : ''}
    ${v.goal ? `<h3 lang="${hl}">${esc(h.goal)}</h3><p>${esc(v.goal)}</p>` : ''}
    ${list(h.skills, v.skills)}${list(h.work, v.work)}${list(h.edu, v.edu)}
    ${v.langs ? `<h3 lang="${hl}">${esc(h.langs)}</h3><p>${esc(v.langs)}</p>` : ''}`;
}

form.addEventListener('input', render);
document.getElementById('hlang').addEventListener('click', (e) => {
  const b = e.target.closest('[data-l]');
  if (b) { hl = b.dataset.l; render(); }
});
document.getElementById('print').addEventListener('click', () => window.print());
document.getElementById('clear').addEventListener('click', async () => {
  if (!(await confirm({ title: t('rs.clear.ask'), ok: t('rs.clear'), cancel: t('kp.cancel'), danger: true }))) return;
  form.reset();
  render();
});
onLang(render);
render();
