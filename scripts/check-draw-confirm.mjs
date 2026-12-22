import assert from "node:assert/strict";
import { resolve } from "node:path";
import { launch, options } from "./browser-engine.mjs";
import { openDraw } from "./draw-page.mjs";
import { serveDist } from "./serve-dist.mjs";
import { line, program, ring, start, word } from "./stroke-samples.mjs";

// Between the drawing and the confirmation screen (web/recognize/draw.mjs and view.mjs; docs/adr/0020-recognition.md,
// 段階 3):
// - what the recognizer doubts, an open ring and every stroke are seen on both screens; a line that was not read
//   and an element are shown with their own picture, and named by the number on the drawing,
// - a text that was corrected on the confirmation screen is kept, whichever way that screen is left,
// - a reading that was changed while the gate checks it is not shown, and the panel does not say that it is,
// - the way back opens the panel, and the focus goes where a person can go on.
// Usage: node scripts/check-draw-confirm.mjs [DIST] [ENGINE]   (browser-engine.mjs; scripts/check-browser.sh runs it)
const { engine, ...given } = options();
const dist = resolve(given.dist);
const { origin, close: closeServer } = await serveDist(dist);
const browser = await launch(engine);
const open = (how) => openDraw({ browser, engine, origin }, how);
const done = async ({ page, seen }) => {
  assert.deepEqual(seen.failures, []);
  await page.context().close();
};
const [cx, cy, r] = [500, 500, 340];
const seesScreen = ({ page }) => page.isVisible("#recognize-screen");
const pathsIn = ({ page }, selector) => page.$$eval(selector, (l) => l.map((e) => e.querySelector("svg path").getAttribute("d")));
const rowField = (n) => `#recognize-table tbody tr:nth-child(${n}) textarea`;

// filled is the panel with a program that is typed.
async function filled(how) {
  const at = await open(how);
  await at.draw(...program());
  await at.read();
  await at.fillAll({ "r1-s1": "x := 1", "r1-s2": "print(x)" });
  return at;
}
async function next(at, want = /残り \d+ 個を確かめてください/) {
  await at.page.click("#draw-next");
  await at.confirmTold(want);
  await at.told(/に進みました/);
}

async function doubts() {
  const at = await open();
  const { page } = at;
  await at.draw(ring(cx, cy, r, 60, 0.86), ...start(cx, cy, r), ...word(cx, cy, r, 60, 4), ...word(cx, cy, r, 82, 3), ...word(cx, cy, r, 200, 3));
  await at.read();
  assert.deepEqual((await at.notes()).map((t) => t.split("。")[0]), ["? 円 1 の線に、大きな切れ目があります"]);
  assert.match(await at.text('#draw-rows li[data-id="r1"] .why'), /文が足りないかもしれません/);
  const [x, y] = await page.$eval("#draw-canvas .doubt-found", (e) => [e.cx.baseVal.value, e.cy.baseVal.value]);
  assert.ok(x > cx + 300 && y < cy, `the doubt is at the upper right of the ring: ${x}, ${y}`);
  // Each row shows its own strokes: ring and ᛭, then the letters.
  const drawn = await at.paths();
  assert.deepEqual(await pathsIn(at, "#draw-rows > li"), [drawn.slice(0, 3), drawn.slice(3, 10), drawn.slice(10)].map((l) => l.join("")));
  assert.deepEqual(await page.$$eval("#draw-rows .of", (l) => l.map((e) => e.textContent.trim())), ["円 1", "文 1.1", "文 1.2"]);
  await at.fillAll({ "r1-s1": "print(1)", "r1-s2": "print(2)" });
  await next(at, /疑いのある要素が 1 個/);
  assert.match(await at.text("#recognize-notes"), /^1 円 r1 の線に、大きな切れ目/);
  assert.match(await at.text("#recognize-table tbody tr:nth-child(1) .why"), /文が足りないかもしれません/);
  assert.equal(await page.locator("#recognize-canvas .doubt.missing").count(), 1);
  const ink = () => page.$$eval("#recognize-canvas > .ink", (l) => l.map((e) => e.getAttribute("d")));
  assert.deepEqual(await ink(), [drawn.join("")], "every stroke lies under the drawing");

  // Switched off for this drawing, not for the next one.
  await page.click("#recognize-ink");
  await page.waitForFunction(() => !document.querySelector("#recognize-canvas > .ink"));
  await page.click("#recognize-redraw");
  await at.told(/描いた所に戻りました/);
  await next(at);
  assert.deepEqual([(await ink()).length, await page.$eval("#recognize-ink", (b) => [b.getAttribute("aria-pressed"), b.textContent])], [1, ["true", "● 描いた線を重ねる"]]);
  await done(at);
}

