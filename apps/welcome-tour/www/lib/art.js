// Drawings for the tour, from the Abhrak identity (design/desktop/2-abhrak): the Sahyadri wallpaper, dog-eared app
// tiles, the Khoj compass needle, and the gesture pictograms that show what to do without words.
// Everything is SVG markup made here, so the page needs no image files and no network.

const rng = seed => () => { seed |= 0; seed = (seed + 0x6d2b79f5) | 0; let t = Math.imul(seed ^ (seed >>> 15), 1 | seed); t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t; return ((t ^ (t >>> 14)) >>> 0) / 4294967296; };

/* ---------- Sahyadri: layered basalt ridges with flat Deccan-trap tops ---------- */
function ridge(base, amp, seed, flat) {
  const r = rng(seed);
  const p = [r(), r(), r(), r(), r()].map(v => v * 6.283);
  let d = 'M-20 800';
  for (let x = -20; x <= 1390; x += 6) {
    const n = .52 * Math.sin(x / 236 + p[0]) + .27 * Math.sin(x / 113 + p[1]) + .13 * Math.sin(x / 51 + p[2]) + .055 * Math.sin(x / 21 + p[3]) + .025 * Math.sin(x / 8.5 + p[4]);
    let h = (n + .97) / 1.94;
    if (h > flat) h = flat + (h - flat) * .12;
    d += ` L${x} ${(base - amp * h).toFixed(1)}`;
  }
  return d + ' L1390 800 Z';
}
const LAYERS = [[452, 92, 11, .8], [494, 96, 23, .74], [540, 104, 37, .86], [592, 112, 41, .7], [650, 118, 53, .82], [716, 124, 67, .76]];
export const SUN = { x: 1012, y: 300 };

