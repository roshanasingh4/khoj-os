// OpenDocument files (.odt, .ods, .odp) in the browser: a small ZIP reader and writer, and a model of the XML
// that the task checks use. The student's file never leaves the computer: it is read here, in the page.

// ---------- ZIP ----------
const CRC = (() => {
  const t = new Uint32Array(256);
  for (let n = 0; n < 256; n++) { let c = n; for (let k = 0; k < 8; k++) c = c & 1 ? 0xEDB88320 ^ (c >>> 1) : c >>> 1; t[n] = c >>> 0; }
  return t;
})();
function crc32(b) { let c = 0xFFFFFFFF; for (let i = 0; i < b.length; i++) c = CRC[(c ^ b[i]) & 0xFF] ^ (c >>> 8); return (c ^ 0xFFFFFFFF) >>> 0; }

/** Write a ZIP with stored (uncompressed) entries, in order. ODF needs "mimetype" first and uncompressed. */
export function zip(files, type = 'application/zip') {
  const enc = new TextEncoder();
  const parts = [], central = [];
  let off = 0;
  for (const [name, data] of files) {
    const nb = enc.encode(name), db = typeof data === 'string' ? enc.encode(data) : data, crc = crc32(db);
    const lh = new DataView(new ArrayBuffer(30));
    lh.setUint32(0, 0x04034b50, true); lh.setUint16(4, 20, true); lh.setUint16(6, 0x0800, true); lh.setUint16(8, 0, true);
    lh.setUint16(10, 0, true); lh.setUint16(12, 0x5A21, true); lh.setUint32(14, crc, true);
    lh.setUint32(18, db.length, true); lh.setUint32(22, db.length, true); lh.setUint16(26, nb.length, true); lh.setUint16(28, 0, true);
    parts.push(new Uint8Array(lh.buffer), nb, db);
    const ch = new DataView(new ArrayBuffer(46));
    ch.setUint32(0, 0x02014b50, true); ch.setUint16(4, 20, true); ch.setUint16(6, 20, true); ch.setUint16(8, 0x0800, true);
    ch.setUint16(10, 0, true); ch.setUint16(12, 0, true); ch.setUint16(14, 0x5A21, true); ch.setUint32(16, crc, true);
    ch.setUint32(20, db.length, true); ch.setUint32(24, db.length, true); ch.setUint16(28, nb.length, true);
    ch.setUint32(42, off, true);
    central.push(new Uint8Array(ch.buffer), nb);
    off += 30 + nb.length + db.length;
  }
  const csize = central.reduce((a, b) => a + b.length, 0);
  const end = new DataView(new ArrayBuffer(22));
  end.setUint32(0, 0x06054b50, true); end.setUint16(8, files.length, true); end.setUint16(10, files.length, true);
  end.setUint32(12, csize, true); end.setUint32(16, off, true);
  return new Blob([...parts, ...central, new Uint8Array(end.buffer)], { type });
}

/** Read a ZIP: returns Map name -> async () => Uint8Array. Throws 'not_zip' for anything else. */
export function unzip(buf) {
  const u8 = new Uint8Array(buf), dv = new DataView(u8.buffer, u8.byteOffset, u8.byteLength);
  let eocd = -1;
  for (let i = u8.length - 22; i >= Math.max(0, u8.length - 65557); i--) if (dv.getUint32(i, true) === 0x06054b50) { eocd = i; break; }
  if (eocd < 0) throw Object.assign(new Error('not a zip file'), { code: 'not_zip' });
  const count = dv.getUint16(eocd + 10, true);
  let p = dv.getUint32(eocd + 16, true);
  const dec = new TextDecoder();
  const entries = new Map();
  for (let i = 0; i < count; i++) {
    if (dv.getUint32(p, true) !== 0x02014b50) throw Object.assign(new Error('bad zip'), { code: 'not_zip' });
    const method = dv.getUint16(p + 10, true), csize = dv.getUint32(p + 20, true);
    const nlen = dv.getUint16(p + 28, true), xlen = dv.getUint16(p + 30, true), clen = dv.getUint16(p + 32, true);
    const loff = dv.getUint32(p + 42, true);
    const name = dec.decode(u8.subarray(p + 46, p + 46 + nlen));
    p += 46 + nlen + xlen + clen;
    entries.set(name, async () => {
      const start = loff + 30 + dv.getUint16(loff + 26, true) + dv.getUint16(loff + 28, true);
      const raw = u8.subarray(start, start + csize);
      if (method === 0) return raw;
      if (method !== 8) throw Object.assign(new Error('zip method ' + method), { code: 'not_zip' });
      const s = new Blob([raw]).stream().pipeThrough(new DecompressionStream('deflate-raw'));
      return new Uint8Array(await new Response(s).arrayBuffer());
    });
  }
  return entries;
}

