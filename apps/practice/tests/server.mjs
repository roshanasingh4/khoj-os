// A stand-in for khoj-web in CI: serves an installed www folder (shared/ and practice/) with khoj-web's security
// headers, and fakes the policyd and system APIs the page uses. Usage: node server.mjs <www dir> <port>
import { createServer } from 'node:http';
import { readFile, stat } from 'node:fs/promises';
import { join, normalize, extname } from 'node:path';

const root = process.argv[2], port = Number(process.argv[3] || 8730);
export const PIN = '4826';
const TYPES = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript; charset=utf-8', '.mjs': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8', '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2' };
const CSP = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; " +
  "img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self' data: blob:; worker-src 'self' blob:; " +
  "media-src 'self' blob:; frame-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'";
const daily = [];
const impact = [];   // what the app handed to the fake fleet agent: { agent, body }

function headers(res, type) {
  res.setHeader('Content-Security-Policy', CSP);
  res.setHeader('X-Content-Type-Options', 'nosniff');
  res.setHeader('Cross-Origin-Opener-Policy', 'same-origin');
  res.setHeader('Cross-Origin-Embedder-Policy', 'require-corp');
  res.setHeader('Cross-Origin-Resource-Policy', 'same-origin');
  if (type) res.setHeader('Content-Type', type);
}
const json = (res, code, body) => { headers(res, 'application/json'); res.writeHead(code); res.end(body === undefined ? '' : JSON.stringify(body)); };
const body = req => new Promise(r => { let b = ''; req.on('data', c => { b += c; }); req.on('end', () => { try { r(JSON.parse(b || '{}')); } catch { r(null); } }); });

createServer(async (req, res) => {
  const url = new URL(req.url, 'http://x'), p = url.pathname;
  if (p === '/api/policyd/v1/state') return json(res, 200, { onboarded: true, now_allowed: true, language: 'en', minutes_left: 90 });
  if (p.startsWith('/api/system/')) return json(res, 200, { battery: null, network: { state: 'off' }, volume: null });
  if (p === '/api/policyd/v1/pin/check' && req.method === 'POST') {
    const b = await body(req);
    return b?.guardian_pin === PIN ? json(res, 204) : json(res, 403, { error: 'pin_wrong', attempts_left: 4 });
  }
  if (p === '/api/policyd/v1/practice/daily' && req.method === 'POST') {
    const b = await body(req);
    const ok = b && Array.isArray(b.days) && Object.keys(b).length === 1 &&
      b.days.every(d => Object.keys(d).sort().join() === 'date,minutes,skills_mastered');
    if (!ok) return json(res, 400, { error: 'bad_request' });
    daily.push(b);
    return json(res, 204);
  }
  if (p === '/__test/daily') return json(res, 200, daily);
  // A fake fleet agent (the app's agent URL is pointed here in test mode): /__agent opted in, /__agent-off not.
  const ag = p.match(/^\/(__agent|__agent-off)(\/v1\/impact(?:\/practice)?)$/);
  if (ag && ag[2] === '/v1/impact' && req.method === 'GET') return json(res, 200, { opt_in: ag[1] === '__agent', school: 'TEST01' });
  if (ag && ag[2] === '/v1/impact/practice' && req.method === 'POST') {
    const b = await body(req);
    const keys = (o, want) => o && typeof o === 'object' && Object.keys(o).join() === want;
    const ok = keys(b, 'days') && Array.isArray(b.days) && b.days.length <= 31 && b.days.every(d => keys(d, 'date,practice,checkpoints') &&
      d.practice.every(x => keys(x, 'grade,profiles,active,minutes,items,mastered')) &&
      d.checkpoints.every(x => keys(x, 'grade,area,baseline,level,count')));
    if (!ok) return json(res, 400, { error: 'bad_request' });
    impact.push({ agent: ag[1], body: b });
    return json(res, 204);
  }
  if (p === '/__test/impact') return json(res, 200, impact);
  if (p.startsWith('/api/')) return json(res, 404, { error: 'not_found' });
  if (p === '/practice') { res.writeHead(301, { Location: '/practice/' }); return res.end(); }
  let file = normalize(join(root, decodeURIComponent(p)));
  if (!file.startsWith(normalize(root))) return json(res, 403, { error: 'forbidden' });
  try {
    if ((await stat(file)).isDirectory()) file = join(file, 'index.html');
    const data = await readFile(file);
    headers(res, TYPES[extname(file)] || 'application/octet-stream');
    res.writeHead(200);
    res.end(data);
  } catch { json(res, 404, { error: 'not_found' }); }
}).listen(port, '127.0.0.1', () => console.log(`serving ${root} on http://127.0.0.1:${port}/`));
