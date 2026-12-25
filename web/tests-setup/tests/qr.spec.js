const { test, expect } = require("@playwright/test");
const jsQR = require("jsqr");

test("QR encoder output decodes for many payload sizes", async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== "desktop-1366x768", "pure encoder test, one viewport is enough");
  await page.goto("/setup/");
  const lengths = [1, 7, 14, 20, 26, 42, 62, 84, 106, 122, 154, 180, 213, 251, 287, 331, 450, 600, 900, 1200];
  const base = "https://dashboard.example.in/link?c=";
  for (const n of lengths) {
    let text = base;
    while (text.length < n) text += "abcdefghijklmnopqrstuvwxyz0123456789-_"[text.length % 38];
    text = text.slice(0, Math.max(n, 1));
    if (n === 20) text = "खोज Khoj ओएस 2026"; // UTF-8 bytes
    const { px, data } = await page.evaluate(async (text) => {
      const { encodeQR } = await import("/setup/common/qr.js");
      const { size, modules } = encodeQR(text, "M");
      const scale = 4, q = 4, px = (size + q * 2) * scale;
      const c = document.createElement("canvas");
      c.width = c.height = px;
      const ctx = c.getContext("2d");
      ctx.fillStyle = "#fff"; ctx.fillRect(0, 0, px, px);
      ctx.fillStyle = "#000";
      for (let y = 0; y < size; y++) for (let x = 0; x < size; x++) if (modules[y][x]) ctx.fillRect((x + q) * scale, (y + q) * scale, scale, scale);
      return { px, data: Array.from(ctx.getImageData(0, 0, px, px).data) };
    }, text);
    const code = jsQR(Uint8ClampedArray.from(data), px, px);
    expect(code, `decode length ${text.length}`).not.toBeNull();
    expect(code.data).toBe(text);
  }
});

test("English and Hindi have the same strings", async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== "desktop-1366x768", "one viewport is enough");
  await page.goto("/setup/");
  const diff = await page.evaluate(async () => {
    const { STRINGS } = await import("/setup/common/i18n.js");
    const en = Object.keys(STRINGS.en), hi = Object.keys(STRINGS.hi);
    const empty = [...en.filter((k) => !STRINGS.en[k]), ...hi.filter((k) => !STRINGS.hi[k])];
    return { missingHi: en.filter((k) => !hi.includes(k)), missingEn: hi.filter((k) => !en.includes(k)), empty };
  });
  expect(diff).toEqual({ missingHi: [], missingEn: [], empty: [] });
});

test("OS shell blocks browser tells", async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== "desktop-1366x768", "one viewport is enough");
  await page.goto("/setup/");
  const r = await page.evaluate(() => {
    const fire = (ev) => { document.body.dispatchEvent(ev); return ev.defaultPrevented; };
    const key = (k, o = {}) => fire(new KeyboardEvent("keydown", { key: k, bubbles: true, cancelable: true, ...o }));
    return {
      contextmenu: fire(new MouseEvent("contextmenu", { bubbles: true, cancelable: true })),
      ctrlP: key("p", { ctrlKey: true }), ctrlS: key("s", { ctrlKey: true }), ctrlU: key("u", { ctrlKey: true }),
      ctrlL: key("l", { ctrlKey: true }), f12: key("F12"),
      zoom: fire(new WheelEvent("wheel", { ctrlKey: true, deltaY: -10, bubbles: true, cancelable: true })),
      plainKey: key("a"),
      selectNone: getComputedStyle(document.body).userSelect,
    };
  });
  expect(r).toEqual({ contextmenu: true, ctrlP: true, ctrlS: true, ctrlU: true, ctrlL: true, f12: true, zoom: true, plainKey: false, selectNone: "none" });
  const text = await page.locator("body").innerText();
  expect(text).not.toMatch(/localhost|127\.0\.0\.1|https?:\/\/(?!dashboard)/);
});
