// Small shared UI helpers: error messages (with rate-limit countdowns), the
// rules summary, PIN show/hide and the language switch.

import { t, mmss, clock, daysLabel, minutesLabel } from "./i18n.js";
import { api, getState } from "./api.js";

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

// A PIN that is easy to guess: all one digit, a year, or a run like 1234 or 9876.
export function weakPin(p) {
  if (/^(\d)\1+$/.test(p)) return true;
  if (/^(19|20)\d\d$/.test(p)) return true; // looks like a year
  const up = "01234567890", down = "09876543210";
  return up.includes(p) || down.includes(p);
}

// Recovery codes: 12 characters of policyd's NormalizeCode alphabet, shown in three groups of four.
export const normaliseRecovery = (raw) => (raw || "").toUpperCase().replace(/[\s-]/g, "");
export const groupCode = (code) => normaliseRecovery(code).replace(/(.{4})(?=.)/g, "$1 ");

// "Forgot the PIN?" under a PIN field (docs/contracts.md "Forgotten PIN"). The child's answer comes first: ask a
// parent or teacher. Then only the path this computer has: a linked family computer asks the dashboard for a new PIN;
// a school computer takes the school's admin recovery code; an unlinked family computer takes the paper recovery code.
// No path can be finished by a child alone. Until policyd has the endpoints (a 404, or any error that is not about
// the code) the panel shows the guidance only. getState returns the last /v1/state (or null). Returns the link button.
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

const SCHOOL_OWNERSHIP = new Set(["school_lab", "school_issued"]);
function forgotPath(s) {
  if (SCHOOL_OWNERSHIP.has(s.ownership) || (!s.ownership && s.mode === "school")) return "school";
  return s.linked ? "linked" : "home";
}

let forgotDialog = null;
const html = (strings, ...v) => strings.reduce((a, s, i) => a + s + (i < v.length ? v[i] : ""), "");

function openForgot(st, opener) {
  if (!forgotDialog) {
    forgotDialog = document.createElement("dialog");
    forgotDialog.className = "forgot";
    forgotDialog.setAttribute("aria-labelledby", "forgot-title");
    forgotDialog.dataset.testid = "forgot-dialog";
    document.body.append(forgotDialog);
    forgotDialog.addEventListener("close", () => {
      clearInterval(forgotDialog.timer);
      if (forgotDialog.opener) forgotDialog.opener.focus();
    });
  }
  const s = st || {};
  const path = forgotPath(s);
  const host = s.linked && s.dashboard_url ? (() => { try { return new URL(s.dashboard_url).host; } catch (_) { return s.dashboard_url; } })() : "";
  forgotDialog.opener = opener;
  clearInterval(forgotDialog.timer);
  forgotDialog.innerHTML = html`
    <div class="forgot-body">
      <h2 id="forgot-title"></h2>
      <section class="forgot-who forgot-child"><h3></h3><p></p></section>
      <section class="forgot-who forgot-adult">
        <h3></h3>
        <p class="forgot-guide"></p>
        <div class="forgot-act"></div>
        <p class="msg msg-ok forgot-status" role="status" data-testid="forgot-status"></p>
        <p class="msg msg-error forgot-err" role="alert" data-testid="forgot-error"></p>
      </section>
      <form method="dialog" class="row forgot-actions"><button type="submit" class="btn" data-testid="forgot-close"></button></form>
    </div>`;
  const D = forgotDialog;
  const q = (sel) => D.querySelector(sel);
  q("h2").textContent = t("forgot.title");
  q(".forgot-child h3").textContent = t("forgot.child.title");
  q(".forgot-child p").textContent = t("forgot.child");
  q(".forgot-adult h3").textContent = t(path === "school" ? "forgot.school.title" : "forgot.home.title");
  q(".forgot-actions button").textContent = t("forgot.close");
  const guide = q(".forgot-guide"), act = q(".forgot-act"), status = q(".forgot-status"), err = q(".forgot-err");
  // Guidance only: what the computer cannot do yet, and who can help.
  const guidanceOnly = () => {
    act.innerHTML = "";
    clearError(err);
    status.textContent = "";
    const who = path === "school" ? t("forgot.school") : path === "linked" ? t("forgot.home.linked", { host }) : t("forgot.home.local");
    guide.textContent = t("forgot.unavailable") + " " + who;
    guide.dataset.testid = "forgot-guidance";
  };
  if (path === "linked") askDashboard({ s, host, guide, act, status, err, guidanceOnly, D });
  else recoverForm({ path, guide, act, status, err, guidanceOnly });
  D.showModal();
  (q("[data-forgot-first]") || q(".forgot-actions button")).focus();
}

