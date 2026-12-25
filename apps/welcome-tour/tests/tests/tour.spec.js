// The welcome tour, end to end, with real mouse and keyboard events (no element.click() shortcuts): the day-1 trail
// in English, Hindi and the other six languages, the real Books app docked, "Show me", keyboard only, every later
// lesson, the help hub, lab mode, tips, empty states, the daily card, axe, narration and its silent fallback, the
// setup hook, and screenshots of every screen.
const { test, expect } = require("@playwright/test");
const AxeBuilder = require("@axe-core/playwright").default;
const fs = require("fs");
const path = require("path");

const SHOTS = path.join(__dirname, "..", "screenshots");

function shooter(page, info, prefix = "") {
  const dir = path.join(SHOTS, info.project.name);
  fs.mkdirSync(dir, { recursive: true });
  let n = 0;
  return async (name, p = page) => {
    n++;
    await p.waitForTimeout(400); // let view transitions and pops settle
    await p.screenshot({ path: path.join(dir, `${prefix}${String(n).padStart(2, "0")}-${name}.png`) });
  };
}

// Console errors and CSP violations fail the test. khoj-tts's own address is refused by the CSP when the proxy is
// down, and speech-to-text is absent; those are expected fallbacks.
function watchConsole(page) {
  const errors = [];
  page.on("console", (m) => {
    if (m.type() !== "error") return;
    const s = m.text();
    if (/127\.0\.0\.1:8738|api\/tts|api\/stt|404 \(Not Found\)/.test(s)) return;
    errors.push(s);
  });
  page.on("pageerror", (e) => errors.push(String(e)));
  return errors;
}

const play = (page) => page.locator("#play");
async function expectStep(page, id) {
  await expect(play(page)).toHaveAttribute("data-step", id, { timeout: 15_000 });
  await expect(play(page)).toBeVisible();
}
async function center(loc) {
  const b = await loc.boundingBox();
  if (!b) throw new Error("no box");
  return { x: b.x + b.width / 2, y: b.y + b.height / 2 };
}
async function hover(page, loc, steps = 10) { const c = await center(loc); await page.mouse.move(c.x, c.y, { steps }); }
async function wheelUntil(page, loc, done, dy = 240) {
  await hover(page, loc, 4);
  for (let i = 0; i < 40; i++) {
    if (await done()) return;
    await page.mouse.wheel(0, dy);
    await page.waitForTimeout(90);
  }
  if (!(await done())) throw new Error("scrolled but nothing happened");
}
const toMap = async (page) => expect(page.locator("#map")).toBeVisible({ timeout: 15_000 });
const toHub = async (page) => expect(page.locator("#hub")).toBeVisible({ timeout: 20_000 });
async function fresh(page, lang = "en") {
  await page.goto("/tour/?view=map");
  await page.evaluate((l) => { localStorage.clear(); sessionStorage.clear(); localStorage.setItem("khoj.lang", l); }, lang);
}

