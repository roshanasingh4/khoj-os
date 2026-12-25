/* Khoj safety: service worker.
   - A page that fails because its name could not be found (the DNS filter blocks it) opens Khoj's blocked screen,
     which asks khoj-policyd, on this computer, whether and why the site is blocked.
   - A warning found inside a frame replaces the whole tab.
   - Alt+Shift+H opens Khoj's help screen from any page.
   Nothing is sent anywhere. */
'use strict';
const KHOJ = 'http://127.0.0.1:8730';
const BLOCK_ERRORS = new Set(['net::ERR_NAME_NOT_RESOLVED', 'net::ERR_ADDRESS_INVALID', 'net::ERR_ADDRESS_UNREACHABLE',
  'net::ERR_BLOCKED_BY_ADMINISTRATOR']);

function external(url) {
  try {
    const u = new URL(url);
    return /^https?:$/.test(u.protocol) && !['127.0.0.1', 'localhost', '[::1]'].includes(u.hostname) ? u : null;
  } catch { return null; }
}

chrome.webNavigation.onErrorOccurred.addListener(d => {
  if (d.frameId !== 0 || !BLOCK_ERRORS.has(d.error)) return;
  const u = external(d.url);
  if (!u) return;
  const hash = new URLSearchParams({ h: u.hostname.replace(/\.$/, ''), e: d.error.replace('net::', '') });
  chrome.tabs.update(d.tabId, { url: `${KHOJ}/safety/blocked/#${hash}` });
});

chrome.runtime.onMessage.addListener((msg, sender) => {
  if (msg?.type === 'warn' && sender.tab && typeof msg.url === 'string' && msg.url.startsWith(KHOJ + '/safety/warn/#')) {
    chrome.tabs.update(sender.tab.id, { url: msg.url });
  }
});

chrome.commands.onCommand.addListener(async cmd => {
  if (cmd !== 'open-help') return;
  const [tab] = await chrome.tabs.query({ active: true, lastFocusedWindow: true });
  if (tab) chrome.tabs.update(tab.id, { url: `${KHOJ}/safety/help/` });
  else chrome.tabs.create({ url: `${KHOJ}/safety/help/` });
});
