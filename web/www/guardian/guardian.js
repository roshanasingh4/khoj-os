// Parent and teacher settings: PIN first, then the rules, exam mode, the child's data and (optional) the dashboard link.
import { api, getState, hostOf } from "/setup/common/api.js";
import { t, setLang, getLang, initialLang, applyI18n, onLangChange, DAY_KEYS, openLanguagePicker, dateLabel, durationLabel } from "/setup/common/i18n.js";
import { installOsShell, transition } from "/setup/common/os-shell.js";
import { showError, clearError, isLocked, renderRules, wirePinToggle, digitsOnly, appName, mountForgot, groupCode } from "/setup/common/ui.js";
import { mountLink } from "/setup/common/link.js";

installOsShell();

const $ = (s, r = document) => r.querySelector(s);
const IDLE_MS = 5 * 60 * 1000;
const KNOWN_APPS = ["khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding"];
const LIMITS = [null, 30, 60, 90, 120, 180, 240, 360];
const DEFAULT_RULE = { days: ["mon", "tue", "wed", "thu", "fri"], start: "06:00", end: "21:00" };

let pin = "";
let st = null; // last /v1/state
let idleTimer = null;
let warnTimer = null;
let dirty = false; // the rules form has changes that are not saved
let linkWidget = null;
let pinSync = null;

// ---------- language ----------
function relabel() {
  applyI18n();
  if (pinSync) pinSync();
  if (linkWidget) linkWidget.relabel();
  if (pin && st) renderPanel(false);
}
$("#lang-switch").addEventListener("click", (e) => openLanguagePicker(e.currentTarget));
onLangChange(() => relabel());

// ---------- lock ----------
const pinInput = $("#pin");
digitsOnly(pinInput);
pinSync = wirePinToggle($("#pin-show"), [pinInput]);
mountForgot(pinInput.closest(".field"), () => st);

$("#lock-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const errBox = $("#lock-err");
  if (isLocked(errBox)) return;
  const v = pinInput.value;
  if (!/^\d{4,6}$/.test(v)) { showError(errBox, { kind: "pin_wrong" }); pinInput.focus(); return; }
  const btn = $("#unlock");
  btn.disabled = true;
  btn.textContent = t("g.lock.checking");
  const r = await api("POST", "/v1/pin/check", { guardian_pin: v });
  btn.disabled = false;
  btn.textContent = t("g.lock.submit");
  if (!r.ok) {
    const kind = showError(errBox, r, { onRetryReady: () => { btn.disabled = false; pinInput.disabled = false; pinInput.focus(); } });
    pinInput.value = "";
    if (kind === "rate_limited") { btn.disabled = true; pinInput.disabled = true; }
    else pinInput.focus();
    return;
  }
  clearError(errBox);
  pin = v;
  pinInput.value = "";
  await unlock();
});

async function unlock() {
  await refresh();
  await transition(() => {
    $("#lock-form").hidden = true;
    $("#panel").hidden = false;
    $("#lock").hidden = false;
    $("#lock-note").textContent = "";
  });
  $("#panel-title").focus();
  armIdle();
}

function lock(auto) {
  pin = "";
  clearTimeout(idleTimer);
  clearTimeout(warnTimer);
  if (idleDialog.open) idleDialog.close("locked");
  setDirty(false);
  if (linkWidget) { linkWidget.destroy(); linkWidget = null; }
  transition(() => {
    $("#panel").hidden = true;
    $("#lock").hidden = true;
    $("#lock-form").hidden = false;
    $("#link-widget").hidden = true;
    $("#link-widget").innerHTML = "";
    $("#lock-note").textContent = auto ? t("g.lock.auto") : "";
  }).then(() => $("#lock-form h1").focus());
}
$("#lock").addEventListener("click", () => lock(false));
$("#home").addEventListener("click", () => location.assign("/"));

// The page locks after 5 minutes without use. A minute before, if the rules have unsaved changes, it asks.
const WARN_BEFORE_MS = 60 * 1000;
const idleDialog = $("#idle-dialog");
function armIdle() {
  clearTimeout(idleTimer);
  clearTimeout(warnTimer);
  if (!pin) return;
  idleTimer = setTimeout(() => lock(true), IDLE_MS);
  warnTimer = setTimeout(() => { if (dirty && !idleDialog.open) idleDialog.showModal(); }, IDLE_MS - WARN_BEFORE_MS);
}
idleDialog.addEventListener("close", () => {
  if (idleDialog.returnValue === "save") $("#rules-form").requestSubmit();
  else if (idleDialog.returnValue !== "locked") $("#save").focus();
});

function setDirty(v) {
  dirty = v;
  $("#unsaved").hidden = !v;
}
["input", "change"].forEach((ev) => $("#rules-form").addEventListener(ev, () => setDirty(true)));
["pointerdown", "keydown", "wheel"].forEach((ev) => document.addEventListener(ev, armIdle, { passive: true }));