// ---------- ODF namespaces ----------
export const NS = {
  office: 'urn:oasis:names:tc:opendocument:xmlns:office:1.0',
  style: 'urn:oasis:names:tc:opendocument:xmlns:style:1.0',
  text: 'urn:oasis:names:tc:opendocument:xmlns:text:1.0',
  table: 'urn:oasis:names:tc:opendocument:xmlns:table:1.0',
  draw: 'urn:oasis:names:tc:opendocument:xmlns:drawing:1.0',
  fo: 'urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0',
  xlink: 'http://www.w3.org/1999/xlink',
  svg: 'urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0',
  chart: 'urn:oasis:names:tc:opendocument:xmlns:chart:1.0',
  presentation: 'urn:oasis:names:tc:opendocument:xmlns:presentation:1.0',
  smil: 'urn:oasis:names:tc:opendocument:xmlns:smil-compatible:1.0',
  anim: 'urn:oasis:names:tc:opendocument:xmlns:animation:1.0',
  manifest: 'urn:oasis:names:tc:opendocument:xmlns:manifest:1.0',
  meta: 'urn:oasis:names:tc:opendocument:xmlns:meta:1.0',
  number: 'urn:oasis:names:tc:opendocument:xmlns:datastyle:1.0',
  loext: 'urn:org:documentfoundation:names:experimental:office:xmlns:loext:1.0',
};
const MIME = {
  'application/vnd.oasis.opendocument.text': 'odt',
  'application/vnd.oasis.opendocument.spreadsheet': 'ods',
  'application/vnd.oasis.opendocument.presentation': 'odp',
};

const A = (el, ns, name) => el.getAttributeNS(NS[ns], name);
const kids = (el, ns, name) => [...el.children].filter(c => c.namespaceURI === NS[ns] && c.localName === name);
const all = (el, ns, name) => [...el.getElementsByTagNameNS(NS[ns], name)];

function parseXML(s) {
  const d = new DOMParser().parseFromString(s, 'application/xml');
  if (d.getElementsByTagName('parsererror').length) throw Object.assign(new Error('bad xml'), { code: 'bad_xml' });
  return d;
}

/** Open an ODF package (zip bytes). Returns a Doc, or throws with .code not_zip | not_odf | bad_xml. */
export async function openODF(buf) {
  const z = unzip(buf);
  const dec = new TextDecoder();
  const text = async (n) => (z.has(n) ? dec.decode(await z.get(n)()) : null);
  const mime = (await text('mimetype'))?.trim();
  const kind = MIME[mime];
  const content = await text('content.xml');
  if (!kind || !content) throw Object.assign(new Error('not an OpenDocument file'), { code: 'not_odf', mime });
  const doc = new Doc(kind, parseXML(content), parseXML((await text('styles.xml')) || '<x/>'));
  const man = await text('META-INF/manifest.xml');
  doc.manifest = man ? parseXML(man) : null;
  doc.readPart = async (name) => { const s = await text(name); return s ? parseXML(s) : null; };
  return doc;
}

// ---------- Styles ----------
class Styles {
  constructor(content, styles) {
    this.map = new Map();   // "family:name" -> element (automatic styles in content.xml win)
    this.lists = new Map(); // list style name -> element
    for (const root of [styles, content]) {
      for (const el of all(root, 'style', 'style')) this.map.set(A(el, 'style', 'family') + ':' + A(el, 'style', 'name'), el);
      for (const el of all(root, 'text', 'list-style')) this.lists.set(A(el, 'style', 'name'), el);
    }
    this.defaults = new Map();
    for (const el of all(styles, 'style', 'default-style')) this.defaults.set(A(el, 'style', 'family'), el);
  }
  chain(family, name) {
    const out = [];
    const seen = new Set();
    while (name && !seen.has(name)) {
      seen.add(name);
      const el = this.map.get(family + ':' + name);
      if (!el) break;
      out.push(el);
      name = A(el, 'style', 'parent-style-name');
    }
    const d = this.defaults.get(family);
    if (d) out.push(d);
    return out;
  }
  /** A property from <style:{kind}-properties>, following parents. */
  prop(family, name, kind, ns, attr) {
    for (const el of this.chain(family, name)) {
      for (const p of kids(el, 'style', kind + '-properties')) {
        const v = A(p, ns, attr);
        if (v) return v;
      }
    }
    return null;
  }
  /** Does the style (or a parent) have this display name or name? ("Heading 1" is stored as Heading_20_1.) */
  inherits(family, name, wanted) {
    const w = wanted.replace(/ /g, '_20_');
    return this.chain(family, name).some(el => A(el, 'style', 'name') === w || A(el, 'style', 'display-name') === wanted);
  }
}

