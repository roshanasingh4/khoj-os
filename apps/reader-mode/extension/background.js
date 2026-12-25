// Keeps the OS theme ({ contrast, large }) in extension storage. Only Khoj's own pages (khoj-web on port 8730) may
// read or change it; the quick settings tiles call it through /reader-mode/theme.js. Content scripts follow the
// storage, so every open page changes at once.
const DEFAULT = { contrast: false, large: false };
const KHOJ = /^http:\/\/(127\.0\.0\.1|localhost):8730\//;

async function get() {
  const { theme } = await chrome.storage.local.get('theme');
  return { ...DEFAULT, ...(theme || {}) };
}

chrome.runtime.onMessageExternal.addListener((msg, sender, reply) => {
  if (!KHOJ.test(sender.url || '') || !msg || typeof msg.type !== 'string') return false;
  if (msg.type === 'khoj-theme:get') { get().then(reply); return true; }
  if (msg.type === 'khoj-theme:set') {
    const th = msg.theme || {};
    const theme = { contrast: th.contrast === true, large: th.large === true };
    chrome.storage.local.set({ theme }).then(() => reply(theme));
    return true;
  }
  return false;
});

// The system's setting (khoj-web /api/system/a11y, also set by the desktop's quick settings) wins when it exists.
async function followSystem() {
  try {
    const r = await fetch('http://127.0.0.1:8730/api/system/a11y', { cache: 'no-store' });
    if (!r.ok) return;
    const s = await r.json();
    if (typeof s.contrast !== 'boolean') return;
    const now = await get();
    const theme = { contrast: s.contrast === true, large: s.large === true };
    if (theme.contrast !== now.contrast || theme.large !== now.large) await chrome.storage.local.set({ theme });
  } catch { /* khoj-web not running, or no such endpoint yet */ }
}
chrome.runtime.onStartup.addListener(followSystem);
chrome.runtime.onInstalled.addListener(() => { chrome.alarms.create('khoj-a11y', { periodInMinutes: 0.5 }); followSystem(); });
chrome.alarms.onAlarm.addListener(a => { if (a.name === 'khoj-a11y') followSystem(); });
