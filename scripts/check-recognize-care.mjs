import assert from "node:assert/strict";
import { resolve } from "node:path";
import { launch, options } from "./browser-engine.mjs";
import { WASM, openScreen, reading } from "./recognize-page.mjs";
import { serveDist } from "./serve-dist.mjs";

// Nothing on the confirmation screen is confirmed by accident (web/recognize/view.mjs; docs/adr/0020-recognition.md,
// 段階 2, question 1: a person confirms every element):
// - a press on 確認した made while the gate holds the page confirms nothing, and that is told,
// - the focus does not leave the field in which a person types, and a space never lands on a checkbox,
// - a late answer shows nothing when something newer was asked, and a check that fails again keeps the focus,
// - on a phone a confirmed or changed row stays where it was, what the gate said is on the screen after a
//   load, and one button goes from a row to the drawing and one comes back.
// Usage: node scripts/check-recognize-care.mjs [DIST] [ENGINE]   (browser-engine.mjs; scripts/check-browser.sh runs it)
const { engine, ...given } = options();
const dist = resolve(given.dist);
const { origin, close: closeServer } = await serveDist(dist);
const browser = await launch(engine);
const ready = (touch, prepare, height) => openScreen({ browser, engine, origin }, touch, prepare, height);
const confirmed = async (at) => (await at.states()).filter((s) => /確認済み/.test(s)).length;
const REFUSED = /検査が終わる前に押した「確認した」は、受け付けていません/;

// hold makes every check of the gate hold the page for ms more, as a large drawing does.
const hold = (page, ms) => page.evaluate((time) => {
  const real = Reflect.apply; // web/recognize/gate.mjs calls the check with it; wasm_exec.js calls it within one
  Reflect.apply = (f, self, list) => {
    if (!list[0]?.diagram) return real(f, self, list);
    const held = Reflect.apply;
    Reflect.apply = real;
    const got = real(f, self, list);
    Reflect.apply = held;
    for (const end = performance.now() + time; performance.now() < end; );
    return got;
  };
}, ms);
const middle = (page, selector) => page.$eval(selector, (e) => {
  const b = e.getBoundingClientRect();
  return [b.x + b.width / 2, b.y + b.height / 2];
});

async function pressedWhileChecking() {
  const at = await ready(false);
  const { page } = at;
  const doubted = { ...reading("y := 1", "x := 2", "print(y)"), alternatives: { s3: ["print(z)"] } };
  await at.load(doubted);
  assert.equal(await page.locator(`${at.row("文 s3")} .why li`).count(), 0, "no doubt about s3 yet");
  await hold(page, 1500);
  // The gate finds a doubt about s3 while 確認した of s3 is pressed.
  const place = await middle(page, `${at.row("文 s3")} .confirm`);
  await page.fill(`${at.row("文 s2")} textarea`, "z := 2");
  // The mouse is there before the check: Playwright waits for the page after each part of a click, so in Firefox
  // a click with its move would begin only after the answer.
  await page.mouse.move(...place);
  await page.waitForTimeout(800); // the pause of 400 ms after typing, and well into the check
  await page.mouse.down();
  await page.mouse.up();
  await at.answered();
  await at.told(REFUSED);
  assert.equal(await page.locator(`${at.row("文 s3")} .why li`).count(), 1, "the doubt about s3");
  assert.equal(await confirmed(at), 0, "a press from before the answer");
  assert.match(await at.status(), /疑いのある要素が 1 個/, "what the gate found is still told");
  await at.confirm("文 s3");
  assert.equal(await confirmed(at), 1, "a press after it");
  // A press that begins while the gate checks and ends when 確認した is on again.
  await page.fill(`${at.row("文 s2")} textarea`, "z := 4");
  await page.mouse.move(...(await middle(page, `${at.row("文 s1")} .confirm`)));
  await page.waitForTimeout(800);
  await page.mouse.down();
  await page.waitForSelector("#recognize-table input:enabled");
  const before = await confirmed(at);
  await page.mouse.up();
  await at.told(REFUSED);
  assert.equal(await confirmed(at), before, "a press that began before the answer");
  // Letting 確認した be pressed does not draw again: a press on the drawing would lose what it is on.
  await page.focus(`${at.row("文 s2")} textarea`); // choosing a row draws too
  await page.evaluate(() => {
    window.redrawn = 0;
    const status = document.querySelector("#recognize-status");
    new MutationObserver(() => /検査しています/.test(status.textContent) || window.redrawn++).observe(document.querySelector("#recognize-canvas"), { childList: true });
  });
  await page.fill(`${at.row("文 s2")} textarea`, "z := 3");
  await at.answered();
  await page.waitForSelector("#recognize-table input:enabled");
  assert.equal(await page.evaluate(() => window.redrawn), 1, "drawn once, with the answer");

  // A press where the table is going to appear.
  await at.load(doubted);
  const there = await middle(page, `${at.row("文 s3")} .confirm`);
  await page.focus("#recognize-load");
  await page.mouse.move(...there);
  await page.keyboard.press("Enter");
  await page.waitForTimeout(300);
  await page.mouse.down();
  await page.mouse.up();
  await at.answered();
  await at.told(REFUSED);
  assert.equal(await confirmed(at), 0, "a press on a table that was not there");

  // The same while the page still answers: said at once, and again with the answer.
  await page.fill(`${at.row("文 s1")} textarea`, "y := 3");
  await page.$eval(`${at.row("文 s2")} .confirm`, (label) => label.click()); // Playwright waits for a disabled one
  assert.match(await at.status(), /検査しています….*受け付けていません/);
  await at.answered();
  assert.match(await at.status(), REFUSED);
  assert.equal(await confirmed(at), 0);
  assert.deepEqual(at.seen.failures, []);
  await page.context().close();
}

