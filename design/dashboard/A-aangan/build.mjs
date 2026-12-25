// Writes the Aangan mockups: every screen in Hindi and English, light and dark.
// node design/dashboard/A-aangan/build.mjs   (plain string templating, no browser; renders come from CI only)
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
// The Khoj logo (web/www/shared/khoj-logo.svg, the browser brand's mark, never redrawn), inlined with unique gradient ids.
const KHOJ_LOGO = '<defs><linearGradient id="kl-bg" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#1446A0"/><stop offset="1" stop-color="#0B2A66"/></linearGradient><linearGradient id="kl-north" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#2DD4BF"/><stop offset="1" stop-color="#0D9488"/></linearGradient></defs><circle cx="128" cy="128" r="120" fill="url(#kl-bg)"/><circle cx="128" cy="128" r="92" fill="none" stroke="#FFFFFF" stroke-opacity="0.9" stroke-width="10"/><g fill="#FFFFFF" fill-opacity="0.9"><rect x="123" y="20" width="10" height="22" rx="5"/><rect x="123" y="214" width="10" height="22" rx="5"/><rect x="20" y="123" width="22" height="10" rx="5"/><rect x="214" y="123" width="22" height="10" rx="5"/></g><g transform="rotate(35 128 128)"><path d="M128 52 L150 128 L106 128 Z" fill="url(#kl-north)"/><path d="M128 204 L150 128 L106 128 Z" fill="#E6EEF9"/></g><circle cx="128" cy="128" r="12" fill="#0B2A66" stroke="#FFFFFF" stroke-width="5"/>';

/* ---------------- Icons: Khoj OS set, 24 grid, round strokes ---------------- */
const I = {
  home: '<path d="M3.5 10.5 12 4l8.5 6.5"/><path d="M5.5 9v10.5h13V9"/><path d="M10 19.5v-5h4v5"/>',
  rules: '<path d="M4 7h9M17 7h3M4 17h3M11 17h9"/><circle cx="15" cy="7" r="2.2"/><circle cx="9" cy="17" r="2.2"/>',
  report: '<path d="M4 20h16"/><path d="M6.5 16v-5M11 16V7M15.5 16v-7M20 16V4" transform="translate(-1 0)"/>',
  help: '<circle cx="12" cy="12" r="8.5"/><path d="M9.6 9.6a2.5 2.5 0 1 1 3.4 2.3c-.6.3-1 .8-1 1.5v.6"/><circle cx="12" cy="16.9" r=".4" fill="currentColor"/>',
  lock: '<rect x="5" y="10.5" width="14" height="10" rx="2.5"/><path d="M8 10.5V8a4 4 0 0 1 8 0v2.5"/><path d="M12 14.5v2"/>',
  unlock: '<rect x="5" y="10.5" width="14" height="10" rx="2.5"/><path d="M8 10.5V8a4 4 0 0 1 7.6-1.7"/><path d="M12 14.5v2"/>',
  addtime: '<circle cx="11" cy="12.5" r="7.5"/><path d="M11 8.5v4l2.5 1.5"/><path d="M18.5 3v5M16 5.5h5"/>',
  clock: '<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/>',
  wifioff: '<path d="M3 3l18 18"/><path d="M8.6 13.3a5 5 0 0 1 3.7-1.2M5.3 10A9.6 9.6 0 0 1 9 7.8M14.7 7.6A9.6 9.6 0 0 1 18.7 10"/><circle cx="12" cy="17.5" r="1" fill="currentColor"/>',
  wifi: '<path d="M5.3 10a9.6 9.6 0 0 1 13.4 0M8.6 13.3a5 5 0 0 1 6.8 0"/><circle cx="12" cy="17" r="1" fill="currentColor"/>',
  speaker: '<path d="M4.5 9.5h3l4-3.5v12l-4-3.5h-3z"/><path d="M15.5 9a4 4 0 0 1 0 6M18 6.5a7.5 7.5 0 0 1 0 11"/>',
  chev: '<path d="M9.5 6l6 6-6 6"/>',
  back: '<path d="M14.5 6l-6 6 6 6"/>',
  left: '<path d="M14.5 6l-6 6 6 6"/>',
  check: '<path d="M5 12.5l4.5 4.5L19 7.5"/>',
  x: '<path d="M6.5 6.5l11 11M17.5 6.5l-11 11"/>',
  monitor: '<rect x="3" y="4.5" width="18" height="12" rx="2"/><path d="M9 20h6M12 16.5V20"/>',
  book: '<path d="M4 5.5A2 2 0 0 1 6 4h5v15H6a2 2 0 0 0-2 1.5z"/><path d="M20 5.5A2 2 0 0 0 18 4h-5v15h5a2 2 0 0 1 2 1.5z"/>',
  ask: '<path d="M4.5 6.5a2 2 0 0 1 2-2h11a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H10l-4 3.5v-3.5h0a2 2 0 0 1-1.5-2z"/><path d="M10.3 9a1.8 1.8 0 1 1 2.5 1.7c-.5.2-.8.6-.8 1.1"/><circle cx="12" cy="14" r=".35" fill="currentColor"/>',
  wiki: '<circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17M12 3.5c2.5 2.3 3.6 5.3 3.6 8.5s-1.1 6.2-3.6 8.5c-2.5-2.3-3.6-5.3-3.6-8.5S9.5 5.8 12 3.5z"/>',
  code: '<path d="M8.5 8l-4 4 4 4M15.5 8l4 4-4 4M13.2 5.5l-2.4 13"/>',
  globe: '<circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17M12 3.5c2.5 2.3 3.6 5.3 3.6 8.5s-1.1 6.2-3.6 8.5c-2.5-2.3-3.6-5.3-3.6-8.5S9.5 5.8 12 3.5z"/>',
  compass: '<circle cx="12" cy="12" r="8.5"/><path d="M12 5.5l2.2 6.5H9.8z" fill="currentColor" stroke="none"/><path d="M12 18.5l-2.2-6.5h4.4z"/>',
  shield: '<path d="M12 3.5l7 2.8v5.4c0 4.4-3 7.8-7 8.8-4-1-7-4.4-7-8.8V6.3z"/><path d="M9 12l2.2 2.2L15.5 10"/>',
  calendar: '<rect x="4" y="5.5" width="16" height="14.5" rx="2.5"/><path d="M4 10h16M8.5 3.5v4M15.5 3.5v4"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 3v2M12 19v2M3 12h2M19 12h2M5.6 5.6l1.4 1.4M17 17l1.4 1.4M5.6 18.4 7 17M17 7l1.4-1.4"/>',
  exam: '<path d="M6 3.5h8.5L18 7v13.5H6z"/><path d="M14 3.5V7.5h4M9 12h6M9 15.5h4"/>',
  school: '<path d="M3.5 20.5h17M5 20.5v-9l7-4.5 7 4.5v9"/><path d="M10 20.5v-4.5h4v4.5"/><path d="M12 7V3.5l3 1.2-3 1.2"/><path d="M8 13h.01M16 13h.01"/>',
  apps: '<rect x="4" y="4" width="6.5" height="6.5" rx="1.8"/><rect x="13.5" y="4" width="6.5" height="6.5" rx="1.8"/><rect x="4" y="13.5" width="6.5" height="6.5" rx="1.8"/><rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1.8"/>',
  play: '<path d="M7 4.5v15l12-7.5z"/>',
  phone: '<path d="M6.5 3.5h3l1.5 4-2 1.5a11 11 0 0 0 6 6l1.5-2 4 1.5v3a2 2 0 0 1-2 2A16 16 0 0 1 4.5 5.5a2 2 0 0 1 2-2z"/>',
  family: '<circle cx="9" cy="8" r="3"/><path d="M3.5 19.5a5.5 5.5 0 0 1 11 0"/><circle cx="17" cy="9.5" r="2.3"/><path d="M15.5 14.2a4.5 4.5 0 0 1 5.5 4.3"/>',
  alert: '<path d="M12 4l9 15.5H3z"/><path d="M12 10v4"/><circle cx="12" cy="16.8" r=".4" fill="currentColor"/>',
  heart: '<path d="M12 19.5s-7.5-4.4-7.5-10a4.2 4.2 0 0 1 7.5-2.6 4.2 4.2 0 0 1 7.5 2.6c0 5.6-7.5 10-7.5 10z"/>',
  refresh: '<path d="M19.5 12a7.5 7.5 0 1 1-2.2-5.3"/><path d="M19.5 4.5v4h-4"/>',
  qr: '<rect x="4" y="4" width="6" height="6" rx="1"/><rect x="14" y="4" width="6" height="6" rx="1"/><rect x="4" y="14" width="6" height="6" rx="1"/><path d="M14 14h2.5v2.5H14zM17.5 17.5H20V20h-2.5zM14 20h1M20 14v1"/>',
  torch: '<path d="M8 3.5h8v4l-2 3v10h-4v-10l-2-3z"/><path d="M12 13v2"/>',
  keyboard: '<rect x="3" y="6" width="18" height="12" rx="2.5"/><path d="M7 10h.01M10.5 10h.01M14 10h.01M17 10h.01M7 14h10"/>',
  share: '<circle cx="17.5" cy="6" r="2.5"/><circle cx="6.5" cy="12" r="2.5"/><circle cx="17.5" cy="18" r="2.5"/><path d="M8.7 10.8l6.6-3.6M8.7 13.2l6.6 3.6"/>',
  info: '<circle cx="12" cy="12" r="8.5"/><path d="M12 11v5.5"/><circle cx="12" cy="7.8" r=".4" fill="currentColor"/>',
  moon: '<path d="M19 14.5A7.5 7.5 0 0 1 9.5 5a7.5 7.5 0 1 0 9.5 9.5z"/>',
  download: '<path d="M12 4v11M7.5 10.5 12 15l4.5-4.5"/><path d="M5 19.5h14"/>',
  down: '<path d="M12 5v14M6.5 13.5 12 19l5.5-5.5"/>',
  cloudoff: '<path d="M3 3l18 18"/><path d="M7.5 8.3A5 5 0 0 0 6.5 18h10M19.6 16.4A3.8 3.8 0 0 0 17 9.6a5.5 5.5 0 0 0-6.8-4"/>',
  plug: '<path d="M9 3.5v4M15 3.5v4M6.5 7.5h11V11a5.5 5.5 0 0 1-11 0z"/><path d="M12 16.5v4"/>',
  hourglass: '<path d="M7 3.5h10M7 20.5h10M8 3.5c0 4 8 5 8 8.5s-8 4.5-8 8.5M16 3.5c0 4-8 5-8 8.5s8 4.5 8 8.5"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  minus: '<path d="M5 12h14"/>',
  more: '<circle cx="12" cy="5.5" r="1" fill="currentColor"/><circle cx="12" cy="12" r="1" fill="currentColor"/><circle cx="12" cy="18.5" r="1" fill="currentColor"/>',
  bell: '<path d="M6.5 16.5V11a5.5 5.5 0 0 1 11 0v5.5l1.5 2H5z"/><path d="M10 20.5a2.2 2.2 0 0 0 4 0"/>',
  edit: '<path d="M4.5 19.5l1-4.5 10-10 3.5 3.5-10 10z"/><path d="M13.5 7l3.5 3.5"/>',
  camera: '<path d="M4 8.5h3.5l1.5-2.5h6l1.5 2.5H20v11H4z"/><circle cx="12" cy="13.5" r="3.5"/>',
  sparkle: '<path d="M12 4l1.8 5.2L19 11l-5.2 1.8L12 18l-1.8-5.2L5 11l5.2-1.8z"/>',
  bulb: '<path d="M9 17.5h6M10 20.5h4"/><path d="M12 3.5a6 6 0 0 0-3.5 10.9c.6.5 1 1.2 1 2v.6h5v-.6c0-.8.4-1.5 1-2A6 6 0 0 0 12 3.5z"/>',
  calc: '<rect x="5.5" y="3.5" width="13" height="17" rx="2.5"/><path d="M8.5 7.5h7M9 12h.01M12 12h.01M15 12h.01M9 15.5h.01M12 15.5h.01M15 15.5h.01"/>',
  game: '<path d="M7 8h10a4 4 0 0 1 4 4.3l-.4 3.6a2.4 2.4 0 0 1-4.3 1.2L15 15.5H9l-1.3 1.6a2.4 2.4 0 0 1-4.3-1.2L3 12.3A4 4 0 0 1 7 8z"/><path d="M8 11v3M6.5 12.5h3M15.5 12h.01M17.5 13.5h.01"/>',
};
const ic = (n, cls = '') => `<svg class="i ${cls}" viewBox="0 0 24 24" aria-hidden="true">${I[n]}</svg>`;

