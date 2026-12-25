// The app's language: the OS one (any of the eight), strings from i18n/<locale>.json through the shared runtime
// (docs/i18n.md). ?lang= sets it too, for the tests and for links from other apps.
import * as K from '/shared/khoj-os.js';

/** Load the app's catalog. Every screen awaits this before drawing. */
export async function initLang() {
  const q = new URLSearchParams(location.search).get('lang');
  if (q && q !== K.getLang()) await K.setLang(q);
  await K.addCatalog(new URL('../i18n/', import.meta.url).pathname);
}

export const { t, getLang, onLang, setLang, LANGUAGES } = K;
/** BCP 47 tag for dates (Latin digits, as on every OS screen). */
export const bcp47 = () => (K.LANGUAGES.find(x => x.code === getLang())?.bcp47 || 'en-IN') + '-u-nu-latn';

/** A lesson title: { key, vars } from the catalog, or { text } (letters, the same in every language). */
export const titleOf = (title) => (title?.key ? t(title.key, title.vars) : title?.text ?? '');
