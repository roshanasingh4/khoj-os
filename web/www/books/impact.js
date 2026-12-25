// Books read, for the school's learning report (docs/contracts.md "The impact day record", fleet agent
// "POST /v1/impact/day"): per local day, how many books were opened in the reader and the minutes spent reading.
// Only those two numbers leave the page, only to the fleet agent on this computer, and only when the school has
// opted in (GET /v1/impact). Nothing is kept about which book or page.
import { api } from '/shared/khoj-os.js';

const KEY = 'khoj.booksDay';
const TICK = 15000, SEND = 5 * 60000, OPT_IN_AGAIN = 60 * 60000;
let optIn = null, optInAt = 0, lastSent = 0, dirty = false;

const today = () => { const d = new Date(); return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`; };

function load() {
  let s = null;
  try { s = JSON.parse(localStorage.getItem(KEY) || 'null'); } catch { s = null; }
  if (!s || s.date !== today() || !Array.isArray(s.opened)) s = { date: today(), opened: [], seconds: 0 };
  return s;
}
function save(s) { try { localStorage.setItem(KEY, JSON.stringify(s)); } catch { /* storage off */ } dirty = true; }

/** Totals for the day, as the impact record wants them. */
export function totals(s = load()) { return { minutes: Math.floor(s.seconds / 60), opened: s.opened.length }; }

/** A book was opened in the reader (its shelf key; only the count is sent). */
export function opened(bookKey) {
  if (!bookKey) return;
  const s = load();
  if (!s.opened.includes(bookKey)) { s.opened.push(bookKey); save(s); }
}

async function send(force = false) {
  if (!dirty && !force) return;
  if (Date.now() - optInAt > OPT_IN_AGAIN) {
    optInAt = Date.now();
    optIn = await api('/api/fleet/v1/impact', { timeout: 4000 }).then(r => r?.opt_in === true).catch(() => false);
  }
  if (!optIn) return;
  const s = load();
  lastSent = Date.now(); dirty = false;
  await api('/api/fleet/v1/impact/day', { method: 'POST', body: { date: s.date, books: totals(s) }, timeout: 5000 }).catch(() => { dirty = true; });
}

/** Count reading time while isReading() says the reader is open and the page is visible. */
export function track(isReading) {
  setInterval(() => {
    if (document.visibilityState === 'visible' && isReading()) {
      const s = load(); s.seconds += TICK / 1000; save(s);
    }
    if (dirty && Date.now() - lastSent >= SEND) send();
  }, TICK);
  document.addEventListener('visibilitychange', () => { if (document.visibilityState === 'hidden') send(); });
}

/** Send the running totals now (the reader was closed). */
export function flush() { return send(); }