// leftovers: two lines that were not read, and an inner circle without ᛭.
async function leftovers() {
  const at = await open();
  const { page } = at;
  await at.draw(...program(), line(450, 640, 480, 660), line(300, 400, 300, 430), ring(620, 420, 80));
  await at.read();
  const notes = (await at.notes()).join("\n");
  assert.match(notes, /✕ 円 1\.1 に、読み始めの印 ᛭ が見つかりません/, "by the number on the drawing");
  assert.ok((await at.marks()).includes("1.1"), `the marks: ${await at.marks()}`);
  assert.match(notes, /\? 円 1: ᛭ から時計回りに \d+° の所に、文が足りないかもしれません/, "a doubt has no row to be in");
  assert.doesNotMatch(notes, /r\d/, "an ID that is not on the drawing");
  const drawn = await at.paths();
  assert.deepEqual((await pathsIn(at, "#draw-notes .leftover")).sort(), drawn.slice(10, 12).sort());
  const second = (await pathsIn(at, "#draw-notes .leftover"))[1];
  await page.click('#draw-notes button[aria-label="!2 の線を消す"]');
  await at.told(/!2 の線を消しました/);
  assert.deepEqual(await at.paths(), drawn.filter((d) => d !== second), "the line that was named goes");

  // The list is empty and takes no room, also when a line was drawn on before the button.
  await at.draw(line(450, 640, 480, 660));
  await at.read();
  await at.draw(line(100, 100, 130, 130));
  await page.click("#draw-undo");
  await at.told(/最後の線を消しました/);
  const height = await page.$eval("#draw-found", (e) => e.offsetHeight);
  assert.ok(height < 60, `the empty list is ${height} px high`);
  await done(at);
}

// corrected: a text that is mended on the confirmation screen, and every way out of it.
async function corrected(how) {
  const at = await filled(how);
  const { page } = at;
  let value = 1;
  const ways = {
    "描いた所に戻る": async () => (await page.click("#recognize-redraw"), await at.told(/描いた所に戻りました/)),
    "取り消す": async () => (await page.click("#recognize-cancel"), await at.told(/確認を取り消しました/), assert.match(await at.text("#recognize-status"), /描いた所の欄に入っています/)),
    "読み取り直す": async () => (await at.read(), await at.confirmTold(/読み取り直したので、前の確認をやめました/)),
    "描き足す": async () => (await page.click("#draw-more"), await at.told(/描き足せます/), await at.read()),
    "全部消して戻す": async () => (await page.click("#draw-clear"), await at.told(/全部消しました/), await page.click("#draw-undo"), await at.told(/全部戻しました/), await at.read()),
    "別の欄に打つ": async () => (await page.fill(at.field("r1-s1"), `x := ${value}`), await at.confirmTold(/描いた所の文が変わったので/)),
    "見本を押す": async () => (await page.click('[data-sample="nested"]'), await page.waitForFunction(() => document.querySelectorAll("#recognize-table tbody tr").length === 12)),
  };
  for (const [name, leave] of Object.entries(ways)) {
    await next(at);
    const text = `print(x * ${++value})`;
    await page.fill(rowField(3), text);
    assert.deepEqual((await at.fields()).at(-1), ["r1-s2", text], `${name}: at once`);
    await leave();
    assert.deepEqual((await at.fields()).at(-1), ["r1-s2", text], name);
    assert.equal(await seesScreen(at), name === "見本を押す", name);
    assert.doesNotMatch(await at.status(), /に進みました/, `${name}: the panel says what is not true any more`);
  }
  // A circle that gets a text there has a field here from then on; a text that was taken away stops here.
  await next(at);
  await page.fill(rowField(1), "FUNC f() Int");
  assert.deepEqual((await at.fields())[0], ["r1", "FUNC f() Int"]);
  await page.fill(rowField(1), "");
  await page.fill(rowField(3), " ");
  assert.equal(await at.ready(), false);
  await page.click("#recognize-cancel");
  await at.told(/確認を取り消しました/);
  assert.equal(await at.focused(), "draw-title", "次へ is off");
  await done(at);
}

