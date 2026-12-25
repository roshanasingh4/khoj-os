// First-boot setup: one page, one step at a time, with view transitions.
// Three ownership modes (docs/contracts.md, "Device ownership modes"):
//   family:        language, internet, welcome, owner, name, guardian, consent, link, ready
//   school lab:    language, internet, welcome, owner, enrol, [admin PIN], ready
//   school issued: language, internet, welcome, owner, enrol, [admin PIN], parent, ready
// The guardian consent step is the family path's: on a school computer the
// school collects consent (docs/contracts.md, "Device ownership modes").
// Setup finishes fully offline: linking waits for Guardian settings, and a school
// computer enrols from the school's signed USB file.
import { api, getState, hostOf, normaliseDashboardUrl, normaliseCode } from "./common/api.js";
import { t, setLang, getLang, initialLang, applyI18n, onLangChange, openLanguagePicker, LANGUAGES } from "./common/i18n.js";
import { installOsShell, transition } from "./common/os-shell.js";
import { showError, clearError, renderRules, wirePinToggle, digitsOnly, weakPin, groupCode } from "./common/ui.js";
import { mountLink } from "./common/link.js";
import * as K from "/shared/khoj-os.js";
import { qrSvg } from "./common/qr.js";

installOsShell();

// The guardian notice version (compliance/CONSENT.md). Bump it, here and on the dashboard, when its meaning changes.
export const NOTICE_VERSION = "2026-12-v1";

const START = ["language", "wifi", "welcome", "place"];
const FLOWS = {
  family: [...START, "name", "pin", "privacy", "link", "ready"],
  school_lab: [...START, "enrol", "adminpin", "ready"],
  school_issued: [...START, "enrol", "adminpin", "parent", "ready"],
};
const NO_BACK = new Set(["language", "recovery", "link", "ready", "done", "adminpin", "parent"]);

const state = {
  step: "language", ownership: null, name: "", pin: "", phone: "", linkedHost: null, server: null,
  online: false, lan: false, net: null, adminPinNeeded: false, enrolled: false,
};
const $ = (sel, root = document) => root.querySelector(sel);
const stepEl = (id) => $(`.step[data-step="${id}"]`);
let linkWidget = null;
let pinSync = null;

const isSchool = () => state.ownership === "school_lab" || state.ownership === "school_issued";
const modeOf = () => (isSchool() ? "school" : "home");

function flow() {
  const f = FLOWS[state.ownership || "family"];
  return f.filter((s) => s !== "adminpin" || state.adminPinNeeded || state.step === "adminpin");
}

function refreshText() {
  applyI18n();
  const mode = modeOf();
  $("#link-title").textContent = t("link.title." + mode);
  $("#name-hint").textContent = t("name.example." + mode);
  $("#device-name").placeholder = t("name.example." + mode).replace(/^[^:]*:\s*/, "");
  if (pinSync) pinSync();
  if (linkWidget) linkWidget.relabel();
  // The declaration says who is agreeing: a parent at home, the person setting up a school computer.
  $("#consent-text").textContent = t("privacy.consent." + (mode === "school" ? "school" : "home"));
  if ($("#consent-err").textContent) $("#consent-err").textContent = t("privacy.consent.err");
  renderNet();
  renderEnrolLead();
  renderProgress();
  if (state.step === "ready") renderReady();
  document.title = t("app.name");
}

function renderProgress() {
  const steps = flow();
  const i = steps.indexOf(state.step);
  const prog = $("#progress");
  const show = i > 0;
  prog.hidden = !show;
  $("#lang-switch").hidden = state.step === "language";
  if (!show) return;
  $("#progress-text").textContent = t("common.stepOf", { n: i + 1, total: steps.length });
  $("#progress-fill").style.width = `${((i + 1) / steps.length) * 100}%`;
}