export function wallpaper({ id = 'wp', calm = false } = {}) {
  const L = { sky: [['0', '#9DBEEB'], ['.42', '#CADBF3'], ['.66', '#EDE6DC'], ['.8', '#F6E2C6']], ridge: [['#B9CAE6', '#CCD8EC'], ['#98B1DC', '#B3C5E4'], ['#7393CD', '#90A9D8'], ['#4D73B8', '#6C8AC8'], ['#2C559F', '#4366AC'], ['#163A80', '#1C3F86']], haze: '#EEF2FA', ring: '#FFFFFF' };
  const D = { sky: [['0', '#050A1A'], ['.45', '#0D1838'], ['.7', '#1A2A5E'], ['.85', '#28397A']], ridge: [['#2A3A76', '#2B3B72'], ['#213068', '#22305F'], ['#1A2757', '#1A254F'], ['#141F48', '#131C40'], ['#0E1737', '#0E1532'], ['#090F27', '#070B1E']], haze: '#2A3B7C', ring: '#A9C0FF' };
  const grad = (gid, stops) => `<linearGradient id="${gid}" x1="0" y1="0" x2="0" y2="1">${stops.map(([o, c]) => `<stop offset="${o}" stop-color="${c}"/>`).join('')}</linearGradient>`;
  let defs = '<defs>';
  for (const [k, T] of [['l', L], ['d', D]]) {
    defs += grad(`${id}-${k}-sky`, T.sky);
    T.ridge.forEach(([a, b], i) => { defs += grad(`${id}-${k}-r${i}`, [['0', a], ['1', b]]); });
    defs += `<linearGradient id="${id}-${k}-haze" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${T.haze}" stop-opacity="0"/><stop offset="1" stop-color="${T.haze}" stop-opacity="${k === 'd' ? .42 : .62}"/></linearGradient>`;
  }
  defs += `<radialGradient id="${id}-l-glow"><stop offset="0" stop-color="#FFF3D2" stop-opacity=".95"/><stop offset=".35" stop-color="#FCE7C0" stop-opacity=".45"/><stop offset="1" stop-color="#FCE7C0" stop-opacity="0"/></radialGradient>`;
  defs += `<radialGradient id="${id}-l-sun"><stop offset="0" stop-color="#FFFDF5"/><stop offset=".7" stop-color="#FFF1C9"/><stop offset="1" stop-color="#FFDFA0"/></radialGradient>`;
  defs += `<radialGradient id="${id}-d-glow"><stop offset="0" stop-color="#7F9BFF" stop-opacity=".40"/><stop offset=".4" stop-color="#4C66C8" stop-opacity=".16"/><stop offset="1" stop-color="#4C66C8" stop-opacity="0"/></radialGradient>`;
  defs += `<radialGradient id="${id}-d-moon" cx=".42" cy=".4"><stop offset="0" stop-color="#FAFBFF"/><stop offset=".8" stop-color="#DCE4F7"/><stop offset="1" stop-color="#C3CFEC"/></radialGradient>`;
  defs += '</defs>';
  const scene = (T, k) => {
    let s = `<g class="wp-${k === 'l' ? 'light' : 'dark'}"><rect width="1366" height="800" fill="url(#${id}-${k}-sky)"/>`;
    s += `<circle cx="${SUN.x}" cy="${SUN.y}" r="330" fill="url(#${id}-${k}-glow)"/>`;
    if (!calm) {
      [[96, .34], [146, .24], [206, .15], [282, .09]].forEach(([r, o]) => { s += `<circle cx="${SUN.x}" cy="${SUN.y}" r="${r}" fill="none" stroke="${T.ring}" stroke-opacity="${k === 'd' ? o * .7 : o}" stroke-width="1.2"/>`; });
      [0, 90, 180, 270].forEach(a => { s += `<rect x="${SUN.x - 1.6}" y="${SUN.y - 214}" width="3.2" height="16" rx="1.6" fill="${T.ring}" fill-opacity="${k === 'd' ? .22 : .4}" transform="rotate(${a} ${SUN.x} ${SUN.y})"/>`; });
    }
    if (k === 'l') s += `<circle cx="${SUN.x}" cy="${SUN.y}" r="56" fill="url(#${id}-l-sun)"/>`;
    else {
      const r = rng(5);
      for (let i = 0; i < 140; i++) s += `<circle cx="${(r() * 1366).toFixed(1)}" cy="${(r() * 470).toFixed(1)}" r="${(.35 + r() * r() * 1.25).toFixed(2)}" fill="#fff" fill-opacity="${(.25 + r() * .7).toFixed(2)}"/>`;
      s += `<circle cx="${SUN.x}" cy="${SUN.y}" r="40" fill="url(#${id}-d-moon)"/>`;
    }
    LAYERS.forEach(([base, amp, seed, flat], i) => {
      const d = ridge(base, amp, seed, flat);
      s += `<path d="${d}" fill="url(#${id}-${k}-r${i})"/>`;
      if (i < LAYERS.length - 1) {
        const y0 = base - amp * .32, y1 = LAYERS[i + 1][0] - LAYERS[i + 1][1] * .1;
        s += `<rect x="-20" y="${y0}" width="1410" height="${y1 - y0}" fill="url(#${id}-${k}-haze)"/>`;
      }
      if (k === 'd' && i >= 3) {
        const r = rng(100 + i);
        for (let c = 0; c < 6; c++) {
          const cx = 60 + r() * 1250, cy = base - amp * .18 + r() * 40;
          for (let j = 0; j < 3 + Math.floor(r() * 4); j++) s += `<circle cx="${(cx + (r() - .5) * 34).toFixed(1)}" cy="${(cy + (r() - .5) * 10).toFixed(1)}" r="${(.7 + r() * .9).toFixed(2)}" fill="#FFC861" fill-opacity="${(.45 + r() * .5).toFixed(2)}"/>`;
        }
      }
    });
    return s + '</g>';
  };
  return `<svg class="wallpaper" viewBox="0 0 1366 768" preserveAspectRatio="xMidYMid slice" aria-hidden="true" focusable="false">${defs}${scene(L, 'l')}${scene(D, 'd')}</svg>`;
}