/* ---------- Day 1, stop by stop ---------- */
async function hello(page, shot) {
  await expectStep(page, "hello.wake");
  await shot("hello-asleep");
  const s = await page.locator("#stage").boundingBox();
  for (let i = 0; i < 6; i++) {
    await page.mouse.move(s.x + s.width * 0.2, s.y + s.height * (0.3 + i * 0.08), { steps: 8 });
    await page.mouse.move(s.x + s.width * 0.8, s.y + s.height * (0.35 + i * 0.08), { steps: 8 });
    if (await page.locator(".ex-wake.is-awake").count()) break;
  }
  await expect(page.locator(".ex-wake")).toHaveClass(/is-awake/);
  await shot("hello-awake");
}
async function pointStop(page, shot) {
  await expectStep(page, "point.point");
  await shot("point-1");
  for (let i = 0; i < 3; i++) await hover(page, page.locator(".dot").nth(i), 12);
  await expectStep(page, "point.click");
  await shot("point-2-click");
  for (let i = 0; i < 3; i++) {
    await page.waitForTimeout(450);
    const c = await center(page.locator(".dot--target"));
    await page.mouse.click(c.x, c.y);
  }
  await expect(page.locator(".pips li.is-on")).toHaveCount(3);
}
async function scrollStop(page, shot) {
  await expectStep(page, "scroll.story");
  await shot("scroll-top");
  await wheelUntil(page, page.locator(".story"), async () => (await page.locator(".ex-story.is-found").count()) > 0);
  await shot("scroll-peacock");
  const c = await center(page.locator(".peacock"));
  await page.mouse.click(c.x, c.y);
}
async function typeStop(page, shot, { name = "Meera", expectValue = "Meera" } = {}) {
  await expectStep(page, "type.name");
  await expect(page.locator("#name-in")).toBeFocused();
  await page.keyboard.type(name, { delay: 50 });
  if (expectValue !== name) await page.keyboard.press("Space");
  await shot("type-name");
  await expect(page.locator("#name-in")).toHaveValue(new RegExp(`^${expectValue}\\s?$`));
  await page.keyboard.press("Enter");
  await expectStep(page, "type.oops");
  await expect(page.locator("#name-oops")).toBeFocused();
  await shot("type-oops");
  await page.keyboard.press("Backspace");
  await page.keyboard.press("Enter");
}
async function chapterSandbox(page, shot, id = "chapter") {
  await expectStep(page, `${id}.open`);
  await shot("chapter-home");
  await page.locator('.home-tile[data-job="chapter"]').click();
  await expectStep(page, `${id}.book`);
  await shot("chapter-shelf");
  await page.locator('.home [data-book="science"]').click();
  await expectStep(page, `${id}.chapter`);
  await page.locator('.home [data-ch="1"]').click();
  await expectStep(page, `${id}.read`);
  await shot("chapter-page");
  await wheelUntil(page, page.locator(".home .w-reader"), async () => (await play(page).getAttribute("data-step")) !== `${id}.read`);
  await expectStep(page, `${id}.close`);
  await page.locator(".home .ha-close").click();
}
async function askStop(page, shot) {
  await expectStep(page, "ask.open");
  await page.locator('.home-tile[data-job="ask"]').click();
  await expectStep(page, "ask.pick");
  await shot("ask-chips");
  await page.locator(".home .w-chip").first().click();
  await expect(page.locator(".home .cite")).toBeVisible();
  await shot("ask-answer");
}
async function helpStop(page, shot) {
  await expectStep(page, "help.find");
  await shot("help-find");
  await page.locator('.home-tile[data-job="help"]').click();
  await expectStep(page, "help.meet");
  const tiles = page.locator(".home-tile:not(.home-tile--help)");
  const n = await tiles.count();
  for (let i = 0; i < n; i++) { await hover(page, tiles.nth(i), 6); await page.waitForTimeout(150); }
  await shot("help-heard");
}

test("day 1 in English: language, the whole trail with real mouse and keys, and the Now I can card", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info, "a-");
  await page.request.get("/__mock/books?have=0");
  await page.goto("/tour/?view=map");
  await page.evaluate(() => { localStorage.clear(); sessionStorage.clear(); });
  await page.goto("/tour/?from=setup");
  await expect(page.locator("#lang")).toBeVisible();
  await expect(page.locator("#lang-grid .lang-opt")).toHaveCount(8);
  await shot("language-first");
  await page.locator('#lang-grid .lang-opt[data-code="en"]').click();
  await toMap(page);
  await shot("trail-start");
  const go = async () => { await toMap(page); await page.locator("#map-go").click(); };
  await go(); await hello(page, shot);
  await go(); await pointStop(page, shot);
  await toMap(page); await shot("trail-two-done");
  await page.locator("#map-go").click(); await scrollStop(page, shot);
  await go(); await typeStop(page, shot);
  await go(); await chapterSandbox(page, shot);
  await go(); await askStop(page, shot);
  await go(); await helpStop(page, shot);
  await expect(page.locator("#cando")).toBeVisible({ timeout: 20_000 });
  await expect(page.locator("#cando-title")).toContainText("Meera");
  await expect(page.locator("#cando-list li.is-done")).toHaveCount(6);
  await expect(page.locator(".cando-try")).toHaveCount(0);
  await expect(page.locator("#cando-home")).toBeInViewport();
  await shot("now-i-can");
  // Whole-number counters only, and the child's name is never stored.
  const store = await page.evaluate(() => ({ ...localStorage }));
  const counts = JSON.parse(store["khoj.tour.count"]);
  expect(Object.values(counts).every((v) => Number.isInteger(v))).toBe(true);
  expect(counts["tour.done"]).toBe(1);
  expect(JSON.stringify(store)).not.toContain("Meera");
  expect(JSON.parse(store["khoj.tour"]).day1).toBe(true);
  expect(errors).toEqual([]);
});

