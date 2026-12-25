// Render key screens in each language and flag text that is clipped, cut by an ellipsis, hidden by a parent's
// overflow, or pushed off the screen. Screenshots go to out/<locale>/<screen>-<viewport>.png.
//
// Every language goes through the real runtime, as on the device: policyd's state carries the language and
// localStorage['khoj.lang'] holds it (web/www/shared/khoj-os.js), and each screen loads its own catalog through the
// shared loader (/shared/i18n/i18n.js). Nothing is swapped in by the test. A screen in a language other than English
// must show text in that language's script, or it fails (it would be English with a different file name).
const { test, expect } = require("@playwright/test");
const fs = require("fs");
const path = require("path");

const ALL = ["en", "hi", "mr", "bn", "ta", "te", "gu", "kn"];
const LOCALES = process.env.KHOJ_LOCALE ? [process.env.KHOJ_LOCALE] : ALL;
const PIN = "4826";
const WEB = "http://127.0.0.1:8750";
const soon = s => new Date(Date.now() + s * 1000).toISOString();

const SCREENS = [
  { name: "setup-language", path: "/setup/", state: { onboarded: false } },
  { name: "guardian-pin", path: "/guardian/", state: { onboarded: true, pin: PIN } },
  { name: "time-over", path: "/blocked/", state: { onboarded: true, pin: PIN, now_allowed: false, shutdown_at: soon(272), next_change: soon(20 * 3600) } },
  // The real khoj-web (khoj-web.sh), not the mock server's static files: the mock has no home page and no Books data.
  { name: "home", path: "/", base: WEB, ready: ".k-bar", state: { onboarded: true, pin: PIN } },
  // The shelf with the demo book (web/ci-prebuild.sh, KHOJ_BOOKS_DEMO=1), not the "get books" screen.
  { name: "books", path: "/books/", base: WEB, ready: ".bk-spine", state: { onboarded: true, pin: PIN } },
];

// Letters of each language's script, to tell a translated screen from an English one.
const SCRIPT = {
  hi: /[\u0900-\u097F]/, mr: /[\u0900-\u097F]/, bn: /[\u0980-\u09FF]/, ta: /[\u0B80-\u0BFF]/,
  te: /[\u0C00-\u0C7F]/, gu: /[\u0A80-\u0AFF]/, kn: /[\u0C80-\u0CFF]/,
};

function findOverflow(page) {
  return page.evaluate(() => {
    const out = [];
    const W = innerWidth;
    const describe = el => {
      const id = el.id ? `#${el.id}` : "";
      const cls = typeof el.className === "string" && el.className ? "." + el.className.trim().split(/\s+/).slice(0, 2).join(".") : "";
      const tid = el.dataset?.testid ? `[data-testid=${el.dataset.testid}]` : "";
      return `${el.tagName.toLowerCase()}${id}${tid}${cls}`;
    };
    const visible = el => {
      for (let e = el; e && e !== document.body; e = e.parentElement) {
        const cs = getComputedStyle(e);
        if (cs.display === "none" || cs.visibility === "hidden" || e.hidden || +cs.opacity === 0) return false;
      }
      const r = el.getBoundingClientRect();
      return r.width > 2 && r.height > 2; // 1 px visually-hidden text is not shown
    };
    if (document.documentElement.scrollWidth > W + 1) out.push({ el: "html", why: `page is ${document.documentElement.scrollWidth}px wide on a ${W}px screen (scrolls sideways)` });
    for (const el of document.querySelectorAll("body *")) {
      if (["SCRIPT", "STYLE", "SVG", "svg", "USE", "TEMPLATE", "TEXTAREA", "INPUT", "SELECT", "OPTION"].includes(el.tagName)) continue;
      const own = [...el.childNodes].filter(n => n.nodeType === 3 && n.textContent.trim());
      if (!own.length || !visible(el)) continue;
      const cs = getComputedStyle(el);
      const text = own.map(n => n.textContent.trim()).join(" ").slice(0, 80);
      const scrolls = v => v === "auto" || v === "scroll";
      // 1. The element clips its own text (overflow hidden/clip, an ellipsis, or a line clamp).
      if (!scrolls(cs.overflowX) && (cs.overflowX !== "visible" || cs.textOverflow === "ellipsis") && el.scrollWidth > el.clientWidth + 1)
        out.push({ el: describe(el), text, why: `text is ${el.scrollWidth}px wide in a ${el.clientWidth}px box` });
      else if (!scrolls(cs.overflowY) && (cs.overflowY !== "visible" || cs.webkitLineClamp !== "none") && el.scrollHeight > el.clientHeight + 1)
        out.push({ el: describe(el), text, why: `text is ${el.scrollHeight}px tall in a ${el.clientHeight}px box` });
      else {
        // 2. The text spills out of a clipping ancestor, or off the screen.
        const range = document.createRange();
        range.selectNodeContents(el);
        const tr = range.getBoundingClientRect();
        if (tr.right > W + 1 || tr.left < -1) { out.push({ el: describe(el), text, why: `text runs off the screen (${Math.round(tr.left)} to ${Math.round(tr.right)} of ${W}px)` }); continue; }
        for (let a = el.parentElement; a && a !== document.body; a = a.parentElement) {
          const acs = getComputedStyle(a);
          if (acs.overflowX === "visible" && acs.overflowY === "visible") continue;
          if (scrolls(acs.overflowX) || scrolls(acs.overflowY)) break;
          const ar = a.getBoundingClientRect();
          if (tr.right > ar.right + 1 || tr.left < ar.left - 1 || tr.bottom > ar.bottom + 1 || tr.top < ar.top - 1)
            out.push({ el: describe(el), text, why: `text is cut by ${describe(a)}` });
          break;
        }
      }
    }
    return out;
  });
}

