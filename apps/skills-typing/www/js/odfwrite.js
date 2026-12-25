// Builds small OpenDocument files (starter files for the office tasks, and solved copies for the tests).
// Everything is written here from scratch; LibreOffice opens and re-saves them in its own way.
import { zip } from './odf.js';

export const esc = (s) => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));

const NSDECL = [
  'office="urn:oasis:names:tc:opendocument:xmlns:office:1.0"', 'style="urn:oasis:names:tc:opendocument:xmlns:style:1.0"',
  'text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"', 'table="urn:oasis:names:tc:opendocument:xmlns:table:1.0"',
  'draw="urn:oasis:names:tc:opendocument:xmlns:drawing:1.0"', 'fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0"',
  'xlink="http://www.w3.org/1999/xlink"', 'dc="http://purl.org/dc/elements/1.1/"',
  'meta="urn:oasis:names:tc:opendocument:xmlns:meta:1.0"', 'number="urn:oasis:names:tc:opendocument:xmlns:datastyle:1.0"',
  'svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0"', 'chart="urn:oasis:names:tc:opendocument:xmlns:chart:1.0"',
  'presentation="urn:oasis:names:tc:opendocument:xmlns:presentation:1.0"', 'smil="urn:oasis:names:tc:opendocument:xmlns:smil-compatible:1.0"',
  'anim="urn:oasis:names:tc:opendocument:xmlns:animation:1.0"', 'of="urn:oasis:names:tc:opendocument:xmlns:of:1.2"',
].map(d => 'xmlns:' + d).join(' ');

const HEAD = '<?xml version="1.0" encoding="UTF-8"?>\n';
const MIMES = {
  odt: 'application/vnd.oasis.opendocument.text',
  ods: 'application/vnd.oasis.opendocument.spreadsheet',
  odp: 'application/vnd.oasis.opendocument.presentation',
};

function manifest(kind, extra = []) {
  const e = (p, t) => `<manifest:file-entry manifest:full-path="${p}" manifest:media-type="${t}"/>`;
  return HEAD + '<manifest:manifest xmlns:manifest="urn:oasis:names:tc:opendocument:xmlns:manifest:1.0" manifest:version="1.3">'
    + e('/', MIMES[kind]) + e('content.xml', 'text/xml') + e('styles.xml', 'text/xml') + e('meta.xml', 'text/xml')
    + extra.map(([p, t]) => e(p, t)).join('') + '</manifest:manifest>';
}
const META = HEAD + `<office:document-meta ${NSDECL} office:version="1.3"><office:meta><meta:generator>Khoj OS skills</meta:generator></office:meta></office:document-meta>`;

/** Package a document. parts: { content, styles, objects: [[folder, { 'content.xml': xml }, mediaType]] } */
export function pack(kind, { content, styles, objects = [] }) {
  const files = [['mimetype', MIMES[kind]], ['content.xml', content], ['styles.xml', styles], ['meta.xml', META]];
  const ex = [];
  for (const [dir, parts, type] of objects) {
    ex.push([dir + '/', type]);
    for (const [name, xml] of Object.entries(parts)) { files.push([`${dir}/${name}`, xml]); ex.push([`${dir}/${name}`, 'text/xml']); }
  }
  files.push(['META-INF/manifest.xml', manifest(kind, ex)]);
  return zip(files, MIMES[kind]);
}

// ---------- Writer ----------
const FONTS = '<office:font-face-decls><style:font-face style:name="Liberation Serif" svg:font-family="\'Liberation Serif\'" style:font-family-generic="roman"/>'
  + '<style:font-face style:name="Liberation Sans" svg:font-family="\'Liberation Sans\'" style:font-family-generic="swiss"/></office:font-face-decls>';