/* ---------- App tiles: a rounded square with a dog-eared corner (48 grid) ---------- */
const P = 'M13 3H32a3 3 0 0 1 2.1.9l10 10A3 3 0 0 1 45 16V35a10 10 0 0 1-10 10H13A10 10 0 0 1 3 35V13A10 10 0 0 1 13 3z';
const FOLD = 'M33.2 3.3V11.2a3.6 3.6 0 0 0 3.6 3.6h7.9z';
const W = 'fill="none" stroke="#fff" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"';
const TILES = {
  books: [['#FFA94D', '#E8652A'], `<path d="M23.5 17c-3-2.3-7-2.9-10.5-2.3v17.5c3.5-.6 7.5 0 10.5 2.3 3-2.3 7-2.9 10.5-2.3V14.7c-3.5-.6-7.5 0-10.5 2.3z" fill="#fff" fill-opacity=".22" stroke="#fff" stroke-width="2.6" stroke-linejoin="round"/><path d="M23.5 17v17.5" ${W}/>`],
  ask: [['#2CCDB8', '#0B8378'], `<path d="M12.5 16.5a3.5 3.5 0 0 1 3.5-3.5h14a3.5 3.5 0 0 1 3.5 3.5v9.5a3.5 3.5 0 0 1-3.5 3.5h-7l-5.8 4.6v-4.6H16a3.5 3.5 0 0 1-3.5-3.5z" fill="#fff"/><path d="M23 15.6l1.5 3.9 3.9 1.5-3.9 1.5-1.5 3.9-1.5-3.9-3.9-1.5 3.9-1.5z" fill="#0B8378"/>`],
  wiki: [['#FBFCFE', '#D5DBE5'], `<g fill="none" stroke="#2B3242" stroke-width="2.2" stroke-linecap="round"><circle cx="23.5" cy="25" r="10.5"/><ellipse cx="23.5" cy="25" rx="4.6" ry="10.5"/><path d="M13.5 21.5h20M13.5 28.5h20"/></g>`],
  python: [['#3D7BEA', '#1A3F9E'], `<path d="M15 33c0-3.6 2.6-5.6 6.2-5.6h4.6c3.6 0 6.2-2 6.2-5.4s-2.6-5.4-6.2-5.4h-3.6" fill="none" stroke="#fff" stroke-width="3.4" stroke-linecap="round"/><circle cx="20.4" cy="16.6" r="4" fill="#FFD45C"/><circle cx="19.6" cy="15.9" r="1" fill="#1A3F9E"/>`],
  notes: [['#4FD583', '#139B4C'], `<rect x="13" y="12" width="18" height="23.5" rx="2.4" fill="#fff"/><path d="M17 18.5h10M17 23h10M17 27.5h6" stroke="#139B4C" stroke-opacity=".55" stroke-width="1.8" stroke-linecap="round"/><path d="M25.5 34.5l9-9" stroke="#FFD45C" stroke-width="3.6" stroke-linecap="round"/><path d="M24.6 35.4l.9-.9" stroke="#3A2A0A" stroke-width="3.6" stroke-linecap="round"/>`],
  typing: [['#FFD45C', '#EBA614'], `<rect x="10.5" y="17" width="26" height="16.5" rx="3" fill="#3A2A0A" fill-opacity=".85"/><g fill="#FFD45C"><rect x="14" y="20.5" width="3" height="3" rx=".8"/><rect x="19" y="20.5" width="3" height="3" rx=".8"/><rect x="24" y="20.5" width="3" height="3" rx=".8"/><rect x="29" y="20.5" width="3" height="3" rx=".8"/><rect x="16.5" y="27" width="13" height="3" rx=".8"/></g>`],
  settings: [['#8A95A8', '#4B5569'], `<circle cx="23.5" cy="25" r="8.7" fill="none" stroke="#fff" stroke-width="4.6" stroke-dasharray="3.42 3.41"/><circle cx="23.5" cy="25" r="6.6" fill="none" stroke="#fff" stroke-width="3"/>`],
  calc: [['#424B60', '#1B2030'], `<rect x="13" y="13" width="21" height="7" rx="1.8" fill="#8FE3D6"/><g fill="#fff" fill-opacity=".9"><rect x="13" y="23.5" width="5.6" height="5.2" rx="1.3"/><rect x="20.7" y="23.5" width="5.6" height="5.2" rx="1.3"/><rect x="13" y="30.8" width="5.6" height="5.2" rx="1.3"/><rect x="20.7" y="30.8" width="5.6" height="5.2" rx="1.3"/></g><rect x="28.4" y="23.5" width="5.6" height="12.5" rx="1.3" fill="#FFC23D"/>`],
  files: [['#4CC6F7', '#0D7FC4'], `<path d="M11.5 18a2.8 2.8 0 0 1 2.8-2.8h5.4l2.8 2.8h9.2a2.8 2.8 0 0 1 2.8 2.8V33a2.8 2.8 0 0 1-2.8 2.8H14.3A2.8 2.8 0 0 1 11.5 33z" fill="#fff" fill-opacity=".55"/><path d="M11.5 22.5h23V33a2.8 2.8 0 0 1-2.8 2.8H14.3A2.8 2.8 0 0 1 11.5 33z" fill="#fff"/>`],
  practice: [['#FF8A7A', '#D8434E'], `<g fill="#fff"><rect x="13" y="14.5" width="9" height="2.6" rx="1.3"/><rect x="16.2" y="11.3" width="2.6" height="9" rx="1.3" transform="translate(0 0)"/><rect x="26" y="14.5" width="9" height="2.6" rx="1.3"/><path d="M14.4 26.4l6.2 6.2M20.6 26.4l-6.2 6.2" stroke="#fff" stroke-width="2.6" stroke-linecap="round"/><rect x="26" y="26.2" width="9" height="2.6" rx="1.3"/><rect x="26" y="30.6" width="9" height="2.6" rx="1.3"/></g>`],
  code: [['#A774F2', '#6A36C9'], `<path d="M18.5 17.5l-6 7 6 7M28.5 17.5l6 7-6 7" ${W}/><path d="M25.5 15.5l-4 18" stroke="#FFD45C" stroke-width="2.6" stroke-linecap="round"/>`],
  life: [['#2CCDB8', '#0B8378'], `<rect x="11.5" y="15" width="24" height="18" rx="3" fill="#fff"/><circle cx="18.5" cy="22" r="3.2" fill="#0B8378"/><path d="M13.8 30c.9-2.6 2.6-3.8 4.7-3.8s3.8 1.2 4.7 3.8" fill="#0B8378"/><path d="M26 20.5h6M26 24.5h6M26 28.5h4" stroke="#0B8378" stroke-opacity=".6" stroke-width="1.8" stroke-linecap="round"/>`],
  help: [['#3D7BEA', '#123D8F'], `<circle cx="23.5" cy="24.5" r="11" fill="#fff" fill-opacity=".18" stroke="#fff" stroke-width="2.4"/><path d="M19.8 21.2a3.8 3.8 0 1 1 5.4 3.4c-1.1.6-1.7 1.3-1.7 2.5v.6" ${W}/><circle cx="23.5" cy="31.2" r="1.6" fill="#fff"/>`],
  store: [['#FFD45C', '#EBA614'], `<path d="M14 19h19l-1.6 14.2a2.6 2.6 0 0 1-2.6 2.3H18.2a2.6 2.6 0 0 1-2.6-2.3z" fill="#fff"/><path d="M19 19v-1.5a4.5 4.5 0 0 1 9 0V19" fill="none" stroke="#fff" stroke-width="2.4" stroke-linecap="round"/><path d="M20.2 26.6l2.4 2.4 4.6-4.8" fill="none" stroke="#B57B06" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"/>`],
  scroll: [['#4CC6F7', '#0D7FC4'], `<rect x="15.5" y="11" width="16" height="27" rx="8" fill="#fff"/><rect x="22" y="15" width="3" height="6.5" rx="1.5" fill="#0D7FC4"/><path d="M19.5 29l4 4 4-4" ${W.replace('#fff', '#0D7FC4')}/>`],
  hello: [['#1F56B8', '#0B2A66'], `<circle cx="23.5" cy="24.5" r="11.5" fill="none" stroke="#fff" stroke-opacity=".9" stroke-width="2"/><g transform="rotate(35 23.5 24.5)"><path d="M23.5 14l3.4 10.5h-6.8z" fill="#5EEAD4"/><path d="M23.5 35l3.4-10.5h-6.8z" fill="#E6EEF9"/></g><circle cx="23.5" cy="24.5" r="1.9" fill="#0B2A66" stroke="#fff"/>`],
  // Tour stops
  mouse: [['#3D7BEA', '#1A3F9E'], `<rect x="16" y="12.5" width="15" height="23" rx="7.5" fill="#fff"/><path d="M23.5 12.5v8.5" stroke="#1A3F9E" stroke-width="1.6"/><path d="M16 21h15" stroke="#1A3F9E" stroke-opacity=".35" stroke-width="1.4"/><rect x="22.3" y="15" width="2.4" height="4" rx="1.2" fill="#FFD45C"/>`],
  touchpad: [['#2CCDB8', '#0B8378'], `<rect x="11.5" y="14" width="24" height="19" rx="3.2" fill="#fff" fill-opacity=".95"/><path d="M11.5 28.5h24M23.5 28.5V33" stroke="#0B8378" stroke-opacity=".45" stroke-width="1.4"/><circle cx="20.5" cy="21" r="2.6" fill="#0B8378"/><path d="M24.5 21h5" stroke="#0B8378" stroke-width="1.8" stroke-linecap="round" stroke-dasharray="1.6 2.2"/>`],
  keyboard: [['#FFD45C', '#EBA614'], `<rect x="10" y="16" width="27" height="17" rx="3" fill="#3A2A0A" fill-opacity=".86"/><g fill="#FFE9A8"><rect x="13" y="19" width="3.6" height="3.4" rx=".8"/><rect x="18.2" y="19" width="3.6" height="3.4" rx=".8"/><rect x="23.4" y="19" width="3.6" height="3.4" rx=".8"/><rect x="28.6" y="19" width="5.2" height="3.4" rx=".8"/><rect x="13" y="24" width="5.2" height="3.4" rx=".8"/><rect x="19.8" y="24" width="3.6" height="3.4" rx=".8"/><rect x="25" y="24" width="3.6" height="3.4" rx=".8"/><rect x="30.2" y="24" width="3.6" height="3.4" rx=".8"/></g><rect x="17" y="29" width="13" height="2.4" rx=".8" fill="#FFD45C"/>`],
  os: [['#A774F2', '#6A36C9'], `<rect x="11" y="13" width="25" height="18" rx="2.6" fill="#fff" fill-opacity=".35"/><rect x="11" y="13" width="25" height="4.4" rx="2" fill="#fff"/><rect x="15" y="20" width="12" height="8.5" rx="1.6" fill="#fff"/><rect x="16.5" y="33.5" width="14" height="3" rx="1.5" fill="#fff"/><path d="M23.5 31v2.5" stroke="#fff" stroke-width="2"/>`],
  safety: [['#4FD583', '#139B4C'], `<path d="M23.5 12.5l9 3.6v6.6c0 5.5-3.7 9.7-9 11.3-5.3-1.6-9-5.8-9-11.3v-6.6z" fill="#fff"/><path d="M19.6 23.6l2.7 2.7 5.4-5.6" fill="none" stroke="#139B4C" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"/>`],
};

