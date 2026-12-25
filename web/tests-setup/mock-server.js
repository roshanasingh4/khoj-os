// Mock khoj-policyd API (docs/contracts.md) plus a static server for
// web/www, for the setup/guardian/blocked UI tests. Same origin, like khoj-web:
// the UI calls /api/policyd/v1/*. Test-only controls live under /__mock/*.
"use strict";

const http = require("http");
const fs = require("fs");
const path = require("path");
const crypto = require("crypto");

const PORT = Number(process.env.PORT || 8730);
const WWW = path.resolve(__dirname, "..", "www");
// The eight languages policyd accepts (docs/i18n.md).
const LANGS = ["en", "hi", "mr", "bn", "ta", "te", "gu", "kn"];

const DEFAULT_POLICY = () => ({
  version: 1,
  install_allowed: false,
  run_hours: [{ days: ["mon", "tue", "wed", "thu", "fri"], start: "06:00", end: "21:00" }],
  daily_limit_minutes: null,
  allowed_apps: ["khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding"],
  blocked_sites: [],
  allowed_sites_only: false,
  safe_search: true,
  exam_mode: false,
});

// A lab's students: three with photos (served as drawings below), the rest as initials.
const ROSTER = () => [
  ["s-01", "Aarav Sharma", "7", "A", true], ["s-02", "Ananya Iyer", "7", "A", false], ["s-03", "Farhan Qureshi", "7", "A", false],
  ["s-04", "Ishita Das", "7", "A", true], ["s-05", "Kabir Singh", "7", "B", false], ["s-06", "Meera Nair", "7", "B", false],
  ["s-07", "Rohan Patil", "7", "B", false], ["s-08", "Sana Shaikh", "7", "B", true], ["s-09", "Tenzin Dolma", "8", "A", false],
  ["s-10", "Vikram Reddy", "8", "A", false], ["s-11", "Zoya Khan", "8", "A", false], ["s-12", "Priya Kumari", "8", "A", false],
].map(([id, name, cls, sec, photo]) => ({ id, name, class: `${cls} ${sec}`, initials: name.split(" ").map((w) => w[0]).join(""),
  has_photo: photo, has_pin: true }));
const STUDENT_PIN = "3816";
const CARD = "KHOJCARD1:s-02:card-secret-0123456789";

let S;
function reset(over = {}) {
  S = {
    onboarded: false, mode: "home", language: "en", linked: false, dashboard_url: null,
    device_id: "a1b2c3d4-0000-4000-8000-000000000001", device_name: "", pin: null,
    policy: DEFAULT_POLICY(), now_allowed: true, next_change: null, shutdown_at: null,
    // controls
    rateAfter: 3, retryAfter: 30, linkTtlSec: 600, validCode: "TEST2345", wrong: 0, lockedUntil: 0,
    link: null, log: [], consent: null,
    // Forgotten PIN (docs/contracts.md "Forgotten PIN"): off by default, as policyd today (404, guidance only).
    // forgot: true turns on the endpoints, /v1/state.pin_reset and the recovery code at onboarding.
    forgot: false, pin_reset: null, resetAskedAt: 0,
    adminCode: "ADMN2345KHJP", recoveryCode: "RCVR2345KHJM",
    // Device ownership modes (docs/contracts.md).
    ownership: "family", guardian_phone: null, onboarded_at: null, school: null, schoolKey: "NEELKHOJ",
    schoolCode: "KMNP2345", schoolAdminSent: true, adminPin: null, usbFile: null, preseed: false, pair: null, hubs: [],
    roster: null, lab: null, studentPins: {}, guestAllowed: true,
    // khoj-web /api/system/* (Wi-Fi in setup)
    net: { state: "connected", kind: "ethernet", ssid: null, strength: null }, wifiAvailable: true,
    wifi: [{ ssid: "Sharma Home", strength: 82, secure: true }, { ssid: "JioFiber-4G", strength: 55, secure: true },
      { ssid: "Library Free", strength: 30, secure: false }],
    wifiPasswords: { "Sharma Home": "chai-time-42", "JioFiber-4G": "jio12345" }, joining: null,
  };
  const { shutdownInSec, nextChangeInSec, omitShutdownAt, lockInSec, ...rest } = over;
  Object.assign(S, rest);
  // A parent's lock with a warning: lock_in_seconds counts down, then the computer is locked.
  if (lockInSec != null) S.lockAt = Date.now() + lockInSec * 1000;
  if (over.policy) S.policy = { ...DEFAULT_POLICY(), ...over.policy };
  if (over.roster === true) S.roster = ROSTER();
  // An older test that only says mode "school" means a school lab computer.
  if (over.mode === "school" && !over.ownership) S.ownership = "school_lab";
  if (shutdownInSec !== undefined) S.shutdown_at = new Date(Date.now() + shutdownInSec * 1000).toISOString();
  if (nextChangeInSec !== undefined) S.next_change = new Date(Date.now() + nextChangeInSec * 1000).toISOString();
  S.omitShutdownAt = !!omitShutdownAt;
}
reset();

