// Lab student sign-in (docs/contracts.md, "Lab sign-in"). The kiosk opens this
// page while a school lab computer has nobody signed in. A student taps their
// name and types their PIN, or scans their QR card; a guest needs neither.
// Sign-out wipes the session (khoj-lab-wipe.service) and comes back here.
import { api, getState } from "../common/api.js";
import { t, setLang, initialLang, applyI18n, onLangChange, openLanguagePicker, clock } from "../common/i18n.js";
import { installOsShell } from "../common/os-shell.js";

installOsShell();

const $ = (sel, root = document) => root.querySelector(sel);
const ALL = "*";
const ui = { roster: null, cls: ALL, student: null, pin: "", busy: false, state: null };

// A tile colour per student, the same on every computer: Neel, Sui teal,
// Haldi and three quieter tones from the Abhrak palette.
const HUES = ["#1446A0", "#0B7A6F", "#B7791F", "#5B4BA8", "#A2445A", "#2F6F8F"];
function hue(id) {
  let h = 0;
  for (const c of id) h = (h * 31 + c.codePointAt(0)) >>> 0;
  return HUES[h % HUES.length];
}

function face(el, s) {
  el.textContent = "";
  el.style.setProperty("--face", hue(s.id));
  if (s.has_photo) {
    const img = document.createElement("img");
    img.alt = "";
    img.loading = "lazy";
    img.decoding = "async";
    img.src = "/api/policyd/v1/lab/photo?id=" + encodeURIComponent(s.id);
    img.addEventListener("error", () => { img.remove(); el.textContent = s.initials; });
    el.append(img);
  } else el.textContent = s.initials;
}

function toast(msg) {
  const el = $("#toast");
  el.textContent = msg;
  el.hidden = false;
  clearTimeout(toast.timer);
  toast.timer = setTimeout(() => { el.hidden = true; }, 5000);
}

// ---------- clock ----------
function tickClock() {
  const now = new Date();
  $("#clock").textContent = clock(`${String(now.getHours()).padStart(2, "0")}:${String(now.getMinutes()).padStart(2, "0")}`);
}

// ---------- roster ----------
function renderClasses() {
  const box = $("#classes");
  box.innerHTML = "";
  const classes = (ui.roster && ui.roster.classes) || [];
  box.hidden = classes.length < 2;
  [ALL, ...classes].forEach((c) => {
    const b = document.createElement("button");
    b.type = "button";
    b.className = "si-chip";
    b.setAttribute("role", "tab");
    b.setAttribute("aria-selected", String(c === ui.cls));
    b.dataset.cls = c;
    b.textContent = c === ALL ? t("signin.all") : c;
    b.addEventListener("click", () => { ui.cls = c; renderClasses(); renderRoster(); });
    box.append(b);
  });
}

function renderRoster() {
  const box = $("#roster");
  box.innerHTML = "";
  const r = ui.roster;
  const list = ((r && r.students) || []).filter((s) => ui.cls === ALL || s.class === ui.cls);
  list.forEach((s) => {
    const b = document.createElement("button");
    b.type = "button";
    b.className = "si-tile";
    b.setAttribute("role", "listitem");
    b.setAttribute("data-testid", "student");
    b.dataset.id = s.id;
    b.innerHTML = `<span class="si-face" aria-hidden="true"></span><span class="si-name"></span><span class="si-class"></span>`;
    face(b.querySelector(".si-face"), s);
    b.querySelector(".si-name").textContent = s.name;
    b.querySelector(".si-class").textContent = s.class || "";
    b.addEventListener("click", () => choose(s));
    box.append(b);
  });
  const empty = $("#empty");
  empty.hidden = list.length > 0;
  empty.textContent = r && r.pending ? t("signin.pending") : t("signin.empty");
}

function renderTop() {
  const st = ui.state || {};
  const school = (ui.roster && ui.roster.school_name) || (st.school && (st.school.name || st.school.host)) || "";
  $("#school").textContent = school;
  $("#device").textContent = st.device_name || "";
  $("#guest").hidden = !(ui.roster && ui.roster.guest_allowed);
}

// ---------- PIN sheet ----------
function renderDots() {
  const dots = $("#dots");
  dots.innerHTML = "";
  const n = Math.max(4, ui.pin.length);
  for (let i = 0; i < n; i++) {
    const d = document.createElement("span");
    d.className = "si-dot" + (i < ui.pin.length ? " is-on" : "");
    dots.append(d);
  }
  $("#pin").value = ui.pin;
}

function choose(s) {
  ui.student = s;
  ui.pin = "";
  $("#pin-err").textContent = "";
  face($("#sheet-face"), s);
  $("#sheet-name").textContent = s.name;
  $("#sheet-class").textContent = s.class || "";
  renderDots();
  if (!s.has_pin) { signIn({ student_id: s.id }); return; }
  $("#sheet").showModal();
  $("#pin").focus();
}

