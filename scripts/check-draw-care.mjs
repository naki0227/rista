import assert from "node:assert/strict";
import { resolve } from "node:path";
import { launch, options } from "./browser-engine.mjs";
import { WASM, openDraw } from "./draw-page.mjs";
import { serveDist } from "./serve-dist.mjs";
import { program, word } from "./stroke-samples.mjs";

// Drawing by hand when something goes wrong or changes (web/recognize/draw.mjs and pen.mjs; docs/adr/0020-recognition.md,
// 段階 3); scripts/check-draw-browser.mjs checks the ordinary way:
// - an answer that comes after another stroke, or while the pen is down, is not used,
// - after a resize the strokes are at their place, and the marks keep their size,
// - on a phone a finger draws and does not scroll, and beside the paper it scrolls; one finger at a time; a
//   stroke that the system stops goes, and that is told (only in Chromium, which alone has touches here),
// - a full paper, a WASM that does not come and the right button are told or do nothing.
// Usage: node scripts/check-draw-care.mjs [DIST] [ENGINE]   (browser-engine.mjs; scripts/check-browser.sh runs it)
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
const stain = [450, 640, 480, 660];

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
  await at.openPanel();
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

  // Asked for twice with the same strokes: only the last answer is shown.
  await page.click("#draw-more");
  await at.told(/描き足せます/);
  await page.evaluate(() => {
    window.titles = 0;
    new MutationObserver(() => window.titles++).observe(document.querySelector("#draw-title"), { childList: true });
    for (let i = 0; i < 2; i++) document.querySelector("#draw-read").click();
  });
  await at.told(/図の番号と見比べて/);
  await page.waitForTimeout(500);
  assert.equal(await page.evaluate(() => window.titles), 1, "times that a reading was shown");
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
  await at.told(/描き足せます/);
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
  // The finger rests before it is lifted (drag in browser-engine.mjs): else the page goes on scrolling below.
  await page.waitForTimeout(150);
  await at.move([side, b.y + 250]);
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
  await late({});
  await resized();
  if (engine === "chromium") await fingers();
  await full();
  await others();
  console.log(JSON.stringify({ drawCare: "ok", dist, fingers: engine === "chromium", [engine]: browser.version() }));
} finally {
  await browser.close();
  closeServer();
}
