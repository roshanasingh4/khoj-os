// Takes the identity's drawn assets from the files the designers export, so the real desktop uses exactly their
// artwork (docs/contracts.md, "Desktop session"): design/desktop/2-abhrak/shared/
//   icons.svg               UI icons, <symbol id="NAME" viewBox="0 0 24 24"> in currentColor
//   apps.svg                app tiles, <symbol id="app-NAME" viewBox="0 0 48 48">, gradients and shapes in <defs>
//   khoj-logo.svg           the Khoj logo (the browser's tile)
//   wallpapers/sahyadri-{light,dark}.svg   the desktop wallpaper
//   wallpapers/lock-rings.svg (optional)   the lock screen's compass rings, drawn over the wallpaper
// Run in CI only (desktop/ci-prebuild.sh):  node desktop/theme/extract-assets.mjs <design dir> <out dir>
// Nothing is evaluated: the files are read as text, so a change to the mockup script cannot break the build.
import fs from 'node:fs';
import path from 'node:path';

const [designDir, outDir] = process.argv.slice(2);
const shared = path.join(designDir, 'shared');
const read = (f) => {
  const p = path.join(shared, f);
  if (!fs.existsSync(p)) throw new Error(`${p}: missing (the designers' export, see docs/contracts.md)`);
  return fs.readFileSync(p, 'utf8');
};
const icons = path.join(outDir, 'icons');
fs.mkdirSync(icons, { recursive: true });
const xmlns = 'xmlns="http://www.w3.org/2000/svg"';

/** Every <symbol id="..." attrs>body</symbol> of a sprite file. */
function symbols(src) {
  const out = new Map();
  for (const m of src.matchAll(/<symbol\s+id="([^"]+)"([^>]*)>([\s\S]*?)<\/symbol>/g)) out.set(m[1], { attrs: m[2], body: m[3] });
  return out;
}

// UI icons: one file each, the symbol's own attributes (viewBox, stroke, fill) on the root.
const iconSyms = symbols(read('icons.svg'));
for (const [name, s] of iconSyms) {
  fs.writeFileSync(path.join(icons, `${name}.svg`), `<svg ${xmlns}${s.attrs}>${s.body}</svg>\n`);
}
// The shell's older names for some of them.
const alias = { right: 'chevron-right', left: 'chevron-left', up: 'chevron-up', down: 'chevron-down', x: 'close' };
for (const [old, now] of Object.entries(alias)) {
  if (iconSyms.has(now) && !iconSyms.has(old)) fs.copyFileSync(path.join(icons, `${now}.svg`), path.join(icons, `${old}.svg`));
}

// App tiles: tile-NAME.svg = the sprite's <defs> plus that one symbol, used at full size (48 grid).
const appsSrc = read('apps.svg');
const defs = (appsSrc.match(/<defs>[\s\S]*?<\/defs>/) || [''])[0];
const appSyms = symbols(appsSrc);
let tiles = 0;
for (const [id, s] of appSyms) {
  const m = id.match(/^app-([a-z0-9]+(?:-s)?)$/);   /* app-books-s: the drawing for 16 to 24 px (title bars) */
  if (!m) continue;
  fs.writeFileSync(path.join(icons, `tile-${m[1]}.svg`),
    `<svg ${xmlns} viewBox="0 0 48 48">${defs}<symbol id="${id}"${s.attrs}>${s.body}</symbol><use href="#${id}" width="48" height="48"/></svg>\n`);
  tiles++;
}
// The browser's tile is the Khoj logo itself, never a redrawing of it.
fs.writeFileSync(path.join(icons, 'tile-browser.svg'), read('khoj-logo.svg'));

// The shell needs these; a renamed or removed symbol fails the build here, not on a student's screen.
const need = ['wifi', 'volume', 'battery', 'battery-70', 'bell', 'search', 'power', 'gear', 'sun', 'moon', 'night', 'lock', 'unlock', 'user',
  'send', 'globe', 'access', 'textsize', 'palette', 'bluetooth', 'monitor', 'clock', 'alert', 'right', 'left', 'up',
  'down', 'tile-khoj', 'tile-books', 'tile-ask', 'tile-wiki', 'tile-python', 'tile-blocks', 'tile-files',
  'tile-settings', 'tile-notes', 'tile-typing', 'tile-guard', 'tile-browser', 'tile-store'];
const missing = need.filter((n) => !fs.existsSync(path.join(icons, `${n}.svg`)));
if (missing.length) throw new Error(`the design export has no ${missing.join(', ')}`);

// Wallpapers: the desktop's as drawn; the lock screen's with the compass rings over it, faint (as the mockup's
// .lock-rings, 25 % white).
let ringsSvg;
try {
  ringsSvg = read('wallpapers/lock-rings.svg').replace(/^[\s\S]*?<svg[^>]*>/, '').replace(/<\/svg>\s*$/, '');
} catch {
  ringsSvg = `<g opacity=".25">${[96, 146, 206, 282].map((r) => `<circle cx="1012" cy="300" r="${r}" fill="none" stroke="#fff" stroke-width="1.2"/>`).join('')}</g>`;
}
for (const theme of ['light', 'dark']) {
  const wp = read(`wallpapers/sahyadri-${theme}.svg`);
  fs.writeFileSync(path.join(outDir, `wallpaper-${theme}.svg`), wp);
  fs.writeFileSync(path.join(outDir, `lock-${theme}.svg`), wp.replace(/<\/svg>\s*$/, `${ringsSvg}</svg>\n`));
}
console.log(`assets: ${iconSyms.size} icons, ${tiles} tiles, 2 wallpapers and 2 lock screens`);
