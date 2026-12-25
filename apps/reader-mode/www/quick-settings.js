// Quick settings tiles for high contrast and large text (contract: docs/contracts.md, "Quick settings tiles").
// The system bar (web/) renders the tiles however its quick settings panel looks, from the descriptors:
//
//   import { tiles, onTilesChange, mountTiles } from '/reader-mode/quick-settings.js';
//   for (const tile of tiles()) { tile.id, tile.icon, tile.label(), tile.status(), tile.pressed(), tile.toggle() }
//   onTilesChange(() => redraw());
//
// or lets this module draw plain toggle buttons into an element: mountTiles(el).

import { getTheme, setTheme, onTheme } from './theme.js';
import { t, esc, icon, onLang } from './lib/i18n.js';

/** Icons: `icon` names the symbol in /reader-mode/icons.svg; `sharedIcon` the closest one in /shared/icons.svg. */
export function tiles() {
  const make = (id, key, iconName, sharedIcon) => ({
    id, icon: iconName, sharedIcon, iconHref: `${new URL('./icons.svg', import.meta.url).pathname}#${iconName}`,
    label: () => t(`th.${key}`),
    status: () => t(getTheme()[key] ? 'th.on' : 'th.off'),
    pressed: () => !!getTheme()[key],
    toggle: async () => {
      const on = !getTheme()[key];
      await setTheme({ [key]: on });
      return t(`th.${key}.${on ? 'on' : 'off'}`);
    },
  });
  return [make('khoj-contrast', 'contrast', 'contrast', 'eye'), make('khoj-large-text', 'large', 'text-size', 'zoom-in')];
}

export function onTilesChange(fn) {
  const a = onTheme(fn), b = onLang(fn);
  return () => { a(); b(); };
}

/** Draw the tiles as toggle buttons (aria-pressed) with a status line, and keep them up to date. */
export function mountTiles(el) {
  el.classList.add('rm-tiles');
  el.innerHTML = '<div class="rm-tiles-row"></div><p class="rm-tile-live k-visually-hidden" role="status" aria-live="polite"></p>';
  const row = el.firstElementChild, live = el.lastElementChild;
  const draw = () => {
    const had = row.contains(document.activeElement) ? document.activeElement.dataset.tile : null;
    row.innerHTML = tiles().map(x => `<button class="rm-tile" type="button" data-tile="${x.id}" aria-pressed="${x.pressed()}">
        ${icon(x.icon)}<span class="rm-tile-label">${esc(x.label())}</span><span class="rm-tile-status" aria-hidden="true">${esc(x.status())}</span></button>`).join('');
    if (had) row.querySelector(`[data-tile="${had}"]`)?.focus();
  };
  draw();
  row.addEventListener('click', async e => {
    const b = e.target.closest('[data-tile]');
    if (!b) return;
    const msg = await tiles().find(x => x.id === b.dataset.tile).toggle();
    draw();
    live.textContent = '';
    setTimeout(() => { live.textContent = msg; }, 30);
  });
  return onTilesChange(draw);
}
