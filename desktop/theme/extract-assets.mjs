// Pulls the identity's drawn assets out of its mockup script, so the real desktop uses exactly the designers'
// artwork: the wallpaper (light and dark), the app tiles, the UI icons and the launcher needle.
// Run in CI only (desktop/ci-prebuild.sh):  node desktop/theme/extract-assets.mjs <design dir> <out dir>
// The mockup script is evaluated with a stub document; only its drawing functions are used.
import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';

const [designDir, outDir] = process.argv.slice(2);
const srcPath = path.join(designDir, 'os.js');
let src = fs.readFileSync(srcPath, 'utf8');
const cut = src.indexOf('// ---------- compose ----------');
if (cut < 0) throw new Error(`${srcPath}: no "compose" section`);
src = src.slice(0, cut) + 'globalThis.__assets = { wallpaper, I, sprite, needle };\n})();\n';
const ctx = {
  document: { documentElement: { dataset: {}, lang: 'en', classList: { add() {} } }, body: {} },
  innerWidth: 1366,
};
vm.createContext(ctx);
vm.runInContext(src, ctx);
const { wallpaper, I, sprite, needle } = ctx.__assets;

const icons = path.join(outDir, 'icons');
fs.mkdirSync(icons, { recursive: true });
const xmlns = 'xmlns="http://www.w3.org/2000/svg"';

// UI icons: 24 grid, 1.6 px strokes in currentColor (the shell draws them in the widget's colour).
for (const [name, body] of Object.entries(I)) {
  const b = body.replaceAll('class="fill"', 'fill="currentColor" stroke="none"');
  fs.writeFileSync(path.join(icons, `${name}.svg`),
    `<svg ${xmlns} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">${b}</svg>\n`);
}

// Icons the mockups have no use for but the shell does, drawn on the same grid and stroke.
const extra = {
  bluetooth: '<path d="M7 7.6l9.6 8.6L12 20.4V3.6l4.6 4.2L7 16.4"/>',
};
for (const [name, b] of Object.entries(extra)) {
  if (I[name]) continue;
  fs.writeFileSync(path.join(icons, `${name}.svg`),
    `<svg ${xmlns} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">${b}</svg>\n`);
}

// Chevrons up and down (the calendar), turned from "right" so they match it exactly.
for (const [name, deg] of [['up', -90], ['down', 90]]) {
  if (I[name] || !I.right) continue;
  fs.writeFileSync(path.join(icons, `${name}.svg`),
    `<svg ${xmlns} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><g transform="rotate(${deg} 12 12)">${I.right}</g></svg>\n`);
}

// App tiles: each <symbol id="t-NAME"> with the gradients it uses, as its own file.
const defs = sprite.match(/<defs>[\s\S]*?<\/defs>/)[0];
for (const m of sprite.matchAll(/<symbol id="t-([a-z]+)" viewBox="0 0 48 48">([\s\S]*?)<\/symbol>/g)) {
  fs.writeFileSync(path.join(icons, `tile-${m[1]}.svg`), `<svg ${xmlns} viewBox="0 0 48 48">${defs}${m[2]}</svg>\n`);
}

// The browser's tile is the Khoj browser's own logo (the brand file, never a redrawing of it).
const brand = path.join(path.dirname(new URL(import.meta.url).pathname), 'brand', 'khoj-logo.svg');
fs.copyFileSync(brand, path.join(icons, 'tile-browser.svg'));

// The launcher needle, light and dark (it uses --accent and --surface).
const tokens = JSON.parse(fs.readFileSync(path.join(outDir, 'tokens.json'), 'utf8'));
for (const theme of ['light', 'dark']) {
  const t = tokens[theme];
  const n = needle.replace('<svg ', `<svg ${xmlns} `)
    .replace('style="fill:var(--accent)"', `fill="${t.accent}"`)
    .replace('style="fill:var(--surface)"', `fill="${t.surface}"`)
    .replace('</svg>', '').replace(/<svg[^>]*>/, (s) => `${s}${defs}`) + '</svg>\n';
  fs.writeFileSync(path.join(icons, `needle-${theme}.svg`), n);
}

// Wallpaper: one file per theme (the mockup draws both scenes and hides one with CSS).
const wp = wallpaper().replace('<svg ', `<svg ${xmlns} `).replace(/ class="wallpaper"/, '');
for (const theme of ['light', 'dark']) {
  const other = theme === 'light' ? 'dark' : 'light';
  const svg = wp.replace(new RegExp(`<g class="wp-${other}">[\\s\\S]*?</g>(?=<g class="wp-|</svg>)`), '');
  // The compass rings and ticks around the sun or moon: none on the desktop (they read as stray marks behind
  // windows), faint on the lock screen, where the clock sits above them.
  const ring = /<circle cx="[\d.]+" cy="[\d.]+" r="[\d.]+" fill="none" stroke="[^"]+" stroke-opacity="([\d.]+)" stroke-width="1.2"\/>/g;
  const tick = /<rect x="[\d.]+" y="[\d.]+" width="3.2" height="16" rx="1.6" fill="[^"]+" fill-opacity="([\d.]+)" transform="rotate\([^)]*\)"\/>/g;
  const rings = (svg.match(ring) || []).length, ticks = (svg.match(tick) || []).length;
  if (rings !== 4 || ticks !== 4) throw new Error(`wallpaper ${theme}: expected 4 rings and 4 ticks, found ${rings} and ${ticks}`);
  fs.writeFileSync(path.join(outDir, `wallpaper-${theme}.svg`), svg.replace(ring, '').replace(tick, '') + '\n');
  const lock = svg
    .replace(ring, (m, o) => m.replace(`stroke-opacity="${o}"`, `stroke-opacity="${(Math.min(0.25, o * 0.65)).toFixed(3)}"`))
    .replace(tick, (m, o) => m.replace(`fill-opacity="${o}"`, 'fill-opacity="0.22"'));
  fs.writeFileSync(path.join(outDir, `lock-${theme}.svg`), lock + '\n');
}
console.log(`assets: ${Object.keys(I).length} icons, ${fs.readdirSync(icons).filter((f) => f.startsWith('tile-')).length} tiles, 2 wallpapers and 2 lock screens`);
