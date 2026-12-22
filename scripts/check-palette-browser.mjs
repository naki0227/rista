import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { drag, launch, openPage, options } from "./browser-engine.mjs";
import { serveDist } from "./serve-dist.mjs";

// The rune palette of the editor in a browser (web/editor/palette.mjs; docs/adr/0017-spatial-editor.md,
// 段階 7c, D0017-8), on a desktop window with the mouse and on a narrow one with a touch screen:
// - its letters are those of the drawing's pack, in Latin there are none, and the marks are always there,
// - every key is at least 44px each way and inside the window, which does not scroll sideways,
// - a small program is written with it, runs, is undone and redone, saved, opened again and runs the same,
// - a key goes to the caret and replaces what is selected; ᚛᚜ leaves the caret between the marks,
// - with the keyboard alone it is one stop of Tab, with ← → Home End, Enter and Space,
// - a mouse click ends in the field and a tap does not take the focus there (no on-screen keyboard),
// - a finger moves a statement on the narrow window without scrolling the page (Chromium only: drag),
// - a dictionary that fails is told and leaves the marks; one that comes late does not replace a newer pack's.
// Usage: node scripts/check-palette-browser.mjs [DIST] [ENGINE]   (browser-engine.mjs; scripts/check-browser.sh runs it)
const { engine, ...given } = options();
const dist = resolve(given.dist);
const alphabet = JSON.parse(await readFile(`${dist}/packs/younger.json`, "utf8")).letters;
assert.ok(alphabet.length > 0, "younger has letters");
const { origin, close: closeServer } = await serveDist(dist);
const browser = await launch(engine);

// ready opens the page with three statements in younger, and the editor's panel.
async function ready(touch, prepare = () => {}) {
  // Firefox has no isMobile in Playwright.
  const phone = { viewport: { width: 360, height: 740 }, ...(engine === "firefox" ? {} : { isMobile: true }) };
  const page = await openPage(browser, { touch, ...(touch ? phone : { viewport: { width: 1200, height: 1400 } }) });
  await prepare(page);
  await page.goto(`${origin}/`);
  await page.waitForFunction(() => !document.querySelector("#edit-from-code").disabled);
  await page.fill("#source", "print(1)᛬ print(2)᛬ print(3)");
  await page.selectOption("#pack", "younger");
  await page.click("#circle-editor summary");
  return page;
}
const letterCount = (page) => page.locator("#edit-letters button").count();
const waitLetters = (page, n) => page.waitForFunction((n) => document.querySelectorAll("#edit-letters button").length === n, n);

