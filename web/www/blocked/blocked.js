// "Computer time is over": when it can be used again, the shutdown countdown,
// and a PIN-protected "add 30 minutes" for a parent or teacher. When they locked
// the computer from the dashboard (blocked_reason "locked"): "Locked by your
// parent or teacher", no countdown, and a PIN-protected unlock.
import { api, getState } from "/setup/common/api.js";
import { t, setLang, getLang, initialLang, applyI18n, onLangChange, mmss, clock, DAY_KEYS, openLanguagePicker, dateLabel } from "/setup/common/i18n.js";
import { installOsShell } from "/setup/common/os-shell.js";
import { showError, clearError, isLocked, digitsOnly, mountForgot } from "/setup/common/ui.js";

installOsShell();

const $ = (s) => document.querySelector(s);
const GRACE_MS = 5 * 60 * 1000;
const SINCE_KEY = "khoj.blocked.since";
let st = null;
let shutdownAt = null;
let leaving = false;
// What the PIN dialog does: "extend" (add 30 minutes) or "unlock".
let mode = "extend";
const isLockedByGuardian = () => !!(st && st.blocked_reason === "locked");

function fallbackShutdown() {
  let since = Number(sessionStorage.getItem(SINCE_KEY));
  if (!since) { since = Date.now(); sessionStorage.setItem(SINCE_KEY, String(since)); }
  return since + GRACE_MS;
}

function whenText(iso) {
  const d = new Date(iso);
  if (isNaN(d)) return null;
  const time = clock(`${d.getHours()}:${String(d.getMinutes()).padStart(2, "0")}`);
  const startOf = (x) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const days = Math.round((startOf(d) - startOf(new Date())) / 86400000);
  if (days <= 0) return t("b.today", { time });
  if (days === 1) return t("b.tomorrow", { time });
  if (days < 7) return t("b.weekday", { day: t("dayl." + DAY_KEYS[(d.getDay() + 6) % 7]), time });
  const date = dateLabel(d);
  return t("b.date", { date, time });
}

function render() {
  const locked = isLockedByGuardian();
  $("h1").dataset.i18n = locked ? "b.locked.title" : "b.title";
  $("#rest").dataset.i18n = locked ? "b.locked.rest" : "b.rest";
  $("#pd-title").dataset.i18n = mode === "unlock" ? "b.unlock.title" : "b.dialog.title";
  $("#pd-body").dataset.i18n = mode === "unlock" ? "b.unlock.body" : "b.dialog.body";
  $("#pin-go").dataset.i18n = mode === "unlock" ? "b.unlock.submit" : "b.dialog.submit";
  applyI18n();
  document.title = t(locked ? "b.locked.title" : "b.title");
  if (locked) {
    $("#next").textContent = t("b.locked.body");
    shutdownAt = null;
  } else {
    const when = st && st.next_change ? whenText(st.next_change) : null;
    $("#next").textContent = when ? t("b.next", { when }) : t("b.none");
  }
  if (!$("#added").textContent) {
    $("#extend").hidden = locked;
    $("#unlock").hidden = !locked;
  }
  tick();
}

function tick() {
  const grace = $("#grace");
  if (!shutdownAt) { grace.hidden = true; return; }
  grace.hidden = false;
  const left = (shutdownAt - Date.now()) / 1000;
  if (left <= 0) {
    $("#count").textContent = mmss(0);
    $("#grace-label").textContent = t("b.off");
    $("#grace-after").hidden = true;
    $("#grace-sentence").textContent = t("b.off");
    $("#grace-note").hidden = true;
  } else {
    // One message, "This computer will turn off in {time}", so every language puts the time where its grammar
    // needs it; the time is shown large between the words before and after it.
    const time = mmss(left);
    const [before, after = ""] = t("b.graceIn", { time: "\u0000" }).split("\u0000");
    $("#grace-label").textContent = before.trim();
    $("#count").textContent = time;
    $("#grace-after").textContent = after.trim();
    $("#grace-after").hidden = !after.trim();
    $("#grace-sentence").textContent = t("b.graceIn", { time });
    $("#grace-note").hidden = false;
  }
}