async function go(step, { back = false } = {}) {
  document.documentElement.dataset.dir = back ? "back" : "forward";
  if (state.step === "wifi" && step !== "wifi") stopNetPoll();
  await transition(() => {
    document.querySelectorAll(".step").forEach((el) => { el.hidden = el.dataset.step !== step; });
    state.step = step;
    $("#oobe").dataset.step = step;
    stepEl(step).querySelectorAll("[data-back]").forEach((b) => { b.hidden = NO_BACK.has(step); });
    renderProgress();
    if (step === "wifi") startNet();
    if (step === "link") enterLink();
    if (step === "enrol") enterEnrol();
    if (step === "ready") renderReady();
  });
  const h = $("h1", stepEl(step));
  h.focus({ preventScroll: true });
  $("#main").scrollTop = 0;
}

const next = () => { const f = flow(); return go(f[f.indexOf(state.step) + 1]); };
const prev = () => { const f = flow(); return go(f[f.indexOf(state.step) - 1], { back: true }); };

document.querySelectorAll("[data-back]").forEach((b) => b.addEventListener("click", prev));
document.addEventListener("keydown", (e) => {
  // Alt+Left goes back a step, like an OS setup assistant.
  if (e.altKey && e.key === "ArrowLeft" && !NO_BACK.has(state.step) && flow().indexOf(state.step) > 0) { e.preventDefault(); prev(); }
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

// ---------- Language ----------
// The eight languages in the shared order, each named in its own script.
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

// ---------- Internet: khoj-web's /api/system/* (docs/contracts.md) ----------
let netTimer = null;
let joinSsid = null;
let joinUntil = 0;
let joinSeen = false; // the join was seen connecting: dropping back means it failed

async function sys(method, path, body) {
  try {
    const res = await fetch("/api/system" + path, {
      method, cache: "no-store",
      headers: body ? { "Content-Type": "application/json" } : {},
      body: body ? JSON.stringify(body) : undefined,
    });
    const data = await res.json().catch(() => null);
    return { ok: res.ok, status: res.status, data };
  } catch (_) { return { ok: false, status: 0, data: null }; }
}

function signalIcon(strength) {
  if (strength == null) return "wifi-3";
  return strength >= 75 ? "wifi-3" : strength >= 50 ? "wifi-2" : strength >= 25 ? "wifi-1" : "wifi-0";
}

function renderNet() {
  const n = state.net && state.net.network;
  const use = $("#net-status-use");
  const box = $("#net-status");
  let key = "wifi.status.off", icon = "wifi-off", st = "off";
  if (n) {
    if (n.state === "connected" || n.state === "limited") {
      st = n.state;
      if (n.kind === "ethernet") { key = n.state === "connected" ? "wifi.status.cable" : "wifi.status.cableLimited"; icon = "ethernet"; }
      else { key = n.state === "connected" ? "wifi.status.wifi" : "wifi.status.wifiLimited"; icon = signalIcon(n.strength); }
    } else if (n.state === "connecting") { key = "wifi.status.connecting"; icon = "wifi-1"; st = "connecting"; }
    else if (n.state === "unavailable") { key = "wifi.status.none"; }
  }
  box.dataset.state = st;
  use.setAttribute("href", "/shared/icons.svg#" + icon);
  $("#net-status-text").textContent = t(key, { ssid: (n && n.ssid) || "" });
  const connected = st === "connected" || st === "limited";
  $("#wifi-go").disabled = !connected;
  $("#wifi-go").hidden = !connected;
  $("#wifi-skip").hidden = connected;
}

async function refreshNet() {
  const r = await sys("GET", "/status");
  if (r.ok && r.data) state.net = r.data;
  const n = state.net && state.net.network;
  state.online = !!n && n.state === "connected";
  state.lan = !!n && (n.state === "connected" || n.state === "limited");
  if (joinSsid && n) {
    if (n.state === "connecting") joinSeen = true;
    if ((n.state === "connected" || n.state === "limited") && n.ssid === joinSsid) {
      joinSsid = null;
      $("#net-join").hidden = true;
      $("#wifi-err").textContent = "";
      scanWifi();
    } else if (Date.now() > joinUntil || (joinSeen && n.state !== "connecting")) {
      $("#wifi-err").textContent = t("wifi.err.failed", { ssid: joinSsid });
      joinSsid = null;
      $("#wifi-connect").disabled = false;
    }
  }
  renderNet();
}

async function scanWifi() {
  const rows = $("#net-rows");
  const r = await sys("GET", "/wifi");
  rows.innerHTML = "";
  const nets = (r.ok && r.data && r.data.available && r.data.networks) || [];
  $("#net-list").hidden = !(r.ok && r.data && r.data.available);
  nets.slice(0, 8).forEach((w) => {
    const b = document.createElement("button");
    b.type = "button";
    b.className = "net-row";
    b.setAttribute("role", "radio");
    b.setAttribute("aria-checked", String(!!w.active));
    b.dataset.ssid = w.ssid;
    b.dataset.testid = "net-row";
    b.setAttribute("data-testid", "net-row");
    b.innerHTML = `<svg class="k-icon" aria-hidden="true"><use href="/shared/icons.svg#${signalIcon(w.strength)}"/></svg>` +
      `<span class="net-name"></span><span class="net-meta"></span>`;
    b.querySelector(".net-name").textContent = w.ssid;
    b.querySelector(".net-meta").textContent = w.active ? t("wifi.connected") : w.secure ? t("wifi.secure") : t("wifi.open");
    b.addEventListener("click", () => pickNet(w));
    rows.append(b);
  });
}

function pickNet(w) {
  document.querySelectorAll(".net-row").forEach((r) => r.setAttribute("aria-checked", String(r.dataset.ssid === w.ssid)));
  $("#wifi-err").textContent = "";
  if (w.active) { $("#net-join").hidden = true; return; }
  joinSsid = null;
  $("#net-join").hidden = false;
  $("#net-join").dataset.ssid = w.ssid;
  $("#net-join").dataset.secure = String(!!w.secure);
  $("#wifi-pass-label").textContent = t("wifi.pass", { ssid: w.ssid });
  $("#wifi-pass").closest(".field").hidden = !w.secure;
  $("#wifi-pass").value = "";
  $("#wifi-connect").disabled = false;
  (w.secure ? $("#wifi-pass") : $("#wifi-connect")).focus();
}

$("#wifi-connect").addEventListener("click", async () => {
  const ssid = $("#net-join").dataset.ssid;
  const secure = $("#net-join").dataset.secure === "true";
  const password = $("#wifi-pass").value;
  if (secure && password.length < 8) { $("#wifi-err").textContent = t("wifi.err.short"); $("#wifi-pass").focus(); return; }
  $("#wifi-err").textContent = "";
  $("#wifi-connect").disabled = true;
  const r = await sys("POST", "/wifi/connect", { ssid, password: secure ? password : "" });
  if (!r.ok) {
    $("#wifi-err").textContent = t("wifi.err.failed", { ssid });
    $("#wifi-connect").disabled = false;
    return;
  }
  joinSsid = ssid;
  joinSeen = false;
  joinUntil = Date.now() + 30000;
  refreshNet();
});
$("#wifi-pass-show").addEventListener("click", () => {
  const b = $("#wifi-pass-show");
  const on = b.getAttribute("aria-pressed") !== "true";
  b.setAttribute("aria-pressed", String(on));
  $("#wifi-pass").type = on ? "text" : "password";
});
$("#net-rescan").addEventListener("click", scanWifi);

function startNet() {
  refreshNet();
  scanWifi();
  stopNetPoll();
  netTimer = setInterval(refreshNet, 1500);
}
function stopNetPoll() { clearInterval(netTimer); netTimer = null; }

stepEl("wifi").addEventListener("submit", (e) => { e.preventDefault(); if (!$("#wifi-go").disabled) next(); });
$("#wifi-skip").addEventListener("click", () => { state.online = false; state.lan = false; next(); });

// ---------- Welcome ----------
stepEl("welcome").addEventListener("submit", (e) => { e.preventDefault(); next(); });

// ---------- Who owns this computer ----------
stepEl("place").addEventListener("change", (e) => {
  if (e.target.name === "ownership") { state.ownership = e.target.value; $("#place-err").textContent = ""; refreshText(); }
});
stepEl("place").addEventListener("submit", (e) => {
  e.preventDefault();
  const v = $('input[name="ownership"]:checked');
  if (!v) { $("#place-err").textContent = t("place.required"); $('input[name="ownership"]').focus(); return; }
  state.ownership = v.value;
  refreshText();
  next();
});

// ---------- Family: name ----------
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

// ---------- Family: guardian PIN and recovery number ----------
const pin1 = $("#pin1"), pin2 = $("#pin2");
digitsOnly(pin1); digitsOnly(pin2);
pinSync = wirePinToggle($("#pin-show"), [pin1, pin2]);

export { weakPin };

// An Indian mobile number, or nothing: 10 digits from 6 to 9, with +91 or 0 allowed in front.
export function normalisePhone(raw) {
  const s = (raw || "").replace(/[\s-]/g, "");
  if (!s) return "";
  const m = /^(?:\+?91|0)?([6-9]\d{9})$/.exec(s);
  return m ? m[1] : null;
}

function pinError(a, b) {
  if (!/^\d{4,6}$/.test(a)) return ["pin.err.format", 1];
  if (weakPin(a)) return ["pin.err.weak", 1];
  if (a !== b) return ["pin.err.mismatch", 2];
  return null;
}

stepEl("pin").addEventListener("submit", (e) => {
  e.preventDefault();
  const err = $("#pin-err");
  const bad = pinError(pin1.value, pin2.value);
  err.textContent = bad ? t(bad[0]) : "";
  pin1.toggleAttribute("aria-invalid", !!bad && bad[1] === 1);
  pin2.toggleAttribute("aria-invalid", !!bad && bad[1] === 2);
  if (bad) {
    if (bad[1] === 2) pin2.value = "";
    (bad[1] === 2 ? pin2 : pin1).focus();
    return;
  }
  const phone = normalisePhone($("#guardian-phone").value);
  $("#phone-err").textContent = phone === null ? t("pin.phone.err") : "";
  $("#guardian-phone").toggleAttribute("aria-invalid", phone === null);
  if (phone === null) { $("#guardian-phone").focus(); return; }
  state.pin = pin1.value;
  state.phone = phone;
  next();
});

// ---------- Guardian consent: a family computer is marked onboarded here ----------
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
  const body = {
    mode: "home",
    ownership: "family",
    language: getLang(),
    device_name: state.name,
    guardian_pin: state.pin,
    consent: { notice: NOTICE_VERSION, language: getLang() },
  };
  if (state.phone) body.guardian_phone = state.phone;
  const r = await api("POST", "/v1/onboarding", body);
  btn.disabled = false;
  btn.textContent = t("privacy.agree");
  if (!r.ok && r.kind !== "already_onboarded") {
    showError(errBox, r.error === "school_managed" ? { kind: "school_managed" } : r);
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

// ---------- Family: link a dashboard, or later ----------
// It asks first, because most families have no dashboard: "No, continue" is the main button.
function showLinkAsk(ask) {
  $("#link-ask").hidden = !ask;
  $("#link-form").hidden = ask;
}
$("#link-yes").addEventListener("click", () => {
  transition(() => { showLinkAsk(false); ensureLinkWidget(); }).then(() => $("#link-title").focus());
});
// Offline there is nothing to link to yet: straight to "You can link later".
function enterLink() {
  if (!state.online) { showLinkAsk(false); ensureLinkWidget(); return; }
  showLinkAsk(!linkWidget);
}
function ensureLinkWidget() {
  const offline = !state.online;
  $("#link-offline").hidden = !offline;
  $("#link-widget").hidden = offline;
  $("#link-form > .lead").hidden = offline;
  $("#link-skip").textContent = t(offline ? "link.later" : "link.skip");
  $(".step[data-step='link'] .skip-note").hidden = offline;
  if (offline || linkWidget) return;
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

// ---------- School: enrolment ----------
const WAYS = ["code", "qr", "lan", "file"];
let pairTimer = null;

function renderEnrolLead() {
  const lab = state.ownership === "school_lab";
  $("#enrol-lead").textContent = t(lab ? "enrol.lead.lab" : "enrol.lead.issued");
}

function wayNeeds(way) { return way === "file" ? "none" : way === "lan" ? "lan" : "internet"; }

function selectWay(way, focus) {
  WAYS.forEach((w) => {
    const tab = $("#way-" + w);
    const on = w === way;
    tab.setAttribute("aria-selected", String(on));
    tab.tabIndex = on ? 0 : -1;
    $("#pane-" + w).hidden = !on;
  });
  clearError($("#enrol-err"));
  const need = wayNeeds(way);
  const blocked = (need === "internet" && !state.online) || (need === "lan" && !state.lan);
  $("#enrol-offline").hidden = !blocked;
  $("#enrol-offline-text").textContent = t(need === "lan" ? "enrol.offline.lan" : "enrol.offline.internet");
  $("#pane-" + way).querySelectorAll("button, input").forEach((el) => { el.disabled = blocked; });
  if (focus) $("#way-" + way).focus();
  if (way === "file") checkFile();
}

WAYS.forEach((w, i) => {
  const tab = $("#way-" + w);
  tab.addEventListener("click", () => selectWay(w));
  tab.addEventListener("keydown", (e) => {
    const d = e.key === "ArrowDown" || e.key === "ArrowRight" ? 1 : e.key === "ArrowUp" || e.key === "ArrowLeft" ? -1 : 0;
    if (!d) return;
    e.preventDefault();
    selectWay(WAYS[(i + d + WAYS.length) % WAYS.length], true);
  });
});

function enterEnrol() {
  renderEnrolLead();
  // Offline, the signed USB file is the only way; on a LAN without internet, the school hub.
  selectWay(state.online ? "code" : state.lan ? "lan" : "file");
}

function enrolBody(extra) {
  return { ownership: state.ownership, language: getLang(), ...extra };
}

function enrolErrorKind(r) {
  const known = ["code_invalid", "school_unreachable", "school_unverified", "school_mismatch", "already_enrolled",
    "file_unverified", "no_file", "bad_qr", "bad_code", "bad_school_url", "school_unsupported", "school_managed"];
  if (r.error === "code_invalid") return { kind: "enrol_code_invalid" };
  if (r.error === "pin_required") return { kind: "pin_wrong" };
  if (known.includes(r.error)) return { kind: r.error };
  return r;
}

async function enrolled(r) {
  stopPair();
  const data = r.data || {};
  state.adminPinNeeded = !!data.admin_pin_needed;
  state.server = data.state || state.server;
  state.enrolled = true;
  $("#announce").textContent = t("enrol.done");
  next();
}

function schoolUrl(input) {
  const v = normaliseDashboardUrl(input.value);
  return v.error ? null : v.url;
}

$("#enrol-code-go").addEventListener("click", async () => {
  const raw = $("#enrol-code").value.trim();
  const errBox = $("#enrol-err");
  clearError(errBox);
  $("#enrol-code-err").textContent = "";
  $("#school-url-err").textContent = "";
  let body;
  // A scanner reads the school's QR code into this field: https://<school>/enrol?code=...
  if (/^https:\/\/\S+\/enrol\?code=/i.test(raw)) body = enrolBody({ method: "qr", qr: raw });
  else {
    const url = schoolUrl($("#school-url"));
    if (!url) { $("#school-url-err").textContent = t("enrol.url.err"); $("#school-url").focus(); return; }
    const code = normaliseCode(raw);
    if (!code) { $("#enrol-code-err").textContent = t("enrol.code.err"); $("#enrol-code").focus(); return; }
    body = enrolBody({ method: "code", school_url: url, code });
  }
  const btn = $("#enrol-code-go");
  btn.disabled = true;
  btn.textContent = t("enrol.working");
  const r = await api("POST", "/v1/school/enrol", body);
  btn.disabled = false;
  btn.textContent = t("enrol.code.go");
  if (!r.ok) { showError(errBox, enrolErrorKind(r)); return; }
  enrolled(r);
});

// Camera scanning where the browser can decode QR codes (BarcodeDetector).
if ("BarcodeDetector" in window && navigator.mediaDevices) $("#enrol-camera").hidden = false;
$("#enrol-camera").addEventListener("click", async () => {
  const video = $("#enrol-video");
  try {
    const stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: "environment" } });
    video.srcObject = stream;
    video.hidden = false;
    await video.play();
    const det = new window.BarcodeDetector({ formats: ["qr_code"] });
    const until = Date.now() + 60000;
    const tick = async () => {
      if (video.hidden || Date.now() > until) { stream.getTracks().forEach((tr) => tr.stop()); video.hidden = true; return; }
      const codes = await det.detect(video).catch(() => []);
      if (codes.length) {
        stream.getTracks().forEach((tr) => tr.stop());
        video.hidden = true;
        $("#enrol-code").value = codes[0].rawValue;
        $("#enrol-code-go").click();
        return;
      }
      setTimeout(tick, 300);
    };
    tick();
  } catch (_) { showError($("#enrol-err"), { kind: "camera" }); }
});

function stopPair() { clearInterval(pairTimer); pairTimer = null; }

function pollPair(kind) {
  stopPair();
  pairTimer = setInterval(async () => {
    const r = await api("GET", "/v1/school/pair/status");
    if (!r.ok) return;
    const s = r.data.state;
    const status = $(kind === "qr" ? "#pair-qr-status" : "#pair-lan-status");
    if (s === "enrolled") { status.textContent = t("enrol.done"); enrolled({ data: { admin_pin_needed: !(await adminSet()) } }); }
    else if (s === "waiting") status.textContent = t(kind === "qr" ? "enrol.qr.waiting" : "enrol.lan.waiting");
    else { stopPair(); status.textContent = t("enrol.pair." + (s === "denied" ? "denied" : s === "expired" ? "expired" : "failed")); }
  }, 2000);
}

async function adminSet() {
  const r = await getState();
  if (r.ok && r.data) state.server = r.data;
  return !!(r.ok && r.data && r.data.school && r.data.school.admin_set);
}

$("#pair-qr-go").addEventListener("click", async () => {
  const url = schoolUrl($("#school-url-qr"));
  const errBox = $("#enrol-err");
  clearError(errBox);
  if (!url) { showError(errBox, { kind: "bad_school_url" }); $("#school-url-qr").focus(); return; }
  const r = await api("POST", "/v1/school/pair/start", enrolBody({ school_url: url }));
  if (!r.ok) { showError(errBox, enrolErrorKind(r)); return; }
  $("#pair-qr").hidden = false;
  $("#pair-qr-tile").innerHTML = r.data.qr_payload ? qrSvg(r.data.qr_payload, { label: t("enrol.qr.alt") }) : "";
  $("#pair-qr-match").textContent = r.data.match || "";
  $("#pair-qr-match").closest("p").hidden = !r.data.match;
  $("#pair-qr-status").textContent = t("enrol.qr.waiting");
  pollPair("qr");
});

$("#lan-find").addEventListener("click", async () => {
  const list = $("#hubs");
  const btn = $("#lan-find");
  btn.disabled = true;
  btn.textContent = t("enrol.lan.finding");
  const r = await api("GET", "/v1/school/discover");
  btn.disabled = false;
  btn.textContent = t("enrol.lan.find");
  list.innerHTML = "";
  const hubs = (r.ok && r.data && r.data.hubs) || [];
  if (!hubs.length) { const p = document.createElement("p"); p.className = "muted"; p.textContent = t("enrol.lan.none"); list.append(p); return; }
  hubs.forEach((h) => {
    const b = document.createElement("button");
    b.type = "button";
    b.className = "hub";
    b.setAttribute("role", "listitem");
    b.setAttribute("data-testid", "hub");
    b.innerHTML = `<span class="hub-name"></span><span class="hub-school"></span><span class="hub-fp"></span>`;
    b.querySelector(".hub-name").textContent = h.name;
    b.querySelector(".hub-school").textContent = h.school_name || "";
    b.querySelector(".hub-fp").textContent = t("enrol.fp") + " " + h.fingerprint;
    b.addEventListener("click", () => pairLan(h));
    list.append(b);
  });
});

async function pairLan(h) {
  const errBox = $("#enrol-err");
  clearError(errBox);
  const r = await api("POST", "/v1/school/pair/start", enrolBody({ school_url: h.url, lan: true }));
  if (!r.ok) { showError(errBox, enrolErrorKind(r)); return; }
  $("#hubs").hidden = true;
  $("#pair-lan").hidden = false;
  $("#pair-lan-fp").textContent = r.data.fingerprint || h.fingerprint;
  $("#pair-lan-match").textContent = r.data.match || "";
  $("#pair-lan-match").closest(".pair-count").hidden = !r.data.match;
  const where = r.data.lab ? `${r.data.lab}, ${r.data.school_name || h.school_name || h.name}` : (r.data.school_name || h.school_name || h.name);
  $("#pair-lan-status").textContent = t("enrol.lan.waiting", { school: where });
  pollPair("lan");
}

async function checkFile() {
  const r = await api("GET", "/v1/school/enrolment-file");
  const found = r.ok && r.data && r.data.found;
  $("#file-found").hidden = !found;
  if (r.ok && r.data && r.data.error === "file_unverified") showError($("#enrol-err"), { kind: "file_unverified" });
  if (!found) return;
  const name = r.data.school_name || r.data.school_host;
  $("#file-school").textContent = t("enrol.file.found", { school: name, host: r.data.school_host });
  $("#file-fp").textContent = r.data.fingerprint;
  $("#file-trust").textContent = t(r.data.trusted ? "enrol.file.trusted" : "enrol.file.check2");
  $("#file-apin-field").hidden = !r.data.admin_pin_needed;
  $("#file-go").textContent = t("enrol.file.go", { school: name });
}
$("#file-check").addEventListener("click", checkFile);
$("#file-go").addEventListener("click", async () => {
  const extra = $("#file-apin-field").hidden ? {} : { admin_pin: $("#file-apin").value };
  const r = await api("POST", "/v1/school/enrol", enrolBody({ method: "file", ...extra }));
  if (!r.ok) { showError($("#enrol-err"), enrolErrorKind(r)); return; }
  enrolled(r);
});
stepEl("enrol").addEventListener("submit", (e) => e.preventDefault());

// ---------- School: local admin PIN ----------
const apin1 = $("#apin1"), apin2 = $("#apin2");
digitsOnly(apin1); digitsOnly(apin2);
stepEl("adminpin").addEventListener("submit", async (e) => {
  e.preventDefault();
  const bad = pinError(apin1.value, apin2.value);
  $("#apin-err").textContent = bad ? t(bad[0]) : "";
  if (bad) { (bad[1] === 2 ? apin2 : apin1).focus(); return; }
  const r = await api("POST", "/v1/school/admin-pin", { new_pin: apin1.value });
  if (!r.ok) { showError($("#apin-msg"), r); return; }
  next();
});

// ---------- School take-home: parents ----------
stepEl("parent").addEventListener("submit", (e) => { e.preventDefault(); next(); });

// ---------- Ready ----------
async function renderReady() {
  const r = await getState();
  if (r.ok && r.data) state.server = r.data;
  const s = state.server || {};
  const own = s.ownership || state.ownership || "family";
  const name = state.name || s.device_name || "";
  const start = $("[data-testid='start']");
  if (own === "family") {
    const host = state.linkedHost || (s.linked && hostOf(s.dashboard_url)) || null;
    $("#ready-lead").textContent = host ? t("ready.lead.linked", { name, host }) : t("ready.lead.local", { name });
    start.textContent = t("ready.start");
  } else {
    const school = (s.school && (s.school.name || s.school.host)) || "";
    const pending = s.school && !s.school.enrolled;
    $("#ready-lead").textContent = t(pending ? "ready.lead.pending" : own === "school_lab" ? "ready.lead.lab" : "ready.lead.issued", { name, school });
    start.textContent = t(own === "school_lab" ? "ready.signin" : "ready.start");
  }
  renderRules($("#ready-rules"), s.policy);
}
// Where to go after setup: a lab computer goes to student sign-in; otherwise the
// welcome tour's hook (docs/contracts.md, "Welcome tour") says, or home without it.
async function afterSetup() {
  const own = (state.server && state.server.ownership) || state.ownership;
  if (own === "school_lab") return "/setup/signin/";
  try {
    const m = await import("/tour/hook.js");
    return m.afterSetupURL({ mode: modeOf() });
  } catch (_) { return "/"; }
}
stepEl("ready").addEventListener("submit", async (e) => { e.preventDefault(); location.assign(await afterSetup()); });
$("#open-guardian").addEventListener("click", () => location.assign("/guardian/"));
stepEl("done").addEventListener("submit", (e) => {
  e.preventDefault();
  location.assign(state.server && state.server.ownership === "school_lab" ? "/setup/signin/" : "/");
});

// ---------- Start ----------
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
