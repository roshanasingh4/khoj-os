// Adds the Khoj OS high contrast and large text style sheet to every frame, following chrome.storage.local.theme.
// The sheet is a constructed style sheet in document.adoptedStyleSheets, so a page's Content Security Policy does not
// block it, and its rules sit in a cascade layer with !important, which wins over the page's own rules.
// Khoj's own pages (khoj-web) get the design system's attributes and token overrides instead of the generic sheet.
(() => {
  const KHOJ = /^http:\/\/(127\.0\.0\.1|localhost):8730$/.test(location.origin);
  // The design system's token overrides (www/theme/tokens.css), put in by ci-prebuild.sh when the extension is packed.
  const TOKENS = /*KHOJ_TOKENS*/'';
  let sheet = null, css = '';

  const GENERIC_CONTRAST = `
    html, body { background: #000 !important; color: #fff !important; }
    *:not(img, video, canvas, svg, svg *, picture, iframe, embed, object, math *) {
      background-color: #000 !important; color: #fff !important; border-color: #fff !important;
      background-image: none !important; text-shadow: none !important; box-shadow: none !important;
    }
    a, a *, [role="link"] { color: #FFE14D !important; text-decoration: underline !important; }
    a:visited, a:visited * { color: #E0B8FF !important; }
    button, input, select, textarea, [role="button"], [role="textbox"], [contenteditable="true"] {
      border: 2px solid #fff !important; border-radius: 4px;
    }
    ::placeholder { color: #CCCCCC !important; opacity: 1 !important; }
    :focus-visible { outline: 3px solid #4DE8FF !important; outline-offset: 2px !important; }
    ::selection { background: #FFE14D !important; color: #000 !important; }
    mark, mark * { background: #FFE14D !important; color: #000 !important; }
    svg { color: #fff; }
    img, video, canvas, picture { filter: contrast(1.1); }
  `;
  const GENERIC_LARGE = `html { zoom: 1.25 !important; }`;

  function apply(theme) {
    const th = { contrast: !!theme?.contrast, large: !!theme?.large };
    let next = '';
    if (KHOJ) {
      const html = document.documentElement;
      html.toggleAttribute('data-k-contrast', th.contrast);
      if (th.large) html.setAttribute('data-k-text', 'large'); else html.removeAttribute('data-k-text');
      if (th.contrast || th.large) next = TOKENS;
    } else {
      if (th.contrast) next += GENERIC_CONTRAST;
      if (th.large && window === window.top) next += GENERIC_LARGE;
      if (next) next = `@layer khoj-a11y { ${next} }`;
    }
    if (next === css) return;
    css = next;
    const list = [...document.adoptedStyleSheets].filter(s => s !== sheet);
    if (!css) { document.adoptedStyleSheets = list; sheet = null; return; }
    sheet = sheet || new CSSStyleSheet();
    sheet.replaceSync(css);
    document.adoptedStyleSheets = [...list, sheet];
  }

  chrome.storage.local.get('theme').then(r => apply(r.theme));
  chrome.storage.onChanged.addListener((c, area) => { if (area === 'local' && c.theme) apply(c.theme.newValue); });
  // A page that replaces adoptedStyleSheets drops the sheet; put it back when the page has loaded.
  addEventListener('load', () => {
    if (sheet && !document.adoptedStyleSheets.includes(sheet)) document.adoptedStyleSheets = [...document.adoptedStyleSheets, sheet];
  });
})();