/* ---------------- Child portraits (stand-ins for the photo the parent adds) ---------------- */
const face = {
  riya: `<svg viewBox="0 0 96 96" aria-hidden="true"><rect width="96" height="96" fill="#FFD9C7"/>
    <path d="M20 40c0-18 12-28 28-28s28 10 28 28c0 9-2 18-6 26H26c-4-8-6-17-6-26z" fill="#241612"/>
    <path d="M12 96c3-17 17-26 36-26s33 9 36 26z" fill="#0D9488"/>
    <path d="M40 70h16l-3 9h-10z" fill="#B97754"/>
    <path d="M39 64h18v8c0 4-4 6-9 6s-9-2-9-6z" fill="#B97754"/>
    <ellipse cx="48" cy="46" rx="18" ry="20" fill="#C98962"/>
    <path d="M29 44c1-14 9-22 20-22 9 0 16 5 18 15-7-1-14-5-18-11-3 8-11 15-20 18z" fill="#241612"/>
    <ellipse cx="41" cy="48" rx="2.2" ry="2.6" fill="#241612"/><ellipse cx="55" cy="48" rx="2.2" ry="2.6" fill="#241612"/>
    <path d="M42.5 57c3 2.6 8 2.6 11 0" fill="none" stroke="#7A3B2A" stroke-width="2.2" stroke-linecap="round"/>
    <circle cx="35.5" cy="54" r="3" fill="#E3897A" opacity=".45"/><circle cx="60.5" cy="54" r="3" fill="#E3897A" opacity=".45"/>
    <circle cx="30.5" cy="52" r="1.8" fill="#E9A21F"/><circle cx="65.5" cy="52" r="1.8" fill="#E9A21F"/>
    <path d="M30 30c-4 2-7 6-7 10" fill="none" stroke="#241612" stroke-width="6" stroke-linecap="round"/>
    <circle cx="66" cy="27" r="7" fill="#241612"/><circle cx="66" cy="27" r="2.2" fill="#C4314B"/></svg>`,
  aman: `<svg viewBox="0 0 96 96" aria-hidden="true"><rect width="96" height="96" fill="#D9E5FF"/>
    <path d="M12 96c3-17 17-26 36-26s33 9 36 26z" fill="#E9A21F"/>
    <path d="M38 72l10 9 10-9" fill="#F6C95B"/>
    <path d="M40 64h16v8c0 4-4 6-8 6s-8-2-8-6z" fill="#A86B48"/>
    <ellipse cx="48" cy="47" rx="18" ry="19.5" fill="#B5784F"/>
    <ellipse cx="29.5" cy="49" rx="3.5" ry="5" fill="#A86B48"/><ellipse cx="66.5" cy="49" rx="3.5" ry="5" fill="#A86B48"/>
    <path d="M29 44c-1-14 7-23 19-23 13 0 20 8 19 22-4-5-9-8-15-9-5 4-14 7-23 10z" fill="#1E1410"/>
    <ellipse cx="41" cy="49" rx="2.2" ry="2.6" fill="#1E1410"/><ellipse cx="55" cy="49" rx="2.2" ry="2.6" fill="#1E1410"/>
    <path d="M42 57.5c3 3 9 3 12 0" fill="none" stroke="#5E2E1E" stroke-width="2.2" stroke-linecap="round"/>
    <path d="M37.5 43.5h6M52.5 43.5h6" stroke="#1E1410" stroke-width="2" stroke-linecap="round"/></svg>`,
};
/* The symbol each child picked on the computer's profile screen (contract avatars: kite, sun, ...). */
const badge = {
  riya: `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3l6 7-6 9-6-9z" fill="#C2185B"/><path d="M12 3v16M6 10h12" stroke="#fff" stroke-width="1.2"/><path d="M12 19c-1 1.5 1 2 0 3.5" stroke="#C2185B" stroke-width="1.4" fill="none" stroke-linecap="round"/></svg>`,
  aman: `<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="4.5" fill="#E9A21F"/><path d="M12 2.5v3M12 18.5v3M2.5 12h3M18.5 12h3M5.3 5.3l2.1 2.1M16.6 16.6l2.1 2.1M5.3 18.7l2.1-2.1M16.6 7.4l2.1-2.1" stroke="#E9A21F" stroke-width="1.8" stroke-linecap="round"/></svg>`,
};

