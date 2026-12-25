// Empty states that teach (docs/contracts.md, "Welcome tour"): why the screen is empty, and the one next action.
//
//   import { emptyState } from '/tour/empty.js';
//   list.replaceChildren(await emptyState('files', { href: '/notes/new' }));   // or { onAction: () => ... }
//
// kinds: files ("This is your bag"), practice, ask, bookmarks. Words come from the tour's catalogs in the
// computer's language; the styles from /tour/tips.css (added when needed).
import { initI18n, t } from './lib/i18n.js';
import { tile, ic, sprite } from './lib/art.js';

const PICTURE = { files: 'files', practice: 'practice', ask: 'ask', bookmarks: 'books' };
const ACTION_ICON = { files: 'check', practice: 'play', ask: 'mic', bookmarks: 'next' };

export async function emptyState(kind, { href, onAction } = {}) {
  if (!PICTURE[kind]) throw new Error(`emptyState: unknown kind ${kind}`);
  await initI18n();
  if (!document.querySelector('link[href="/tour/tips.css"]')) document.head.insertAdjacentHTML('beforeend', '<link rel="stylesheet" href="/tour/tips.css">');
  if (!document.getElementById('khoj-tour-sprite')) { const s = document.createElement('div'); s.id = 'khoj-tour-sprite'; s.innerHTML = sprite(); document.body.prepend(s); }
  const el = document.createElement('section');
  el.className = 'khoj-empty';
  el.dataset.kind = kind;
  const act = href ? `<a class="k-btn k-btn--primary" href="${href}">` : '<button type="button" class="k-btn k-btn--primary">';
  el.innerHTML = `${tile(PICTURE[kind], 'khoj-empty-pic')}<h2 class="khoj-empty-title">${t(`empty.${kind}`)}</h2>
    <p class="khoj-empty-line">${t(`empty.${kind}.line`)}</p>${act}${ic(ACTION_ICON[kind])}<span>${t(`empty.${kind}.go`)}</span>${href ? '</a>' : '</button>'}`;
  if (onAction) el.querySelector('.k-btn').addEventListener('click', onAction);
  return el;
}