const MIME = { ".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8", ".svg": "image/svg+xml", ".png": "image/png", ".woff2": "font/woff2", ".json": "application/json" };

function send(res, status, body, headers = {}) {
  const data = body === undefined ? "" : JSON.stringify(body);
  res.writeHead(status, { "Content-Type": "application/json", "Cache-Control": "no-store", ...headers });
  res.end(data);
}

function readBody(req) {
  return new Promise((resolve) => {
    let s = "";
    req.on("data", (c) => { s += c; });
    req.on("end", () => { try { resolve(s ? JSON.parse(s) : {}); } catch (_) { resolve(null); } });
  });
}

// Returns true if the PIN is fine; otherwise sends the error.
function checkPin(res, pin) {
  const now = Date.now();
  if (S.lockedUntil > now) {
    const retry = Math.ceil((S.lockedUntil - now) / 1000);
    send(res, 429, { error: "rate_limited", retry_after: retry }, { "Retry-After": String(retry) });
    return false;
  }
  if (typeof pin === "string" && pin === S.pin) { S.wrong = 0; return true; }
  S.wrong++;
  if (S.wrong >= S.rateAfter) {
    S.wrong = 0;
    S.lockedUntil = now + S.retryAfter * 1000;
    send(res, 429, { error: "rate_limited", retry_after: S.retryAfter }, { "Retry-After": String(S.retryAfter) });
    return false;
  }
  send(res, 403, { error: "pin_wrong", attempts_left: S.rateAfter - S.wrong });
  return false;
}

function validUrl(u) {
  try {
    const x = new URL(u);
    return x.protocol === "https:" || ["localhost", "127.0.0.1", "[::1]"].includes(x.hostname);
  } catch (_) { return false; }
}

function stateBody() {
  const b = {
    onboarded: S.onboarded, mode: S.mode, language: S.language, linked: S.linked, dashboard_url: S.dashboard_url,
    device_id: S.device_id, device_name: S.device_name, policy: S.policy, now_allowed: S.now_allowed, next_change: S.next_change,
    consent: S.consent, blocked_reason: S.blocked_reason || null, locked: !!S.locked,
    ownership: S.ownership, policy_context: S.ownership === "family" ? "family" : S.ownership === "school_lab" ? "lab" : "school_hours",
    school: S.school, parent_set: S.ownership === "school_issued" && !!S.pin, guardian_phone_hint: S.guardian_phone ? "•••• " + S.guardian_phone.slice(-2) : null,
    link_reminder: S.onboarded && S.ownership === "family" && !S.linked,
    lab: S.ownership === "school_lab" ? { session: S.lab, guest_allowed: S.guestAllowed, restore_on_reboot: true } : null,
    lab_mode: S.ownership === "school_lab" ? true : null,
  };
  if (S.ownership) b.ownership = S.ownership;
  if (S.forgot) b.pin_reset = S.pin_reset;
  if (!S.omitShutdownAt) b.shutdown_at = S.shutdown_at;
  b.lock_at = null; b.lock_in_seconds = null;
  if (S.lockAt && Date.now() < S.lockAt) {
    b.lock_at = new Date(S.lockAt).toISOString();
    b.lock_in_seconds = Math.ceil((S.lockAt - Date.now()) / 1000);
  } else if (S.lockAt) {
    Object.assign(b, { locked: true, now_allowed: false, blocked_reason: "locked", shutdown_at: null });
  }
  return b;
}

