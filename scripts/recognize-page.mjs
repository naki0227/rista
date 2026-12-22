import { openPage } from "./browser-engine.mjs";

// The confirmation screen (web/recognize/view.mjs) for its two browser checks: check-recognize-browser.mjs
// (what it does) and check-recognize-care.mjs (nothing is confirmed by accident).
export const WASM = "**/rista-recognize.wasm";

// openScreen opens the page of dist in browser and the panel. fetched counts the requests of the gate's WASM.
export async function openScreen({ browser, engine, origin }, touch, prepare = () => {}, height = 740) {
  // Firefox has no isMobile in Playwright.
  const phone = { viewport: { width: 360, height }, ...(engine === "firefox" ? {} : { isMobile: true }) };
  const page = await openPage(browser, { touch, ...(touch ? phone : { viewport: { width: 1200, height: 1000 } }) });
  const seen = { failures: [], fetched: 0 };
  page.on("pageerror", (error) => seen.failures.push(`page error: ${error.message}`));
  page.on("console", (message) => message.type() === "error" && seen.failures.push(`console: ${message.text()}`));
  page.on("request", (request) => request.url().endsWith("/rista-recognize.wasm") && seen.fetched++);
  await prepare(page);
  await page.goto(`${origin}/`);
  await page.waitForFunction(() => !document.querySelector("#recognize-load").disabled);
  await page.click("#recognize summary");
  const text = (selector) => page.textContent(selector);
  const at = {
    page, seen, text,
    status: () => text("#recognize-status"),
    // told waits until the status says pattern; its error tells what is on the screen instead.
    told: (pattern) => page.waitForFunction((p) => new RegExp(p).test(document.querySelector("#recognize-status").textContent), pattern.source, { timeout: 10000 })
      .catch(async (error) => { throw new Error(`${pattern} was not said: ${JSON.stringify([await at.status(), await at.states()])}`, { cause: error }); }),
    // answered waits until the gate has answered about the texts on the screen.
    answered: () => page.waitForFunction(() => !/検査しています/.test(document.querySelector("#recognize-status").textContent)),
    row: (id) => `#recognize-table tbody tr:has(th strong:text-is("${id}"))`,
    confirm: (id) => page.click(`${at.row(id)} .confirm`),
    states: () => page.$$eval("#recognize-table .state", (s) => s.map((e) => e.textContent)),
    runs: async () => !(await page.isDisabled("#recognize-run")),
    result: () => text("#recognize-result"),
    // focused names what has the focus: the row's element with the tag, or the ID.
    focused: () => page.evaluate(() => {
      const a = document.activeElement;
      return a.id || `${a.closest("#recognize-table tr")?.querySelector("strong").textContent ?? ""} ${a.localName}${a.type ? `[${a.type}]` : ""}`;
    }),
    load: async (reading) => {
      await page.fill("#recognize-source", typeof reading === "string" ? reading : JSON.stringify(reading));
      await page.click("#recognize-load");
      await at.answered();
    },
    sample: async (name) => (await page.click(`[data-sample="${name}"]`), await at.answered()),
  };
  return at;
}

const circle = (segments) => ({ id: "c", center: { x: 0, y: 0 }, radius: 100, start: { x: 0, y: -100 }, segments });

// reading is a circle c with the statements s1, s2 and s3, up to three texts.
export const reading = (...texts) => ({ diagram: { circles: [circle(texts.map((text, i) => ({ id: `s${i + 1}`, x: [100, 0, -100][i], y: [0, 100, 0][i], text })))] }, sigma: 0 });
