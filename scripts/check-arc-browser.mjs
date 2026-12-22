import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { clickText, launch, openPage, options } from "./browser-engine.mjs";
import { serveDist } from "./serve-dist.mjs";

// The texts along the rings in a browser (web/arc.mjs, web/circle.mjs; docs/adr/0017-spatial-editor.md, 2026-12-22,
// 試案). It serves a built DIST and checks, with the mouse and with a finger, that:
// - every letter of the drawings (small, nested, runes, and examples/bst.rist) stands in the band between the two
//   lines of its ring, its head outward, one after the other clockwise, and before the next anchor,
// - every statement and every ᛭ of a circle takes a press, a pressed statement is told upright, and small letters
//   come close enough to be read,
// - in the editor the text shows on the arc while it is written, is kept only with Enter, and undo takes it back;
//   a text without room is marked and named, and spreading makes room and keeps the run,
// - a program is written from an empty circle: statements one after the other, a header and its circle,
// - a saved file from before keeps its coordinates,
// - there are no page errors.
// Usage: node scripts/check-arc-browser.mjs [DIST] [ENGINE] [touch]   (scripts/check-browser.sh runs it)
const { engine, touch, ...given } = options();
const dist = resolve(given.dist);
const root = new URL("../", import.meta.url);
const { origin, close: closeServer } = await serveDist(dist);
const browser = await launch(engine);
const failures = [];
const seen = {};
try {
  const page = await openPage(browser, { touch, viewport: { width: 390, height: 844 } });
  page.on("pageerror", (error) => failures.push(`page error: ${error.message}`));
  page.on("console", (message) => message.type() === "error" && failures.push(`console: ${message.text()}`));
  await page.goto(`${origin}/`);
  await page.waitForFunction(() => /実行可能まで/.test(document.querySelector("#status").textContent));
  const text = (selector) => page.textContent(selector);

  // letters measures the drawing in svg, in the units of the drawing: what is wrong, and how many letters there are.
  const letters = (svg) => page.$eval(svg, (root) => {
    const wrong = [];
    let count = 0;
    for (const g of root.querySelectorAll("g.circle")) {
      const [line, outer] = g.querySelectorAll(":scope > .ring");
      const n = (e, k) => Number(e.getAttribute(k));
      const [cx, cy, r, far] = [n(line, "cx"), n(line, "cy"), n(line, "r"), n(outer, "r")];
      const angle = (x, y) => (Math.atan2(x - cx, cy - y) * 180) / Math.PI;
      const start = g.querySelector(".start");
      const at = angle(...["x", "y"].map((k) => n(start, k) * (start.transform.baseVal.consolidate()?.matrix.a ?? 1)));
      const from = (deg) => (((deg - at) % 360) + 360) % 360;
      const anchors = [...g.querySelectorAll(":scope > .anchor")].map((a) => from(angle(n(a, "cx"), n(a, "cy")))).sort((a, b) => a - b);
      for (const s of g.querySelectorAll(":scope > g.text")) {
        const a = [...g.querySelectorAll(":scope > .anchor")].find((e) => e.dataset.id === s.dataset.id);
        const mine = from(angle(n(a, "cx"), n(a, "cy")));
        const next = anchors.find((x) => x > mine + 1e-6) ?? 360;
        const all = [...s.querySelectorAll("text")];
        const said = all.map((l) => l.textContent).join("");
        const bad = (what) => wrong.push(`${g.dataset.id} ${s.dataset.id} ${s.getAttribute("aria-label")}: ${what}`);
        if (said !== s.getAttribute("aria-label").replace(/\s/g, "")) bad(`the letters are ${said}`);
        if (s.querySelector("title").textContent !== s.getAttribute("aria-label")) bad("the tooltip is another text");
        let last = mine;
        for (const l of all) {
          count++;
          const m = l.transform.baseVal.consolidate().matrix;
          const deg = from(angle(m.e, m.f));
          const half = 8 * Math.hypot(m.a, m.b); // half a letter
          const d = Math.hypot(m.e - cx, m.f - cy);
          if (!(deg > last && deg < next)) bad(`${l.textContent} is at ${deg}°, after ${last}° and before ${next}°`);
          if (d - half < r || d + half > far) bad(`${l.textContent} is at ${d} ± ${half}, the band from ${r} to ${far}`);
          // The up of the letter is (b, -a)/k in the drawing: it points away from the centre.
          const up = (m.b * (m.e - cx) - m.a * (m.f - cy)) / (Math.hypot(m.a, m.b) * d);
          if (up < 0.999) bad(`${l.textContent} is turned by ${(Math.acos(up) * 180) / Math.PI}° from outward`);
          last = deg;
        }
        const box = s.getBBox();
        if (all.length && !(box.width > 0 && box.height > 0)) bad(`its box is ${box.width} × ${box.height}`);
      }
    }
    return { count, wrong: wrong.slice(0, 5) };
  });

  const bst = await readFile(new URL("examples/bst.rist", root), "utf8");
  for (const [name, pack, code] of [["hello", "latin"], ["fizzbuzz", "latin"], ["fizzbuzz", "younger"], ["classes", "younger"], ["bst", "latin", bst]]) {
    await page.selectOption("#pack", "latin");
    if (code) await page.fill("#source", code);
    else await page.selectOption("#example", name);
    if (pack !== "latin") await page.selectOption("#pack", pack);
    const want = code ? /^円 26 個/ : /^円 \d+ 個/;
    await page.waitForFunction((p) => new RegExp(p).test(document.querySelector("#circle-note").textContent), want.source);
    const got = await letters("#circle-preview");
    assert.deepEqual(got.wrong, [], `${name} ${pack}`);
    assert.ok(got.count > 20, `${name} ${pack}: ${got.count} letters`);
    seen[`${name} ${pack}`] = got.count;
  }

  // bst.rist is shown: a statement of the outermost ring is told upright and comes close.
  const size = () => page.$eval('#circle-preview g.text[data-id="c1-5"] text', (l) => 16 * Math.hypot(l.getScreenCTM().a, l.getScreenCTM().b));
  const small = await size();
  await clickText(page, '#circle-preview g.text[data-id="c1-5"]');
  assert.equal(await text("#circle-note"), "文: n := readInt()");
  const close = await size();
  assert.ok(small < 11 && close > 11, `letters of ${small}px came to ${close}px`);
  await page.click("#zoom-out");
  assert.match(await text("#circle-note"), /^円 26 個/, "the note is what it was");
  assert.ok(Math.abs((await size()) - small) < 0.01, `all again: ${await size()}px, before ${small}px`);

  // The editor.
  await page.selectOption("#example", "basic");
  await page.evaluate(() => { document.querySelector("#circle-editor").open = true; document.querySelector("#circle-program").closest("details").open = true; });
  await page.waitForFunction(() => !document.querySelector("#edit-from-code").disabled);
  await page.waitForFunction(() => /^円 1 個、文 4 個/.test(document.querySelector("#circle-note").textContent));
  await page.click("#edit-from-code");
  const run = async () => (await page.click("#edit-run"), text("#edit-result"));
  const on = (id) => page.$eval(`#edit-canvas g.text[data-id="${id}"]`, (g) => [g.getAttribute("aria-label"), g.classList.contains("tight")]);
  assert.equal(await run(), "4\ntrue");
  await clickText(page, '#edit-canvas g.text[data-id="c1-3"]');
  assert.equal(await text("#edit-chosen"), "文 c1-3");
  await page.fill("#edit-text", "print(x * 2)");
  assert.deepEqual(await on("c1-3"), ["print(x * 2)", false], "on the arc at once");
  assert.match(await text("#edit-message"), /下書き/);
  assert.equal(await run(), "4\ntrue", "not kept yet");
  await page.press("#edit-text", "Enter");
  assert.equal(await run(), "8\ntrue", "Enter keeps it");
  await page.click("#edit-undo");
  assert.equal(await run(), "4\ntrue");
  assert.deepEqual(await on("c1-3"), ["print(x)", false]);

  // Four statements close together: the long one has no room, says so, and spreading makes it.
  await page.click("#sample-single");
  const crowded = JSON.parse(await page.inputValue("#circle-source"));
  const place = (deg) => ({ x: 120 + 90 * Math.sin((deg * Math.PI) / 180), y: 120 - 90 * Math.cos((deg * Math.PI) / 180) });
  [30, 60, 72, 84].forEach((deg, i) => Object.assign(crowded.segments[i], place(deg)));
  await page.fill("#circle-source", JSON.stringify(crowded));
  await page.click("#edit-from-json");
  assert.deepEqual(await on("s2"), ["VAR big Bool = x > 3", true], "marked");
  assert.match(await text("#edit-room"), /^次の文までの隙間が足りず.*: s2/);
  assert.deepEqual((await letters("#edit-canvas")).wrong, [], "nothing overlaps");
  await page.click("#edit-spread");
  assert.deepEqual(await on("s2"), ["VAR big Bool = x > 3", false], "there is room");
  assert.equal(await text("#edit-room"), "");
  assert.equal(await run(), "4\ntrue", "the same program");
  await page.click("#edit-undo");
  assert.deepEqual(await on("s2"), ["VAR big Bool = x > 3", true], "one step of undo");

  // A program from an empty circle. The press that chooses the circle is inside it, off its letters.
  await page.fill("#circle-source", JSON.stringify({ circles: [{ id: "c1", center: { x: 0, y: 0 }, radius: 100, start: { x: 0, y: -100 }, segments: [] }] }));
  await page.click("#edit-from-json");
  const press = async (id) => {
    await page.$eval("#edit-canvas", (svg) => svg.scrollIntoView({ block: "center" }));
    await page.pointAt(...(await page.$eval(`#edit-canvas g.circle[data-id="${id}"] > .ring`, (e) => {
      const p = new DOMPoint(Number(e.getAttribute("cx")), Number(e.getAttribute("cy")) + 0.9 * Number(e.getAttribute("r"))).matrixTransform(e.getScreenCTM());
      return [p.x, p.y];
    })));
    assert.equal(await text("#edit-chosen"), `円 ${id}`);
  };
  const add = async (line) => (await page.fill("#edit-text", line), await page.click("#edit-add-segment"));
  await press("c1");
  for (const line of ["VAR i Int", "FOR i < 3", "print(᚛ᛖᚾᛞ᚜)"]) await add(line);
  assert.equal(await text("#edit-room"), "");
  // The circle of FOR goes right after it.
  await clickText(page, '#edit-canvas g.text[data-id="c1-2"]');
  await page.click("#edit-add-child");
  assert.equal(await text("#edit-chosen"), "円 c2");
  await press("c2");
  for (const line of ["print(i)", "i = i + 1"]) await add(line);
  assert.deepEqual((await letters("#edit-canvas")).wrong, []);
  assert.equal(await run(), "0\n1\n2\nᛖᚾᛞ");

  // A file saved before: the same numbers come back.
  const old = JSON.parse(await readFile(new URL("internal/circlefile/testdata/ok/fizzbuzz-turned.ristc", root), "utf8"));
  await page.setInputFiles("#edit-open", { name: "old.ristc", mimeType: "application/json", buffer: Buffer.from(JSON.stringify(old)) });
  await page.waitForFunction(() => /ファイル old\.ristc/.test(document.querySelector("#edit-message").textContent));
  await page.click("#edit-to-json");
  assert.deepEqual(JSON.parse(await page.inputValue("#circle-source")).circles, old.circles, "its coordinates");
  assert.deepEqual((await letters("#edit-canvas")).wrong, [], "an old drawing");
  assert.match(await run(), /FizzBuzz/);
  assert.deepEqual(failures, []);
} finally {
  await browser.close();
  await closeServer();
}
console.log(JSON.stringify({ arc: "ok", dist: given.dist, [engine]: browser.version(), touch, letters: seen }));
