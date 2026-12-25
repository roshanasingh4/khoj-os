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
  if (n) sites.push(t("rule.blockedN", { n }));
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

// "Forgot the PIN?" under a PIN field: who can help, in plain words. The child is told to ask a grown-up; a parent
// is pointed to the dashboard (if linked) or to whoever gave the computer; a school to its admin recovery code.
// getState returns the last /v1/state (or null). Returns the link button.
export function mountForgot(field, getState) {
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "btn btn-quiet forgot-link";
  btn.dataset.i18n = "forgot.link";
  btn.dataset.testid = "forgot";
  btn.textContent = t("forgot.link");
  field.after(btn);
  btn.addEventListener("click", () => openForgot(getState && getState(), btn));
  return btn;
}

let forgotDialog = null;
function openForgot(st, opener) {
  if (!forgotDialog) {
    forgotDialog = document.createElement("dialog");
    forgotDialog.className = "forgot";
    forgotDialog.setAttribute("aria-labelledby", "forgot-title");
    forgotDialog.dataset.testid = "forgot-dialog";
    document.body.append(forgotDialog);
    forgotDialog.addEventListener("close", () => forgotDialog.opener && forgotDialog.opener.focus());
  }
  const s = st || {};
  const school = s.mode === "school";
  const host = s.linked && s.dashboard_url ? new URL(s.dashboard_url).host : null;
  const grown = school
    ? [t("forgot.school.title"), t("forgot.school")]
    : [t("forgot.home.title"), host ? t("forgot.home.linked", { host }) : t("forgot.home.local")];
  forgotDialog.opener = opener;
  forgotDialog.innerHTML = `
    <form method="dialog">
      <h2 id="forgot-title"></h2>
      <section class="forgot-who forgot-child"><h3></h3><p></p></section>
      <section class="forgot-who"><h3></h3><p></p></section>
      <div class="row forgot-actions"><button type="submit" class="btn btn-primary" autofocus></button></div>
    </form>`;
  const [h2] = forgotDialog.querySelectorAll("h2");
  h2.textContent = t("forgot.title");
  const [child, adult] = forgotDialog.querySelectorAll(".forgot-who");
  child.querySelector("h3").textContent = t("forgot.child.title");
  child.querySelector("p").textContent = t("forgot.child");
  adult.querySelector("h3").textContent = grown[0];
  adult.querySelector("p").textContent = grown[1];
  forgotDialog.querySelector("button").textContent = t("forgot.close");
  forgotDialog.showModal();
}
