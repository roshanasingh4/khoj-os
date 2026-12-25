// OS-wide high contrast and large text on Khoj's own pages: quick settings tiles, tokens, persistence.
import { test, expect } from '@playwright/test';

async function openQs(page, lang = 'en') {
  await page.goto(`/test/qs.html?lang=${lang}`);
  await page.waitForSelector('html[data-ready="1"]');
}
const token = (page, name) => page.evaluate(n => getComputedStyle(document.documentElement).getPropertyValue(n).trim(), name);

test('high contrast tile switches the design tokens and is remembered', async ({ page }) => {
  await openQs(page);
  const tile = page.getByRole('button', { name: /High contrast/ });
  await expect(tile).toHaveAttribute('aria-pressed', 'false');
  await tile.click();
  await expect(tile).toHaveAttribute('aria-pressed', 'true');
  await expect(page.locator('.rm-tile-live')).toHaveText('High contrast on');
  expect(await page.evaluate(() => document.documentElement.hasAttribute('data-k-contrast'))).toBe(true);
  expect((await token(page, '--k-bg')).toUpperCase()).toBe('#000000');
  expect(await page.evaluate(() => getComputedStyle(document.body).backgroundColor)).toBe('rgb(0, 0, 0)');
  await page.reload();
  await page.waitForSelector('html[data-ready="1"]');
  expect(await page.evaluate(() => document.documentElement.hasAttribute('data-k-contrast'))).toBe(true);
  await page.getByRole('button', { name: /High contrast/ }).click();
  expect(await page.evaluate(() => document.documentElement.hasAttribute('data-k-contrast'))).toBe(false);
});

test('large text tile scales text tokens only', async ({ page }) => {
  await openQs(page, 'hi');
  const before = await page.evaluate(() => parseFloat(getComputedStyle(document.querySelector('.k-lede')).fontSize));
  await page.getByRole('button', { name: /बड़े अक्षर/ }).click();
  await expect(page.locator('.rm-tile-live')).toHaveText('बड़े अक्षर चालू');
  const size = () => page.evaluate(() => parseFloat(getComputedStyle(document.querySelector('.k-lede')).fontSize));
  await expect.poll(async () => (await size()) / before, { timeout: 5000 }).toBeCloseTo(1.25, 1);
  // The token itself, as a check that only text tokens moved.
  const tok = await page.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--k-s4').trim());
  expect(tok).toBe('1rem');
});

test('a second page follows a change made on another page', async ({ page, context }) => {
  await openQs(page);
  const other = await context.newPage();
  await other.goto('/test/story.html');
  await other.waitForSelector('html[data-ready="1"]');
  await page.getByRole('button', { name: /High contrast/ }).click();
  await expect.poll(() => other.evaluate(() => document.documentElement.hasAttribute('data-k-contrast'))).toBe(true);
});