test("the language chip opens all eight languages, each in its own script, with the current one marked", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info, "b-");
  await fresh(page, "ta");
  await page.goto("/tour/?view=map");
  await expect(page.locator("html")).toHaveAttribute("lang", "ta-IN");
  await expect(page.locator('#map-tools [data-tool="lang"] span')).toHaveText("தமிழ்");
  await page.locator('#map-tools [data-tool="lang"]').click();
  const d = page.locator("#lang-dialog");
  await expect(d).toBeVisible();
  await expect(d.locator(".lang-opt")).toHaveCount(8);
  await expect(d.locator('.lang-opt[aria-checked="true"]')).toHaveAttribute("data-code", "ta");
  for (const name of ["English", "हिन्दी", "मराठी", "বাংলা", "தமிழ்", "తెలుగు", "ગુજરાતી", "ಕನ್ನಡ"]) await expect(d.locator(".lang-name", { hasText: name })).toHaveCount(1);
  await shot("picker-tamil");
  // Arrow keys move through the list; Enter picks.
  await expect(d.locator('.lang-opt[data-code="ta"]')).toBeFocused();
  await page.keyboard.press("ArrowLeft");
  await expect(d.locator('.lang-opt[data-code="bn"]')).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("Enter");
  await expect(page.locator("html")).toHaveAttribute("lang", "te-IN");
  await expect(d).toBeHidden();
  await page.locator('#map-tools [data-tool="lang"]').click();
  await d.locator('.lang-opt[data-code="mr"]').click();
  await expect(page.locator("html")).toHaveAttribute("lang", "mr-IN");
  await expect(page.locator('#map-tools [data-tool="lang"] span')).toHaveText("मराठी");
  // From Marathi the chip still opens the picker; it never jumps to a fixed language.
  await page.locator('#map-tools [data-tool="lang"]').click();
  await expect(d).toBeVisible();
  await expect(d.locator('.lang-opt[aria-checked="true"]')).toHaveAttribute("data-code", "mr");
  await shot("picker-marathi");
  await page.keyboard.press("Escape");
  await expect(d).toBeHidden();
  await expect(page.locator("html")).toHaveAttribute("lang", "mr-IN");
  expect(errors).toEqual([]);
});

test("Hindi: captions and voice in Hindi, and the name typed in English letters comes out in Devanagari", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info, "c-");
  const spoken = [];
  page.on("request", (r) => { if (r.url().includes("/api/tts/v1/speak")) spoken.push(r.postDataJSON()); });
  await page.request.get("/__mock/tts?mode=on");
  await fresh(page, "en");
  await page.goto("/tour/");
  await page.locator('#lang-grid .lang-opt[data-code="hi"]').click();
  await toMap(page);
  await expect(page.locator("#map-title")).toHaveText(/[\u0900-\u097F]/);
  spoken.length = 0;
  await shot("hi-trail");
  await page.locator("#map-go").click();
  await hello(page, shot);
  await page.goto("/tour/?lesson=type");
  await typeStop(page, shot, { name: "meera", expectValue: "मीरा" });
  await toMap(page);
  for (const id of ["point", "scroll", "chapter", "ask", "help"]) {
    await page.goto(`/tour/?lesson=${id}`);
    await expect(page.locator("#step-title")).toHaveText(/[\u0900-\u097F]/);
    await shot(`hi-${id}`);
  }
  await page.goto("/tour/?view=cando");
  await shot("hi-cando");
  expect(spoken.length).toBeGreaterThan(3);
  expect(spoken.every((s) => s.lang === "hi")).toBe(true);
  expect(errors).toEqual([]);
});

test("Marathi, Bengali, Tamil, Telugu, Gujarati, Kannada: day-1 words in the language, voice from the nearest voice", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info, "d-");
  const spoken = [];
  page.on("request", (r) => { if (r.url().includes("/api/tts/v1/speak")) spoken.push(r.postDataJSON()); });
  // Devanagari is read by the Hindi voice and Gujarati falls back to Hindi; the others use the English voice until
  // khoj-tts has theirs. The captions stay in the child's language.
  const LANGS = { mr: [/[\u0900-\u097F]/, "hi"], bn: [/[\u0980-\u09FF]/, "en"], ta: [/[\u0B80-\u0BFF]/, "en"], te: [/[\u0C00-\u0C7F]/, "en"], gu: [/[\u0A80-\u0AFF]/, "hi"], kn: [/[\u0C80-\u0CFF]/, "en"] };
  for (const [l, [re, voice]] of Object.entries(LANGS)) {
    await fresh(page, l);
    await page.goto("/tour/?view=map");
    await expect(page.locator("#map-title")).toHaveText(re);
    spoken.length = 0;
    await page.goto("/tour/?lesson=point");
    await expect(page.locator("#step-title")).toHaveText(re);
    await expect(page.locator("#step-line")).toHaveText(re);
    await page.waitForTimeout(700);
    await shot(`${l}-point`);
    expect(spoken.length).toBeGreaterThan(0);
    expect(spoken.every((s) => s.lang === voice)).toBe(true);
    await page.goto("/tour/?view=cando");
    await expect(page.locator("#cando-title")).toHaveText(re);
    await expect(page.locator("#cando-home")).toBeInViewport();          // the buttons never fall off the screen
    await expect(page.locator(".cando-try").first()).toBeVisible();      // what wasn't done is a "Try it", not praise
    if (l === "ta" || l === "bn") await shot(`${l}-cando`);
  }
  expect(errors).toEqual([]);
});