const isBold = (v) => v === 'bold' || (+v >= 600);

// ---------- Document model ----------
export class Doc {
  constructor(kind, content, styles) {
    this.kind = kind;
    this.content = content;
    this.stylesXml = styles;
    this.st = new Styles(content, styles);
    this.body = all(content, 'office', 'body')[0];
  }

  // ----- Text -----
  /** Paragraphs and headings in the body (also inside tables and lists), not in tracked deletions or frames. */
  paragraphs(root = this.body) {
    return [...root.getElementsByTagNameNS(NS.text, '*')]
      .filter(el => (el.localName === 'p' || el.localName === 'h'))
      .filter(el => !insideTag(el, 'tracked-changes') && !insideTag(el, 'table-of-content'));
  }

  /** Runs of a paragraph: [{ text, bold, italic, underline, size }] with the paragraph's style under each span. */
  runs(p) {
    const fam = 'paragraph', pname = A(p, 'text', 'style-name');
    const base = this.textProps(fam, pname);
    const out = [];
    const walk = (node, props) => {
      for (const n of node.childNodes) {
        if (n.nodeType === 3) { out.push({ text: n.nodeValue, ...props }); continue; }
        if (n.nodeType !== 1) continue;
        const ln = n.localName, ns = n.namespaceURI;
        if (ns === NS.text && ln === 's') { out.push({ text: ' '.repeat(+(A(n, 'text', 'c') || 1)), ...props }); continue; }
        if (ns === NS.text && (ln === 'tab' || ln === 'line-break')) { out.push({ text: ' ', ...props }); continue; }
        if (ns === NS.office && ln === 'annotation') continue;
        if (ns === NS.draw) continue;
        if (ns === NS.text && (ln === 'note' || ln === 'tracked-changes')) continue;
        if (ns === NS.text && ln === 'span') { walk(n, { ...props, ...this.textProps('text', A(n, 'text', 'style-name'), true) }); continue; }
        walk(n, props);
      }
    };
    walk(p, base);
    return out;
  }

  textProps(family, name, onlySet = false) {
    const fw = this.st.prop(family, name, 'text', 'fo', 'font-weight');
    const fs = this.st.prop(family, name, 'text', 'fo', 'font-style');
    const ul = this.st.prop(family, name, 'text', 'style', 'text-underline-style');
    const sz = this.st.prop(family, name, 'text', 'fo', 'font-size');
    const r = {};
    if (!onlySet || fw) r.bold = isBold(fw);
    if (!onlySet || fs) r.italic = fs === 'italic' || fs === 'oblique';
    if (!onlySet || ul) r.underline = !!ul && ul !== 'none';
    if (!onlySet || (sz && /pt$/.test(sz))) r.size = sz && /pt$/.test(sz) ? parseFloat(sz) : 12;
    return r;
  }

  text(p) { return this.runs(p).map(r => r.text).join(''); }
  allText() { return this.paragraphs().map(p => this.text(p)).join('\n'); }

  /** The first paragraph whose text contains `needle` (case-insensitive). */
  find(needle) {
    const n = needle.toLowerCase();
    return this.paragraphs().find(p => this.text(p).toLowerCase().includes(n)) || null;
  }

  /** Is every character of `needle` (in the paragraph that has it) set in this way? prop: bold|italic|underline */
  styled(needle, prop) {
    const n = needle.toLowerCase();
    for (const p of this.paragraphs()) {
      const runs = this.runs(p);
      const full = runs.map(r => r.text).join('');
      const at = full.toLowerCase().indexOf(n);
      if (at < 0) continue;
      let i = 0, ok = true;
      for (const r of runs) {
        const s = i, e = i + r.text.length;
        if (e > at && s < at + n.length && r.text.trim() && !r[prop]) {
          // Only the characters that overlap the needle and are not spaces matter.
          const part = r.text.slice(Math.max(0, at - s), Math.min(r.text.length, at + n.length - s));
          if (part.trim()) ok = false;
        }
        i = e;
      }
      if (ok) return true;
    }
    return false;
  }

