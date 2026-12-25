/* Khoj safety: content script. On other sites it runs the detector and, when a page asks for a UPI PIN, OTP, card or
   bank details or an Aadhaar number, replaces the page with Khoj's warning screen. On Khoj's own safety screens
   (http://127.0.0.1:8730/safety/...) it is the bridge that lets "Continue" go back to the page.
   Nothing is sent anywhere: the page address is kept in this browser's extension storage for at most an hour, and the
   warning screen gets only the site's host name, in the part of the address after '#', which never leaves the browser. */
(function () {
  'use strict';
  const KHOJ = 'http://127.0.0.1:8730';
  const ALLOW_MS = 30 * 60 * 1000;   // "Continue" on a site lasts 30 minutes
  const PENDING_MS = 60 * 60 * 1000;
  const store = chrome.storage.local;

  if (location.origin === KHOJ || location.origin === 'http://localhost:8730') {
    if (window === top && location.pathname.startsWith('/safety/')) bridge();
    return;
  }
  if (!/^https?:$/.test(location.protocol)) return;
  const host = location.hostname.replace(/\.$/, '').toLowerCase();
  if (!host || host === 'localhost' || /^127\./.test(host) || host === '[::1]') return;

  const official = (() => {
    const d = globalThis.KhojOfficialData;
    if (!d || !globalThis.KhojOfficial) return false;
    return globalThis.KhojOfficial.classify(host, d).verdict === 'official';
  })();

  let scans = 0, timer = 0, done = false;

  async function scan() {
    timer = 0;
    if (done || ++scans > 25) return;
    const r = globalThis.KhojSafetyDetector.detect(document, { official });
    if (!r.kinds.length) return;
    const allowed = (await store.get('allow:' + host))['allow:' + host];
    const fresh = allowed && allowed.until > Date.now() ? allowed.kinds : [];
    const kinds = r.kinds.filter(k => !fresh.includes(k));
    if (!kinds.length || done) return;
    done = true;
    observer.disconnect();
    const token = crypto.getRandomValues(new Uint32Array(4)).join('-');
    const topUrl = window === top ? location.href : null;
    await store.set({ ['pending:' + token]: { url: topUrl, host, kinds, at: Date.now() } });
    const hash = new URLSearchParams({ k: kinds.join(','), h: host, t: token, l: r.lure ? '1' : '0' });
    const target = `${KHOJ}/safety/warn/#${hash}`;
    if (window === top) location.replace(target);
    else chrome.runtime.sendMessage({ type: 'warn', url: target });
  }

  function soon(ms) { if (!timer && !done) timer = setTimeout(scan, ms); }
  const observer = new MutationObserver(() => soon(600));
  const start = () => {
    soon(150);
    observer.observe(document.documentElement, { childList: true, subtree: true, attributes: true,
      attributeFilter: ['type', 'name', 'placeholder', 'autocomplete', 'hidden', 'style', 'class'] });
  };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start, { once: true });
  else start();
  // A field can become visible without a DOM change (CSS); look again when someone starts typing.
  document.addEventListener('focusin', () => soon(50), true);

  // Khoj's safety screens talk to this bridge with window.postMessage({ khojSafety: ... }).
  function bridge() {
    const reply = msg => window.postMessage({ khojSafetyReply: true, ...msg }, location.origin);
    window.addEventListener('message', async e => {
      if (e.source !== window || e.origin !== location.origin || !e.data || typeof e.data.khojSafety !== 'string') return;
      const { khojSafety: cmd, token } = e.data;
      if (cmd === 'hello') { reply({ ready: true }); return; }
      if (cmd === 'continue' && typeof token === 'string') {
        const key = 'pending:' + token;
        const p = (await store.get(key))[key];
        await store.remove(key);
        if (!p || !p.url || Date.now() - p.at > PENDING_MS) { reply({ continued: false }); return; }
        const prev = (await store.get('allow:' + p.host))['allow:' + p.host];
        const kinds = [...new Set([...(prev && prev.until > Date.now() ? prev.kinds : []), ...p.kinds])];
        await store.set({ ['allow:' + p.host]: { kinds, until: Date.now() + ALLOW_MS } });
        location.replace(p.url);
        return;
      }
      if (cmd === 'forget' && typeof token === 'string') { await store.remove('pending:' + token); reply({ forgot: true }); }
    });
    // Old entries go away.
    store.get(null).then(all => {
      const old = Object.keys(all).filter(k => (k.startsWith('pending:') && Date.now() - all[k].at > PENDING_MS) ||
        (k.startsWith('allow:') && all[k].until < Date.now()));
      if (old.length) store.remove(old);
    });
    reply({ ready: true });
  }
})();