async function apiRoute(req, res, p) {
  const body = ["POST", "PUT"].includes(req.method) ? await readBody(req) : {};
  if (body === null) return send(res, 400, { error: "bad_request" });
  S.log.push({ method: req.method, path: p, body });
  const key = req.method + " " + p;
  switch (key) {
    case "GET /v1/state":
      return send(res, 200, stateBody());
    case "POST /v1/onboarding": {
      if (S.onboarded) return send(res, 409, { error: "already_onboarded" });
      if (S.preseed || S.usbFile === "signed") return send(res, 409, { error: "school_managed" });
      const { mode, language, device_name, guardian_pin } = body;
      if (body.ownership !== undefined && body.ownership !== "family") return send(res, 400, { error: "bad_ownership" });
      if (body.guardian_phone !== undefined && !/^[6-9]\d{9}$/.test(body.guardian_phone)) return send(res, 400, { error: "bad_phone" });
      S.guardian_phone = body.guardian_phone || null;
      if (!["home", "school"].includes(mode) || !LANGS.includes(language) ||
          typeof device_name !== "string" || !device_name.trim() || [...device_name].length > 64 ||
          !/^\d{4,6}$/.test(guardian_pin || "")) return send(res, 400, { error: "bad_request" });
      const c = body.consent;
      if (c !== undefined && (!c || typeof c.notice !== "string" || !c.notice || !LANGS.includes(c.language)))
        return send(res, 400, { error: "bad_consent" });
      Object.assign(S, { onboarded: true, mode, language, device_name, pin: guardian_pin,
        consent: c ? { notice: c.notice, language: c.language, at: new Date().toISOString() } : null });
      // A family computer gets its paper recovery code once, in this reply only.
      if (S.forgot && mode === "home") return send(res, 200, { ...stateBody(), recovery_code: S.recoveryCode });
      return send(res, 200, stateBody());
    }
    case "POST /v1/pin/check":
      if (!checkPin(res, body.guardian_pin)) return;
      return send(res, 204);
    case "POST /v1/link/start": {
      if (!checkPin(res, body.guardian_pin)) return;
      if (!validUrl(body.dashboard_url)) return send(res, 400, { error: "bad_request" });
      if (/unreachable/.test(body.dashboard_url)) return send(res, 502, { error: "dashboard_unreachable" });
      const token = crypto.randomBytes(32).toString("base64url");
      S.link = { url: body.dashboard_url, token, state: "waiting", expires: Date.now() + S.linkTtlSec * 1000, hint: String(crypto.randomInt(1000, 10000)) };
      return send(res, 200, { qr_payload: `${body.dashboard_url}/link?c=${token}`, pairing_hint: S.link.hint, expires_at: new Date(S.link.expires).toISOString() });
    }
    case "GET /v1/link/status": {
      if (!S.link) return send(res, 200, { state: S.linked ? "linked" : "error" });
      if (S.link.state === "waiting" && Date.now() > S.link.expires) S.link.state = "expired";
      return send(res, 200, { state: S.link.state });
    }
    case "POST /v1/link/code": {
      if (!checkPin(res, body.guardian_pin)) return;
      if (!validUrl(body.dashboard_url)) return send(res, 400, { error: "bad_request" });
      if (/unreachable/.test(body.dashboard_url)) return send(res, 502, { error: "dashboard_unreachable" });
      const code = String(body.pairing_code || "").toUpperCase().replace(/[\s-]/g, "");
      if (code !== S.validCode) return send(res, 404, { error: "code_invalid" });
      Object.assign(S, { linked: true, dashboard_url: body.dashboard_url });
      return send(res, 200, { state: "linked" });
    }
    case "POST /v1/unlink":
      if (!checkPin(res, body.guardian_pin)) return;
      if (!S.linked) return send(res, 409, { error: "not_linked" });
      Object.assign(S, { linked: false, link: null });
      return send(res, 200, stateBody());
    case "POST /v1/erase":
      // "Delete my child's data" (docs/contracts.md, "Guardian consent and erasure").
      if (!checkPin(res, body.guardian_pin)) return;
      Object.assign(S, { erasedFrom: S.linked ? S.dashboard_url : null, linked: false, dashboard_url: null, link: null,
        consent: null, device_name: "Khoj OS computer" });
      return send(res, 200, stateBody());
    case "PUT /v1/policy": {
      if (!checkPin(res, body.guardian_pin)) return;
      if (S.linked) return send(res, 409, { error: "linked" });
      const pol = body.policy;
      if (!pol || typeof pol !== "object" || !Array.isArray(pol.run_hours) || !Array.isArray(pol.allowed_apps) || !Array.isArray(pol.blocked_sites))
        return send(res, 400, { error: "bad_request" });
      S.policy = { ...DEFAULT_POLICY(), ...pol };
      return send(res, 200, stateBody());
    }
    case "POST /v1/unlock": {
      if (!checkPin(res, body.guardian_pin)) return;
      Object.assign(S, { locked: false, blocked_reason: null, now_allowed: true, lockAt: 0 });
      return send(res, 200, stateBody());
    }
    case "POST /v1/extend": {
      if (!checkPin(res, body.guardian_pin)) return;
      const m = Number(body.minutes);
      if (!Number.isInteger(m) || m < 1 || m > 240) return send(res, 400, { error: "bad_request" });
      Object.assign(S, { now_allowed: true, shutdown_at: null, next_change: new Date(Date.now() + m * 60000).toISOString() });
      return send(res, 200, stateBody());
    }
    case "POST /v1/pin/reset-request": {
      if (!S.forgot) return send(res, 404, { error: "not_found" });
      if (!S.linked) return send(res, 409, { error: "not_linked" });
      const since = Date.now() - S.resetAskedAt;
      if (since < 600000) {
        const retry = Math.ceil((600000 - since) / 1000);
        return send(res, 429, { error: "rate_limited", retry_after: retry }, { "Retry-After": String(retry) });
      }
      S.resetAskedAt = Date.now();
      S.pin_reset = { requested_at: new Date().toISOString(), state: "waiting" };
      return send(res, 202, { requested_at: S.pin_reset.requested_at });
    }
    case "POST /v1/pin/recover": {
      if (!S.forgot) return send(res, 404, { error: "not_found" });
      const school = ["school_lab", "school_issued"].includes(S.ownership);
      const given = school ? body.admin_code : body.recovery_code;
      const want = school ? S.adminCode : S.recoveryCode;
      if (!/^\d{4,6}$/.test(body.new_pin || "")) return send(res, 400, { error: "bad_request" });
      // Wrong codes count like wrong PINs (same limit and lockout).
      if (S.lockedUntil <= Date.now() && String(given || "").toUpperCase().replace(/[\s-]/g, "") === want) {
        Object.assign(S, { pin: body.new_pin, wrong: 0, lockedUntil: 0 });
        return send(res, 204);
      }
      if (!checkPin(res, "\u0000never")) return;
      return send(res, 204);
    }
    case "POST /v1/pin/recovery-code":
      if (!S.forgot) return send(res, 404, { error: "not_found" });
      if (!checkPin(res, body.guardian_pin)) return;
      S.recoveryCode = "NEWC6789KHJM";
      return send(res, 200, { recovery_code: S.recoveryCode });
    default:
      return schoolRoute(req, res, p, body);
  }
}

