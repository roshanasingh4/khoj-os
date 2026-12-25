// Test server for the welcome tour, shaped like khoj-web (docs/contracts.md): the same Content-Security-Policy and
// isolation headers, /shared/ from web/www/shared, the tour at /tour/, a home page at /, a mock khoj-policyd state
// at /api/policyd/v1/state and a mock read-aloud proxy at /api/tts/v1/speak that answers with a short WAV.
// Also: /api/apps (the launcher list), /api/books/status, a stub of the real home, Books and the reader (/, /books/,
// /books/page) for the docked "Find a chapter", and the classroom agent's tour sync (/api/classroom/*).
// Test-only switches: GET /__mock/tts?mode=on|off (and the count of speech requests),
// GET /__mock/books?have=0|1, GET /__mock/class?stop=<id>|none&seats=<n> (and the reports received).
"use strict";

const http = require("http");
const fs = require("fs");
const path = require("path");

const PORT = Number(process.env.PORT || 8730);
const ROOT = path.resolve(__dirname, "..", "..", "..");
const SHARED = path.join(ROOT, "web", "www", "shared");
const TOUR = path.join(ROOT, "apps", "welcome-tour", "www");

const CSP = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; " +
  "img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self' data: blob:; worker-src 'self' blob:; " +
  "media-src 'self' blob:; frame-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'";
const MIME = { ".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8", ".svg": "image/svg+xml", ".json": "application/json", ".png": "image/png" };

let ttsMode = "on";
let ttsCount = 0;
let haveBooks = false;
let classTour = null;          // { stop, started } as the teacher computer would set it
let classSeats = 0;
const classReports = [];

function headers(extra = {}) {
  return {
    "Content-Security-Policy": CSP, "X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer",
    "Cross-Origin-Opener-Policy": "same-origin", "Cross-Origin-Embedder-Policy": "require-corp",
    "Cross-Origin-Resource-Policy": "same-origin", "Cache-Control": "no-store", ...extra,
  };
}
function json(res, status, body) { res.writeHead(status, headers({ "Content-Type": "application/json" })); res.end(JSON.stringify(body)); }

// 0.25 s of a quiet 440 Hz tone, 16-bit mono 22,050 Hz, like khoj-tts.
function wav() {
  const rate = 22050, n = Math.floor(rate * 0.25);
  const b = Buffer.alloc(44 + n * 2);
  b.write("RIFF", 0); b.writeUInt32LE(36 + n * 2, 4); b.write("WAVE", 8); b.write("fmt ", 12);
  b.writeUInt32LE(16, 16); b.writeUInt16LE(1, 20); b.writeUInt16LE(1, 22); b.writeUInt32LE(rate, 24);
  b.writeUInt32LE(rate * 2, 28); b.writeUInt16LE(2, 32); b.writeUInt16LE(16, 34); b.write("data", 36); b.writeUInt32LE(n * 2, 40);
  for (let i = 0; i < n; i++) b.writeInt16LE(Math.round(Math.sin((2 * Math.PI * 440 * i) / rate) * 800), 44 + i * 2);
  return b;
}
const WAV = wav();

function serveFile(res, base, rel) {
  const p = path.normalize(path.join(base, rel));
  if (!p.startsWith(base)) { res.writeHead(404, headers()); res.end(); return; }
  let file = p;
  try { if (fs.statSync(file).isDirectory()) file = path.join(file, "index.html"); } catch (_) { res.writeHead(404, headers()); res.end("not found"); return; }
  fs.readFile(file, (err, data) => {
    if (err) { res.writeHead(404, headers()); res.end("not found"); return; }
    res.writeHead(200, headers({ "Content-Type": MIME[path.extname(file)] || "application/octet-stream" }));
    res.end(data);
  });
}

// Stubs shaped like khoj-web's shell: the same link and button the tour looks for (docs/contracts.md).
const page = (title, body) => `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>${title}</title><link rel="stylesheet" href="/shared/khoj-os.css"></head>
<body><main class="k-screen"><div class="k-page">${body}</div></main></body></html>`;
const HOME = page("Khoj", `<h1 class="k-h1" data-testid="home">Home</h1><p><a class="tile tile--main" href="/books/" data-route style="display:inline-block;padding:2rem 3rem;border:1px solid #888;border-radius:16px">Books</a></p>`);
const BOOKS = page("Books", `<h1 class="k-h1">Class 7 Science</h1><ol class="bk-chapters"><li><a class="bk-chapter" href="/books/page?file=gesc101&p=1&book=sci" style="display:block;padding:1rem;font-size:1.25rem">1. Nutrition in Plants</a></li><li><a class="bk-chapter" href="/books/page?file=gesc102&p=1&book=sci" style="display:block;padding:1rem;font-size:1.25rem">2. Nutrition in Animals</a></li></ol>`);
const READER = page("Reader", `<div class="rd"><div class="rd-bar"><button class="k-btn" id="rd-back" type="button" style="min-height:48px">Back</button></div>
<div class="rd-page" style="height:4000px;background:linear-gradient(#fff,#eef)"><h2>Nutrition in Plants</h2><p>All living organisms need food.</p></div></div>
<script src="/__stub/reader.js"></script>`);
const READER_JS = `document.getElementById('rd-back').addEventListener('click', () => { location.href = '/books/'; });`;

