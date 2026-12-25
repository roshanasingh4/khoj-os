// Runs before the page draws (a classic script, not a module): inside the desktop session or a frame, leave out the
// page's own system bar, because the shell's taskbar is there. The choice is kept for the tab.
(function () {
  var q = new URLSearchParams(location.search);
  var d = document.documentElement;
  try {
    if (q.get('khoj-session') === 'desktop') sessionStorage.setItem('khoj.session', 'desktop');
    if (sessionStorage.getItem('khoj.session') === 'desktop' || window.top !== window.self) d.setAttribute('data-khoj-no-bar', '');
    var l = q.get('lang');
    if (/^(en|hi|mr|bn|ta|te|gu|kn)$/.test(l || '')) { localStorage.setItem('khoj.lang', l); d.lang = l; }
  } catch (e) { /* storage off: keep the bar */ }
})();