test("the real Books app, docked: open the book, a chapter, scroll and close, all inside the real page", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info, "e-");
  await page.request.get("/__mock/books?have=1");
  await fresh(page, "en");
  await page.goto("/tour/?lesson=chapter");
  await expectStep(page, "chapter.real");
  const f = page.frameLocator(".dock-frame");
  await expect(f.locator('a[href="/books/"]')).toBeVisible();
  await shot("dock-home");
  await f.locator('a[href="/books/"]').click();
  await expect(page.locator('.dock-goals li[data-goal="chapter"]')).toHaveClass(/is-now/);
  await shot("dock-books");
  await f.locator(".bk-chapter").first().click();
  await expect(page.locator('.dock-goals li[data-goal="read"]')).toHaveClass(/is-now/);
  await shot("dock-reader");
  await hover(page, page.locator(".dock-frame"), 4);
  for (let i = 0; i < 8; i++) { await page.mouse.wheel(0, 200); await page.waitForTimeout(120); }
  await expect(page.locator('.dock-goals li[data-goal="close"]')).toHaveClass(/is-now/);
  await f.locator("#rd-back").click();
  await expect(page.locator(".dock-goals li.is-done")).toHaveCount(4);
  await shot("dock-done");
  await toMap(page);
  await expect(page.locator('.stop[data-stop="chapter"]')).toHaveClass(/is-done/);
  await page.request.get("/__mock/books?have=0");
  expect(errors).toEqual([]);
});

test("Show me: after three misses the tour offers to show the move, a pointer does it once, then it's your turn", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info, "f-");
  await fresh(page, "en");
  await page.goto("/tour/?lesson=point&step=1");
  await expectStep(page, "point.click");
  await page.waitForTimeout(800);                  // the step's view transition takes the clicks while it runs
  const s = await page.locator("#stage").boundingBox();
  for (let i = 0; i < 3; i++) await page.mouse.click(s.x + 30, s.y + s.height - 30);
  await expect(page.locator("#play-show")).toHaveClass(/is-offer/);
  await shot("offer");
  await page.locator("#play-show").click();
  await expect(page.locator("#ghost")).toHaveClass(/is-on/);
  await page.waitForTimeout(700);
  await shot("ghost-moving");
  await expect(page.locator("#ghost")).not.toHaveClass(/is-on/, { timeout: 5000 });
  await expect(page.locator("#guide")).toHaveClass(/is-on/);
  // Touchpad words and pictures.
  await page.locator('.dev-opt[data-dev="pad"]').click();
  await expect(page.locator('.dev-opt[data-dev="pad"]')).toHaveAttribute("aria-pressed", "true");
  await expect(page.locator("#play-pic .pic-pad")).toHaveCount(1);
  await shot("touchpad-words");
  expect(errors).toEqual([]);
});

test("keyboard only: day-1 stops with Tab, Enter, End", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info, "g-");
  await fresh(page, "en");
  const tabTo = async (sel, max = 30) => {
    for (let i = 0; i < max; i++) {
      if (await page.evaluate((q) => document.activeElement?.matches(q), sel)) return;
      await page.keyboard.press("Tab");
    }
    throw new Error(`could not Tab to ${sel}`);
  };
  await page.goto("/tour/?lesson=hello");
  await expectStep(page, "hello.wake");
  await tabTo(".buddy");
  await page.keyboard.press("Enter");
  await toMap(page);
  await page.goto("/tour/?lesson=point");
  await expectStep(page, "point.point");
  await tabTo(".dot");
  await page.keyboard.press("Tab"); await page.keyboard.press("Tab");
  await expectStep(page, "point.click");
  await tabTo(".dot--target");
  await shot("kb-focus-ring");
  for (let i = 0; i < 3; i++) { await page.keyboard.press("Enter"); await page.waitForTimeout(350); }
  await toMap(page);
  await page.goto("/tour/?lesson=scroll");
  await expectStep(page, "scroll.story");
  await tabTo(".story");
  await page.keyboard.press("End");
  await expect(page.locator(".ex-story")).toHaveClass(/is-found/);
  await tabTo(".peacock");
  await page.keyboard.press("Enter");
  await toMap(page);
  await page.goto("/tour/?lesson=help");
  await expectStep(page, "help.find");
  await tabTo('.home-tile[data-job="help"]');
  await page.keyboard.press("Enter");
  await expectStep(page, "help.meet");
  await page.waitForTimeout(600);
  await tabTo(".home-tile");
  for (let i = 0; i < 8; i++) { await page.keyboard.press("Tab"); await page.waitForTimeout(200); }
  await expect(page.locator(".home-tile.is-heard")).toHaveCount(8);
  await expect(page.locator("#cando:visible, #map:visible").first()).toBeVisible({ timeout: 15_000 });
  // "Skip this stop" leaves the stop without doing it, so nobody gets stuck, and says it can be done later.
  await page.goto("/tour/?lesson=d3");
  await expectStep(page, "d3.otp");
  await expect(page.locator("#play-skip")).toHaveText("Skip this stop");
  await tabTo("#play-skip");
  await page.keyboard.press("Enter");
  await expect(page.locator("#hub")).toBeVisible();
  await expect(page.locator("#toast")).toHaveText("You can come back to it on the trail.");
  expect(JSON.parse(await page.evaluate(() => localStorage.getItem("khoj.tour"))).done).not.toContain("d3");
  expect(errors).toEqual([]);
});