function key(k) {
  if (ui.busy) return;
  if (k === "back") ui.pin = ui.pin.slice(0, -1);
  else if (/^\d$/.test(k) && ui.pin.length < 8) ui.pin += k;
  $("#pin-err").textContent = "";
  renderDots();
}

$("#pad").addEventListener("click", (e) => {
  const b = e.target.closest("button[data-k]");
  if (b) key(b.dataset.k);
});
$("#pin").addEventListener("input", () => {
  ui.pin = $("#pin").value.replace(/\D/g, "").slice(0, 8);
  renderDots();
});
$("#pin-form").addEventListener("submit", (e) => {
  e.preventDefault();
  if (ui.pin.length < 4) { $("#pin-err").textContent = t("signin.err.short"); return; }
  signIn({ student_id: ui.student.id, pin: ui.pin });
});
$("#notme").addEventListener("click", () => $("#sheet").close());
$("#sheet").addEventListener("close", () => { ui.pin = ""; ui.student = null; });

function errText(r) {
  if (r.error === "pin_wrong") {
    const left = r.attemptsLeft;
    return Number.isInteger(left) && left > 0 ? t("signin.err.pinLeft", { n: left }) : t("signin.err.pin");
  }
  if (r.kind === "rate_limited") return t("signin.err.wait", { n: Math.max(1, Math.ceil((r.retryAfter || 30) / 60)) });
  const known = ["card_invalid", "time_over", "guest_off", "unknown_student", "signed_in", "not_lab", "network"];
  const k = known.includes(r.error) ? r.error : r.kind === "network" ? "network" : "generic";
  return t("signin.err." + k);
}

async function signIn(body) {
  if (ui.busy) return;
  ui.busy = true;
  const r = await api("POST", "/v1/lab/signin", body);
  ui.busy = false;
  if (!r.ok) {
    if (r.error === "signed_in") { location.reload(); return; }
    const msg = errText(r);
    if ($("#sheet").open && !body.card) {
      $("#pin-err").textContent = msg;
      ui.pin = "";
      renderDots();
      $("#pin").focus();
    } else toast(msg);
    return;
  }
  if ($("#sheet").open) $("#sheet").close();
  const name = (r.data && r.data.lab && r.data.lab.session && r.data.lab.session.name) || "";
  toast(body.guest ? t("signin.welcome.guest") : t("signin.welcome", { name }));
  // The kiosk restarts into the student's session; until then go home.
  setTimeout(() => location.assign("/"), 900);
}

$("#guest").addEventListener("click", () => signIn({ guest: true }));

// ---------- QR card: a USB scanner types the card's text, then Enter ----------
// Cards carry KHOJCARD1:<student id>:<secret>. Keys typed faster than a person
// can type, ending in Enter, are a scan; a camera is used where the browser can
// decode QR codes.
let scan = "";
let scanAt = 0;
document.addEventListener("keydown", (e) => {
  if ($("#sheet").open) return;
  const now = performance.now();
  if (now - scanAt > 80) scan = "";
  scanAt = now;
  if (e.key === "Enter") {
    if (/^KHOJCARD1:/.test(scan)) { e.preventDefault(); signIn({ card: scan }); }
    scan = "";
    return;
  }
  if (e.key.length === 1) scan += e.key;
});

// ---------- signed in already ----------
function renderActive() {
  const s = ui.state && ui.state.lab && ui.state.lab.session;
  $("#active").hidden = !s;
  $("#pick").hidden = !!s;
  if (!s) return;
  $("#active-title").textContent = s.guest ? t("signin.active.guest") : t("signin.active.title", { name: s.name || "" });
}
$("#active-go").addEventListener("click", () => location.assign("/"));
$("#signout").addEventListener("click", async () => {
  const r = await api("POST", "/v1/lab/signout", {});
  if (!r.ok) { toast(errText(r)); return; }
  toast(t("signin.signedOut"));
  await load();
});

// ---------- start ----------
async function load() {
  const [st, roster] = await Promise.all([getState(), api("GET", "/v1/lab/roster")]);
  if (st.ok) ui.state = st.data;
  ui.roster = roster.ok ? roster.data : null;
  renderTop();
  renderActive();
  renderClasses();
  renderRoster();
  if (!roster.ok && roster.error === "not_lab") location.replace("/");
}

function relabel() {
  applyI18n();
  document.title = t("signin.title");
  renderClasses();
  renderRoster();
  renderActive();
  tickClock();
}

onLangChange(relabel);
$("#lang-switch").addEventListener("click", (e) => openLanguagePicker(e.currentTarget));

(async function start() {
  const st = await getState();
  if (st.ok) ui.state = st.data;
  await setLang(initialLang(ui.state && ui.state.language));
  applyI18n();
  tickClock();
  setInterval(tickClock, 15000);
  await load();
  relabel();
  $("#pick-title").focus({ preventScroll: true });
  document.documentElement.classList.add("ready");
  // The roster comes from the school dashboard: refresh it now and then.
  setInterval(() => { if (!$("#sheet").open) load(); }, 60000);
})();