export function sprite() {
  let s = '<svg width="0" height="0" style="position:absolute" aria-hidden="true" focusable="false"><defs>';
  s += '<linearGradient id="g-sheen" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#fff" stop-opacity=".26"/><stop offset=".5" stop-color="#fff" stop-opacity="0"/><stop offset="1" stop-color="#000" stop-opacity=".08"/></linearGradient>';
  for (const [k, [[a, b]]] of Object.entries(TILES)) s += `<linearGradient id="g-${k}" x1="0" y1="0" x2=".5" y2="1"><stop offset="0" stop-color="${a}"/><stop offset="1" stop-color="${b}"/></linearGradient>`;
  s += '<linearGradient id="g-khoj" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#1F56B8"/><stop offset="1" stop-color="#0B2A66"/></linearGradient>';
  s += '<linearGradient id="g-north" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#5EEAD4"/><stop offset="1" stop-color="#0D9488"/></linearGradient>';
  s += '<linearGradient id="g-cover" x1="0" y1="0" x2=".4" y2="1"><stop offset="0" stop-color="#FFB45E"/><stop offset="1" stop-color="#E06A2C"/></linearGradient>';
  s += '</defs>';
  for (const [k, [, glyph]] of Object.entries(TILES)) {
    s += `<symbol id="t-${k}" viewBox="0 0 48 48"><path d="${P}" transform="translate(0 1)" fill="#0A1430" fill-opacity=".16"/><path d="${P}" fill="url(#g-${k})"/><path d="${P}" fill="url(#g-sheen)"/>${glyph}<path d="${FOLD}" transform="translate(-.6 .8)" fill="#0A1430" fill-opacity=".18"/><path d="${FOLD}" fill="${k === 'wiki' ? '#C3CAD6' : '#fff'}" fill-opacity="${k === 'wiki' ? 1 : .5}"/></symbol>`;
  }
  // The finish stop and the badge keep the Khoj browser's round compass mark.
  s += '<symbol id="k-khoj" viewBox="0 0 256 256"><circle cx="128" cy="128" r="92" fill="none" stroke="currentColor" stroke-width="18"/><g fill="currentColor"><rect x="119" y="14" width="18" height="30" rx="9"/><rect x="119" y="212" width="18" height="30" rx="9"/><rect x="14" y="119" width="30" height="18" rx="9"/><rect x="212" y="119" width="30" height="18" rx="9"/></g><g transform="rotate(35 128 128)" fill="currentColor"><path d="M128 52 L150 128 L106 128 Z"/><path d="M128 204 L150 128 L106 128 Z" fill-opacity=".45"/></g></symbol>';
  s += `<symbol id="t-finish" viewBox="0 0 48 48"><circle cx="24" cy="25" r="21" fill="#0A1430" fill-opacity=".16"/><circle cx="24" cy="24" r="21" fill="url(#g-khoj)"/><circle cx="24" cy="24" r="15.6" fill="none" stroke="#fff" stroke-opacity=".9" stroke-width="2"/><g fill="#fff" fill-opacity=".9"><rect x="23" y="5.5" width="2" height="4" rx="1"/><rect x="23" y="38.5" width="2" height="4" rx="1"/><rect x="5.5" y="23" width="4" height="2" rx="1"/><rect x="38.5" y="23" width="4" height="2" rx="1"/></g><g transform="rotate(35 24 24)"><path d="M24 11l4 13h-8z" fill="url(#g-north)"/><path d="M24 37l4-13h-8z" fill="#E6EEF9"/></g><circle cx="24" cy="24" r="2.3" fill="#0B2A66" stroke="#fff" stroke-width="1"/></symbol>`;
  s += `<symbol id="cover-sci" viewBox="0 0 38 50"><rect width="38" height="50" rx="3" fill="url(#g-cover)"/><rect width="5" height="50" rx="2" fill="#B44A17" fill-opacity=".55"/><circle cx="21.5" cy="23.5" r="6" fill="none" stroke="#fff" stroke-opacity=".8" stroke-width="1.4"/><path d="M21.5 17.5v12M15.5 23.5h12" stroke="#fff" stroke-opacity=".5" stroke-width="1"/></symbol>`;
  return s + '</svg>';
}