async function spaces() {
  let send;
  const held = new Promise((done) => (send = done));
  const at = await ready(false, (page) => page.route(WASM, async (route) => (await held, route.continue())));
  const { page } = at;
  await page.click('[data-sample="doubtful"]');
  await page.click("#stdin");
  await page.keyboard.type("1 2 3 ");
  send();
  await page.keyboard.type("4 5 6 7 8 9 ", { delay: 30 });
  await page.waitForSelector("#recognize-table tbody tr");
  await page.keyboard.type("10 11");
  assert.equal(await page.inputValue("#stdin"), "1 2 3 4 5 6 7 8 9 10 11");
  assert.deepEqual([await at.focused(), await confirmed(at)], ["stdin", 0], "the focus stays where a person types");

  // Space twice on the button, then once more while the gate holds the page.
  await page.focus('[data-sample="doubtful"]');
  await page.keyboard.press("Space");
  await page.waitForTimeout(150);
  await page.keyboard.press("Space");
  await at.answered();
  await page.keyboard.press("Space");
  assert.deepEqual([await at.focused(), await confirmed(at)], ["円 c tr", 0]);
  await hold(page, 1000);
  await page.focus("#recognize-load");
  await page.keyboard.press("Space");
  await page.waitForTimeout(300);
  await page.keyboard.press("Space");
  await at.answered();
  await page.waitForSelector("#recognize-table input:enabled");
  assert.equal(await confirmed(at), 0);
  await page.context().close();
}

async function late() {
  let send;
  const held = new Promise((done) => (send = done));
  const at = await ready(false, (page) => page.route(WASM, async (route) => (await held, route.continue())));
  const { page } = at;
  const press = async (text) => {
    await page.click('[data-sample="nested"]');
    await at.told(/検査しています/);
    await page.waitForTimeout(100); // the check of the sample waits for the WASM now
    await page.fill("#recognize-source", text);
    await page.click("#recognize-load");
  };
  await press("{");
  assert.match(await at.status(), /^読み取りを読めません/);
  const came = page.waitForResponse(WASM);
  send();
  await (await came).finished();
  await page.waitForTimeout(500);
  assert.match(await at.status(), /^読み取りを読めません/, "the answer about the sample came too late");
  assert.deepEqual([await page.isVisible("#recognize-screen"), await page.locator("#recognize-table tbody tr").count()], [false, 0]);
  await page.click('[data-sample="nested"]');
  await page.fill("#recognize-source", JSON.stringify(reading("print(7)")));
  await page.click("#recognize-load");
  await at.answered();
  assert.equal(await page.locator("#recognize-table tbody tr").count(), 2, "the newer reading is shown");

  // A gate that stops working after a reading is on the screen, and is tried again without luck and with.
  await page.evaluate(() => {
    window.realInstantiate = WebAssembly.instantiate;
    WebAssembly.instantiate = () => Promise.reject(new Error("no memory"));
  });
  await page.fill(`${at.row("文 s1")} textarea`, "print(2)");
  const failed = /検査できませんでした — no memory。実行はできません/;
  await at.told(failed);
  assert.deepEqual([await at.runs(), await page.locator("#recognize-table input:enabled").count()], [false, 0]);
  await page.focus("#recognize-retry");
  await page.keyboard.press("Enter");
  await at.answered();
  assert.match(await at.status(), failed);
  assert.equal(await at.focused(), "recognize-retry", "the focus is not lost");
  await page.evaluate(() => (WebAssembly.instantiate = window.realInstantiate));
  await page.keyboard.press("Enter");
  await at.answered();
  assert.deepEqual([await at.focused(), await page.isVisible("#recognize-retry")], ["円 c tr", false]);
  await page.context().close();
}

