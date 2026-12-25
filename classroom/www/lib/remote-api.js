// The teacher phone's session with khoj-classroom-teacher (see internal/proto for the scheme).
import { sha256, hmac, utf8, hex, unhex } from './sha256.js';

const KEY = 'khoj.classroom.remote';

export function session() {
  try { const s = JSON.parse(localStorage.getItem(KEY)); return s && s.sid && s.key ? s : null; } catch { return null; }
}

export function forget() { localStorage.removeItem(KEY); }

/** If the page was opened from the teacher screen's QR code (#c=sid.secret), make this phone the remote. */
export async function claimFromHash() {
  const m = /^#c=([0-9a-f]+)\.([0-9a-f]+)$/.exec(location.hash);
  if (!m) return null;
  history.replaceState(null, '', location.pathname + location.search);
  const [, sid, secretHex] = m;
  const secret = utf8(secretHex);
  const p = crypto.getRandomValues(new Uint8Array(16));
  const pad = hmac(secret, utf8('wrap|' + sid)).slice(0, 16);
  const wrapped = p.map((b, i) => b ^ pad[i]);
  const wh = hex(wrapped);
  const mac = hex(hmac(secret, utf8(`claim|${sid}|${wh}`)));
  const res = await fetch('/classroom/api/remote/claim', {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, cache: 'no-store',
    body: JSON.stringify({ sid, wrapped: wh, mac }),
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw Object.assign(new Error(data.error || 'claim'), { status: res.status, code: data.error });
  localStorage.setItem(KEY, JSON.stringify({ sid, key: hex(p), ctr: Date.now() }));
  return data;
}

function sign(method, path, bodyStr) {
  const s = session();
  if (!s) throw Object.assign(new Error('unauthorized'), { status: 401, code: 'unauthorized' });
  const ctr = Math.max((s.ctr || 0) + 1, Date.now());
  s.ctr = ctr;
  localStorage.setItem(KEY, JSON.stringify(s));
  const msg = `${method}\n${path}\n${s.sid}\n${ctr}\n${hex(sha256(utf8(bodyStr)))}`;
  return { 'X-Khoj-Sid': s.sid, 'X-Khoj-Ctr': String(ctr), 'X-Khoj-Mac': hex(hmac(unhex(s.key), utf8(msg))) };
}

async function raw(method, path, body, timeout = 10000) {
  const bodyStr = body === undefined ? '' : JSON.stringify(body);
  const headers = sign(method, path, bodyStr);
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  const ctl = new AbortController();
  const timer = setTimeout(() => ctl.abort(), timeout);
  try {
    const res = await fetch(path, { method, headers, body: body === undefined ? undefined : bodyStr, cache: 'no-store', signal: ctl.signal });
    if (!res.ok) {
      const data = await res.json().catch(() => ({}));
      throw Object.assign(new Error(data.error || res.statusText), { status: res.status, code: data.error, field: data.field });
    }
    return res;
  } finally { clearTimeout(timer); }
}

/** A signed JSON call: call('GET', '/classroom/api/remote/overview') or call('POST', '/classroom/api/remote/lock', {...}). */
export async function call(method, path, body) {
  const res = await raw(method, path, body);
  return res.json();
}

/** Download a signed file (the register or summary CSV). */
export async function download(path, fallbackName) {
  const res = await raw('GET', path);
  const blob = await res.blob();
  const cd = res.headers.get('Content-Disposition') || '';
  const name = /filename="([^"]+)"/.exec(cd)?.[1] || fallbackName;
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = name;
  document.body.append(a);
  a.click();
  setTimeout(() => { URL.revokeObjectURL(a.href); a.remove(); }, 1000);
  return name;
}