/* Ring: fraction of today's time still left */
function ring(size, stroke, frac) {
  const r = (size - stroke) / 2, c = 2 * Math.PI * r, len = Math.max(0, Math.min(1, frac)) * c;
  return `<svg class="ring" viewBox="0 0 ${size} ${size}" aria-hidden="true">
    <circle class="track" cx="${size / 2}" cy="${size / 2}" r="${r}" fill="none" stroke-width="${stroke}"/>
    ${frac > 0 ? `<circle class="left" cx="${size / 2}" cy="${size / 2}" r="${r}" fill="none" stroke-width="${stroke}" stroke-linecap="round" stroke-dasharray="${len.toFixed(1)} ${c.toFixed(1)}"/>` : ''}</svg>`;
}

/* ---------------- Page shell ---------------- */
let L = 'hi';
const t = (en, hi) => (L === 'hi' ? hi : en);

function statusbar() {
  return `<div class="statusbar" aria-hidden="true"><span>10:42</span><span class="sys">
    <svg viewBox="0 0 16 16"><path d="M1 13h2v2H1zM5 10h2v5H5zM9 7h2v8H9zM13 3h2v12h-2z"/></svg>
    <svg viewBox="0 0 16 16"><path d="M8 13.5 1 6a10 10 0 0 1 14 0z"/></svg>
    <svg viewBox="0 0 16 16"><rect x="1" y="4" width="12.5" height="8" rx="2" fill="none" stroke="currentColor" stroke-width="1.4"/><rect x="2.8" y="5.8" width="7" height="4.4" rx="1"/><rect x="14.3" y="6.5" width="1.4" height="3" rx=".6"/></svg></span></div>`;
}
const langpill = () => `<button class="langpill" aria-label="${t('Language: English. Switch to Hindi', 'भाषा: हिंदी। English चुनें')}"><span class="glyph">${t('अ', 'A')}</span>${t('हिंदी', 'English')}</button>`;
const helpbtn = () => `<button class="iconbtn" aria-label="${t('Help', 'मदद')}">${ic('help')}</button>`;

function tabbar(cur) {
  const tabs = [['home', 'home', t('Home', 'होम')], ['rules', 'rules', t('Rules', 'नियम')], ['report', 'report', t('Report', 'रिपोर्ट')], ['help', 'help', t('Help', 'मदद')]];
  return `<nav class="tabbar" aria-label="${t('Main', 'मुख्य')}">${tabs.map(([k, i, label]) =>
    `<a class="tab" href="#"${k === cur ? ' aria-current="page"' : ''}><span class="pill">${ic(i)}</span>${label}</a>`).join('')}</nav>`;
}

function page(file, { title, body, theme, lang }) {
  return `<!doctype html>
<html lang="${lang}" data-theme="${theme}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="theme-color" content="${theme === 'dark' ? '#0D111B' : '#EEF2F8'}">
<title>${title}</title>
<link rel="stylesheet" href="../../desktop/fonts/fonts.css">
<link rel="stylesheet" href="aangan.css">
</head>
<body>
${body}
</body>
</html>
`;
}

/* ---------------- Data (one family, one shared computer, one afternoon) ---------------- */
const kids = {
  riya: { name: () => t('Riya', 'रिया'), cls: () => t('Class 7', 'कक्षा 7'), she: true },
  aman: { name: () => t('Aman', 'अमन'), cls: () => t('Class 4', 'कक्षा 4'), she: false },
};
const pcName = () => t('Home computer', 'घर का कंप्यूटर');
const can = (k) => (kids[k].she ? t('can', 'सकती') : t('can', 'सकता'));

const apps = () => [
  { id: 'books', icon: 'book', name: t('Books', 'किताबें'), min: 52, limit: t('No limit', 'कोई सीमा नहीं'), learn: true },
  { id: 'ask', icon: 'ask', name: t('Ask (tutor)', 'पूछो (ट्यूटर)'), min: 28, limit: t('No limit', 'कोई सीमा नहीं'), learn: true },
  { id: 'wiki', icon: 'wiki', name: t('Wikipedia', 'विकिपीडिया'), min: 12, limit: t('30 min a day', 'रोज़ 30 मिनट'), learn: true, set: true },
  { id: 'code', icon: 'code', name: t('Coding', 'कोडिंग'), min: 10, limit: t('No limit', 'कोई सीमा नहीं'), learn: true },
  { id: 'web', icon: 'compass', name: t('Internet', 'इंटरनेट'), min: 8, limit: t('45 min a day', 'रोज़ 45 मिनट'), set: true },
];
const appColor = { books: '#1446A0', ask: '#0D9488', wiki: '#5B6475', code: '#6D3FC0', web: '#E9A21F' };
const appTile = (a) => `<span class="app ${a.id}${a.id === 'web' ? ' round' : ''}">${ic(a.icon)}</span>`;
const mins = (m) => {
  const h = Math.floor(m / 60), r = m % 60;
  if (L === 'hi') return h ? `${h} घंटा${r ? ` ${r} मिनट` : ''}` : `${r} मिनट`;
  return h ? `${h} h${r ? ` ${r} min` : ''}` : `${r} min`;
};

/* ---------------- Pieces ---------------- */
function childHero(k, state = 'go', compact = false) {
  const K = kids[k];
  const sayGo = t(`${K.name()} can use the computer now`, `${K.name()} अभी कंप्यूटर चला ${can(k)} है`);
  const sayStop = t('Locked by you at 10:43', 'आपने 10:43 पर लॉक किया');
  const liveGo = t('On the computer now', 'अभी कंप्यूटर पर है');
  const liveStop = t('Computer locked', 'कंप्यूटर लॉक है');
  const frac = 70 / 180;
  const acts = `<div class="actions">
    ${state === 'stop'
      ? `<button class="act lock"><span class="disc">${ic('unlock', 's28')}</span>${t('Unlock', 'अनलॉक करें')}</button>`
      : `<button class="act lock"><span class="disc">${ic('lock', 's28')}</span>${t('Lock now', 'अभी लॉक करें')}</button>`}
    <button class="act time"><span class="disc">${ic('addtime', 's28')}</span>${t('Add time', 'समय बढ़ाएँ')}</button>
    <button class="act net"><span class="disc">${ic('wifioff', 's28')}</span>${t('Pause internet', 'इंटरनेट रोकें')}</button>
  </div>`;
  if (compact) return `<section class="child compact ${state}" aria-label="${K.name()}">
  <div class="cmp"><div class="halo sm">${ring(104, 8, frac)}<div class="face">${face[k]}</div></div>
  <div class="status"><span class="live"><span class="dot"></span>${state === 'stop' ? liveStop : liveGo}</span>
    <p class="say">${state === 'stop' ? sayStop : sayGo}</p><p class="big">${mins(70)}<small>${t('left today', 'आज बाकी')}</small></p></div></div>
  ${acts}
</section>`;
  return `<section class="child ${state}" aria-label="${K.name()}">
  <div class="top"><span class="live"><span class="dot"></span>${state === 'stop' ? liveStop : liveGo}</span>
    <button class="listen" aria-label="${t('Listen', 'सुनें')}">${ic('speaker', 's20')}${t('Listen', 'सुनें')}</button></div>
  <div class="halo">${ring(132, 10, frac)}<div class="face">${face[k]}</div><span class="badge">${badge[k]}</span></div>
  <div class="who"><p class="name">${K.name()}</p><p class="meta">${K.cls()}, ${pcName()}</p></div>
  <div class="status"><p class="say">${state === 'stop' ? sayStop : sayGo}</p>
    <p class="big">${mins(70)}<small>${state === 'stop' ? t('left, paused while locked', 'बाकी, लॉक में रुका है') : t('left today', 'आज बाकी')}</small></p></div>
  ${acts}
</section>`;
}

function kidRow(k, state, line) {
  return `<a class="kid" href="#"><span class="mini">${ring(60, 5, state === 'rest' ? 0 : 0.5)}<span class="face">${face[k]}</span></span>
  <span class="txt"><span class="nm">${kids[k].name()}</span><span class="st" style="display:block">${line}</span></span>
  <span class="chev">${ic('chev')}</span></a>`;
}

function appbarHome() {
  return `<header class="appbar"><div class="title"><h1>${t('Namaste', 'नमस्ते')}</h1><p class="sub">${t('Sharma family', 'शर्मा परिवार')}</p></div>
  ${langpill()}<button class="iconbtn bell" aria-label="${t('Updates: 1 new', 'सूचनाएँ: 1 नई')}">${ic('bell')}<span class="unread"></span></button></header>`;
}
function appbarBack(title, sub = '', extra = '') {
  return `<header class="appbar"><button class="iconbtn" aria-label="${t('Back', 'वापस')}">${ic('back')}</button>
  ${extra}<div class="title"><h1>${title}</h1>${sub ? `<p class="sub">${sub}</p>` : ''}</div>${helpbtn()}</header>`;
}
function appbarTab(title, sub = '') {
  return `<header class="appbar"><div class="title"><h1>${title}</h1>${sub ? `<p class="sub">${sub}</p>` : ''}</div>${langpill()}${helpbtn()}</header>`;
}

