import assert from "node:assert/strict";
import { resolve } from "node:path";
import { launch, options } from "./browser-engine.mjs";
import { openDraw } from "./draw-page.mjs";
import { serveDist } from "./serve-dist.mjs";
import { line, program, ring, start, word } from "./stroke-samples.mjs";

// From pen to run in a browser (web/recognize/draw.mjs; docs/adr/0020-recognition.md, 段階 3), with real pointer events:
// - a drawn circle with ᛭ and two texts is found, typed, confirmed and run; nothing drawn leaves the page; the
//   WASM is fetched by the first reading,
// - without a circle or ᛭, with a line that was not read or with a blank text nothing goes on, and it is told,
// - undo, clear, taking a line away, drawing on, and coming back from the confirmation keep what they should,
// - a stroke or a text changed while a reading is confirmed takes the reading back,
// - nothing is wider than the window, and what is pressed is 44px each way.
// scripts/check-draw-care.mjs checks late answers, resizing, fingers and the limits, check-draw-confirm.mjs the way
// to the confirmation and back, and check-draw-pen.mjs the pointers.
// Usage: node scripts/check-draw-browser.mjs [DIST] [ENGINE]   (browser-engine.mjs; scripts/check-browser.sh runs it)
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
const stain = line(450, 640, 480, 660);

