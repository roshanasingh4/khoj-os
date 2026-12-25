// The welcome tour, end to end: every stop with real mouse and keyboard events (no element.click() shortcuts),
// keyboard-only and screen-reader checks, axe, narration and its silent fallback, and screenshots of every step.
const { test, expect } = require("@playwright/test");
const AxeBuilder = require("@axe-core/playwright").default;
const fs = require("fs");
const path = require("path");

const SHOTS = path.join(__dirname, "..", "screenshots");

function shooter(page, info) {
  const dir = path.join(SHOTS, info.project.name);
  fs.mkdirSync(dir, { recursive: true });
  let n = 0;
  return async (name) => {
    n++;
    await page.waitForTimeout(350); // let view transitions and pops settle
    await page.screenshot({ path: path.join(dir, `${String(n).padStart(2, "0")}-${name}.png`) });
  };
}

// Console errors and CSP violations fail the test. khoj-tts's own address is refused by the CSP when the proxy is
// down; that is the expected silent fallback, so it is allowed.
function watchConsole(page) {
  const errors = [];
  page.on("console", (m) => {
    if (m.type() !== "error") return;
    const s = m.text();
    if (/127\.0\.0\.1:8738|api\/tts|404 \(Not Found\)/.test(s)) return;
    errors.push(s);
  });
  page.on("pageerror", (e) => errors.push(String(e)));
  return errors;
}

const step = (page) => page.locator("#play");
async function expectStep(page, id) {
  await expect(step(page)).toHaveAttribute("data-step", id, { timeout: 15_000 });
  await expect(page.locator("#play")).toBeVisible();
}
async function center(loc) {
  const b = await loc.boundingBox();
  if (!b) throw new Error("no box");
  return { x: b.x + b.width / 2, y: b.y + b.height / 2 };
}

async function pointerModule(page, mod, shot) {
  await expectStep(page, `${mod}.move`);
  await shot(`${mod}-1-move`);
  for (let i = 0; i < 5; i++) {
    const c = await center(page.locator(".star").nth(i));
    await page.mouse.move(c.x, c.y, { steps: 12 });
  }
  await expect(page.locator(".cheer")).toHaveClass(/is-on/);
  await shot(`${mod}-1-move-done`);

  await expectStep(page, `${mod}.click`);
  await shot(`${mod}-2-click`);
  for (let i = 0; i < 3; i++) {
    await page.waitForTimeout(300);
    const c = await center(page.locator(".target"));
    await page.mouse.click(c.x, c.y);
  }

  await expectStep(page, `${mod}.double`);
  const folder = page.locator(".folder");
  // One click is not enough: the folder wiggles and "two times" shows.
  await folder.click();
  await expect(page.locator(".ex-tag")).toHaveClass(/is-on/);
  await shot(`${mod}-3-double-hint`);
  await folder.dblclick();
  await expect(folder).toHaveAttribute("aria-expanded", "true");
  await shot(`${mod}-3-double-open`);

  await expectStep(page, `${mod}.right`);
  await page.locator(".flower").click({ button: "right" });
  await expect(page.locator(".ctx-menu")).toBeVisible();
  await shot(`${mod}-4-right-menu`);
  await page.locator(".ctx-item").nth(1).click();

  await expectStep(page, `${mod}.drag`);
  await shot(`${mod}-5-drag`);
  for (const k of ["circle", "triangle", "square"]) {
    const from = await center(page.locator(`.shape--${k}`));
    const to = await center(page.locator(`.slot--${k}`));
    await page.mouse.move(from.x, from.y, { steps: 4 });
    await page.mouse.down();
    await page.mouse.move((from.x + to.x) / 2, from.y - 20, { steps: 8 });
    await page.mouse.move(to.x, to.y, { steps: 8 });
    if (k === "triangle") await shot(`${mod}-5-drag-moving`);
    await page.mouse.up();
    await expect(page.locator(`.slot--${k}`)).toHaveClass(/is-filled/);
  }

  await expectStep(page, `${mod}.scroll`);
  await shot(`${mod}-6-scroll`);
  const sc = await center(page.locator(".scroller"));
  await page.mouse.move(sc.x, sc.y);
  for (let i = 0; i < 30; i++) {
    await page.mouse.wheel(0, 260);
    await page.waitForTimeout(80);
    if (await page.locator(".ex-scroll.is-found").count()) break;
  }
  await expect(page.locator(".ex-scroll")).toHaveClass(/is-found/);
  await shot(`${mod}-6-scroll-found`);
  // The stop is done: back on the trail with a check.
  await expect(page.locator("#map")).toBeVisible({ timeout: 15_000 });
  await expect(page.locator(`.stop[data-stop="${mod}"]`)).toHaveClass(/is-done/);
}

