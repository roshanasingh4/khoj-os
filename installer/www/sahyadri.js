// The Sahyadri wallpaper of the Abhrak identity: layered basalt ridges with flat Deccan-trap tops, a sun (or moon)
// ringed like a compass dial. Ported from design/desktop/2-abhrak/os.js so the installer opens on the same desktop
// the installed OS shows. Both scenes are drawn; installer.css shows the one for the theme.

const rng = (seed) => () => { seed |= 0; seed = (seed + 0x6d2b79f5) | 0; let t = Math.imul(seed ^ (seed >>> 15), 1 | seed); t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t; return ((t ^ (t >>> 14)) >>> 0) / 4294967296; };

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
export function wallpaper() {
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
