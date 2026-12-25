// Force-install by Chromium policy, as on the device: the workflow puts the CRX and its update file where the image
// does and writes an ExtensionSettings policy with the built entry; Chromium installs it from those local files.
import { test, expect, chromium } from '@playwright/test';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const ID = new URL('../../www/ext/id.json', import.meta.url).pathname;

test('Chromium installs the contrast extension from policy', async () => {
  test.skip(!process.env.KHOJ_POLICY_TEST || !fs.existsSync(ID), 'policy test not set up');
  const { id } = JSON.parse(fs.readFileSync(ID, 'utf8'));
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rm-pol-'));
  const ctx = await chromium.launchPersistentContext(dir, {
    headless: false,
    ignoreDefaultArgs: ['--disable-extensions', '--disable-background-networking', '--disable-component-extensions-with-background-pages'],
  });
  try {
    const page = await ctx.newPage();
    await page.goto('chrome://policy');
    await page.waitForTimeout(1500);
    console.log((await page.locator('body').innerText()).slice(0, 1500));
    const sw = ctx.serviceWorkers().find(w => w.url().includes(id)) ||
      await ctx.waitForEvent('serviceworker', { predicate: w => w.url().includes(id), timeout: 90_000 });
    expect(sw.url()).toContain(id);
  } finally { await ctx.close(); }
});
