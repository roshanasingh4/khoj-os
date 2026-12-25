// First-boot setup: one page, one step at a time, with view transitions.
import { api, getState, hostOf } from "./common/api.js";
import { t, setLang, getLang, initialLang, applyI18n, onLangChange, openLanguagePicker, LANGUAGES } from "./common/i18n.js";
import { installOsShell, transition } from "./common/os-shell.js";
import { showError, clearError, renderRules, wirePinToggle, digitsOnly, weakPin, groupCode } from "./common/ui.js";
import { mountLink } from "./common/link.js";
import * as K from "/shared/khoj-os.js";

installOsShell();

// The guardian notice version (compliance/CONSENT.md). Bump it, here and on the dashboard, when its meaning changes.
export const NOTICE_VERSION = "2026-12-v1";

const STEPS = ["language", "welcome", "place", "name", "pin", "privacy", "link", "ready"];
const NO_BACK = new Set(["language", "recovery", "link", "ready", "done"]);

const state = { step: "language", mode: null, name: "", pin: "", linkedHost: null, server: null, onboardedHere: false };
const $ = (sel, root = document) => root.querySelector(sel);
const stepEl = (id) => $(`.step[data-step="${id}"]`);
let linkWidget = null;
let pinSync = null;

function refreshText() {
  applyI18n();
  const mode = state.mode || "home";
  $("#link-title").textContent = t("link.title." + mode);
  $("#name-hint").textContent = t("name.example." + mode);
  $("#device-name").placeholder = t("name.example." + mode).replace(/^[^:]*:\s*/, "");
  if (pinSync) pinSync();
  if (linkWidget) linkWidget.relabel();
  // The declaration says who is agreeing: a parent at home, the person setting up a school computer.
  $("#consent-text").textContent = t("privacy.consent." + (mode === "school" ? "school" : "home"));
  if ($("#consent-err").textContent) $("#consent-err").textContent = t("privacy.consent.err");
  renderProgress();
  if (state.step === "ready") renderReady();
  document.title = t("app.name");
}

function renderProgress() {
  const i = STEPS.indexOf(state.step);
  const prog = $("#progress");
  const show = i > 0;
  prog.hidden = !show;
  $("#lang-switch").hidden = state.step === "language";
  if (!show) return;
  $("#progress-text").textContent = t("common.stepOf", { n: i + 1, total: STEPS.length });
  $("#progress-fill").style.width = `${((i + 1) / STEPS.length) * 100}%`;
}

async function go(step, { back = false } = {}) {
  document.documentElement.dataset.dir = back ? "back" : "forward";
  await transition(() => {
    document.querySelectorAll(".step").forEach((el) => { el.hidden = el.dataset.step !== step; });
    state.step = step;
    $("#oobe").dataset.step = step;
    stepEl(step).querySelectorAll("[data-back]").forEach((b) => { b.hidden = NO_BACK.has(step); });
    renderProgress();
    if (step === "link") showLinkAsk(!linkWidget);
    if (step === "ready") renderReady();
  });
  const h = $("h1", stepEl(step));
  h.focus({ preventScroll: true });
  $("#main").scrollTop = 0;
}

const next = () => go(STEPS[STEPS.indexOf(state.step) + 1]);
const prev = () => go(STEPS[STEPS.indexOf(state.step) - 1], { back: true });

document.querySelectorAll("[data-back]").forEach((b) => b.addEventListener("click", prev));
document.addEventListener("keydown", (e) => {
  // Alt+Left goes back a step, like an OS setup assistant.
  if (e.altKey && e.key === "ArrowLeft" && !NO_BACK.has(state.step) && STEPS.indexOf(state.step) > 0) { e.preventDefault(); prev(); }
});

// Languages whose good reading voice is not in the image (lang/, docs/contracts.md "On-demand voices"): ask for it
// in the background as soon as the family picks one. Until it arrives the computer reads with a simpler voice.
const ON_DEMAND_VOICES = new Set(["mr", "gu", "bn", "kn", "ta", "te"]);
const voiceAsked = new Set();
function wantVoice(code) {
  if (!ON_DEMAND_VOICES.has(code) || voiceAsked.has(code)) return;
  voiceAsked.add(code);
  try { Promise.resolve(K.installVoice?.(code)).catch(() => {}); } catch (_) { /* no voice service: reading still works */ }
}

