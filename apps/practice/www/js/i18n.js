// The practice app's strings (its JSON catalogs) and number display.
import { addCatalog, getLang } from '/shared/khoj-os.js';
import { toDeva } from './engine/num.js';

// Strings are the catalogs in ../i18n/<locale>.json (docs/i18n.md), along the language's fallback chain, so every
// translated language shows. Top-level await: modules that import this one get the strings already loaded.
await addCatalog(new URL('../i18n/', import.meta.url).pathname);

/** Pick the current language's text from { en, hi }. */
export const L = o => (o == null ? '' : typeof o === 'string' ? o : (o[getLang()] ?? o.en));

let deva = false;
export function setDevaDigits(on) { deva = !!on; }
export const devaOn = () => deva && getLang() === 'hi';
/** Digits for display: Devanagari in Hindi when the guardian chose it, otherwise 0–9. */
export const D = s => (devaOn() ? toDeva(String(s)) : String(s));