async function write(touch) {
  const failures = [];
  const page = await ready(touch, (page) => {
    page.on("pageerror", (error) => failures.push(`page error: ${error.message}`));
    page.on("console", (message) => message.type() === "error" && failures.push(`console: ${message.text()}`));
  });
  const text = (selector) => page.textContent(selector);
  const value = () => page.inputValue("#edit-text");
  const focused = () => page.evaluate(() => document.activeElement.id || document.activeElement.dataset.rune || document.activeElement.tagName);
  const key = (rune) => page.click(`#edit-letters [data-rune="${rune}"]`);
  const run = async () => (await page.click("#edit-run"), text("#edit-result"));
  // put writes into the field: runes and marks with the palette, the rest with the keyboard.
  const put = async (parts) => {
    for (const part of parts) {
      if (part === "᛫") await page.click("#edit-insert-item");
      else if (part === "᚛᚜") await page.click("#edit-insert-string");
      else if (part === " ") await page.click("#edit-insert-space");
      else if (/^[\u16a0-\u16ea]+$/.test(part)) for (const rune of part) await key(rune);
      else {
        await page.focus("#edit-text");
        await page.keyboard.type(part);
      }
    }
  };
  const choose = async (id) => {
    await page.click(`#edit-canvas text[data-id="${id}"]`);
    assert.equal(await text("#edit-chosen"), `文 ${id}`);
    await page.fill("#edit-text", "");
    await page.locator("#edit-text").blur();
  };

  assert.equal(await letterCount(page), 0, "no letters before a drawing is loaded");
  await page.click("#edit-from-code");
  await waitLetters(page, alphabet.length);
  const runes = await page.$$eval("#edit-letters button", (bs) => bs.map((b) => b.dataset.rune));
  assert.deepEqual(runes, alphabet.map((l) => l.rune), "the letters are the pack's, in its order");
  for (const { rune, key } of alphabet) {
    assert.equal(await page.getByRole("toolbar").getByRole("button", { name: `${rune} ルーン ${key}`, exact: true }).count(), 1, `name of ${rune}`);
  }

  // Targets, and a window that does not scroll sideways because of them.
  const boxes = await page.$$eval("#edit-palette button", (bs) => bs.map((b) => [b.textContent, b.getBoundingClientRect().toJSON()]));
  const width = await page.evaluate(() => document.documentElement.clientWidth);
  assert.equal(boxes.length, alphabet.length + 3);
  for (const [name, b] of boxes) assert.ok(b.width >= 44 && b.height >= 44 && b.left >= 0 && b.right <= width, `${name}: ${JSON.stringify(b)} in ${width}`);

  // Write the program.
  await choose("c1-1");
  await key("ᛅ");
  // In the field with the mouse; elsewhere after a tap, which would open the on-screen keyboard.
  assert.equal((await focused()) === "edit-text", !touch, `the focus is on ${await focused()}`);
  assert.match(await text("#edit-palette-said"), /ᛅ ルーン a。欄: ᛅ$/);
  await put([" ", ":=", " ", "᚛᚜", "ᚱᚢᚾ"]);
  assert.equal(await value(), "ᛅ := ᚛ᚱᚢᚾ᚜");
  await page.click("#edit-set-text");
  await choose("c1-2");
  await put(["print(ᛅ)"]);
  await page.click("#edit-set-text");
  await choose("c1-3");
  await put(["print(min(len(", "ᛅ", ")", "᛫", " ", "9))"]);
  assert.equal(await value(), "print(min(len(ᛅ)᛫ 9))");
  await page.click("#edit-set-text");
  assert.equal(await run(), "ᚱᚢᚾ\n3");

  // A selection is replaced, and the caret goes after the letter.
  await choose("c1-1");
  await page.fill("#edit-text", "ᛅ := ᚛ᚱᚢᚾ᚜");
  await page.evaluate(() => document.querySelector("#edit-text").setSelectionRange(6, 9));
  await put(["ᛋᚢᛚ"]);
  assert.equal(await value(), "ᛅ := ᚛ᛋᚢᛚ᚜");
  assert.deepEqual(await page.$eval("#edit-text", (f) => [f.selectionStart, f.selectionEnd]), [9, 9]);
  await page.click("#edit-set-text");
  assert.equal(await run(), "ᛋᚢᛚ\n3");

  // Undo and redo.
  await page.click("#edit-undo");
  assert.equal(await run(), "ᚱᚢᚾ\n3", "undo");
  await page.click("#edit-redo");
  assert.equal(await run(), "ᛋᚢᛚ\n3", "redo");
  for (let i = 0; i < 4; i++) await page.click("#edit-undo");
  assert.ok(await page.isDisabled("#edit-undo"), "each statement written is one step");
  assert.equal(await run(), "1\n2\n3", "all undone");
  for (let i = 0; i < 4; i++) await page.click("#edit-redo");

  // Save, change, open again.
  const save = async () => {
    const [download] = await Promise.all([page.waitForEvent("download"), page.click("#edit-save")]);
    return readFile(await download.path(), "utf8");
  };
  const saved = await save();
  assert.ok(saved.includes('"pack": "younger"') && saved.includes("ᛅ := ᚛ᛋᚢᛚ᚜"), saved);
  await page.click("#edit-from-code");
  assert.equal(await run(), "1\n2\n3");
  await page.setInputFiles("#edit-open", { name: "circle.ristc", mimeType: "application/json", buffer: Buffer.from(saved) });
  await page.waitForFunction(() => /ファイル circle\.ristc/.test(document.querySelector("#edit-message").textContent));
  assert.equal(await run(), "ᛋᚢᛚ\n3", "opened again");
  assert.equal(await save(), saved, "saved again");
  await waitLetters(page, alphabet.length);

  // The keyboard alone.
  const stops = () => page.$$eval("#edit-palette button", (bs) => bs.filter((b) => b.tabIndex === 0).map((b) => b.id || b.dataset.rune));
  assert.equal((await stops()).length, 1, "one stop of Tab");
  await page.fill("#edit-text", "");
  await page.locator("#edit-palette button").first().focus();
  await page.keyboard.press("End");
  assert.equal(await focused(), runes.at(-1));
  await page.keyboard.press("Enter");
  await page.keyboard.press("ArrowLeft");
  await page.keyboard.press("Space");
  assert.equal(await focused(), runes.at(-2), "the focus stays on the key");
  assert.deepEqual(await stops(), [runes.at(-2)]);
  await page.keyboard.press("Home");
  await page.keyboard.press("ArrowLeft"); // round to the last
  await page.keyboard.press("Enter");
  assert.equal(await value(), runes.at(-1) + runes.at(-2) + runes.at(-1));

  // A finger on the narrow window moves the statement and not the page.
  if (touch && engine === "chromium") {
    const place = () => page.$eval('#edit-canvas circle.anchor[data-id="c1-2"]', (a) => {
      const b = a.getBoundingClientRect();
      return { x: b.x + b.width / 2, y: b.y + b.height / 2 };
    });
    await page.locator("#edit-canvas").scrollIntoViewIfNeeded();
    const scroll = await page.evaluate(() => scrollY);
    const from = await place();
    await drag(page, from, { x: from.x + 30, y: from.y - 60 }, { finger: true });
    assert.match(await text("#edit-message"), /文を動かしました/);
    assert.ok(Math.hypot((await place()).x - from.x, (await place()).y - from.y) > 20, "the statement moved");
    assert.equal(await page.evaluate(() => scrollY), scroll, "the page did not scroll");
    assert.equal(await run(), "ᛋᚢᛚ\n3", "the same order");
  }

  // Latin: no letters, the marks stay.
  await page.selectOption("#pack", "latin");
  await page.click("#edit-from-code");
  await waitLetters(page, 0);
  assert.equal(await page.locator("#edit-palette button").count(), 3);
  assert.equal(await text("#edit-palette-note"), "");
  assert.deepEqual(failures, []);
  await page.context().close();
}

