// Local image tools on <canvas>: crop, resize, compress to a size limit, scan clean-up, and the practice images.
// Everything runs on this computer; no picture leaves it.

export async function loadBitmap(blob) {
  return createImageBitmap(blob, { imageOrientation: 'from-image' });
}

export function canvas(w, h) {
  const c = document.createElement('canvas');
  c.width = Math.max(1, Math.round(w));
  c.height = Math.max(1, Math.round(h));
  return c;
}

/**
 * Fill a w x h canvas from src, cropping to the same shape ("cover").
 * zoom >= 1 crops tighter; cx, cy (0..1) choose the centre of the crop.
 */
export function cover(src, w, h, { zoom = 1, cx = 0.5, cy = 0.5 } = {}) {
  const out = canvas(w, h);
  const sw = src.width, sh = src.height;
  const scale = Math.max(w / sw, h / sh) * zoom;
  const cw = w / scale, ch = h / scale;
  const x = Math.min(Math.max(0, cx * sw - cw / 2), Math.max(0, sw - cw));
  const y = Math.min(Math.max(0, cy * sh - ch / 2), Math.max(0, sh - ch));
  const g = out.getContext('2d');
  g.imageSmoothingQuality = 'high';
  g.fillStyle = '#fff';
  g.fillRect(0, 0, w, h);
  // Big shrinks look sharper in halves.
  let from = src, fw = sw, fh = sh, sx = x, sy = y, sCw = cw, sCh = ch;
  while (sCw / w > 2.2) {
    const half = canvas(fw / 2, fh / 2);
    half.getContext('2d').drawImage(from, 0, 0, fw, fh, 0, 0, half.width, half.height);
    sx /= 2; sy /= 2; sCw /= 2; sCh /= 2; fw = half.width; fh = half.height; from = half;
  }
  g.drawImage(from, sx, sy, sCw, sCh, 0, 0, w, h);
  return out;
}

/** Scale to fit inside maxW x maxH, keeping the shape. */
export function fit(src, maxW, maxH) {
  const s = Math.min(1, maxW / src.width, maxH / src.height);
  return cover(src, src.width * s, src.height * s);
}

export function rotate(src, quarterTurns) {
  const q = ((quarterTurns % 4) + 4) % 4;
  const out = q % 2 ? canvas(src.height, src.width) : canvas(src.width, src.height);
  const g = out.getContext('2d');
  g.translate(out.width / 2, out.height / 2);
  g.rotate((q * Math.PI) / 2);
  g.drawImage(src, -src.width / 2, -src.height / 2);
  return out;
}

/** Crop by fractions from each edge (0..0.45). */
export function trim(src, { top = 0, right = 0, bottom = 0, left = 0 }) {
  const x = src.width * left, y = src.height * top;
  const w = src.width * (1 - left - right), h = src.height * (1 - top - bottom);
  const out = canvas(w, h);
  out.getContext('2d').drawImage(src, x, y, w, h, 0, 0, out.width, out.height);
  return out;
}

export function toBlob(c, type = 'image/jpeg', q = 0.9) {
  return new Promise((res, rej) => c.toBlob(b => (b ? res(b) : rej(new Error('encode failed'))), type, q));
}

/**
 * The best-looking JPEG of this canvas that is at most maxBytes. Finds the quality by halving the range.
 * If even low quality is too big and shrink is allowed, the picture is made smaller and tried again.
 * Returns { blob, quality, width, height }.
 */
export async function fitJpeg(c, maxBytes, { shrink = false, minQ = 0.1, maxQ = 0.95 } = {}) {
  for (let pass = 0; pass < 8; pass++) {
    let lo = minQ, hi = maxQ, best = null;
    const top = await toBlob(c, 'image/jpeg', hi);
    if (top.size <= maxBytes) return { blob: top, quality: hi, width: c.width, height: c.height };
    for (let i = 0; i < 8; i++) {
      const q = (lo + hi) / 2;
      const b = await toBlob(c, 'image/jpeg', q);
      if (b.size <= maxBytes) { best = { blob: b, quality: q }; lo = q; } else hi = q;
    }
    if (!best) {
      const b = await toBlob(c, 'image/jpeg', minQ);
      if (b.size <= maxBytes) best = { blob: b, quality: minQ };
    }
    if (best) return { ...best, width: c.width, height: c.height };
    if (!shrink) break;
    c = cover(c, c.width * 0.8, c.height * 0.8);
  }
  const blob = await toBlob(c, 'image/jpeg', minQ);
  return { blob, quality: minQ, width: c.width, height: c.height, over: true };
}

