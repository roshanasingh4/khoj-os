// A one-series line chart of reading speed by day, drawn in SVG with the OS tokens. One series, so no legend; the
// newest point is labelled; every point has a hover and focus tooltip; the same numbers are in a table below.

const NS = 'http://www.w3.org/2000/svg';
const el = (name, attrs = {}) => {
  const e = document.createElementNS(NS, name);
  for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, v);
  return e;
};

/**
 * points: [{ date: 'YYYY-MM-DD', value }] oldest first. fmtDate(date) and fmtValue(v) label them.
 * Returns an element: the chart and, under it, a table of the same numbers for screen readers.
 */
export function lineChart(points, { fmtDate, fmtValue, label, tableCaption }) {
  const wrap = document.createElement('figure');
  wrap.className = 'rc-chart';
  const W = 640, H = 220, L = 36, R = 20, T = 16, B = 30;
  const svg = el('svg', { viewBox: `0 0 ${W} ${H}`, role: 'img', 'aria-label': label });
  const max = Math.max(10, ...points.map(p => p.value));
  const top = Math.ceil(max / 10) * 10;
  const n = points.length;
  const x = i => (n <= 1 ? (L + W - R) / 2 : L + (i * (W - L - R)) / (n - 1));
  const y = v => T + (1 - v / top) * (H - T - B);
  // Recessive grid: three lines and their values.
  for (const g of [0, top / 2, top]) {
    svg.append(el('line', { x1: L, x2: W - R, y1: y(g), y2: y(g), class: 'rc-chart-grid' }));
    const tx = el('text', { x: L - 8, y: y(g) + 4, class: 'rc-chart-axis', 'text-anchor': 'end' });
    tx.textContent = fmtValue(g);
    svg.append(tx);
  }
  if (n) {
    for (const i of [0, n - 1].filter((v, k, a) => a.indexOf(v) === k)) {
      const tx = el('text', { x: x(i), y: H - 8, class: 'rc-chart-axis', 'text-anchor': i === 0 && n > 1 ? 'start' : 'end' });
      tx.textContent = fmtDate(points[i].date);
      svg.append(tx);
    }
  }
  if (n > 1) {
    const d = points.map((p, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)} ${y(p.value).toFixed(1)}`).join(' ');
    svg.append(el('path', { d, class: 'rc-chart-line' }));
  }
  const tip = document.createElement('div');
  tip.className = 'rc-chart-tip';
  tip.hidden = true;
  points.forEach((p, i) => {
    const g = el('g', { class: 'rc-chart-pt', tabindex: '0', role: 'img', 'aria-label': `${fmtDate(p.date)}: ${fmtValue(p.value)}` });
    g.append(el('circle', { cx: x(i), cy: y(p.value), r: 14, class: 'rc-chart-hit' }));
    g.append(el('circle', { cx: x(i), cy: y(p.value), r: i === n - 1 ? 6 : 4.5, class: 'rc-chart-dot' }));
    const show = () => {
      tip.hidden = false;
      tip.textContent = `${fmtDate(p.date)}: ${fmtValue(p.value)}`;
      tip.style.left = `${(x(i) / W) * 100}%`;
      tip.style.top = `${(y(p.value) / H) * 100}%`;
    };
    g.addEventListener('pointerenter', show);
    g.addEventListener('focus', show);
    g.addEventListener('pointerleave', () => { tip.hidden = true; });
    g.addEventListener('blur', () => { tip.hidden = true; });
    svg.append(g);
  });
  if (n) {
    const last = points[n - 1];
    const tx = el('text', { x: x(n - 1) - 10, y: y(last.value) - 12, class: 'rc-chart-label', 'text-anchor': 'end' });
    tx.textContent = fmtValue(last.value);
    svg.append(tx);
  }
  const plot = document.createElement('div');
  plot.className = 'rc-chart-plot';
  plot.append(svg, tip);
  const table = document.createElement('table');
  table.className = 'k-visually-hidden';
  table.innerHTML = `<caption></caption><tbody></tbody>`;
  table.querySelector('caption').textContent = tableCaption;
  for (const p of points) {
    const tr = document.createElement('tr');
    const a = document.createElement('th'), b = document.createElement('td');
    a.textContent = fmtDate(p.date);
    b.textContent = fmtValue(p.value);
    tr.append(a, b);
    table.tBodies[0].append(tr);
  }
  wrap.append(plot, table);
  return wrap;
}