  /** Largest font size (pt) used on the text `needle`. */
  sizeOf(needle) {
    const n = needle.toLowerCase();
    let best = 0;
    for (const p of this.paragraphs()) {
      const runs = this.runs(p);
      const full = runs.map(r => r.text).join('').toLowerCase();
      const at = full.indexOf(n);
      if (at < 0) continue;
      let i = 0;
      for (const r of runs) { if (i + r.text.length > at && i < at + n.length && r.text.trim()) best = Math.max(best, r.size); i += r.text.length; }
    }
    return best;
  }

  /** Paragraph alignment: start|center|end|justify (left and right are mapped to start and end). */
  align(p) {
    const v = this.st.prop('paragraph', A(p, 'text', 'style-name'), 'paragraph', 'fo', 'text-align') || 'start';
    return { left: 'start', right: 'end' }[v] || v;
  }

  /** Heading level of a paragraph: text:h outline level, or a "Heading N" paragraph style. 0 if none. */
  headingLevel(p) {
    if (p.localName === 'h') return +(A(p, 'text', 'outline-level') || 1);
    for (let n = 1; n <= 6; n++) if (this.st.inherits('paragraph', A(p, 'text', 'style-name'), `Heading ${n}`)) return n;
    return 0;
  }

  /** Lists: [{ ordered, items: [text] }] for top-level lists in the body. */
  lists() {
    const out = [];
    for (const l of all(this.body, 'text', 'list')) {
      if (insideTag(l.parentElement, 'list') || insideTag(l, 'tracked-changes')) continue;
      const items = kids(l, 'text', 'list-item').map(li => li.textContent.trim()).filter(Boolean);
      if (!items.length) continue;
      out.push({ ordered: this.listOrdered(l), items });
    }
    return out;
  }

  listOrdered(l) {
    let name = A(l, 'text', 'style-name');
    if (!name) {
      const p = l.getElementsByTagNameNS(NS.text, 'p')[0] || l.getElementsByTagNameNS(NS.text, 'h')[0];
      if (p) name = this.st.prop('paragraph', A(p, 'text', 'style-name'), 'paragraph', 'style', 'list-style-name')
        || listStyleOfPara(this.st, A(p, 'text', 'style-name'));
    }
    const ls = name && this.st.lists.get(name);
    if (!ls) return null;
    const lvl = [...ls.children].find(c => A(c, 'text', 'level') === '1') || ls.firstElementChild;
    if (!lvl) return null;
    if (lvl.localName === 'list-level-style-number') return (A(lvl, 'style', 'num-format') || '') !== '';
    return false;
  }

  /** Writer tables: [{ name, rows: [[{ text, el }]] }] */
  tables() {
    return all(this.body, 'table', 'table').filter(t => !insideTag(t.parentElement, 'table')).map(t => ({
      name: A(t, 'table', 'name'),
      rows: rowsOf(t).map(r => cellsOf(r).map(c => ({ text: c.textContent.trim(), el: c }))),
    }));
  }

  /** Is all the text in this table cell bold? */
  cellBold(cellEl) {
    const ps = [...cellEl.getElementsByTagNameNS(NS.text, 'p')];
    if (!ps.length) return false;
    return ps.some(p => this.text(p).trim()) && ps.every(p => this.runs(p).filter(r => r.text.trim()).every(r => r.bold));
  }

  hasTOC() {
    const t = all(this.body, 'text', 'table-of-content')[0];
    if (!t) return null;
    const body = kids(t, 'text', 'index-body')[0];
    const entries = body ? [...body.getElementsByTagNameNS(NS.text, 'p')].filter(p => !insideTag(p, 'index-title')).map(p => p.textContent.trim()).filter(Boolean) : [];
    return { entries };
  }