async function wholeWay(how) {
  const at = await open(how);
  const { page, seen } = at;
  assert.equal(seen.fetched, 0, "nothing is fetched before the first reading");
  assert.equal(await page.isDisabled("#draw-undo"), true);
  await at.draw(...program());
  assert.equal(await at.count(), 10, "strokes on the paper");
  assert.equal(seen.fetched, 0, "drawing fetches nothing");
  const before = seen.sent.length;
  await at.read();
  assert.match(await at.status(), /文字は読み取っていません/);
  assert.equal(await at.text("#draw-title"), "円 1 個と文 2 個を見つけました");
  assert.deepEqual(await at.marks(), ["1", "1.1", "1.2"]);
  assert.deepEqual(await at.fields(), [["r1-s1", ""], ["r1-s2", ""]]);

  // Blank texts: told, and nothing goes on.
  assert.deepEqual([await at.ready(), await at.text("#draw-left")], [false, "文がまだ空です: 文 1.1、文 1.2。すべて入れるまで、先へは進めません。"]);
  await page.$eval("#draw-next", (b) => { b.disabled = false; b.click(); });
  assert.equal(await page.isVisible("#recognize-screen"), false, "a button enabled by hand does not get past the rule");
  await page.fill(at.field("r1-s1"), "x := 7 - 3");
  await page.fill(at.field("r1-s2"), "  ");
  assert.equal(await at.ready(), false, "spaces are blank");

  // Element and field: a press on the paper goes to the field, the field marks the element, Enter goes on.
  await at.show();
  const b = await at.box();
  const [[x, y]] = at.toWindow(b, word(cx, cy, r, 64, 1)[0]);
  await page.evaluate(() => addEventListener("click", (e) => (window.clicked = [e.clientX, e.clientY, e.target.id || e.target.localName]), { capture: true, once: true }));
  await page.pointAt(x, y);
  await page.waitForFunction(() => document.activeElement?.closest("li")?.dataset.id === "r1-s1", null, { timeout: 10000 })
    .catch(async (error) => { throw new Error(`the press did not go to the field: ${JSON.stringify([[x, y], b, await at.box(), await page.evaluate(() => [window.clicked, scrollY, document.activeElement.outerHTML.slice(0, 120)])])}`, { cause: error }); });
  assert.equal(await page.$eval("#draw-canvas .chosen", (e) => e.dataset.id), "r1-s1");
  assert.equal(await at.count(), 10, "the press drew nothing");
  await page.keyboard.press("Enter");
  assert.equal(await page.evaluate(() => document.activeElement.closest("li").dataset.id), "r1-s2");
  await page.fill(at.field("r1-s2"), "print()");
  await page.$eval(at.field("r1-s2"), (e) => e.setSelectionRange(6, 6));
  await page.click("#draw-insert-string");
  await page.waitForFunction((s) => document.querySelector(s).value === "print(᚛᚜)", at.field("r1-s2"));
  await page.fill(at.field("r1-s2"), "print(x)");
  await fits(at);

  // The confirmation keeps its rules: every element, then run.
  await page.click("#draw-next");
  await at.confirmTold(/残り 3 個を確かめてください/);
  assert.equal(await page.isDisabled("#recognize-run"), true);
  assert.equal(await page.locator("#recognize-canvas > .ink").count(), 1, "what was drawn lies under the drawing");
  await page.click("#recognize-ink");
  // A tap returns before the page has its click.
  await page.waitForFunction(() => !document.querySelector("#recognize-canvas > .ink"), null, { timeout: 5000 })
    .catch(async (error) => { throw new Error(`the strokes were not switched off: ${JSON.stringify(await page.$eval("#recognize-ink", (b) => [b.textContent, b.ariaPressed]))}`, { cause: error }); });
  await at.confirmAll();
  await page.click("#recognize-run");
  await page.waitForFunction(() => document.querySelector("#recognize-result").textContent !== "");
  assert.equal(await at.text("#recognize-result"), "4");

  // Nothing left the page: the WASM was all that was asked for, once, and nothing is stored.
  assert.deepEqual(seen.sent.slice(before).filter((s) => !s.endsWith("/favicon.ico")), [`GET ${origin}/rista-recognize.wasm`]);
  assert.deepEqual(await page.evaluate(async () => [localStorage.length, sessionStorage.length, document.cookie, (await indexedDB.databases?.())?.length ?? 0]), [0, 0, "", 0]);

  // Back with a text that was changed there: the strokes and the texts are here.
  await page.fill("#recognize-table tbody tr:nth-child(3) textarea", "print(x * 10)");
  await at.confirmTold(/残り/);
  await page.click("#recognize-redraw");
  await at.told(/描いた所に戻りました/);
  assert.equal(await page.isVisible("#recognize-screen"), false);
  assert.deepEqual([await at.count(), await at.fields()], [10, [["r1-s1", "x := 7 - 3"], ["r1-s2", "print(x * 10)"]]]);

  // Another text is drawn between them: theirs stay, its own is blank.
  await page.click("#draw-more");
  await at.told(/描き足せます/);
  await at.draw(...word(cx, cy, r, 150, 3));
  await at.read();
  assert.match(await at.status(), /線が同じ要素 2 個に、前に入れた文を入れました/);
  assert.deepEqual(await at.fields(), [["r1-s1", "x := 7 - 3"], ["r1-s2", ""], ["r1-s3", "print(x * 10)"]]);
  assert.equal(await at.ready(), false);
  await page.fill(at.field("r1-s2"), "x = x + 1");
  await page.click("#draw-next");
  await at.confirmTold(/残り 4 個を確かめてください/);

  // A text changed here while the reading waits to be confirmed takes it back; so does a stroke.
  await page.fill(at.field("r1-s2"), "x = x + 2");
  await at.confirmTold(/確認をやめました。何も実行していません/);
  assert.equal(await page.isVisible("#recognize-screen"), false);
  await page.click("#draw-next");
  await at.confirmTold(/残り 4 個を確かめてください/);
  await page.click("#draw-undo");
  await at.confirmTold(/描いた線が変わったので、確認をやめました/);
  assert.deepEqual([await page.isVisible("#recognize-screen"), await at.count(), await page.isVisible("#draw-tools")], [false, 12, false]);
  await done(at);
}

// fits checks what can be pressed, and that nothing goes out of the window sideways.
async function fits({ page }) {
  const got = await page.evaluate(() => {
    const width = document.documentElement.clientWidth;
    const targets = [...document.querySelectorAll("#draw :is(button, input, summary)")].filter((e) => e.getClientRects().length);
    return {
      width, scroll: document.documentElement.scrollWidth, count: targets.length, paper: document.querySelector("#draw-paper").getBoundingClientRect().toJSON(), height: innerHeight,
      bad: targets.map((e) => [e.id || e.ariaLabel || e.textContent, e.getBoundingClientRect()]).filter(([, b]) => b.width < 44 || b.height < 44 || b.left < 0 || b.right > width).map(([t, b]) => [t, b.toJSON()]),
    };
  });
  assert.ok(got.count > 10, `${got.count} targets`);
  assert.deepEqual(got.bad, []);
  assert.ok(got.scroll <= got.width, `the page is ${got.scroll} wide in ${got.width}`);
  assert.ok(got.paper.left >= 16 && got.paper.right <= got.width - 16 && got.paper.height < got.height * 0.7, `room beside the paper to scroll: ${JSON.stringify(got)}`);
}

