// Prints the story to PDF in English and Hindi (tests/.work/story-*.pdf), so the reader view can be tested on a
// real pdf.js text layer without keeping any PDF in the repo.
import { chromium } from '@playwright/test';
import fs from 'node:fs';

export default async function () {
  fs.mkdirSync(new URL('./.work/', import.meta.url), { recursive: true });
  const browser = await chromium.launch();
  const page = await browser.newPage();
  for (const lang of ['en', 'hi']) {
    await page.goto(`http://127.0.0.1:8730/test/print.html?lang=${lang}`);
    await page.waitForSelector('html[data-ready="1"]');
    await page.pdf({ path: new URL(`./.work/story-${lang}.pdf`, import.meta.url).pathname, format: 'A4',
      margin: { top: '20mm', bottom: '20mm', left: '22mm', right: '22mm' } });
  }
  await browser.close();
}