/* ---------------- Screens ---------------- */
const S = {};

S.home = () => `<div class="phone">${statusbar()}${appbarHome()}
<main>
  ${childHero('riya')}
  ${kidRow('aman', 'rest', t('Computer time is over for today. <b>Opens tomorrow at 6 am.</b>', 'आज का समय पूरा हो गया। <b>कल सुबह 6 बजे से।</b>'))}
  <div class="notice"><span class="ic amber">${ic('report')}</span><div><div class="t">${t('Weekly report is ready', 'हफ़्ते की रिपोर्ट तैयार है')}</div>
    <div class="d">${t('Riya used the computer 1 hour more than last week.', 'रिया ने पिछले हफ़्ते से 1 घंटा ज़्यादा कंप्यूटर चलाया।')}</div></div></div>
</main>${tabbar('home')}</div>`;

S.child = () => {
  const A = apps();
  const total = A.reduce((s, a) => s + a.min, 0);
  return `<div class="phone">${statusbar()}${appbarBack(kids.riya.name(), `${kids.riya.cls()}, ${pcName()}`, `<span class="appface">${face.riya}</span>`)}
<main>
  ${childHero('riya', 'go', true)}
  <div class="card">
    <h3>${t('Today', 'आज')}</h3>
    <div class="big-num" style="margin-top:6px">${mins(total)} <small>${t('used of 3 h', '3 घंटे में से चलाया')}</small></div>
    <div class="meter" style="margin-top:12px" role="img" aria-label="${t('Time per app', 'हर ऐप का समय')}">${A.map((a) => `<i style="width:${(a.min / 180) * 100}%;background:${appColor[a.id]}"></i>`).join('')}</div>
    <div class="legend">${A.map((a) => `<span style="--c:${appColor[a.id]}">${a.name}</span>`).join('')}</div>
  </div>
  <div class="list">
    ${A.map((a) => `<div class="row">${appTile(a)}<div class="txt"><div class="t">${a.name}</div><div class="d">${a.set ? `${t('Limit', 'सीमा')}: ${a.limit}` : a.learn ? t('Study', 'पढ़ाई') : ''}</div></div><span class="end val">${mins(a.min)}</span></div>`).join('')}
  </div>
  <div class="card">
    <h3>${t('Allowed today', 'आज कब चला सकती है')}</h3>
    <p class="lede">${t('6:00 am to 9:00 pm', 'सुबह 6 बजे से रात 9 बजे तक')}</p>
    <div class="lane" role="img" aria-label="${t('Allowed hours and now', 'चलाने का समय और अभी')}">
      <span class="ok" style="left:${(6 / 24) * 100}%;width:${(15 / 24) * 100}%"></span>
      <span class="used" style="left:${(7.5 / 24) * 100}%;width:${(0.8 / 24) * 100}%"></span>
      <span class="used" style="left:${(9.3 / 24) * 100}%;width:${(1.2 / 24) * 100}%"></span>
      <span class="now" style="left:${(10.7 / 24) * 100}%"></span>
    </div>
    <div class="lane-scale"><span>12</span><span>${t('6 am', 'सुबह 6')}</span><span>${t('noon', 'दोपहर 12')}</span><span>${t('6 pm', 'शाम 6')}</span><span>12</span></div>
  </div>
  <div class="promise">${ic('shield')}<span>${t('You see time only. Websites, the screen and messages stay on the computer.', 'आपको सिर्फ़ समय दिखता है। वेबसाइटें, स्क्रीन और संदेश कंप्यूटर पर ही रहते हैं।')}</span></div>
</main>${tabbar('home')}</div>`;
};

S.rules = () => `<div class="phone">${statusbar()}${appbarTab(t('Rules', 'नियम'))}
<main>
  <div class="forwho" role="radiogroup" aria-label="${t('Rules for', 'किसके नियम')}">
    <button class="p" role="radio" aria-checked="true"><span class="f">${face.riya}</span>${kids.riya.name()}</button>
    <button class="p" role="radio" aria-checked="false"><span class="f">${face.aman}</span>${kids.aman.name()}</button>
  </div>
  <div class="section-h"><h2>${t('Choose a routine', 'दिनचर्या चुनें')}</h2></div>
  <div class="presets" role="radiogroup">
    <button class="preset" role="radio" aria-checked="true"><span class="pic ic blue">${ic('school', 's28')}</span><span class="txt"><span class="t" style="display:block">${t('School days', 'स्कूल के दिन')}</span>
      <span class="d" style="display:block">${t('3 hours a day, 6 am to 9 pm. All study apps.', 'रोज़ 3 घंटे, सुबह 6 से रात 9 तक। पढ़ाई के सारे ऐप।')}</span><span class="now">${t('On now', 'अभी चालू')}</span></span><span class="radio"></span></button>
    <button class="preset" role="radio" aria-checked="false"><span class="pic ic red">${ic('exam', 's28')}</span><span class="txt"><span class="t" style="display:block">${t('Exam week', 'परीक्षा का हफ़्ता')}</span>
      <span class="d" style="display:block">${t('Books and practice only. No internet, no tutor.', 'सिर्फ़ किताबें और अभ्यास। इंटरनेट और ट्यूटर बंद।')}</span></span><span class="radio"></span></button>
    <button class="preset" role="radio" aria-checked="false"><span class="pic ic amber">${ic('sun', 's28')}</span><span class="txt"><span class="t" style="display:block">${t('Holidays', 'छुट्टियाँ')}</span>
      <span class="d" style="display:block">${t('4 hours a day, 8 am to 10 pm. Games allowed.', 'रोज़ 4 घंटे, सुबह 8 से रात 10 तक। खेल भी।')}</span></span><span class="radio"></span></button>
  </div>
  <div class="section-h"><h2>${t('In this routine', 'इस दिनचर्या में')}</h2></div>
  <div class="list">
    <div class="row"><span class="ic green">${ic('hourglass')}</span><div class="txt"><div class="t">${t('Time each day', 'रोज़ का समय')}</div></div>
      <div class="stepper"><button aria-label="${t('Less', 'कम')}">${ic('minus', 's20')}</button><span class="v">${t('3 h', '3 घंटे')}</span><button aria-label="${t('More', 'ज़्यादा')}">${ic('plus', 's20')}</button></div></div>
    <a class="row" href="#"><span class="ic blue">${ic('clock')}</span><div class="txt"><div class="t">${t('When it can be used', 'कब चला सकते हैं')}</div><div class="d">${t('6:00 am to 9:00 pm, every day', 'सुबह 6 से रात 9, हर दिन')}</div></div><span class="end">${ic('chev')}</span></a>
    <a class="row" href="#"><span class="ic blue">${ic('apps')}</span><div class="txt"><div class="t">${t('Apps and their time', 'ऐप और उनका समय')}</div><div class="d">${t('5 apps, 2 with a limit', '5 ऐप, 2 पर सीमा')}</div></div><span class="end">${ic('chev')}</span></a>
    <div class="row"><span class="ic green">${ic('shield')}</span><div class="txt"><div class="t">${t('Safe internet', 'सुरक्षित इंटरनेट')}</div><div class="d">${t('Blocks adult, betting and scam sites', 'गंदी, सट्टे और धोखे वाली साइटें बंद')}</div></div><span class="sw on" role="switch" aria-checked="true"></span></div>
    <div class="row"><span class="ic">${ic('download')}</span><div class="txt"><div class="t">${t('Install new apps', 'नए ऐप डालना')}</div><div class="d">${t('Off: only you can add apps', 'बंद: सिर्फ़ आप ऐप जोड़ सकते हैं')}</div></div><span class="sw" role="switch" aria-checked="false"></span></div>
  </div>
</main>${tabbar('rules')}</div>`;

