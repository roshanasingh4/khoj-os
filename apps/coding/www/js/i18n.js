// Interface text, from the catalogs in ../i18n/<locale>.json (docs/i18n.md) through the shared loader
// (web/www/shared/i18n/i18n.js, copied to vendor/khoj-i18n/ by ci-prebuild.sh, so the app also works on its own port).
// The language comes from ?lang=<code> (the shell passes the student's language), then from the last choice on this
// device, then English. Missing strings fall back along the language's chain (for example ta -> en, mr -> hi -> en).
import { load, normalize } from "../vendor/khoj-i18n/i18n.js";

const SAVED = "khoj.coding.lang";

export function currentLang() {
  const q = normalize(new URLSearchParams(location.search).get("lang"));
  if (q) {
    try { localStorage.setItem(SAVED, q); } catch {}
    return q;
  }
  try {
    const saved = normalize(localStorage.getItem(SAVED));
    if (saved) return saved;
  } catch {}
  return "en";
}

export const lang = currentLang();
let fallback;
try { fallback = localStorage.getItem("khoj.fallback") || undefined; } catch {}
const cat = await load(new URL("../i18n/", import.meta.url).href, lang, { fallback });

/** The languages to try, best first (the catalog's fallback chain). */
export const langChain = cat.chain;
export const t = (key, vars) => cat.t(key, vars);
/** Pick the current language's text from { en, hi, ... } along the fallback chain. */
export const pick = (value) => {
  if (!value || typeof value !== "object") return value;
  for (const l of langChain) if (value[l] != null) return value[l];
  return value.en;
};

// Fills [data-t] elements, sets <html lang>, and wires the language switch (English, or Hindi from English).
export function applyStrings(root = document) {
  document.documentElement.lang = lang;
  for (const el of root.querySelectorAll("[data-t]")) el.textContent = t(el.dataset.t);
  const sw = document.getElementById("lang-switch");
  if (sw) {
    const other = lang === "en" ? "hi" : "en";
    sw.textContent = t("otherLang");
    sw.lang = other;
    sw.addEventListener("click", () => {
      const u = new URL(location.href);
      u.searchParams.set("lang", other);
      location.replace(u);
    });
  }
}