// changedWhileChecking holds the gate, and changes something before it answers.
async function changedWhileChecking() {
  const at = await filled();
  const { page } = at;
  await page.evaluate(() => {
    const real = WebAssembly.instantiate;
    window.waiting = [];
    WebAssembly.instantiate = async (...list) => (await new Promise((go) => window.waiting.push(go)), real(...list));
  });
  const held = (n) => page.waitForFunction((count) => window.waiting.length === count, n);
  const release = async () => {
    await page.evaluate(() => window.waiting.splice(0).forEach((go) => go()));
    await page.waitForTimeout(500);
  };
  await page.click("#draw-next");
  await held(1);
  assert.match(await at.status(), /で検査しています/);
  await page.fill(at.field("r1-s2"), "print(x + 1)");
  await at.confirmTold(/描いた所の文が変わったので/);
  await release();
  assert.deepEqual([await seesScreen(at), await at.status()], [false, ""], "the answer is about the text before");

  await page.click("#draw-next");
  await held(1);
  await page.click('[data-sample="doubtful"]');
  await held(2); // of the drawing, whose answer is not wanted any more, and of the sample
  await release();
  assert.deepEqual([await seesScreen(at), await page.locator("#recognize-table tbody tr").count(), await at.status()], [true, 5, ""], "the sample is shown, not the drawing");
  await done(at);
}

// ways: the panel closed meanwhile, and the focus after a button that goes off or away.
async function ways() {
  const at = await filled({ width: 390, height: 844 });
  const { page } = at;
  for (const [button, focus] of [["redraw", "draw-title"], ["cancel", "draw-next"]]) {
    await next(at);
    await page.click("#draw > summary");
    await page.waitForFunction(() => !document.querySelector("#draw").open);
    await page.click(`#recognize-${button}`);
    await at.told(/線と文はそのままです/);
    assert.deepEqual([await page.isVisible("#draw-paper"), await at.focused()], [true, focus], button);
  }
  const press = async (id, said) => {
    await page.focus(id);
    await page.keyboard.press("Enter");
    await at.told(said);
  };
  await press("#draw-clear", /全部消しました/);
  assert.equal(await at.focused(), "draw-undo");
  await press("#draw-undo", /全部戻しました/);
  assert.equal(await at.focused(), "draw-undo", "there is more to take back");
  for (let n = 9; n >= 0; n--) await press("#draw-undo", new RegExp(`線は ${n} 本です`));
  assert.equal(await at.focused(), "draw-read");
  await done(at);
}

try {
  await doubts();
  await leftovers();
  await corrected();
  await corrected({ width: 390, height: 844, touch: true });
  await changedWhileChecking();
  await ways();
  console.log(JSON.stringify({ drawConfirm: "ok", dist, [engine]: browser.version() }));
} finally {
  await browser.close();
  closeServer();
}