/** Writer styles.xml. page: { landscape, header, footerPageNumber } */
export function odtStyles({ landscape = false, header = null, footerPageNumber = false } = {}) {
  const [w, h] = landscape ? ['29.7cm', '21cm'] : ['21cm', '29.7cm'];
  const hdr = header ? `<style:header><text:p text:style-name="Header">${esc(header)}</text:p></style:header>` : '';
  const ftr = footerPageNumber ? '<style:footer><text:p text:style-name="Footer">Page <text:page-number text:select-page="current">1</text:page-number></text:p></style:footer>' : '';
  const hf = (header ? '<style:header-style><style:header-footer-properties fo:min-height="0.6cm" fo:margin-bottom="0.3cm"/></style:header-style>' : '<style:header-style/>')
    + (footerPageNumber ? '<style:footer-style><style:header-footer-properties fo:min-height="0.6cm" fo:margin-top="0.3cm"/></style:footer-style>' : '<style:footer-style/>');
  return HEAD + `<office:document-styles ${NSDECL} office:version="1.3">${FONTS}<office:styles>`
    + '<style:default-style style:family="paragraph"><style:paragraph-properties fo:orphans="2" fo:widows="2"/><style:text-properties style:font-name="Liberation Serif" fo:font-size="12pt" fo:language="en" fo:country="IN"/></style:default-style>'
    + '<style:style style:name="Standard" style:family="paragraph" style:class="text"/>'
    + '<style:style style:name="Text_20_body" style:display-name="Text body" style:family="paragraph" style:parent-style-name="Standard" style:class="text"><style:paragraph-properties fo:margin-top="0cm" fo:margin-bottom="0.25cm"/></style:style>'
    + '<style:style style:name="Heading" style:family="paragraph" style:parent-style-name="Standard" style:next-style-name="Text_20_body" style:class="text"><style:paragraph-properties fo:margin-top="0.42cm" fo:margin-bottom="0.21cm" fo:keep-with-next="always"/><style:text-properties style:font-name="Liberation Sans" fo:font-size="14pt"/></style:style>'
    + '<style:style style:name="Heading_20_1" style:display-name="Heading 1" style:family="paragraph" style:parent-style-name="Heading" style:next-style-name="Text_20_body" style:default-outline-level="1" style:class="text"><style:text-properties fo:font-size="18pt" fo:font-weight="bold"/></style:style>'
    + '<style:style style:name="Heading_20_2" style:display-name="Heading 2" style:family="paragraph" style:parent-style-name="Heading" style:next-style-name="Text_20_body" style:default-outline-level="2" style:class="text"><style:text-properties fo:font-size="16pt" fo:font-weight="bold"/></style:style>'
    + '<style:style style:name="Header" style:family="paragraph" style:parent-style-name="Standard" style:class="extra"/>'
    + '<style:style style:name="Footer" style:family="paragraph" style:parent-style-name="Standard" style:class="extra"/>'
    + '<style:style style:name="Table_20_Contents" style:display-name="Table Contents" style:family="paragraph" style:parent-style-name="Standard" style:class="extra"/>'
    + '</office:styles><office:automatic-styles>'
    + `<style:page-layout style:name="pm1"><style:page-layout-properties fo:page-width="${w}" fo:page-height="${h}" style:print-orientation="${landscape ? 'landscape' : 'portrait'}" fo:margin-top="2cm" fo:margin-bottom="2cm" fo:margin-left="2cm" fo:margin-right="2cm"/>${hf}</style:page-layout>`
    + `</office:automatic-styles><office:master-styles><style:master-page style:name="Standard" style:page-layout-name="pm1">${hdr}${ftr}</style:master-page></office:master-styles></office:document-styles>`;
}

/** Writer content.xml. auto: automatic style XML; body: the body XML. */
export function odtContent(auto, body) {
  return HEAD + `<office:document-content ${NSDECL} office:version="1.3">${FONTS}<office:automatic-styles>${auto}</office:automatic-styles>`
    + `<office:body><office:text>${body}</office:text></office:body></office:document-content>`;
}

export const pStyle = (name, { align, bold, size } = {}) => `<style:style style:name="${name}" style:family="paragraph" style:parent-style-name="Standard">`
  + (align ? `<style:paragraph-properties fo:text-align="${align}"/>` : '')
  + (bold || size ? `<style:text-properties${bold ? ' fo:font-weight="bold" style:font-weight-asian="bold" style:font-weight-complex="bold"' : ''}${size ? ` fo:font-size="${size}pt"` : ''}/>` : '')
  + '</style:style>';
export const tStyle = (name, { bold } = {}) => `<style:style style:name="${name}" style:family="text"><style:text-properties${bold ? ' fo:font-weight="bold"' : ''}/></style:style>`;
export const P = (text, style = 'Standard') => `<text:p text:style-name="${style}">${esc(text)}</text:p>`;
export const H = (text, level) => `<text:h text:style-name="Heading_20_${level}" text:outline-level="${level}">${esc(text)}</text:h>`;
export const span = (text, style) => `<text:span text:style-name="${style}">${esc(text)}</text:span>`;