// ---------- school enrolment and lab sign-in ----------
const FP = "7F3A 91C2 0B4E D8A5";
function enrolAs(ownership, url, name) {
  const host = new URL(url).host;
  Object.assign(S, { onboarded: true, mode: "school", ownership, device_name: S.device_name || "Lab PC 3",
    school: { name, host, enrolled: true, fingerprint: FP, exam: false, in_school_hours: true,
      admin_set: S.schoolAdminSent, config_at: new Date().toISOString() },
    policy: { ...DEFAULT_POLICY(), run_hours: [{ days: ["mon", "tue", "wed", "thu", "fri", "sat"], start: "08:00", end: "16:00" }],
      allowed_apps: ["khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding"], daily_limit_minutes: null, hub: "teacher" } });
  if (ownership === "school_lab") S.roster = S.roster || ROSTER();
  S.pair = null;
  return { state: stateBody(), admin_pin_needed: !S.schoolAdminSent };
}

function pairBody() {
  const { state, qr_payload, match, lab, fingerprint, school_name, expires_at } = S.pair;
  return { state, qr_payload, match, lab, fingerprint, school_name, expires_at };
}

function schoolRoute(req, res, p, body) {
  const key = req.method + " " + p;
  const isSchool = S.ownership === "school_lab" || S.ownership === "school_issued";
  switch (key) {
    case "GET /v1/school/enrolment-file":
      if (S.usbFile === "signed") return send(res, 200, { found: true, school_name: "Sunrise Public School", school_host: "sunrise.example.in",
        lab_name: "Lab 2", ownership: "school_lab", fingerprint: FP, trusted: false, error: null });
      return send(res, 200, { found: false, error: S.usbFile === "unsigned" ? "file_unverified" : null });
    case "POST /v1/school/enrol": {
      if (isSchool) return send(res, 409, { error: "already_enrolled" });
      const own = body.ownership || "school_lab";
      if (body.method === "file") {
        if (S.usbFile !== "signed") return send(res, 400, { error: S.usbFile === "unsigned" ? "file_unverified" : "no_file" });
        return send(res, 200, enrolAs(own, "https://sunrise.example.in", "Sunrise Public School"));
      }
      let url = body.school_url, code = String(body.code || "");
      if (body.method === "qr") {
        const m = /^(https:\/\/[^/]+)\/enrol\?code=([A-Z0-9-]+)$/i.exec(body.qr || "");
        if (!m) return send(res, 400, { error: "bad_qr" });
        [url, code] = [m[1], m[2]];
      }
      if (!validUrl(url || "")) return send(res, 400, { error: "bad_school_url" });
      if (/unreachable/.test(url)) return send(res, 502, { error: "school_unreachable" });
      if (/fake/.test(url)) return send(res, 502, { error: "school_unverified" });
      if (code.toUpperCase().replace(/[\s-]/g, "") !== S.schoolCode) return send(res, 404, { error: "code_invalid" });
      return send(res, 200, enrolAs(own, url, "Sunrise Public School"));
    }
    case "POST /v1/school/pair/start": {
      if (isSchool) return send(res, 409, { error: "already_enrolled" });
      if (!body.school_url) return send(res, 400, { error: "bad_school_url" });
      const lan = !!body.lan;
      if (lan && !S.hubs.some((h) => h.url === body.school_url)) return send(res, 400, { error: "unknown_hub" });
      const token = crypto.randomBytes(24).toString("base64url");
      S.pair = { state: "waiting", url: body.school_url, ownership: body.ownership || "school_lab", lan,
        qr_payload: lan ? null : `${body.school_url}/pair?c=${token}`, match: "418203", lab: "Lab 2",
        fingerprint: lan ? FP : null, school_name: lan ? "Sunrise Public School" : null,
        expires_at: new Date(Date.now() + 900000).toISOString() };
      return send(res, 200, pairBody());
    }
    case "GET /v1/school/pair/status":
      if (!S.pair) return send(res, 200, { state: isSchool ? "enrolled" : "idle" });
      return send(res, 200, pairBody());
    case "GET /v1/school/discover":
      return send(res, 200, { hubs: S.hubs });
    case "POST /v1/school/admin-pin":
      if (!S.school) return send(res, 409, { error: "not_school" });
      if (!/^\d{4,6}$/.test(body.new_pin || "")) return send(res, 400, { error: "bad_pin" });
      S.adminPin = body.new_pin; S.school.admin_set = true;
      return send(res, 200, stateBody());
    case "GET /v1/lab/roster":
      if (S.ownership !== "school_lab") return send(res, 409, { error: "not_lab" });
      return send(res, 200, { school_name: S.school ? S.school.name : null, classes: [...new Set((S.roster || []).map((x) => x.class))],
        students: S.roster || [], guest_allowed: S.guestAllowed, pending: !S.roster });
    case "POST /v1/lab/signin": {
      if (S.ownership !== "school_lab") return send(res, 409, { error: "not_lab" });
      if (S.lab) return send(res, 409, { error: "signed_in" });
      if (body.guest) {
        if (!S.guestAllowed) return send(res, 403, { error: "guest_off" });
        S.lab = { student_id: "", name: null, guest: true, started_at: new Date().toISOString() };
        return send(res, 200, stateBody());
      }
      if (body.card !== undefined) {
        if (body.card !== CARD) return send(res, 403, { error: "card_invalid" });
        S.lab = { student_id: "s-02", name: "Ananya Iyer", guest: false, started_at: new Date().toISOString() };
        return send(res, 200, stateBody());
      }
      const st = (S.roster || []).find((x) => x.id === body.student_id);
      if (!st) return send(res, 404, { error: "unknown_student" });
      if (body.pin !== STUDENT_PIN) {
        S.studentPins[st.id] = (S.studentPins[st.id] || 0) + 1;
        return send(res, 403, { error: "pin_wrong", attempts_left: Math.max(0, 5 - S.studentPins[st.id]) });
      }
      S.lab = { student_id: st.id, name: st.name, guest: false, started_at: new Date().toISOString() };
      return send(res, 200, stateBody());
    }
    case "POST /v1/lab/signout":
      if (S.ownership !== "school_lab") return send(res, 409, { error: "not_lab" });
      S.lab = null;
      return send(res, 200, stateBody());
    case "POST /v1/parent/pin":
      if (S.ownership !== "school_issued") return send(res, 409, { error: "not_school_issued" });
      S.pin = body.new_pin;
      return send(res, 200, stateBody());
    default:
      return send(res, 404, { error: "not_found" });
  }
  return send(res, 404, { error: "not_found" });
}

