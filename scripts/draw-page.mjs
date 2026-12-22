import { openPage } from "./browser-engine.mjs";

// The drawing panel (web/recognize/draw.mjs) for its browser checks: check-draw-browser.mjs,
// check-draw-care.mjs, check-draw-confirm.mjs, check-draw-double.mjs and check-draw-pen.mjs.
export const WASM = "**/rista-recognize.wasm";

// openDraw opens the page of dist in browser and the panel, in a window of width by height. With finger the
// strokes are drawn by touch, which only Chromium has (scripts/browser-engine.mjs); else with the mouse.
export async function openDraw({ browser, engine, origin }, { width = 1200, height = 1000, touch = false, dark = false, prepare = () => {} } = {}) {
  const phone = touch && engine !== "firefox" ? { isMobile: true } : {}; // Firefox has no isMobile in Playwright
  const page = await openPage(browser, { touch, viewport: { width, height }, colorScheme: dark ? "dark" : "light", ...phone });
  const seen = { failures: [], fetched: 0, sent: [] };
  page.on("pageerror", (error) => seen.failures.push(`page error: ${error.message}`));
  page.on("console", (message) => message.type() === "error" && seen.failures.push(`console: ${message.text()}`));
  page.on("request", (request) => {
    seen.sent.push(`${request.method()} ${request.url()}`);
    if (request.url().endsWith("/rista-recognize.wasm")) seen.fetched++;
  });
  await prepare(page);
  await page.goto(`${origin}/`);
  await page.waitForFunction(() => !document.querySelector("#draw-read").disabled);
  // A tap returns before the page has its click: the panel is open when it says so.
  const openPanel = async () => {
    await page.click("#draw > summary");
    await page.waitForFunction(() => document.querySelector("#draw").open, null, { timeout: 5000 })
      .catch(async (error) => { throw new Error(`the panel did not open: ${JSON.stringify(await page.$eval("#draw", (e) => [e.open, e.getBoundingClientRect(), document.activeElement.localName]))}`, { cause: error }); });
  };
  await openPanel();
  const finger = touch && engine === "chromium" ? await page.context().newCDPSession(page) : null;
  const send = (type, points) => finger.send("Input.dispatchTouchEvent", { type, touchPoints: points.map(([x, y], id) => ({ x, y, id })) });

  // box is the paper in the window; toWindow maps a stroke of paper units there.
  const box = () => page.$eval("#draw-paper", (e) => e.getBoundingClientRect().toJSON());
  const toWindow = (b, stroke) => {
    const out = [];
    for (let i = 0; i < stroke.length; i += 2) out.push([b.x + (stroke[i] / 1000) * b.width, b.y + (stroke[i + 1] / 1000) * b.height]);
    return out;
  };
  const text = (selector) => page.textContent(selector);
  const status = () => text("#draw-status");
  // told waits until the element says pattern; its error tells what it says instead.
  const said = (selector, pattern) => page.waitForFunction(([s, p]) => new RegExp(p).test(document.querySelector(s).textContent), [selector, pattern.source], { timeout: 15000 })
    .catch(async (error) => { throw new Error(`${selector} did not say ${pattern}: ${JSON.stringify([await text(selector), await text("#draw-found")])}`, { cause: error }); });
  const at = {
    page, seen, box, text, status, finger, openPanel,
    told: (pattern) => said("#draw-status", pattern),
    confirmTold: (pattern) => said("#recognize-status", pattern),
    // down, move and up are the parts of a stroke, for what happens in the middle of one.
    down: async ([x, y]) => (finger ? send("touchStart", [[x, y]]) : (await page.mouse.move(x, y), await page.mouse.down())),
    move: ([x, y]) => (finger ? send("touchMove", [[x, y]]) : page.mouse.move(x, y)),
    up: () => (finger ? send("touchEnd", []) : page.mouse.up()),
    send, toWindow,
    // show brings the whole paper into the window and waits until it rests there for five frames: a browser may still
    // move the page for a field that was focused just before, and a point measured before that is not on the paper's place.
    show: () => page.$eval("#draw-paper", async (e) => {
      const seen = [];
      for (let rest = 0; rest < 5; ) {
        if (seen.length > 20) throw new Error(`the paper does not rest: ${seen}`);
        if (rest === 0) e.scrollIntoView({ block: "center" });
        const { top } = e.getBoundingClientRect();
        await new Promise(requestAnimationFrame);
        rest = e.getBoundingClientRect().top === top ? rest + 1 : 0;
        if (rest === 0) seen.push(top);
      }
    }),
    async draw(...strokes) {
      await at.show();
      const b = await box();
      for (const stroke of strokes) {
        const [first, ...rest] = toWindow(b, stroke);
        await at.down(first);
        for (const p of rest) await at.move(p);
        await at.up();
      }
    },
    async read() {
      // A tap returns before the page has its click, so the status is marked first.
      await page.$eval("#draw-status", (e) => (e.textContent = "（前の知らせ）"));
      await page.click("#draw-read");
      await page.waitForFunction(() => !/読み取っています|（前の知らせ）/.test(document.querySelector("#draw-status").textContent));
    },
    // fillAll types texts, by the ID of the element.
    fillAll: async (texts) => { for (const [id, value] of Object.entries(texts)) await page.fill(at.field(id), value); },
    paths: () => page.$$eval("#draw-canvas > .ink:first-child path", (l) => l.map((e) => e.getAttribute("d"))),
    focused: () => page.evaluate(() => document.activeElement.id || document.activeElement.localName),
    count: () => page.locator("#draw-canvas > .ink:first-child path").count(),
    marks: () => page.$$eval("#draw-canvas .found text", (l) => l.map((e) => e.textContent)),
    field: (id) => `#draw-rows li[data-id="${id}"] input`,
    fields: () => page.$$eval("#draw-rows input", (l) => l.map((e) => [e.closest("li").dataset.id, e.value])),
    ready: async () => (await page.locator("#draw-next:visible:enabled").count()) === 1,
    notes: () => page.$$eval("#draw-notes li", (l) => l.map((e) => e.textContent)),
    confirmAll: async () => {
      const boxes = page.locator("#recognize-table .confirm input");
      await page.waitForFunction(() => document.querySelector("#recognize-table .confirm input:enabled"));
      for (let i = 0; i < (await boxes.count()); i++) await page.locator("#recognize-table .confirm").nth(i).click();
    },
  };
  return at;
}
