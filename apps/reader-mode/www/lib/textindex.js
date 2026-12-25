// A flat, readable copy of the text under a root element, with a map back to DOM text nodes, so offsets from
// segmentation and TTS marks become DOM Ranges. Block elements are separated by a newline, so sentences never run
// across paragraphs. Nothing in the DOM is changed: highlights use the CSS Custom Highlight API.

const SKIP = 'script, style, noscript, template, textarea, input, select, button, svg, [aria-hidden="true"], [hidden], [data-rm-skip], .rm-ui';
const BLOCK = new Set(['P', 'DIV', 'LI', 'H1', 'H2', 'H3', 'H4', 'H5', 'H6', 'BLOCKQUOTE', 'SECTION', 'ARTICLE', 'TD', 'TH', 'TR',
  'DT', 'DD', 'FIGCAPTION', 'BR', 'HR', 'PRE', 'MAIN', 'HEADER', 'FOOTER', 'ASIDE', 'NAV', 'UL', 'OL', 'TABLE', 'FIGURE']);

export class TextIndex {
  constructor(root) {
    this.root = root;
    this.text = '';
    this.nodes = [];   // { node, start, end } in `text`
    this.build();
  }

  build() {
    let text = '';
    const nodes = [];
    const sep = () => { if (text && !text.endsWith('\n')) text += '\n'; };
    const walk = el => {
      for (let n = el.firstChild; n; n = n.nextSibling) {
        if (n.nodeType === 3) {
          const v = n.nodeValue.replace(/[\t\r\n]/g, ' ');
          if (!v) continue;
          nodes.push({ node: n, start: text.length, end: text.length + v.length });
          text += v;
        } else if (n.nodeType === 1) {
          if (n.matches(SKIP)) continue;
          const block = BLOCK.has(n.tagName) || /^(block|list-item|flex|grid|table)/.test(getComputedStyle(n).display);
          if (block) sep();
          walk(n);
          if (block) sep();
        }
      }
    };
    walk(this.root);
    this.text = text;
    this.nodes = nodes;
  }

  /** The DOM position of a text offset. */
  pos(offset, preferEnd = false) {
    const ns = this.nodes;
    let lo = 0, hi = ns.length - 1, best = null;
    while (lo <= hi) {
      const mid = (lo + hi) >> 1, n = ns[mid];
      if (offset < n.start) hi = mid - 1;
      else if (offset > n.end || (offset === n.end && !preferEnd)) lo = mid + 1;
      else { best = n; break; }
    }
    if (!best) {
      // offset sits on a separator: use the start of the next node (or end of the previous)
      best = ns.find(n => n.start >= offset) || ns[ns.length - 1];
      if (!best) return null;
      return offset <= best.start ? { node: best.node, offset: 0 } : { node: best.node, offset: best.node.nodeValue.length };
    }
    return { node: best.node, offset: Math.min(best.node.nodeValue.length, offset - best.start) };
  }

  range(start, end) {
    const a = this.pos(start), b = this.pos(end, true);
    if (!a || !b) return null;
    const r = document.createRange();
    try { r.setStart(a.node, a.offset); r.setEnd(b.node, b.offset); } catch { return null; }
    return r;
  }

  /** The text offset of a DOM point (e.g. from caretPositionFromPoint), or -1. */
  offsetOf(node, offset) {
    const n = this.nodes.find(x => x.node === node);
    return n ? n.start + Math.min(offset, n.end - n.start) : -1;
  }

  /** The language of the element holding an offset, from the nearest lang attribute, or null. */
  langAt(offset) {
    const p = this.pos(offset);
    const el = p?.node.parentElement?.closest('[lang]');
    const l = el?.getAttribute('lang')?.toLowerCase() || '';
    return l.startsWith('hi') ? 'hi' : l.startsWith('en') ? 'en' : null;
  }
}

/** Named highlights (::highlight(name)); a no-op where the Custom Highlight API is missing. */
export class Highlights {
  constructor(prefix = 'rm') { this.prefix = prefix; this.ok = typeof CSS !== 'undefined' && 'highlights' in CSS; }
  set(name, range) {
    if (!this.ok) return;
    const key = `${this.prefix}-${name}`;
    if (!range) { CSS.highlights.delete(key); return; }
    const h = new Highlight(range);
    h.priority = { sentence: 0, word: 1, syl: 2, cursor: 3 }[name] ?? 0;
    CSS.highlights.set(key, h);
  }
  clear() { if (this.ok) for (const k of [...CSS.highlights.keys()]) if (k.startsWith(this.prefix + '-')) CSS.highlights.delete(k); }
}
