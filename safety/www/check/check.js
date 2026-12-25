// "Is this site real?": checks a host name against the bundled list of official sites, on this computer.
import { esc, icon } from '/shared/khoj-os.js';
import { t, onLang, getLang, hashHost } from '/safety/safety.js';

const data = await fetch('/safety/data/official.json').then(r => r.json());
const form = document.getElementById('form');
const input = document.getElementById('site');
const err = document.getElementById('err');
const box = document.getElementById('verdict');
let last = null;

function siteName(site) { return site[getLang()] || site.en; }

function show(r) {
  last = r;
  err.textContent = '';
  if (!r) { box.hidden = true; return; }
  if (r.verdict === 'invalid') { box.hidden = true; err.textContent = t('c.invalid'); return; }
  box.hidden = false;
  box.dataset.v = r.verdict;
  document.getElementById('seal').innerHTML = icon(r.verdict === 'official' ? 'check' : r.verdict === 'lookalike' ? 'alert' : 'info');
  document.getElementById('vhost').textContent = r.host;
  const title = { official: 'c.v.official', academic: 'c.v.academic', lookalike: 'c.v.lookalike', unknown: 'c.v.unknown' }[r.verdict];
  document.getElementById('vtitle').textContent = t(title);
  document.getElementById('vbody').textContent =
    r.verdict === 'official' ? (r.site ? t('c.v.official.listed', { name: siteName(r.site) }) : t('c.v.official.gov'))
      : r.verdict === 'academic' ? t('c.v.academic.body')
        : r.verdict === 'lookalike' ? t('c.v.lookalike.body', { word: r.word }) : t('c.v.unknown.body');
}

function renderList() {
  document.getElementById('list').innerHTML = data.sites.map(s =>
    `<li><b>${esc(s.domain)}</b><span>${esc(siteName(s))}</span></li>`).join('');
}

form.addEventListener('submit', e => {
  e.preventDefault();
  show(globalThis.KhojOfficial.classify(input.value, data));
});
onLang(() => { renderList(); if (last) show(last); });
renderList();
const h = hashHost();
if (h) { input.value = h; show(globalThis.KhojOfficial.classify(h, data)); }
document.body.dataset.ready = '1';