export const listStyles = '<text:list-style style:name="L1"><text:list-level-style-bullet text:level="1" text:bullet-char="•"><style:list-level-properties text:list-level-position-and-space-mode="label-alignment"><style:list-level-label-alignment text:label-followed-by="listtab" text:list-tab-stop-position="1.27cm" fo:text-indent="-0.635cm" fo:margin-left="1.27cm"/></style:list-level-properties></text:list-level-style-bullet></text:list-style>'
  + '<text:list-style style:name="L2"><text:list-level-style-number text:level="1" style:num-suffix="." style:num-format="1"><style:list-level-properties text:list-level-position-and-space-mode="label-alignment"><style:list-level-label-alignment text:label-followed-by="listtab" text:list-tab-stop-position="1.27cm" fo:text-indent="-0.635cm" fo:margin-left="1.27cm"/></style:list-level-properties></text:list-level-style-number></text:list-style>';
export const list = (items, style) => `<text:list text:style-name="${style}">${items.map(i => `<text:list-item>${P(i)}</text:list-item>`).join('')}</text:list>`;

export function writerTable(name, rows, { headBold = false } = {}) {
  const cols = rows[0].length;
  return `<table:table table:name="${name}" table:style-name="${name}"><table:table-column table:number-columns-repeated="${cols}"/>`
    + rows.map((r, i) => '<table:table-row>' + r.map(c => `<table:table-cell office:value-type="string"><text:p text:style-name="${i === 0 && headBold ? 'PB' : 'Table_20_Contents'}">${esc(c)}</text:p></table:table-cell>`).join('') + '</table:table-row>').join('')
    + '</table:table>';
}
export const writerTableStyle = (name) => `<style:style style:name="${name}" style:family="table"><style:table-properties style:width="17cm" table:align="margins"/></style:style>`;

// ---------- Calc ----------
/** A cell: string, number, or { f: 'of:=...', v: number|string, bold } */
function cellXml(c) {
  if (c === null || c === undefined || c === '') return '<table:table-cell/>';
  const st = typeof c === 'object' && c.bold ? ' table:style-name="ceB"' : '';
  if (typeof c === 'object' && !('f' in c)) c = { ...c, f: null };
  if (typeof c === 'object') {
    const f = c.f ? ` table:formula="${esc(c.f)}"` : '';
    if (typeof c.v === 'number') return `<table:table-cell${st}${f} office:value-type="float" office:value="${c.v}"><text:p>${c.v}</text:p></table:table-cell>`;
    return `<table:table-cell${st}${f} office:value-type="string" office:string-value="${esc(c.v)}"><text:p>${esc(c.v)}</text:p></table:table-cell>`;
  }
  if (typeof c === 'number') return `<table:table-cell office:value-type="float" office:value="${c}"><text:p>${c}</text:p></table:table-cell>`;
  return `<table:table-cell office:value-type="string"><text:p>${esc(c)}</text:p></table:table-cell>`;
}

export function sheet(name, rows, { shapes = '' } = {}) {
  const cols = Math.max(...rows.map(r => r.length));
  return `<table:table table:name="${esc(name)}">${shapes}<table:table-column table:number-columns-repeated="${cols}"/>`
    + rows.map(r => '<table:table-row>' + r.map(cellXml).join('') + '</table:table-row>').join('') + '</table:table>';
}

export function odsContent(tablesXml, after = '') {
  return HEAD + `<office:document-content ${NSDECL} office:version="1.3"><office:automatic-styles>`
    + '<style:style style:name="ceB" style:family="table-cell" style:parent-style-name="Default"><style:text-properties fo:font-weight="bold" style:font-weight-asian="bold" style:font-weight-complex="bold"/></style:style>'
    + `</office:automatic-styles><office:body><office:spreadsheet>${tablesXml}${after}</office:spreadsheet></office:body></office:document-content>`;
}
export const odsStyles = () => HEAD + `<office:document-styles ${NSDECL} office:version="1.3"><office:styles>`
  + '<style:default-style style:family="table-cell"><style:text-properties style:font-name="Liberation Sans" fo:font-size="10pt"/></style:default-style>'
  + '<style:style style:name="Default" style:family="table-cell"/></office:styles></office:document-styles>';

export function chartObject(sheetName, range, cats, vals, label, title) {
  const q = (r) => `${sheetName}.${r}`;
  return HEAD + `<office:document-content ${NSDECL} office:version="1.3"><office:body><office:chart>`
    + `<chart:chart chart:class="chart:bar" svg:width="12cm" svg:height="7.5cm"><chart:title><text:p>${esc(title)}</text:p></chart:title>`
    + `<chart:plot-area table:cell-range-address="${q(range)}" chart:data-source-has-labels="both">`
    + `<chart:axis chart:dimension="x" chart:name="primary-x"><chart:categories table:cell-range-address="${q(cats)}"/></chart:axis>`
    + '<chart:axis chart:dimension="y" chart:name="primary-y"/>'
    + `<chart:series chart:values-cell-range-address="${q(vals)}" chart:label-cell-address="${q(label)}" chart:class="chart:bar"/>`
    + '</chart:plot-area></chart:chart></office:chart></office:body></office:document-content>';
}

