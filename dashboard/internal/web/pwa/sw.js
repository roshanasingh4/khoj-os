// Khoj dashboard service worker: the offline shell and guardian notifications.
// Served at /sw.js with the asset list filled in. Small on purpose: budget phones.
'use strict';
const CACHE = 'khoj-shell-__VERSION__';
const SHELL = __SHELL__;
const OFFLINE = '/offline';

self.addEventListener('install', (e) => {
  e.waitUntil(caches.open(CACHE).then((c) => c.addAll(SHELL.concat([OFFLINE]))).then(() => self.skipWaiting()));
});

self.addEventListener('activate', (e) => {
  e.waitUntil(caches.keys()
    .then((keys) => Promise.all(keys.filter((k) => k.startsWith('khoj-shell-') && k !== CACHE).map((k) => caches.delete(k))))
    .then(() => self.clients.claim()));
});

// Static files come from the cache (their URLs carry a version). Pages always
// come from the network, never the cache (they hold a family's data), with the
// offline page when there is no network. Nothing else is touched.
self.addEventListener('fetch', (e) => {
  const req = e.request;
  if (req.method !== 'GET') return;
  const url = new URL(req.url);
  if (url.origin !== self.location.origin) return;
  if (req.mode === 'navigate') {
    e.respondWith(fetch(req).catch(() => caches.match(OFFLINE)));
    return;
  }
  if (url.pathname.startsWith('/static/') || url.pathname.startsWith('/icons/')) {
    e.respondWith(caches.match(req).then((hit) => hit || fetch(req)));
  }
});

// A push is JSON made by the dashboard (internal/notify Payload). It names a
// computer and what happened, never a website, a page title or what the child did.
async function onPush(text) {
  let p;
  try { p = JSON.parse(text); } catch { return; }
  if (!p || p.v !== 1) return;
  let actions = Array.isArray(p.actions) ? p.actions : [];
  const max = (self.Notification && Notification.maxActions) || 2;
  if (actions.length > max) {
    // Keep "Say no"; the dashboard page offers every choice.
    const deny = actions.find((a) => a.action === 'deny');
    actions = actions.filter((a) => a !== deny).slice(0, Math.max(0, max - (deny ? 1 : 0)));
    if (deny) actions.push(deny);
  }
  // Each button has its own one-time token from Requests; only same-origin
  // /api/ paths are posted to.
  const tokens = {};
  for (const a of actions) if (typeof a.token === 'string') tokens[a.action] = a.token;
  const answer = typeof p.answer === 'string' && /^\/api\/[A-Za-z0-9/_-]+$/.test(p.answer) ? p.answer : '';
  await self.registration.showNotification(p.title, {
    body: p.body,
    tag: p.tag,
    renotify: !p.silent,
    silent: !!p.silent,
    requireInteraction: !!p.sticky,
    icon: '/icons/icon-192.png',
    badge: '/icons/badge-96.png',
    actions: actions.map((a) => ({ action: a.action, title: a.title })),
    data: { kind: p.kind, device: p.device || '', open: p.open || 'computers', answer, tokens, done: p.done || {} },
  });
}

self.addEventListener('push', (e) => {
  if (e.data) e.waitUntil(onPush(e.data.text()));
});

function pathFor(d) {
  if (d.open === 'computer' && /^[0-9a-f-]{36}$/.test(d.device)) return '/computers/' + d.device;
  if (d.open === 'notifications') return '/notifications';
  return '/computers';
}

async function openPage(path) {
  const all = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
  for (const c of all) {
    if (new URL(c.url).pathname === path && 'focus' in c) return c.focus();
  }
  return self.clients.openWindow(path);
}

// A button answers the child's request without opening the dashboard: it
// posts the button's token to Requests, then the notification is replaced
// with the answer (Requests also tells every other guardian's browser).
async function onClick(n, action) {
  const d = n.data || {};
  const token = d.tokens && d.tokens[action];
  if (!action || !token || !d.answer) { n.close(); return openPage(pathFor(d)); }
  n.close();
  const done = d.done || {};
  let title = done.failed || 'Could not send the answer · जवाब नहीं भेजा जा सका';
  try {
    const r = await fetch(d.answer, {
      method: 'POST', credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ token }),
    });
    const j = await r.json().catch(() => ({}));
    const state = r.ok && j.request ? j.request.state : (r.status === 410 ? 'expired' : (r.status === 409 ? 'used' : ''));
    if (state && done[state]) title = done[state];
  } catch { /* offline: the failure text */ }
  await self.registration.showNotification(title, {
    tag: n.tag, silent: true, icon: '/icons/icon-192.png', badge: '/icons/badge-96.png',
    data: { kind: 'answered', device: d.device, open: d.open },
  });
}

self.addEventListener('notificationclick', (e) => { e.waitUntil(onClick(e.notification, e.action)); });

// For the CI test, which drives the same code paths as the events above.
self.khojPush = onPush;
self.khojClick = onClick;
