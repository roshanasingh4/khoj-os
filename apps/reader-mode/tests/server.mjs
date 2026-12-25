// Test server for the reading layer. Stands in for khoj-web on http://127.0.0.1:8730 with the same security headers
// (CSP without inline scripts, COOP and COEP), serves the real design system from web/www/shared, and mocks the
// local TTS service at /api/tts/ with silent audio and exact timing marks. A second port (8791) serves a plain
// "other website" page with a strict CSP, for the contrast extension.
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { words, syllables } from '../www/lib/segment.js';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const APP = path.resolve(HERE, '..');
const REPO = path.resolve(APP, '../..');
const GLOSSARY = process.env.GLOSSARY === 'real' ? path.join(APP, 'www/glossary') : path.join(HERE, 'fixtures/glossary');

const ROUTES = [
  ['/reader-mode/glossary/', GLOSSARY],
  ['/reader-mode/', path.join(APP, 'www')],
  ['/shared/', path.join(REPO, 'web/www/shared')],
  ['/test/', path.join(HERE, 'site')],
  ['/fixtures/', path.join(HERE, 'fixtures')],
  ['/gen/', path.join(HERE, '.work')],
  ['/vendor/pdfjs/', path.join(HERE, 'node_modules/pdfjs-dist/build')],
  ['/vendor/pdfjs-cmaps/', path.join(HERE, 'node_modules/pdfjs-dist/cmaps')],
];
const TYPES = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript', '.mjs': 'text/javascript', '.css': 'text/css',
  '.json': 'application/json', '.svg': 'image/svg+xml', '.wasm': 'application/wasm', '.data': 'application/octet-stream',
  '.pdf': 'application/pdf', '.png': 'image/png', '.txt': 'text/plain; charset=utf-8', '.xml': 'text/xml', '.crx': 'application/x-chrome-extension',
  '.bcmap': 'application/octet-stream' };
const CSP = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; " +
  "img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self' data: blob:; worker-src 'self' blob:; media-src 'self' blob:; " +
  "object-src 'none'; base-uri 'none'; frame-ancestors 'self'";

// Test control: POST /test-control { tts: 'words'|'syllables'|'v1'|'off', wordMs, extId, better }
//   better: X-Khoj-Better-Voice-State to send with /v1/speak (queued, downloading, failed, ...)
//   words, syllables: JSON with exact timing marks (the "marks" extension proposed to lang/ in docs/contracts.md)
//   v1: plain audio/wav as khoj-tts v1 sends it; each word is a tone burst, with a long pause after punctuation
const ctl = { tts: 'words', wordMs: 380, extId: null, better: null, requests: [] };

function wav(ms, rate = 8000) {
  const n = Math.round(ms / 1000 * rate), buf = Buffer.alloc(44 + n * 2);
  buf.write('RIFF', 0); buf.writeUInt32LE(36 + n * 2, 4); buf.write('WAVE', 8); buf.write('fmt ', 12);
  buf.writeUInt32LE(16, 16); buf.writeUInt16LE(1, 20); buf.writeUInt16LE(1, 22); buf.writeUInt32LE(rate, 24);
  buf.writeUInt32LE(rate * 2, 28); buf.writeUInt16LE(2, 32); buf.writeUInt16LE(16, 34); buf.write('data', 36); buf.writeUInt32LE(n * 2, 40);
  // a quiet 220 Hz tone, so the audio is not pure silence
  for (let i = 0; i < n; i++) buf.writeInt16LE(Math.round(600 * Math.sin(2 * Math.PI * 220 * i / rate)), 44 + i * 2);
  return buf;
}

// khoj-tts v1: audio only. Returns the WAV and the true word start times, for the tests to compare against.
export function speakV1(text, wordMs = 260, rate = 22050) {
  const ws = words(text), parts = [], truth = [];
  let at = 150;
  const tone = ms => { const n = Math.round(ms / 1000 * rate); const a = new Int16Array(n); for (let i = 0; i < n; i++) a[i] = Math.round(9000 * Math.sin(2 * Math.PI * 180 * i / rate)); return a; };
  const gap = ms => new Int16Array(Math.round(ms / 1000 * rate));
  parts.push(gap(150));
  ws.forEach((w, i) => {
    truth.push({ start: w.start, end: w.end, ms: at });
    const d = wordMs * Math.max(1, Math.min(2.5, w.text.length / 5));
    parts.push(tone(d)); at += d;
    const after = text.slice(w.end, ws[i + 1]?.start ?? text.length);
    const g = /[.?!।]/.test(after) ? 420 : /[,;:]/.test(after) ? 240 : 40;
    parts.push(gap(g)); at += g;
  });
  const n = parts.reduce((m, a) => m + a.length, 0), buf = Buffer.alloc(44 + n * 2);
  buf.write('RIFF', 0); buf.writeUInt32LE(36 + n * 2, 4); buf.write('WAVE', 8); buf.write('fmt ', 12);
  buf.writeUInt32LE(16, 16); buf.writeUInt16LE(1, 20); buf.writeUInt16LE(1, 22); buf.writeUInt32LE(rate, 24);
  buf.writeUInt32LE(rate * 2, 28); buf.writeUInt16LE(2, 32); buf.writeUInt16LE(16, 34); buf.write('data', 36); buf.writeUInt32LE(n * 2, 40);
  let o = 44;
  for (const a of parts) for (const v of a) { buf.writeInt16LE(v, o); o += 2; }
  return { wav: buf, truth, seconds: n / rate };
}