S.apps = () => {
  const A = apps();
  const extra = [
    { id: 'calc', icon: 'calc', name: t('Calculator', 'कैलकुलेटर'), min: 0, limit: t('No limit', 'कोई सीमा नहीं') },
    { id: 'games', icon: 'game', name: t('Games', 'खेल'), min: 0, limit: t('Off', 'बंद'), off: true },
  ];
  return `<div class="phone">${statusbar()}${appbarBack(t('Apps and their time', 'ऐप और उनका समय'), t('Riya, School days', 'रिया, स्कूल के दिन'))}
<main>
  <div class="notice warm"><span class="ic" style="background:var(--surface)">${ic('bulb')}</span><div><div class="t">${t('Study apps first', 'पहले पढ़ाई के ऐप')}</div><div class="d">${t('Books, Ask and Coding have no limit. Give the internet a daily time.', 'किताबें, पूछो और कोडिंग पर कोई सीमा नहीं। इंटरनेट को रोज़ का समय दें।')}</div></div></div>
  <div class="list">
    ${[...A, ...extra].map((a) => `<a class="row" href="#">${appTile(a)}<div class="txt"><div class="t">${a.name}</div><div class="d">${a.off ? t('Not allowed', 'चलाने की अनुमति नहीं') : `${t('Today', 'आज')} ${mins(a.min)}`}</div></div>
      <span class="chip" style="height:36px;padding:0 12px;font-size:14px;${a.set ? 'background:var(--accent-soft);box-shadow:none;color:var(--accent-ink)' : a.off ? 'background:var(--stop-wash);box-shadow:none;color:var(--stop)' : 'box-shadow:none;background:var(--surface-2)'}">${a.limit}</span></a>`).join('')}
  </div>
  <div class="promise">${ic('info')}<span>${t('An app limit works inside the 3 hours. When the 3 hours end, every app stops.', 'ऐप की सीमा 3 घंटे के अंदर ही गिनी जाती है। 3 घंटे पूरे होते ही हर ऐप बंद।')}</span></div>
</main>${tabbar('rules')}</div>`;
};

S['app-limit'] = () => `${S.apps()}<div class="scrim"></div>
<div class="sheet" role="dialog" aria-modal="true" aria-labelledby="sh">
  <div class="grip"></div>
  <div style="display:flex;align-items:center;gap:14px"><span class="app wiki" style="width:52px;height:52px">${ic('wiki')}</span>
    <div><h2 id="sh" style="text-align:left">${t('Wikipedia', 'विकिपीडिया')}</h2><p class="lede" style="text-align:left;margin:0">${t('Used 12 min today', 'आज 12 मिनट चलाया')}</p></div></div>
  <p style="font-weight:700;margin:20px 0 10px">${t('Time each day', 'रोज़ कितना समय')}</p>
  <div class="chips" role="radiogroup">
    <button class="chip" role="radio" aria-checked="false">${t('15 min', '15 मिनट')}</button>
    <button class="chip" role="radio" aria-checked="true">${ic('check', 's20')}${t('30 min', '30 मिनट')}</button>
    <button class="chip" role="radio" aria-checked="false">${t('1 hour', '1 घंटा')}</button>
    <button class="chip" role="radio" aria-checked="false">${t('No limit', 'कोई सीमा नहीं')}</button>
    <button class="chip" role="radio" aria-checked="false">${t('Off', 'बंद')}</button>
  </div>
  <p style="font-weight:700;margin:20px 0 10px">${t('When', 'कब')}</p>
  <div class="chips" role="radiogroup">
    <button class="chip" role="radio" aria-checked="true">${ic('check', 's20')}${t('Any time', 'कभी भी')}</button>
    <button class="chip" role="radio" aria-checked="false">${ic('moon', 's20')}${t('Evening, 4 to 7 pm', 'शाम 4 से 7')}</button>
  </div>
  <div class="stack" style="margin-top:24px"><button class="btn primary">${t('Save', 'सेव करें')}</button><button class="btn ghost">${t('Not now', 'रहने दें')}</button></div>
</div>`;

S['confirm-lock'] = () => `${S.home()}<div class="scrim"></div>
<div class="sheet" role="dialog" aria-modal="true" aria-labelledby="sh">
  <div class="grip"></div>
  <div class="hero-ic" style="background:var(--stop-wash);color:var(--stop)">${ic('lock', 's40')}</div>
  <h2 id="sh">${t('Lock the home computer now?', 'घर का कंप्यूटर अभी लॉक करें?')}</h2>
  <p class="lede">${t('Riya is using it.', 'रिया अभी इसे चला रही है।')}</p>
  <div class="preview"><span class="scr">${ic('lock')}</span><div><div class="cap">${t('Riya will see', 'रिया को दिखेगा')}</div><div class="msg">${t('Locked by your guardian', 'आपके अभिभावक ने लॉक किया है')}</div></div></div>
  <ul class="facts">
    <li><span class="ic">${ic('check')}</span><span>${t('Her work is kept. The computer does not turn off.', 'उसका काम सुरक्षित रहेगा। कंप्यूटर बंद नहीं होगा।')}</span></li>
    <li><span class="ic">${ic('unlock')}</span><span>${t('Unlock it any time from this app.', 'आप कभी भी इसी ऐप से खोल सकते हैं।')}</span></li>
  </ul>
  <div class="stack"><button class="btn danger">${ic('lock', 's20')}${t('Yes, lock now', 'हाँ, अभी लॉक करें')}</button><button class="btn quiet">${t('Not now', 'रहने दें')}</button></div>
</div>`;

S['confirm-time'] = () => `${S.home()}<div class="scrim"></div>
<div class="sheet" role="dialog" aria-modal="true" aria-labelledby="sh">
  <div class="grip"></div>
  <div class="hero-ic" style="background:var(--go-wash);color:var(--go)">${ic('addtime', 's40')}</div>
  <h2 id="sh">${t('Give Riya more time today', 'रिया को आज और समय दें')}</h2>
  <p class="lede">${t('Only for today. Tomorrow the usual 3 hours.', 'सिर्फ़ आज के लिए। कल फिर रोज़ के 3 घंटे।')}</p>
  <div class="timechoice" role="radiogroup">
    <button class="tc" role="radio" aria-checked="false"><span class="n">15</span><span class="u">${t('minutes', 'मिनट')}</span></button>
    <button class="tc" role="radio" aria-checked="true"><span class="n">30</span><span class="u">${t('minutes', 'मिनट')}</span></button>
    <button class="tc" role="radio" aria-checked="false"><span class="n">60</span><span class="u">${t('minutes', 'मिनट')}</span></button>
  </div>
  <p class="after">${t('Time left will be <b>1 h 40 min</b>', 'अब बचा समय होगा <b>1 घंटा 40 मिनट</b>')}</p>
  <div class="stack"><button class="btn go">${ic('plus', 's20')}${t('Add 30 minutes', '30 मिनट जोड़ें')}</button><button class="btn quiet">${t('Not now', 'रहने दें')}</button></div>
</div>`;

S['confirm-net'] = () => `${S.home()}<div class="scrim"></div>
<div class="sheet" role="dialog" aria-modal="true" aria-labelledby="sh">
  <div class="grip"></div>
  <div class="hero-ic" style="background:var(--accent-soft);color:var(--accent-ink)">${ic('wifioff', 's40')}</div>
  <h2 id="sh">${t('Pause the internet?', 'इंटरनेट रोकें?')}</h2>
  <p class="lede">${t('On the home computer, for everyone.', 'घर के कंप्यूटर पर, सबके लिए।')}</p>
  <ul class="facts">
    <li><span class="ic">${ic('book')}</span><span>${t('Books, practice, Wikipedia and the tutor keep working. They are on the computer.', 'किताबें, अभ्यास, विकिपीडिया और ट्यूटर चलते रहेंगे। ये कंप्यूटर में ही हैं।')}</span></li>
    <li><span class="ic">${ic('wifi')}</span><span>${t('Websites and videos stop until you turn it back on.', 'वेबसाइटें और वीडियो तब तक बंद, जब तक आप वापस चालू न करें।')}</span></li>
  </ul>
  <div class="stack"><button class="btn primary">${ic('wifioff', 's20')}${t('Yes, pause internet', 'हाँ, इंटरनेट रोकें')}</button><button class="btn quiet">${t('Not now', 'रहने दें')}</button></div>
</div>`;