  // ----- Pages (Writer) -----
  masterPage(name = 'Standard') {
    const mps = all(this.stylesXml, 'style', 'master-page');
    return mps.find(m => A(m, 'style', 'name') === name) || mps[0] || null;
  }
  pageLayout(mp) {
    const name = mp && A(mp, 'style', 'page-layout-name');
    const pl = all(this.stylesXml, 'style', 'page-layout').find(p => A(p, 'style', 'name') === name);
    const pp = pl && kids(pl, 'style', 'page-layout-properties')[0];
    if (!pp) return null;
    const len = (v) => (v ? parseFloat(v) * ({ cm: 10, mm: 1, in: 25.4, pt: 0.3528 }[v.replace(/[\d.]/g, '')] || 1) : 0);
    return { orientation: A(pp, 'style', 'print-orientation'), width: len(A(pp, 'fo', 'page-width')), height: len(A(pp, 'fo', 'page-height')) };
  }
  /** Master pages used by the body (the first paragraph's style may name another master page). */
  usedMasterPages() {
    const names = new Set(['Standard']);
    for (const p of this.paragraphs().slice(0, 3)) {
      for (const el of this.st.chain('paragraph', A(p, 'text', 'style-name'))) {
        const m = A(el, 'style', 'master-page-name');
        if (m) names.add(m);
      }
    }
    return [...names].map(n => this.masterPage(n)).filter(Boolean);
  }
  headerFooter(which) {
    const out = [];
    for (const mp of this.usedMasterPages()) for (const h of kids(mp, 'style', which)) out.push(h);
    return out;
  }

  // ----- Spreadsheets -----
  sheets() {
    return all(this.body, 'table', 'table').filter(t => !insideTag(t.parentElement, 'table')).map(t => new Sheet(this, t));
  }