// ---------- state ----------
async function refresh() {
  const r = await getState();
  if (r.ok && r.data) { st = r.data; renderPanel(true); }
  else showError($("#panel-err"), r);
}

function handleWriteError(r, box) {
  showError(box, r);
  if (r.kind === "pin_wrong" || r.kind === "rate_limited") setTimeout(() => lock(false), 2500);
}

function renderPanel(rebuildForm) {
  const linked = !!st.linked;
  const host = hostOf(st.dashboard_url);
  $("#link-status").textContent = linked ? t("g.link.linked", { host }) : t("g.link.unlinked");
  $("#unlink").hidden = !linked;
  $("#link-open").hidden = linked || !$("#link-widget").hidden;
  const exam = !!(st.policy && st.policy.exam_mode);
  $("#exam-status").textContent = t(exam ? "g.exam.isOn" : "g.exam.isOff");
  $("#exam-toggle").textContent = t(exam ? "g.exam.off" : "g.exam.on");
  $("#exam-toggle").hidden = linked;
  $("#exam-linked").hidden = !linked;
  $("#sec-rules").textContent = t(linked ? "g.rules.linkedTitle" : "g.rules.title");
  $("#rules-read").hidden = !linked;
  $("#rules-form").hidden = linked;
  if (linked) renderRules($("#rules-read"), st.policy);
  else if (rebuildForm && !dirty) buildForm(st.policy || {}); // never throw away the parent's unsaved edits
  else relabelForm();
  renderConsent();
  // The classroom hub's teacher view (docs/contracts.md, "Classroom hub mode"), for school computers.
  const school = st.mode === "school" || /^school_/.test(st.ownership || "");
  // "pin_reset" in the state means policyd has the forgotten-PIN endpoints; the paper code is for unlinked homes.
  $("#recovery").hidden = linked || school || !("pin_reset" in st) || recoveryGone;
  $("#link-reminder").hidden = linked || !st.link_reminder;
  // A school lab computer has no parent link at all.
  $("#link-section").hidden = st.ownership === "school_lab";
  const hubOff = st.policy && st.policy.hub === "off";
  $("#hub-section").hidden = !school || hubOff;
  // Lab mode is the school's on a school computer: shown, not changed here.
  const labShown = /^school_/.test(st.ownership || "") && typeof st.lab_mode === "boolean";
  $("#labmode-section").hidden = !labShown;
  if (labShown) $("#labmode-status").textContent = t(st.lab_mode ? "g.lab.on" : "g.lab.off");
}

// ---------- recovery code (unlinked family computer) ----------
let recoveryGone = false; // policyd answered 404: no such endpoint
const recDialog = $("#recovery-dialog");
$("#recovery-make").addEventListener("click", async () => {
  const btn = $("#recovery-make");
  clearError($("#panel-err"));
  btn.disabled = true;
  btn.textContent = t("g.recovery.making");
  const r = await api("POST", "/v1/pin/recovery-code", { guardian_pin: pin });
  btn.disabled = false;
  btn.textContent = t("g.recovery.make");
  if (r.status === 404) { recoveryGone = true; $("#recovery").hidden = true; return; }
  if (!r.ok || !r.data || !r.data.recovery_code) { handleWriteError(r, $("#panel-err")); return; }
  $("#recovery-code").textContent = groupCode(r.data.recovery_code);
  $("#recovery-ok").checked = false;
  $("#recovery-err").textContent = "";
  recDialog.showModal();
});
// The code is shown once: the dialog closes only once the parent ticks that it is written down.
$("#recovery-form").addEventListener("submit", (e) => {
  if (!$("#recovery-ok").checked) { e.preventDefault(); $("#recovery-err").textContent = t("recovery.err"); $("#recovery-ok").focus(); }
});
recDialog.addEventListener("cancel", (e) => { if (!$("#recovery-ok").checked) e.preventDefault(); });
recDialog.addEventListener("close", () => { $("#recovery-code").textContent = ""; $("#recovery-make").focus(); });

// ---------- your child's data (compliance/CONSENT.md) ----------
function renderConsent() {
  const c = st && st.consent;
  const at = c && c.at ? new Date(c.at) : null;
  $("#consent-status").textContent = at && !isNaN(at)
    ? t("g.data.consent", { date: dateLabel(at, { year: true }) })
    : t("g.data.noConsent");
}

