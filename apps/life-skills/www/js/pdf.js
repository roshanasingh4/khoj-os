// A small PDF maker: one JPEG per A4 page, with a margin. Enough for scans of marksheets and certificates.
import { fitJpeg, fit } from './imagetools.js';

const A4 = [595.28, 841.89];
const enc = new TextEncoder();

/** pages: [{ jpeg: Uint8Array, width, height }] -> Uint8Array PDF */
export function makePdf(pages, { title = 'Document' } = {}) {
  const parts = [];
  let length = 0;
  const offsets = [];
  const push = b => { const u = typeof b === 'string' ? enc.encode(b) : b; parts.push(u); length += u.length; };
  const obj = (n, body) => { offsets[n] = length; push(`${n} 0 obj\n`); body(); push('\nendobj\n'); };

  push('%PDF-1.4\n%\xE2\xE3\xCF\xD3\n');
  const n = pages.length;
  // 1 catalog, 2 pages, 3 info, then 3 objects per page: page, content, image.
  const pageIds = pages.map((_, i) => 4 + i * 3);
  obj(1, () => push('<< /Type /Catalog /Pages 2 0 R >>'));
  obj(2, () => push(`<< /Type /Pages /Count ${n} /Kids [${pageIds.map(id => `${id} 0 R`).join(' ')}] >>`));
  const safeTitle = title.replace(/[^A-Za-z0-9 _.-]/g, '');
  obj(3, () => push(`<< /Title (${safeTitle}) /Producer (Khoj OS life skills) >>`));
  pages.forEach((p, i) => {
    const id = pageIds[i];
    const [pw, ph] = p.width > p.height ? [A4[1], A4[0]] : A4;
    const m = 24;
    const s = Math.min((pw - 2 * m) / p.width, (ph - 2 * m) / p.height);
    const w = p.width * s, h = p.height * s;
    const x = (pw - w) / 2, y = (ph - h) / 2;
    obj(id, () => push(`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 ${pw.toFixed(2)} ${ph.toFixed(2)}] ` +
      `/Resources << /XObject << /Im${i} ${id + 2} 0 R >> >> /Contents ${id + 1} 0 R >>`));
    const content = `q ${w.toFixed(2)} 0 0 ${h.toFixed(2)} ${x.toFixed(2)} ${y.toFixed(2)} cm /Im${i} Do Q`;
    obj(id + 1, () => push(`<< /Length ${content.length} >>\nstream\n${content}\nendstream`));
    obj(id + 2, () => {
      push(`<< /Type /XObject /Subtype /Image /Width ${p.width} /Height ${p.height} /ColorSpace /DeviceRGB ` +
        `/BitsPerComponent 8 /Filter /DCTDecode /Length ${p.jpeg.length} >>\nstream\n`);
      push(p.jpeg);
      push('\nendstream');
    });
  });
  const total = 4 + n * 3;
  const xref = length;
  push(`xref\n0 ${total}\n0000000000 65535 f \n`);
  for (let i = 1; i < total; i++) push(`${String(offsets[i]).padStart(10, '0')} 00000 n \n`);
  push(`trailer\n<< /Size ${total} /Root 1 0 R /Info 3 0 R >>\nstartxref\n${xref}\n%%EOF\n`);
  const out = new Uint8Array(length);
  let o = 0;
  for (const u of parts) { out.set(u, o); o += u.length; }
  return out;
}

/**
 * Canvases -> one PDF of at most maxBytes. Each page gets an equal share of the budget, and pages are first
 * brought down to a sensible print size (about 150 dpi on A4).
 */
export async function canvasesToPdf(canvases, maxBytes, opts = {}) {
  const share = Math.floor((maxBytes - 2000 - canvases.length * 600) / canvases.length);
  const pages = [];
  for (const c of canvases) {
    const sized = fit(c, c.width > c.height ? 1754 : 1240, c.width > c.height ? 1240 : 1754);
    // Grey scans look the same at 0.8 and are much smaller.
    const r = await fitJpeg(sized, share, { shrink: true, maxQ: 0.8 });
    pages.push({ jpeg: new Uint8Array(await r.blob.arrayBuffer()), width: r.width, height: r.height });
  }
  const bytes = makePdf(pages, opts);
  return new Blob([bytes], { type: 'application/pdf' });
}
