// Runs before the design system. Inside the khoj-web shell (an iframe) the shell draws the system bar, so leave ours
// out. ?lang=en|hi (used by the shell and the tests) sets the language for this app's origin.
(function () {
  try {
    if (window.top !== window) document.documentElement.setAttribute('data-khoj-no-bar', '');
  } catch (e) {
    document.documentElement.setAttribute('data-khoj-no-bar', '');
  }
  var m = /[?&]lang=(en|hi)\b/.exec(location.search);
  if (m) {
    try { localStorage.setItem('khoj.lang', m[1]); } catch (e) { /* storage off: English */ }
    document.documentElement.lang = m[1];
  }
})();
