// Test server for the welcome tour, shaped like khoj-web (docs/contracts.md): the same Content-Security-Policy and
// isolation headers, /shared/ from web/www/shared, the tour at /tour/, a home page at /, a mock khoj-policyd state
// at /api/policyd/v1/state and a mock read-aloud proxy at /api/tts/v1/speak that answers with a short WAV.
// Test-only switches: GET /__mock/tts?mode=on|off (and the count of speech requests).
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

const HOME = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Khoj</title><link rel="stylesheet" href="/shared/khoj-os.css"></head>
<body><main class="k-screen"><div class="k-page"><h1 class="k-h1" data-testid="home">Home</h1></div></main></body></html>`;

http.createServer((req, res) => {
  const u = new URL(req.url, `http://${req.headers.host}`);
  const p = u.pathname;
  if (p === "/__mock/tts") {
    if (u.searchParams.get("mode")) { ttsMode = u.searchParams.get("mode"); ttsCount = 0; }
    return json(res, 200, { mode: ttsMode, count: ttsCount });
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
  if (p === "/") { res.writeHead(200, headers({ "Content-Type": "text/html; charset=utf-8" })); res.end(HOME); return; }
  if (p.startsWith("/shared/")) return serveFile(res, SHARED, p.slice("/shared/".length));
  if (p === "/tour") { res.writeHead(301, headers({ Location: "/tour/" + u.search })); res.end(); return; }
  if (p.startsWith("/tour/")) return serveFile(res, TOUR, p.slice("/tour/".length));
  res.writeHead(404, headers()); res.end("not found");
}).listen(PORT, "127.0.0.1", () => console.log(`welcome tour test server on http://127.0.0.1:${PORT}/`));