/** Make a phone photo of paper look like a scan: grey, white background, dark text. */
export function scanLook(src) {
  const out = canvas(src.width, src.height);
  const g = out.getContext('2d', { willReadFrequently: true });
  g.drawImage(src, 0, 0);
  const img = g.getImageData(0, 0, out.width, out.height);
  const d = img.data;
  const hist = new Uint32Array(256);
  for (let i = 0; i < d.length; i += 4) {
    const y = (d[i] * 299 + d[i + 1] * 587 + d[i + 2] * 114) / 1000 | 0;
    d[i] = y;
    hist[y]++;
  }
  const n = d.length / 4;
  let acc = 0, lo = 0, hi = 255;
  for (let v = 0; v < 256; v++) { acc += hist[v]; if (acc > n * 0.02) { lo = v; break; } }
  acc = 0;
  for (let v = 255; v >= 0; v--) { acc += hist[v]; if (acc > n * 0.35) { hi = v; break; } }
  const span = Math.max(30, hi - lo);
  for (let i = 0; i < d.length; i += 4) {
    let v = ((d[i] - lo) * 255) / span;
    v = v > 235 ? 255 : v < 0 ? 0 : v;
    d[i] = d[i + 1] = d[i + 2] = v;
  }
  g.putImageData(img, 0, 0);
  return out;
}

/** Signatures: make the paper pure white and the ink dark. */
export function whiten(src) {
  const out = scanLook(src);
  const g = out.getContext('2d', { willReadFrequently: true });
  const img = g.getImageData(0, 0, out.width, out.height);
  const d = img.data;
  for (let i = 0; i < d.length; i += 4) {
    const v = d[i] > 170 ? 255 : Math.max(0, d[i] - 40);
    d[i] = d[i + 1] = d[i + 2] = v;
  }
  g.putImageData(img, 0, 0);
  return out;
}

// ---------- Practice pictures, drawn here so the app needs no image files ----------

function rng(seed) {
  let s = seed >>> 0;
  return () => ((s = (s * 1664525 + 1013904223) >>> 0) / 4294967296);
}

function grain(g, w, h, amount, seed) {
  const r = rng(seed);
  const img = g.getImageData(0, 0, w, h);
  const d = img.data;
  for (let i = 0; i < d.length; i += 4) {
    const n = (r() - 0.5) * amount;
    d[i] += n; d[i + 1] += n; d[i + 2] += n;
  }
  g.putImageData(img, 0, 0);
}

/** A phone photo of a student against a wall (a drawn figure, not a real person). 1200 x 1600. */
export function samplePhoto() {
  const c = canvas(1200, 1600);
  const g = c.getContext('2d', { willReadFrequently: true });
  const wall = g.createLinearGradient(0, 0, 1200, 1600);
  wall.addColorStop(0, '#d9dfe6'); wall.addColorStop(1, '#b9c3cc');
  g.fillStyle = wall; g.fillRect(0, 0, 1200, 1600);
  g.fillStyle = 'rgba(80,70,60,.18)'; g.fillRect(0, 1180, 1200, 420);
  // shoulders and shirt
  g.fillStyle = '#e8eef5';
  g.beginPath(); g.moveTo(170, 1600); g.bezierCurveTo(200, 1170, 420, 1090, 600, 1090);
  g.bezierCurveTo(780, 1090, 1000, 1170, 1030, 1600); g.fill();
  g.strokeStyle = '#c3ccd6'; g.lineWidth = 10;
  g.beginPath(); g.moveTo(520, 1110); g.lineTo(600, 1260); g.lineTo(680, 1110); g.stroke();
  // neck and face
  g.fillStyle = '#9a6a4d'; g.fillRect(530, 900, 140, 230);
  g.beginPath(); g.ellipse(600, 720, 220, 270, 0, 0, Math.PI * 2); g.fillStyle = '#a8765a'; g.fill();
  g.fillStyle = '#1d1715';
  g.beginPath(); g.ellipse(600, 560, 240, 170, 0, Math.PI, 0); g.fill();
  g.beginPath(); g.ellipse(395, 690, 40, 120, 0.1, 0, Math.PI * 2); g.fill();
  g.beginPath(); g.ellipse(805, 690, 40, 120, -0.1, 0, Math.PI * 2); g.fill();
  g.fillStyle = '#2a1f1b';
  for (const x of [520, 680]) { g.beginPath(); g.ellipse(x, 730, 26, 16, 0, 0, Math.PI * 2); g.fill(); }
  g.strokeStyle = '#6e4232'; g.lineWidth = 9; g.lineCap = 'round';
  g.beginPath(); g.arc(600, 830, 70, 0.2 * Math.PI, 0.8 * Math.PI); g.stroke();
  grain(g, 1200, 1600, 26, 7);
  return c;
}

