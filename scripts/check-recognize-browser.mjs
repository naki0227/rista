import assert from "node:assert/strict";
import { resolve } from "node:path";
import { clickText, launch, openPage, options } from "./browser-engine.mjs";
import { serveDist } from "./serve-dist.mjs";

// The confirmation screen in a browser (web/recognize/view.mjs; docs/adr/0020-recognition.md, 段階 2), on a
// desktop window with the mouse and on a window 360px wide with a touch screen:
// - the gate's WASM is fetched by the first reading, not with the page or by opening the panel,
// - every circle, start marker and statement is drawn and listed in reading order, with candidates and doubts,
// - 実行 stays disabled until every element is confirmed; Enter alone never confirms or runs anything; after a
//   load the focus is on an element that is not confirmed, or on the refused one,
// - a change of a text or another candidate asks the gate again and takes back the confirmations it touches,
// - a refused reading cannot be confirmed and names the element, and can be mended,
// - what is pressed is at least 44px each way and inside the window, which does not scroll sideways; states
//   are told in words and announced; long texts are seen whole; text that looks like markup stays text,
// - wrong input, and a WASM that cannot be fetched or is not one, are told; nothing can run, and pressing
//   again tries again.
// Usage: node scripts/check-recognize-browser.mjs [DIST] [ENGINE]   (browser-engine.mjs; scripts/check-browser.sh runs it)
const { engine, ...given } = options();
const dist = resolve(given.dist);
const { origin, close: closeServer } = await serveDist(dist);
const browser = await launch(engine);
const WASM = "**/rista-recognize.wasm";

