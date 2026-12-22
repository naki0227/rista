import assert from "node:assert/strict";
import { resolve } from "node:path";
import { launch, options } from "./browser-engine.mjs";
import { WASM, openDraw } from "./draw-page.mjs";
import { serveDist } from "./serve-dist.mjs";
import { line, program, ring, start, word } from "./stroke-samples.mjs";

// From pen to run in a browser (web/recognize/draw.mjs; docs/adr/0020-recognition.md, 段階 3), with real pointer events:
// - a drawn circle with ᛭ and two texts is found, typed, confirmed and run; nothing drawn leaves the page; the
//   WASM is fetched by the first reading,
// - without a circle or ᛭, with a line that was not read or with a blank text nothing goes on, and it is told,
// - undo, clear, taking a line away, drawing on, and coming back from the confirmation keep what they should,
// - an answer that comes after another stroke, a second press or a clear is not used; a stroke or a text
//   changed while a reading is confirmed takes the reading back,
// - after a resize the strokes are at their place; on a phone a finger draws and does not scroll, beside the paper
//   it scrolls; one finger at a time; nothing is wider than the window, and what is pressed is 44px each way.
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
  assert.deepEqual([await at.ready(), await at.text("#draw-left")], [false, "文がまだ空です: 文 r1-s1、文 r1-s2。すべて入れるまで、先へは進めません。"]);
  await page.$eval("#draw-next", (b) => { b.disabled = false; b.click(); });
  assert.equal(await page.isVisible("#recognize-screen"), false, "a button enabled by hand does not get past the rule");
  await page.fill(at.field("r1-s1"), "x := 7 - 3");
  await page.fill(at.field("r1-s2"), "  ");
  assert.equal(await at.ready(), false, "spaces are blank");

  // Element and field: a press on the paper goes to the field, the field marks the element, Enter goes on.
  await at.show();
  const b = await at.box();
  const [[x, y]] = at.toWindow(b, word(cx, cy, r, 64, 1)[0]);
  await page.pointAt(x, y);
  await page.waitForFunction(() => document.activeElement?.closest("li")?.dataset.id === "r1-s1");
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
  assert.equal(await page.locator("#recognize-canvas > .ink").count(), 0);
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
  assert.match((await at.notes()).join("\n"), /円 r1 に、読み始めの印 ᛭ が見つかりません/);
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
  await page.click('#draw-rows button[aria-label="文 r1-s1 の線を消す"]');
  await at.told(/文 r1-s1 の線を消しました/);
  assert.equal(await at.count(), 3);
  await done(at);
}

// late holds the WASM back, so that the answer comes after what happens meanwhile.
async function late(how) {
  let release;
  let held = new Promise((go) => (release = go));
  const at = await open({ ...how, prepare: (page) => page.route(WASM, async (route) => (await held, route.continue())) });
  const { page } = at;
  await at.draw(...program());
  await page.click("#draw-read");
  await at.told(/読み取っています/);
  await at.draw(...word(cx, cy, r, 150, 2));
  release();
  await at.told(/読み取っている間に線が変わったので、その読み取りは使いません/);
  assert.deepEqual([await at.count(), await at.marks(), await page.isVisible("#draw-tools")], [12, [], false]);

  // Again, with the pen still down when the answer comes, and the reading asked for twice.
  await page.reload();
  await page.waitForFunction(() => !document.querySelector("#draw-read").disabled);
  await page.click("#draw summary");
  assert.equal(await at.count(), 0, "nothing was stored");
  held = new Promise((go) => (release = go));
  await at.draw(...program());
  await page.click("#draw-read");
  await at.told(/読み取っています/);
  await page.click("#draw-read");
  await at.show();
  const [from, to] = at.toWindow(await at.box(), stain);
  await at.down(from);
  await at.move(to);
  release();
  await at.told(/読み取っている間に線が変わった/);
  await at.up();
  await page.waitForFunction(() => document.querySelectorAll("#draw-canvas > .ink:first-child path").length === 11);
  await page.click("#draw-undo");
  await at.told(/線は 10 本です/);
  await at.read();
  assert.deepEqual(await at.fields(), [["r1-s1", ""], ["r1-s2", ""]], "read again");
  await done(at);
}

async function resized() {
  const at = await open({ width: 1200, height: 900 });
  const { page } = at;
  await at.draw(...program());
  await at.read();
  await page.fill(at.field("r1-s1"), "x := 1");
  // relative says where the first stroke and a mark are, as parts of the paper.
  const relative = () => page.evaluate(() => {
    const paper = document.querySelector("#draw-paper").getBoundingClientRect();
    return ["#draw-canvas > .ink path", "#draw-canvas .found .ring-found"].map((s) => {
      const e = document.querySelector(s);
      const [b, m] = [e.getBBox(), e.getScreenCTM()];
      return [(b.x * m.a + m.e - paper.x) / paper.width, (b.y * m.d + m.f - paper.y) / paper.height, (b.width * m.a) / paper.width];
    });
  });
  const wide = await relative();
  const before = await at.box();
  for (const size of [{ width: 390, height: 844 }, { width: 320, height: 640 }, { width: 700, height: 320 }]) {
    await page.setViewportSize(size);
    await page.waitForFunction((w) => innerWidth === w, size.width);
    const [now, box] = [await relative(), await at.box()];
    assert.ok(box.width < before.width, `the paper is ${box.width} wide, before ${before.width}`);
    now.flat().forEach((v, i) => assert.ok(Math.abs(v - wide.flat()[i]) < 0.005, `${JSON.stringify(size)}: ${JSON.stringify([now, wide])}`));
    await page.waitForFunction(() => {
      const text = document.querySelector("#draw-canvas .found text");
      const px = parseFloat(text.getAttribute("font-size")) * text.getScreenCTM().a;
      return px > 13 && px < 15; // the marks keep their size
    });
  }
  // Drawing goes on at the place that is seen.
  await page.click("#draw-more");
  await at.draw(...word(cx, cy, r, 150, 3));
  await at.read();
  assert.deepEqual(await at.fields(), [["r1-s1", "x := 1"], ["r1-s2", ""], ["r1-s3", ""]]);
  await done(at);
}