async function keyboardModule(page, shot) {
  await expectStep(page, "keyboard.letters");
  await shot("keyboard-1-letters");
  await page.keyboard.press("x"); // wrong key: nothing breaks
  for (const k of ["k", "h", "o", "j"]) { await page.keyboard.press(k); await page.waitForTimeout(120); }
  await expectStep(page, "keyboard.space");
  await shot("keyboard-2-space");
  await page.keyboard.press("Space");
  await expectStep(page, "keyboard.enter");
  await shot("keyboard-3-enter");
  await page.keyboard.press("Enter");
  await expectStep(page, "keyboard.backspace");
  await shot("keyboard-4-backspace");
  await page.keyboard.press("Backspace");
  await expectStep(page, "keyboard.shift");
  await page.keyboard.down("Shift");
  await shot("keyboard-5-shift-held");
  await page.keyboard.press("KeyA");
  await page.keyboard.up("Shift");
  await expectStep(page, "keyboard.name");
  await expect(page.locator("#name-en")).toBeFocused();
  await page.keyboard.type("Meera", { delay: 40 });
  await shot("keyboard-6-name");
  await page.keyboard.press("Enter");
  await expectStep(page, "keyboard.hindi");
  await expect(page.locator("#name-hi")).toBeFocused();
  await page.keyboard.press("Control+Space");
  await page.keyboard.type("meera", { delay: 40 });
  await shot("keyboard-7-hindi-typing");
  await page.keyboard.press("Space");
  await expect(page.locator("#name-hi")).toHaveValue("मीरा ");
  await shot("keyboard-7-hindi-done");
  await page.keyboard.press("Enter");
  await expectStep(page, "keyboard.trainer");
  await expect(page.locator("#trainer-open")).toHaveAttribute("href", /^http:\/\/127\.0\.0\.1:\d+\//);
  await shot("keyboard-8-trainer");
  await page.locator("#trainer-later").click();
  await expect(page.locator("#map")).toBeVisible({ timeout: 15_000 });
}

async function osModule(page, shot) {
  await expectStep(page, "os.start");
  await shot("os-1-start");
  await page.locator(".db-launch").click();
  await expect(page.locator(".desk-start")).toBeVisible();
  await shot("os-1-start-open");
  await expectStep(page, "os.open");
  await page.locator('.ds-app[data-app="notes"]').click();
  await expect(page.locator(".win--notes")).toBeVisible();
  await expectStep(page, "os.close");
  await shot("os-3-close");
  await page.locator(".win--notes .win-close").click();
  await expectStep(page, "os.switch");
  await shot("os-4-switch");
  await page.locator('.db-app[data-app="books"]').click();
  await expect(page.locator(".win--books")).toHaveClass(/is-front/);
  await expectStep(page, "os.quick");
  await page.locator(".db-tray").click();
  await expect(page.locator(".desk-quick")).toBeVisible();
  await shot("os-5-quick");
  const r = await page.locator(".dq-range").boundingBox();
  await page.mouse.click(r.x + r.width * 0.8, r.y + r.height / 2);
  await page.locator('.dq-tile[data-q="wifi"]').click();
  await page.locator('.dq-tile[data-q="lang"]').click();
  await expect(page.locator(".db-lang")).toHaveText("हि");
  await expectStep(page, "os.books");
  await page.locator(".db-launch").click();
  await page.locator('.ds-app[data-app="books"]').click();
  await expect(page.locator(".win--books")).toBeVisible();
  await shot("os-6-books");
  await expectStep(page, "os.ask");
  await page.locator('.db-app[data-app="ask"]').click();
  await page.locator(".w-chip").first().click();
  await expect(page.locator(".cite")).toBeVisible();
  await shot("os-7-ask-answer");
  await expectStep(page, "os.time");
  await page.locator(".db-ring").click();
  await page.waitForTimeout(2600);
  await shot("os-8-time-left");
  await expect(page.locator("#map")).toBeVisible({ timeout: 15_000 });
}

async function safetyModule(page, shot) {
  await expectStep(page, "safety.otp");
  await shot("safety-1-otp");
  await page.locator(".choice--no").click(); // the wrong answer explains and lets you try again
  await expect(page.locator(".safe-note")).toHaveClass(/is-bad/);
  await shot("safety-1-otp-wrong");
  await page.locator(".choice--yes").click();
  await expect(page.locator(".safe-note")).toHaveClass(/is-ok/);
  await shot("safety-1-otp-right");
  await expectStep(page, "safety.pin");
  await page.locator(".choice--yes").click();
  await expectStep(page, "safety.tell");
  await shot("safety-3-tell");
  await page.locator(".choice--yes").click();
  await expectStep(page, "safety.help");
  for (const n of ["1098", "112", "1930", "14416"]) await page.locator(`.line[data-n="${n}"]`).click();
  await shot("safety-4-helplines");
}

test("every stop, with real mouse and keyboard events, ends with the badge", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info);
  await page.request.get("/__mock/tts?mode=on");
  await page.goto("/tour/?from=setup");
  await expect(page.locator("#map")).toBeVisible();
  await expect(page.locator("#map-leave")).toContainText("Skip for now");
  await shot("map-start");

  await page.locator("#map-go").click();
  await pointerModule(page, "mouse", shot);
  await shot("map-after-mouse");
  await page.locator("#map-go").click();
  await pointerModule(page, "touchpad", shot);
  await page.locator("#map-go").click();
  await keyboardModule(page, shot);
  await page.locator("#map-go").click();
  await osModule(page, shot);
  await shot("map-before-safety");
  await page.locator("#map-go").click();
  await safetyModule(page, shot);

  await expect(page.locator("#finish")).toBeVisible({ timeout: 15_000 });
  await expect(page.locator("#finish-title")).toContainText("मीरा");
  await page.waitForTimeout(1600);
  await shot("finish-badge");
  const progress = await page.evaluate(() => JSON.parse(localStorage.getItem("khoj.tour")));
  expect(progress.finished).toBe(true);
  expect(progress.done).toEqual(["mouse", "touchpad", "keyboard", "os", "safety"]);
  // Names stay out of localStorage (shared lab computers).
  expect(JSON.stringify(progress)).not.toContain("Meera");

  // Narration went through the read-aloud API.
  const tts = await (await page.request.get("/__mock/tts")).json();
  expect(tts.count).toBeGreaterThan(10);

  await page.locator("#finish-home").click();
  await expect(page.locator('[data-testid="home"]')).toBeVisible();
  expect(errors).toEqual([]);
});