/* ---------- Days 2 to 9 and the skills for later ---------- */
test("days 2 to 5: check, practise, safety, look up, save and find in Files", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info, "h-");
  await fresh(page, "en");

  await page.goto("/tour/?lesson=d2");
  await expectStep(page, "d2.check-chapter");
  await expect(page.locator("#guide")).not.toHaveClass(/is-on/);       // no hint: this checks what the child remembers
  await shot("d2-check");
  await page.locator('.home-tile[data-job="chapter"]').click();
  await expectStep(page, "d2.again");
  await page.locator('.home-tile[data-job="chapter"]').click();
  await expectStep(page, "d2.practise");
  await shot("d2-practise");
  for (const right of [0, 1, 1]) { await page.waitForTimeout(900); await page.locator(`.home .w-pr-opt[data-n="${right}"]`).click(); }
  await toHub(page);
  const c = await page.evaluate(() => JSON.parse(localStorage.getItem("khoj.tour.count")));
  expect(c["check.chapter.right"]).toBe(1);

  await page.goto("/tour/?lesson=d3");
  await expectStep(page, "d3.otp");
  await shot("d3-otp");
  await page.locator(".choice--no").click();
  await expect(page.locator(".safe-note")).toHaveClass(/is-bad/);
  await page.locator(".choice--yes").click();
  await expectStep(page, "d3.pin");
  await page.locator(".choice--yes").click();
  await expectStep(page, "d3.tell");
  await page.locator(".choice--yes").click();
  await expectStep(page, "d3.help");
  for (const n of ["1098", "112", "1930", "14416"]) await page.locator(`.line[data-n="${n}"]`).click();
  await shot("d3-helplines");
  await toHub(page);

  await page.goto("/tour/?lesson=d4");
  await expectStep(page, "d4.check-ask");
  await page.locator('.home-tile[data-job="lookup"]').click();       // the wrong one: the tour then shows the right one
  await expect(page.locator("#guide")).toHaveClass(/is-on/);
  await page.locator('.home-tile[data-job="ask"]').click();
  await expectStep(page, "d4.word");
  await shot("d4-word");
  await page.locator(".home .w-word").click();
  await expectStep(page, "d4.read");
  await shot("d4-article");
  await toHub(page);

  await page.goto("/tour/?lesson=d5");
  await expectStep(page, "d5.note");
  await page.keyboard.type("Plants make food", { delay: 20 });
  await page.locator(".home .w-note-save").click();
  await expectStep(page, "d5.files");
  await shot("d5-files");
  await page.locator(".home .w-file").click();
  await toHub(page);
  await shot("hub-after-lessons");
  expect(errors).toEqual([]);
});

test("days 6 to 9: windows, typing, code, life skills", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info, "i-");
  await fresh(page, "en");

  await page.goto("/tour/?lesson=d6");
  await expectStep(page, "d6.min");
  await shot("d6-min");
  await page.locator(".home .ha-min").click();
  await expectStep(page, "d6.back");
  await page.locator(".home .hb-app").click();
  await expectStep(page, "d6.switch");
  await shot("d6-switch");
  await page.locator('.db-app[data-app="books"]').click();
  await toHub(page);

  await page.goto("/tour/?lesson=d7");
  await expectStep(page, "d7.letters");
  for (const k of ["k", "h", "o", "j"]) { await page.keyboard.press(k); await page.waitForTimeout(120); }
  await expectStep(page, "d7.trainer");
  await expect(page.locator("#trainer-open")).toHaveAttribute("href", /^http:\/\/127\.0\.0\.1:8741\//);
  await page.locator("#trainer-later").click();
  await toHub(page);

  await page.goto("/tour/?lesson=d8");
  await expectStep(page, "d8.run");
  await page.locator(".home .w-run").click();
  await expect(page.locator(".home .w-code-out svg")).toBeVisible();
  await shot("d8-star");
  await expectStep(page, "d8.change");
  await page.locator(".home .w-num").click();
  await page.locator(".home .w-run").click();
  await shot("d8-eight");
  await expectStep(page, "d8.open");
  await page.locator("#app-later").click();
  await toHub(page);

  await page.goto("/tour/?lesson=d9");
  await expectStep(page, "d9.trick");
  await shot("d9-trick");
  await page.locator(".choice--yes").click();
  await expectStep(page, "d9.open");
  await page.locator("#app-later").click();
  await toHub(page);
  expect(errors).toEqual([]);
});

