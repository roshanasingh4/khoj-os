import * as K from "/shared/khoj-os.js";
import { load, normalize, LANGUAGES } from "/shared/i18n/i18n.js";

// Strings: /setup/i18n/<code>.json (docs/i18n.md), one catalog for setup, guardian and time-over.
const BASE = "/setup/i18n/";
// English and Hindi, complete (CI checks); exported for the tests.
const both = await load(BASE, "hi");
export const STRINGS = { en: both.dicts.en, hi: both.dicts.hi };

// Language state lives in the shared design system (/shared/khoj-os.js), so
// the system bar's language button and these screens always agree.
await K.addCatalog(BASE);

export function getLang() { return K.getLang(); }

export function initialLang(stateLang) {
  let saved = null;
  try { saved = localStorage.getItem("khoj.lang"); } catch (_) { /* storage off */ }
  return normalize(saved) || normalize(stateLang) || "en";
}

/** Any of the eight languages. Resolves once its strings are loaded and shown. */
export async function setLang(lang) {
  const l = normalize(lang) || "en";
  if (l !== K.getLang() || document.documentElement.lang !== l) await K.setLang(l);
  document.documentElement.lang = l;
  applyI18n();
}

export { LANGUAGES };
/** BCP 47 tag for dates, with Latin digits (as on every screen). */
export function dateLocale() { return (LANGUAGES.find((l) => l.code === K.getLang()) || LANGUAGES[0]).bcp47 + "-u-nu-latn"; }

/** Open the list of languages under the language switch. */
export function openLanguagePicker(btn) { K.openLanguagePicker(btn); }

// Called when the language changes anywhere (system bar, another screen).
export function onLangChange(fn) { return K.onLang(fn); }

// ICU MessageFormat (docs/i18n.md) along the language's fallback chain (e.g. mr -> hi -> en).
export function t(key, vars) { return K.t(key, vars || {}); }

// data-i18n="key" sets textContent; data-i18n-attr="attr:key,attr2:key2" sets attributes.
export function applyI18n(root = document) {
  // The language switch shows the current language in its own script and opens the list of all eight.
  root.querySelectorAll(".lang-switch").forEach((btn) => {
    const cur = LANGUAGES.find((l) => l.code === K.getLang()) || LANGUAGES[0];
    btn.textContent = cur.name;
    btn.lang = cur.code;
    btn.setAttribute("aria-label", `${K.t("bar.lang.pick")}: ${cur.name}`);
    btn.setAttribute("aria-haspopup", "dialog");
  });
  root.querySelectorAll("[data-i18n]").forEach((el) => { el.textContent = t(el.dataset.i18n); });
  root.querySelectorAll("[data-i18n-attr]").forEach((el) => {
    el.dataset.i18nAttr.split(/[;,]/).forEach((pair) => {
      const [attr, key] = pair.split(":");
      if (attr && key) el.setAttribute(attr.trim(), t(key.trim()));
    });
  });
}

export function mmss(totalSeconds) {
  const s = Math.max(0, Math.ceil(totalSeconds));
  const m = Math.floor(s / 60);
  return t("common.minSec", { m, ss: String(s % 60).padStart(2, "0") });
}

// "06:00" -> "6:00 AM" / "सुबह 6:00" (time.morning, time.afternoon, time.evening, time.night, time.lateNight)
export function clock(hhmm) {
  const [h, m] = hhmm.split(":").map(Number);
  const h12 = ((h + 11) % 12) + 1;
  const tt = `${h12}:${String(m).padStart(2, "0")}`;
  // One key per part of the day, so each language words it its own way ("सुबह 6:00", "6:00 AM").
  const part = h < 4 ? "lateNight" : h < 12 ? "morning" : h < 16 ? "afternoon" : h < 20 ? "evening" : "night";
  return t("time." + part, { t: tt });
}

export const DAY_KEYS = ["mon", "tue", "wed", "thu", "fri", "sat", "sun"];

export function daysLabel(days) {
  const set = new Set(days);
  if (DAY_KEYS.every((d) => set.has(d))) return t("days.everyday");
  if (set.size === 5 && ["mon", "tue", "wed", "thu", "fri"].every((d) => set.has(d))) return t("days.weekdays");
  if (set.size === 2 && set.has("sat") && set.has("sun")) return t("days.weekend");
  return DAY_KEYS.filter((d) => set.has(d)).map((d) => t("day." + d)).join(", ");
}

export function minutesLabel(n) {
  if (n === null || n === undefined) return t("rule.noLimit");
  const h = Math.floor(n / 60), m = n % 60;
  if (h === 0) return t("rule.m", { m });
  if (m === 0) return t("rule.h", { h });
  return t("rule.hm", { h, m });
}