export const tile = (k, cls = '') => `<svg class="tile ${cls}" viewBox="0 0 48 48" aria-hidden="true" focusable="false"><use href="#t-${k}"/></svg>`;

/** The Khoj OS mark (branding/logo/khoj-os-symbol.svg): the compass disc. Use it wherever the product is named. */
export const disc = (cls = '') => `<svg class="disc ${cls}" viewBox="0 0 48 48" aria-hidden="true" focusable="false"><use href="#t-finish"/></svg>`;
/** The one-colour mark (the shared icons.svg #khoj), for the Start button. */
export const mark = (cls = '') => `<svg class="mark ${cls}" viewBox="0 0 256 256" aria-hidden="true" focusable="false"><use href="#k-khoj"/></svg>`;
/** The Khoj needle: teal north, Khoj blue south. `angle` in degrees, 0 = north. */
export const needle = (cls = '', angle = 35) => `<svg class="needle ${cls}" viewBox="0 0 32 32" aria-hidden="true" focusable="false"><g class="needle-arm" style="transform:rotate(${angle}deg)"><path d="M16 2.5l5.2 13.5H10.8z" fill="url(#g-north)"/><path d="M16 29.5l5.2-13.5H10.8z" fill="var(--k-primary)"/></g><circle cx="16" cy="16" r="2.4" fill="var(--k-surface)"/></svg>`;