for (const loc of LOCALES) {
  test.describe(`${loc}`, () => {
    for (const s of SCREENS) {
      test(`${s.name}`, async ({ page, request }, info) => {
        await request.post("/__mock/reset", { data: { ...s.state, language: loc } });
        await page.addInitScript(l => {
          try { localStorage.setItem("khoj.lang", l); localStorage.setItem("khoj.effects", "solid"); } catch { /* */ }
        }, loc);
        const res = await page.goto(s.base ? new URL(s.path, s.base).href : s.path);
        expect(res?.status(), `${s.name} answered`).toBeLessThan(400);
        await page.waitForLoadState("networkidle").catch(() => {});
        await page.evaluate(() => document.fonts.ready);
        await page.evaluate(() => document.fonts.ready);
        const dir = path.join(__dirname, "out", loc);
        fs.mkdirSync(dir, { recursive: true });
        await page.screenshot({ path: path.join(dir, `${s.name}-${info.project.name}.png`), fullPage: true });
        if (s.ready) await expect(page.locator(s.ready).first(), `${s.name} in ${loc} did not render ${s.ready}`).toBeVisible({ timeout: 20000 });
        // Real content: not a stub, not an error page, and some text on the screen.
        const body = (await page.locator("body").innerText()).trim();
        expect(body, `${s.name} in ${loc} is a stub or an error page`).not.toMatch(/test stub|^not found$|^404/i);
        expect(body.length, `${s.name} in ${loc} shows almost no text`).toBeGreaterThan(20);
        expect(await page.evaluate(() => document.documentElement.lang), `${s.name}: <html lang>`).toBe(loc);
        if (SCRIPT[loc]) expect(SCRIPT[loc].test(body), `${s.name} in ${loc} shows no ${loc} text (still English?)`).toBe(true);
        const found = await findOverflow(page);
        for (const f of found) console.log(`::warning title=Overflow ${loc} ${s.name} ${info.project.name}::${f.el}: ${f.why}${f.text ? ` ("${f.text}")` : ""}`);
        fs.appendFileSync(path.join(__dirname, "out", `overflow-${loc}.tsv`), found.map(f => [loc, s.name, info.project.name, f.el, f.why, f.text || ""].join("\t") + "\n").join(""));
        expect(found, `clipped text on ${s.name} in ${loc} at ${info.project.name}`).toEqual([]);
      });
    }
  });
}
