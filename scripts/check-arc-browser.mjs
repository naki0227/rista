import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { clickText, launch, openPage, options } from "./browser-engine.mjs";
import { serveDist } from "./serve-dist.mjs";

// The texts along the rings in a browser (web/arc.mjs, web/circle.mjs; docs/adr/0017-spatial-editor.md, 2026-12-22,
// 試案). It serves a built DIST and checks, with the mouse and with a finger, that:
// - every letter of the drawings (small, nested, runes, and examples/bst.rist) stands in the band between the two
//   lines of its ring, its head outward, one after the other clockwise, and before the next anchor,
// - every statement and every ᛭ takes the press at its middle, in every circle, a pressed statement is told upright, and small letters
//   come close enough to be read,
// - in the editor the text shows on the arc while it is written, is kept only with Enter, and undo takes it back;
//   a text without room is marked and named, and spreading makes room and keeps the run,
// - a draft looks like one, and running or writing the drawing says that it is not in it,
// - a signature whose centre is covered stays in sight, and the band of a circle belongs to the circle,
// - a program is written from an empty circle, with Enter alone too: statements one after the other, a header and its circle,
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
        let before = null;
        for (const l of all) {
          count++;
          const m = l.transform.baseVal.consolidate().matrix;
          const deg = from(angle(m.e, m.f));
          const k = Math.hypot(m.a, m.b);
          const half = (parseFloat(getComputedStyle(l).fontSize) / 2) * k; // half a letter, as it is drawn
          // Fonts differ in width: two letters may share a third of one at most.
          const width = l.getComputedTextLength() * k;
          const apart = before ? Math.hypot(m.e - before.x, m.f - before.y) - (width + before.width) / 2 : 0;
          if (apart < -0.35 * 2 * half) bad(`${l.textContent} is ${-apart} into the letter before, of ${2 * half}`);
          before = { x: m.e, y: m.f, width };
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

  // hits is what the browser finds at the middle of every statement and of every ᛭, each circle brought close in turn
  // (a press on the smallest needs the zoom, as on the page), where that is not the statement or the ᛭.
  const hits = (svg) => page.$eval(svg, (root) => {
    const view = root.getAttribute("viewBox");
    root.scrollIntoView({ block: "center" });
    const wrong = [];
    let count = 0;
    for (const g of root.querySelectorAll("g.circle")) {
      const [cx, cy, r] = ["cx", "cy", "r"].map((k) => Number(g.querySelector(".ring").getAttribute(k)));
      root.setAttribute("viewBox", `${cx - 1.4 * r} ${cy - 1.4 * r} ${2.8 * r} ${2.8 * r}`);
      const at = (e, x, y) => {
        count++;
        const p = new DOMPoint(x, y).matrixTransform(e.getScreenCTM());
        const hit = document.elementFromPoint(p.x, p.y);
        if (hit !== e) wrong.push(`${g.dataset.id} ${e.parentNode.dataset.id} .${e.getAttribute("class")} at ${p.x},${p.y}: ${hit?.outerHTML.slice(0, 120)}`);
      };
      for (const e of g.querySelectorAll(":scope > g.text > .hit")) {
        const m = e.getPointAtLength(e.getTotalLength() / 2);
        at(e, m.x, m.y);
      }
      const start = g.querySelector(":scope > .start");
      at(start, Number(start.getAttribute("x")), Number(start.getAttribute("y")));
    }
    root.setAttribute("viewBox", view);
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
    const pressed = await hits("#circle-preview");
    assert.deepEqual(pressed.wrong, [], `${name} ${pack}: presses`);
    assert.ok(pressed.count > 4, `${name} ${pack}: ${pressed.count} presses`);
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
  assert.equal(await page.$$eval("#edit-canvas .draft .dashes", (all) => all.length), 1, "a draft has a dashed band");
  assert.equal(await run(), "4\ntrue", "not kept yet");
  assert.match(await text("#edit-message"), /c1-3 の下書きは入っていません/, "and the run says so");
  await page.click("#edit-to-json");
  assert.match(await text("#edit-message"), /書き出しました。図の文 c1-3 の下書きは入っていません/);
  // The Enter that ends a composition in Safari: a keydown after it, with the key code 229.
  await page.$eval("#edit-text", (e) => e.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", keyCode: 229, bubbles: true, cancelable: true })));
  assert.equal(await page.$$eval("#edit-canvas .draft", (all) => all.length), 1, "the end of a composition keeps nothing");
  await page.press("#edit-text", "Enter");
  assert.equal(await run(), "8\ntrue", "Enter keeps it");
  assert.doesNotMatch(await text("#edit-message"), /下書き/);
  assert.equal(await page.$$eval("#edit-canvas :is(.draft, .dashes)", (all) => all.length), 0);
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
  // The colour of a text without room stays while it is chosen, and is not that of the choice.
  const colours = () => page.$$eval("#edit-canvas g.text", (all) => all.map((g) => [g.dataset.id, getComputedStyle(g).fill, getComputedStyle(g.querySelector(".hit")).stroke]));
  const colourOf = async (id) => (await colours()).find(([i]) => i === id).slice(1);
  const red = await colourOf("s2");
  assert.notDeepEqual(red, await colourOf("s1"), "the colour of a text without room");
  await clickText(page, '#edit-canvas g.text[data-id="s2"]');
  assert.equal(await text("#edit-chosen"), "文 s2");
  assert.deepEqual(await colourOf("s2"), red, "while it is chosen");
  await page.click("#edit-spread");
  assert.deepEqual(await on("s2"), ["VAR big Bool = x > 3", false], "there is room");
  assert.notDeepEqual(await colourOf("s2"), red, "with room");
  await page.click("#edit-spread");
  assert.equal(await text("#edit-message"), "できません — 円 c1: 文の間は、もう広げてあります");
  assert.equal(await text("#edit-room"), "");
  assert.equal(await run(), "4\ntrue", "the same program");
  await page.click("#edit-undo");
  assert.deepEqual(await on("s2"), ["VAR big Bool = x > 3", true], "one step of undo");

  // A program from an empty circle. The press that chooses the circle is inside it, off its letters.
  await page.fill("#circle-source", JSON.stringify({ circles: [{ id: "c1", center: { x: 0, y: 0 }, radius: 100, start: { x: 0, y: -100 }, segments: [] }] }));
  await page.click("#edit-from-json");
  const press = async (id, name = `円 ${id}`) => {
    await page.$eval("#edit-canvas", (svg) => svg.scrollIntoView({ block: "center" }));
    await page.pointAt(...(await page.$eval(`#edit-canvas g.circle[data-id="${id}"] > .ring`, (e) => {
      const p = new DOMPoint(Number(e.getAttribute("cx")), Number(e.getAttribute("cy")) + 0.9 * Number(e.getAttribute("r"))).matrixTransform(e.getScreenCTM());
      return [p.x, p.y];
    })));
    assert.equal(await text("#edit-chosen"), name);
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

  // The band of c2 between its texts chooses c2, not the circle around it.
  const band = await page.$eval('#edit-canvas g.circle[data-id="c2"]', (g) => {
    g.ownerSVGElement.scrollIntoView({ block: "center" });
    const [line, outer] = g.querySelectorAll(":scope > .ring");
    const n = (e, k) => Number(e.getAttribute(k));
    const r = (n(line, "r") + n(outer, "r")) / 2;
    for (const deg of [350, 352, 348, 345, 340]) {
      const p = new DOMPoint(n(line, "cx") + r * Math.sin((deg * Math.PI) / 180), n(line, "cy") - r * Math.cos((deg * Math.PI) / 180)).matrixTransform(g.getScreenCTM());
      const hit = document.elementFromPoint(p.x, p.y);
      if (!hit?.closest("g.text") && !hit?.matches(".start, .anchor")) return [p.x, p.y];
    }
    return null;
  });
  await page.pointAt(...band);
  assert.equal(await text("#edit-chosen"), "円 c2", `a press on the band at ${band}`);

  // Enter alone writes a program from an empty circle, and never makes a function of it.
  const empty = (more) => JSON.stringify({ circles: [{ id: "c1", center: { x: 0, y: 0 }, radius: 100, start: { x: 0, y: -100 }, segments: [], ...more }] });
  await page.fill("#circle-source", empty());
  await page.click("#edit-from-json");
  await press("c1");
  for (const line of ["x := 1", "x = x + 1", "print(x)", ""]) {
    await page.fill("#edit-text", line);
    await page.press("#edit-text", "Enter");
    assert.equal(await text("#edit-chosen"), "円 c1", `after ${line}`);
  }
  assert.equal(await page.inputValue("#edit-text"), "", "ready for the next line");
  assert.equal(await run(), "2");
  // With a signature Enter could mean two things: it changes nothing and says which buttons there are.
  await page.fill("#circle-source", empty({ label: "FUNC f() Int" }));
  await page.click("#edit-from-json");
  await press("c1", "円 c1（FUNC f() Int）");
  await page.fill("#edit-text", "RETURN 1");
  await page.press("#edit-text", "Enter");
  assert.match(await text("#edit-message"), /署名があります。.*「文を足す」.*「書き換える」/);
  assert.deepEqual(await page.$$eval("#edit-canvas :is(g.text, .label)", (all) => all.map((e) => e.getAttribute("aria-label"))), ["FUNC f() Int"]);

  // A signature stays in sight, and inside its circle, wherever the circle inside it is.
  const inner = (x, radius) => ({ id: "c2", center: { x, y: 0 }, radius, start: { x, y: -radius }, segments: [] });
  for (const [x, radius, place, label] of [[60, 15, "centre", "FUNC f(n Int) Int"], [16, 25, "beside", "FUNC f(n Int) Int"], [16, 59, "over", "FUNC insert(tree Tree᛫ key Int᛫ value String) Bool"]]) {
    const d = JSON.parse(empty({ label }));
    d.circles.push(inner(x, radius));
    await page.fill("#circle-source", JSON.stringify(d));
    await page.click("#edit-from-json");
    assert.match(await text("#edit-message"), /読み込みました/);
    const [name, px, out] = await page.$eval("#edit-canvas .label", (l) => {
      const ring = l.ownerSVGElement.querySelector('g.circle[data-id="c1"] > .ring').getBoundingClientRect();
      const m = l.getScreenCTM();
      const b = l.getBBox();
      const corners = [[b.x, b.y], [b.x + b.width, b.y], [b.x, b.y + b.height], [b.x + b.width, b.y + b.height]].map(([u, v]) => new DOMPoint(u, v).matrixTransform(m));
      return [l.getAttribute("class"), 16 * m.a, Math.max(...corners.map((p) => Math.hypot(p.x - ring.x - ring.width / 2, p.y - ring.y - ring.height / 2))) / (ring.width / 2)];
    });
    assert.equal(name, `label ${place}`);
    assert.ok(px >= 4.5 && out < 1.05, `${place}: letters of ${px}px, reaching ${out} of the radius`);
    assert.equal(/円 c1 の署名は/.test(await text("#edit-room")), place !== "centre", `${place}: ${await text("#edit-room")}`);
  }

  // Two circles leave no better share of the ring: the page says what else helps.
  const on100 = (deg, r = 100) => ({ x: Math.round(r * Math.sin((deg * Math.PI) / 180)), y: Math.round(-r * Math.cos((deg * Math.PI) / 180)) });
  const full = JSON.parse(empty({ segments: [{ id: "s1", ...on100(15), text: "VAR total Int = 0" }, { id: "s2", ...on100(22), text: "x := 1" }] }));
  for (const [id, deg] of [["c2", 30], ["c3", 200]]) full.circles.push({ id, center: on100(deg, 40), radius: 30, start: { x: on100(deg, 40).x, y: on100(deg, 40).y - 30 }, segments: [] });
  await page.fill("#circle-source", JSON.stringify(full));
  await page.click("#edit-from-json");
  assert.match(await text("#edit-room"), /: s1。「文の間を広げる」で、意味を変えずに分け直せることがあります/);
  await page.click("#edit-spread");
  assert.match(await text("#edit-message"), /^できません — 円 c1: 分け直しても場所が足りません。中の円や四角形を小さくするか動かす/);

  // A statement of 100,000 letters (a file may hold more) does not make as many elements, and loses none of them.
  await page.fill("#circle-source", empty({ segments: [{ id: "s1", ...on100(90), text: "x".repeat(1e5) }] }));
  await page.click("#edit-from-json");
  const many = await page.$eval("#edit-canvas g.text", (g) => [g.querySelectorAll("text").length, [...g.querySelectorAll("text")].reduce((n, e) => n + e.textContent.length, 0)]);
  assert.ok(many[0] <= 12000 && many[1] === 1e5, `${many[0]} elements with ${many[1]} letters`);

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
