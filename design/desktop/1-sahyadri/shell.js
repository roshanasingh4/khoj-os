// Khoj OS option 1 "Sahyadri". One source of markup for every screen, in English or Hindi,
// light or dark. Each HTML file sets <html lang data-theme data-screen> and loads this script.
(function () {
  const root = document.documentElement;
  const HI = root.lang === 'hi';
  const DARK = root.dataset.theme === 'dark';
  const SCREEN = root.dataset.screen;
  const t = (en, hi) => (HI ? hi : en);

  // ---------- symbolic icons (24 grid, stroke) ----------
  const sym = {
    wifi: '<path d="M2.5 9a14 14 0 0 1 19 0"/><path d="M5.6 12.3a9.5 9.5 0 0 1 12.8 0"/><path d="M8.7 15.6a5 5 0 0 1 6.6 0"/><circle cx="12" cy="19" r="1.3" class="f"/>',
    vol: '<path d="M4 9.5h3.5L12 5.5v13l-4.5-4H4z" class="f"/><path d="M15.5 9a4.2 4.2 0 0 1 0 6"/><path d="M18 6.5a8 8 0 0 1 0 11"/>',
    bat: '<rect x="2.5" y="7" width="17" height="10" rx="2.5"/><path d="M21.5 10.5v3"/><rect x="4.7" y="9.2" width="10" height="5.6" rx="1" class="f"/>',
    bell: '<path d="M6 16.5V11a6 6 0 0 1 12 0v5.5l1.5 2h-15z"/><path d="M10 20.5a2 2 0 0 0 4 0"/>',
    hour: '<path d="M7 3.5h10M7 20.5h10"/><path d="M8 3.5c0 4 8 5 8 8.5s-8 4.5-8 8.5"/><path d="M16 3.5c0 4-8 5-8 8.5s8 4.5 8 8.5"/><path d="M10 18h4" />',
    search: '<circle cx="10.5" cy="10.5" r="6"/><path d="M15 15l5 5"/>',
    back: '<path d="M19 12H5"/><path d="M11 6l-6 6 6 6"/>',
    up: '<path d="M6 15l6-6 6 6"/>', down: '<path d="M6 9l6 6 6-6"/>',
    chev: '<path d="M9.5 6l6 6-6 6"/>',
    min: '<path d="M6 12h12"/>', max: '<rect x="6" y="6" width="12" height="12" rx="2"/>', close: '<path d="M7 7l10 10M17 7L7 17"/>',
    send: '<path d="M5 12h13"/><path d="M13 6l6 6-6 6"/>',
    mic: '<rect x="9" y="3.5" width="6" height="11" rx="3"/><path d="M5.5 11a6.5 6.5 0 0 0 13 0"/><path d="M12 17.5v3"/>',
    plus: '<path d="M12 5v14M5 12h14"/>', minus: '<path d="M5 12h14"/>',
    book: '<path d="M12 6.5C10 5 7 4.5 3.5 5v13c3.5-.5 6.5 0 8.5 1.5 2-1.5 5-2 8.5-1.5V5C17 4.5 14 5 12 6.5z"/><path d="M12 6.5v13"/>',
    bt: '<path d="M7 7.5l10 9-5 4.5V3l5 4.5-10 9"/>',
    moon: '<path d="M19 14.5A7.5 7.5 0 0 1 9.5 5a7.5 7.5 0 1 0 9.5 9.5z"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2M12 19.5v2M2.5 12h2M19.5 12h2M5.3 5.3l1.4 1.4M17.3 17.3l1.4 1.4M5.3 18.7l1.4-1.4M17.3 6.7l1.4-1.4"/>',
    nl: '<path d="M12 3.5a8.5 8.5 0 1 0 8.5 8.5A6.5 6.5 0 0 1 12 3.5z"/><path d="M17 3l.6 1.4L19 5l-1.4.6L17 7l-.6-1.4L15 5l1.4-.6z" class="f"/>',
    lang: '<path d="M4 6h9M8.5 4v2c0 4-2 7-4.5 8.5"/><path d="M6 10c1 2 3 3.5 5.5 4"/><path d="M13 20l4-9 4 9M14.3 17h5.4"/>',
    dnd: '<circle cx="12" cy="12" r="8.5"/><path d="M8 12h8"/>',
    power: '<path d="M12 3.5v8"/><path d="M7 6.5a7.5 7.5 0 1 0 10 0"/>',
    lock: '<rect x="5" y="10.5" width="14" height="10" rx="2.5"/><path d="M8 10.5V8a4 4 0 0 1 8 0v2.5"/>',
    gear: '<circle cx="12" cy="12" r="3"/><path d="M19.4 13.5l1.6 1.2-2 3.4-1.9-.8a7.6 7.6 0 0 1-2.1 1.2L14.7 21h-4l-.3-2.5a7.6 7.6 0 0 1-2.1-1.2l-1.9.8-2-3.4 1.6-1.2a7.6 7.6 0 0 1 0-2.4L4.4 9.9l2-3.4 1.9.8a7.6 7.6 0 0 1 2.1-1.2L10.7 3h4l.3 2.5a7.6 7.6 0 0 1 2.1 1.2l1.9-.8 2 3.4-1.6 1.2a7.6 7.6 0 0 1 0 2.4z"/>',
    restart: '<path d="M19.5 12a7.5 7.5 0 1 1-2.2-5.3"/><path d="M19.5 4.5v4h-4"/>',
    signout: '<path d="M14 4.5H6.5v15H14"/><path d="M10 12h10M16.5 8.5L20 12l-3.5 3.5"/>',
    display: '<rect x="3" y="4.5" width="18" height="12" rx="2"/><path d="M9 20h6M12 16.5V20"/>',
    shield: '<path d="M12 3l7.5 3v5.5c0 4.5-3.2 8-7.5 9.5-4.3-1.5-7.5-5-7.5-9.5V6z"/><path d="M9 12l2 2 4-4"/>',
    info: '<circle cx="12" cy="12" r="8.5"/><path d="M12 11v5"/><circle cx="12" cy="8" r="1" class="f"/>',
    phone: '<rect x="7" y="2.8" width="10" height="18.4" rx="2.5"/><path d="M10.5 18h3"/>',
    check: '<path d="M5 12.5l4.5 4.5L19 7.5"/>',
    a11y: '<circle cx="12" cy="4.8" r="1.6" class="f"/><path d="M5 8.5c4.5 1.2 9.5 1.2 14 0M12 9.8v4.5M12 14.3l-3 6M12 14.3l3 6"/>',
    spark: '<path d="M12 3l1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8z" class="f"/>',
    update: '<path d="M12 4v11M7.5 10.5L12 15l4.5-4.5"/><path d="M5 19.5h14"/>',
    family: '<circle cx="8.5" cy="8" r="2.8"/><circle cx="16.5" cy="9.5" r="2.2"/><path d="M3.5 19c.6-3.3 2.6-5 5-5s4.4 1.7 5 5M13.5 15c.9-.9 1.9-1.3 3-1.3 2 0 3.6 1.5 4 4.3"/>',
  };
  const ic = (n, cls = '') => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${sym[n]}</svg>`;

  // ---------- app icons: Material-style circles (48 grid) ----------
  const defs = `<svg width="0" height="0" style="position:absolute"><defs>
    <linearGradient id="g-hl" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#fff" stop-opacity=".28"/><stop offset=".55" stop-color="#fff" stop-opacity="0"/></linearGradient>
    ${[['browser', '#2D6FE6', '#1446A0'], ['books', '#22B07F', '#0B7656'], ['ask', '#8A6CFF', '#5634D6'], ['wiki', '#FAFBFC', '#D5D9E0'], ['python', '#3B7CC0', '#1F4F86'], ['blocks', '#FF9A45', '#E8590C'], ['files', '#FFC233', '#F29A00'], ['settings', '#7B8494', '#4E5665'], ['calc', '#3D4553', '#20252E'], ['notes', '#FF7B7B', '#DE4554'], ['khoj', '#2D6FE6', '#0B2A66']]
      .map(([k, a, b]) => `<linearGradient id="g-${k}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${a}"/><stop offset="1" stop-color="${b}"/></linearGradient>`).join('')}
    <linearGradient id="g-needle" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#5EEAD4"/><stop offset="1" stop-color="#14B8A6"/></linearGradient>
  </defs></svg>`;
  const base = (k) => `<circle cx="24" cy="24" r="22" fill="url(#g-${k})"/>`;
  const shine = '<circle cx="24" cy="24" r="22" fill="url(#g-hl)"/>';
  const glyph = {
    browser: `<circle cx="24" cy="24" r="13" fill="none" stroke="#fff" stroke-width="2.6"/>
      <g fill="#fff"><rect x="22.8" y="7.5" width="2.4" height="4.5" rx="1.2"/><rect x="22.8" y="36" width="2.4" height="4.5" rx="1.2"/><rect x="7.5" y="22.8" width="4.5" height="2.4" rx="1.2"/><rect x="36" y="22.8" width="4.5" height="2.4" rx="1.2"/></g>
      <g transform="rotate(35 24 24)"><path d="M24 12.5l4 11.5h-8z" fill="url(#g-needle)"/><path d="M24 35.5l4-11.5h-8z" fill="#E6EEF9"/></g><circle cx="24" cy="24" r="2.4" fill="#0B2A66" stroke="#fff" stroke-width="1.4"/>`,
    books: `<path d="M24 16.5c-3.2-2.3-7.6-3-12-2.3v18.6c4.4-.7 8.8 0 12 2.3 3.2-2.3 7.6-3 12-2.3V14.2c-4.4-.7-8.8 0-12 2.3z" fill="#fff"/>
      <path d="M24 16.5v18.6" stroke="#0B7656" stroke-width="1.4" opacity=".5"/><path d="M15 19.3c2.4-.2 4.6.2 6.4 1M15 23.3c2.4-.2 4.6.2 6.4 1M26.6 20.3c1.8-.8 4-1.2 6.4-1M26.6 24.3c1.8-.8 4-1.2 6.4-1" stroke="#9AD9C2" stroke-width="1.5" stroke-linecap="round"/>
      <path d="M30 13.6v8l2-1.6 2 1.6v-8.4z" fill="#FFC94D"/>`,
    ask: `<path d="M13 15.5a4 4 0 0 1 4-4h14a4 4 0 0 1 4 4v10a4 4 0 0 1-4 4h-7l-6 5v-5h-1a4 4 0 0 1-4-4z" fill="#fff"/>
      <path d="M24 14.8l1.5 4.2 4.2 1.5-4.2 1.5-1.5 4.2-1.5-4.2-4.2-1.5 4.2-1.5z" fill="#FFC531"/><circle cx="30" cy="16.5" r="1.3" fill="#B7A6FF"/>`,
    wiki: `<circle cx="24" cy="24" r="12.5" fill="none" stroke="#3A404B" stroke-width="2"/><path d="M11.5 24h25M24 11.5c3.6 3.6 5.3 7.8 5.3 12.5S27.6 32.9 24 36.5c-3.6-3.6-5.3-7.8-5.3-12.5S20.4 15.1 24 11.5z" fill="none" stroke="#3A404B" stroke-width="2"/>
      <path d="M14 17.5h20M14 30.5h20" stroke="#3A404B" stroke-width="1.5" opacity=".55"/>`,
    python: `<path d="M23.6 11c-5.6 0-5.3 2.4-5.3 2.4v3.3h5.5v1H16s-3.8-.4-3.8 5.4c0 5.8 3.3 5.6 3.3 5.6h2v-2.8s-.1-3.3 3.3-3.3h5.4s3.2.1 3.2-3V14.3S30 11 23.6 11z" fill="#FFD43B"/>
      <path d="M24.4 37c5.6 0 5.3-2.4 5.3-2.4v-3.3h-5.5v-1H32s3.8.4 3.8-5.4c0-5.8-3.3-5.6-3.3-5.6h-2v2.8s.1 3.3-3.3 3.3h-5.4s-3.2-.1-3.2 3v5.3S18 37 24.4 37z" fill="#E3F0FF"/>
      <circle cx="21" cy="14" r="1.1" fill="#1F4F86"/><circle cx="27" cy="34" r="1.1" fill="#1F4F86"/>`,
    blocks: `<path d="M12.5 15.5h6l1.5 2h5l1.5-2h9a1.5 1.5 0 0 1 1.5 1.5v6a1.5 1.5 0 0 1-1.5 1.5h-9l-1.5 2h-5l-1.5-2h-6a1.5 1.5 0 0 1-1.5-1.5v-6a1.5 1.5 0 0 1 1.5-1.5z" fill="#fff"/>
      <path d="M12.5 27.5h6l1.5 2h5l1.5-2h4a1.5 1.5 0 0 1 1.5 1.5v4a1.5 1.5 0 0 1-1.5 1.5h-18A1.5 1.5 0 0 1 11 33v-4a1.5 1.5 0 0 1 1.5-1.5z" fill="#FFD9B8"/>`,
    files: `<path d="M11 16a2.5 2.5 0 0 1 2.5-2.5h7l3 3h11a2.5 2.5 0 0 1 2.5 2.5v12.5a2.5 2.5 0 0 1-2.5 2.5h-21a2.5 2.5 0 0 1-2.5-2.5z" fill="#FFF3D6"/>
      <path d="M11 20.5h26v11a2.5 2.5 0 0 1-2.5 2.5h-21a2.5 2.5 0 0 1-2.5-2.5z" fill="#fff"/>`,
    settings: `<g transform="translate(12 12)"><path d="M19.4 13.5l1.6 1.2-2 3.4-1.9-.8a7.6 7.6 0 0 1-2.1 1.2L14.7 21h-4l-.3-2.5a7.6 7.6 0 0 1-2.1-1.2l-1.9.8-2-3.4 1.6-1.2a7.6 7.6 0 0 1 0-2.4L4.4 9.9l2-3.4 1.9.8a7.6 7.6 0 0 1 2.1-1.2L10.7 3h4l.3 2.5a7.6 7.6 0 0 1 2.1 1.2l1.9-.8 2 3.4-1.6 1.2a7.6 7.6 0 0 1 0 2.4z" fill="#fff" transform="translate(-.7 0)"/><circle cx="12" cy="12" r="3.4" fill="#5B6373"/></g>`,
    calc: `<rect x="15" y="11.5" width="18" height="25" rx="3" fill="#E9EDF3"/><rect x="17.5" y="14" width="13" height="5" rx="1.2" fill="#9FE3D6"/>
      <g fill="#3D4553"><rect x="17.5" y="21.5" width="3.6" height="3.2" rx=".8"/><rect x="22.2" y="21.5" width="3.6" height="3.2" rx=".8"/><rect x="17.5" y="26.3" width="3.6" height="3.2" rx=".8"/><rect x="22.2" y="26.3" width="3.6" height="3.2" rx=".8"/><rect x="17.5" y="31" width="3.6" height="3.2" rx=".8"/><rect x="22.2" y="31" width="3.6" height="3.2" rx=".8"/></g><rect x="26.9" y="21.5" width="3.6" height="12.7" rx=".8" fill="#FF8A3D"/>`,
    notes: `<path d="M15.5 12h13l5 5v17.5a2 2 0 0 1-2 2h-16a2 2 0 0 1-2-2V14a2 2 0 0 1 2-2z" fill="#fff"/><path d="M28.5 12v5h5" fill="#FFD0D3"/>
      <path d="M17.5 21.5h12M17.5 25.5h12M17.5 29.5h8" stroke="#F29BA3" stroke-width="1.6" stroke-linecap="round"/>`,
  };
  const app = (k, s = 32) => `<svg class="appicon" width="${s}" height="${s}" viewBox="0 0 48 48" aria-hidden="true">${base(k)}${glyph[k]}${k === 'wiki' ? '' : shine}</svg>`;
  const names = {
    browser: t('Khoj Browser', 'खोज ब्राउज़र'), books: t('Books', 'किताबें'), ask: t('Ask', 'पूछो'), wiki: t('Wikipedia', 'विकिपीडिया'),
    python: t('Python', 'पायथन'), blocks: t('Blocks', 'ब्लॉक्स'), files: t('Files', 'फ़ाइलें'), settings: t('Settings', 'सेटिंग्स'),
    calc: t('Calculator', 'कैलकुलेटर'), notes: t('Notes', 'नोट्स'),
  };
  const order = ['browser', 'books', 'ask', 'wiki', 'python', 'blocks', 'files', 'notes', 'calc', 'settings'];

  // ---------- wallpaper: Sahyadri hills, morning or night ----------
  function wallpaper() {
    const W = 1600, H = 900;
    let seed = 11;
    const rnd = () => ((seed = (seed * 16807) % 2147483647) / 2147483647);
    const ridge = (y0, amp, f, ph, rough) => {
      let d = `M0 ${H} L0 ${y0}`;
      for (let x = 0; x <= W; x += 16) {
        const y = y0 - amp * (0.55 * Math.sin(x * f + ph) + 0.3 * Math.sin(x * f * 2.3 + ph * 1.7) + 0.15 * Math.sin(x * f * 5.1 + ph * 0.6)) - rough * Math.sin(x * 0.09 + ph) * Math.sin(x * 0.021);
        d += ` L${x} ${y.toFixed(1)}`;
      }
      return d + ` L${W} ${H} Z`;
    };
    const L = !DARK;
    const sky = L ? ['#8DB6F2', '#BFD6F8', '#E4EEFB', '#F1F6FB'] : ['#060D24', '#0E1C45', '#1C3170', '#2B4A8C'];
    const hills = L
      ? ['#AFC7F0', '#8EAEE6', '#6C92DA', '#4B76C9', '#2B57AE', '#163F8E', '#0D2E6E']
      : ['#22396F', '#1C3163', '#172955', '#122248', '#0E1B3C', '#0A1531', '#071027'];
    const ys = [455, 520, 580, 638, 700, 765, 835];
    let s = `<svg viewBox="0 0 ${W} ${H}" preserveAspectRatio="xMidYMid slice" xmlns="http://www.w3.org/2000/svg"><defs>
      <linearGradient id="w-sky" x1="0" y1="0" x2="0" y2="1">${sky.map((c, i) => `<stop offset="${[0, .38, .66, .82][i]}" stop-color="${c}"/>`).join('')}</linearGradient>
      <radialGradient id="w-glow" cx=".5" cy=".5" r=".5"><stop offset="0" stop-color="${L ? '#FFF7E0' : '#DCE6FF'}" stop-opacity="${L ? .95 : .45}"/><stop offset=".35" stop-color="${L ? '#FFF1C9' : '#9DB4F2'}" stop-opacity="${L ? .45 : .14}"/><stop offset="1" stop-color="${L ? '#FFF1C9' : '#9DB4F2'}" stop-opacity="0"/></radialGradient>
      <linearGradient id="w-mist" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${L ? '#F4F8FF' : '#5A76B8'}" stop-opacity="0"/><stop offset=".6" stop-color="${L ? '#F4F8FF' : '#5A76B8'}" stop-opacity="${L ? .55 : .22}"/><stop offset="1" stop-color="${L ? '#F4F8FF' : '#5A76B8'}" stop-opacity="0"/></linearGradient>
      <linearGradient id="w-river" x1="0" y1="0" x2="1" y2="0"><stop offset="0" stop-color="${L ? '#7FE3D3' : '#2DD4BF'}" stop-opacity="0"/><stop offset=".5" stop-color="${L ? '#B4F1E6' : '#2DD4BF'}" stop-opacity="${L ? .9 : .55}"/><stop offset="1" stop-color="${L ? '#7FE3D3' : '#2DD4BF'}" stop-opacity="0"/></linearGradient>
      ${hills.map((c, i) => `<linearGradient id="w-h${i}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${c}"/><stop offset="1" stop-color="${hills[Math.min(i + 2, hills.length - 1)]}"/></linearGradient>`).join('')}
    </defs><rect width="${W}" height="${H}" fill="url(#w-sky)"/>`;
    if (DARK) {
      for (let i = 0; i < 140; i++) {
        const x = rnd() * W, y = rnd() * 470, r = rnd() < 0.1 ? 1.6 : 0.5 + rnd() * 0.8;
        s += `<circle cx="${x.toFixed(0)}" cy="${y.toFixed(0)}" r="${r.toFixed(2)}" fill="#fff" opacity="${(0.35 + rnd() * 0.6).toFixed(2)}"/>`;
      }
      s += `<circle cx="1360" cy="200" r="190" fill="url(#w-glow)"/><circle cx="1360" cy="200" r="44" fill="#EEF3FF"/><circle cx="1379" cy="188" r="40" fill="#0E1C45"/>`;
    } else {
      s += `<circle cx="1330" cy="360" r="300" fill="url(#w-glow)"/><circle cx="1330" cy="360" r="58" fill="#FFF8E6" opacity=".95"/>`;
      // a few soft clouds
      [[260, 170, 1], [520, 120, .7], [1380, 160, .9]].forEach(([x, y, k]) => {
        s += `<g opacity=".55" fill="#fff"><ellipse cx="${x}" cy="${y}" rx="${120 * k}" ry="${18 * k}"/><ellipse cx="${x + 40 * k}" cy="${y - 10 * k}" rx="${70 * k}" ry="${16 * k}"/></g>`;
      });
    }
    hills.forEach((c, i) => {
      s += `<path d="${ridge(ys[i], 46 + i * 9, 0.0032 + i * 0.0006, i * 1.9 + 0.4, 6 + i * 2)}" fill="url(#w-h${i})"/>`;
      if (i < 5) s += `<rect x="0" y="${ys[i] - 30}" width="${W}" height="90" fill="url(#w-mist)"/>`;
      if (i === 4) s += `<path d="M-20 ${ys[i] + 54} C 300 ${ys[i] + 30}, 520 ${ys[i] + 84}, 820 ${ys[i] + 60} S 1300 ${ys[i] + 40}, 1640 ${ys[i] + 70}" fill="none" stroke="url(#w-river)" stroke-width="5"/>`;
    });
    if (!DARK && SCREEN !== 'lock') [[1380, 300], [1406, 288], [1430, 304]].forEach(([x, y]) => { s += `<path d="M${x} ${y}q6 -6 12 0q6 -6 12 0" fill="none" stroke="#3C5C9A" stroke-width="1.6" stroke-linecap="round" opacity=".55"/>`; });
    return s + '</svg>';
  }

  // ---------- pieces ----------
  const avatar = (s) => `<svg width="${s}" height="${s}" viewBox="0 0 88 88" aria-hidden="true"><rect width="88" height="88" fill="#9EF2E4"/><circle cx="70" cy="18" r="22" fill="#5FDBC8" opacity=".6"/>
    <path d="M14 88c2-17 14-26 30-26s28 9 30 26z" fill="#1446A0"/><path d="M36 60h16v8a8 8 0 0 1-16 0z" fill="#B97A57"/>
    <ellipse cx="44" cy="44" rx="15" ry="17" fill="#C98B66"/><path d="M28 42c-1-12 7-19 16-19 10 0 17 6 16 18-3-5-9-8-16-8-6 0-12 3-16 9z" fill="#2B1E1A"/>
    <circle cx="38.5" cy="46" r="1.8" fill="#2B1E1A"/><circle cx="49.5" cy="46" r="1.8" fill="#2B1E1A"/><path d="M39.5 53c3 2.4 6 2.4 9 0" stroke="#2B1E1A" stroke-width="1.8" fill="none" stroke-linecap="round"/></svg>`;

  function shelf(opts = {}) {
    const running = opts.running || ['books', 'ask'];
    const active = opts.active || 'ask';
    const pinned = ['browser', 'books', 'ask', 'wiki', 'python', 'blocks', 'files', 'notes', 'settings'];
    if (running.includes('settings') && !pinned.includes('settings')) pinned.push('settings');
    return `<div class="shelf">
      <div class="launch ${opts.launcher ? 'on' : ''}">${app('browser', 30).replace('url(#g-browser)', 'url(#g-khoj)')}</div>
      <div class="apps">${pinned.map((k) => `<div class="app ${k === active ? 'active' : ''} ${['notes', 'blocks'].includes(k) && !running.includes(k) ? 'opt' : ''}">${app(k, 30)}${running.includes(k) ? '<i class="dot"></i>' : ''}</div>`).join('')}</div>
      <div class="tray">
        <div class="pill fill time-left">${ic('hour', 's18')}<span>${t('1 h 20 min', '1:20 घंटे')}</span><span class="lbl small" style="color:inherit;opacity:.75">${t('left', 'बाकी')}</span></div>
        <div class="pill fill lang"><b>${HI ? 'हि' : 'EN'}</b></div>
        <div class="pill ${opts.nc ? 'on' : 'fill'}"><span class="badge-wrap">${ic('bell', 's18')}<span class="badge">3</span></span></div>
        <div class="pill ${opts.qs ? 'on' : 'fill'}">${ic('wifi', 's18')}${ic('vol', 's18')}${ic('bat', 's18')}<span>72%</span><span class="sep"></span><span class="date">${t('Mon 13 Jul', 'सोम 13 जुल')}</span><span><b style="font-weight:600">4:35</b></span></div>
      </div></div>`;
  }

  const titlebar = (k, title) => `<div class="titlebar">${app(k, 20)}<span class="t">${title}</span><span class="ctl"><span>${ic('min')}</span><span>${ic('max')}</span><span>${ic('close')}</span></span></div>`;

  const spoonFig = `<svg viewBox="0 0 150 104" aria-hidden="true">
    <path d="M28 40h62l-6 52a8 8 0 0 1-8 7H42a8 8 0 0 1-8-7z" fill="${DARK ? '#2A3140' : '#EEF2F8'}" stroke="${DARK ? '#8D96A8' : '#5B6577'}" stroke-width="1.6"/>
    <path d="M90 54c12 0 12 22 0 22" fill="none" stroke="${DARK ? '#8D96A8' : '#5B6577'}" stroke-width="1.6"/>
    <path d="M31 52h56" stroke="#C8913E" stroke-width="2" opacity=".7"/><path d="M31 52h56l-4.4 38a7 7 0 0 1-7 6H42.4a7 7 0 0 1-7-6z" fill="#C8913E" opacity=".35"/>
    <path d="M62 86L104 14" stroke="${DARK ? '#C9D1DE' : '#8792A6'}" stroke-width="4" stroke-linecap="round"/><ellipse cx="60" cy="88" rx="5" ry="7" transform="rotate(30 60 88)" fill="${DARK ? '#C9D1DE' : '#8792A6'}"/>
    <g stroke="#E8590C" stroke-width="1.8" fill="none" stroke-linecap="round"><path d="M78 56l6-10M86 43l6-10M94 30l5-9"/><path d="M81 47l3-1 1 3M89 34l3-1 1 3M96 22l3-1 1 3"/></g>
    <g stroke="${DARK ? '#8D96A8' : '#9AA4B5'}" stroke-width="1.4" fill="none" stroke-linecap="round" opacity=".8"><path d="M44 34c-3-5 3-7 0-12M54 34c-3-5 3-7 0-12"/></g>
    <path d="M114 14l8-4" stroke="${DARK ? '#C9D1DE' : '#8792A6'}" stroke-width="1"/><text x="110" y="8" font-size="8" fill="${DARK ? '#A3A7B3' : '#5D616C'}" font-family="Noto Sans">${t('hot', 'गरम')}</text>
  </svg>`;

  function booksWin(inactive = true) {
    const res = HI
      ? [['पृष्ठ 46', 'ठोस में गरम भाग से ठंडे भाग की ओर ऊष्मा का जाना <mark>चालन</mark> कहलाता है।', 1], ['पृष्ठ 47', 'धातुएँ ऊष्मा की अच्छी <mark>चालक</mark> होती हैं।'], ['पृष्ठ 48', 'लकड़ी और प्लास्टिक ऊष्मा के कुचालक हैं।'], ['पृष्ठ 51', 'पानी में ऊष्मा का संवहन'], ['पृष्ठ 55', 'अभ्यास: <mark>चालन</mark> के उदाहरण']]
      : [['Page 46', 'Heat moving from the hotter end to the colder end of a solid is called <mark>conduction</mark>.', 1], ['Page 47', 'Metals are good <mark>conductors</mark> of heat.'], ['Page 48', 'Wood and plastic are poor <mark>conductors</mark>.'], ['Page 51', 'Water is heated by convection, not <mark>conduction</mark>.'], ['Page 55', 'Exercises: examples of <mark>conduction</mark> at home']];
    return `<div class="win books ${inactive ? 'inactive' : ''}">
      ${titlebar('books', t('Books', 'किताबें'))}
      <div class="bar"><span class="round" style="background:transparent">${ic('back')}</span>
        <div class="crumb"><b>${t('Science, Class 7', 'विज्ञान, कक्षा 7')}</b><span>${t('Chapter 4: Heat', 'अध्याय 4: ऊष्मा')}</span></div>
        <div class="search">${ic('search', 's18')}<span class="q">${t('conduction', 'चालन')}</span><span class="n">${t('1 of 5', '5 में से 1')}</span><span class="nav">${ic('up', 's18')}${ic('down', 's18')}</span></div></div>
      <div class="body">
        <div class="results"><h4>${t('5 results in this book', 'इस किताब में 5 नतीजे')}</h4>
          ${res.map(([p, s, sel]) => `<div class="res ${sel ? 'sel' : ''}"><div class="p">${p}</div><div class="s">${s}</div></div>`).join('')}</div>
        <div class="viewer"><div class="page">
          <div class="run"><span>${t('Heat', 'ऊष्मा')}</span><span>${t('Science, Class 7', 'विज्ञान, कक्षा 7')}</span></div>
          <h3>${t('How does heat travel?', 'ऊष्मा कैसे चलती है?')}</h3>
          ${HI
            ? `<p>एक स्टील का चम्मच गरम चाय के कप में रखो। थोड़ी देर बाद उसका ऊपरी सिरा भी गरम हो जाता है। ऊष्मा चम्मच के गरम भाग से ठंडे भाग की ओर चली गई।</p><p>ठोस में गरम भाग से ठंडे भाग की ओर ऊष्मा के जाने को <mark class="now">चालन</mark> कहते हैं।</p>`
            : `<p>Put a steel spoon in a cup of hot tea. After a minute, touch the end of the handle. It feels warm, because heat has moved from the hot part of the spoon to the cooler part.</p><p>Heat moving from the hotter end to the colder end of a solid is called <mark class="now">conduction</mark>.</p>`}
          <figure>${spoonFig}<figcaption>${t('Heat moves up the steel spoon, from the tea to your hand.', 'ऊष्मा चाय से चम्मच के सहारे हाथ तक आती है।')}</figcaption></figure>
          <p>${t('Materials that let heat pass through them easily are <mark>conductors</mark>. Most metals are good conductors.', 'जो पदार्थ ऊष्मा को आसानी से जाने देते हैं, वे <mark>चालक</mark> कहलाते हैं।')}</p>
        </div>
        <div class="zoom"><span>${t('Page 46 of 58', 'पृष्ठ 46 / 58')}</span>${ic('minus', 's16')}<b>100%</b>${ic('plus', 's16')}</div></div>
      </div></div>`;
  }

  function askWin(inactive = false) {
    return `<div class="win ask ${inactive ? 'inactive' : ''}">
      ${titlebar('ask', t('Ask', 'पूछो'))}
      <div class="bar"><span class="chip sel">${ic('book', 's16')}${t('Class 7 books', 'कक्षा 7 की किताबें')}</span><span class="chip">${t('Science', 'विज्ञान')}</span><span class="btn tonal">${ic('plus', 's16')}${t('New question', 'नया सवाल')}</span></div>
      <div class="thread">
        <div class="q">${t('Why does a steel spoon get hot in hot tea, but a wooden spoon does not?', 'गरम चाय में स्टील का चम्मच गरम हो जाता है, पर लकड़ी का क्यों नहीं?')}</div>
        <div class="a"><div class="who">${app('ask', 32)}</div><div class="body">
          <div class="name">${t('Khoj tutor', 'खोज ट्यूटर')}</div>
          ${HI
            ? `<p>चाय की ऊष्मा चम्मच में जाती है और फिर चम्मच के सहारे ऊपर तक पहुँचती है। ठोस में ऊष्मा के इस तरह जाने को <b>चालन</b> कहते हैं।</p><p>स्टील एक धातु है और धातुएँ ऊष्मा की <b>अच्छी चालक</b> होती हैं, इसलिए हैंडल जल्दी गरम हो जाता है। लकड़ी <b>कुचालक</b> है, इसलिए उसका हैंडल ठंडा रहता है।</p>`
            : `<p>Heat from the tea moves into the spoon and then along it to your fingers. Heat travelling through a solid like this is called <b>conduction</b>.</p><p>Steel is a metal, and metals are <b>good conductors</b>, so the handle warms up quickly. Wood is a <b>poor conductor</b> (an insulator), so a wooden handle stays cool.</p>`}
          <div class="cite"><span class="cover"></span><span class="ct"><b>${t('Science, Class 7, Chapter 4: Heat', 'विज्ञान, कक्षा 7, अध्याय 4: ऊष्मा')}</b><span>${t('Page 46, How does heat travel?', 'पृष्ठ 46, ऊष्मा कैसे चलती है?')}</span></span><span class="btn primary">${ic('book', 's16')}${t('Open page 46', 'पृष्ठ 46 खोलो')}</span></div>
        </div></div>
        <div class="note">${ic('check', 's16')}${t('Answered from the books on this computer', 'इस कंप्यूटर की किताबों से जवाब')}</div>
        <div class="follow"><span class="chip">${t('What is an insulator?', 'कुचालक क्या होता है?')}</span><span class="chip">${t('Why are pans made of metal?', 'बर्तन धातु के क्यों होते हैं?')}</span><span class="chip">${HI ? 'Explain in English' : 'हिंदी में समझाओ'}</span></div>
      </div>
      <div class="input">${t('Ask in English or Hindi', 'हिंदी या अंग्रेज़ी में पूछो')}<span style="margin-left:auto;display:flex;color:var(--text-2)">${ic('mic')}</span><span class="send" style="margin-left:6px">${ic('send', 's18')}</span></div>
    </div>`;
  }

  const desktopBase = (o = {}) => `<div class="wall">${wallpaper()}</div>${booksWin(true)}${askWin(o.askInactive)}`;

  function launcher() {
    const cont = [
      ['linear-gradient(135deg,#2A9D78,#136B52)', t('Heat', 'ऊष्मा'), t('Science, page 46', 'विज्ञान, पृष्ठ 46')],
      ['linear-gradient(135deg,#4C7BE0,#2549A8)', t('Fractions and Decimals', 'भिन्न एवं दशमलव'), t('Maths, chapter 2', 'गणित, अध्याय 2')],
      ['linear-gradient(135deg,#9B6BE0,#5E36B0)', t('A Gift of Chappals', 'ए गिफ़्ट ऑफ़ चप्पल्स'), t('Honeycomb, chapter 2', 'हनीकॉम्ब, अध्याय 2')],
    ];
    return `<div class="bubble launcher">
      <div class="lsearch">${ic('search')}<span>${t('Search apps, books and Wikipedia', 'ऐप, किताबें और विकिपीडिया खोजो')}</span></div>
      <h5>${t('Continue where you left off', 'जहाँ छोड़ा था, वहीं से')}</h5>
      <div class="cont">${cont.map(([g, a, b]) => `<div><span class="cv" style="background:${g}"></span><span class="t"><b>${a}</b><span>${b}</span></span></div>`).join('')}</div>
      <h5>${t('Apps', 'ऐप')}</h5>
      <div class="grid">${order.map((k, i) => `<div class="gi ${i === 1 ? 'focus' : ''}">${app(k, 48)}<span>${names[k]}</span></div>`).join('')}</div>
      <div class="foot">${ic('hour', 's16')}<span>${t('1 h 20 min of computer time left today', 'आज कंप्यूटर का 1 घंटा 20 मिनट बाकी')}</span></div>
    </div>`;
  }

  function quickSettings() {
    return `<div class="bubble qs">
      <div class="top"><span style="width:36px;height:36px;border-radius:18px;overflow:hidden;display:block">${avatar(36)}</span><span class="who"><b>Aarav</b><span>${t('Class 7, linked to family', 'कक्षा 7, परिवार से जुड़ा')}</span></span>
        <span class="acts"><span class="round">${ic('lock', 's18')}</span><span class="round on">${ic('power', 's18')}</span><span class="round">${ic('gear', 's18')}</span></span></div>
      <div class="tl">${ic('hour')}<b>${t('Computer time left today', 'आज कंप्यूटर का बाकी समय')}</b><span class="v">${t('1 h 20 min', '1 घंटा 20 मिनट')}</span><span class="bar"><i></i></span></div>
      <div class="tiles">
        <div class="tile on">${ic('wifi')}<span class="tt"><b>Wi-Fi</b><span>JioFiber-2.4G</span></span><span class="chev">${ic('chev', 's16')}</span></div>
        <div class="tile">${ic('bt')}<span class="tt"><b>Bluetooth</b><span>${t('Off', 'बंद')}</span></span><span class="chev">${ic('chev', 's16')}</span></div>
        <div class="tile ${DARK ? '' : 'on'}">${ic('nl')}<span class="tt"><b>${t('Night light', 'नाइट लाइट')}</b><span>${DARK ? t('Off', 'बंद') : t('On until 7:00 am', 'सुबह 7:00 तक चालू')}</span></span></div>
        <div class="tile ${DARK ? 'on' : ''}">${ic(DARK ? 'moon' : 'sun')}<span class="tt"><b>${t('Dark theme', 'डार्क थीम')}</b><span>${DARK ? t('On', 'चालू') : t('Off', 'बंद')}</span></span></div>
        <div class="tile wide on">${ic('lang')}<span class="tt"><b>${t('Language', 'भाषा')}</b><span>${t('English', 'हिंदी')}</span></span><span class="seg"><i class="${HI ? '' : 'sel'}">EN</i><i class="${HI ? 'sel' : ''}">हि</i></span></div>
      </div>
      <div class="slider"><span class="fill" style="width:60%"></span>${ic('vol')}<span class="val">60%</span></div>
      <div class="slider"><span class="fill" style="width:80%"></span>${ic('sun')}<span class="val">80%</span></div>
      <div class="bottom">${ic('bat', 's18')}<span>${t('72%, about 3 h left', '72%, लगभग 3 घंटे बाकी')}</span><span style="margin-left:auto">${t('Monday, 13 July', 'सोमवार, 13 जुलाई')}</span></div>
      <div class="powermenu">
      <div class="focus">${ic('power', 's18')}${t('Shut down', 'बंद करें')}</div><div>${ic('restart', 's18')}${t('Restart', 'रीस्टार्ट करें')}</div><div>${ic('lock', 's18')}${t('Lock', 'लॉक करें')}</div><div>${ic('signout', 's18')}${t('Sign out', 'साइन आउट')}</div>
    </div></div>`;
  }

  function notifications() {
    const n = [
      ['hour', 'var(--teal-c)', 'var(--on-teal-c)', t('Computer time', 'कंप्यूटर समय'), t('now', 'अभी'), t('1 h 20 min left today', 'आज 1 घंटा 20 मिनट बाकी'), t('Your parent set 2 hours on school days.', 'स्कूल के दिनों के लिए 2 घंटे तय हैं।'), ''],
      ['family', 'var(--accent-c)', 'var(--on-accent-c)', 'Khoj Family', t('12 min ago', '12 मिनट पहले'), t('Class 8 books were added for you', 'तुम्हारे लिए कक्षा 8 की किताबें जोड़ी गईं'), t('They will download tonight over Wi-Fi.', 'ये आज रात वाई-फ़ाई पर डाउनलोड होंगी।'), ''],
      ['app:books', '', '', t('Books', 'किताबें'), t('1 h ago', '1 घंटा पहले'), t('Science, Class 7 is saved offline', 'विज्ञान, कक्षा 7 ऑफ़लाइन सेव है'), t('All 13 chapters work without the internet.', 'सभी 13 अध्याय बिना इंटरनेट के चलेंगे।'), `<span class="btn tonal">${t('Open', 'खोलो')}</span>`],
      ['update', 'var(--c-highest)', 'var(--text)', t('System', 'सिस्टम'), t('2 h ago', '2 घंटे पहले'), t('Update ready', 'अपडेट तैयार है'), t('Restart to finish. It takes about 2 minutes.', 'पूरा करने के लिए रीस्टार्ट करें। लगभग 2 मिनट लगेंगे।'), `<span class="btn primary">${t('Restart now', 'अभी रीस्टार्ट करें')}</span><span class="btn text">${t('Tonight', 'आज रात')}</span>`],
    ];
    return `<div class="bubble nc">
      <div class="head"><b>${t('Notifications', 'सूचनाएँ')}</b><span class="btn text">${t('Clear all', 'सब हटाओ')}</span></div>
      ${n.map(([i, bg, fg, src, when, title, body, acts]) => `<div class="note-card">${i.startsWith('app:') ? app(i.slice(4), 36) : `<span class="round" style="background:${bg};color:${fg}">${ic(i, 's18')}</span>`}
        <div class="nt"><div class="src"><span>${src}</span><span>${when}</span></div><b>${title}</b><p>${body}</p>${acts ? `<div class="acts">${acts}</div>` : ''}</div></div>`).join('')}
      <div class="dnd">${ic('dnd', 's18')}<span>${t('Do not disturb', 'परेशान न करें')}</span><span class="toggle"></span></div>
    </div>`;
  }

  function lock() {
    return `<div class="wall">${wallpaper()}</div><div class="scrim"></div><div class="lock">
      <div class="center"><div class="clock">4:35</div><div class="date">${t('Monday, 13 July', 'सोमवार, 13 जुलाई')}</div>
        <div class="pod"><div class="avatar">${avatar(88)}</div><div class="nm">Aarav</div><div class="cls">${t('Class 7', 'कक्षा 7')}</div>
          <div class="pin">${ic('lock', 's18')}<span>${t('Enter your PIN', 'अपना पिन डालो')}</span><span class="go">${ic('send', 's18')}</span></div>
          <div class="left-pill">${ic('hour', 's18')}${t('Computer time left: 1 h 20 min', 'कंप्यूटर का बाकी समय: 1 घंटा 20 मिनट')}</div></div></div>
      <div class="lbar"><span class="pill">${ic('power', 's18')}${t('Shut down', 'बंद करें')}</span><span class="pill">${ic('a11y', 's18')}${t('Accessibility', 'सुलभता')}</span>
        <span class="r"><span class="pill"><b>${HI ? 'हि' : 'EN'}</b></span><span class="pill">${ic('wifi', 's18')}${ic('bat', 's18')}72%</span></span></div></div>`;
  }

  function settings() {
    const days = HI ? ['सोमवार', 'मंगलवार', 'बुधवार', 'गुरुवार', 'शुक्रवार', 'शनिवार', 'रविवार'] : ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
    const rng = [[16, 20], [16, 20], [16, 20], [16, 20], [16, 20], [9, 20], [10, 18]];
    const fmt = (h) => HI ? (h < 12 ? `सुबह ${h}:00` : h < 17 ? `दोपहर ${h - 12}:00` : `शाम ${h - 12}:00`) : `${h > 12 ? h - 12 : h}:00 ${h < 12 ? 'am' : 'pm'}`;
    const allowed = { browser: 1, books: 1, ask: 1, wiki: 1, python: 1, blocks: 1, files: 1, notes: 1, calc: 0, settings: 1 };
    const navs = [['wifi', 'Wi-Fi', 'वाई-फ़ाई'], ['bt', 'Bluetooth', 'ब्लूटूथ'], ['display', 'Display', 'डिस्प्ले'], ['lang', 'Language', 'भाषा'], ['shield', 'Parental controls', 'अभिभावक नियंत्रण', 1], ['info', 'About Khoj OS', 'खोज OS के बारे में']];
    return `<div class="wall">${wallpaper()}</div>
    <div class="win settings">${titlebar('settings', t('Settings', 'सेटिंग्स'))}
      <div class="wrap"><nav><div class="field">${ic('search', 's18')}${t('Search settings', 'सेटिंग्स खोजो')}</div>
        ${navs.map(([i, en, hi, sel]) => `<a class="${sel ? 'sel' : ''}">${ic(i)}<span>${t(en, hi)}</span>${sel ? ic('lock', 'lk') : ''}</a>`).join('')}</nav>
      <main>
        <div class="ph"><div><h2>${t('Parental controls', 'अभिभावक नियंत्रण')}</h2><p>${t('Rules for this computer. Only a guardian can change them.', 'इस कंप्यूटर के नियम। इन्हें केवल अभिभावक बदल सकते हैं।')}</p></div>
          <div class="unl"><span class="chip">${ic('shield', 's16')}${t('Unlocked with guardian PIN, 9 min left', 'अभिभावक पिन से खुला, 9 मिनट बाकी')}</span><span class="btn outline">${ic('lock', 's16')}${t('Lock now', 'अभी लॉक करें')}</span></div></div>
        <div class="card link"><span class="round">${ic('phone', 's18')}</span><div><h3>${t('Linked to the Khoj Family app on a parent\'s phone', 'माता-पिता के फ़ोन पर Khoj Family ऐप से जुड़ा')}</h3><div class="sub">${t('Last synced at 4:12 pm. Rules changed on the phone show here too.', 'आख़िरी बार शाम 4:12 पर सिंक हुआ। फ़ोन पर बदले नियम यहाँ भी दिखते हैं।')}</div></div><span class="btn text">${t('Unlink', 'अलग करें')}</span></div>
        <div class="cols">
          <div class="coll"><div class="card hours"><div class="hd"><h3>${t('Run hours', 'चलने का समय')}</h3><span class="sub">${t('Outside these hours, the lock screen shows.', 'इसके बाहर लॉक स्क्रीन दिखेगी।')}</span></div>
            ${days.map((d, i) => `<div class="row"><span class="d">${d}</span><span class="rng">${fmt(rng[i][0])} ${t('to', 'से')} ${fmt(rng[i][1])}${HI ? ' तक' : ''}</span><span class="tlz"><i style="left:${(rng[i][0] - 6) / 16 * 100}%;width:${(rng[i][1] - rng[i][0]) / 16 * 100}%"></i></span></div>`).join('')}
            <div class="axis"><div></div><div></div><div><span>6</span><span>10</span><span>14</span><span>18</span><span>22</span></div></div></div>
            <div class="card"><div class="setrow"><span class="tx"><h3>${t('SafeSearch', 'सेफ़सर्च')}</h3><div class="sub">${t('Hides adult results in the browser and Wikipedia', 'ब्राउज़र और विकिपीडिया में वयस्क नतीजे छिपाता है')}</div></span><span class="toggle on"></span></div>
              <div class="setrow" style="border-top:1px solid var(--outline-v)"><span class="tx"><h3>${t('Exam mode', 'परीक्षा मोड')}</h3><div class="sub">${t('Turns off the tutor during exams', 'परीक्षा के दिनों में ट्यूटर बंद रहता है')}</div></span><span class="toggle"></span></div></div></div>
          <div class="colr">
            <div class="card"><div class="setrow"><span class="tx"><h3>${t('Daily limit', 'रोज़ की सीमा')}</h3><div class="sub">${t('Used today: 40 min', 'आज इस्तेमाल: 40 मिनट')}</div></span><span class="stepper"><span>${ic('minus', 's16')}</span><b>${t('2 h', '2 घंटे')}</b><span>${ic('plus', 's16')}</span></span></div>
              <div class="setrow" style="border-top:1px solid var(--outline-v)"><span class="tx"><h3>${t('Install lock', 'इंस्टॉल लॉक')}</h3><div class="sub">${t('New apps need the guardian PIN', 'नए ऐप के लिए अभिभावक पिन ज़रूरी')}</div></span><span class="toggle on"></span></div></div>
            <div class="card apps-card"><h3>${t('Allowed apps', 'चलने वाले ऐप')}</h3><div class="ag">
              ${order.map((k) => `<div class="ai">${app(k, 24)}<span class="nm">${names[k]}</span><span class="toggle ${allowed[k] ? 'on' : ''}"></span></div>`).join('')}</div></div>
          </div></div>
      </main></div></div>`;
  }

  // ---------- compose ----------
  let html = defs;
  if (SCREEN === 'desktop') html += desktopBase() + shelf();
  else if (SCREEN === 'launcher') html += desktopBase({ askInactive: true }) + launcher() + shelf({ launcher: true, active: '' });
  else if (SCREEN === 'quick-settings') html += desktopBase({ askInactive: true }) + quickSettings() + shelf({ qs: true, active: '' });
  else if (SCREEN === 'notifications') html += desktopBase({ askInactive: true }) + notifications() + shelf({ nc: true, active: '' });
  else if (SCREEN === 'lock') html += lock();
  else if (SCREEN === 'settings') html += settings() + shelf({ running: ['books', 'ask', 'settings'], active: 'settings' });
  document.body.innerHTML = html;
})();
