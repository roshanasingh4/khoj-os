// Khoj Apps artwork: the Abhrak dog-eared tile (design/desktop/2-abhrak/os.js), used for the subject tiles and,
// in a quiet surface version, as the plate every app icon sits on. The fold is the store's one signal of state:
// teal when the app is installed, Haldi when a guardian has been asked, Neel while it installs.

// The 48-unit tile: a rounded square whose top-right corner is folded like a page in a notebook.
export const TILE = 'M13 3H32a3 3 0 0 1 2.1.9l10 10A3 3 0 0 1 45 16V35a10 10 0 0 1-10 10H13A10 10 0 0 1 3 35V13A10 10 0 0 1 13 3z';
export const FOLD = 'M33.2 3.3V11.2a3.6 3.6 0 0 0 3.6 3.6h7.9z';

const W = 'fill="none" stroke="#fff" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"';
const CATS = {
  khoj: ['#1F56B8', '#0B2A66', `<circle cx="23.5" cy="25" r="10" fill="none" stroke="#fff" stroke-opacity=".9" stroke-width="2"/>
    <g transform="rotate(35 23.5 25)"><path d="M23.5 15.5l3.4 9.5h-6.8z" fill="#5EEAD4"/><path d="M23.5 34.5l3.4-9.5h-6.8z" fill="#E6EEF9"/></g>
    <circle cx="23.5" cy="25" r="1.8" fill="#0B2A66" stroke="#fff"/>`],
  maths: ['#FFD45C', '#E39A0E', `<path d="M15 17.5h8M19 13.5v8" ${W}/><path d="M26.5 17.5h6.5" ${W}/>
    <path d="M15.5 29l6 6M21.5 29l-6 6" ${W}/><path d="M26.5 30.5h6.5M26.5 34.5h6.5" ${W}/>`],
  science: ['#2CCDB8', '#0B8378', `<g fill="none" stroke="#fff" stroke-width="2.2"><ellipse cx="23.5" cy="25" rx="11" ry="4.4"/>
    <ellipse cx="23.5" cy="25" rx="11" ry="4.4" transform="rotate(60 23.5 25)"/><ellipse cx="23.5" cy="25" rx="11" ry="4.4" transform="rotate(120 23.5 25)"/></g>
    <circle cx="23.5" cy="25" r="2.4" fill="#FFD45C"/>`],
  languages: ['#FF7A86', '#D23A55', `<text x="17.5" y="31" text-anchor="middle" font-family="Noto Sans Devanagari, Noto Sans, sans-serif" font-size="15" font-weight="600" fill="#fff">अ</text>
    <text x="30" y="34.5" text-anchor="middle" font-family="Noto Sans, sans-serif" font-size="12" font-weight="600" fill="#fff" fill-opacity=".85">A</text>`],
  art: ['#A774F2', '#6A36C9', `<path d="M23.5 13.5c-6.4 0-11.5 4.8-11.5 10.7 0 5.5 4.6 9.3 9 9.3 2 0 2.6-1.2 2.1-2.6-.6-1.6.4-3 2.1-3h3.3c3.7 0 6.5-2.2 6.5-5.6 0-4.9-5-8.8-11.5-8.8z" fill="#fff" fill-opacity=".95"/>
    <circle cx="18" cy="21.5" r="1.9" fill="#FF7A86"/><circle cx="23.5" cy="18.5" r="1.9" fill="#FFD45C"/><circle cx="29" cy="21" r="1.9" fill="#2CCDB8"/><circle cx="17.5" cy="27.2" r="1.9" fill="#3D7BEA"/>`],
  coding: ['#3D7BEA', '#1A3F9E', `<path d="M18.5 18.5 13 25l5.5 6.5M28.5 18.5 34 25l-5.5 6.5M25.5 16l-4 18" ${W}/>`],
  tools: ['#8A95A8', '#4B5569', `<rect x="14" y="13.5" width="16" height="21" rx="2.4" fill="#fff" fill-opacity=".95"/>
    <path d="M18 19.5h8M18 23.5h8M18 27.5h5" stroke="#4B5569" stroke-opacity=".6" stroke-width="1.8" stroke-linecap="round"/>
    <path d="M27.5 36l8-8" stroke="#FFD45C" stroke-width="3.4" stroke-linecap="round"/>`],
};

let defs = '';
/** The shared gradients, once per page. */
export function sprite() {
  if (defs) return '';
  defs = '<svg width="0" height="0" style="position:absolute" aria-hidden="true" focusable="false"><defs>' +
    '<linearGradient id="st-sheen" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#fff" stop-opacity=".26"/><stop offset=".5" stop-color="#fff" stop-opacity="0"/><stop offset="1" stop-color="#000" stop-opacity=".08"/></linearGradient>' +
    Object.entries(CATS).map(([k, [a, b]]) => `<linearGradient id="st-g-${k}" x1="0" y1="0" x2=".5" y2="1"><stop offset="0" stop-color="${a}"/><stop offset="1" stop-color="${b}"/></linearGradient>`).join('') +
    '</defs></svg>';
  return defs;
}

/** A subject's tile. */
export function catTile(cat, cls = '') {
  const c = CATS[cat] || CATS.tools;
  return `<svg class="st-tile ${cls}" viewBox="0 0 48 48" aria-hidden="true" focusable="false">
    <path d="${TILE}" transform="translate(0 1)" fill="#0A1430" fill-opacity=".16"/>
    <path d="${TILE}" fill="url(#st-g-${cat})"/><path d="${TILE}" fill="url(#st-sheen)"/>${c[2]}
    <path d="${FOLD}" transform="translate(-.6 .8)" fill="#0A1430" fill-opacity=".18"/>
    <path d="${FOLD}" fill="#fff" fill-opacity=".5"/></svg>`;
}

/** The plate an app icon sits on. state: '' | 'installed' | 'asked' | 'busy'. */
export function plate(app, size = 56, state = '') {
  const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const mono = esc((app.name || app.id || '?').trim().charAt(0).toUpperCase());
  const img = app.icon
    ? `<img src="/meta/${esc(app.icon)}" alt="" loading="lazy" decoding="async" draggable="false">`
    : `<span class="st-plate-mono" aria-hidden="true">${mono}</span>`;
  return `<span class="st-plate ${state ? 'is-' + state : ''}" style="--s:${size}px">
    <svg viewBox="0 0 48 48" aria-hidden="true" focusable="false"><path class="st-plate-shadow" d="${TILE}" transform="translate(0 .8)"/>
    <path class="st-plate-body" d="${TILE}"/><path class="st-plate-fold-shade" d="${FOLD}" transform="translate(-.6 .8)"/>
    <path class="st-plate-fold" d="${FOLD}"/></svg>${img}</span>`;
}

/** The store's own mark: three tiles, the front one folded. */
export function mark() {
  return `<svg class="st-mark" viewBox="0 0 48 48" aria-hidden="true" focusable="false">
    <rect x="4" y="14" width="26" height="26" rx="7" fill="#2CCDB8" transform="rotate(-10 17 27)"/>
    <rect x="12" y="9" width="26" height="26" rx="7" fill="#FFD45C" transform="rotate(6 25 22)"/>
    <g transform="translate(14 14) scale(.64)"><path d="${TILE}" fill="url(#st-g-khoj)"/><path d="${FOLD}" fill="#fff" fill-opacity=".55"/></g></svg>`;
}