async function refresh() {
  const r = await getState();
  if (!r.ok || !r.data) return;
  st = r.data;
  if (st.now_allowed && !leaving) { leaving = true; sessionStorage.removeItem(SINCE_KEY); location.assign("/"); return; }
  const off = st.shutdown_at !== undefined ? st.shutdown_at : st.power_off_at;
  if (isLockedByGuardian()) shutdownAt = null;
  else if (off === undefined) shutdownAt = fallbackShutdown();
  else shutdownAt = off ? Date.parse(off) : null;
  render();
}

$("#lang-switch").addEventListener("click", (e) => openLanguagePicker(e.currentTarget));
onLangChange(() => render());

// For parents and teachers: add 30 minutes
const dialog = $("#pin-dialog"), pin = $("#pin"), errBox = $("#pin-err");
digitsOnly(pin);
mountForgot(pin.closest(".field"), () => st);
function openPin(m) {
  mode = m;
  render();
  if (!isLocked(errBox)) clearError(errBox);
  pin.value = "";
  dialog.showModal();
  pin.focus();
}
$("#extend").addEventListener("click", () => openPin("extend"));
$("#unlock").addEventListener("click", () => openPin("unlock"));
$("#pin-cancel").addEventListener("click", () => dialog.close());
dialog.addEventListener("close", () => $(mode === "unlock" ? "#unlock" : "#extend").focus());
$("#pin-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  if (isLocked(errBox)) return;
  if (!/^\d{4,6}$/.test(pin.value)) { showError(errBox, { kind: "pin_wrong" }); pin.focus(); return; }
  const btn = $("#pin-go");
  btn.disabled = true;
  const r = mode === "unlock"
    ? await api("POST", "/v1/unlock", { guardian_pin: pin.value })
    : await api("POST", "/v1/extend", { guardian_pin: pin.value, minutes: 30 });
  btn.disabled = false;
  pin.value = "";
  if (!r.ok) {
    const kind = showError(errBox, r, { onRetryReady: () => { btn.disabled = false; pin.disabled = false; pin.focus(); } });
    if (kind === "rate_limited") { btn.disabled = true; pin.disabled = true; } else pin.focus();
    return;
  }
  dialog.close();
  $("#added").textContent = t(mode === "unlock" ? "b.unlocked" : "b.added");
  $("#extend").hidden = true;
  $("#unlock").hidden = true;
  if (mode === "unlock") {
    // Unlocked: if the computer's time is over too, the time-over screen
    // shows again (with its own "add 30 minutes").
    st = r.data || st;
    mode = "extend";
    setTimeout(() => { $("#added").textContent = ""; render(); }, 3000);
  }
  // Go home only once policyd reports the computer is allowed again (refresh()
  // navigates then); the kiosk may also restart on its own.
  sessionStorage.removeItem(SINCE_KEY);
  for (let i = 0; i < 20 && !leaving; i++) {
    await new Promise((res) => setTimeout(res, 1000));
    await refresh();
  }
});

// The child's "Ask for more time" (requests/, docs/contracts.md "Requests"); the screen works without it.
function mountAsk() {
  const box = $("#rq-more");
  if (box.dataset.mounted || (st && st.blocked_reason === "locked")) return;
  box.dataset.mounted = "1";
  import("/requests/rq.js")
    .then((m) => { box.hidden = false; return m.mountMoreTime(box, { onApproved: () => refresh() }); })
    .catch(() => { box.hidden = true; });
}

(async function start() {
  const r = await getState();
  if (r.ok && r.data) st = r.data;
  setLang(initialLang(st && st.language));
  document.title = t(isLockedByGuardian() ? "b.locked.title" : "b.title");
  await refresh();
  render();
  mountAsk();
  setInterval(tick, 1000);
  setInterval(refresh, 10000);
  $("h1").focus();
})();