// ready opens the page and the panel. fetched counts the requests of the gate's WASM.
async function ready(touch, prepare = () => {}) {
  // Firefox has no isMobile in Playwright.
  const phone = { viewport: { width: 360, height: 740 }, ...(engine === "firefox" ? {} : { isMobile: true }) };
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
    told: (pattern) => page.waitForFunction((p) => new RegExp(p).test(document.querySelector("#recognize-status").textContent), pattern.source),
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

// fits checks the targets of the screen and that nothing goes out of the window sideways.
async function fits({ page }) {
  const got = await page.evaluate(() => {
    const width = document.documentElement.clientWidth;
    const targets = [...document.querySelectorAll("#recognize :is(button, textarea, .confirm, summary)")].filter((e) => e.getClientRects().length);
    return {
      width, scroll: document.documentElement.scrollWidth, count: targets.length,
      bad: targets.map((e) => [e.textContent, e.getBoundingClientRect()]).filter(([, b]) => b.width < 44 || b.height < 44 || b.left < 0 || b.right > width).map(([t, b]) => [t, b.toJSON()]),
      cut: [...document.querySelectorAll("#recognize-table textarea")].filter((e) => e.scrollHeight > e.clientHeight + 1 || e.scrollWidth > e.clientWidth + 1).map((e) => e.value),
    };
  });
  assert.ok(got.count > 10, `${got.count} targets`);
  assert.deepEqual([got.bad, got.cut], [[], []]);
  assert.ok(got.scroll <= got.width, `the page is ${got.scroll} wide in ${got.width}`);
}

const circle = (segments) => ({ id: "c", center: { x: 0, y: 0 }, radius: 100, start: { x: 0, y: -100 }, segments });
const reading = (...texts) => ({ diagram: { circles: [circle(texts.map((text, i) => ({ id: `s${i + 1}`, x: [100, 0, -100][i], y: [0, 100, 0][i], text })))] }, sigma: 0 });

async function screen(touch) {
  const at = await ready(touch);
  const { page, seen, text } = at;
  assert.match(await text("#recognize"), /手書きや写真の認識は、まだありません/);
  assert.equal(seen.fetched, 0, "the WASM of the gate is not fetched before it is used");
  assert.equal(await page.getAttribute("#recognize-status", "role"), "status", "it is announced");
  await at.sample("doubtful");
  assert.equal(seen.fetched, 1);

  // Drawn and listed.
  assert.deepEqual(await page.$$eval("#recognize-canvas", ([s]) => [s.querySelectorAll("g.circle").length, s.querySelectorAll("text.start").length, s.querySelectorAll("text.text").length, s.querySelectorAll(".doubt.missing circle").length]), [1, 1, 4, 1]);
  const column = (n) => page.$$eval(`#recognize-table tbody tr > :nth-child(${n})`, (c) => c.map((e) => e.firstChild?.textContent ?? ""));
  assert.deepEqual(await column(1), ["1", "1.1", "1.2", "1.3", "1.4"]);
  assert.deepEqual(await column(2), ["円 c", "文 s1", "文 s2", "文 s3", "文 s4"]);
  assert.match(await text(at.row("円 c")), /᛭ から時計回りに 180° の所に、文が足りないかもしれません/);
  assert.equal(await text(`${at.row("文 s1")} .candidates`), "候補:✓ x := 7 - 3x := 1 - 3");
  assert.match(await at.status(), /疑いのある要素が 2 個.*残り 5 個/);
  await fits(at);

  // The first focus, and Enter: nothing is confirmed and nothing runs.
  assert.equal(await at.focused(), "円 c input[checkbox]");
  for (let i = 0; i < 12; i++) await page.keyboard.press("Enter");
  assert.deepEqual(await at.states(), Array(5).fill("? 未確認"));
  await page.focus(`${at.row("文 s2")} textarea`);
  for (let i = 0; i < 3; i++) await page.keyboard.press("Enter");
  assert.equal(await page.inputValue(`${at.row("文 s2")} textarea`), "VAR big Bool = x > 3", "Enter writes nothing");
  assert.deepEqual([await at.runs(), await at.result()], [false, ""]);

  // One by one; the last one enables 実行 and does not take the focus there.
  for (const id of ["円 c", "文 s1", "文 s2", "文 s3"]) {
    await at.confirm(id);
    assert.equal(await at.runs(), false, `after ${id}`);
  }
  assert.match(await at.status(), /文 s3 を確認しました。残り 1 個/);
  // Neither a script's click nor a button that was enabled by hand gets past the rule.
  await page.evaluate(() => {
    const run = document.querySelector("#recognize-run");
    run.click();
    run.disabled = false;
    run.click();
    run.disabled = true;
  });
  assert.equal(await at.result(), "");
  await page.focus(`${at.row("文 s4")} input`);
  await page.keyboard.press("Space");
  assert.deepEqual(await at.states(), Array(5).fill("✓ 確認済み"));
  assert.equal(await page.locator("#recognize-canvas .mark.done").count(), 5);
  assert.match(await at.status(), /すべて確かめました/);
  assert.equal(await at.focused(), "文 s4 input[checkbox]");
  for (let i = 0; i < 5; i++) await page.keyboard.press("Enter");
  assert.equal(await at.result(), "", "Enter after the last confirmation does not run");
  await page.click("#recognize-run");
  assert.equal(await at.result(), "4\ntrue");

  // Another candidate: the element and its circle are open again, the rest stays.
  await page.click(`${at.row("文 s1")} .candidates button:has-text("x := 1 - 3")`);
  assert.deepEqual([await at.runs(), await at.result()], [false, ""], "at once");
  await at.answered();
  assert.match(await at.status(), /確認を 2 個取り消しました/);
  assert.deepEqual(await at.states(), ["? 未確認", "? 未確認", "✓ 確認済み", "✓ 確認済み", "✓ 確認済み"]);
  assert.equal(await text(`${at.row("文 s1")} .candidates`), "候補:x := 7 - 3✓ x := 1 - 3");
  assert.match(await text("#recognize-program"), /^x := 1 - 3/);
  await at.confirm("円 c");
  await at.confirm("文 s1");
  await page.click("#recognize-run");
  assert.equal(await at.result(), "-2\nfalse");

  // Typing: 実行 is off with the first letter, and a refused text names the element and cannot be confirmed.
  await page.focus(`${at.row("文 s3")} textarea`);
  await page.keyboard.press("End");
  await page.keyboard.type(" +");
  assert.deepEqual([await at.runs(), await page.isDisabled(`${at.row("文 s3")} input`)], [false, true]);
  await at.told(/この読み取りは実行できません（文 s3）/);
  assert.equal(await at.focused(), "文 s3 textarea[textarea]", "typing goes on");
  assert.equal((await at.states())[3], "✕ 実行できない原因");
  assert.equal(await page.locator("#recognize-canvas .mark.bad").count(), 1);
  assert.equal(await page.locator("#recognize-table input:enabled").count(), 0, "nothing can be confirmed");
  assert.match(await text("#recognize-left"), /確認も実行もできません/);
  await page.fill(`${at.row("文 s3")} textarea`, "print(x * 10)");
  await at.answered();
  for (const id of ["円 c", "文 s3"]) await at.confirm(id);
  await page.click("#recognize-run");
  assert.equal(await at.result(), "-20\nfalse");
  // Taking one back.
  await at.confirm("文 s2");
  assert.deepEqual([await at.runs(), await at.result()], [false, ""]);
  assert.match(await at.status(), /文 s2 の確認を外しました。残り 1 個/);

  // Refused from the start; a press on the drawing goes to the row; the other candidate mends it.
  await at.sample("rejected");
  assert.match(await at.status(), /この読み取りは実行できません（文 s3） — .*undefined: y/);
  assert.equal(await at.focused(), "文 s3 tr");
  await page.keyboard.press("Enter");
  await page.$eval(`${at.row("文 s3")} .confirm`, (label) => label.click()); // Playwright waits for a disabled one
  assert.deepEqual([await at.runs(), (await at.states()).filter((s) => /確認済み/.test(s))], [false, []]);
  await clickText(page, '#recognize-canvas text[data-id="s2"]');
  assert.equal(await at.focused(), "文 s2 tr");
  await page.click(`${at.row("文 s3")} .candidates button:has-text("print(x)")`);
  await at.answered();
  for (const id of ["円 c", "文 s1", "文 s2", "文 s3", "文 s4"]) await at.confirm(id);
  await page.click("#recognize-run");
  assert.equal(await at.result(), "4\ntrue");

  // Nested; close up, the view is the inner circle; 取り消す leaves nothing.
  await at.sample("nested");
  assert.equal(await page.locator("#recognize-table tbody tr").count(), 12);
  assert.equal(await page.locator("#recognize-canvas .doubt.extra").count(), 1);
  await fits(at);
  const width = () => page.$eval("#recognize-canvas", (s) => Number(s.getAttribute("viewBox").split(" ")[2]));
  const whole = await width();
  await page.click("#recognize-zoom");
  await page.focus(`${at.row("文 else-1")} textarea`);
  assert.ok((await width()) < whole / 3, "close up");
  await page.click("#recognize-zoom");
  assert.equal(await width(), whole);
  await page.click("#recognize-cancel");
  assert.match(await at.status(), /取り消しました。何も実行していません/);
  assert.deepEqual([await page.isVisible("#recognize-screen"), await at.focused(), await page.locator("#recognize-table tbody tr").count()], [false, "recognize-load", 0]);

  // Markup, a long text, characters that are not seen, and the standard input.
  await page.fill("#stdin", "21");
  const long = `print(᚛${"<img src=x onerror=alert(1)> ".repeat(8)}᚜)`;
  await at.load(reading("print(readInt() * 2)", long, "print(᚛a\u200bb᚜)"));
  await fits(at);
  assert.equal(await page.locator("#recognize img").count(), 0);
  assert.equal(await page.inputValue(`${at.row("文 s2")} textarea`), long);
  assert.match(await text(at.row("文 s3")), /見えない文字があります: U\+200B/);
  for (const id of ["円 c", "文 s1", "文 s2", "文 s3"]) await at.confirm(id);
  await page.click("#recognize-run");
  assert.match(await at.result(), /^42\n<img src=x/);

  // Wrong input: told, and the reading before is gone.
  const wrong = [["", /JSON —/], ["{", /JSON —/], ["null", /must be an object/], ["[]", /must be an object/], ["{}", /diagram is missing/],
    [{ ...reading("print(1)"), sigma: undefined }, /sigma is missing/], [{ ...reading("print(1)"), doubt: [] }, /not known/], [{ diagram: { circles: [null] }, sigma: 0 }, /circles\[0\]/]];
  for (const [input, want] of wrong) {
    await at.load(input);
    assert.match(await at.status(), /^読み取りを読めません — /);
    assert.match(await at.status(), want);
    assert.deepEqual([await page.isVisible("#recognize-screen"), await at.runs(), await at.result()], [false, false, ""], JSON.stringify(input));
  }
  await at.load({ diagram: { circles: [] }, sigma: 0 });
  assert.match(await at.status(), /この読み取りは実行できません/);
  assert.deepEqual([await at.runs(), await at.focused()], [false, "recognize-cancel"], "no element to go to");
  assert.equal(seen.fetched, 1, "the WASM is fetched once");
  assert.deepEqual(seen.failures, []);
  await page.context().close();
}

// broken checks a WASM that does not come (answer: what the server gives instead), then one that does.
async function broken(name, answer, touch) {
  const at = await ready(touch, (page) => page.route(WASM, answer));
  const { page } = at;
  await at.sample("doubtful");
  assert.match(await at.status(), /確認用の WASM を使えません — .+確認も実行もできません/, name);
  assert.deepEqual([await page.isVisible("#recognize-screen"), await at.runs()], [false, false], name);
  await page.click("#run-circle");
  assert.notEqual(await at.text("#result"), "", "the rest of the page works");
  await page.unroute(WASM);
  await page.click("#recognize-load");
  await at.answered();
  assert.match(await at.status(), /残り 5 個/, `${name}: pressing again tries again`);
  assert.deepEqual(at.seen.failures.filter((f) => f.startsWith("page error")), []);
  await page.context().close();
}

// interrupted checks a gate that stops working after a reading is on the screen, and a cancel while the
// WASM is on its way: the late answer shows nothing.
async function interrupted() {
  const at = await ready(false);
  const { page } = at;
  await at.sample("doubtful");
  await page.evaluate(() => {
    window.realInstantiate = WebAssembly.instantiate;
    WebAssembly.instantiate = () => Promise.reject(new Error("no memory"));
  });
  await page.fill(`${at.row("文 s3")} textarea`, "print(2)");
  await at.told(/検査できませんでした — no memory。実行はできません/);
  assert.deepEqual([await at.runs(), await page.locator("#recognize-table input:enabled").count()], [false, 0]);
  await page.evaluate(() => (WebAssembly.instantiate = window.realInstantiate));
  await page.click("#recognize-retry");
  await at.answered();
  assert.deepEqual([await at.focused(), await page.isVisible("#recognize-retry")], ["円 c input[checkbox]", false]);
  await page.context().close();

  let send;
  const held = new Promise((done) => (send = done));
  const slow = await ready(false, (page) => page.route(WASM, async (route) => (await held, route.continue())));
  await slow.page.click('[data-sample="nested"]');
  await slow.page.waitForFunction(() => /検査しています/.test(document.querySelector("#recognize-status").textContent));
  await slow.page.fill("#recognize-source", JSON.stringify(reading("print(7)")));
  await slow.page.click("#recognize-load");
  send();
  await slow.answered();
  assert.equal(await slow.page.locator("#recognize-table tbody tr").count(), 2, "the newer reading is shown");
  await slow.page.context().close();
}

try {
  await screen(false);
  await screen(true);
  await broken("aborted", (route) => route.abort(), false);
  await broken("404", (route) => route.fulfill({ status: 404, body: "" }), true);
  await broken("not a WASM", (route) => route.fulfill({ status: 200, contentType: "application/wasm", body: "<html>" }), false);
  await interrupted();
  console.log(JSON.stringify({ recognize: "ok", dist, [engine]: browser.version() }));
} finally {
  await browser.close();
  closeServer();
}