async function failures(how) {
  const at = await open(how);
  const { page } = at;
  await at.read();
  assert.equal(await at.status(), "まだ何も描いていません。");
  // No circle.
  await at.draw(line(200, 200, 700, 260));
  await at.read();
  assert.match(await at.status(), /まだ先へは進めません/);
  assert.match((await at.notes()).join("\n"), /円が見つかりません[^]*!1 どの円や文にもならなかった線です/);
  assert.deepEqual([await at.marks(), await page.isVisible("#draw-tools")], [["!1"], false]);
  await page.click("#draw-notes button");
  await at.told(/!1 の線を消しました/);
  assert.equal(await at.count(), 0);
  await page.click("#draw-undo");
  await at.told(/消した線を戻しました。線は 1 本です/);
  await page.click("#draw-undo");
  await at.told(/最後の線を消しました。線は 0 本です/);

  // No ᛭, then ᛭ drawn on.
  await at.draw(ring(cx, cy, r), ...word(cx, cy, r, 60));
  await at.read();
  assert.match((await at.notes()).join("\n"), /円 1 に、読み始めの印 ᛭ が見つかりません/);
  assert.equal(await page.isVisible("#draw-tools"), false, "no text can be typed yet");
  // At the end of the page: the marks go with the first new line, and the page does not get shorter under the pen.
  await page.evaluate(() => scrollTo(0, document.body.scrollHeight));
  const b = await at.box();
  assert.ok(b.bottom > 40, `the paper is in the window: ${JSON.stringify(b)}`);
  await at.down([b.x + 40, b.bottom - 20]);
  await at.move([b.x + 80, b.bottom - 20]);
  await page.waitForFunction(() => document.querySelector("#draw-notes").childElementCount === 0);
  assert.deepEqual([await at.marks(), (await at.box()).y], [[], b.y]);
  await at.up();
  await page.click("#draw-undo");
  await at.told(/最後の線を消しました/);
  const [across, down] = start(cx, cy, r);
  await at.draw(across);
  await at.draw(down);
  await at.read();
  assert.deepEqual([await at.fields(), await at.notes()], [[["r1-s1", ""]], []]);
  await page.fill(at.field("r1-s1"), "print(1)");

  // A line that is not read, though the text is there.
  await page.click("#draw-more");
  await at.told(/描き足せます/);
  await at.draw(stain);
  await at.read();
  assert.deepEqual([await at.ready(), await page.isVisible("#draw-tools"), await page.locator("#draw-canvas .leftover-found").count()], [false, false, 1]);
  await page.click('#draw-notes button[aria-label="!1 の線を消す"]');
  await at.told(/!1 の線を消しました/);
  await at.read();
  assert.deepEqual([await at.fields(), await at.ready()], [[["r1-s1", "print(1)"]], true], "the typed text is still there");

  // Clear, and back; the lines of one text away, and back.
  await page.click("#draw-clear");
  await at.told(/全部消しました。「1 つ戻す」で戻せます/);
  assert.deepEqual([await at.count(), await page.isDisabled("#draw-clear"), await at.marks()], [0, true, []]);
  await page.click("#draw-undo");
  await at.told(/消した線を全部戻しました。線は 7 本です/);
  await at.read();
  assert.deepEqual(await at.fields(), [["r1-s1", "print(1)"]]);
  await page.click('#draw-rows button[aria-label="文 1.1 の線を消す"]');
  await at.told(/文 1.1 の線を消しました/);
  assert.equal(await at.count(), 3);
  await done(at);
}

try {
  await wholeWay({});
  await wholeWay({ width: 390, height: 844, touch: true });
  await failures({});
  await failures({ width: 320, height: 900, touch: true, dark: true });
  console.log(JSON.stringify({ draw: "ok", dist, [engine]: browser.version() }));
} finally {
  await browser.close();
  closeServer();
}
