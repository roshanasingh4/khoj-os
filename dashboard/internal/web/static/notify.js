// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Notifications page: subscribe this browser to Web Push, unsubscribe, send
// a test, and offer to install the dashboard. The choices form works
// without this file.
'use strict';

(() => {
  const card = document.getElementById('nt-device');
  if (!card) return;
  const state = document.getElementById('nt-state');
  const on = document.getElementById('nt-on');
  const off = document.getElementById('nt-off');
  const test = document.getElementById('nt-test');
  // data-msg-<state>: "data-on" would be read as an event handler by the template escaper.
  const say = (k) => { state.textContent = state.dataset['msg' + k[0].toUpperCase() + k.slice(1)] || ''; };
  const show = (subscribed) => {
    on.hidden = subscribed; off.hidden = !subscribed; test.hidden = !subscribed;
    say(subscribed ? 'on' : 'off');
  };
  const post = (path, body) => fetch(path, {
    method: 'POST', credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': card.dataset.csrf },
    body: JSON.stringify(body || {}),
  });
  const keyBytes = (b64) => {
    const s = atob(b64.replace(/-/g, '+').replace(/_/g, '/') + '='.repeat((4 - b64.length % 4) % 4));
    return Uint8Array.from(s, (c) => c.charCodeAt(0));
  };

  // Quiet hours: the times are only used when the switch is on.
  const quiet = document.getElementById('quiet');
  const times = document.querySelector('.nt-times');
  if (quiet && times) {
    const sync = () => { if (quiet.checked) delete times.dataset.off; else times.dataset.off = ''; };
    quiet.addEventListener('change', sync); sync();
  }

  // "Add to home screen" where the browser offers it (Chrome on Android).
  let prompt = null;
  window.addEventListener('beforeinstallprompt', (e) => {
    e.preventDefault(); prompt = e;
    document.getElementById('nt-install').hidden = false;
  });
  document.getElementById('nt-install-btn').addEventListener('click', async () => {
    if (!prompt) return;
    prompt.prompt();
    await prompt.userChoice.catch(() => null);
    prompt = null;
    document.getElementById('nt-install').hidden = true;
  });

  if (!('serviceWorker' in navigator) || !('PushManager' in window) || !('Notification' in window)) { say('unsupported'); return; }
  if (!card.dataset.enabled) { say('unset'); return; }
  say('checking');

  let reg = null;
  const current = async () => {
    reg = reg || await navigator.serviceWorker.register('/sw.js', { scope: '/' }).then(() => navigator.serviceWorker.ready);
    return reg.pushManager.getSubscription();
  };

  (async () => {
    try {
      const sub = await current();
      if (Notification.permission === 'denied') { say('denied'); on.hidden = false; return; }
      show(!!sub && Notification.permission === 'granted');
    } catch { say('failed'); on.hidden = false; }
  })();

  on.addEventListener('click', async () => {
    on.disabled = true;
    try {
      const perm = await Notification.requestPermission();
      if (perm !== 'granted') { say(perm === 'denied' ? 'denied' : 'off'); return; }
      await current();
      let sub = await reg.pushManager.getSubscription();
      if (!sub) sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: keyBytes(card.dataset.key) });
      const r = await post('/api/notify/subscriptions', Object.assign(sub.toJSON(), { lang: card.dataset.lang }));
      if (!r.ok) throw new Error(String(r.status));
      show(true);
    } catch { say('failed'); } finally { on.disabled = false; }
  });

  off.addEventListener('click', async () => {
    off.disabled = true;
    try {
      const sub = await current();
      if (sub) {
        await post('/api/notify/unsubscribe', { endpoint: sub.endpoint });
        await sub.unsubscribe();
      }
      show(false);
    } catch { say('failed'); } finally { off.disabled = false; }
  });

  test.addEventListener('click', async () => {
    test.disabled = true;
    try {
      const r = await post('/api/notify/test');
      say(r.ok ? 'sent' : 'failed');
    } catch { say('failed'); } finally { test.disabled = false; }
  });
})();
