// Foreground app reports (docs/contracts.md "Foreground app reports"): the kiosk shell tells khoj-policyd which app
// is in front, so per-app limits, hours and usage work. Only an app id is sent, never a title or an address.
// In the desktop session khoj-shell reports the windows itself, so the page stays quiet there.

export const APP_FOR_VIEW = { books: 'khoj-books', reader: 'khoj-books' };
export const EVERY = 15000;

/** The app id for a shell view: null for home, settings and the "coming soon" placeholders. */
export function appFor(view) { return APP_FOR_VIEW[view] ?? null; }

/**
 * startFocusReports({ api, session, onAnswer }) returns report(view). It posts on every change of app and every
 * 15 s while the page is visible; onAnswer gets each answer ({ app, allowed, reason, minutes_left, warning }).
 */
export function startFocusReports({ api, session = () => 'kiosk', onAnswer = () => {}, now = () => Date.now() }) {
  let app = null, last = 0, timer = null;
  async function send() {
    if (session() === 'desktop' || document.visibilityState !== 'visible') return;
    last = now();
    try {
      const a = await api('/api/policyd/v1/focus', { method: 'POST', body: { source: 'shell', app }, timeout: 5000 });
      onAnswer(a);
    } catch { /* policyd down: no limits to show */ }
  }
  function report(view) {
    const next = appFor(view);
    const changed = next !== app;
    app = next;
    if (changed || now() - last >= EVERY) send();
  }
  clearInterval(timer);
  timer = setInterval(send, EVERY);
  document.addEventListener('visibilitychange', () => { if (document.visibilityState === 'visible') send(); });
  return report;
}