// A drawn face for students with a photo (the real one is a JPEG from the school).
function photoSvg(id) {
  const tones = { "s-01": ["#C98E6A", "#2B1D14"], "s-04": ["#B97B57", "#1A1310"], "s-08": ["#D2A07C", "#3A2418"] };
  const [skin, hair] = tones[id] || ["#C69070", "#222"];
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 96 96"><rect width="96" height="96" fill="#DDE6F5"/>` +
    `<circle cx="48" cy="40" r="20" fill="${skin}"/><path d="M27 38c0-15 9-22 21-22s21 7 21 22c-5-7-12-10-21-10s-16 3-21 10z" fill="${hair}"/>` +
    `<path d="M14 96c2-20 16-30 34-30s32 10 34 30z" fill="#1446A0"/></svg>`;
}

// ---------- khoj-web /api/system/* ----------
async function systemRoute(req, res, p) {
  const body = req.method === "POST" ? await readBody(req) : {};
  S.log.push({ method: req.method, path: "/api/system" + p, body: p === "/wifi/connect" ? { ...body, password: body && body.password ? "***" : "" } : body });
  if (S.joining && Date.now() >= S.joining.at) {
    const j = S.joining; S.joining = null;
    if (j.ok) S.net = { state: "connected", kind: "wifi", ssid: j.ssid, strength: j.strength };
    else S.net = { state: "disconnected", kind: null, ssid: null, strength: null };
  }
  if (req.method === "GET" && p === "/status")
    return send(res, 200, { network: S.net, battery: null, volume: null, power: { can_poweroff: true, can_reboot: true } });
  if (req.method === "GET" && p === "/wifi")
    return send(res, 200, { available: S.wifiAvailable, networks: S.wifiAvailable
      ? S.wifi.map((w) => ({ ...w, active: S.net.kind === "wifi" && S.net.ssid === w.ssid && S.net.state !== "connecting" })) : [] });
  if (req.method === "POST" && p === "/wifi/connect") {
    const w = S.wifi.find((x) => x.ssid === body.ssid);
    if (!w) return send(res, 404, { error: "not_found" });
    const ok = !w.secure || S.wifiPasswords[w.ssid] === body.password;
    S.net = { state: "connecting", kind: "wifi", ssid: w.ssid, strength: w.strength };
    S.joining = { at: Date.now() + 600, ok, ssid: w.ssid, strength: w.strength };
    return send(res, 202, { state: "connecting" });
  }
  return send(res, 404, { error: "not_found" });
}