/* ---------- UI icons (24 grid, 2px strokes) for things the shared set doesn't have ---------- */
const I = {
  play: '<path d="M8 5.5v13l10.5-6.5z" class="fill"/>',
  replay: '<path d="M4 9.5h3.2L11.5 6v12l-4.3-3.5H4z"/><path d="M15 9.2a4 4 0 0 1 0 5.6"/><path d="M17.6 6.6a7.7 7.7 0 0 1 0 10.8"/>',
  music: '<path d="M9 18V6l10-2v12"/><circle cx="6.5" cy="18" r="2.5"/><circle cx="16.5" cy="16" r="2.5"/>',
  musicoff: '<path d="M9 18V6l10-2v12"/><circle cx="6.5" cy="18" r="2.5"/><circle cx="16.5" cy="16" r="2.5"/><path d="M3.5 3.5l17 17"/>',
  voiceoff: '<path d="M4 9.5h3.2L11.5 6v12l-4.3-3.5H4z"/><path d="M15.5 9.5l5 5M20.5 9.5l-5 5"/>',
  stop: '<path d="M7.5 12.5V6.8a1.4 1.4 0 0 1 2.8 0V11M10.3 11V5.4a1.4 1.4 0 0 1 2.8 0V11M13.1 11V6a1.4 1.4 0 0 1 2.8 0v5.5M15.9 11.5V8.4a1.4 1.4 0 0 1 2.8 0v5.8c0 3.7-2.6 6.3-6.2 6.3-2.6 0-4-1.1-5.3-3l-2.4-3.8a1.4 1.4 0 0 1 2.3-1.6l.4.6"/>',
  share: '<circle cx="17.5" cy="5.5" r="2.5"/><circle cx="6.5" cy="12" r="2.5"/><circle cx="17.5" cy="18.5" r="2.5"/><path d="M8.7 10.7l6.6-3.9M8.7 13.3l6.6 3.9"/>',
  people: '<circle cx="9" cy="7" r="3.2"/><path d="M3 20c.5-4 3-6.2 6-6.2s5.5 2.2 6 6.2"/><circle cx="17.5" cy="10" r="2.3"/><path d="M15.8 14.6c2.5.2 4.3 1.9 4.7 5.4"/>',
  zip: '<circle cx="12" cy="12" r="8.5"/><path d="M7.5 13.5h9"/><path d="M9 12v3M12 12v3M15 12v3"/>',
  phone: '<rect x="6.5" y="2.5" width="11" height="19" rx="2.5"/><path d="M10.5 18.5h3"/>',
  call: '<path d="M5 4.5h3.5l1.8 4.5-2.2 1.4a11 11 0 0 0 5.5 5.5l1.4-2.2 4.5 1.8V19a1.5 1.5 0 0 1-1.6 1.5C10.4 20 4 13.6 3.5 6.1A1.5 1.5 0 0 1 5 4.5z"/>',
  star: '<path d="M12 3.3l2.6 5.5 6 .8-4.4 4.1 1.1 5.9L12 16.8l-5.3 2.8 1.1-5.9L3.4 9.6l6-.8z"/>',
  heart: '<path d="M12 20s-7.5-4.5-7.5-10A4.3 4.3 0 0 1 12 7.2 4.3 4.3 0 0 1 19.5 10c0 5.5-7.5 10-7.5 10z"/>',
  money: '<rect x="2.5" y="6.5" width="19" height="11" rx="2"/><circle cx="12" cy="12" r="2.6"/><path d="M6 9.5v5M18 9.5v5"/>',
  siren: '<path d="M6.5 17.5v-5a5.5 5.5 0 0 1 11 0v5"/><path d="M4.5 17.5h15v3h-15z"/><path d="M12 3v2M4.2 6.2l1.4 1.4M19.8 6.2l-1.4 1.4"/>',
  child: '<circle cx="12" cy="5.5" r="2.5"/><path d="M8 21l1.5-7.5L7 11.5 9 9h6l2 2.5-2.5 2L16 21"/>',
  alertmsg: '<path d="M4 5.5h16v11H9l-5 4z"/><path d="M12 8.5v3.5M12 14.3v.2"/>',
  wifi: '<path d="M2.8 9.2a13.6 13.6 0 0 1 18.4 0"/><path d="M5.8 12.5a9.2 9.2 0 0 1 12.4 0"/><path d="M8.8 15.8a4.8 4.8 0 0 1 6.4 0"/><circle cx="12" cy="19" r="1.2" class="fill"/>',
  volume: '<path d="M4 9.5h3.2L11.5 6v12l-4.3-3.5H4z"/><path d="M15 9.2a4 4 0 0 1 0 5.6"/><path d="M17.6 6.6a7.7 7.7 0 0 1 0 10.8"/>',
  battery: '<rect x="2.5" y="7.2" width="17" height="9.6" rx="2.4"/><path d="M21.5 10.5v3"/><rect x="4.6" y="9.3" width="10.4" height="5.4" rx="1.1" class="fill"/>',
  globe: '<circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17"/><path d="M12 3.5c2.4 2.5 3.5 5.3 3.5 8.5s-1.1 6-3.5 8.5c-2.4-2.5-3.5-5.3-3.5-8.5s1.1-6 3.5-8.5z"/>',
  x: '<path d="M6.5 6.5l11 11M17.5 6.5l-11 11"/>',
  minus: '<path d="M5.5 12h13"/>',
  search: '<circle cx="10.5" cy="10.5" r="6"/><path d="M15 15l5 5"/>',
  send: '<path d="M5 12h13"/><path d="M12.5 6l6 6-6 6"/>',
  lock: '<rect x="5" y="10.5" width="14" height="10" rx="2.2"/><path d="M8 10.5V7.8a4 4 0 0 1 8 0v2.7"/><circle cx="12" cy="15.5" r="1.3" class="fill"/>',
  check: '<path d="M5 12.5l4.5 4.5L19 7.5"/>',
  home: '<path d="M3 11 12 4l9 7"/><path d="M5.5 9.5V20h13V9.5"/><path d="M10 20v-5.5h4V20"/>',
  back: '<path d="M19 12H5.5"/><path d="M11 6l-6 6 6 6"/>',
  next: '<path d="M5 12h13.5"/><path d="M13 6l6 6-6 6"/>',
  skip: '<path d="M5.5 6l7 6-7 6z"/><path d="M14.5 6l0 12"/><path d="M18.5 6v12"/>',
  close: '<path d="M6.5 6.5l11 11M17.5 6.5l-11 11"/>',
  mic: '<rect x="9" y="3.5" width="6" height="11" rx="3"/><path d="M5.5 11.5a6.5 6.5 0 0 0 13 0"/><path d="M12 18v2.5"/>',
  print: '<path d="M7 9V4h10v5"/><rect x="3.5" y="9" width="17" height="8" rx="2"/><path d="M7 14h10v6H7z"/>',
  hand: '<path d="M8 12.5V6a1.5 1.5 0 0 1 3 0v5M11 11V4.5a1.5 1.5 0 0 1 3 0V11M14 11V5.5a1.5 1.5 0 0 1 3 0V12M17 10.5a1.5 1.5 0 0 1 3 0V15c0 3.6-2.7 6-6.3 6-2.8 0-4.3-1.2-5.6-3.2l-3-4.7a1.5 1.5 0 0 1 2.5-1.6L9 13"/>',
  help: '<circle cx="12" cy="12" r="8.5"/><path d="M9.6 9.6a2.5 2.5 0 1 1 3.4 2.3c-.7.3-1 .8-1 1.6v.5"/><circle cx="12" cy="16.8" r=".9" class="fill"/>',
  news: '<path d="M12 3.5l1.9 4.6 4.9.4-3.7 3.2 1.1 4.8L12 14l-4.2 2.5 1.1-4.8-3.7-3.2 4.9-.4z"/><path d="M5 20.5h14"/>',
  grid: '<rect x="4" y="4" width="6.5" height="6.5" rx="1.6"/><rect x="13.5" y="4" width="6.5" height="6.5" rx="1.6"/><rect x="4" y="13.5" width="6.5" height="6.5" rx="1.6"/><rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1.6"/>',
};
export const ic = (n, cls = '') => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true" focusable="false">${I[n] || ''}</svg>`;

