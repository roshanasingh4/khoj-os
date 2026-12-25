// Small shared UI helpers: error messages (with rate-limit countdowns), the
// rules summary, PIN show/hide and the language switch.

import { t, mmss, clock, daysLabel, minutesLabel } from "./i18n.js";

const timers = new WeakMap();

export function clearError(box) {
  clearInterval(timers.get(box));
  box.textContent = "";
  delete box.dataset.kind;
}

// r: an api() result or { kind }. Returns the kind shown.
export function showError(box, r, { onRetryReady } = {}) {
  clearError(box);
  const kind = r.kind || "generic";
  box.dataset.kind = kind;
  if (kind === "rate_limited") {
    const until = Date.now() + Math.max(1, r.retryAfter || 30) * 1000;
    const tick = () => {
      const left = (until - Date.now()) / 1000;
      if (left <= 0) {
        clearInterval(timers.get(box));
        box.textContent = t("err.rate_limited_done");
        box.dataset.kind = "rate_limited_done";
        if (onRetryReady) onRetryReady();
        return;
      }
      box.textContent = t("err.rate_limited", { time: mmss(left) });
    };
    tick();
    timers.set(box, setInterval(tick, 1000));
    return kind;
  }
  if (kind === "pin_wrong" && Number.isInteger(r.attemptsLeft) && r.attemptsLeft > 0) {
    box.textContent = r.attemptsLeft === 1 ? t("err.pin_wrong_last") : t("err.pin_wrong_left", { n: r.attemptsLeft });
    return kind;
  }
  if (kind === "generic") box.textContent = t("err.generic", { code: r.error || "unknown" });
  else box.textContent = t("err." + kind);
  return kind;
}

export function isLocked(box) { return box.dataset.kind === "rate_limited"; }

const KNOWN_APPS = ["khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding"];
export function appName(id) {
  return KNOWN_APPS.includes(id) ? t("app." + id) : id;
}

// Fill a <dl class="rules"> with the policy in plain words.
export function renderRules(dl, policy) {
  dl.innerHTML = "";
  const p = policy || {};
  const add = (key, value) => {
    const dt = document.createElement("dt");
    dt.textContent = t(key);
    const dd = document.createElement("dd");
    if (Array.isArray(value)) value.forEach((v, i) => { if (i) dd.append(document.createElement("br")); dd.append(v); });
    else dd.textContent = value;
    dl.append(dt, dd);
  };
  const hours = (p.run_hours || []).map((r) => t("rule.range", { days: daysLabel(r.days || []), from: clock(r.start), to: clock(r.end) }));
  add("rule.hours", hours.length ? hours : t("rule.noHours"));
  add("rule.limit", minutesLabel(p.daily_limit_minutes));
  add("rule.installs", t(p.install_allowed ? "rule.installs.yes" : "rule.installs.no"));
  add("rule.apps", (p.allowed_apps || []).map(appName).join(", ") || "-");
  const n = (p.blocked_sites || []).length;
  const sites = [t(p.safe_search ? "rule.safe" : "rule.safeOff")];
  if (n) sites.push(n === 1 ? t("rule.blocked1") : t("rule.blockedN", { n }));
  add("rule.sites", sites.join(", "));
  if (p.exam_mode) add("rule.exam", t("rule.on"));
}

export function wirePinToggle(button, inputs) {
  const sync = () => {
    const shown = button.getAttribute("aria-pressed") === "true";
    inputs.forEach((i) => { i.type = shown ? "text" : "password"; });
    button.textContent = t(shown ? "common.hidePin" : "common.showPin");
  };
  button.addEventListener("click", () => {
    button.setAttribute("aria-pressed", String(button.getAttribute("aria-pressed") !== "true"));
    sync();
  });
  sync();
  return sync;
}

// Keep only digits in a PIN field.
export function digitsOnly(input, max = 6) {
  input.addEventListener("input", () => {
    const v = input.value.replace(/\D/g, "").slice(0, max);
    if (v !== input.value) input.value = v;
  });
}