/** A signature photographed on lined paper. 1400 x 700. */
export function sampleSignature() {
  const c = canvas(1400, 700);
  const g = c.getContext('2d', { willReadFrequently: true });
  const paper = g.createLinearGradient(0, 0, 1400, 700);
  paper.addColorStop(0, '#d8d3c4'); paper.addColorStop(1, '#bdb6a6');
  g.fillStyle = paper; g.fillRect(0, 0, 1400, 700);
  g.strokeStyle = 'rgba(70,110,160,.35)'; g.lineWidth = 3;
  for (let y = 120; y < 700; y += 110) { g.beginPath(); g.moveTo(0, y); g.lineTo(1400, y); g.stroke(); }
  g.strokeStyle = '#1b2a6b'; g.lineWidth = 12; g.lineCap = 'round'; g.lineJoin = 'round';
  g.beginPath();
  g.moveTo(260, 430);
  g.bezierCurveTo(300, 200, 380, 200, 360, 420);
  g.bezierCurveTo(350, 520, 420, 300, 470, 330);
  g.bezierCurveTo(520, 360, 500, 440, 560, 420);
  g.bezierCurveTo(640, 390, 600, 300, 680, 320);
  g.bezierCurveTo(740, 340, 700, 440, 780, 430);
  g.bezierCurveTo(860, 420, 860, 300, 930, 310);
  g.bezierCurveTo(1000, 320, 960, 450, 1150, 400);
  g.stroke();
  g.lineWidth = 8;
  g.beginPath(); g.moveTo(300, 500); g.bezierCurveTo(600, 470, 900, 480, 1180, 455); g.stroke();
  grain(g, 1400, 700, 22, 11);
  return c;
}

/**
 * A phone photo of a practice marksheet lying sideways on a table (so it has to be turned upright).
 * Drawn upright, then turned a quarter. 1600 x 1200.
 */
export function sampleScan(lang = 'en') {
  const W = 1200, H = 1600;
  const page = canvas(W, H);
  const g = page.getContext('2d', { willReadFrequently: true });
  g.fillStyle = '#7b5a3e'; g.fillRect(0, 0, W, H);
  g.save();
  g.translate(W / 2, H / 2); g.rotate(-0.015); g.translate(-W / 2, -H / 2);
  const paper = g.createLinearGradient(0, 0, W, H);
  paper.addColorStop(0, '#efe9dc'); paper.addColorStop(1, '#cfc8b8');
  g.fillStyle = paper; g.fillRect(90, 80, W - 180, H - 160);
  g.fillStyle = '#2a2a2a';
  g.font = 'bold 54px "Noto Sans", sans-serif'; g.textAlign = 'center';
  g.fillText(lang === 'hi' ? 'अभ्यास पब्लिक स्कूल' : 'Practice Public School', W / 2, 220);
  g.font = '34px "Noto Sans", sans-serif';
  g.fillText(lang === 'hi' ? 'अंक पत्र — कक्षा 10 (नमूना)' : 'Statement of marks, Class 10 (sample)', W / 2, 290);
  g.textAlign = 'left'; g.font = '32px "Noto Sans", sans-serif';
  g.fillText(lang === 'hi' ? 'नाम: अभ्यास छात्र' : 'Name: Practice Student', 170, 400);
  g.fillText(lang === 'hi' ? 'वर्ष: 2026' : 'Year: 2026', 170, 450);
  const subjects = lang === 'hi'
    ? ['हिन्दी', 'अंग्रेज़ी', 'गणित', 'विज्ञान', 'सामाजिक विज्ञान']
    : ['Hindi', 'English', 'Mathematics', 'Science', 'Social Science'];
  const marks = [88, 79, 91, 84, 76];
  g.strokeStyle = '#444'; g.lineWidth = 3;
  g.strokeRect(170, 520, W - 340, 90 * (subjects.length + 1));
  subjects.forEach((s, i) => {
    const y = 520 + 90 * (i + 1);
    g.beginPath(); g.moveTo(170, y); g.lineTo(W - 170, y); g.stroke();
    g.fillText(s, 200, y + 58); g.fillText(String(marks[i]), W - 320, y + 58);
  });
  g.font = 'bold 32px "Noto Sans", sans-serif';
  g.fillText(lang === 'hi' ? 'विषय' : 'Subject', 200, 578); g.fillText(lang === 'hi' ? 'अंक' : 'Marks', W - 320, 578);
  g.font = '30px "Noto Sans", sans-serif';
  g.fillText(lang === 'hi' ? 'परिणाम: उत्तीर्ण' : 'Result: Pass', 170, 1180);
  g.save(); g.globalAlpha = 0.12; g.font = 'bold 200px "Noto Sans", sans-serif'; g.textAlign = 'center';
  g.translate(W / 2, 1000); g.rotate(-0.5); g.fillText(lang === 'hi' ? 'नमूना' : 'SAMPLE', 0, 0); g.restore();
  g.restore();
  // a soft shadow from the phone
  const sh = g.createRadialGradient(W * 0.7, H * 0.3, 100, W * 0.7, H * 0.3, 1100);
  sh.addColorStop(0, 'rgba(0,0,0,0)'); sh.addColorStop(1, 'rgba(0,0,0,.28)');
  g.fillStyle = sh; g.fillRect(0, 0, W, H);
  grain(g, W, H, 18, 5);
  return rotate(page, 1);
}