test("skills for later: double-click, right-click, drag, two-finger scroll, Shift, quick settings, time left", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info, "j-");
  await fresh(page, "en");

  await page.goto("/tour/?lesson=x.double");
  await expectStep(page, "x.double.double");
  await page.locator(".folder").click();
  await expect(page.locator(".ex-tag")).toHaveClass(/is-on/);
  await page.locator(".folder").dblclick();
  await toHub(page);

  await page.goto("/tour/?lesson=x.right");
  await expectStep(page, "x.right.right");
  await page.locator(".flower").click({ button: "right" });
  await expect(page.locator(".ctx-menu")).toBeVisible();
  await shot("right-menu");
  await page.locator(".ctx-item").nth(1).click();
  await toHub(page);

  await page.goto("/tour/?lesson=x.drag");
  await expectStep(page, "x.drag.drag");
  for (const k of ["circle", "triangle", "square"]) {
    const from = await center(page.locator(`.shape--${k}`));
    const to = await center(page.locator(`.slot--${k}`));
    await page.mouse.move(from.x, from.y, { steps: 4 });
    await page.mouse.down();
    await page.mouse.move((from.x + to.x) / 2, from.y - 20, { steps: 8 });
    await page.mouse.move(to.x, to.y, { steps: 8 });
    await page.mouse.up();
    await expect(page.locator(`.slot--${k}`)).toHaveClass(/is-filled/);
  }
  await toHub(page);

  await page.goto("/tour/?lesson=x.twofinger");
  await expectStep(page, "x.twofinger.scroll");
  await wheelUntil(page, page.locator(".scroller"), async () => (await page.locator(".ex-scroll.is-found").count()) > 0);
  await toHub(page);

  await page.goto("/tour/?lesson=x.shift");
  await expectStep(page, "x.shift.shift");
  await page.keyboard.down("Shift");
  await page.keyboard.press("KeyA");
  await page.keyboard.up("Shift");
  await toHub(page);

  await page.goto("/tour/?lesson=x.quick");
  await expectStep(page, "x.quick.quick");
  await page.locator(".db-tray").click();
  await expect(page.locator(".desk-quick")).toBeVisible();
  await expect(page.locator("#step-line")).toHaveText("Now change the sound.");   // one thing at a time
  const r = await page.locator(".dq-range").boundingBox();
  await page.mouse.click(r.x + r.width * 0.8, r.y + r.height / 2);
  await page.locator('.dq-tile[data-q="wifi"]').click();
  await page.locator('.dq-tile[data-q="lang"]').click();
  await shot("quick");
  await toHub(page);

  await page.goto("/tour/?lesson=x.time");
  await expectStep(page, "x.time.time");
  await page.locator(".db-ring").click();
  await page.waitForTimeout(2000);
  await shot("time-left");
  await toHub(page);
  expect(errors).toEqual([]);
});

/* ---------- Explore Khoj, the daily card, tips, empty states ---------- */
test("Explore Khoj: every app by its job, what's new, today's lesson, optional apps, all lessons", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info, "k-");
  await fresh(page, "en");
  const yesterday = new Date(Date.now() - 86_400_000).toLocaleDateString("en-CA");
  await page.evaluate((y) => localStorage.setItem("khoj.tour", JSON.stringify({ v: 2, done: ["hello", "point", "scroll", "type", "chapter", "ask", "help"], day1: true, day1At: y, days: 1, lastDay: y })), yesterday);
  await page.goto("/tour/?view=hub");
  await toHub(page);
  await expect(page.locator(".hub-app")).toHaveCount(8);
  await expect(page.locator(".hub-app.is-missing")).toHaveCount(2);         // life skills and the store aren't in /api/apps here
  await expect(page.locator(".hub-today h2")).toHaveText("Find a chapter again, and practise");
  await expect(page.locator(".hub-news")).toBeVisible();
  await expect(page.locator(".hub-store li").first()).toBeVisible();
  await expect(page.locator(".hub-store a").first()).toHaveAttribute("href", /^http:\/\/127\.0\.0\.1:8747\/app\//);
  await expect(page.locator("#hub-title")).toHaveText("Explore Khoj OS");
  await expect(page.locator(".hub-store")).toContainText("KBruch");            // display names, not raw ids
  await expect(page.locator(".hub-store")).not.toContainText("kbruch");
  await shot("hub");
  await page.locator(".hub-lessons").first().scrollIntoViewIfNeeded();
  await shot("hub-lessons");
  await page.locator("#hub-news-ok").click();
  await expect(page.locator(".hub-news")).toHaveCount(0);
  await page.goto("/tour/?view=hub");
  await toHub(page);
  await expect(page.locator(".hub-news")).toHaveCount(0);                   // seen stays seen
  await page.locator(".hub-today [data-lesson]").click();
  await expectStep(page, "d2.check-chapter");
  expect(errors).toEqual([]);
});