// ---------- Impress ----------
export function odpStyles() {
  // Title and outline placeholders on the master page, as Impress writes them, so Impress keeps the slide layouts.
  const ph = (cls, y, h) => `<draw:frame presentation:style-name="Default-${cls === 'title' ? 'title' : 'outline1'}" draw:layer="backgroundobjects" svg:width="25cm" svg:height="${h}cm" svg:x="1.5cm" svg:y="${y}cm" presentation:class="${cls}" presentation:placeholder="true"><draw:text-box/></draw:frame>`;
  return HEAD + `<office:document-styles ${NSDECL} office:version="1.3"><office:styles>`
    + '<style:default-style style:family="graphic"><style:text-properties style:font-name="Liberation Sans" fo:font-size="24pt"/></style:default-style>'
    + '<style:style style:name="Default-title" style:family="presentation"><style:graphic-properties draw:stroke="none" draw:fill="none" draw:textarea-vertical-align="middle"/><style:paragraph-properties fo:text-align="center"/><style:text-properties fo:font-size="40pt"/></style:style>'
    + '<style:style style:name="Default-subtitle" style:family="presentation"><style:graphic-properties draw:stroke="none" draw:fill="none" draw:textarea-vertical-align="middle"/><style:paragraph-properties fo:text-align="center"/><style:text-properties fo:font-size="28pt"/></style:style>'
    + '<style:style style:name="Default-outline1" style:family="presentation"><style:graphic-properties draw:stroke="none" draw:fill="none"/><style:text-properties fo:font-size="28pt"/></style:style>'
    + '</office:styles><office:automatic-styles>'
    + '<style:page-layout style:name="PM1"><style:page-layout-properties fo:margin-top="0cm" fo:margin-bottom="0cm" fo:margin-left="0cm" fo:margin-right="0cm" fo:page-width="28cm" fo:page-height="15.75cm" style:print-orientation="landscape"/></style:page-layout>'
    + '<style:style style:name="Mdp1" style:family="drawing-page"><style:drawing-page-properties draw:fill="solid" draw:fill-color="#ffffff"/></style:style>'
    + '</office:automatic-styles><office:master-styles><style:master-page style:name="Default" style:page-layout-name="PM1" draw:style-name="Mdp1">'
    + ph('title', 0.8, 2.6) + ph('outline', 4, 10) + '</style:master-page></office:master-styles></office:document-styles>';
}

/** slides: [{ title, subtitle?, bullets?, body? }], transition: add a fade to every slide */
export function odpContent(slides, { transition = false } = {}) {
  const frame = (cls, y, h, inner) => `<draw:frame presentation:style-name="pr-${cls}" draw:layer="layout" presentation:class="${cls}" svg:width="25cm" svg:height="${h}cm" svg:x="1.5cm" svg:y="${y}cm"><draw:text-box>${inner}</draw:text-box></draw:frame>`;
  const pages = slides.map((s, i) => {
    let x = frame('title', 0.8, 2.6, `<text:p>${esc(s.title)}</text:p>`);
    if (s.subtitle) x += frame('subtitle', 5, 2.5, `<text:p>${esc(s.subtitle)}</text:p>`);
    if (s.bullets) x += frame('outline', 4, 10, `<text:list>${s.bullets.map(b => `<text:list-item><text:p>${esc(b)}</text:p></text:list-item>`).join('')}</text:list>`);
    if (s.body) x += frame('outline', 4, 10, `<text:p>${esc(s.body)}</text:p>`);
    return `<draw:page draw:name="page${i + 1}" draw:style-name="dp1" draw:master-page-name="Default">${x}</draw:page>`;
  }).join('');
  const dp = transition
    ? '<style:style style:name="dp1" style:family="drawing-page"><style:drawing-page-properties presentation:transition-speed="medium" smil:type="fade" smil:subtype="crossfade"/></style:style>'
    : '<style:style style:name="dp1" style:family="drawing-page"/>';
  const pr = ['title', 'subtitle', 'outline'].map(c => `<style:style style:name="pr-${c}" style:family="presentation" style:parent-style-name="Default-${c === 'outline' ? 'outline1' : c}"/>`).join('');
  return HEAD + `<office:document-content ${NSDECL} office:version="1.3"><office:automatic-styles>${dp}${pr}</office:automatic-styles>`
    + `<office:body><office:presentation>${pages}</office:presentation></office:body></office:document-content>`;
}
