// Runs before the design system: in the desktop session (?khoj-session=desktop, remembered for this tab) or inside a
// frame, the taskbar or the shell already shows the system bar, so the page leaves its own out.
(function () {
  var q = new URLSearchParams(location.search);
  try {
    if (q.get('khoj-session') === 'desktop') sessionStorage.setItem('khoj-session', 'desktop');
    if (q.get('khoj-session') === 'kiosk') sessionStorage.removeItem('khoj-session');
    if (sessionStorage.getItem('khoj-session') === 'desktop' || window.top !== window) {
      document.documentElement.setAttribute('data-khoj-no-bar', '');
    }
  } catch (e) { /* storage blocked: keep the bar */ }
})();