S.done = () => `<div class="receipt done">${statusbar()}<header class="appbar"><button class="iconbtn" aria-label="${t('Close', 'बंद करें')}">${ic('x')}</button><div class="title"></div><button class="iconbtn" aria-label="${t('Listen', 'सुनें')}">${ic('speaker')}</button></header>
<div class="body">
  <div class="mark"><div class="inner">${ic('lock')}</div><span class="ok">${ic('check')}</span></div>
  <h1>${t('Home computer is locked', 'घर का कंप्यूटर लॉक हो गया')}</h1>
  <p class="when">${t('Today, 10:43 am', 'आज, सुबह 10:43')}</p>
  <div class="slip">
    <div class="ln"><span class="k">${t('Computer', 'कंप्यूटर')}</span><span class="v">${pcName()}</span></div>
    <div class="ln"><span class="k">${t('Was using it', 'चला रही थी')}</span><span class="v">${kids.riya.name()}</span></div>
    <div class="ln"><span class="k">${t('Computer says', 'कंप्यूटर से जवाब')}</span><span class="v tick">${ic('check', 's20')}${t('Done', 'हो गया')}</span></div>
  </div>
</div>
<div class="foot"><button class="btn on-rc">${t('Go to home', 'होम पर जाएँ')}</button><button class="btn on-rc-quiet">${ic('unlock', 's20')}${t('Unlock', 'अनलॉक करें')}</button></div></div>`;

S.waiting = () => `<div class="receipt wait">${statusbar()}<header class="appbar"><button class="iconbtn" aria-label="${t('Close', 'बंद करें')}">${ic('x')}</button><div class="title"></div><button class="iconbtn" aria-label="${t('Listen', 'सुनें')}">${ic('speaker')}</button></header>
<div class="body">
  <div class="mark"><div class="inner">${ic('plug')}</div></div>
  <h1>${t('The computer is off', 'कंप्यूटर बंद है')}</h1>
  <p class="when">${t('It will lock as soon as it is turned on, within 10 minutes. After that, try again.', 'चालू होते ही लॉक हो जाएगा, अगले 10 मिनट तक। उसके बाद फिर से कोशिश करें।')}</p>
  <div class="slip">
    <div class="ln"><span class="k">${t('Computer', 'कंप्यूटर')}</span><span class="v">${pcName()}</span></div>
    <div class="ln"><span class="k">${t('Last seen', 'आखिरी बार ऑनलाइन')}</span><span class="v">${t('Today, 9:58 am', 'आज, सुबह 9:58')}</span></div>
    <div class="ln"><span class="k">${t('Sent', 'भेजा')}</span><span class="v">${t('10:43 am', 'सुबह 10:43')}</span></div>
  </div>
</div>
<div class="foot"><button class="btn on-rc">${t('OK', 'ठीक है')}</button><button class="btn on-rc-quiet">${t('Go to home', 'होम पर जाएँ')}</button></div></div>`;

S.locked = () => `<div class="phone">${statusbar()}${appbarHome()}
<main>
  ${childHero('riya', 'stop')}
  ${kidRow('aman', 'rest', t('Computer time is over for today. <b>Opens tomorrow at 6 am.</b>', 'आज का समय पूरा हो गया। <b>कल सुबह 6 बजे से।</b>'))}
</main>${tabbar('home')}</div>`;

S.report = () => {
  const week = [[95, 30], [110, 30], [80, 25], [0, 0], [120, 40], [130, 45], [120, 35]];
  const max = 240;
  const dn = L === 'hi' ? ['सोम', 'मंगल', 'बुध', 'गुरु', 'शुक्र', 'शनि', 'रवि'] : ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
  return `<div class="phone">${statusbar()}${appbarTab(t('Weekly report', 'हफ़्ते की रिपोर्ट'))}
<main>
  <div class="forwho" role="radiogroup">
    <button class="p" role="radio" aria-checked="true"><span class="f">${face.riya}</span>${kids.riya.name()}</button>
    <button class="p" role="radio" aria-checked="false"><span class="f">${face.aman}</span>${kids.aman.name()}</button>
  </div>
  <div class="week"><button class="iconbtn" aria-label="${t('Previous week', 'पिछला हफ़्ता')}">${ic('left')}</button><span class="lbl">${t('15 to 21 December', '15 से 21 दिसंबर')}</span><button class="iconbtn" aria-label="${t('Next week', 'अगला हफ़्ता')}" style="opacity:.35">${ic('chev')}</button></div>
  <div class="card">
    <div style="display:flex;justify-content:space-between;align-items:flex-start;gap:8px"><div><h3>${t('Computer time', 'कंप्यूटर का समय')}</h3>
      <div class="big-num">${t('14 h 20 min', '14 घंटे 20 मिनट')}</div></div>
      <button class="listen" style="background:var(--accent-soft);color:var(--accent-ink)">${ic('speaker', 's20')}${t('Listen', 'सुनें')}</button></div>
    <span class="trend">${ic('down', 's20')}${t('1 h less than last week', 'पिछले हफ़्ते से 1 घंटा कम')}</span>
    <div class="bars" role="img" aria-label="${t('Minutes per day', 'हर दिन के मिनट')}">
      <span class="limit" style="bottom:${(180 / max) * 100}%"><span>${t('3 h', '3 घंटे')}</span></span>
      ${week.map(([a, b]) => (a + b ? `<span class="b"><i class="other" style="height:${(b / max) * 100}%"></i><i class="learn" style="height:${(a / max) * 100}%"></i></span>` : '<span class="b none"><i></i></span>')).join('')}
    </div>
    <div class="days">${dn.map((d, i) => `<span${i === 6 ? ' class="today"' : ''}>${d}</span>`).join('')}</div>
    <p class="lede" style="margin-top:10px">${t('Thursday: the computer was not used.', 'गुरुवार: कंप्यूटर नहीं चला।')}</p>
  </div>
  <div class="split">
    <div class="s" style="--c:var(--accent)"><div class="k">${t('Study', 'पढ़ाई')}</div><div class="v">${t('10 h 55 min', '10 घंटे 55 मिनट')}</div><div class="p">${t('Books, Ask, Coding', 'किताबें, पूछो, कोडिंग')}</div></div>
    <div class="s" style="--c:var(--warn-fill)"><div class="k">${t('Internet', 'इंटरनेट')}</div><div class="v">${t('3 h 25 min', '3 घंटे 25 मिनट')}</div><div class="p">${t('Websites and videos', 'वेबसाइटें, वीडियो')}</div></div>
  </div>
  <div class="tonight"><span class="ic">${ic('heart')}</span><div><div class="t">${t('Tonight, 15 minutes', 'आज रात, 15 मिनट')}</div><div class="d">${t('Ask Riya to show you one chapter she read in Books this week.', 'रिया से कहें कि इस हफ़्ते किताबें में पढ़ा एक पाठ आपको दिखाए।')}</div></div></div>
  <button class="btn outline">${ic('share', 's20')}${t('Send to family', 'परिवार को भेजें')}</button>
</main>${tabbar('report')}</div>`;
};

S.help = () => `<div class="phone">${statusbar()}${appbarTab(t('Help', 'मदद'))}
<main>
  <div class="voice-hero"><span class="play">${ic('play')}</span><div><div class="t">${t('Listen: how this app works', 'सुनें: यह ऐप कैसे चलाएँ')}</div><div class="d">${t('2 minutes, in English', '2 मिनट, हिंदी में')}</div></div></div>
  <div class="section-h"><h2>${t('Short videos', 'छोटे वीडियो')}</h2></div>
  <div class="vids">
    <a class="vid" href="#"><div class="th" style="background:var(--go-wash);color:var(--go)">${ic('addtime', 's40')}<span class="len">0:40</span><span class="pl">${ic('play')}</span></div><div class="cap">${t('Give more time', 'समय कैसे बढ़ाएँ')}</div></a>
    <a class="vid" href="#"><div class="th" style="background:var(--stop-wash);color:var(--stop)">${ic('lock', 's40')}<span class="len">0:35</span><span class="pl">${ic('play')}</span></div><div class="cap">${t('Lock the computer', 'कंप्यूटर लॉक करें')}</div></a>
    <a class="vid" href="#"><div class="th" style="background:var(--accent-soft);color:var(--accent-ink)">${ic('exam', 's40')}<span class="len">0:50</span><span class="pl">${ic('play')}</span></div><div class="cap">${t('Set up exam week', 'परीक्षा का हफ़्ता लगाएँ')}</div></a>
    <a class="vid" href="#"><div class="th" style="background:var(--warn-wash);color:var(--warn)">${ic('qr', 's40')}<span class="len">1:10</span><span class="pl">${ic('play')}</span></div><div class="cap">${t('Link a new computer', 'नया कंप्यूटर जोड़ें')}</div></a>
  </div>
  <div class="list">
    <a class="row" href="#"><span class="ic blue">${ic('family')}</span><div class="txt"><div class="t">${t('Add someone from your family', 'परिवार के किसी सदस्य को जोड़ें')}</div><div class="d">${t('They can help you from their phone', 'वे अपने फ़ोन से आपकी मदद कर सकते हैं')}</div></div><span class="end">${ic('chev')}</span></a>
    <a class="row" href="#"><span class="ic green">${ic('shield')}</span><div class="txt"><div class="t">${t('What this app can see', 'यह ऐप क्या देखता है')}</div><div class="d">${t('Only time. Never websites or the screen.', 'सिर्फ़ समय। वेबसाइटें या स्क्रीन कभी नहीं।')}</div></div><span class="end">${ic('chev')}</span></a>
    <a class="row" href="#"><span class="ic red">${ic('phone')}</span><div class="txt"><div class="t">${t('Online fraud or threats: call 1930', 'ऑनलाइन धोखा या धमकी: 1930 पर कॉल करें')}</div><div class="d">${t('National cyber crime helpline', 'राष्ट्रीय साइबर अपराध हेल्पलाइन')}</div></div><span class="end">${ic('chev')}</span></a>
    <a class="row" href="#"><span class="ic amber">${ic('heart')}</span><div class="txt"><div class="t">${t('Worried about your child: call 14416', 'बच्चे को लेकर चिंता: 14416 पर कॉल करें')}</div><div class="d">${t('Tele-MANAS, free, any time', 'टेली-मानस, मुफ़्त, कभी भी')}</div></div><span class="end">${ic('chev')}</span></a>
  </div>
</main>${tabbar('help')}</div>`;