test("keyboard only: the mouse stop with Tab, Enter, Space and arrow keys", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info);
  await page.goto("/tour/?module=mouse");
  await expectStep(page, "mouse.move");
  const tabTo = async (sel, max = 25) => {
    for (let i = 0; i < max; i++) {
      if (await page.evaluate((s) => document.activeElement?.matches(s), sel)) return;
      await page.keyboard.press("Tab");
    }
    throw new Error(`could not Tab to ${sel}`);
  };
  await tabTo(".star");
  for (let i = 0; i < 4; i++) await page.keyboard.press("Tab");
  await shot("kbonly-stars");
  await expectStep(page, "mouse.click");
  await tabTo(".target");
  await shot("kbonly-focus-ring");
  for (let i = 0; i < 3; i++) { await page.keyboard.press("Enter"); await page.waitForTimeout(250); }
  await expectStep(page, "mouse.double");
  await tabTo(".folder");
  await page.keyboard.press("Enter");
  await expectStep(page, "mouse.right");
  await tabTo(".flower");
  await page.keyboard.press("Enter");
  await expect(page.locator(".ctx-item").first()).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await shot("kbonly-menu");
  await page.keyboard.press("Enter");
  await expectStep(page, "mouse.drag");
  for (const k of ["circle", "triangle", "square"]) {
    await tabTo(`.shape--${k}`);
    await page.keyboard.press("Space");
    await expect(page.locator(`.shape--${k}`)).toHaveAttribute("aria-pressed", "true");
    await tabTo(`.slot--${k}`);
    await page.keyboard.press("Enter");
    await expect(page.locator(`.slot--${k}`)).toHaveClass(/is-filled/);
  }
  await expectStep(page, "mouse.scroll");
  await tabTo(".scroller");
  for (let i = 0; i < 6; i++) await page.keyboard.press("PageDown");
  await page.keyboard.press("End");
  await expect(page.locator(".ex-scroll")).toHaveClass(/is-found/);
  await expect(page.locator("#map")).toBeVisible({ timeout: 15_000 });
  await expect(page.locator('.stop[data-stop="mouse"]')).toHaveClass(/is-done/);
  // Skip moves on without doing the step, so nobody gets stuck.
  await page.goto("/tour/?module=safety");
  await expectStep(page, "safety.otp");
  await tabTo("#play-skip");
  await page.keyboard.press("Enter");
  await expectStep(page, "safety.pin");
  expect(errors).toEqual([]);
});