async function mockRoute(req, res, p) {
  if (p === "/__mock/reset" && req.method === "POST") { reset((await readBody(req)) || {}); return send(res, 200, { ok: true }); }
  if (p === "/__mock/approve" && req.method === "POST") {
    if (S.link) { S.link.state = "linked"; Object.assign(S, { linked: true, dashboard_url: S.link.url }); }
    return send(res, 200, { ok: true });
  }
  // The parent sets a new PIN on the dashboard: policyd gets the signed set_pin command.
  if (p === "/__mock/set-pin" && req.method === "POST") {
    const b = (await readBody(req)) || {};
    Object.assign(S, { pin: b.pin || S.pin, wrong: 0, lockedUntil: 0, pin_reset: S.pin_reset && { ...S.pin_reset, state: "done" } });
    return send(res, 200, { ok: true });
  }
  if (p === "/__mock/fail-link" && req.method === "POST") { if (S.link) S.link.state = "error"; return send(res, 200, { ok: true }); }
  if (p === "/__mock/set" && req.method === "POST") { Object.assign(S, (await readBody(req)) || {}); return send(res, 200, { ok: true }); }
  if (p === "/__mock/approve-pair" && req.method === "POST") {
    if (S.pair) enrolAs(S.pair.ownership, S.pair.url, "Sunrise Public School");
    return send(res, 200, { ok: true });
  }
  if (p === "/__mock/state") return send(res, 200, { ...S, log: undefined });
  if (p === "/__mock/log") return send(res, 200, S.log);
  return send(res, 404, { error: "not_found" });
}

