// Makes setup, guardian and the time-over screen behave like OS screens, not
// web pages. To be replaced by web/www/shared/khoj-os.js once that lands.

const EDITABLE = "input, textarea, select, [contenteditable='true']";
const BLOCKED_CTRL = new Set(["p", "s", "u", "l", "o", "n", "t", "f", "g", "h", "j", "d", "+", "=", "-", "0"]);

export function installOsShell() {
  // The shared design system already removes the browser tells.
  if (window.KhojOS) { document.documentElement.classList.add("os"); return; }
  document.addEventListener("contextmenu", (e) => e.preventDefault());
  document.addEventListener("selectstart", (e) => {
    if (!(e.target instanceof Element && e.target.closest(EDITABLE))) e.preventDefault();
  });
  document.addEventListener("dragstart", (e) => {
    if (!(e.target instanceof Element && e.target.closest(EDITABLE))) e.preventDefault();
  });
  document.addEventListener("drop", (e) => e.preventDefault());
  document.addEventListener("dragover", (e) => e.preventDefault());
  // Pinch zoom: trackpad pinch arrives as ctrl+wheel; touch pinch as gesture* or 2-finger touchmove.
  document.addEventListener("wheel", (e) => { if (e.ctrlKey) e.preventDefault(); }, { passive: false });
  ["gesturestart", "gesturechange", "gestureend"].forEach((t) => document.addEventListener(t, (e) => e.preventDefault()));
  document.addEventListener("touchmove", (e) => { if (e.touches.length > 1) e.preventDefault(); }, { passive: false });
  document.addEventListener("keydown", (e) => {
    const k = e.key.toLowerCase();
    if (e.key === "F12" || e.key === "F7" || e.key === "F3") { e.preventDefault(); return; }
    if ((e.ctrlKey || e.metaKey) && e.shiftKey && ["i", "j", "c", "k", "delete"].includes(k)) { e.preventDefault(); return; }
    if ((e.ctrlKey || e.metaKey) && !e.altKey && BLOCKED_CTRL.has(k)) { e.preventDefault(); return; }
    if (e.altKey && (e.key === "Home" || e.key === "d")) e.preventDefault();
  }, true);
  document.documentElement.classList.add("os");
}

// Run a DOM change as a view transition (no white flash, no page load).
export function transition(update) {
  const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (!reduce && typeof document.startViewTransition === "function") {
    return document.startViewTransition(update).updateCallbackDone;
  }
  update();
  return Promise.resolve();
}
