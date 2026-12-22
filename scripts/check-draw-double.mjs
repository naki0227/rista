import assert from "node:assert/strict";
import { resolve } from "node:path";
import { launch, options } from "./browser-engine.mjs";
import { openDraw } from "./draw-page.mjs";
import { serveDist } from "./serve-dist.mjs";
import { band, doubled, nestedBand, ring, start, word } from "./stroke-samples.mjs";

// A circle that is drawn with two lines, in a browser (web/recognize; docs/adr/0020-recognition.md, 段階 3), with real
// pointer events:
// - two lines with letters and ᛭ between them, and two such circles inside, are three circles: drawn, read, typed,
//   confirmed and run,
// - both lines are marked as the circle, a press on either means it, and the confirmation has one circle over them,
// - it is told that two lines were read as one circle; two lines that are too far apart stop, and are explained.
// Usage: node scripts/check-draw-double.mjs [DIST] [ENGINE]   (browser-engine.mjs; scripts/check-browser.sh runs it)
const { engine, ...given } = options();
const dist = resolve(given.dist);
const { origin, close: closeServer } = await serveDist(dist);
const browser = await launch(engine);
const open = (how) => openDraw({ browser, engine, origin }, how);
const done = async ({ page, seen }) => {
  assert.deepEqual(seen.failures, []);
  await page.context().close();
};
const [cx, cy, r] = [500, 500, 440];

async function wholeWay(how) {
  const at = await open(how);
  const { page } = at;
  await at.draw(...nestedBand());
  await at.read();
  assert.equal(await at.text("#draw-title"), "円 3 個と文 5 個を見つけました", `the notes: ${await at.notes()}`);
  assert.deepEqual(await at.notes(), ["円 1、円 1.2、円 1.5 は、二重の線で描いた 1 つの円と読みました。"]);
  const rings = await page.$$eval('#draw-canvas .ring-found[data-id="r1"]', (l) => l.map((e) => e.r.baseVal.value));
  assert.ok(rings.length === 2 && rings.every((n, i) => Math.abs(n - [440, 339][i]) < 5), `both lines are marked: ${rings}`);
  assert.deepEqual(await at.fields(), ["r1-s1", "r2-s1", "r1-s2", "r1-s3", "r3-s1"].map((id) => [id, ""]));

  // No name on the paper lies on another. Their size and places are read and not their boxes, which are wrong in
  // WebKit. A name is taken for 0.6 of its height a letter wide, as paper.mjs does.
  const names = await page.$$eval("#draw-canvas .found text", (l) => l.map((e) => [e.textContent, ...["x", "y", "font-size"].map((a) => Number(e.getAttribute(a)))]));
  assert.equal(names.length, 8);
  for (const [i, [a, x, y, size]] of names.entries()) for (const [b, u, v] of names.slice(i + 1)) {
    assert.ok(Math.abs(x - u) >= 0.29 * size * (a.length + b.length) || Math.abs(y - v) >= 0.85 * size, `${a} at ${[x, y]} lies on ${b} at ${[u, v]}, ${size} high`);
  }

  // A press on the inner line marks both lines. The outer circle has no field, so its item gets the focus.
  await at.show();
  const [[x, y]] = at.toWindow(await at.box(), [cx, cy + 0.77 * r]);
  await page.pointAt(x, y);
  await page.waitForFunction(() => document.querySelectorAll('#draw-canvas .ring-found.chosen[data-id="r1"]').length === 2, null, { timeout: 10000 })
    .catch(async (error) => { throw new Error(`the press at ${[x, y]} did not mean the circle: ${await page.evaluate(() => [document.activeElement.outerHTML.slice(0, 120), document.querySelector("#draw-canvas .chosen")?.outerHTML])}`, { cause: error }); });

  await at.fillAll({ "r1-s1": "IF 2 > 1", "r2-s1": "print(1)", "r1-s2": "print(2)", "r1-s3": "FOR FALSE", "r3-s1": "print(3)" });
  await page.click("#draw-next");
  await at.confirmTold(/残り 8 個を確かめてください/);
  await at.told(/に進みました/);
  assert.match(await at.text("#recognize-notes"), /1 円 r1、1\.2 円 r2、1\.5 円 r3 は、二重の線で描いた 1 つの円と読みました/);
  assert.equal(await page.locator("#recognize-canvas g.circle").count(), 3, "one circle for two lines");
  assert.equal(await page.isDisabled("#recognize-run"), true, "nothing runs before every element is confirmed");
  await at.confirmAll();
  await page.click("#recognize-run");
  await page.waitForFunction(() => document.querySelector("#recognize-result").textContent !== "");
  assert.equal(await at.text("#recognize-result"), "1\n2");
  await done(at);
}

// others: what is no second line, and what may be none.
async function others() {
  const at = await open();
  const { page } = at;
  await at.draw(ring(cx, cy, r), ring(cx, cy, 0.6 * r), ...start(cx, cy, r), ...word(cx, cy, r, 60));
  await at.read();
  const notes = await at.notes();
  assert.equal(notes.filter((t) => t.startsWith("✕")).length, 1, notes.join());
  assert.match(notes[0], /^✕ 円 1\.\d の中心が、まわりの円の中心とほとんど同じです/);
  assert.equal(await at.ready(), false);

  await page.click("#draw-clear");
  await at.told(/全部消しました/);
  await at.draw(...doubled(cx, cy, 380), ...band(cx, cy, 310, 360, 90), ...word(cx, cy, 380, 200));
  await at.read();
  assert.match((await at.notes()).join(), /内側の線は別の円かもしれません/);
  await at.fillAll({ "r1-s1": "print(1)", "r1-s2": "print(2)" });
  await page.click("#draw-next");
  await at.confirmTold(/疑いのある要素が 1 個/);
  await done(at);
}

try {
  await wholeWay();
  await wholeWay({ width: 390, height: 844, touch: true });
  await others();
  console.log(JSON.stringify({ drawDouble: "ok", dist, [engine]: browser.version() }));
} finally {
  await browser.close();
  closeServer();
}
