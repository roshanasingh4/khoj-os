// Small DOM helpers shared by the missions and My Documents.
import { t, toast } from '/shared/khoj-os.js';

/** h('div', { class: 'x', onclick: fn }, child, 'text') builds an element. Text is never parsed as HTML. */
export function h(tag, attrs = {}, ...kids) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (v == null || v === false) continue;
    if (k.startsWith('on') && typeof v === 'function') el.addEventListener(k.slice(2), v);
    else if (k === 'class') el.className = v;
    else if (k === 'text') el.textContent = v;
    else if (k === 'i18n') { el.dataset.i18n = v; el.textContent = t(v); }
    else if (k === 'style' && typeof v === 'object') {
      for (const [sk, sv] of Object.entries(v)) { if (sk.startsWith('--')) el.style.setProperty(sk, sv); else el.style[sk] = sv; }
    }
    else if (v === true) el.setAttribute(k, '');
    else el.setAttribute(k, v);
  }
  for (const kid of kids.flat()) {
    if (kid == null || kid === false) continue;
    el.append(kid instanceof Node ? kid : document.createTextNode(String(kid)));
  }
  return el;
}

/** A translated text node that follows language changes. */
export const tx = (key, tag = 'span', attrs = {}) => h(tag, { ...attrs, i18n: key });

const SVG = 'http://www.w3.org/2000/svg';
/** An icon from the OS set (/shared/icons.svg) or this app's set (img/life-icons.svg). */
export function ic(name, cls = '') {
  const own = ['app', 'form', 'mail', 'photo', 'pdf', 'key', 'shield', 'search', 'folder', 'plus', 'rotate', 'trash',
    'pencil', 'clip', 'flag', 'reply', 'send', 'phone', 'qr', 'badge', 'download'];
  const svg = document.createElementNS(SVG, 'svg');
  svg.setAttribute('class', `k-icon ${cls}`.trim());
  svg.setAttribute('aria-hidden', 'true');
  svg.setAttribute('focusable', 'false');
  const use = document.createElementNS(SVG, 'use');
  use.setAttribute('href', own.includes(name) ? `img/life-icons.svg#${name}` : `/shared/icons.svg#${name}`);
  svg.append(use);
  return svg;
}

/**
 * The practice frame: every mock website sits inside it, with a learner stripe and the label
 * "Practice — not a real website". `brand` is the fictional site's name, already translated by key.
 */
export function practiceFrame(brandKey, kids, { tone = 'plum', address } = {}) {
  return h('section', { class: `ls-practice ls-tone-${tone}`, 'aria-label': t('practice.label') },
    h('div', { class: 'ls-practice-tab' }, h('span', { class: 'ls-l', 'aria-hidden': 'true' }, 'L'), tx('practice.label')),
    h('div', { class: 'ls-site' },
      h('div', { class: 'ls-site-top' },
        h('span', { class: 'ls-site-brand' }, tx(brandKey)),
        address ? h('span', { class: 'ls-site-addr' }, address) : null),
      h('div', { class: 'ls-site-body' }, kids)));
}

/** Format a byte count the way upload pages do (KB = 1000 bytes, so "under 50 KB" is true for every reading). */
export function kb(bytes) {
  if (bytes >= 1e6) return `${(bytes / 1e6).toFixed(2).replace(/\.?0+$/, '')} MB`;
  return `${(bytes / 1000).toFixed(1).replace(/\.0$/, '')} KB`;
}

export function digitsOnly(s) { return String(s).replace(/\D+/g, ''); }

/** True for text shaped like an Aadhaar, PAN, bank account or other ID number. Same rule as the server. */
export function looksLikeID(s) {
  return /\d(?:[ ._-]?\d){8,}/.test(s) || /(^|[^a-z])[a-z]{5}[0-9]{4}[a-z]($|[^a-z])/i.test(s);
}

/** A toast that replaces the previous one, so notes never pile up over the work. */
let lastNote = null;
export function note(opts) {
  lastNote?.();
  lastNote = toast({ timeout: 3500, ...opts });
  return lastNote;
}

/** A note with one button in it, such as "Undo". The shared toast only links to pages, so the button is added here. */
export function noteWithAction({ actionLabel, onAction, actionTest, ...opts }) {
  const close = note(opts);
  const el = document.querySelector('.k-toasts > .k-toast:last-child');
  el?.querySelector(':scope > div')?.append(h('button', { class: 'k-btn k-toast-action', type: 'button', 'data-test': actionTest,
    onclick: () => { close(); onAction(); } }, actionLabel));
  return close;
}

/** Close the note on screen, if any: when the page changes, a note about the old page is only in the way. */
export function closeNote() {
  lastNote?.();
  lastNote = null;
}

export function blobURL(blob) {
  const u = URL.createObjectURL(blob);
  setTimeout(() => URL.revokeObjectURL(u), 10 * 60 * 1000);
  return u;
}