async function phone() {
  const at = await ready(true, undefined, 700);
  const { page } = at;
  const top = (selector) => page.$eval(selector, (e) => Math.round(e.getBoundingClientRect().top));
  const near = (got, want, what) => assert.ok(Math.abs(got - want) <= 2, `${what}: ${want} before, ${got} after`);
  for (const [length, anchoring] of [[60, true], [530, true], [530, false]]) {
    // Without the browser's own scroll anchoring, which not every browser has, the page must do it.
    if (!anchoring) await page.addStyleTag({ content: "* { overflow-anchor: none; }" });
    await at.load(reading("x := 1", `print(᚛${"a b ".repeat(length / 4)}᚜)`, "print(x)"));
    await page.waitForSelector("#recognize-table input:enabled");
    for (const id of ["文 s3", "文 s1", "円 c", "文 s2"]) {
      const label = `${at.row(id)} .confirm`;
      await page.$eval(label, (e) => e.scrollIntoView({ block: "center" }));
      const before = await top(label);
      // At its place, not with page.click: that may scroll by itself before it presses, and does when it tries again.
      await page.pointAt(...(await middle(page, label)));
      await at.told(new RegExp(`${id} を確認しました`));
      await page.waitForTimeout(50);
      near(await top(label), before, `${id} with ${length} letters`);
    }
    const field = `${at.row("文 s3")} textarea`;
    await page.$eval(field, (e) => e.scrollIntoView({ block: "center" }));
    await page.focus(field);
    const before = await top(field);
    await page.keyboard.type(" ");
    near(await top(field), before, "typing");
    await at.answered();
    near(await top(field), before, "the answer");
  }

  await at.sample("nested");
  const box = (selector) => page.$eval(selector, (e) => e.getBoundingClientRect().toJSON());
  const [said, drawn] = [await box("#recognize-status"), await box("#recognize-canvas")];
  assert.ok(said.top >= -1 && said.bottom <= 700 && drawn.bottom <= 700, `what the gate said and the drawing: ${JSON.stringify([said, drawn])}`);
  await page.click(`${at.row("文 else-1")} button.narrow`);
  const seen = await box("#recognize-canvas");
  assert.ok(seen.top >= -1 && seen.bottom <= 700, `the whole drawing: ${JSON.stringify([seen, await page.evaluate(() => [scrollY, innerHeight, visualViewport.offsetTop, visualViewport.scale, document.activeElement.id])])}`);
  assert.equal(await page.locator('#recognize-canvas .anchor.chosen[data-id="else-1"]').count(), 1);
  assert.equal(await at.focused(), "recognize-back");
  await page.click("#recognize-back");
  const row = await box(at.row("文 else-1"));
  assert.ok(row.top >= 0 && row.bottom <= 700, "back at the row");
  assert.deepEqual([await at.focused(), await confirmed(at)], ["文 else-1 tr", 0]);
  await page.context().close();
}

try {
  await pressedWhileChecking();
  await spaces();
  await late();
  await phone();
  console.log(JSON.stringify({ recognizeCare: "ok", dist, [engine]: browser.version() }));
} finally {
  await browser.close();
  closeServer();
}