test("tips: once each, one a session, none right after the tour; empty states and the daily card for other apps", async ({ browser }, info) => {
  const ctx = await browser.newContext({ viewport: info.project.use.viewport, locale: "en-IN", baseURL: "http://127.0.0.1:8730" });
  const page = await ctx.newPage();
  const errors = watchConsole(page);
  const shot = shooter(page, info, "l-");
  await page.goto("/");
  // The session right after the tour is quiet.
  await page.evaluate(() => { localStorage.clear(); localStorage.setItem("khoj.lang", "en"); localStorage.setItem("khoj.tour.tips", JSON.stringify({ shown: [], session: 0, quietUntil: 1 })); });
  expect(await page.evaluate(async () => (await import("/tour/tips.js")).tip("t1"))).toBe(false);
  // A new session (a new tab): two accidental right-click menus show tip T3, once.
  const p2 = await ctx.newPage();
  const e2 = watchConsole(p2);
  await p2.goto("/");
  await p2.evaluate(async () => (await import("/tour/tips.js")).watch({ home: true }));
  await p2.mouse.click(400, 300, { button: "right" });
  await p2.mouse.click(420, 320, { button: "right" });
  await expect(p2.locator(".khoj-tip")).toBeVisible();
  await expect(p2.locator(".khoj-tip-title")).toHaveText("Click anywhere else");
  await shot("tip-t3", p2);
  expect(await p2.evaluate(async () => (await import("/tour/tips.js")).tip("t7"))).toBe(false);   // one a session
  await p2.locator(".khoj-tip-ok").click();
  await expect(p2.locator(".khoj-tip")).toHaveCount(0);
  const p3 = await ctx.newPage();
  const e3 = watchConsole(p3);
  await p3.goto("/");
  expect(await p3.evaluate(async () => (await import("/tour/tips.js")).tip("t3"))).toBe(false);   // once each
  expect(await p3.evaluate(async () => (await import("/tour/tips.js")).tip("t7"))).toBe(true);
  await expect(p3.locator(".khoj-tip")).toBeVisible();
  // Empty states that teach, and the daily card.
  await p3.evaluate(async () => {
    const { emptyState } = await import("/tour/empty.js");
    document.querySelector("main .k-page").replaceChildren(await emptyState("files", { href: "/notes/" }));
    const y = new Date(Date.now() - 86_400_000).toLocaleDateString("en-CA");
    localStorage.setItem("khoj.tour", JSON.stringify({ v: 2, done: ["hello", "point", "scroll", "type", "chapter", "ask", "help"], day1: true, day1At: y, days: 2, lastDay: y }));
    const host = document.createElement("div");
    document.querySelector("main .k-page").prepend(host);
    await (await import("/tour/today.js")).mountToday(host);
  });
  await expect(p3.locator(".khoj-empty-title")).toHaveText("This is your bag");
  await expect(p3.locator(".khoj-today")).toBeVisible();
  await shot("empty-and-today", p3);
  const counts = await p3.evaluate(() => JSON.parse(localStorage.getItem("khoj.tour.count")));
  expect(Object.values(counts).every((v) => Number.isInteger(v))).toBe(true);
  expect([...errors, ...e2, ...e3]).toEqual([]);
  await ctx.close();
});

/* ---------- Lab mode ---------- */
test("lab mode: voice off, teacher-paced stops, swap the mouse, wait for the teacher, counts only from 5 seats", async ({ page }, info) => {
  const errors = watchConsole(page);
  const shot = shooter(page, info, "m-");
  const spoken = [];
  page.on("request", (r) => { if (r.url().includes("/api/tts/v1/speak")) spoken.push(1); });
  await page.request.get("/__mock/class?stop=none&seats=3&reset=1");
  await fresh(page, "en");
  await page.goto("/tour/?view=lab&lab=1");
  await expect(page.locator("#lab")).toBeVisible();
  await expect(page.locator("#lab-on")).toBeChecked();
  spoken.length = 0;                               // fresh() opened the trail before lab mode was on
  await expect(page.locator("#lab-board")).toHaveText("Fewer than 5 computers, so counts are hidden.");
  await shot("lab-teacher");
  await page.locator("label:has(#lab-shared)").click();
  await expect(page.locator("#lab-shared")).toBeChecked();
  // A stop done on a shared computer: swap the mouse.
  await page.goto("/tour/?lesson=point");
  await expect(page.locator("#play-hand")).toBeVisible();
  await page.locator("#play-hand").click();
  await expect(page.locator("#play-hand")).toHaveClass(/is-sent/);
  await pointStop(page, shot);
  await expect(page.locator("#swap")).toBeVisible({ timeout: 15_000 });
  await shot("swap-the-mouse");
  await page.locator("#swap-go").click();
  await toMap(page);
  expect(spoken.length).toBe(0);                   // voice is off by default in the lab
  // The teacher starts a stop on every computer: this one follows, then waits.
  await page.request.get("/__mock/class?stop=hello");
  await hello(page, shot);
  await expect(page.locator("#wait")).toBeVisible({ timeout: 15_000 });
  await shot("wait-for-teacher");
  const st = await (await page.request.get("/__mock/class")).json();
  expect(st.reports.map((r) => r.event).sort()).toEqual(["done", "done", "help"]);
  await page.request.get("/__mock/class?stop=none&seats=6");
  await page.goto("/tour/?view=lab");
  await expect(page.locator("#lab-board")).toHaveText("6 computers are in the lesson.");
  await expect(page.locator('[data-count="point"]')).toHaveText(/1 computers done/);
  await shot("lab-board");
  await page.goto("/tour/cards.html");
  await expect(page.locator(".c-card")).toHaveCount(8);
  await shot("teacher-cards");
  await page.emulateMedia({ media: "print" });
  await shot("teacher-cards-print");
  await page.emulateMedia({ media: "screen" });
  await page.request.get("/__mock/class?stop=none&seats=0&reset=1");
  expect(errors).toEqual([]);
});