// fingers needs touches, which only Chromium can make here.
async function fingers() {
  const at = await open({ width: 390, height: 844, touch: true });
  const { page } = at;
  const scrolled = () => page.evaluate(() => scrollY);
  await at.show();
  const b = await at.box();
  const middle = b.x + b.width / 2;
  const from = await scrolled();
  await at.down([middle, b.y + b.height - 20]);
  for (let i = 1; i <= 10; i++) await at.move([middle, b.y + b.height - 20 - i * 20]);
  await at.up();
  assert.deepEqual([await at.count(), await scrolled()], [1, from], "a finger on the paper draws and does not scroll");
  // Beside the paper, at the same height, the page scrolls.
  const side = b.x / 2;
  await at.down([side, b.y + 50]);
  for (let i = 1; i <= 10; i++) await at.move([side, b.y + 50 + i * 20]);
  await at.up();
  await page.waitForFunction((y) => scrollY < y - 100, from, { timeout: 5000 })
    .catch(async (error) => { throw new Error(`beside the paper the page went from ${from} to ${await scrolled()}`, { cause: error }); });
  assert.equal(await at.count(), 1);

  // A second finger draws nothing, and the first goes on.
  await at.show();
  const p = await at.box();
  const [x, y] = [p.x + 60, p.y + 60];
  await at.send("touchStart", [[x, y]]);
  await at.send("touchMove", [[x + 40, y]]);
  await at.send("touchStart", [[x + 40, y], [x + 100, y + 150]]);
  assert.equal(await at.status(), "", "the second finger is not told anything");
  await at.send("touchMove", [[x + 80, y], [x + 150, y + 190]]);
  await at.send("touchEnd", []);
  assert.equal(await at.count(), 2, "one stroke of two fingers");
  const last = await page.$eval("#draw-canvas > .ink:first-child path:last-child", (e) => { const q = e.getBBox(); return [q.width, q.height]; });
  assert.ok(last[1] < 1 && last[0] > 150, `the stroke is that of the first finger: ${last}`);

  // The system takes the finger away: the line goes, and that is told.
  await at.send("touchStart", [[x, y + 40]]);
  await at.send("touchMove", [[x + 90, y + 40]]);
  await at.finger.send("Input.dispatchTouchEvent", { type: "touchCancel", touchPoints: [] });
  await at.told(/途中で止められたので、その線は消しました/);
  assert.deepEqual([await at.count(), await page.locator("#draw-canvas path").count()], [2, 2]);
  await done(at);
}

// limits: the page of a paper that takes 11 strokes. The panel tells when it is full and what to do.
async function full() {
  const at = await open({ prepare: (page) => page.route("**/recognize/strokes.mjs", async (route) => {
    const body = await (await route.fetch()).text();
    assert.ok(body.includes("MAX_STROKES = 4000;"));
    await route.fulfill({ contentType: "text/javascript", body: body.replace("MAX_STROKES = 4000;", "MAX_STROKES = 11;") });
  }) });
  await at.draw(...program(), stain, stain);
  await at.told(/これ以上は描けません（線 11 本/);
  assert.equal(await at.count(), 11);
  await at.page.click("#draw-undo");
  await at.told(/線は 10 本です/);
  await at.read();
  assert.equal((await at.fields()).length, 2);
  await done(at);
}

// others: the WASM does not come, the right button, and the ways for those who cannot draw.
async function others() {
  const at = await open({ prepare: (page) => page.route(WASM, (route) => route.abort()) });
  const { page } = at;
  await at.draw(...program());
  await at.show();
  const b = await at.box();
  await page.mouse.click(b.x + 50, b.y + 50, { button: "right" });
  assert.equal(await at.count(), 10, "the right button draws nothing");
  await at.read();
  assert.match(await at.status(), /WASM を使えません — .*線はそのままです。もう一度押すと/);
  await page.unroute(WASM);
  await at.read();
  assert.equal((await at.fields()).length, 2, "pressing again tries again");
  for (const id of ["circle-editor", "recognize"]) {
    await page.focus(`[data-open="${id}"]`);
    await page.keyboard.press("Enter");
    assert.deepEqual(await page.evaluate((i) => [document.getElementById(i).open, document.activeElement.parentElement.id], id), [true, id]);
  }
  assert.deepEqual(at.seen.failures.filter((f) => f.startsWith("page error")), []);
  await page.context().close();
}

try {
  await wholeWay({});
  await wholeWay({ width: 390, height: 844, touch: true });
  await failures({});
  await failures({ width: 320, height: 900, touch: true, dark: true });
  await late({});
  await resized();
  if (engine === "chromium") await fingers();
  await full();
  await others();
  console.log(JSON.stringify({ draw: "ok", dist, fingers: engine === "chromium", [engine]: browser.version() }));
} finally {
  await browser.close();
  closeServer();
}
