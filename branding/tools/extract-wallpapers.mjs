// Takes the "Sahyadri" wallpapers out of the Abhrak identity's mockup script, so the OS ships exactly the designers'
// artwork instead of a redrawing. Run in CI only (branding/tools/build-all.sh):
//   node branding/tools/extract-wallpapers.mjs design/desktop/2-abhrak branding/wallpapers
// The mockup script is evaluated with a stub document and only its wallpaper() function is used.
import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';

const [designDir, outDir] = process.argv.slice(2);
const srcPath = path.join(designDir, 'os.js');
let src = fs.readFileSync(srcPath, 'utf8');
const cut = src.indexOf('// ---------- compose ----------');
if (cut < 0) throw new Error(`${srcPath}: no "compose" section`);
src = src.slice(0, cut) + 'globalThis.__wallpaper = wallpaper;\n})();\n';
const ctx = { document: { documentElement: { dataset: {}, lang: 'en', classList: { add() {} } }, body: {} }, innerWidth: 1366 };
vm.createContext(ctx);
vm.runInContext(src, ctx);

// The mockup draws both scenes in one <svg> and hides one with CSS: split them into one file per theme.
const wp = ctx.__wallpaper().replace('<svg ', '<svg xmlns="http://www.w3.org/2000/svg" width="1366" height="768" ')
  .replace(/ class="wallpaper"/, '').replace(/ aria-hidden="true"/, '');
fs.mkdirSync(outDir, { recursive: true });
for (const theme of ['light', 'dark']) {
  const other = theme === 'light' ? 'dark' : 'light';
  const svg = wp.replace(new RegExp(`<g class="wp-${other}">[\\s\\S]*?</g>(?=<g class="wp-|</svg>)`), '');
  if (svg === wp) throw new Error(`could not split the ${theme} scene`);
  fs.writeFileSync(path.join(outDir, `sahyadri-${theme}.svg`), svg + '\n');
}
console.log('wallpapers: sahyadri-light.svg, sahyadri-dark.svg');