/* Onboarding art: a computer and a phone, joined */
const linkArt = (dark) => `<svg viewBox="0 0 328 248" aria-hidden="true">
  <circle cx="250" cy="52" r="90" fill="${dark ? '#22325A' : '#CFDDF7'}"/>
  <rect x="34" y="64" width="176" height="114" rx="12" fill="${dark ? '#0F1527' : '#1446A0'}"/>
  <rect x="44" y="74" width="156" height="94" rx="6" fill="${dark ? '#1B2747' : '#E9F0FD'}"/>
  <rect x="104" y="178" width="36" height="20" fill="${dark ? '#0F1527' : '#1446A0'}"/><rect x="82" y="196" width="80" height="10" rx="5" fill="${dark ? '#0F1527' : '#1446A0'}"/>
  <g transform="translate(92 86)"><rect width="60" height="60" rx="6" fill="#fff"/>
    <path d="M6 6h16v16H6zM38 6h16v16H38zM6 38h16v16H6z" fill="none" stroke="#141820" stroke-width="4"/>
    <path d="M12 12h4v4h-4zM44 12h4v4h-4zM12 44h4v4h-4zM30 8h4v8h-4zM30 22h8v4h-8zM40 30h6v6h-6zM28 34h6v6h-6zM38 42h6v10h-6zM48 40h6v4h-6zM28 46h6v8h-6z" fill="#141820"/></g>
  <rect x="226" y="98" width="72" height="132" rx="14" fill="${dark ? '#0A0F1C' : '#141820'}"/>
  <rect x="232" y="108" width="60" height="112" rx="8" fill="${dark ? '#10302F' : '#DDF3EF'}"/>
  <circle cx="262" cy="150" r="18" fill="#0D9488"/><path d="M253 150l6 6 12-12" fill="none" stroke="#fff" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>
  <rect x="244" y="180" width="36" height="8" rx="4" fill="#0D9488" opacity=".5"/><rect x="250" y="194" width="24" height="6" rx="3" fill="#0D9488" opacity=".3"/>
  <path d="M206 126c10-14 18-20 26-18" fill="none" stroke="${dark ? '#5EE3D0' : '#0D9488'}" stroke-width="3.5" stroke-dasharray="2 8" stroke-linecap="round"/>
</svg>`;

let THEME = 'light';
S.welcome = () => `<div class="ob">${statusbar()}
<div class="art">${linkArt(THEME === 'dark')}</div>
<div class="copy">
  <div class="brandline"><svg viewBox="0 0 256 256" aria-hidden="true">${KHOJ_LOGO}</svg>Khoj</div>
  <h1>${t("Your child's computer, on your phone", 'बच्चे का कंप्यूटर, आपके फ़ोन पर')}</h1>
  <ul class="points">
    <li><span class="ic green">${ic('clock')}</span>${t('See how much time is left today', 'देखें आज कितना समय बचा है')}</li>
    <li><span class="ic red">${ic('lock')}</span>${t('Lock it or give more time, from anywhere', 'कहीं से भी लॉक करें या समय बढ़ाएँ')}</li>
    <li><span class="ic blue">${ic('shield')}</span>${t('You see time only, never the screen', 'आपको सिर्फ़ समय दिखता है, स्क्रीन नहीं')}</li>
  </ul>
</div>
<div class="foot">
  <div class="langs" role="radiogroup" aria-label="${t('Language', 'भाषा')}">
    <button class="chip" role="radio" aria-checked="${L === 'hi'}">हिंदी</button><button class="chip" role="radio" aria-checked="${L === 'en'}">English</button></div>
  <button class="btn primary">${ic('qr', 's20')}${t('Link a computer', 'कंप्यूटर जोड़ें')}</button>
</div></div>`;

const qrSvg = `<svg class="qr" viewBox="0 0 29 29" aria-hidden="true" shape-rendering="crispEdges"><rect width="29" height="29" fill="#fff"/><g fill="#141820">
<path d="M1 1h7v7H1zM21 1h7v7h-7zM1 21h7v7H1z"/></g><g fill="#fff"><path d="M2 2h5v5H2zM22 2h5v5h-5zM2 22h5v5H2z"/></g><g fill="#141820"><path d="M3 3h3v3H3zM23 3h3v3h-3zM3 23h3v3H3z"/>
<path d="M10 1h1v2h-1zM12 2h2v1h-2zM15 1h2v3h-2zM10 5h3v1h-3zM14 6h1v2h-1zM17 5h2v2h-2zM11 8h2v2h-2zM1 10h2v1H1zM4 10h3v2H4zM9 10h1v3H9zM12 11h4v1h-4zM18 9h2v3h-2zM21 10h3v1h-3zM25 10h3v2h-3zM2 13h3v2H2zM6 13h2v1H6zM11 14h3v2h-3zM15 13h2v3h-2zM19 14h4v1h-4zM24 13h1v3h-1zM26 14h2v2h-2zM1 17h2v2H1zM5 16h3v1H5zM9 17h2v2H9zM13 17h1v3h-1zM17 18h3v1h-3zM21 17h2v2h-2zM25 18h3v1h-3zM10 21h3v1h-3zM14 21h2v2h-2zM18 21h1v3h-1zM20 20h3v1h-3zM24 21h4v2h-4zM10 24h1v3h-1zM12 25h3v1h-3zM16 24h2v4h-2zM20 23h1v2h-1zM22 25h3v3h-3zM26 25h2v1h-2zM12 27h2v1h-2z"/></g></svg>`;

S.scan = () => `<div class="scan">${statusbar()}<header class="appbar"><button class="iconbtn" aria-label="${t('Back', 'वापस')}">${ic('back')}</button><div class="title"><h1>${t('Scan the code', 'कोड स्कैन करें')}</h1></div><button class="iconbtn" aria-label="${t('Help', 'मदद')}">${ic('help')}</button></header>
<div class="view"><div class="cam"></div><div class="screen-ghost"></div>
  <div class="hint">${t('Point at the code on the computer screen', 'कंप्यूटर की स्क्रीन पर दिख रहे कोड की तरफ़ फ़ोन करें')}<small>${t('It scans by itself. No button to press.', 'अपने आप स्कैन होगा। कोई बटन नहीं दबाना।')}</small></div>
  <div class="frame"><i></i><i></i><i></i><i></i>${qrSvg}<span class="beam"></span></div>
  <div class="tools"><button>${ic('torch', 's20')}${t('Torch', 'टॉर्च')}</button></div>
</div>
<div class="tray">
  <p style="margin:0 0 6px;font-weight:700">${t("Can't see a code?", 'कोड नहीं दिख रहा?')}</p>
  <div class="row"><span class="ic blue">${ic('monitor', 's20')}</span><div class="txt"><div class="d" style="margin:0">${t('On the computer: Settings, then Link to phone', 'कंप्यूटर पर: सेटिंग्स, फिर फ़ोन से जोड़ें')}</div></div></div>
  <a class="row" href="#"><span class="ic">${ic('keyboard', 's20')}</span><div class="txt"><div class="t" style="font-size:15px">${t('Type the code instead', 'कोड टाइप करें')}</div></div><span class="end">${ic('chev')}</span></a>
</div></div>`;