onLangChange(() => { refreshText(); wantVoice(getLang()); });
$("#lang-switch").addEventListener("click", (e) => openLanguagePicker(e.currentTarget));

// 1. Language: the eight languages in the shared order, each named in its own script.
$("#lang-choices").innerHTML = LANGUAGES.map((l) =>
  `<button type="button" class="choice lang-choice" data-lang="${l.code}" lang="${l.code}" data-testid="lang-${l.code}">` +
  `<span class="choice-title lang-name">${l.name}</span></button>`).join("");
document.querySelectorAll(".lang-choice").forEach((btn) => {
  btn.addEventListener("click", async () => {
    document.querySelectorAll(".lang-choice").forEach((b) => b.setAttribute("aria-pressed", String(b === btn)));
    await setLang(btn.dataset.lang);
    wantVoice(btn.dataset.lang);
    refreshText();
    next();
  });
});
stepEl("language").addEventListener("submit", (e) => e.preventDefault());

// 2. Welcome
stepEl("welcome").addEventListener("submit", (e) => { e.preventDefault(); next(); });

// 3. Home or school
stepEl("place").addEventListener("change", (e) => {
  if (e.target.name === "mode") { state.mode = e.target.value; $("#place-err").textContent = ""; refreshText(); }
});
stepEl("place").addEventListener("submit", (e) => {
  e.preventDefault();
  const v = $('input[name="mode"]:checked');
  if (!v) { $("#place-err").textContent = t("place.required"); $('input[name="mode"]').focus(); return; }
  state.mode = v.value;
  refreshText();
  next();
});

// 4. Name
stepEl("name").addEventListener("submit", (e) => {
  e.preventDefault();
  const input = $("#device-name");
  const v = input.value.trim().replace(/\s+/g, " ");
  const err = $("#name-err");
  let msg = "";
  if (!v) msg = t("name.err.empty");
  else if ([...v].length > 64) msg = t("name.err.long");
  err.textContent = msg;
  input.toggleAttribute("aria-invalid", !!msg);
  if (msg) { input.focus(); return; }
  input.value = v;
  state.name = v;
  next();
});

// 5. PIN
const pin1 = $("#pin1"), pin2 = $("#pin2");
digitsOnly(pin1); digitsOnly(pin2);
pinSync = wirePinToggle($("#pin-show"), [pin1, pin2]);

export { weakPin };

stepEl("pin").addEventListener("submit", (e) => {
  e.preventDefault();
  const a = pin1.value, b = pin2.value;
  const err = $("#pin-err");
  let msg = "", bad = pin1;
  if (!/^\d{4,6}$/.test(a)) msg = t("pin.err.format");
  else if (weakPin(a)) msg = t("pin.err.weak");
  else if (a !== b) { msg = t("pin.err.mismatch"); bad = pin2; }
  err.textContent = msg;
  pin1.toggleAttribute("aria-invalid", !!msg && bad === pin1);
  pin2.toggleAttribute("aria-invalid", !!msg && bad === pin2);
  if (msg) {
    if (bad === pin2) pin2.value = "";
    bad.focus();
    return;
  }
  state.pin = a;
  next();
});