const eraseDialog = $("#erase-dialog");
$("#erase").addEventListener("click", () => eraseDialog.showModal());
eraseDialog.addEventListener("close", async () => {
  if (eraseDialog.returnValue !== "ok") { $("#erase").focus(); return; }
  const wasLinked = !!(st && st.linked);
  const btn = $("#erase");
  clearError($("#panel-err"));
  $("#panel-ok").textContent = "";
  btn.disabled = true;
  btn.textContent = t("g.data.erasing");
  const r = await api("POST", "/v1/erase", { guardian_pin: pin });
  btn.disabled = false;
  btn.textContent = t("g.data.erase");
  if (!r.ok) { handleWriteError(r, $("#panel-err")); return; }
  await refresh();
  $("#panel-ok").textContent = t(wasLinked ? "g.data.erased" : "g.data.erasedLocal");
  $("#panel-title").focus();
});

// ---------- link / unlink ----------
$("#link-open").addEventListener("click", () => {
  const box = $("#link-widget");
  box.hidden = false;
  $("#link-open").hidden = true;
  linkWidget = mountLink(box, {
    getPin: () => pin,
    defaultUrl: st && st.dashboard_url,
    onLinked: async () => {
      $("#panel-ok").textContent = t("g.link.linked.done");
      setTimeout(async () => {
        if (linkWidget) { linkWidget.destroy(); linkWidget = null; }
        box.hidden = true;
        box.innerHTML = "";
        await refresh();
      }, 1200);
    },
  });
  linkWidget.focusFirst();
});

const dialog = $("#unlink-dialog");
$("#unlink").addEventListener("click", () => dialog.showModal());
dialog.addEventListener("close", async () => {
  if (dialog.returnValue !== "ok") { $("#unlink").focus(); return; }
  clearError($("#panel-err"));
  const r = await api("POST", "/v1/unlink", { guardian_pin: pin });
  if (!r.ok) { handleWriteError(r, $("#panel-err")); return; }
  $("#panel-ok").textContent = t("g.link.unlinked.done");
  await refresh();
  $("#link-open").focus();
});

// ---------- exam mode ----------
$("#exam-toggle").addEventListener("click", async () => {
  const policy = { ...(st.policy || {}), exam_mode: !(st.policy && st.policy.exam_mode) };
  clearError($("#panel-err"));
  const r = await api("PUT", "/v1/policy", { guardian_pin: pin, policy });
  if (!r.ok) { handleWriteError(r, $("#panel-err")); return; }
  await refresh();
  $("#panel-ok").textContent = $("#exam-status").textContent;
  $("#exam-toggle").focus();
});

// ---------- rules form ----------
let ruleSeq = 0;

function ruleBlock(rule) {
  const id = "r" + ruleSeq++;
  const div = document.createElement("div");
  div.className = "g-rule";
  div.dataset.rule = id;
  div.innerHTML = `
    <fieldset class="g-days">
      <legend data-i18n="g.hours.days"></legend>
      ${DAY_KEYS.map((d) => `<label class="g-day"><input type="checkbox" value="${d}" ${rule.days.includes(d) ? "checked" : ""}><span data-day="${d}"></span></label>`).join("")}
    </fieldset>
    <div class="g-times">
      <div class="field"><label for="${id}-from" data-i18n="g.hours.from"></label><input id="${id}-from" class="input" type="time" step="900" value="${rule.start}" required></div>
      <div class="field"><label for="${id}-to" data-i18n="g.hours.to"></label><input id="${id}-to" class="input" type="time" step="900" value="${rule.end}" required></div>
      <button type="button" class="btn btn-quiet g-remove" data-i18n="g.hours.remove"></button>
    </div>
    <span class="field-error" aria-live="polite"></span>`;
  div.querySelector(".g-remove").addEventListener("click", () => {
    const list = $("#hours-list");
    if (list.children.length <= 1) return;
    div.remove();
    syncRemove();
    setDirty(true);
    $("#hours-add").focus();
  });
  return div;
}

function syncRemove() {
  const blocks = document.querySelectorAll(".g-rule");
  blocks.forEach((b) => { b.querySelector(".g-remove").hidden = blocks.length <= 1; });
}

function relabelForm() {
  applyI18n($("#rules-form"));
  document.querySelectorAll("[data-day]").forEach((s) => { s.textContent = t("day." + s.dataset.day); });
  const sel = $("#limit");
  [...sel.options].forEach((o) => {
    const v = o.value === "" ? null : Number(o.value);
    o.textContent = v === null ? t("g.limit.none") : labelMinutes(v);
  });
  document.querySelectorAll("#apps-list [data-app]").forEach((s) => { s.textContent = appName(s.dataset.app); });
  document.querySelectorAll("#apps-list [data-always]").forEach((s) => { s.textContent = " (" + t("g.apps.always") + ")"; });
}

const labelMinutes = (v) => durationLabel(v);

