import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { clickText, drag as dragTo, launch, openPage, options } from "./browser-engine.mjs";
import { serveDist } from "./serve-dist.mjs";

// The editor screen of magic circles in a browser (docs/adr/0017-spatial-editor.md, 段階 6, 試案). It serves
// a built DIST, opens it in a browser of Playwright and checks that:
// - the drawing of the code, read into the editor, runs as 魔法陣から実行 does,
// - a single circle from the JSON field (without an ID) is read, and its statements can be rewritten and added,
//   with the run following the edit,
// - dragging a statement along its circle moves it, undo and redo (buttons and keys) go back and forth,
// - a drag or a key that would put a statement on the start marker is refused with the amount and the limit,
//   and leaves the drawing and the redo as they were,
// - keys while the button is down are ignored, so the drop never undoes them,
// - dragging a circle moves it, and dragging ᛭ turns the reading order; a failed run keeps the drawing and
//   its undo,
// - JSON of the wrong shape is refused with words; in another pack the headers and links are drawn,
// - a saved file opens only in the pack the page is in, and then runs the same, also after turning and
//   scaling, saving it again gives the same bytes, and a file of a newer version is refused; a refused save keeps the drawing,
//   its undo and the way out to the JSON field,
// - the rune buttons write ᛫ and ᚛᚜ into the field, text that looks like markup stays text, and the JSON field gets the edited drawing back,
// - a field of a STRUCT rectangle is rewritten and moved up, a field is added to the rectangle and undone, the run following each,
// - there are no page or console errors.
// Usage: node scripts/check-editor-browser.mjs [DIST] [ENGINE] [touch]   (scripts/check-browser.sh runs it with Playwright)
const { engine, touch, ...given } = options();
const dist = resolve(given.dist);
const finger = touch && engine === "chromium"; // the other engines are dragged with the mouse
const { origin, close: closeServer } = await serveDist(dist);