/* ---------- Gesture pictograms ---------- */
// A mouse seen from above: two buttons and a wheel. The class on the root picks the animation (tour.css).
const MOUSE = `<svg class="pic-mouse" viewBox="0 0 64 64" aria-hidden="true" focusable="false">
  <g class="pm-body"><rect x="18" y="8" width="28" height="46" rx="14" class="pm-shell"/>
  <path d="M18 24 V22 A14 14 0 0 1 32 8 V24 Z" class="pm-left"/><path d="M46 24 V22 A14 14 0 0 0 32 8 V24 Z" class="pm-right"/>
  <path d="M18 24h28M32 8v16" class="pm-line"/><rect x="29.5" y="12.5" width="5" height="8" rx="2.5" class="pm-wheel"/>
  <path d="M30.5 14.5h3M30.5 16.5h3M30.5 18.5h3" class="pm-ridges"/></g>
  <g class="pm-ripple"><circle cx="25" cy="16" r="5"/></g><g class="pm-ripple pm-ripple2"><circle cx="25" cy="16" r="5"/></g>
</svg>`;
const PAD = `<svg class="pic-pad" viewBox="0 0 64 64" aria-hidden="true" focusable="false">
  <rect x="6" y="12" width="52" height="40" rx="6" class="pp-pad"/><path d="M6 43h52M32 43v9" class="pp-line"/>
  <g class="pp-f1"><circle cx="26" cy="28" r="5"/></g><g class="pp-f2"><circle cx="38" cy="28" r="5"/></g>
  <g class="pp-ripple"><circle cx="26" cy="28" r="5"/></g>
</svg>`;
export function pictogram(kind) {
  if (!kind) return '';
  const [dev, act] = kind.split(':');
  if (dev === 'mouse') return `<div class="pic pic--${act}">${MOUSE}</div>`;
  if (dev === 'pad') return `<div class="pic pic--${act}">${PAD}</div>`;
  if (dev === 'key') return `<div class="pic pic--key"><span class="pic-key pic-key--${act.length > 1 ? 'wide' : 'one'}">${act === 'space' ? '' : act === 'enter' ? '↵' : act === 'back' ? '⌫' : act === 'shift' ? '⇧' : act === 'name' ? 'Aa' : act === 'hi' ? 'अ' : act}</span></div>`;
  if (dev === 'tile') return `<div class="pic pic--tile">${tile(act)}</div>`;
  if (dev === 'ic') return `<div class="pic pic--ic">${ic(act)}</div>`;
  return '';
}