function buildForm(p) {
  const list = $("#hours-list");
  list.innerHTML = "";
  const rules = p.run_hours && p.run_hours.length ? p.run_hours : [DEFAULT_RULE];
  rules.forEach((r) => list.append(ruleBlock({ days: r.days || [], start: r.start || "06:00", end: r.end || "21:00" })));
  syncRemove();

  const sel = $("#limit");
  sel.innerHTML = "";
  const opts = LIMITS.slice();
  if (p.daily_limit_minutes && !opts.includes(p.daily_limit_minutes)) opts.push(p.daily_limit_minutes);
  opts.sort((a, b) => (a ?? -1) - (b ?? -1)).forEach((v) => {
    const o = document.createElement("option");
    o.value = v === null ? "" : String(v);
    if ((p.daily_limit_minutes ?? null) === v) o.selected = true;
    sel.append(o);
  });

  $("#installs").checked = !!p.install_allowed;
  $("#safe").checked = p.safe_search !== false;
  $("#sites").value = (p.blocked_sites || []).join("\n");

  const apps = $("#apps-list");
  apps.innerHTML = "";
  const allowed = new Set(p.allowed_apps || KNOWN_APPS);
  const all = [...new Set([...KNOWN_APPS, ...(p.allowed_apps || [])])];
  all.forEach((id) => {
    const label = document.createElement("label");
    label.className = "check";
    const always = id === "khoj-browser";
    label.innerHTML = `<input type="checkbox" value="${id}" ${allowed.has(id) || always ? "checked" : ""} ${always ? "disabled" : ""}><span><span data-app="${id}"></span>${always ? '<span data-always class="muted"></span>' : ""}</span>`;
    apps.append(label);
  });
  relabelForm();
  setDirty(false);
}

$("#hours-add").addEventListener("click", () => {
  const block = ruleBlock({ days: ["sat", "sun"], start: "08:00", end: "20:00" });
  $("#hours-list").append(block);
  syncRemove();
  relabelForm();
  setDirty(true);
  block.querySelector("input").focus();
});

const SITE_RE = /^(?=.{3,253}$)(\*\.)?([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z][a-z0-9-]{0,62}$/;

function readForm() {
  let ok = true, firstBad = null;
  const run_hours = [];
  document.querySelectorAll(".g-rule").forEach((b) => {
    const days = [...b.querySelectorAll(".g-days input:checked")].map((i) => i.value);
    const [from, to] = b.querySelectorAll('input[type="time"]');
    const err = b.querySelector(".field-error");
    err.textContent = "";
    if (!days.length) { err.textContent = t("g.hours.err.days"); ok = false; firstBad ??= b.querySelector(".g-days input"); return; }
    if (!from.value || !to.value || from.value >= to.value) { err.textContent = t("g.hours.err.order"); ok = false; firstBad ??= to; return; }
    run_hours.push({ days, start: from.value, end: to.value });
  });
  const sitesErr = $("#sites-err");
  sitesErr.textContent = "";
  const sites = [];
  for (const raw of $("#sites").value.split(/\n+/)) {
    let s = raw.trim().toLowerCase();
    if (!s) continue;
    s = s.replace(/^[a-z]+:\/\//, "").replace(/\/.*$/, "").replace(/:\d+$/, "");
    if (!SITE_RE.test(s)) { sitesErr.textContent = t("g.sites.err", { site: raw.trim() }); ok = false; firstBad ??= $("#sites"); break; }
    if (!sites.includes(s)) sites.push(s);
  }
  if (!ok) { firstBad.focus(); return null; }
  const lim = $("#limit").value;
  return {
    ...(st.policy || {}),
    version: (st.policy && st.policy.version) || 1,
    run_hours,
    daily_limit_minutes: lim === "" ? null : Number(lim),
    install_allowed: $("#installs").checked,
    allowed_apps: [...document.querySelectorAll("#apps-list input:checked")].map((i) => i.value),
    blocked_sites: sites,
    safe_search: $("#safe").checked,
  };
}

$("#rules-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const errBox = $("#rules-err"), okBox = $("#rules-ok");
  clearError(errBox);
  okBox.textContent = "";
  const policy = readForm();
  if (!policy) return;
  const btn = $("#save");
  btn.disabled = true;
  btn.textContent = t("g.saving");
  const r = await api("PUT", "/v1/policy", { guardian_pin: pin, policy });
  btn.disabled = false;
  btn.textContent = t("g.save");
  if (!r.ok) { handleWriteError(r, errBox); return; }
  const s = await getState();
  if (s.ok && s.data) st = s.data;
  setDirty(false);
  okBox.textContent = t("g.saved");
});

// ---------- start ----------
(async function start() {
  const r = await getState();
  if (r.ok && r.data) st = r.data;
  setLang(initialLang(st && st.language));
  applyI18n();
  pinSync();
  document.title = t("g.title");
  if (!r.ok) showError($("#lock-err"), r);
  $("#lock-form h1").focus();
  pinInput.focus();
})();
