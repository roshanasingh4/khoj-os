// Pictures for items, drawn as SVG text from a small spec made by the generators. Colours come from CSS classes
// (practice.css): v-line (chalk lines), v-fill (shaded part), v-soft (unshaded part), v-text, v-mark (a point).

const r1 = x => Math.round(x * 10) / 10;
const esc = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
const svg = (w, h, body, label = '') =>
  `<svg class="v" viewBox="0 0 ${w} ${h}" width="${w}" height="${h}" role="img" aria-label="${esc(label)}" xmlns="http://www.w3.org/2000/svg">${body}</svg>`;
const text = (x, y, s, cls = 'v-text', anchor = 'middle', size = 0) =>
  `<text x="${r1(x)}" y="${r1(y)}" class="${cls}" text-anchor="${anchor}"${size ? ` font-size="${size}"` : ''}>${esc(s)}</text>`;
const tr = (v, lang) => (v && typeof v === 'object' ? (v[lang] ?? v.en) : v);

const DRAW = {
  // Counting: dots in rows of five, like a ten frame.
  dots({ n }) {
    const per = 5, rows = Math.ceil(n / per), gap = 44;
    let b = '';
    for (let i = 0; i < n; i++) {
      const row = Math.floor(i / per), col = i % per, x = 30 + col * gap + (col >= 5 ? 8 : 0), y = 30 + row * gap;
      b += `<circle cx="${x}" cy="${y}" r="15" class="v-fill"/>`;
    }
    return svg(30 + per * gap - 14, 30 + rows * gap - 14, b, `${n}`);
  },
  // Equal groups: g groups of k dots.
  groups({ groups, each }) {
    const w = 120, cols = Math.min(groups, 5), rows = Math.ceil(groups / cols);
    let b = '';
    for (let gi = 0; gi < groups; gi++) {
      const gx = (gi % cols) * w + 8, gy = Math.floor(gi / cols) * 110 + 8;
      b += `<rect x="${gx}" y="${gy}" width="${w - 16}" height="94" rx="18" class="v-soft v-line"/>`;
      for (let i = 0; i < each; i++) {
        const cx = gx + 22 + (i % 3) * 30, cy = gy + 22 + Math.floor(i / 3) * 26;
        b += `<circle cx="${cx}" cy="${cy}" r="10" class="v-fill"/>`;
      }
    }
    return svg(cols * w, rows * 110, b);
  },
  // Tens (bundles of sticks) and ones.
  tens({ tens, ones }) {
    let b = '', x = 10;
    for (let i = 0; i < tens; i++) {
      for (let s = 0; s < 10; s++) b += `<rect x="${x + s * 4}" y="10" width="3" height="110" class="v-fill"/>`;
      b += `<rect x="${x - 3}" y="56" width="46" height="10" rx="3" class="v-soft"/>`;
      x += 60;
    }
    for (let i = 0; i < ones; i++) b += `<rect x="${x + i * 16}" y="10" width="4" height="110" class="v-fill"/>`;
    return svg(Math.max(x + ones * 16 + 10, 60), 130, b);
  },
  // Fraction bar: d equal parts, n shaded.
  fracbar({ n, d }) {
    const W = 480, h = 70, pw = W / d;
    let b = '';
    for (let i = 0; i < d; i++) b += `<rect x="${r1(10 + i * pw)}" y="10" width="${r1(pw)}" height="${h}" class="${i < n ? 'v-fill' : 'v-soft'} v-line"/>`;
    return svg(W + 20, h + 20, b, `${n}/${d}`);
  },
  // Fraction circle: d equal slices, n shaded.
  fraccircle({ n, d }) {
    const c = 90, R = 80;
    let b = '';
    if (d === 1) b = `<circle cx="${c}" cy="${c}" r="${R}" class="${n ? 'v-fill' : 'v-soft'} v-line"/>`;
    for (let i = 0; d > 1 && i < d; i++) {
      const a0 = -Math.PI / 2 + i * 2 * Math.PI / d, a1 = a0 + 2 * Math.PI / d;
      const p = (a) => `${r1(c + R * Math.cos(a))} ${r1(c + R * Math.sin(a))}`;
      b += `<path d="M${c} ${c} L${p(a0)} A${R} ${R} 0 ${a1 - a0 > Math.PI ? 1 : 0} 1 ${p(a1)} Z" class="${i < n ? 'v-fill' : 'v-soft'} v-line"/>`;
    }
    return svg(180, 180, b, `${n}/${d}`);
  },
  // Hundred grid (or a strip of ten) with some squares shaded.
  grid({ shaded, size = 100 }) {
    const cols = 10, rows = size / 10, s = 26;
    let b = '';
    for (let i = 0; i < size; i++) {
      const x = 6 + (i % cols) * s, y = 6 + Math.floor(i / cols) * s;
      b += `<rect x="${x}" y="${y}" width="${s}" height="${s}" class="${i < shaded ? 'v-fill' : 'v-soft'} v-line"/>`;
    }
    return svg(cols * s + 12, rows * s + 12, b);
  },
  // Number line from `from` to `to`, cut into `den` parts per unit, with a point at mark (n/d).
  numline({ from = 0, to = 1, den, mark }) {
    const W = 520, x0 = 30, x1 = W - 30, y = 50, units = to - from, ticks = units * den;
    let b = `<line x1="${x0}" y1="${y}" x2="${x1}" y2="${y}" class="v-line" stroke-width="3"/>`;
    for (let i = 0; i <= ticks; i++) {
      const x = x0 + (x1 - x0) * i / ticks, whole = i % den === 0;
      b += `<line x1="${r1(x)}" y1="${y - (whole ? 16 : 10)}" x2="${r1(x)}" y2="${y + (whole ? 16 : 10)}" class="v-line" stroke-width="${whole ? 3 : 2}"/>`;
      if (whole) b += text(x, y + 42, String(from + i / den));
    }
    if (mark) {
      const v = mark.n / mark.d, x = x0 + (x1 - x0) * (v - from) / units;
      b += `<circle cx="${r1(x)}" cy="${y}" r="10" class="v-mark"/>`;
    }
    return svg(W, 100, b);
  },
  // Analogue clock.
  clock({ h, m }) {
    const c = 100, R = 90;
    let b = `<circle cx="${c}" cy="${c}" r="${R}" class="v-soft v-line" stroke-width="4"/>`;
    for (let i = 1; i <= 12; i++) {
      const a = i * Math.PI / 6 - Math.PI / 2;
      b += text(c + 70 * Math.cos(a), c + 70 * Math.sin(a) + 8, String(i), 'v-text', 'middle', 22);
    }
    for (let i = 0; i < 60; i++) {
      const a = i * Math.PI / 30, l = i % 5 ? 4 : 8;
      b += `<line x1="${r1(c + (R - l) * Math.sin(a))}" y1="${r1(c - (R - l) * Math.cos(a))}" x2="${r1(c + R * Math.sin(a))}" y2="${r1(c - R * Math.cos(a))}" class="v-line" stroke-width="${i % 5 ? 1.5 : 3}"/>`;
    }
    const ha = ((h % 12) + m / 60) * Math.PI / 6, ma = m * Math.PI / 30;
    b += `<line x1="${c}" y1="${c}" x2="${r1(c + 45 * Math.sin(ha))}" y2="${r1(c - 45 * Math.cos(ha))}" class="v-hand" stroke-width="9" stroke-linecap="round"/>`;
    b += `<line x1="${c}" y1="${c}" x2="${r1(c + 72 * Math.sin(ma))}" y2="${r1(c - 72 * Math.cos(ma))}" class="v-hand2" stroke-width="5" stroke-linecap="round"/>`;
    b += `<circle cx="${c}" cy="${c}" r="7" class="v-mark"/>`;
    return svg(200, 200, b, `${h}:${String(m).padStart(2, '0')}`);
  },
  // Bar chart: labels {en,hi}, values; optional scale note.
  bars({ labels, values, unit }, lang) {
    const n = values.length, W = 90 * n + 70, H = 230, max = Math.max(...values), top = Math.ceil(max / 5) * 5 || 5;
    const step = top <= 10 ? 1 : top <= 25 ? 5 : top <= 50 ? 10 : top <= 100 ? 20 : 50;
    const y = v => 190 - v / top * 160;
    let b = '';
    for (let v = 0; v <= top; v += step) {
      b += `<line x1="50" y1="${r1(y(v))}" x2="${W - 10}" y2="${r1(y(v))}" class="v-grid"/>` + text(42, y(v) + 6, String(v), 'v-text v-small', 'end');
    }
    values.forEach((v, i) => {
      const x = 64 + i * 90;
      b += `<rect x="${x}" y="${r1(y(v))}" width="56" height="${r1(190 - y(v))}" rx="4" class="v-fill"/>`;
      b += text(x + 28, 214, tr(labels[i], lang), 'v-text v-small');
    });
    if (unit) b += text(50, 16, tr(unit, lang), 'v-text v-small', 'start');
    return svg(W, H, b);
  },
  // Rectangle (or square) with side labels.
  rect({ w, h, unit = 'cm', lw, lh }) {
    const s = Math.min(320 / w, 160 / h), W = w * s, H = h * s;
    return svg(W + 120, H + 70, `<rect x="60" y="20" width="${r1(W)}" height="${r1(H)}" class="v-soft v-line" stroke-width="3"/>` +
      text(60 + W / 2, 14 + H + 40, lw ?? `${w} ${unit}`) + text(50, 20 + H / 2 + 6, lh ?? `${h} ${unit}`, 'v-text', 'end'));
  },
  // A rectangle made of unit squares, for area by counting.
  squares({ w, h }) {
    const s = 32;
    let b = '';
    for (let i = 0; i < w; i++) for (let j = 0; j < h; j++) b += `<rect x="${8 + i * s}" y="${8 + j * s}" width="${s}" height="${s}" class="v-fill v-line"/>`;
    return svg(w * s + 16, h * s + 16, b);
  },
  // Named flat shapes.
  shape({ name }) {
    const P = {
      triangle: '100,20 180,160 20,160', square: '30,20 170,20 170,160 30,160', rectangle: '10,40 230,40 230,150 10,150',
      pentagon: '100,15 185,78 152,170 48,170 15,78', hexagon: '55,20 145,20 190,95 145,170 55,170 10,95',
    };
    if (name === 'circle') return svg(200, 180, '<circle cx="100" cy="90" r="75" class="v-fill v-line" stroke-width="3"/>');
    return svg(name === 'rectangle' ? 240 : 200, 180, `<polygon points="${P[name]}" class="v-fill v-line" stroke-width="3"/>`);
  },
  // An angle of `deg` degrees, opening from a horizontal arm.
  angle({ deg }) {
    const cx = 60, cy = 170, L = 150, a = deg * Math.PI / 180;
    const x2 = cx + L * Math.cos(a), y2 = cy - L * Math.sin(a);
    const ar = 40, ax = cx + ar * Math.cos(a), ay = cy - ar * Math.sin(a);
    const minX = Math.min(cx, x2) - 20, width = Math.max(cx + L, x2) - minX + 20;
    return `<svg class="v" viewBox="${r1(minX)} 0 ${r1(width)} 190" width="${r1(width)}" height="190" xmlns="http://www.w3.org/2000/svg" role="img">` +
      `<path d="M${cx + ar} ${cy} A${ar} ${ar} 0 ${deg > 180 ? 1 : 0} 0 ${r1(ax)} ${r1(ay)}" class="v-arc"/>` +
      `<line x1="${cx}" y1="${cy}" x2="${cx + L}" y2="${cy}" class="v-line" stroke-width="4" stroke-linecap="round"/>` +
      `<line x1="${cx}" y1="${cy}" x2="${r1(x2)}" y2="${r1(y2)}" class="v-line" stroke-width="4" stroke-linecap="round"/></svg>`;
  },
  // A triangle with three angle labels (one is "?").
  triangle({ labels }) {
    const A = [40, 170], B = [300, 170], C = [200, 30];
    return svg(340, 200, `<polygon points="${A} ${B} ${C}" class="v-soft v-line" stroke-width="3"/>` +
      text(A[0] + 38, A[1] - 12, labels[0]) + text(B[0] - 36, B[1] - 12, labels[1]) + text(C[0], C[1] + 40, labels[2]));
  },
  // Coins and notes: values in rupees.
  money({ items }) {
    let x = 10, b = '';
    for (const v of items) {
      if (v >= 10) {
        b += `<rect x="${x}" y="20" width="110" height="60" rx="6" class="v-soft v-line" stroke-width="2"/>` + text(x + 55, 60, `₹${v}`, 'v-text', 'middle', 24);
        x += 122;
      } else {
        b += `<circle cx="${x + 32}" cy="50" r="30" class="v-fill v-line" stroke-width="2"/>` + text(x + 32, 58, `₹${v}`, 'v-text v-on-fill', 'middle', 20);
        x += 74;
      }
    }
    return svg(x + 4, 100, b);
  },
  // First-quadrant grid with one point.
  coords({ x, y, max = 8 }) {
    const s = 30, o = 40, W = o + max * s + 20, H = max * s + 60;
    let b = '';
    for (let i = 0; i <= max; i++) {
      b += `<line x1="${o + i * s}" y1="20" x2="${o + i * s}" y2="${20 + max * s}" class="v-grid"/>`;
      b += `<line x1="${o}" y1="${20 + i * s}" x2="${o + max * s}" y2="${20 + i * s}" class="v-grid"/>`;
      b += text(o + i * s, 44 + max * s, String(i), 'v-text v-small') + (i ? text(o - 10, 26 + (max - i) * s, String(i), 'v-text v-small', 'end') : '');
    }
    b += `<line x1="${o}" y1="${20 + max * s}" x2="${o + max * s}" y2="${20 + max * s}" class="v-line" stroke-width="3"/>`;
    b += `<line x1="${o}" y1="20" x2="${o}" y2="${20 + max * s}" class="v-line" stroke-width="3"/>`;
    b += `<circle cx="${o + x * s}" cy="${20 + (max - y) * s}" r="9" class="v-mark"/>`;
    return svg(W, H, b);
  },
};

/** SVG markup for a visual spec, in a language (for labels). Unknown types draw nothing. */
export function renderVisual(spec, lang = 'en') {
  if (!spec || !DRAW[spec.type]) return '';
  return DRAW[spec.type](spec, lang);
}
export const VISUAL_TYPES = Object.keys(DRAW);