function speak(body) {
  const { text = '', lang = 'en', marks: want = 'word' } = body;
  const ws = words(text);
  const marks = [];
  let at = 120;
  for (const w of ws) {
    const dur = ctl.wordMs * Math.max(1, Math.min(3, w.text.length / 5));
    if (ctl.tts === 'syllables' && want === 'syllable' && lang === 'hi') {
      const syl = syllables(w.text, w.start);
      // Marks that land one code unit inside a cluster, as a sloppy engine might send; the reader must snap them.
      syl.forEach((s, k) => marks.push({ type: 'syllable', start: s.start + (s.end - s.start > 1 ? 1 : 0), end: s.end, ms: Math.round(at + k * dur / syl.length) }));
    } else marks.push({ type: 'word', start: w.start, end: w.end, ms: Math.round(at) });
    at += dur;
  }
  const duration = Math.round(at + 150);
  return { audio: wav(duration).toString('base64'), mime: 'audio/wav', duration_ms: duration, marks };
}

function send(res, code, body, type = 'application/json') {
  res.writeHead(code, { 'Content-Type': type, 'Cache-Control': 'no-store' });
  res.end(typeof body === 'string' || Buffer.isBuffer(body) ? body : JSON.stringify(body));
}

function readBody(req) {
  return new Promise(resolve => { let d = ''; req.on('data', c => { d += c; }); req.on('end', () => { try { resolve(JSON.parse(d || '{}')); } catch { resolve({}); } }); });
}

function serveFile(res, file, headers = {}) {
  fs.stat(file, (err, st) => {
    if (err || !st.isFile()) { send(res, 404, { error: 'not_found' }); return; }
    res.writeHead(200, { 'Content-Type': TYPES[path.extname(file)] || 'application/octet-stream', 'Content-Length': st.size, 'Cache-Control': 'no-store', ...headers });
    fs.createReadStream(file).pipe(res);
  });
}

const khoj = http.createServer(async (req, res) => {
  const url = new URL(req.url, 'http://127.0.0.1');
  const p = decodeURIComponent(url.pathname);
  res.setHeader('Content-Security-Policy', CSP);
  res.setHeader('Cross-Origin-Opener-Policy', 'same-origin');
  res.setHeader('Cross-Origin-Embedder-Policy', 'require-corp');
  res.setHeader('Cross-Origin-Resource-Policy', 'same-origin');
  res.setHeader('X-Content-Type-Options', 'nosniff');

  if (p === '/test-control' && req.method === 'POST') { Object.assign(ctl, await readBody(req)); send(res, 200, ctl); return; }
  if (p === '/test-control') { send(res, 200, ctl); return; }
  if (p === '/api/tts/v1/status') {
    if (ctl.tts === 'off') { send(res, 503, { error: 'unavailable' }); return; }
    const st = { version: '1', languages: ['en', 'hi'], max_text: 5000,
      voices: [{ id: 'mock-hi', lang: 'hi', default: true, loaded: true }, { id: 'mock-en', lang: 'en', default: false, loaded: true }] };
    if (ctl.tts !== 'v1') st.marks = ['word', 'syllable'];
    send(res, 200, st);
    return;
  }
  if (p === '/api/tts/v1/speak' && req.method === 'POST') {
    if (ctl.tts === 'off') { send(res, 503, { error: 'unavailable' }); return; }
    const body = await readBody(req);
    ctl.requests.push({ lang: body.lang, marks: body.marks, chars: (body.text || '').length });
    if (ctl.better) { res.setHeader('X-Khoj-Better-Voice', 'mock-better'); res.setHeader('X-Khoj-Better-Voice-State', ctl.better); }
    if (ctl.tts === 'v1') {
      const { wav: w, truth, seconds } = speakV1(body.text || '');
      (ctl.truths ||= []).push(truth);
      res.writeHead(200, { 'Content-Type': 'audio/wav', 'X-Khoj-Voice': 'mock', 'X-Khoj-Audio-Seconds': seconds.toFixed(3), 'Cache-Control': 'no-store' });
      res.end(w);
      return;
    }
    send(res, 200, speak(body));
    return;
  }
  if (p.startsWith('/api/')) { send(res, 503, { error: 'unavailable' }); return; }
  if (p === '/reader-mode/ext/id.json' && ctl.extId) { send(res, 200, { id: ctl.extId }); return; }
  if (p === '/' || p === '/favicon.ico') { send(res, 404, { error: 'not_found' }); return; }
  for (const [prefix, dir] of ROUTES) {
    if (!p.startsWith(prefix)) continue;
    const file = path.join(dir, p.slice(prefix.length));
    if (!file.startsWith(dir)) { send(res, 403, { error: 'denied' }); return; }
    serveFile(res, file);
    return;
  }
  send(res, 404, { error: 'not_found' });
});

// "Another website": no scripts allowed and only its own styles, like a strict real site.
const other = http.createServer((req, res) => {
  const p = new URL(req.url, 'http://localhost').pathname;
  res.setHeader('Content-Security-Policy', "default-src 'none'; style-src 'self'; img-src 'self' data:");
  if (p === '/' || p === '/generic.html') { serveFile(res, path.join(HERE, 'site/generic.html')); return; }
  if (p === '/generic.css') { serveFile(res, path.join(HERE, 'site/generic.css')); return; }
  send(res, 404, 'not found', 'text/plain');
});

khoj.listen(8730, '127.0.0.1', () => console.log('reader-mode test server on http://127.0.0.1:8730'));
other.listen(8791, '127.0.0.1');