S.approve = () => `<div class="phone">${statusbar()}${appbarBack(t('Link this computer', 'यह कंप्यूटर जोड़ें'))}
<main class="flush">
  <div class="pc-card">
    <div class="pc">${ic('monitor', 's40')}</div>
    <p class="nm">${pcName()}</p>
    <p class="d">${t('Khoj OS, found just now', 'Khoj OS, अभी मिला')}</p>
    <div class="match"><span class="ic green" style="width:40px;height:40px;border-radius:50%;display:grid;place-items:center;flex:none">${ic('check')}</span>
      <div><div class="k">${t('The computer screen shows the same name. Check it before you link.', 'कंप्यूटर की स्क्रीन पर भी यही नाम दिख रहा है? जोड़ने से पहले देख लें।')}</div></div></div>
  </div>
  <div class="section-h"><h2>${t('Who uses this computer?', 'यह कंप्यूटर कौन चलाता है?')}</h2></div>
  <div class="pick">
    <button class="p" role="checkbox" aria-checked="true"><span class="tickc">${ic('check')}</span><span class="f">${face.riya}</span><span class="n" style="display:block">${kids.riya.name()}</span><span class="c">${kids.riya.cls()}</span></button>
    <button class="p" role="checkbox" aria-checked="true"><span class="tickc">${ic('check')}</span><span class="f">${face.aman}</span><span class="n" style="display:block">${kids.aman.name()}</span><span class="c">${kids.aman.cls()}</span></button>
  </div>
  <div class="stack" style="display:grid;gap:8px;margin-top:8px"><button class="btn primary">${ic('check', 's20')}${t('Yes, link it', 'हाँ, जोड़ें')}</button><button class="btn ghost">${t('This is not my computer', 'यह मेरा कंप्यूटर नहीं है')}</button></div>
</main></div>`;

const emptyArt = (dark) => `<svg class="art" viewBox="0 0 220 170" aria-hidden="true">
  <ellipse cx="110" cy="150" rx="92" ry="12" fill="${dark ? '#1D2433' : '#DDE4F0'}"/>
  <rect x="38" y="30" width="144" height="94" rx="12" fill="none" stroke="${dark ? '#8C95A7' : '#6B7487'}" stroke-width="4" stroke-dasharray="10 8"/>
  <path d="M96 124h28v18H96zM80 142h60" stroke="${dark ? '#8C95A7' : '#6B7487'}" stroke-width="4" fill="none" stroke-linecap="round"/>
  <circle cx="110" cy="77" r="22" fill="${dark ? 'rgba(141,178,255,.15)' : '#E2EAFA'}"/><path d="M110 67v20M100 77h20" stroke="${dark ? '#8DB2FF' : '#1446A0'}" stroke-width="4" stroke-linecap="round"/>
</svg>`;

S.empty = () => `<div class="phone">${statusbar()}${appbarHome()}
<main>
  <div class="empty">${emptyArt(THEME === 'dark')}
    <h2>${t('Link your child’s computer', 'बच्चे का कंप्यूटर जोड़ें')}</h2>
    <p>${t('It takes about a minute. Keep the computer and this phone near you.', 'करीब 1 मिनट लगेगा। कंप्यूटर और यह फ़ोन पास रखें।')}</p></div>
  <ol class="steps list">
    <li><span>${t('Turn on the computer and open <b>Settings</b>', 'कंप्यूटर चालू करें और <b>सेटिंग्स</b> खोलें')}</span></li>
    <li><span>${t('Press <b>Link to phone</b>. A code appears.', '<b>फ़ोन से जोड़ें</b> दबाएँ। एक कोड दिखेगा।')}</span></li>
    <li><span>${t('Press the button below and point the phone at the code', 'नीचे का बटन दबाएँ और फ़ोन को कोड की तरफ़ करें')}</span></li>
  </ol>
  <button class="btn primary">${ic('qr', 's20')}${t('Scan the code', 'कोड स्कैन करें')}</button>
  <button class="btn ghost">${ic('play', 's20')}${t('Watch how (1 minute)', 'देखें कैसे (1 मिनट)')}</button>
</main>${tabbar('home')}</div>`;

S.offline = () => `<div class="phone">${statusbar()}${appbarHome()}
<main>
  <div class="banner">${ic('cloudoff')}<div><div class="t">${t('No internet on this phone', 'फ़ोन पर इंटरनेट नहीं है')}</div>${t('Last update 10:31 am', 'आखिरी जानकारी सुबह 10:31 की')}</div><button>${ic('refresh', 's20')}<span class="sr">${t('Try again', 'फिर कोशिश करें')}</span></button></div>
  <div class="notice"><span class="ic green">${ic('shield')}</span><div><div class="t">${t('The rules still work', 'नियम चालू रहेंगे')}</div><div class="d">${t('The computer follows its rules without the internet. To lock or add time, this phone needs the internet.', 'कंप्यूटर बिना इंटरनेट भी नियम मानता है। लॉक करने या समय बढ़ाने के लिए इस फ़ोन पर इंटरनेट चाहिए।')}</div></div></div>
  <div class="stale">${childHero('riya')}</div>
</main>${tabbar('home')}</div>`;

/* Wide (desktop and tablet) */
S['wide-home'] = () => {
  const A = apps();
  const total = A.reduce((s, a) => s + a.min, 0);
  const nav = [['home', t('Home', 'होम')], ['rules', t('Rules', 'नियम')], ['report', t('Report', 'रिपोर्ट')], ['help', t('Help', 'मदद')]];
  return `<div class="wide"><nav class="rail"><div class="brand"><span class="mk"><svg viewBox="0 0 256 256" aria-hidden="true">${KHOJ_LOGO}</svg></span>${t('Khoj family', 'Khoj परिवार')}</div>
  ${nav.map(([k, l], i) => `<a href="#"${i === 0 ? ' aria-current="page"' : ''}>${ic(k)}${l}</a>`).join('')}
  <span class="sp"></span>${langpill()}<div class="who">${ic('family')}${t('Sharma family', 'शर्मा परिवार')}</div></nav>
<div class="pane"><header><h1>${t('Namaste', 'नमस्ते')}</h1><button class="iconbtn tinted" aria-label="${t('Updates', 'सूचनाएँ')}">${ic('bell')}</button></header>
  <div class="col">${childHero('riya')}
    <div class="notice"><span class="ic amber">${ic('report')}</span><div><div class="t">${t('Weekly report is ready', 'हफ़्ते की रिपोर्ट तैयार है')}</div>
    <div class="d">${t('Riya studied 1 hour more than last week.', 'रिया ने पिछले हफ़्ते से 1 घंटा ज़्यादा पढ़ाई की।')}</div><a class="go" href="#">${t('Open report', 'रिपोर्ट देखें')}</a></div></div></div>
  <div class="col">
    <div class="card"><h3>${t('Today', 'आज')}</h3><div class="big-num" style="margin-top:6px">${mins(total)} <small>${t('used of 3 h', '3 घंटे में से चलाया')}</small></div>
      <div class="meter" style="margin-top:12px">${A.map((a) => `<i style="width:${(a.min / 180) * 100}%;background:${appColor[a.id]}"></i>`).join('')}</div></div>
    <div class="list">${A.map((a) => `<div class="row" style="min-height:56px;padding:8px 16px">${appTile(a)}<div class="txt"><div class="t">${a.name}</div></div><span class="end val">${mins(a.min)}</span></div>`).join('')}</div>
    ${kidRow('aman', 'rest', t('Computer time is over for today. <b>Opens tomorrow at 6 am.</b>', 'आज का समय पूरा हो गया। <b>कल सुबह 6 बजे से।</b>'))}
  </div></div></div>`;
};

/* ---------------- Write ---------------- */
const out = here;
for (const f of fs.readdirSync(out)) if (f.endsWith('.html')) fs.unlinkSync(path.join(out, f));
const titles = { home: 'Home', child: 'Child', rules: 'Rules', apps: 'Apps', 'app-limit': 'App limit', 'confirm-lock': 'Lock now', 'confirm-time': 'Add time', 'confirm-net': 'Pause internet', done: 'Locked', waiting: 'Computer is off', locked: 'Home, locked', report: 'Weekly report', help: 'Help', welcome: 'Welcome', scan: 'Scan', approve: 'Link this computer', empty: 'No computer yet', offline: 'No internet', 'wide-home': 'Home (wide)' };
let n = 0;
for (const [key, fn] of Object.entries(S)) {
  for (const lang of ['hi', 'en']) {
    for (const theme of ['light', 'dark']) {
      L = lang; THEME = theme;
      const file = `${key}-${lang}-${theme}.html`;
      fs.writeFileSync(path.join(out, file), page(file, { title: `Aangan: ${titles[key]}`, body: fn(), theme, lang }));
      n++;
    }
  }
}
console.log(`wrote ${n} files`);
