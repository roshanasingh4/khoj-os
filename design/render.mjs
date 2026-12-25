// Renders every mockup in design/desktop/<n>-<name>/ and design/dashboard/<L>-<name>/ to PNG with Playwright Chromium.
// Desktop: every .html renders at 1366x768; files starting with "desktop" also render at 1024x600.
// Dashboard (phone first): every .html renders at 360x800 and 390x844 (2x, like a 720p phone); files starting with "wide" render at 1366x768 instead.
// Run in CI only: node design/render.mjs <out-dir>
import { chromium } from 'playwright';
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';

const root = path.resolve('design');
const out = path.resolve(process.argv[2] || 'design-shots');
const types = { '.html': 'text/html', '.css': 'text/css', '.js': 'text/javascript', '.ttf': 'font/ttf', '.svg': 'image/svg+xml', '.png': 'image/png' };

const server = http.createServer((req, res) => {
  const p = path.join(root, decodeURIComponent(new URL(req.url, 'http://x').pathname));
  if (!p.startsWith(root) || !fs.existsSync(p) || fs.statSync(p).isDirectory()) { res.writeHead(404); return res.end(); }
  res.writeHead(200, { 'content-type': types[path.extname(p)] || 'application/octet-stream' });
  fs.createReadStream(p).pipe(res);
});
await new Promise((r) => server.listen(8765, r));

const browser = await chromium.launch();
const sizes = [[1366, 768]];
let failures = 0;
const opts = [
  ...fs.readdirSync(path.join(root, 'desktop')).filter((d) => /^\d-/.test(d)).sort().map((d) => ['desktop', d]),
  ...(fs.existsSync(path.join(root, 'dashboard')) ? fs.readdirSync(path.join(root, 'dashboard')) : [])
    .filter((d) => /^[A-Z]-/.test(d) && fs.statSync(path.join(root, 'dashboard', d)).isDirectory()).sort().map((d) => ['dashboard', d]),
];
for (const [area, dir] of opts) {
  const opt = area === 'desktop' ? dir : `dashboard/${dir}`;
  fs.mkdirSync(path.join(out, opt), { recursive: true });
  for (const file of fs.readdirSync(path.join(root, area, dir)).filter((f) => f.endsWith('.html')).sort()) {
    const name = file.replace(/\.html$/, '');
    const list = area === 'dashboard'
      ? (name.startsWith('wide') ? [[1366, 768]] : [[360, 800], [390, 844]])
      : (name.startsWith('desktop') ? [...sizes, [1024, 600]] : sizes);
    for (const [w, h] of list) {
      const page = await browser.newPage({ viewport: { width: w, height: h }, deviceScaleFactor: area === 'dashboard' && w < 600 ? 2 : 1 });
      page.on('pageerror', (e) => { failures++; console.error(`${opt}/${file}: ${e.message}`); });
      page.on('requestfailed', (r) => { failures++; console.error(`${opt}/${file}: failed ${r.url()}`); });
      await page.goto(`http://127.0.0.1:8765/${area}/${dir}/${file}`, { waitUntil: 'networkidle' });
      await page.evaluate(() => document.fonts.ready);
      await page.waitForTimeout(150);
      const full = name.startsWith('components') || name.startsWith('sheet');
      await page.screenshot({ path: path.join(out, opt, `${name}-${w}x${h}.png`), fullPage: full });
      await page.close();
      console.log(`${opt}/${name}-${w}x${h}.png`);
    }
  }
}
await browser.close();
server.close();
if (failures) { console.error(`${failures} page errors`); process.exit(1); }