test("no read-aloud service: the tour stays silent and still works", async ({ page }, info) => {
  const shot = shooter(page, info, "n-");
  await page.request.get("/__mock/tts?mode=off");
  await fresh(page, "en");
  await page.goto("/tour/?lesson=point");
  await expectStep(page, "point.point");
  await expect(page.locator("html")).toHaveAttribute("data-voice", "silent", { timeout: 20_000 });
  for (let i = 0; i < 3; i++) await hover(page, page.locator(".dot").nth(i), 10);
  await expectStep(page, "point.click");
  await expect(page.locator("#step-line")).not.toBeEmpty();      // captions carry the words when there is no voice
  await shot("silent");
  await page.request.get("/__mock/tts?mode=on");
});

test("axe: no accessibility violations on any screen, in English, Hindi and Tamil", async ({ page }) => {
  test.skip(test.info().project.name !== "desktop-1366x768", "axe runs once");
  test.setTimeout(600_000);
  const failures = [];
  const check = async (label) => {
    await page.waitForTimeout(500);
    const r = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze();
    for (const v of r.violations) failures.push(`${label}: ${v.id} (${v.impact}) ${v.nodes.slice(0, 3).map((n) => n.target.join(" ")).join(" | ")}`);
  };
  const t0 = Date.now();
  const LESSONS = ["hello", "point", "scroll", "type", "chapter", "ask", "help", "d2", "d3", "d4", "d5", "d6", "d7", "d8", "d9"];
  for (const lang of ["en", "hi", "ta"]) {
    await fresh(page, lang);
    await page.goto("/tour/");
    await check(`${lang} language`);
    await page.goto("/tour/?view=map");
    await check(`${lang} map`);
    await page.locator('#map-tools [data-tool="lang"]').click();
    await check(`${lang} picker`);
    await page.keyboard.press("Escape");
    for (const id of LESSONS) {
      await page.goto(`/tour/?lesson=${id}`);
      await expect(play(page)).toBeVisible();
      console.log(`axe ${lang} ${id} at ${Math.round((Date.now() - t0) / 1000)} s`);
      // English: every step of every lesson (opened by ?step=). Hindi and Tamil: the first step of each.
      let prev = "";
      for (let i = 0; i < (lang === "en" ? 6 : 1); i++) {
        if (i) { await page.goto(`/tour/?lesson=${id}&step=${i}`); await expect(play(page)).toBeVisible(); }
        const sid = await play(page).getAttribute("data-step");
        if (sid === prev) break;
        prev = sid;
        await check(`${lang} ${sid}`);
      }
    }
    await page.goto("/tour/?view=cando");
    await check(`${lang} cando`);
    await page.goto("/tour/?view=hub");
    await check(`${lang} hub`);
    await page.goto("/tour/?view=lab");
    await check(`${lang} lab`);
    await page.goto("/tour/cards.html");
    await check(`${lang} cards`);
  }
  console.log(failures.join("\n"));
  expect(failures).toEqual([]);
});

test("setup hook: home opens the tour, school opens lab mode, and once day 1 is done, home", async ({ page }) => {
  await page.goto("/tour/?view=map");
  const r = await page.evaluate(async () => {
    const m = await import("/tour/hook.js");
    localStorage.removeItem("khoj.tour");
    const a = m.afterSetupURL({ mode: "home" });
    const b = m.afterSetupURL({ mode: "school" });
    localStorage.setItem("khoj.tour", JSON.stringify({ v: 2, day1: true, done: [] }));
    const c = m.afterSetupURL({ mode: "home" });
    localStorage.removeItem("khoj.tour");
    return [a, b, c];
  });
  expect(r).toEqual(["/tour/?from=setup", "/tour/?view=lab&lab=1&from=setup", "/"]);
});