async function dictionaries() {
  const failed = await ready(false, (page) => page.route("**/packs/younger.json", (route) => route.abort()));
  await failed.click("#edit-from-code");
  await failed.waitForFunction(() => /文字盤を出せません/.test(document.querySelector("#edit-palette-note").textContent));
  assert.equal(await letterCount(failed), 0);
  await failed.fill("#edit-text", "");
  await failed.click("#edit-insert-item");
  assert.equal(await failed.inputValue("#edit-text"), "᛫", "the marks work without the dictionary");
  await failed.context().close();

  let answer;
  const held = new Promise((done) => (answer = done));
  const late = await ready(false, (page) => page.route("**/packs/younger.json", async (route) => (await held, route.continue())));
  await late.click("#edit-from-code");
  await late.selectOption("#pack", "latin");
  await late.click("#edit-from-code");
  const arrived = late.waitForResponse("**/packs/younger.json");
  answer();
  await (await arrived).finished();
  await late.evaluate(async () => (await import("./dictionary.mjs")).loadDictionary("younger")); // the page has read it
  assert.equal(await letterCount(late), 0, "a late dictionary does not give Latin runes");
  await late.context().close();
}

try {
  await write(false);
  await write(true);
  await dictionaries();
  console.log(JSON.stringify({ palette: "ok", dist, [engine]: browser.version(), letters: alphabet.length, fingerDrag: engine === "chromium" ? "ok" : "not checked" }));
} finally {
  await browser.close();
  closeServer();
}