// 1. Linked family computer: ask the dashboard; the parent sets the new PIN there.
function askDashboard({ s, host, guide, act, status, err, guidanceOnly, D }) {
  guide.textContent = t("forgot.home.linked", { host });
  act.innerHTML = `<button type="button" class="btn btn-primary" data-forgot-first data-testid="forgot-ask"></button>`;
  const btn = act.querySelector("button");
  btn.textContent = t("forgot.ask.button");
  const showReset = (pr) => {
    if (!pr) return;
    if (pr.state === "waiting") { status.textContent = t("forgot.ask.sent"); btn.hidden = true; }
    else if (pr.state === "done") { status.textContent = t("forgot.ask.done"); btn.hidden = true; }
    else if (pr.state === "expired") status.textContent = t("forgot.ask.expired");
  };
  showReset(s.pin_reset);
  // While waiting, watch /v1/state for the parent's new PIN.
  const watch = () => {
    clearInterval(D.timer);
    D.timer = setInterval(async () => {
      const r = await getState();
      if (r.ok && r.data && r.data.pin_reset) {
        showReset(r.data.pin_reset);
        if (r.data.pin_reset.state !== "waiting") clearInterval(D.timer);
      }
    }, 3000);
  };
  if (s.pin_reset && s.pin_reset.state === "waiting") watch();
  btn.addEventListener("click", async () => {
    clearError(err);
    btn.disabled = true;
    btn.textContent = t("forgot.ask.sending");
    const r = await api("POST", "/v1/pin/reset-request");
    btn.disabled = false;
    btn.textContent = t("forgot.ask.button");
    if (r.ok) { showReset({ state: "waiting" }); watch(); return; }
    if (r.status === 429) {
      const until = Date.now() + Math.max(1, r.retryAfter || 600) * 1000;
      btn.disabled = true;
      const tick = () => {
        const left = (until - Date.now()) / 1000;
        if (left <= 0) { clearInterval(D.timer); err.textContent = ""; btn.disabled = false; return; }
        err.textContent = t("forgot.ask.wait", { time: mmss(left) });
      };
      tick();
      clearInterval(D.timer);
      D.timer = setInterval(tick, 1000);
      return;
    }
    if (r.status === 404 || r.kind !== "network") { guidanceOnly(); return; }
    showError(err, r);
  });
}

// 2 and 3. A recovery code and the new PIN twice: the school's admin code, or the family's paper code.
function recoverForm({ path, guide, act, status, err, guidanceOnly }) {
  const school = path === "school";
  guide.textContent = t(school ? "forgot.school.code" : "forgot.home.code");
  act.innerHTML = html`
    <button type="button" class="btn btn-primary" data-forgot-first data-testid="forgot-open"></button>
    <form class="forgot-form" novalidate hidden>
      <div class="field"><label for="fg-code"></label>
        <input id="fg-code" class="input input-code" type="text" autocomplete="off" autocapitalize="characters" spellcheck="false" maxlength="16" data-testid="forgot-code"></div>
      <div class="pin-pair">
        <div class="field"><label for="fg-pin1"></label>
          <input id="fg-pin1" class="input input-pin" type="password" inputmode="numeric" autocomplete="off" maxlength="6" data-testid="forgot-pin1"></div>
        <div class="field"><label for="fg-pin2"></label>
          <input id="fg-pin2" class="input input-pin" type="password" inputmode="numeric" autocomplete="off" maxlength="6" data-testid="forgot-pin2"></div>
      </div>
      <button type="submit" class="btn btn-primary" data-testid="forgot-submit"></button>
    </form>
    ${school ? "" : '<p class="muted forgot-lost"></p>'}`;
  const open = act.querySelector("[data-forgot-first]"), form = act.querySelector("form");
  const code = form.querySelector("#fg-code"), p1 = form.querySelector("#fg-pin1"), p2 = form.querySelector("#fg-pin2");
  const go = form.querySelector('button[type="submit"]');
  open.textContent = t(school ? "forgot.school.open" : "forgot.home.open");
  form.querySelector('label[for="fg-code"]').textContent = t(school ? "forgot.form.admin" : "forgot.form.code");
  form.querySelector('label[for="fg-pin1"]').textContent = t("forgot.form.pin1");
  form.querySelector('label[for="fg-pin2"]').textContent = t("forgot.form.pin2");
  go.textContent = t("forgot.form.submit");
  const lost = act.querySelector(".forgot-lost");
  if (lost) lost.textContent = t("forgot.home.lost");
  digitsOnly(p1); digitsOnly(p2);
  open.addEventListener("click", () => { open.hidden = true; form.hidden = false; code.focus(); });
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    if (isLocked(err)) return;
    clearError(err);
    const c = normaliseRecovery(code.value), a = p1.value, b = p2.value;
    let msg = "", bad = null;
    if (!c) { msg = t("forgot.code.empty"); bad = code; }
    else if (!/^\d{4,6}$/.test(a)) { msg = t("pin.err.format"); bad = p1; }
    else if (weakPin(a)) { msg = t("pin.err.weak"); bad = p1; }
    else if (a !== b) { msg = t("pin.err.mismatch"); bad = p2; p2.value = ""; }
    if (msg) { err.textContent = msg; bad.focus(); return; }
    go.disabled = true;
    go.textContent = t("forgot.form.saving");
    const r = await api("POST", "/v1/pin/recover", school ? { admin_code: c, new_pin: a } : { recovery_code: c, new_pin: a });
    go.disabled = false;
    go.textContent = t("forgot.form.submit");
    if (r.ok) {
      form.hidden = true;
      if (lost) lost.hidden = true;
      status.textContent = t("forgot.form.done");
      return;
    }
    if (r.status === 404) { guidanceOnly(); return; }
    if (r.kind === "pin_wrong") {
      code.value = "";
      err.dataset.kind = "pin_wrong";
      const n = r.attemptsLeft;
      err.textContent = Number.isInteger(n) && n > 0 ? t("forgot.code.wrongLeft", { n }) : t("forgot.code.wrong");
      code.focus();
      return;
    }
    const kind = showError(err, r, { onRetryReady: () => { go.disabled = false; code.disabled = false; code.focus(); } });
    if (kind === "rate_limited") { go.disabled = true; code.disabled = true; }
  });
}
