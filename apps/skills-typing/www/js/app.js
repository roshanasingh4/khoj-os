// Shared start-up for every screen of the app: strings, language, the app header with its tabs, and the learner.
import { esc, icon, dialog, confirm, setRouter } from '/shared/khoj-os.js';
import { initLang, t, onLang, getLang, LANGUAGES, titleOf, bcp47 } from './lang.js';
import * as store from './store.js';
import { INDIC, layoutId, layoutInfo } from './layouts.js';

await initLang();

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

// More names than this get a search field above the list.
const SEARCH_AT = 8;

/** Who is practising: the names as a compact list (searchable when there are many), then rename, remove and add. */
function pickLearner() {
  return new Promise(resolve => {
    const all = store.learners();
    const others = all.filter(x => !x.active);
    let removing = false;
    const d = document.createElement('dialog');
    d.className = 'k-dialog sk-learners';
    d.setAttribute('aria-labelledby', 'sk-lrn-t');
    const done = (v) => { resolve(v); d.close(); };
    const draw = () => {
      const list = removing ? all : others;
      d.innerHTML = `${icon(removing ? 'alert' : 'user', 'k-dialog-icon')}
        <h2 class="k-dialog-title" id="sk-lrn-t">${esc(removing ? t('learner.remove.pick') : t('learner.title'))}</h2>
        <p class="k-dialog-body">${esc(removing ? t('learner.remove.body.pick') : t('learner.body'))}</p>
        ${list.length > SEARCH_AT ? `<label class="k-field sk-learner-find"><span class="k-field-label">${esc(t('learner.search'))}</span>
          <input class="k-input" type="search" autocomplete="off" spellcheck="false" data-find></label>` : ''}
        ${list.length ? `<ul class="sk-learner-list" role="list">${list.map(x => `<li data-name="${esc(x.name.toLowerCase())}">
          <button type="button" class="k-chip sk-learner-chip${removing ? ' is-remove' : ''}" data-id="${esc(x.id)}" ${x.active ? 'aria-current="true"' : ''}
            aria-label="${esc(removing ? t('learner.remove.one', { name: x.name }) : t('learner.switch.to', { name: x.name }))}">
            ${removing ? icon('close') : `<span class="sk-avatar" aria-hidden="true">${esc(initials(x.name))}</span>`}<span>${esc(x.name)}</span></button></li>`).join('')}</ul>
          <p class="sk-muted sk-learner-none" hidden>${esc(t('learner.nomatch'))}</p>` : ''}
        <div class="k-dialog-actions">${removing
          ? `<button type="button" class="k-btn" data-act="back">${esc(t('cancel'))}</button>`
          : `<button type="button" class="k-btn k-btn--quiet" data-act="rename">${icon('edit')}${esc(t('learner.rename'))}</button>
            ${all.length > 1 ? `<button type="button" class="k-btn k-btn--quiet" data-act="remove">${esc(t('learner.remove'))}</button>` : ''}
            <button type="button" class="k-btn k-btn--primary" data-act="add">${icon('plus')}${esc(t('learner.add'))}</button>
            <button type="button" class="k-btn" data-act="cancel">${esc(t('cancel'))}</button>`}</div>`;
      d.querySelectorAll('[data-id]').forEach(b => b.addEventListener('click', () => {
        const x = all.find(l => l.id === b.dataset.id);
        done(removing ? { remove: x } : { switchTo: x.id });
      }));
      d.querySelectorAll('[data-act]').forEach(b => b.addEventListener('click', () => {
        const a = b.dataset.act;
        if (a === 'remove' || a === 'back') { removing = a === 'remove'; draw(); (d.querySelector('[data-find]') || d.querySelector('[data-id]'))?.focus(); return; }
        done(a === 'cancel' ? {} : { action: a });
      }));
      const find = d.querySelector('[data-find]');
      find?.addEventListener('input', () => {
        const q = find.value.trim().toLowerCase();
        let shown = 0;
        d.querySelectorAll('.sk-learner-list li').forEach(li => { li.hidden = !!q && !li.dataset.name.includes(q); if (!li.hidden) shown++; });
        d.querySelector('.sk-learner-none').hidden = shown > 0;
      });
    };
    draw();
    d.addEventListener('cancel', () => resolve({}));
    d.addEventListener('close', () => { d.remove(); resolve({}); });
    document.body.append(d);
    d.showModal();
    (d.querySelector('[data-find]') || d.querySelector('[data-id]') || d.querySelector('[data-act="add"]'))?.focus();
  });
}

async function learnerDialog() {
  const r = await pickLearner();
  if (r.switchTo) { store.switchLearner(r.switchTo); location.reload(); return; }
  if (r.remove) {
    const yes = await confirm({ title: t('learner.remove.title', { name: r.remove.name }), body: t('learner.remove.body'),
      ok: t('learner.remove.ok'), danger: true });
    if (yes) { store.removeLearner(r.remove.id); location.reload(); }
    return;
  }
  if (!r.action) return;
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

/** A layout's name in the UI language: "English", "Tamil InScript", "Tamil phonetic". */
export function layoutName(id) {
  const { method, lang } = layoutInfo(id);
  if (method === 'en') return t('layout.en');
  return t(`layout.${method}.x`, { language: t('lang.' + lang) });
}

/**
 * The keyboard picker: the language (each named in its own script) and, for an Indian language, InScript or
 * phonetic. bindLayoutPicker(root, fn) calls fn(newLayoutId).
 */
export function layoutPicker(id, label) {
  const { method, lang } = layoutInfo(id);
  const names = Object.fromEntries(LANGUAGES.map(x => [x.code, x.name]));
  const langs = ['en', ...INDIC];
  return `<div class="sk-picker">
    <div class="k-seg sk-langs" role="radiogroup" aria-label="${esc(label)}">${langs.map(l =>
      `<button role="radio" aria-checked="${l === lang}" data-pick-lang="${l}" lang="${l}">${esc(names[l])}</button>`).join('')}</div>
    ${method === 'en' ? '' : `<div class="k-seg sk-methods" role="radiogroup" aria-label="${esc(t('home.method'))}">${['inscript', 'phonetic'].map(m =>
      `<button role="radio" aria-checked="${m === method}" data-pick-method="${m}">${esc(t('method.' + m))}</button>`).join('')}</div>`}
  </div>`;
}
export function bindLayoutPicker(root, id, fn) {
  const { method } = layoutInfo(id);
  root.querySelectorAll('[data-pick-lang]').forEach(b => b.addEventListener('click', () => {
    const l = b.dataset.pickLang;
    fn(l === 'en' ? 'en' : layoutId(method === 'en' ? 'inscript' : method, l), `[data-pick-lang="${l}"]`);
  }));
  root.querySelectorAll('[data-pick-method]').forEach(b => b.addEventListener('click', () => {
    fn(layoutId(b.dataset.pickMethod, layoutInfo(id).lang), `[data-pick-method="${b.dataset.pickMethod}"]`);
  }));
}

export function fmtTime(sec) {
  const s = Math.max(0, Math.round(sec));
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
}

export { store, t, esc, icon, getLang, onLang, titleOf, bcp47 };
