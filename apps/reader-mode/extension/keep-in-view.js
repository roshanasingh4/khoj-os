/* Keeps the box being typed in on screen when the window gets shorter.
 *
 * The on-screen keyboard (osk/) takes the bottom of the screen and the browser window shrinks above it. Chromium on
 * Linux does not scroll the focused field back into view after such a resize (it does only for its own Android and
 * ChromeOS keyboards), so a field low on a long page would end up out of sight. This scrolls it
 * the least distance that shows it whole, once per resize, and only while it has focus. Owned by osk/ (tested in
 * osk/tests/run-tests.py, "small-field-visible"); it rides in the reading layer's extension because that one is
 * already force-installed on every page and frame. */
(() => {
  'use strict';
  const TEXT_TYPES = new Set(['text', 'search', 'email', 'url', 'tel', 'password', 'number', '']);
  const editable = (el) => {
    if (!el || el.disabled || el.readOnly) return false;
    if (el.isContentEditable) return true;
    if (el.tagName === 'TEXTAREA') return true;
    return el.tagName === 'INPUT' && TEXT_TYPES.has((el.getAttribute('type') || '').toLowerCase());
  };
  const focused = () => {
    let el = document.activeElement;
    while (el && el.shadowRoot && el.shadowRoot.activeElement) el = el.shadowRoot.activeElement;
    return editable(el) ? el : null;
  };
  // Lets a test (and a curious developer) see that it runs on this page.
  if (window === window.top && document.documentElement) document.documentElement.dataset.khojKeepInView = '1';
  let lastH = window.innerHeight;
  let pending = 0;
  const check = () => {
    pending = 0;
    const h = window.visualViewport ? window.visualViewport.height : window.innerHeight;
    const shrank = h < lastH - 1;
    lastH = h;
    if (!shrank) return;
    const el = focused();
    if (!el) return;
    const r = el.getBoundingClientRect();
    if (r.top >= 0 && r.bottom <= h) return;
    // A tall box (a text area taller than the space): show where the caret is likely, its top.
    el.scrollIntoView({ block: r.height > h ? 'start' : 'nearest', inline: 'nearest' });
  };
  const later = () => { if (!pending) pending = requestAnimationFrame(check); };
  window.addEventListener('resize', later, { passive: true });
  if (window.visualViewport) window.visualViewport.addEventListener('resize', later, { passive: true });
})();
