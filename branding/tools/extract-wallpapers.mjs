// Copies the "Sahyadri" wallpapers out of the Abhrak identity, so the OS ships exactly the designers' artwork
// instead of a redrawing. Run in CI only (branding/tools/build-all.sh):
//   node branding/tools/extract-wallpapers.mjs design/desktop/2-abhrak branding/wallpapers
// The files are the designers' export, <design dir>/shared/wallpapers/sahyadri-{light,dark}.svg (the same files as
// web/www/shared/wallpapers/); they are read as text, never by running the mockup script.
import fs from 'node:fs';
import path from 'node:path';

const [designDir, outDir] = process.argv.slice(2);
fs.mkdirSync(outDir, { recursive: true });
for (const theme of ['light', 'dark']) {
  const p = path.join(designDir, 'shared', 'wallpapers', `sahyadri-${theme}.svg`);
  if (!fs.existsSync(p)) throw new Error(`${p}: missing (the designers' export, see docs/contracts.md)`);
  const svg = fs.readFileSync(p, 'utf8').replace(/<svg (?![^>]*\swidth=)/, '<svg width="1366" height="768" ');
  fs.writeFileSync(path.join(outDir, `sahyadri-${theme}.svg`), svg);
}
console.log('wallpapers: sahyadri-light.svg, sahyadri-dark.svg');
