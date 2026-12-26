// System notices in the kiosk (docs/contracts.md, "Lab mode, notices and recovery"). Root services such as lab/ put
// one JSON file per notice in /run/khoj-notify/; khoj-web lists them at GET /api/system/notifications. Every 2 seconds
// the shell asks, and shows each notice once per id and created, as a toast in the student's language (the file's own
// text, then the language's fallback, then English). timeout_ms 0 keeps it up until the file is removed; any notice
// is taken away when its file goes. In the desktop session khoj-shell shows them itself (desktop/shell/sysnotice.c).
import { toast, getLang, onLang, session } from '/shared/khoj-os.js';
import { chain } from '/shared/i18n/i18n.js';

const POLL_MS = 2000;
const shown = new Map(); // id -> { key, remove, el, notice }

function pick(texts) {
  if (!texts || typeof texts !== 'object') return null;
  for (const l of chain(getLang(), localStorage.getItem('khoj.fallback') || undefined)) {
    if (typeof texts[l] === 'string' && texts[l].trim()) return { text: texts[l], lang: l };
  }
  // No text in any of those: whatever the file has, rather than nothing.
  const [l, text] = Object.entries(texts).find(([, v]) => typeof v === 'string' && v.trim()) || [];
  return text ? { text, lang: l } : null;
}

// Put the notice's text into its toast, in the chosen language, with lang set so the right Noto font is used.
function fill(el, n) {
  const title = pick(n.title);
  const body = pick(n.body);
  const t = el.querySelector('.k-toast-title');
  if (t && title) { t.textContent = title.text; t.lang = title.lang; }
  let b = el.querySelector('.k-toast-body');
  if (body) {
    if (!b && t) { b = document.createElement('p'); b.className = 'k-toast-body'; t.after(b); }
    if (b) { b.textContent = body.text; b.lang = body.lang; }
  } else b?.remove();
}

function show(n) {
  const title = pick(n.title);
  if (!title) return null;
  const body = pick(n.body);
  const alert = n.kind === 'warn' || n.kind === 'error';
  const remove = toast({ kind: alert ? n.kind : 'info', iconName: alert ? 'alert' : 'bell', title: title.text,
    body: body?.text || '', timeout: n.timeout_ms > 0 ? n.timeout_ms : 0 });
  const el = document.querySelector('.k-toasts')?.lastElementChild || null;
  if (el) {
    el.dataset.notice = n.id;
    fill(el, n);
  }
  // A UPS with an empty battery: the computer turns off in a few seconds; open apps save what they can.
  if (n.id === 'saving-work') {
    for (const f of document.querySelectorAll('iframe')) {
      try { f.contentWindow?.postMessage({ type: 'khoj:save' }, '*'); } catch { /* gone */ }
    }
  }
  return { remove, el };
}

/** Bring the toasts in line with the notices listed now (exported for the tests). */
export function apply(list) {
  const now = new Map();
  for (const n of Array.isArray(list) ? list : []) {
    if (n && typeof n.id === 'string' && n.id) now.set(n.id, n);
  }
  for (const [id, s] of shown) {
    const n = now.get(id);
    if (!n || `${n.id}|${n.created || ''}` !== s.key) { s.remove?.(); shown.delete(id); }
  }
  for (const [id, n] of now) {
    if (shown.has(id)) continue;
    const t = show(n);
    // Kept even when nothing could be shown or the student closes it: once per id and created.
    shown.set(id, { key: `${n.id}|${n.created || ''}`, remove: t?.remove, el: t?.el, notice: n });
  }
}

let timer = 0;
let failures = 0;
async function poll() {
  clearTimeout(timer);
  if (!document.hidden) {
    try {
      const r = await fetch('/api/system/notifications', { cache: 'no-store' });
      if (!r.ok) throw new Error(String(r.status));
      apply((await r.json()).notifications);
      failures = 0;
    } catch { failures++; }
  }
  // An older khoj-web without the endpoint, or a restart: ask less often until it answers.
  timer = setTimeout(poll, failures > 3 ? POLL_MS * 5 : POLL_MS);
}

export function startNotices() {
  if (session() === 'desktop') return;
  onLang(() => { for (const s of shown.values()) if (s.el?.isConnected) fill(s.el, s.notice); });
  document.addEventListener('visibilitychange', () => { if (!document.hidden) poll(); });
  poll();
}