// 6. Consent: this is where the device is marked onboarded.
const consentBox = $("#consent");
consentBox.addEventListener("change", () => {
  if (consentBox.checked) { $("#consent-err").textContent = ""; consentBox.removeAttribute("aria-invalid"); }
});
stepEl("privacy").addEventListener("submit", async (e) => {
  e.preventDefault();
  const btn = $("#privacy-go");
  const errBox = $("#privacy-err");
  if (btn.disabled) return;
  clearError(errBox);
  if (!consentBox.checked) {
    $("#consent-err").textContent = t("privacy.consent.err");
    consentBox.setAttribute("aria-invalid", "true");
    consentBox.focus();
    return;
  }
  btn.disabled = true;
  btn.textContent = t("privacy.saving");
  const r = await api("POST", "/v1/onboarding", {
    mode: state.mode || "home",
    language: getLang(),
    device_name: state.name,
    guardian_pin: state.pin,
    consent: { notice: NOTICE_VERSION, language: getLang() },
  });
  btn.disabled = false;
  btn.textContent = t("privacy.agree");
  if (!r.ok && r.kind !== "already_onboarded") {
    showError(errBox, r);
    btn.focus();
    return;
  }
  state.onboardedHere = true;
  // A family computer gets its paper recovery code in this reply, once (docs/contracts.md "Forgotten PIN").
  const code = r.ok && r.data && typeof r.data.recovery_code === "string" ? r.data.recovery_code : "";
  if (code) { $("#recovery-code").textContent = groupCode(code); go("recovery"); return; }
  next();
});

// 6b. The recovery code, shown once. The parent ticks that it is written down; then it is gone from the screen.
const recoveryOk = $("#recovery-ok");
recoveryOk.addEventListener("change", () => { if (recoveryOk.checked) $("#recovery-err").textContent = ""; });
stepEl("recovery").addEventListener("submit", (e) => {
  e.preventDefault();
  if (!recoveryOk.checked) { $("#recovery-err").textContent = t("recovery.err"); recoveryOk.focus(); return; }
  $("#recovery-code").textContent = "";
  go("link");
});

// 7. Link. It asks first, because most families have no dashboard: "No, continue" is the main button.
function showLinkAsk(ask) {
  $("#link-ask").hidden = !ask;
  $("#link-form").hidden = ask;
}
$("#link-yes").addEventListener("click", () => {
  transition(() => { showLinkAsk(false); ensureLinkWidget(); }).then(() => $("#link-title").focus());
});
function ensureLinkWidget() {
  if (linkWidget) return;
  linkWidget = mountLink($("#link-widget"), {
    getPin: () => state.pin,
    defaultUrl: state.server && state.server.dashboard_url,
    onBusy: (b) => { $("#link-skip").disabled = b; },
    onLinked: (host) => {
      state.linkedHost = host;
      $("#announce").textContent = t("link.done", { host });
      $("#link-skip").disabled = false;
      setTimeout(() => go("ready"), 1200);
    },
  });
}
stepEl("link").addEventListener("submit", (e) => {
  e.preventDefault();
  if (linkWidget) linkWidget.destroy();
  go("ready");
});

// 8. Ready
async function renderReady() {
  const r = await getState();
  if (r.ok && r.data) state.server = r.data;
  const s = state.server || {};
  const host = state.linkedHost || (s.linked && hostOf(s.dashboard_url)) || null;
  const name = state.name || s.device_name || "";
  $("#ready-lead").textContent = host ? t("ready.lead.linked", { name, host }) : t("ready.lead.local", { name });
  renderRules($("#ready-rules"), s.policy);
}
// Where to go after setup: the welcome tour's hook (docs/contracts.md, "Welcome tour") says, or home without it.
async function afterSetup() {
  try {
    const m = await import("/tour/hook.js");
    return m.afterSetupURL({ mode: state.mode || (state.server && state.server.mode) || "home" });
  } catch (_) { return "/"; }
}
stepEl("ready").addEventListener("submit", async (e) => { e.preventDefault(); location.assign(await afterSetup()); });
$("#open-guardian").addEventListener("click", () => location.assign("/guardian/"));
stepEl("done").addEventListener("submit", (e) => { e.preventDefault(); location.assign("/"); });

// Start
(async function start() {
  const r = await getState();
  if (r.ok && r.data) state.server = r.data;
  await setLang(initialLang(state.server && state.server.language));
  refreshText();
  if (state.server && state.server.onboarded) {
    document.querySelectorAll(".step").forEach((el) => { el.hidden = el.dataset.step !== "done"; });
    state.step = "done";
    $("#oobe").dataset.step = "done";
    renderProgress();
    $("#progress").hidden = true;
    $("h1", stepEl("done")).focus();
    return;
  }
  $("h1", stepEl("language")).focus();
  document.documentElement.classList.add("ready");
})();
