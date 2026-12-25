// Shared start-up for every screen of the app: strings, language, the app header with its tabs, and the learner.
import { addStrings, setLang, t, esc, icon, dialog, setRouter, onLang } from '/shared/khoj-os.js';
import { STRINGS } from './strings.js';
import * as store from './store.js';

addStrings(STRINGS);
const q = new URLSearchParams(location.search);
if (q.get('lang') === 'en' || q.get('lang') === 'hi') setLang(q.get('lang'));

// The system bar's Home goes to the OS home (khoj-web), not to this app's first screen.
setRouter((path) => {
  if (path !== '/') return false;
  location.assign(`http://${location.hostname === 'localhost' ? 'localhost' : '127.0.0.1'}:8730/`);
  return true;
});

let info = null;
export async function serverInfo() {
  if (info) return info;
  try { const r = await fetch('/api/whoami', { cache: 'no-store' }); info = r.ok ? await r.json() : {}; } catch { info = {}; }
  return info;
}

/** Start a screen: find the OS user, make sure there is a learner, draw the header. */
export async function boot(tab) {
  await store.whoami();
  store.learner();
  const header = document.querySelector('[data-sk-header]');
  if (header) {
    const draw = () => renderHeader(header, tab);
    draw();
    onLang(draw);
  }
  return store.learner();
}

function renderHeader(el, tab) {
  const l = store.learner();
  const tabs = [['typing', './', 'nav.typing'], ['office', 'office.html', 'nav.office'], ['cert', 'certificate.html', 'nav.cert']];
  el.innerHTML = `<div class="sk-head">
      <a class="sk-app" href="./">${appMark()}<span>${esc(t('app.title'))}</span></a>
      <nav class="sk-tabs" aria-label="${esc(t('app.title'))}">${tabs.map(([id, href, key]) =>
        `<a href="${href}" ${id === tab ? 'aria-current="page"' : ''}>${esc(t(key))}</a>`).join('')}</nav>
      <button class="k-btn k-btn--quiet sk-learner" data-learner aria-label="${esc(t('learner.label', { name: l.name }))}">
        <span class="sk-avatar" aria-hidden="true">${esc(initials(l.name))}</span><span class="sk-learner-name">${esc(l.name)}</span></button>
    </div>`;
  el.querySelector('[data-learner]').addEventListener('click', learnerDialog);
}

function initials(n) { return [...(n || '?').trim()].slice(0, 1).join('').toUpperCase(); }

/** The app's mark: a key cap with the Devanagari "क" and a Latin "a" on it. */
export function appMark(cls = 'sk-mark') {
  return `<svg class="${cls}" viewBox="0 0 32 32" aria-hidden="true"><rect x="2" y="4" width="28" height="25" rx="6" fill="var(--k-primary)"/>
    <rect x="2" y="2" width="28" height="23" rx="6" fill="color-mix(in srgb, var(--k-primary) 78%, white)"/>
    <text x="9" y="18" font-size="13" font-weight="700" fill="var(--k-on-primary)" font-family="Noto Sans Devanagari, sans-serif">क</text>
    <text x="19" y="21" font-size="10" font-weight="700" fill="var(--k-accent)" font-family="Noto Sans, sans-serif">a</text></svg>`;
}

async function learnerDialog() {
  const all = store.learners();
  const actions = [...all.filter(x => !x.active).map(x => ({ id: 'sw:' + x.id, label: t('learner.switch') + ': ' + x.name })),
    { id: 'cancel', label: t('cancel') }, { id: 'rename', label: t('learner.rename') }, { id: 'add', label: t('learner.add'), kind: 'primary' }];
  const r = await dialog({ title: t('learner.title'), body: t('learner.body'), iconName: 'info', actions });
  if (!r.action) return;
  if (r.action.startsWith('sw:')) { store.switchLearner(r.action.slice(3)); location.reload(); return; }
  const isAdd = r.action === 'add';
  const r2 = await dialog({ title: isAdd ? t('learner.new.title') : t('learner.rename'),
    fields: [{ id: 'name', label: t('learner.name'), type: 'text', minlength: 1 }],
    actions: [{ id: 'cancel', label: t('cancel') }, { id: 'save', label: t('learner.save'), kind: 'primary' }] });
  const name = r2.values?.name?.trim();
  if (r2.action !== 'save' || !name) return;
  if (isAdd) store.addLearner(name); else store.rename(name);
  location.reload();
}

/** LibreOffice app icons: a page with lines (Writer), a grid (Calc), a screen (Impress). */
export function appIcon(app) {
  const c = { writer: 'var(--sk-writer)', calc: 'var(--sk-calc)', impress: 'var(--sk-impress)' }[app];
  const inner = {
    writer: '<path d="M9 12h14M9 16h14M9 20h9" stroke="white" stroke-width="2" stroke-linecap="round"/>',
    calc: '<path d="M8 12h16M8 17h16M8 22h16M14 9v16M20 9v16" stroke="white" stroke-width="1.6"/>',
    impress: '<rect x="9" y="11" width="14" height="9" rx="1.5" fill="none" stroke="white" stroke-width="2"/><path d="M16 20v4M12 25h8" stroke="white" stroke-width="2" stroke-linecap="round"/>',
  }[app];
  return `<svg class="sk-appicon" viewBox="0 0 32 32" aria-hidden="true"><path d="M7 3h13l6 6v20H7z" fill="${c}"/><path d="M20 3v6h6" fill="rgb(255 255 255 / .35)"/>${inner}</svg>`;
}

export function fmtTime(sec) {
  const s = Math.max(0, Math.round(sec));
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
}

export { store, t, esc, icon };