const browser = await launch(engine);
const failures = [];
try {
  const page = await openPage(browser, { touch, viewport: { width: 1200, height: 1400 } });
  page.on("pageerror", (error) => failures.push(`page error: ${error.message}`));
  page.on("console", (message) => message.type() === "error" && failures.push(`console: ${message.text()}`));
  await page.goto(`${origin}/`);
  await page.waitForFunction(() => /実行可能まで/.test(document.querySelector("#status").textContent));
  await page.click("#circle-editor summary");
  await page.waitForFunction(() => !document.querySelector("#edit-from-code").disabled);
  const text = (selector) => page.textContent(selector);
  const message = () => text("#edit-message");
  const present = () => page.evaluate(() => JSON.parse(document.querySelector("#circle-source").value));
  // at is the screen point of a drawing point.
  const at = (x, y) =>
    page.evaluate(([x, y]) => {
      const svg = document.querySelector("#edit-canvas");
      const p = new DOMPoint(x, y).matrixTransform(svg.getScreenCTM());
      return { x: p.x, y: p.y };
    }, [x, y]);
  const anchorOf = (id) =>
    page.evaluate((id) => {
      const a = document.querySelector(`#edit-canvas circle.anchor[data-id="${id}"]`);
      return { x: Number(a.getAttribute("cx")), y: Number(a.getAttribute("cy")) };
    }, id);
  const drag = (from, to, steps = 8) => dragTo(page, from, to, { steps, finger });
  const write = async (value, button = "#edit-set-text") => (await page.fill("#edit-text", value), page.click(button));
  const run = async () => {
    await page.click("#edit-run");
    return text("#edit-result");
  };

  // The code's drawing runs as the circle panel runs it.
  await page.click("#edit-from-code");
  assert.match(await message(), /コードの魔法陣を読み込みました/);
  assert.ok((await page.locator("#edit-canvas g.circle").count()) > 0, "the code's circles are drawn");
  const edited = await run();
  await page.click("#run-circle");
  assert.equal(edited, await text("#result"), "the editor runs the code's drawing as 魔法陣から実行 does");
  assert.ok(await page.isDisabled("#edit-undo"), "nothing to undo after a load");

  // One circle without an ID, from the JSON field (web/circle.mjs sampleCircle).
  await page.evaluate(() => (document.querySelector("#circle-program").closest("details").open = true));
  await page.click("#sample-single");
  await page.click("#edit-from-json");
  assert.match(await message(), /JSON の魔法陣を読み込みました/);
  assert.equal(await run(), "4\ntrue");
  await clickText(page, '#edit-canvas .text[data-id="s3"]');
  assert.equal(await text("#edit-chosen"), "文 s3");
  assert.equal(await page.inputValue("#edit-text"), "print(x)");
  // The rune buttons write into the field at the caret; ᚛᚜ leaves the caret between the marks.
  await page.fill("#edit-text", "print()");
  await page.evaluate(() => document.querySelector("#edit-text").setSelectionRange(6, 6));
  await page.click("#edit-insert-string");
  await page.keyboard.type("hi");
  assert.equal(await page.inputValue("#edit-text"), "print(᚛hi᚜)");
  await page.click("#edit-insert-item");
  assert.equal(await page.inputValue("#edit-text"), "print(᚛hi᛫᚜)");
  await write("print(x * 10)");
  assert.equal(await run(), "40\ntrue");
  // The widest gap of c1 is between s1 (30°) and s2 (120°): the new statement is read second.
  const ring = await page.evaluate(() => {
    const r = document.querySelector('#edit-canvas g.circle[data-id="c1"] .ring');
    return { x: Number(r.getAttribute("cx")) + Number(r.getAttribute("r")) * 0.5, y: Number(r.getAttribute("cy")) };
  });
  await page.pointAt(...Object.values(await at(ring.x, ring.y)));
  assert.equal(await text("#edit-chosen"), "円 c1");
  await write("print(1)", "#edit-add-segment");
  assert.equal(await text("#edit-chosen"), "文 c1-1", "the new statement is chosen");
  assert.equal(await run(), "1\n40\ntrue");

  // Drag s4 (300°) to 330° along the circle: one step of undo; the order stays.
  const before = await anchorOf("s4");
  const target = { x: 120 + 90 * Math.cos(((330 - 90) * Math.PI) / 180), y: 120 + 90 * Math.sin(((330 - 90) * Math.PI) / 180) };
  await drag(await at(before.x, before.y), await at(target.x, target.y));
  assert.match(await message(), /文を動かしました/);
  const moved = await anchorOf("s4");
  assert.ok(Math.hypot(moved.x - target.x, moved.y - target.y) < 1, `s4 at ${JSON.stringify(moved)}, wanted ${JSON.stringify(target)}`);
  await page.click("#edit-undo");
  assert.deepEqual(await anchorOf("s4"), before, "undo puts s4 back");
  await page.click("#edit-redo");
  assert.deepEqual(await anchorOf("s4"), moved, "redo moves it again");
  await page.click("#edit-undo");

  // Keys while the button is down are ignored (review, 2026-12-09): before, the drop undid a Ctrl+Z or a
  // Delete made during the drag. Here s4 is dragged, and Ctrl+Z and Delete come before the button is let go.
  const s3 = await anchorOf("s3");
  await page.mouse.move(...Object.values(await at(before.x, before.y)));
  await page.mouse.down();
  await page.mouse.move(...Object.values(await at(target.x, target.y)), { steps: 4 });
  await page.keyboard.press("Control+z");
  await page.keyboard.press("Delete");
  await page.mouse.up();
  assert.deepEqual(await anchorOf("s4"), moved, "the drag is kept");
  assert.deepEqual(await anchorOf("s3"), s3, "the keys did nothing");
  assert.equal(await page.locator('#edit-canvas circle.anchor[data-id="s4"]').count(), 1, "Delete did not remove s4");
  await page.click("#edit-undo");
  assert.deepEqual(await anchorOf("s4"), before, "one undo takes the drag back");
  assert.equal(await run(), "1\n40\ntrue");

  // Onto the start marker: refused with the amount, and the redo stays.
  await drag(await at(before.x, before.y), await at(120, 30), 1);
  // The angle is 0 but for the pointer's place, which WebKit gives in whole pixels: at most the angle of one.
  const refused = /できません — too close to the start marker of circle c1（角度 (\d+(?:\.\d+)?)°。4\.5° 以上あけてください）/.exec(await message());
  const pixel = (Math.atan(1 / ((await at(120, 120)).y - (await at(120, 30)).y)) * 180) / Math.PI;
  assert.ok(refused && Number(refused[1]) <= pixel, `${await message()}, at most ${pixel}°`);
  assert.deepEqual(await anchorOf("s4"), before, "a refused drag leaves s4");
  assert.ok(!(await page.isDisabled("#edit-redo")), "a refused drag keeps the redo");
  // Keys: s1 is at 30°; 5° to the left five times reaches 5°, the sixth (0°) is refused.
  await clickText(page, '#edit-canvas .text[data-id="s1"]');
  assert.equal(await page.evaluate(() => document.activeElement.id), "edit-canvas", "a press leaves the focus on the drawing");
  for (let i = 0; i < 6; i++) await page.keyboard.press("ArrowLeft");
  assert.match(await message(), /start marker of circle c1（角度 0(\.0\d)?°。4\.5° 以上あけてください）/);
  await page.keyboard.press("Control+z"); // the five accepted presses are one step
  assert.equal(await run(), "1\n40\ntrue");
  assert.ok(Math.abs((await anchorOf("s1")).x - 165) < 0.02, "Ctrl+Z undoes the five presses at once");
  await page.keyboard.press("Control+Shift+z");
  assert.ok((await anchorOf("s1")).x < 165, "Ctrl+Shift+Z redoes them");

  // Drag ᛭ from the top to the bottom: the reading starts at s3 now, before x is declared.
  await drag(await at(120, 30), await at(120, 210));
  assert.match(await message(), /᛭ を動かしました/);
  const drawn = await page.innerHTML("#edit-canvas");
  assert.match(await run(), /診断/, "the statements after the marker come first");
  // A failed run keeps the drawing and its history, so it can be fixed there (談話室, 2026-12-09).
  assert.equal(await page.innerHTML("#edit-canvas"), drawn, "a failed run keeps the drawing");
  assert.ok(!(await page.isDisabled("#edit-undo")), "a failed run keeps the undo");
  await page.click("#edit-undo");
  assert.equal(await run(), "1\n40\ntrue", "undo after a failed run fixes it");
  // Drag the circle by its ring: everything moves with it.
  const c1 = await at(ring.x, ring.y);
  await drag(c1, { x: c1.x + 40, y: c1.y + 20 });
  assert.match(await message(), /円を動かしました/);
  await page.click("#edit-to-json");
  const json = await present();
  assert.ok(json.circles[0].center.x > 120, "the circle moved right");
  assert.equal(json.circles[0].segments.length, 5);

  // Markup is text.
  await clickText(page, '#edit-canvas .text[data-id="c1-1"]');
  await write('<img src=x onerror="window.hacked=1">');
  assert.equal(await page.locator("#edit-canvas img, img[src=x]").count(), 0);
  assert.equal(await page.evaluate(() => window.hacked), undefined);
  // The JSON field runs what was written back.
  await page.click("#edit-to-json");
  await page.click("#circle-program button[type=submit]");
  assert.match(await text("#circle-result"), /診断/, "markup is not a statement");

  // JSON of the wrong shape is refused with words, not a page error.
  await page.fill("#circle-source", '{"circles": [null]}');
  await page.click("#edit-from-json");
  assert.match(await message(), /できません — each circle must be an object/);

  // In another pack, the editor draws the headers and their links as the circle panel does.
  await page.selectOption("#pack", "younger");
  await page.selectOption("#example", "fizzbuzz");
  await page.waitForFunction(() => document.querySelectorAll("#circle-preview .text.header").length === 5);
  await page.click("#edit-from-code");
  assert.equal(await page.locator("#edit-canvas .text.header").count(), 5, "headers in the editor");
  assert.equal(await page.locator("#edit-canvas line.link").count(), await page.locator("#circle-preview line.link").count(), "links");
  const fizz = await run();
  assert.match(fizz, /FizzBuzz/);
  assert.doesNotMatch(fizz, /診断/);

  // Save to a file (試案, ADR 0017 決定 2), turn, open the file again: it reads in its own pack, runs the same,
  // and saving again gives the same bytes. Then turned and scaled, saved and opened: still the same output.
  const saveFile = async () => {
    const [download] = await Promise.all([page.waitForEvent("download"), page.click("#edit-save")]);
    assert.equal(download.suggestedFilename(), "circle.ristc");
    return readFile(await download.path(), "utf8");
  };
  // openFile opens text as a file and waits for the panel to say what it did (reading a file is async).
  const openFile = async (text) => {
    await page.evaluate(() => (document.querySelector("#edit-message").textContent = ""));
    await page.setInputFiles("#edit-open", { name: "circle.ristc", mimeType: "application/json", buffer: Buffer.from(text) });
    await page.waitForFunction(() => document.querySelector("#edit-message").textContent !== "");
  };
  const saved = await saveFile();
  assert.match(saved, /"pack": "younger"/);
  await page.click("#edit-turn-right");
  await page.click("#edit-zoom-in");
  const turned = await saveFile();
  // A file opens only in the pack the page is in (ADR 0017 Q2: a different pack is an error, not an override).
  await page.selectOption("#pack", "latin");
  await openFile(saved);
  assert.match(await message(), /できません — the file is written in pack younger, but the page is in pack latin/);
  assert.equal(await run(), fizz, "a file in another pack leaves the drawing");
  await page.selectOption("#pack", "younger");
  await page.waitForFunction(() => document.querySelectorAll("#circle-preview .text.header").length === 5);
  await openFile(saved);
  assert.match(await message(), /ファイル circle\.ristc/);
  assert.match(await message(), /パック younger/);
  assert.equal(await page.locator("#edit-canvas .text.header").count(), 5, "headers of the file's pack");
  assert.equal(await run(), fizz, "the opened file runs the same");
  assert.equal(await saveFile(), saved, "saving again gives the same bytes");
  await openFile(turned);
  assert.match(await message(), /ファイル circle\.ristc/);
  assert.equal(await run(), fizz, "turned, scaled, saved and opened: the same output");
  await openFile(saved.replace('"version": 0', '"version": 9'));
  assert.match(await message(), /できません — version 9 was written by a newer Rista/);
  assert.equal(await run(), fizz, "a refused file leaves the drawing");

  // The page's pack is always a named one (談話室 #2714: file.mjs refuses "auto"): a drawing taken from the
  // code saves in every pack the page offers, and the file names that pack.
  const offered = await page.$$eval("#pack option", (os) => os.map((o) => o.value));
  assert.ok(offered.length >= 2 && !offered.includes("auto") && !offered.includes(""), `named packs: ${offered}`);
  for (const id of offered) {
    await page.selectOption("#pack", id);
    await page.click("#edit-from-code");
    assert.match(await saveFile(), new RegExp(`"pack": "${id}"`), `a drawing from the code saves in ${id}`);
  }
  await page.selectOption("#pack", "latin");

  // A refused save leaves the drawing and its history, and the JSON field still takes the drawing (談話室,
  // 2026-12-09). On a circle of radius 1, rounding to 0.01 moves b closer than 3° to a: find such a place
  // with file.mjs itself, load it from the JSON field, edit, and save.
  const { serializeCircleFile } = await import(pathToFileURL(`${dist}/editor/file.mjs`).href);
  const onUnit = (deg) => ({ x: Math.sin((deg * Math.PI) / 180), y: -Math.cos((deg * Math.PI) / 180) });
  const unit = (deg) => ({ circles: [{ id: "c", center: { x: 0, y: 0 }, radius: 1, start: { x: 0, y: -1 },
    segments: [{ id: "a", ...onUnit(30), text: "print(1)" }, { id: "b", ...onUnit(deg), text: "print(2)" }] }] });
  const near = Array.from({ length: 400 }, (_, k) => 32.9 + k * 0.001).find((deg) => {
    try {
      serializeCircleFile(unit(deg), "latin");
      return false;
    } catch (error) {
      return /rounding to 0\.01/.test(error.message);
    }
  });
  assert.ok(near, "a place that rounding changes");
  await page.fill("#circle-source", JSON.stringify(unit(near)));
  await page.click("#edit-from-json");
  await clickText(page, '#edit-canvas .text[data-id="b"]');
  await write("print(3)");
  await page.click("#edit-to-json");
  const written = await page.inputValue("#circle-source");
  const canvas = await page.innerHTML("#edit-canvas");
  let downloads = 0;
  page.on("download", () => downloads++);
  await page.click("#edit-save");
  assert.match(await message(), /できません — rounding to 0\.01/);
  assert.equal(downloads, 0, "nothing is downloaded");
  assert.equal(await page.innerHTML("#edit-canvas"), canvas, "a refused save keeps the drawing");
  assert.ok(!(await page.isDisabled("#edit-undo")), "a refused save keeps the undo");
  await page.fill("#circle-source", "");
  await page.click("#edit-to-json");
  assert.equal(await page.inputValue("#circle-source"), written, "the JSON field takes the same drawing");
  assert.equal(await run(), "1\n3");
  // A STRUCT rectangle (試案 2026-12-11): the heap orders Edge by its fields from the top down.
  await page.fill("#source", "STRUCT Edge { to Int᛬ cost Int }᛬ FUNC w(e Edge) Int { RETURN e.cost }᛬ VAR h Heap[Edge]᛬ push(h᛫ Edge(2᛫ 5))᛬ push(h᛫ Edge(1᛫ 9))᛬ print(w(top(h)))");
  await page.click("#edit-from-code");
  await clickText(page, '#edit-canvas .text[data-id="c2-1"]');
  assert.equal(await text("#edit-chosen"), "欄 c2-1（四角形 c2）");
  await write("dest Int");
  assert.equal(await run(), "9");
  await clickText(page, '#edit-canvas .text[data-id="c2-2"]');
  await page.click("#edit-field-up");
  assert.equal(await run(), "1", "cost comes first now");
  await clickText(page, '#edit-canvas g.rect[data-id="c2"] text.label'); // the label chooses the rectangle
  assert.equal(await text("#edit-chosen"), "四角形 c2（STRUCT Edge）");
  await write("w Int", "#edit-add-field");
  assert.match(await run(), /診断 — .*Edge has 3 field/);
  await page.click("#edit-undo");
  assert.equal(await run(), "1");
  assert.equal(failures.length, 0, failures.join("\n"));
  console.log(JSON.stringify({ editor: "ok", dist, [engine]: browser.version(), touch, drag: finger ? "finger" : "mouse" }));
} finally {
  await browser.close();
  await closeServer();
}