  /** Charts: [{ class, title }] from embedded chart objects (zip parts) or inline ones. */
  async charts() {
    const out = [];
    for (const obj of all(this.body, 'draw', 'object')) {
      let cdoc = null;
      const href = A(obj, 'xlink', 'href');
      if (href) {
        const dir = href.replace(/^\.\//, '').replace(/\/$/, '');
        cdoc = await this.readPart(dir + '/content.xml');
      } else {
        cdoc = obj;
      }
      const ch = cdoc && all(cdoc, 'chart', 'chart')[0];
      if (!ch) continue;
      const title = all(ch, 'chart', 'title')[0];
      out.push({ class: (A(ch, 'chart', 'class') || '').replace(/^chart:/, ''), title: title ? title.textContent.trim() : '' });
    }
    return out;
  }

  autofilter() {
    return all(this.content, 'table', 'database-range').some(r => A(r, 'table', 'display-filter-buttons') === 'true');
  }

  // ----- Presentations -----
  slides() {
    return all(this.body, 'draw', 'page').map(pg => {
      const frames = kids(pg, 'draw', 'frame');
      const cls = (c) => frames.filter(f => A(f, 'presentation', 'class') === c);
      // The title is the title placeholder; a slide made without layouts (or by another program) may have plain text
      // boxes only, and then the top box without a list counts as the title.
      let titleFrames = cls('title');
      if (!titleFrames.length) {
        const plain = frames.filter(f => !A(f, 'presentation', 'class') && f.textContent.trim() && !all(f, 'text', 'list').length);
        const y = (f) => parseFloat(A(f, 'svg', 'y') || '0');
        plain.sort((a, b) => y(a) - y(b));
        titleFrames = plain.slice(0, 1);
      }
      const title = titleFrames.map(f => f.textContent.trim()).join(' ');
      const bullets = [...cls('outline'), ...frames.filter(f => !A(f, 'presentation', 'class') && !titleFrames.includes(f))]
        .flatMap(f => all(f, 'text', 'list-item')).map(li => li.textContent.trim()).filter(Boolean);
      const texts = frames.map(f => f.textContent.trim()).filter(Boolean);
      const dp = A(pg, 'draw', 'style-name');
      const sty = dp && this.st.map.get('drawing-page:' + dp);
      const props = sty && kids(sty, 'style', 'drawing-page-properties')[0];
      const transition = !!(props && (A(props, 'smil', 'type') || A(props, 'presentation', 'transition-type') || A(props, 'presentation', 'transition-style')))
        || all(pg, 'anim', 'transitionFilter').length > 0;
      return { title, bullets, texts, transition };
    });
  }
}

function listStyleOfPara(st, name) {
  for (const el of st.chain('paragraph', name)) { const v = A(el, 'style', 'list-style-name'); if (v) return v; }
  return null;
}

function insideTag(el, local) {
  for (let e = el; e; e = e.parentElement) if (e.localName === local) return true;
  return false;
}

// Rows of a table, through header-rows and row-groups, with repeats expanded (capped).
function rowsOf(t, cap = 400) {
  const out = [];
  const walk = (el) => {
    for (const c of el.children) {
      if (out.length >= cap) return;
      if (c.namespaceURI !== NS.table) continue;
      if (c.localName === 'table-row') {
        const rep = Math.min(+(A(c, 'table', 'number-rows-repeated') || 1), cap - out.length);
        const empty = !c.textContent.trim();
        for (let i = 0; i < (empty && rep > 2 ? 1 : rep); i++) out.push(c);
      } else if (['table-header-rows', 'table-rows', 'table-row-group'].includes(c.localName)) walk(c);
    }
  };
  walk(t);
  return out;
}
function cellsOf(r, cap = 60) {
  const out = [];
  for (const c of r.children) {
    if (c.namespaceURI !== NS.table || !['table-cell', 'covered-table-cell'].includes(c.localName)) continue;
    const rep = Math.min(+(A(c, 'table', 'number-columns-repeated') || 1), cap - out.length);
    for (let i = 0; i < rep && out.length < cap; i++) out.push(c);
    if (out.length >= cap) break;
  }
  return out;
}

/** A spreadsheet: cells by address ("B2"), with formula, value and text. */
export class Sheet {
  constructor(doc, t) {
    this.doc = doc;
    this.name = A(t, 'table', 'name');
    this.colStyles = [];
    for (const col of all(t, 'table', 'table-column')) {
      const rep = Math.min(+(A(col, 'table', 'number-columns-repeated') || 1), 60);
      for (let i = 0; i < rep; i++) this.colStyles.push(A(col, 'table', 'default-cell-style-name'));
    }
    this.rows = rowsOf(t, 400).map(r => cellsOf(r, 60));
    this.rowEls = rowsOf(t, 400);
  }
  cell(ref) {
    const m = /^([A-Z]+)(\d+)$/.exec(ref);
    if (!m) return null;
    let c = 0;
    for (const ch of m[1]) c = c * 26 + (ch.charCodeAt(0) - 64);
    const el = this.rows[+m[2] - 1]?.[c - 1];
    if (!el) return { ref, formula: '', value: null, text: '', type: null, el: null, style: this.colStyles[c - 1] };
    const type = A(el, 'office', 'value-type');
    const raw = A(el, 'office', 'value') ?? A(el, 'office', 'string-value');
    const text = [...el.getElementsByTagNameNS(NS.text, 'p')].map(p => p.textContent).join('\n');
    const f = A(el, 'table', 'formula') || '';
    return {
      ref, el, type, text,
      formula: normFormula(f),
      value: ['float', 'percentage', 'currency'].includes(type) ? +raw : (type === 'string' ? (raw ?? text) : (raw ?? (text || null))),
      style: A(el, 'table', 'style-name') || A(this.rowEls[+m[2] - 1], 'table', 'default-cell-style-name') || this.colStyles[c - 1],
    };
  }
  bold(ref) {
    const c = this.cell(ref);
    if (!c?.el) return false;
    if (isBold(this.doc.st.prop('table-cell', c.style, 'text', 'fo', 'font-weight'))) return true;
    const ps = [...c.el.getElementsByTagNameNS(NS.text, 'p')];
    return ps.length > 0 && ps.every(p => this.doc.runs(p).filter(r => r.text.trim()).every(r => r.bold));
  }
  /** Values of a column from row a to row b (inclusive). */
  column(col, a, b) { const out = []; for (let r = a; r <= b; r++) out.push(this.cell(col + r)); return out; }
}

/** "of:=SUM([.B2:.F2])" -> "=SUM(B2:F2)"; sheet-qualified refs keep their sheet. */
export function normFormula(f) {
  if (!f) return '';
  return f.replace(/^(of|oooc|msoxl):/, '').replace(/\[\$?([^\].]*)\.\$?([A-Z]+)\$?(\d+)(?::\$?\.?\$?([A-Z]+)\$?(\d+))?\]/g,
    (_, sh, c1, r1, c2, r2) => (sh ? sh + '.' : '') + c1 + r1 + (c2 ? ':' + c2 + r2 : ''))
    .replace(/\$/g, '').replace(/\s+/g, '').toUpperCase();
}