test("Hindi: every stop reads and speaks in Hindi", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info);
  const spoken = [];
  page.on("request", (r) => { if (r.url().includes("/api/tts/v1/speak")) spoken.push(r.postDataJSON()); });
  await page.request.get("/__mock/tts?mode=on");
  await page.goto("/tour/");
  await page.locator('[data-tool="lang"]').first().click();
  await expect(page.locator("html")).toHaveAttribute("lang", "hi");
  await expect(page.locator("#map-title")).toHaveText("आओ, अपना कंप्यूटर सीखें");
  spoken.length = 0; // only what is said after the switch
  await shot("hi-map");
  for (const [mod, first] of [["mouse", "move"], ["touchpad", "move"], ["keyboard", "letters"], ["os", "start"], ["safety", "otp"]]) {
    await page.goto(`/tour/?module=${mod}`);
    await expectStep(page, `${mod}.${first}`);
    await expect(page.locator("#step-title")).toHaveText(/[\u0900-\u097F]/);
    await shot(`hi-${mod}`);
  }
  await page.goto("/tour/?module=keyboard");
  await expectStep(page, "keyboard.letters");
  for (let i = 0; i < 5; i++) await page.locator("#play-skip").click();
  await expectStep(page, "keyboard.hindi");
  await shot("hi-keyboard-hindi-name");
  await page.goto("/tour/?module=os");
  await expectStep(page, "os.start");
  for (let i = 0; i < 6; i++) await page.locator("#play-skip").click();
  await expectStep(page, "os.ask");
  await page.locator('.db-app[data-app="ask"]').click();
  await page.locator(".w-chip").first().click();
  await expect(page.locator(".cite")).toBeVisible();
  await shot("hi-os-ask");
  await page.goto("/tour/?module=safety");
  await expectStep(page, "safety.otp");
  for (let i = 0; i < 3; i++) await page.locator("#play-skip").click();
  await expectStep(page, "safety.help");
  await shot("hi-safety-help");
  await page.goto("/tour/?module=finish");
  await expect(page.locator("#finish")).toBeVisible();
  await shot("hi-finish");
  expect(spoken.length).toBeGreaterThan(3);
  expect(spoken.every((s) => s.lang === "hi")).toBe(true);
  expect(spoken.some((s) => /[\u0900-\u097F]/.test(s.text))).toBe(true);
  expect(errors).toEqual([]);
});

