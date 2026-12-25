// Abhrak mockup shell. Each page sets <html data-screen="..." lang="..."> and this
// script draws the wallpaper, icons, taskbar, windows and flyouts for it.
(function () {
  const html = document.documentElement;
  const screen = html.dataset.screen || 'desktop';
  const lang = html.lang === 'hi' ? 'hi' : 'en';
  if (html.dataset.fx === 'low') html.classList.add('lowfx');

  // ---------- strings ----------
  const S = {
    en: {
      apps: { browser: 'Browser', books: 'Books', ask: 'Ask', wiki: 'Wikipedia', python: 'Python', blocks: 'Blocks', files: 'Files', settings: 'Settings', calc: 'Calculator', notes: 'Notes', atlas: 'Atlas', typing: 'Typing' },
      left: '1 h 20 min', leftSub: 'left today', lang: 'EN', langSub: 'हिंदी', time: '4:35 pm', date: 'Tue, 14 Jul 2026',
    },
    hi: {
      apps: { browser: 'ब्राउज़र', books: 'किताबें', ask: 'पूछें', wiki: 'विकिपीडिया', python: 'पाइथन', blocks: 'ब्लॉक्स', files: 'फ़ाइलें', settings: 'सेटिंग्स', calc: 'कैलकुलेटर', notes: 'नोट्स', atlas: 'एटलस', typing: 'टाइपिंग' },
      left: '1 घं 20 मि', leftSub: 'आज बाकी', lang: 'हि', langSub: 'EN', time: 'शाम 4:35', date: 'मंगल, 14 जुलाई',
    },
  }[lang];

  // ---------- seeded random ----------
  const rng = (seed) => () => { seed |= 0; seed = (seed + 0x6d2b79f5) | 0; let t = Math.imul(seed ^ (seed >>> 15), 1 | seed); t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t; return ((t ^ (t >>> 14)) >>> 0) / 4294967296; };

  // ---------- wallpaper: Sahyadri, layered basalt ridges with flat tops ----------
  function ridge(base, amp, seed, flat) {
    const r = rng(seed);
    const p = [r(), r(), r(), r(), r()].map((v) => v * 6.283);
    let d = 'M-20 800';
    for (let x = -20; x <= 1390; x += 5) {
      const n = 0.52 * Math.sin(x / 236 + p[0]) + 0.27 * Math.sin(x / 113 + p[1]) + 0.13 * Math.sin(x / 51 + p[2]) + 0.055 * Math.sin(x / 21 + p[3]) + 0.025 * Math.sin(x / 8.5 + p[4]);
      let h = (n + 0.97) / 1.94;
      if (h > flat) h = flat + (h - flat) * 0.12; // Deccan trap mesas
      d += ` L${x} ${(base - amp * h).toFixed(1)}`;
    }
    return d + ' L1390 800 Z';
  }
  function wallpaper() {
    const layers = [[452, 92, 11, 0.8], [494, 96, 23, 0.74], [540, 104, 37, 0.86], [592, 112, 41, 0.7], [650, 118, 53, 0.82], [716, 124, 67, 0.76]];
    const L = { sky: [['0', '#9DBEEB'], ['.42', '#CADBF3'], ['.66', '#EDE6DC'], ['.8', '#F6E2C6']], ridge: [['#B9CAE6', '#CCD8EC'], ['#98B1DC', '#B3C5E4'], ['#7393CD', '#90A9D8'], ['#4D73B8', '#6C8AC8'], ['#2C559F', '#4366AC'], ['#163A80', '#1C3F86']], haze: '#EEF2FA', ring: '#FFFFFF' };
    const D = { sky: [['0', '#050A1A'], ['.45', '#0D1838'], ['.7', '#1A2A5E'], ['.85', '#28397A']], ridge: [['#2A3A76', '#2B3B72'], ['#213068', '#22305F'], ['#1A2757', '#1A254F'], ['#141F48', '#131C40'], ['#0E1737', '#0E1532'], ['#090F27', '#070B1E']], haze: '#2A3B7C', ring: '#A9C0FF' };
    const sun = { x: 1012, y: 300 };
    const grad = (id, stops, x2 = 0, y2 = 1) => `<linearGradient id="${id}" x1="0" y1="0" x2="${x2}" y2="${y2}">${stops.map(([o, c]) => `<stop offset="${o}" stop-color="${c}"/>`).join('')}</linearGradient>`;
    function scene(T, k) {
      let s = `<g class="wp-${k}">`;
      s += `<rect width="1366" height="800" fill="url(#${k}-sky)"/>`;
      s += `<circle cx="${sun.x}" cy="${sun.y}" r="330" fill="url(#${k}-glow)"/>`;
      // compass rings around the sun or moon
      [[96, 0.34], [146, 0.24], [206, 0.15], [282, 0.09]].forEach(([r, o]) => { s += `<circle cx="${sun.x}" cy="${sun.y}" r="${r}" fill="none" stroke="${T.ring}" stroke-opacity="${k === 'dark' ? o * 0.7 : o}" stroke-width="1.2"/>`; });
      [0, 90, 180, 270].forEach((a) => { s += `<rect x="${sun.x - 1.6}" y="${sun.y - 214}" width="3.2" height="16" rx="1.6" fill="${T.ring}" fill-opacity="${k === 'dark' ? 0.22 : 0.4}" transform="rotate(${a} ${sun.x} ${sun.y})"/>`; });
      if (k === 'light') {
        s += `<circle cx="${sun.x}" cy="${sun.y}" r="56" fill="url(#light-sun)"/>`;
        const birds = [[880, 250, 1], [902, 236, 0.8], [925, 258, 0.9], [858, 268, 0.7], [946, 242, 0.65]];
        birds.forEach(([x, y, sc]) => { s += `<path d="M${x} ${y}q${5 * sc} ${-4 * sc} ${10 * sc} 0q${5 * sc} ${-4 * sc} ${10 * sc} 0" fill="none" stroke="#2E4A82" stroke-opacity=".45" stroke-width="1.4" stroke-linecap="round"/>`; });
      } else {
        const r = rng(5);
        for (let i = 0; i < 190; i++) { const x = r() * 1366, y = r() * 470; const rr = 0.35 + r() * r() * 1.25; s += `<circle cx="${x.toFixed(1)}" cy="${y.toFixed(1)}" r="${rr.toFixed(2)}" fill="#fff" fill-opacity="${(0.25 + r() * 0.7).toFixed(2)}"/>`; }
        s += `<circle cx="${sun.x}" cy="${sun.y}" r="40" fill="url(#dark-moon)"/>`;
        s += `<circle cx="${sun.x - 12}" cy="${sun.y - 8}" r="7" fill="#9FB0D6" fill-opacity=".18"/><circle cx="${sun.x + 10}" cy="${sun.y + 12}" r="4.5" fill="#9FB0D6" fill-opacity=".16"/>`;
      }
      layers.forEach(([base, amp, seed, flat], i) => {
        const d = ridge(base, amp, seed + (k === 'dark' ? 0 : 0), flat);
        s += `<path d="${d}" fill="url(#${k}-r${i})"/>`;
        if (k === 'dark' && i > 0 && i < 5) s += `<path d="${d}" fill="none" stroke="#86A6FF" stroke-opacity="${0.22 - i * 0.03}" stroke-width="1.1"/>`;
        if (i < layers.length - 1) {
          const y0 = base - amp * 0.32, y1 = layers[i + 1][0] - layers[i + 1][1] * 0.1;
          s += `<rect x="-20" y="${y0}" width="1410" height="${y1 - y0}" fill="url(#${k}-haze)"/>`;
        }
        if (k === 'dark' && i >= 3) {
          const r = rng(100 + i);
          for (let c = 0; c < 7; c++) {
            const cx = 60 + r() * 1250, cy = base - amp * 0.18 + r() * 40;
            for (let j = 0; j < 3 + Math.floor(r() * 5); j++) s += `<circle cx="${(cx + (r() - 0.5) * 34).toFixed(1)}" cy="${(cy + (r() - 0.5) * 10).toFixed(1)}" r="${(0.7 + r() * 0.9).toFixed(2)}" fill="#FFC861" fill-opacity="${(0.45 + r() * 0.5).toFixed(2)}"/>`;
          }
        }
      });
      return s + '</g>';
    }
    let defs = '<defs>';
    for (const [k, T] of [['light', L], ['dark', D]]) {
      defs += grad(`${k}-sky`, T.sky);
      T.ridge.forEach(([a, b], i) => { defs += grad(`${k}-r${i}`, [['0', a], ['1', b]]); });
      defs += `<linearGradient id="${k}-haze" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${T.haze}" stop-opacity="0"/><stop offset="1" stop-color="${T.haze}" stop-opacity="${k === 'dark' ? 0.42 : 0.62}"/></linearGradient>`;
    }
    defs += `<radialGradient id="light-glow"><stop offset="0" stop-color="#FFF3D2" stop-opacity=".95"/><stop offset=".35" stop-color="#FCE7C0" stop-opacity=".45"/><stop offset="1" stop-color="#FCE7C0" stop-opacity="0"/></radialGradient>`;
    defs += `<radialGradient id="light-sun"><stop offset="0" stop-color="#FFFDF5"/><stop offset=".7" stop-color="#FFF1C9"/><stop offset="1" stop-color="#FFDFA0"/></radialGradient>`;
    defs += `<radialGradient id="dark-glow"><stop offset="0" stop-color="#7F9BFF" stop-opacity=".40"/><stop offset=".4" stop-color="#4C66C8" stop-opacity=".16"/><stop offset="1" stop-color="#4C66C8" stop-opacity="0"/></radialGradient>`;
    defs += `<radialGradient id="dark-moon" cx=".42" cy=".4"><stop offset="0" stop-color="#FAFBFF"/><stop offset=".8" stop-color="#DCE4F7"/><stop offset="1" stop-color="#C3CFEC"/></radialGradient>`;
    defs += '</defs>';
    return `<svg class="wallpaper" viewBox="0 0 1366 768" preserveAspectRatio="xMidYMid slice" aria-hidden="true">${defs}${scene(L, 'light')}${scene(D, 'dark')}</svg>`;
  }

  // ---------- UI icons (24 grid, stroked) ----------
  const I = {
    wifi: '<path d="M2.8 9.2a13.6 13.6 0 0 1 18.4 0"/><path d="M5.8 12.5a9.2 9.2 0 0 1 12.4 0"/><path d="M8.8 15.8a4.8 4.8 0 0 1 6.4 0"/><circle cx="12" cy="19" r="1.2" class="fill"/>',
    volume: '<path d="M4 9.5h3.2L11.5 6v12l-4.3-3.5H4z"/><path d="M15 9.2a4 4 0 0 1 0 5.6"/><path d="M17.6 6.6a7.7 7.7 0 0 1 0 10.8"/>',
    battery: '<rect x="2.5" y="7.2" width="17" height="9.6" rx="2.4"/><path d="M21.5 10.5v3"/><rect x="4.6" y="9.3" width="10.4" height="5.4" rx="1.1" class="fill"/>',
    bell: '<path d="M6.5 16.5V11a5.5 5.5 0 0 1 11 0v5.5l1.5 1.5H5z"/><path d="M10 20.5h4"/>',
    search: '<circle cx="10.5" cy="10.5" r="6"/><path d="M15 15l5 5"/>',
    right: '<path d="M9.5 6l6 6-6 6"/>', left: '<path d="M14.5 6l-6 6 6 6"/>', down: '<path d="M6 9.5l6 6 6-6"/>', up: '<path d="M6 14.5l6-6 6 6"/>',
    back: '<path d="M19 12H5.5"/><path d="M11 6l-6 6 6 6"/>', fwd: '<path d="M5 12h13.5"/><path d="M13 6l6 6-6 6"/>',
    x: '<path d="M6.5 6.5l11 11M17.5 6.5l-11 11"/>',
    power: '<path d="M12 3.5v8"/><path d="M7 6.5a7.5 7.5 0 1 0 10 0"/>',
    gear: '<circle cx="12" cy="12" r="3"/><path d="M19.4 13.5a7.6 7.6 0 0 0 0-3l2-1.5-2-3.4-2.3 1a7.6 7.6 0 0 0-2.6-1.5L14.2 2.6h-4l-.3 2.5a7.6 7.6 0 0 0-2.6 1.5l-2.3-1-2 3.4 2 1.5a7.6 7.6 0 0 0 0 3l-2 1.5 2 3.4 2.3-1a7.6 7.6 0 0 0 2.6 1.5l.3 2.5h4l.3-2.5a7.6 7.6 0 0 0 2.6-1.5l2.3 1 2-3.4z"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2M12 19.5v2M2.5 12h2M19.5 12h2M5.3 5.3l1.4 1.4M17.3 17.3l1.4 1.4M5.3 18.7l1.4-1.4M17.3 6.7l1.4-1.4"/>',
    moon: '<path d="M19.5 14.5A8 8 0 0 1 9.5 4.5a8 8 0 1 0 10 10z"/>',
    night: '<path d="M12 3.5v1.5M4.5 12H3M21 12h-1.5M6.6 6.6l-1-1M18.4 5.6l-1 1"/><path d="M7.5 15a4.5 4.5 0 1 1 9 0"/><path d="M4 18.5h16"/>',
    focus: '<circle cx="12" cy="12" r="8.5"/><circle cx="12" cy="12" r="4.5"/><circle cx="12" cy="12" r="1" class="fill"/>',
    keyboard: '<rect x="2.5" y="6" width="19" height="12" rx="2.5"/><path d="M6 9.5h1M9.5 9.5h1M13 9.5h1M16.5 9.5h1M6 12.5h1M17 12.5h1M8.5 15h7"/><path d="M10 12.5h4"/>',
    textsize: '<path d="M3.5 18L8 6.5 12.5 18M5 14.5h6"/><path d="M14 18l3.3-8 3.2 8M15 15.5h4.6"/>',
    lock: '<rect x="5" y="10.5" width="14" height="10" rx="2.2"/><path d="M8 10.5V7.8a4 4 0 0 1 8 0v2.7"/><circle cx="12" cy="15.5" r="1.3" class="fill"/>',
    unlock: '<rect x="5" y="10.5" width="14" height="10" rx="2.2"/><path d="M8 10.5V7.8a4 4 0 0 1 7.6-1.7"/><circle cx="12" cy="15.5" r="1.3" class="fill"/>',
    shield: '<path d="M12 3l7.5 3v5.5c0 4.6-3.1 8.2-7.5 9.5-4.4-1.3-7.5-4.9-7.5-9.5V6z"/><path d="M8.8 12.2l2.2 2.2 4.4-4.6"/>',
    clock: '<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/>',
    hourglass: '<path d="M7 3.5h10M7 20.5h10"/><path d="M8 3.5c0 4.5 8 4.5 8 8.5s-8 4-8 8.5M16 3.5c0 4.5-8 4.5-8 8.5s8 4 8 8.5"/>',
    copy: '<rect x="8.5" y="8.5" width="11" height="11" rx="2"/><path d="M15.5 8.5V6.5a2 2 0 0 0-2-2h-7a2 2 0 0 0-2 2v7a2 2 0 0 0 2 2h2"/>',
    speaker: '<path d="M4 9.5h3.2L11.5 6v12l-4.3-3.5H4z"/><path d="M15 9.2a4 4 0 0 1 0 5.6"/><path d="M17.6 6.6a7.7 7.7 0 0 1 0 10.8"/>',
    save: '<path d="M6 3.5h9l3.5 3.5v13.5H6z"/><path d="M9 3.5V8h5.5"/><path d="M9 13h6M9 16.5h6"/>',
    send: '<path d="M5 12h13"/><path d="M12.5 6l6 6-6 6"/>',
    offline: '<path d="M12 3l7.5 3v5.5c0 4.6-3.1 8.2-7.5 9.5-4.4-1.3-7.5-4.9-7.5-9.5V6z"/><path d="M8.8 12.2l2.2 2.2 4.4-4.6"/>',
    plus: '<path d="M12 5.5v13M5.5 12h13"/>', minus: '<path d="M5.5 12h13"/>', check: '<path d="M5 12.5l4.5 4.5L19 7.5"/>',
    monitor: '<rect x="3" y="4.5" width="18" height="12" rx="2"/><path d="M9 20h6M12 16.5V20"/>',
    palette: '<path d="M12 3.5a8.5 8.5 0 1 0 0 17c1.4 0 1.8-1 1.3-2-.6-1.2.1-2.5 1.5-2.5H17a3.5 3.5 0 0 0 3.5-3.5c0-5-3.8-9-8.5-9z"/><circle cx="7.8" cy="11" r="1.2" class="fill"/><circle cx="10.5" cy="7.2" r="1.2" class="fill"/><circle cx="15" cy="7.6" r="1.2" class="fill"/>',
    grid: '<rect x="4" y="4" width="6.5" height="6.5" rx="1.6"/><rect x="13.5" y="4" width="6.5" height="6.5" rx="1.6"/><rect x="4" y="13.5" width="6.5" height="6.5" rx="1.6"/><rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1.6"/>',
    user: '<circle cx="12" cy="8.5" r="4"/><path d="M4.5 20.5c.8-3.8 3.8-6 7.5-6s6.7 2.2 7.5 6"/>',
    globe: '<circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17"/><path d="M12 3.5c2.4 2.5 3.5 5.3 3.5 8.5s-1.1 6-3.5 8.5c-2.4-2.5-3.5-5.3-3.5-8.5s1.1-6 3.5-8.5z"/>',
    access: '<circle cx="12" cy="5" r="1.8"/><path d="M5 8.5c2.3.7 4.6 1 7 1s4.7-.3 7-1"/><path d="M12 9.5v5l-3 6M12 14.5l3 6"/>',
    update: '<path d="M19.5 12a7.5 7.5 0 0 1-13.4 4.6"/><path d="M4.5 12a7.5 7.5 0 0 1 13.4-4.6"/><path d="M18.5 3.5v4.2h-4.2M5.5 20.5v-4.2h4.2"/>',
    edit: '<path d="M14.5 5.5l4 4L8.5 19.5H4.5v-4z"/>',
    bookmark: '<path d="M7 3.5h10v17l-5-3.5-5 3.5z"/>',
    zoomout: '<circle cx="10.5" cy="10.5" r="6"/><path d="M15 15l5 5M8 10.5h5"/>',
    more: '<circle cx="6" cy="12" r="1.3" class="fill"/><circle cx="12" cy="12" r="1.3" class="fill"/><circle cx="18" cy="12" r="1.3" class="fill"/>',
    book: '<path d="M12 6.5C10 5 7 4.5 3.5 5v13c3.5-.5 6.5 0 8.5 1.5 2-1.5 5-2 8.5-1.5V5C17 4.5 14 5 12 6.5z"/><path d="M12 6.5v13"/>',
    eye: '<path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z"/><circle cx="12" cy="12" r="3"/>',
  };
  const ic = (n, cls = '') => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${I[n]}</svg>`;

  // ---------- app tiles (48 grid): a rounded square with a dog-eared corner ----------
  const P = 'M13 3H32a3 3 0 0 1 2.1.9l10 10A3 3 0 0 1 45 16V35a10 10 0 0 1-10 10H13A10 10 0 0 1 3 35V13A10 10 0 0 1 13 3z';
  const FOLD = 'M33.2 3.3V11.2a3.6 3.6 0 0 0 3.6 3.6h7.9z';
  const tileGrad = {
    books: ['#FFA94D', '#E8652A'], ask: ['#2CCDB8', '#0B8378'], wiki: ['#FBFCFE', '#D5DBE5'], python: ['#3D7BEA', '#1A3F9E'],
    blocks: ['#A774F2', '#6A36C9'], files: ['#4CC6F7', '#0D7FC4'], settings: ['#8A95A8', '#4B5569'], calc: ['#424B60', '#1B2030'],
    notes: ['#4FD583', '#139B4C'], atlas: ['#FF7A86', '#D23A55'], typing: ['#FFD45C', '#EBA614'], guard: ['#3D72D6', '#123D8F'], update: ['#4E8EF0', '#1E58C2'],
  };
  const W = 'fill="none" stroke="#fff" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"';
  const glyph = {
    books: `<path d="M23.5 17c-3-2.3-7-2.9-10.5-2.3v17.5c3.5-.6 7.5 0 10.5 2.3 3-2.3 7-2.9 10.5-2.3V14.7c-3.5-.6-7.5 0-10.5 2.3z" fill="#fff" fill-opacity=".22" ${W.slice(12)}/><path d="M23.5 17v17.5" ${W}/>`,
    ask: `<path d="M12.5 16.5a3.5 3.5 0 0 1 3.5-3.5h14a3.5 3.5 0 0 1 3.5 3.5v9.5a3.5 3.5 0 0 1-3.5 3.5h-7l-5.8 4.6v-4.6H16a3.5 3.5 0 0 1-3.5-3.5z" fill="#fff"/><path d="M23 15.6l1.5 3.9 3.9 1.5-3.9 1.5-1.5 3.9-1.5-3.9-3.9-1.5 3.9-1.5z" fill="#0B8378"/>`,
    wiki: `<g fill="none" stroke="#2B3242" stroke-width="2.2" stroke-linecap="round"><circle cx="23.5" cy="25" r="10.5"/><ellipse cx="23.5" cy="25" rx="4.6" ry="10.5"/><path d="M13.5 21.5h20M13.5 28.5h20"/></g>`,
    python: `<path d="M15 33c0-3.6 2.6-5.6 6.2-5.6h4.6c3.6 0 6.2-2 6.2-5.4s-2.6-5.4-6.2-5.4h-3.6" fill="none" stroke="#fff" stroke-width="3.4" stroke-linecap="round"/><circle cx="20.4" cy="16.6" r="4" fill="#FFD45C"/><circle cx="19.6" cy="15.9" r="1" fill="#1A3F9E"/>`,
    blocks: `<path d="M12 16a2 2 0 0 1 2-2h4l1.5 1.5h3L24 14h4a2 2 0 0 1 2 2v3a2 2 0 0 1-2 2H14a2 2 0 0 1-2-2z" fill="#fff"/><path d="M12 25a2 2 0 0 1 2-2h4l1.5 1.5h3L24 23h10a2 2 0 0 1 2 2v3a2 2 0 0 1-2 2H14a2 2 0 0 1-2-2z" fill="#fff" fill-opacity=".85"/><path d="M12 34a2 2 0 0 1 2-2h4l1.5 1.5h3L24 32h1a2 2 0 0 1 2 2v1.5a2 2 0 0 1-2 2H14a2 2 0 0 1-2-2z" fill="#fff" fill-opacity=".65"/>`,
    files: `<path d="M11.5 18a2.8 2.8 0 0 1 2.8-2.8h5.4l2.8 2.8h9.2a2.8 2.8 0 0 1 2.8 2.8V33a2.8 2.8 0 0 1-2.8 2.8H14.3A2.8 2.8 0 0 1 11.5 33z" fill="#fff" fill-opacity=".55"/><path d="M11.5 22.5h23V33a2.8 2.8 0 0 1-2.8 2.8H14.3A2.8 2.8 0 0 1 11.5 33z" fill="#fff"/>`,
    settings: `<circle cx="23.5" cy="25" r="8.7" fill="none" stroke="#fff" stroke-width="4.6" stroke-dasharray="3.42 3.41"/><circle cx="23.5" cy="25" r="6.6" fill="none" stroke="#fff" stroke-width="3"/>`,
    calc: `<rect x="13" y="13" width="21" height="7" rx="1.8" fill="#8FE3D6"/><g fill="#fff" fill-opacity=".9"><rect x="13" y="23.5" width="5.6" height="5.2" rx="1.3"/><rect x="20.7" y="23.5" width="5.6" height="5.2" rx="1.3"/><rect x="13" y="30.8" width="5.6" height="5.2" rx="1.3"/><rect x="20.7" y="30.8" width="5.6" height="5.2" rx="1.3"/></g><rect x="28.4" y="23.5" width="5.6" height="12.5" rx="1.3" fill="#FFC23D"/>`,
    notes: `<rect x="13" y="12" width="18" height="23.5" rx="2.4" fill="#fff"/><path d="M17 18.5h10M17 23h10M17 27.5h6" stroke="#139B4C" stroke-opacity=".55" stroke-width="1.8" stroke-linecap="round"/><path d="M25.5 34.5l9-9" stroke="#FFD45C" stroke-width="3.6" stroke-linecap="round"/><path d="M24.6 35.4l.9-.9" stroke="#3A2A0A" stroke-width="3.6" stroke-linecap="round"/>`,
    atlas: `<path d="M12.5 16.5l7-2.5 8 2.5 7-2.5v18.5l-7 2.5-8-2.5-7 2.5z" fill="#fff" fill-opacity=".9"/><path d="M19.5 14v18.5M27.5 16.5V35" stroke="#D23A55" stroke-opacity=".5" stroke-width="1.6"/><circle cx="23.5" cy="23" r="2.2" fill="#D23A55"/>`,
    typing: `<rect x="10.5" y="17" width="26" height="16.5" rx="3" fill="#3A2A0A" fill-opacity=".85"/><g fill="#FFD45C"><rect x="14" y="20.5" width="3" height="3" rx=".8"/><rect x="19" y="20.5" width="3" height="3" rx=".8"/><rect x="24" y="20.5" width="3" height="3" rx=".8"/><rect x="29" y="20.5" width="3" height="3" rx=".8"/><rect x="16.5" y="27" width="13" height="3" rx=".8"/></g>`,
    guard: `<path d="M23.5 12.5l9 3.6v6.6c0 5.5-3.7 9.7-9 11.3-5.3-1.6-9-5.8-9-11.3v-6.6z" fill="#fff"/><path d="M19.6 23.6l2.7 2.7 5.4-5.6" fill="none" stroke="#123D8F" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"/>`,
    update: `<path d="M32 24.5a8.5 8.5 0 0 1-15.2 5.2M15 24.5a8.5 8.5 0 0 1 15.2-5.2" ${W}/><path d="M31 14.8v5h-5M16 34.2v-5h5" ${W}/>`,
  };
  let sprite = '<svg width="0" height="0" style="position:absolute" aria-hidden="true"><defs>';
  sprite += '<linearGradient id="g-sheen" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#fff" stop-opacity=".26"/><stop offset=".5" stop-color="#fff" stop-opacity="0"/><stop offset="1" stop-color="#000" stop-opacity=".08"/></linearGradient>';
  for (const [k, [a, b]] of Object.entries(tileGrad)) sprite += `<linearGradient id="g-${k}" x1="0" y1="0" x2=".5" y2="1"><stop offset="0" stop-color="${a}"/><stop offset="1" stop-color="${b}"/></linearGradient>`;
  sprite += '<linearGradient id="g-khoj" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#1F56B8"/><stop offset="1" stop-color="#0B2A66"/></linearGradient>';
  sprite += '<linearGradient id="g-north" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#5EEAD4"/><stop offset="1" stop-color="#0D9488"/></linearGradient>';
  sprite += '<linearGradient id="g-cover" x1="0" y1="0" x2=".4" y2="1"><stop offset="0" stop-color="#FFB45E"/><stop offset="1" stop-color="#E06A2C"/></linearGradient>';
  sprite += '</defs>';
  for (const k of Object.keys(glyph)) {
    sprite += `<symbol id="t-${k}" viewBox="0 0 48 48"><path d="${P}" transform="translate(0 1)" fill="#0A1430" fill-opacity=".16"/><path d="${P}" fill="url(#g-${k})"/><path d="${P}" fill="url(#g-sheen)"/>${glyph[k]}<path d="M33.2 3.3V11.2a3.6 3.6 0 0 0 3.6 3.6h7.9z" transform="translate(-.6 .8)" fill="#0A1430" fill-opacity=".18"/><path d="${FOLD}" fill="${k === 'wiki' ? '#C3CAD6' : '#fff'}" fill-opacity="${k === 'wiki' ? 1 : 0.5}"/></symbol>`;
  }
  // Browser keeps the Khoj browser's own round compass mark.
  sprite += `<symbol id="t-browser" viewBox="0 0 48 48"><circle cx="24" cy="25" r="21" fill="#0A1430" fill-opacity=".16"/><circle cx="24" cy="24" r="21" fill="url(#g-khoj)"/><circle cx="24" cy="24" r="15.6" fill="none" stroke="#fff" stroke-opacity=".9" stroke-width="2"/><g fill="#fff" fill-opacity=".9"><rect x="23" y="5.5" width="2" height="4" rx="1"/><rect x="23" y="38.5" width="2" height="4" rx="1"/><rect x="5.5" y="23" width="4" height="2" rx="1"/><rect x="38.5" y="23" width="4" height="2" rx="1"/></g><g transform="rotate(35 24 24)"><path d="M24 11l4 13h-8z" fill="url(#g-north)"/><path d="M24 37l4-13h-8z" fill="#E6EEF9"/></g><circle cx="24" cy="24" r="2.3" fill="#0B2A66" stroke="#fff" stroke-width="1"/></symbol>`;
  // Book cover for citations
  sprite += `<symbol id="cover-sci" viewBox="0 0 38 50"><rect width="38" height="50" rx="3" fill="url(#g-cover)"/><rect width="5" height="50" rx="2" fill="#B44A17" fill-opacity=".55"/><text x="21.5" y="15" text-anchor="middle" font-family="Noto Sans Devanagari" font-size="7.6" font-weight="600" fill="#fff">विज्ञान</text><text x="21.5" y="38" text-anchor="middle" font-family="Noto Sans Devanagari" font-size="17" font-weight="600" fill="#fff">7</text><circle cx="21.5" cy="23.5" r="2" fill="none" stroke="#fff" stroke-opacity=".7" stroke-width="1"/></symbol>`;
  sprite += '</svg>';
  const tile = (k, cls = '') => `<svg class="tile ${cls}" viewBox="0 0 48 48" aria-hidden="true"><use href="#t-${k}"/></svg>`;

  // Launcher: the Khoj needle
  const needle = `<svg viewBox="0 0 32 32" aria-hidden="true"><g transform="rotate(35 16 16)"><path d="M16 2.5l5.2 13.5H10.8z" fill="url(#g-north)"/><path d="M16 29.5l5.2-13.5H10.8z" style="fill:var(--accent)"/></g><circle cx="16" cy="16" r="2.4" style="fill:var(--surface)"/></svg>`;

  const ring = (pct, sz = 26, sw = 3) => {
    const r = (sz - sw) / 2, c = 2 * Math.PI * r;
    return `<svg class="ring" viewBox="0 0 ${sz} ${sz}" aria-hidden="true"><circle cx="${sz / 2}" cy="${sz / 2}" r="${r}" fill="none" stroke="currentColor" stroke-opacity=".18" stroke-width="${sw}"/><circle cx="${sz / 2}" cy="${sz / 2}" r="${r}" fill="none" stroke="var(--needle)" stroke-width="${sw}" stroke-linecap="round" stroke-dasharray="${(c * pct).toFixed(2)} ${c.toFixed(2)}" transform="rotate(-90 ${sz / 2} ${sz / 2})"/></svg>`;
  };

  // ---------- taskbar ----------
  const pinned = ['browser', 'books', 'ask', 'wiki', 'python', 'blocks', 'files', 'settings', 'calc', 'notes'];
  function taskbar(o = {}) {
    const running = o.running || [];
    let c = `<button class="tb-btn launcher ${o.start ? 'open-start' : ''}" title="Launcher">${needle}</button>`;
    for (const k of pinned) {
      const f = o.focused === k, r = f || running.includes(k);
      c += `<button class="tb-btn ${f ? 'focused' : ''}" title="${S.apps[k]}">${tile(k)}${r ? '<i class="run"></i>' : ''}</button>`;
    }
    return `<nav class="taskbar">
      <div class="tb-left"><button class="timeleft">${ring(0.53)}<span><b class="num">${S.left}</b><span>${S.leftSub}</span></span></button></div>
      <div class="tb-center">${c}</div>
      <div class="tb-right">
        <button class="lang-btn">${S.lang}<small>${S.langSub}</small></button>
        <button class="tray-pill ${o.qs ? 'active' : ''}">${ic('wifi')}${ic('volume')}${ic('battery')}</button>
        <button class="clock num ${o.nc ? 'active' : ''}"><span>${S.time}</span><span>${S.date}</span></button>
        <button class="bell">${ic('bell')}<i>3</i></button>
      </div></nav>`;
  }

  const caps = `<div class="caps"><button><svg viewBox="0 0 10 10"><path d="M0 5.5h10"/></svg></button><button><svg viewBox="0 0 10 10"><rect x=".5" y=".5" width="9" height="9" rx="1.6"/></svg></button><button><svg viewBox="0 0 10 10"><path d="M.5.5l9 9M9.5.5l-9 9"/></svg></button></div>`;
  const win = (k, title, body, st, cls = '', extra = '') => `<section class="win ${cls}" style="${st}"><header class="titlebar">${tile(k)}<span class="t">${title}</span>${extra}${caps}</header><div class="win-body">${body}</div></section>`;

  // ---------- Books ----------
  const T = {
    en: {
      crumb: ['Science, Class 7', 'Chapter 4: Heat'], q: 'conduct', of: '2 of 5',
      resHead: '5 results', resSub: 'in this book',
      res: [['4.1 Hot and cold', 'p. 41', 'A spoon in hot milk shows how heat moves by <mark>conduct</mark>ion.'], ['4.3 Transfer of heat', 'p. 45', 'This way of moving heat through a solid is called <mark>conduct</mark>ion.'], ['4.3 Transfer of heat', 'p. 46', 'Steel and copper are good <mark>conduct</mark>ors of heat.'], ['4.4 Convection', 'p. 48', 'Unlike <mark>conduct</mark>ion, in convection the water itself moves.'], ['Exercises', 'p. 55', 'Name two good <mark>conduct</mark>ors and two poor <mark>conduct</mark>ors.']],
      head: ['Science', 'Heat'], h: '4.3 Transfer of heat',
      p1: 'Leave a steel spoon in a cup of hot tea and, after a while, the handle feels warm too. Heat has moved from the hot end of the spoon to the cold end. This way of moving heat through a solid, from one particle to the next, is called <mark class="now">conduct</mark>ion.',
      act: 'Activity 4.4', actP: 'Stick a few pins to a metal strip with wax and heat one end over a candle. Watch what happens to the pins.',
      fig: 'Fig. 4.6 The pins fall one by one as heat travels along the strip.', heat: 'heat travels this way',
      p2: 'Materials that let heat pass through them easily, such as steel, copper and aluminium, are good <mark>conduct</mark>ors of heat. Wood, plastic and air are poor <mark>conduct</mark>ors. They are called insulators.',
      page: '45', title: 'Books',
    },
    hi: {
      crumb: ['विज्ञान, कक्षा 7', 'अध्याय 4: ऊष्मा'], q: 'चालन', of: '5 में से 2',
      resHead: '5 परिणाम', resSub: 'इस किताब में',
      res: [['4.1 गरम और ठंडा', 'पृ. 41', 'गरम दूध में रखी चम्मच से पता चलता है कि <mark>चालन</mark> कैसे होता है।'], ['4.3 ऊष्मा का स्थानांतरण', 'पृ. 45', 'ठोस में ऊष्मा का इस तरह जाना <mark>चालन</mark> कहलाता है।'], ['4.3 ऊष्मा का स्थानांतरण', 'पृ. 46', 'स्टील और ताँबे में <mark>चालन</mark> जल्दी होता है।'], ['4.4 संवहन', 'पृ. 48', '<mark>चालन</mark> के उलट, संवहन में पानी खुद ऊपर-नीचे होता है।'], ['अभ्यास', 'पृ. 55', '<mark>चालन</mark> के दो उदाहरण अपने घर से लिखिए।']],
      head: ['विज्ञान', 'ऊष्मा'], h: '4.3 ऊष्मा का स्थानांतरण',
      p1: 'गरम चाय के कप में स्टील की चम्मच छोड़ दें, तो थोड़ी देर में उसका हत्था भी गरम लगने लगता है। ऊष्मा चम्मच के गरम सिरे से ठंडे सिरे तक पहुँच गई है। ठोस में ऊष्मा का एक कण से अगले कण तक इस तरह जाना <mark class="now">चालन</mark> कहलाता है।',
      act: 'क्रियाकलाप 4.4', actP: 'धातु की एक पट्टी पर मोम से कुछ पिनें चिपकाइए और उसका एक सिरा मोमबत्ती पर गरम कीजिए। देखिए पिनों का क्या होता है।',
      fig: 'चित्र 4.6 ऊष्मा पट्टी में आगे बढ़ती है, तो पिनें एक-एक करके गिरती हैं।', heat: 'ऊष्मा इस ओर जाती है',
      p2: 'जिन पदार्थों से ऊष्मा आसानी से गुज़रती है, जैसे स्टील, ताँबा और ऐलुमिनियम, वे ऊष्मा के सुचालक हैं। इनमें <mark>चालन</mark> जल्दी होता है। लकड़ी, प्लास्टिक और हवा ऊष्मा के कुचालक हैं।',
      page: '45', title: 'किताबें',
    },
  }[lang];

  const figure = `<svg viewBox="0 0 384 92" width="100%" aria-hidden="true">
    <defs><linearGradient id="metal" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#D3DAE5"/><stop offset="1" stop-color="#8590A3"/></linearGradient>
    <linearGradient id="flame" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#FFE38A"/><stop offset="1" stop-color="#F28A1E"/></linearGradient></defs>
    <path d="M96 9h196" stroke="#D9822B" stroke-width="1.4" stroke-dasharray="3 3"/><path d="M288 5l6 4-6 4" fill="none" stroke="#D9822B" stroke-width="1.4"/>
    <text x="194" y="6" text-anchor="middle" font-family="Noto Sans Devanagari" font-size="9.5" fill="#B4581A">${T.heat}</text>
    <rect x="336" y="18" width="6" height="68" rx="1" fill="#9AA3B2"/><rect x="318" y="84" width="42" height="6" rx="2" fill="#7D8798"/>
    <rect x="44" y="20" width="298" height="6" rx="1.5" fill="url(#metal)"/>
    ${[0, 1, 2, 3, 4, 5].map((i) => { const x = 116 + i * 38; return `<ellipse cx="${x}" cy="28.5" rx="4.2" ry="3" fill="#F1DFAE"/><path d="M${x} 30v18" stroke="#525A69" stroke-width="1.4"/><circle cx="${x}" cy="49" r="1.6" fill="#525A69"/>`; }).join('')}
    <path d="M84 88l14-5" stroke="#525A69" stroke-width="1.4"/><circle cx="98" cy="83" r="1.6" fill="#525A69"/>
    <path d="M64 33c-6 7-7 12-3 16 4 4 9 1 9-4 0-5-4-6-6-12z" fill="url(#flame)"/><path d="M64.5 49v6" stroke="#3A3A3A" stroke-width="1.2"/>
    <rect x="57" y="55" width="15" height="31" rx="2" fill="#F6F3EE" stroke="#D8D1C5"/>
  </svg>`;

  function books(st, cls) {
    const res = T.res.map(([h, p, s], i) => `<div class="res ${i === 1 ? 'sel' : ''}"><b>${h}<small>${p}</small></b>${s}</div>`).join('');
    const body = `<div class="books-tools">
        <button class="icon-btn">${ic('back')}</button><button class="icon-btn">${ic('fwd')}</button>
        <button class="icon-btn">${ic('book')}</button>
        <div class="field focus">${ic('search')}<span class="q">${T.q}</span><span class="count num">${T.of}</span><button class="icon-btn" style="width:24px;height:24px">${ic('up')}</button><button class="icon-btn" style="width:24px;height:24px">${ic('down')}</button></div>
        <button class="icon-btn">${ic('textsize')}</button><button class="icon-btn">${ic('bookmark')}</button>
      </div>
      <div class="books-main">
        <div class="results"><h3>${T.resHead} <span>${T.resSub}</span></h3>${res}</div>
        <div class="desk"><article class="paper" lang="${lang}">
          <div class="run-head"><span>${T.head[0]}</span><span>${T.head[1]}</span></div>
          <h2>${T.h}</h2><p>${T.p1}</p>
          <div class="activity"><strong>${T.act}</strong><p style="margin:2px 0 4px">${T.actP}</p><figure>${figure}<figcaption>${T.fig}</figcaption></figure></div>
          <p>${T.p2}</p>
        </article></div>
      </div>`;
    const crumb = `<span class="crumb">${ic('right')}${T.crumb[0]}${ic('right')}${T.crumb[1]}</span>`;
    return win('books', T.title, body, st, cls, crumb);
  }

  // ---------- Ask ----------
  const A = {
    en: {
      title: 'Ask', cls: 'Class 7', subj: 'Science', newq: 'New question',
      q: 'Why does a steel spoon get hot when I leave it in tea?',
      a1: 'Heat travels up the spoon by <strong>conduction</strong>. The part in the tea gets hot first. Its particles pass the heat to the particles next to them, and so on, all the way to the handle.',
      a2: 'Steel is a good conductor, so this happens quickly. A wooden or plastic spoon stays cool for longer, because wood and plastic are poor conductors.',
      from: 'From your book', book: 'Science, Class 7', where: 'Chapter 4, Heat, page 45', open: 'Open in Books',
      acts: ['Read aloud', 'Copy', 'Save to Notes'], ph: 'Ask a follow-up question', note: 'Answers come from the NCERT books on this computer. No internet needed.',
    },
    hi: {
      title: 'पूछें', cls: 'कक्षा 7', subj: 'विज्ञान', newq: 'नया सवाल',
      q: 'चाय में रखी स्टील की चम्मच गरम क्यों हो जाती है?',
      a1: 'ऊष्मा चम्मच में <strong>चालन</strong> से ऊपर तक जाती है। चाय में डूबा भाग पहले गरम होता है। उसके कण पास वाले कणों को ऊष्मा देते हैं, और इसी तरह ऊष्मा हत्थे तक पहुँच जाती है।',
      a2: 'स्टील ऊष्मा का सुचालक है, इसलिए ऐसा जल्दी होता है। लकड़ी या प्लास्टिक की चम्मच देर तक ठंडी रहती है, क्योंकि ये कुचालक हैं।',
      from: 'आपकी किताब से', book: 'विज्ञान, कक्षा 7', where: 'अध्याय 4, ऊष्मा, पृष्ठ 45', open: 'किताब में खोलें',
      acts: ['सुनें', 'कॉपी करें', 'नोट्स में रखें'], ph: 'आगे का सवाल पूछें', note: 'जवाब इसी कंप्यूटर पर रखी NCERT किताबों से आते हैं। इंटरनेट नहीं चाहिए।',
    },
  }[lang];
  function ask(st, cls) {
    const body = `<div class="ask-top"><span class="chip">${A.cls}${ic('down')}</span><span class="chip">${A.subj}${ic('down')}</span><button class="btn sm">${ic('plus')}${A.newq}</button></div>
      <div class="convo">
        <div class="q-bubble">${A.q}</div>
        <div class="answer">${tile('ask')}<div>
          <p>${A.a1}</p><p>${A.a2}</p>
          <div class="cite"><svg class="cover" viewBox="0 0 38 50"><use href="#cover-sci"/></svg><div><small>${A.from}</small><b>${A.book}</b><span>${A.where}</span></div><button class="btn sm">${A.open}</button></div>
          <div class="ans-actions"><button>${ic('speaker')}${A.acts[0]}</button><button>${ic('copy')}${A.acts[1]}</button><button>${ic('save')}${A.acts[2]}</button></div>
        </div></div>
      </div>
      <div class="composer"><div class="row"><div class="field">${A.ph}</div><button class="send">${ic('send')}</button></div><p>${ic('offline')}${A.note}</p></div>`;
    return win('ask', A.title, body, st, cls);
  }

  // ---------- flyouts ----------
  function start() {
    const apps = ['browser', 'books', 'ask', 'wiki', 'python', 'blocks', 'files', 'notes', 'calc', 'atlas', 'typing', 'settings'];
    const names = { ...S.apps };
    const recent = [['books', 'Heat', 'Science, Class 7, page 45'], ['ask', 'Why does a steel spoon get hot?', 'Asked 5 min ago'], ['books', 'कठपुतली', 'वसंत, कक्षा 7, पाठ 3'], ['python', 'star_pattern.py', 'Yesterday, 7:40 pm'], ['notes', 'Photosynthesis notes', 'Monday'], ['blocks', 'Maze runner', 'Sunday']];
    return `<div class="fly sheet start">
      <div class="start-search"><div class="field">${ic('search')}Search apps, books and answers</div></div>
      <div class="start-sec"><div class="sec-head"><h3>Pinned</h3><button class="btn">All apps${ic('right')}</button></div>
        <div class="apps">${apps.map((k, i) => `<div class="app ${i === 1 ? 'hover' : ''}">${tile(k)}<span>${names[k]}</span></div>`).join('')}</div></div>
      <div class="start-sec"><div class="sec-head"><h3>Pick up where you left off</h3><button class="btn">More${ic('right')}</button></div>
        <div class="recent">${recent.map(([k, b, s]) => `<div class="rec">${tile(k)}<div><b>${b}</b><span>${s}</span></div></div>`).join('')}</div></div>
      <div class="start-foot"><div class="avatar">M</div><div class="who"><b>Meera Sharma</b><span>Class 7</span></div><div class="spacer"></div>
        <div class="meter"><span><b style="color:var(--ink);font-weight:600">1 h 20 min</b> left today</span><span class="bar"><i style="width:53%"></i></span></div>
        <button class="icon-btn" style="margin-left:14px">${ic('power')}</button></div>
    </div>`;
  }
  function quick() {
    const t = (cls, icon, label, sub, split) => `<div class="qt ${cls}"><div class="face"><span>${ic(icon)}</span>${split ? `<span>${ic('right')}</span>` : ''}</div><span>${label}${sub ? `<small>${sub}</small>` : ''}</span></div>`;
    return `<div class="fly sheet qs">
      <div class="tiles">
        ${t('on', 'wifi', 'Home Wi-Fi', '', true)}
        ${t('', 'night', 'Night light', '', false)}
        ${t('', 'focus', 'Study mode', '', false)}
        ${t('dark-on', 'moon', 'Dark theme', '<span class="only-dark">On</span><span class="only-light">Off</span>', false)}
        ${t('', 'keyboard', 'हिंदी typing', '', true)}
        ${t('', 'textsize', 'Large text', '', false)}
      </div>
      <div class="slider">${ic('sun')}<span class="track"><i style="width:70%"></i><b style="left:70%"></b></span><span class="v num">70</span></div>
      <div class="slider">${ic('volume')}<span class="track"><i style="width:45%"></i><b style="left:45%"></b></span><span class="v num">45</span></div>
      <div class="qs-time">${ring(0.53, 40, 4)}<div><b>1 h 20 min of computer time left</b><span>Today ends at 5:55 pm. Set by your guardian.</span></div></div>
      <div class="qs-foot"><span class="bat">${ic('battery')}<span>72%, about 3 h left</span></span><button class="icon-btn">${ic('edit')}</button><button class="icon-btn">${ic('gear')}</button><button class="icon-btn">${ic('power')}</button></div>
    </div>`;
  }
  function notif() {
    const days = [];
    for (let d = 28; d <= 30; d++) days.push(`<span class="d mute">${d}</span>`);
    for (let d = 1; d <= 31; d++) {
      const dow = (d + 2) % 7; // 1 July 2026 is a Wednesday; Sunday = 0
      const c = [d === 14 ? 'today' : '', d === 17 ? 'ev' : '', d === 24 ? 'ev' : '', dow === 0 ? 'hol' : ''].join(' ');
      days.push(`<span class="d ${c}">${d}</span>`);
    }
    days.push('<span class="d mute">1</span>');
    return `<div class="fly nc">
      <div class="panel sheet notes">
        <div class="nc-head"><h3>Notifications</h3><button class="btn">Clear all</button></div>
        <div class="toast now"><div class="from">${tile('guard')}Guardian<time>Now</time></div><b>Computer time ends at 5:55 pm</b><p>1 h 20 min left today. Save your work before then.</p></div>
        <div class="toast"><div class="from">${tile('update')}Khoj OS update<time>10 min ago</time></div><b>Version 1.3 is ready</b><p>It installs tonight at 9:00 pm and takes about 10 minutes.</p><div class="acts"><button class="btn primary">Keep 9:00 pm</button><button class="btn">Install now</button></div></div>
        <div class="toast"><div class="from">${tile('notes')}Notes<time>4:00 pm</time></div><b>Hindi homework</b><p lang="hi">पाठ 3, कठपुतली: प्रश्न 1 से 4 कॉपी में लिखने हैं।</p></div>
        <div class="toast"><div class="from">${tile('books')}Books<time>Yesterday</time></div><b>Science, Class 7 is saved on this computer</b><p>All 13 chapters open without the internet.</p></div>
      </div>
      <div class="panel sheet cal">
        <div class="cal-head"><b>Tuesday, 14 July</b><span><button class="icon-btn">${ic('up')}</button><button class="icon-btn">${ic('down')}</button></span></div>
        <div class="grid7 num">${['Su', 'Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa'].map((d) => `<span class="dow">${d}</span>`).join('')}${days.join('')}</div>
        <div class="focus-row"><span class="dot"></span><div class="ev-line"><b>Hindi test on Friday</b><span lang="hi">पाठ 3 और 4, कठपुतली और मिठाईवाला</span></div><button class="btn sm">${ic('hourglass')}Study 25 min</button></div>
      </div>
    </div>`;
  }

  // ---------- Settings: parental controls ----------
  function parental() {
    const pos = (h) => `${((h - 6) / 16 * 100).toFixed(2)}%`;
    const seg = (a, b, w) => `<i class="${w ? 'weekend' : ''}" style="left:${pos(a)};width:calc(${pos(b)} - ${pos(a)})"></i>`;
    const days = [['Mon', [[16, 18], [19, 20.5]], '4–6, 7–8:30 pm'], ['Tue', [[16, 18], [19, 20.5]], '4–6, 7–8:30 pm', 'today'], ['Wed', [[15, 18]], '3–6 pm'], ['Thu', [[16, 18], [19, 20.5]], '4–6, 7–8:30 pm'], ['Fri', [[16, 18], [19, 21]], '4–6, 7–9 pm'], ['Sat', [[9, 12], [16, 19]], '9–12, 4–7 pm', 'w'], ['Sun', [[9, 12], [16, 19]], '9–12, 4–7 pm', 'w']];
    const ticks = [[6, '6 am'], [10, '10'], [14, '2 pm'], [18, '6'], [22, '10 pm']];
    const nav = [['monitor', 'System'], ['wifi', 'Network'], ['palette', 'Personalise'], ['grid', 'Apps'], ['user', 'Accounts'], ['shield', 'Parental controls', 'sel'], ['globe', 'Time and language'], ['access', 'Accessibility'], ['update', 'Khoj OS update']];
    const allowed = [['browser', 'Browser', 'School sites only'], ['books', 'Books', ''], ['ask', 'Ask', ''], ['wiki', 'Wikipedia', 'Offline copy'], ['python', 'Python', ''], ['blocks', 'Blocks', ''], ['files', 'Files', 'No USB drives'], ['notes', 'Notes', ''], ['calc', 'Calculator', ''], ['atlas', 'Atlas', '', 'off']];
    const body = `<div class="set">
      <aside class="set-nav">
        <div class="set-user"><div class="avatar">G</div><div><b>Guardian</b><span>Manages Meera’s account</span></div></div>
        <div class="field">${ic('search')}Find a setting</div>
        ${nav.map(([i, l, s]) => `<div class="nav-i ${s || ''}">${ic(i)}${l}</div>`).join('')}
      </aside>
      <main class="set-page">
        <div class="set-crumb">Accounts${ic('right')}Meera Sharma</div>
        <h1>Parental controls</h1>
        <div class="pinbar">${ic('unlock')}<span>Unlocked with the guardian PIN. <small>Locks again by itself in 4 minutes.</small></span><button class="btn sm">${ic('lock')}Lock now</button></div>
        <div class="cols">
          <div>
            <section class="card"><div class="card-h">${ic('clock')}<div><b>Run hours</b><span>Meera can use the computer only in these hours.</span></div><button class="btn sm">${ic('edit')}Edit</button></div>
              <div class="hours">
                <div class="scale"><span></span><span class="ticks">${ticks.map(([h, l]) => `<span style="left:${pos(h)}">${l}</span>`).join('')}</span><span></span></div>
                ${days.map(([d, segs, txt, f]) => `<div class="day ${f === 'today' ? 'today' : ''}"><b>${d}</b><span class="lane">${segs.map(([a, b]) => seg(a, b, f === 'w')).join('')}</span><span class="txt num">${txt}</span></div>`).join('')}
              </div></section>
            <section class="card"><div class="card-h">${ic('hourglass')}<div><b>Daily limit</b><span>Counts time on any app. Books and Ask count too.</span></div></div>
              <div class="row"><div>School days<small>Monday to Friday</small></div><div class="step"><button>${ic('minus')}</button><span class="num">2 h 30 min</span><button>${ic('plus')}</button></div></div>
              <div class="row"><div>Weekends<small>Saturday and Sunday</small></div><div class="step"><button>${ic('minus')}</button><span class="num">4 h</span><button>${ic('plus')}</button></div></div>
              <div class="used"><div class="bar"><i style="width:47%"></i><i style="width:53%"></i></div><span class="num">Today: 1 h 10 min used, 1 h 20 min left</span></div>
            </section>
          </div>
          <div>
            <section class="card"><div class="card-h">${ic('lock')}<div><b>Install lock</b><span>Apps can be added or removed only with the PIN.</span></div><span class="toggle on"></span></div>
              <div class="row"><div>Khoj OS updates<small>Install on their own, even when locked</small></div><span class="toggle on"></span></div>
            </section>
            <section class="card"><div class="card-h">${ic('grid')}<div><b>Allowed apps</b><span>9 of 10 apps allowed</span></div></div>
              <div class="allowed">${allowed.map(([k, n, s, off]) => `<div class="al">${tile(k)}<span>${n}${s ? `<small>${s}</small>` : ''}</span><span class="check ${off ? 'off' : ''}">${off ? '' : ic('check')}</span></div>`).join('')}</div>
            </section>
          </div>
        </div>
      </main></div>`;
    return win('settings', 'Settings', body, 'left:0;top:0;width:1366px;height:720px', 'max');
  }

  // ---------- lock ----------
  function lock() {
    return `<div class="lock-shade"></div>
      <div class="lock-clock"><div class="t num">4:35</div><div class="dt">Tuesday, 14 July</div></div>
      <div class="lock-user"><div class="avatar">M</div><div class="name">Meera Sharma</div><div class="cls">Class 7</div>
        <div class="pin">${ic('lock')}<span class="ph">Enter your PIN</span><span class="go">${ic('send')}</span></div>
        <div class="lock-time">${ring(0.53, 28, 3)}<span>Computer time left today: <b class="num">1 h 20 min</b></span></div>
      </div>
      <div class="lock-other"><button><span class="avatar">G</span>Guardian</button></div>
      <div class="lock-tray"><button>EN<span style="opacity:.7">हि</span></button><button>${ic('wifi')}</button><button>${ic('battery')}<span>72%</span></button><button>${ic('access')}</button><button>${ic('power')}</button></div>`;
  }

  // ---------- compose ----------
  let out = sprite + wallpaper();
  const small = innerWidth < 1200;
  const winsDesk = () => small
    ? books('left:10px;top:10px;width:690px;height:500px', 'back') + ask('left:446px;top:52px;width:566px;height:490px', '')
    : books('left:118px;top:38px;width:792px;height:566px', 'back') + ask('left:688px;top:150px;width:556px;height:540px', '');
  if (screen === 'desktop') out += winsDesk() + taskbar({ focused: 'ask', running: ['books', 'notes'] });
  if (screen === 'start') out += winsDesk() + start() + taskbar({ start: true, running: ['books', 'ask', 'notes'] });
  if (screen === 'quick') out += winsDesk() + quick() + taskbar({ focused: 'ask', running: ['books', 'notes'], qs: true });
  if (screen === 'notif') out += winsDesk() + notif() + taskbar({ focused: 'ask', running: ['books', 'notes'], nc: true });
  if (screen === 'parental') out += parental() + taskbar({ focused: 'settings', running: ['books', 'ask', 'notes'] });
  if (screen === 'lock') out += lock();
  document.body.innerHTML = out;
})();