const HOME_STUB = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Khoj home</title></head><body><main><h1>Khoj home (test stub)</h1></main></body></html>`;

function staticRoute(req, res, p) {
  if (p === "/") { res.writeHead(200, { "Content-Type": MIME[".html"] }); return res.end(HOME_STUB); }
  if (p === "/blocked") p = "/blocked/";
  // As khoj-web: without the classroom component its hook is an empty module.
  if (p === "/reader-mode/theme.js") { res.writeHead(200, { "Content-Type": MIME[".js"] }); return res.end("export {};\n"); }
  if (p === "/classroom/hook.js") { res.writeHead(200, { "Content-Type": MIME[".js"] }); return res.end("export {};\n"); }
  if (p.endsWith("/")) p += "index.html";
  const file = path.normalize(path.join(WWW, p));
  if (!file.startsWith(WWW + path.sep)) { res.writeHead(403); return res.end(); }
  fs.readFile(file, (err, data) => {
    if (err) { res.writeHead(404, { "Content-Type": "text/plain" }); return res.end("not found"); }
    res.writeHead(200, { "Content-Type": MIME[path.extname(file)] || "application/octet-stream", "Cache-Control": "no-store" });
    res.end(data);
  });
}

http.createServer((req, res) => {
  const u = new URL(req.url, "http://127.0.0.1");
  const p = decodeURIComponent(u.pathname);
  if (p === "/api/policyd/v1/lab/photo") {
    const st = (S.roster || []).find((x) => x.id === u.searchParams.get("id") && x.has_photo);
    if (!st) return send(res, 404, { error: "not_found" });
    res.writeHead(200, { "Content-Type": "image/svg+xml", "Cache-Control": "no-store" });
    return res.end(photoSvg(st.id));
  }
  if (p.startsWith("/api/policyd/")) return apiRoute(req, res, p.slice("/api/policyd".length));
  if (p.startsWith("/api/system/")) return systemRoute(req, res, p.slice("/api/system".length));
  if (p.startsWith("/__mock/")) return mockRoute(req, res, p);
  // khoj-tts (through khoj-web): setup asks for the better voice of the language picked.
  if (p === "/api/tts/v1/voices/install" && req.method === "POST") { res.writeHead(202, { "Content-Type": "application/json" }); return res.end('{"id":"voice","state":"queued"}'); }
  return staticRoute(req, res, p);
}).listen(PORT, "127.0.0.1", () => console.log(`mock policyd + static on http://127.0.0.1:${PORT}`));