http.createServer((req, res) => {
  const u = new URL(req.url, `http://${req.headers.host}`);
  const p = u.pathname;
  if (p === "/__mock/tts") {
    if (u.searchParams.get("mode")) { ttsMode = u.searchParams.get("mode"); ttsCount = 0; }
    return json(res, 200, { mode: ttsMode, count: ttsCount });
  }
  if (p === "/__mock/books") { haveBooks = u.searchParams.get("have") === "1"; return json(res, 200, { have: haveBooks }); }
  if (p === "/__mock/class") {
    const st = u.searchParams.get("stop");
    if (st) classTour = st === "none" ? null : { stop: st, started: Date.now() };
    if (u.searchParams.get("seats")) classSeats = Number(u.searchParams.get("seats"));
    if (u.searchParams.get("reset")) classReports.length = 0;
    return json(res, 200, { tour: classTour, reports: classReports });
  }
  if (p === "/__stub/reader.js") { res.writeHead(200, headers({ "Content-Type": "text/javascript" })); res.end(READER_JS); return; }
  if (p === "/api/apps") {
    return json(res, 200, { apps: [
      { id: "khoj-practice", url: "/practice/", icon: "practice", name: { en: "Practice", hi: "अभ्यास" }, category: "learn", offline: true },
      { id: "khoj-welcome-tour", url: "/tour/", icon: "help", name: { en: "Welcome tour", hi: "स्वागत टूर" }, category: "help", offline: true },
      { id: "khoj-skills", url: "http://127.0.0.1:8741/", icon: "typing", name: { en: "Typing", hi: "टाइपिंग" }, category: "skills", offline: true },
    ] });
  }
  if (p === "/api/books/status") {
    return json(res, 200, { classes: haveBooks ? [{ class: 7, downloaded: 4, indexed: 4 }] : [{ class: 7, downloaded: 0, indexed: 0 }] });
  }
  if (p === "/api/classroom/state") return json(res, 200, { lock: null, show: null, quiz: null, tour: classTour });
  if (p === "/api/classroom/tour" && req.method === "POST") {
    let body = "";
    req.on("data", c => { body += c; });
    req.on("end", () => { try { const j = JSON.parse(body); classReports.push({ stop: String(j.stop), event: String(j.event) }); } catch (_) { /* ignore */ } json(res, 204, {}); });
    return;
  }
  if (p === "/api/classroom/teacher/tour") {
    if (req.method === "POST") { req.resume(); req.on("end", () => json(res, 200, { ok: true })); return; }
    const stops = {};
    for (const r of classReports) { stops[r.stop] ||= { done: 0, help: 0 }; if (r.event === "done") stops[r.stop].done++; if (r.event === "help") stops[r.stop].help++; }
    return json(res, 200, { seats: classSeats, stops });
  }
  if (p === "/api/policyd/v1/state") {
    return json(res, 200, {
      onboarded: true, mode: "home", language: "en", linked: false, dashboard_url: null, device_id: "test-device-0001",
      device_name: "Test PC", now_allowed: true, next_change: null, time_left_minutes: 80, used_minutes_today: 40,
      blocked_reason: null, shutdown_at: null, server_name: null,
      policy: { version: 1, install_allowed: false, run_hours: [], daily_limit_minutes: 120, allowed_apps: ["khoj-browser", "khoj-books", "khoj-tutor"], blocked_sites: [], allowed_sites_only: false, safe_search: true, exam_mode: false },
    });
  }
  if (p === "/api/tts/v1/speak") {
    if (req.method !== "POST") return json(res, 405, { error: "bad_request" });
    let body = "";
    req.on("data", c => { body += c; });
    req.on("end", () => {
      let ok = false;
      try { const j = JSON.parse(body); ok = typeof j.text === "string" && j.text.length > 0 && ["en", "hi", "auto"].includes(j.lang); } catch (_) { ok = false; }
      if (ttsMode !== "on") return json(res, 404, { error: "not_found" });
      if (!ok) return json(res, 400, { error: "bad_request" });
      ttsCount++;
      res.writeHead(200, headers({ "Content-Type": "audio/wav", "X-Khoj-Voice": "test", "X-Khoj-Audio-Seconds": "0.25" }));
      res.end(WAV);
    });
    return;
  }
  if (p.startsWith("/api/")) return json(res, 404, { error: "not_found" });
  const html = b => { res.writeHead(200, headers({ "Content-Type": "text/html; charset=utf-8" })); res.end(b); };
  if (p === "/") return html(HOME);
  if (p === "/books/" || p === "/books") return html(BOOKS);
  if (p === "/books/page") return html(READER);
  if (p.startsWith("/shared/")) return serveFile(res, SHARED, p.slice("/shared/".length));
  if (p === "/tour") { res.writeHead(301, headers({ Location: "/tour/" + u.search })); res.end(); return; }
  if (p.startsWith("/tour/")) return serveFile(res, TOUR, p.slice("/tour/".length));
  res.writeHead(404, headers()); res.end("not found");
}).listen(PORT, "127.0.0.1", () => console.log(`welcome tour test server on http://127.0.0.1:${PORT}/`));
