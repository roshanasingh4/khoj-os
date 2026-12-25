import * as K from "/shared/khoj-os.js";
import { load, normalize, LANGUAGES, clockText, durationText, countdownText, dateText } from "/shared/i18n/i18n.js";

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

// Times and durations come from the shared formatter (/shared/i18n/i18n.js), worded by this catalog's keys.
export function mmss(totalSeconds) { return countdownText(totalSeconds); }

// "06:00" -> "6:00 AM" / "सुबह 6:00" (time.morning, time.afternoon, time.evening, time.night, time.lateNight)
export function clock(hhmm) { return clockText(t, hhmm); }

/** "25 December" / "25 दिसंबर" (full month names), with year on request. */
export function dateLabel(date, opts) { return dateText(K.getLang(), date, opts); }

export const DAY_KEYS = ["mon", "tue", "wed", "thu", "fri", "sat", "sun"];

export function daysLabel(days) {
  const set = new Set(days);
  if (DAY_KEYS.every((d) => set.has(d))) return t("days.everyday");
  if (set.size === 5 && ["mon", "tue", "wed", "thu", "fri"].every((d) => set.has(d))) return t("days.weekdays");
  if (set.size === 2 && set.has("sat") && set.has("sun")) return t("days.weekend");
  return DAY_KEYS.filter((d) => set.has(d)).map((d) => t("day." + d)).join(", ");
}

// "1 hour", "2 hours", "1 hour 20 minutes" / "1 घंटा", "2 घंटे" (rule.h, rule.m, rule.hm; zero minutes dropped).
export function durationLabel(n) { return durationText(t, n, "rule."); }

export function minutesLabel(n) {
  if (n === null || n === undefined) return t("rule.noLimit");
  return durationLabel(n);
}