test("no read-aloud service: the tour stays silent and still works", async ({ page }, info) => {
  const shot = shooter(page, info);
  await page.request.get("/__mock/tts?mode=off");
  await page.goto("/tour/?module=mouse");
  await expectStep(page, "mouse.move");
  await expect(page.locator("html")).toHaveAttribute("data-voice", "silent", { timeout: 20_000 });
  for (let i = 0; i < 5; i++) {
    const c = await center(page.locator(".star").nth(i));
    await page.mouse.move(c.x, c.y, { steps: 10 });
  }
  await expectStep(page, "mouse.click");
  await shot("silent-click");
  await page.request.get("/__mock/tts?mode=on");
});

test("axe: no accessibility violations on any screen, in English and Hindi", async ({ page }) => {
  test.skip(test.info().project.name !== "desktop-1366x768", "axe runs once");
  const screens = [
    ["/tour/", null],
    ["/tour/?module=mouse", "mouse.move"],
    ["/tour/?module=touchpad", "touchpad.move"],
    ["/tour/?module=keyboard", "keyboard.letters"],
    ["/tour/?module=os", "os.start"],
    ["/tour/?module=safety", "safety.otp"],
    ["/tour/?module=finish", null],
  ];
  const failures = [];
  for (const lang of ["en", "hi"]) {
    await page.goto("/tour/");
    await page.evaluate((l) => localStorage.setItem("khoj.lang", l), lang);
    for (const [url, id] of screens) {
      await page.goto(url);
      if (id) await expectStep(page, id);
      await page.waitForTimeout(500);
      const r = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze();
      for (const v of r.violations) failures.push(`${lang} ${url}: ${v.id} (${v.impact}) ${v.nodes.slice(0, 3).map((n) => n.target.join(" ")).join(" | ")}`);
    }
    // Every step of the desk and keyboard stops.
    for (const mod of ["os", "keyboard", "mouse", "safety"]) {
      await page.goto(`/tour/?module=${mod}`);
      for (let i = 0; i < 8; i++) {
        await page.waitForTimeout(400);
        const r = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze();
        const sid = await step(page).getAttribute("data-step");
        for (const v of r.violations) failures.push(`${lang} ${sid}: ${v.id} (${v.impact}) ${v.nodes.slice(0, 3).map((n) => n.target.join(" ")).join(" | ")}`);
        if (!(await page.locator("#play").isVisible())) break;
        await page.locator("#play-skip").click();
        if (!(await page.locator("#play").isVisible())) break;
      }
    }
  }
  console.log(failures.join("\n"));
  expect(failures).toEqual([]);
});

test("setup hook: after setup at home the tour opens; in school mode, or once finished, home", async ({ page }) => {
  await page.goto("/tour/");
  const r = await page.evaluate(async () => {
    const m = await import("/tour/hook.js");
    const a = m.afterSetupURL({ mode: "home" });
    const b = m.afterSetupURL({ mode: "school" });
    localStorage.setItem("khoj.tour", JSON.stringify({ finished: true, done: [] }));
    const c = m.afterSetupURL({ mode: "home" });
    localStorage.removeItem("khoj.tour");
    return [a, b, c];
  });
  expect(r).toEqual(["/tour/?from=setup", "/", "/"]);
});