/* ---------- The badge: a compass rose with one notch per stop ---------- */
export function badge({ done = [], stops = [] }) {
  const n = stops.length;
  let notches = '';
  stops.forEach((s, i) => {
    const a = -90 + (360 / n) * i + 180 / n;
    const on = done.includes(s);
    notches += `<g transform="rotate(${a} 120 120)"><path d="M206 120 l10 -9 v18z" class="bd-notch ${on ? 'is-on' : ''}"/></g>`;
  });
  return `<svg class="badge-svg" viewBox="0 0 240 240" aria-hidden="true" focusable="false">
  <defs><radialGradient id="bd-face" cx=".38" cy=".3"><stop offset="0" stop-color="#2C64C9"/><stop offset="1" stop-color="#0B2A66"/></radialGradient>
  <linearGradient id="bd-rim" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#FFE3A3"/><stop offset=".5" stop-color="#E9A21F"/><stop offset="1" stop-color="#B9790C"/></linearGradient></defs>
  <g class="bd-rays">${Array.from({ length: 24 }, (_, i) => `<rect x="118.5" y="2" width="3" height="${i % 2 ? 10 : 18}" rx="1.5" transform="rotate(${i * 15} 120 120)"/>`).join('')}</g>
  ${notches}
  <circle cx="120" cy="120" r="86" fill="url(#bd-rim)"/><circle cx="120" cy="120" r="78" fill="url(#bd-face)"/>
  <circle cx="120" cy="120" r="62" fill="none" stroke="#fff" stroke-opacity=".55" stroke-width="1.5"/>
  <g fill="#fff" fill-opacity=".85"><rect x="118.5" y="46" width="3" height="10" rx="1.5"/><rect x="118.5" y="184" width="3" height="10" rx="1.5"/><rect x="46" y="118.5" width="10" height="3" rx="1.5"/><rect x="184" y="118.5" width="10" height="3" rx="1.5"/></g>
  <g class="bd-needle"><path d="M120 62l13 58h-26z" fill="url(#g-north)"/><path d="M120 178l13-58h-26z" fill="#E6EEF9"/></g>
  <circle cx="120" cy="120" r="7" fill="#0B2A66" stroke="#fff" stroke-width="2"/>
</svg>`;
}
