import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { hasGC, launch, openPage, options } from "./browser-engine.mjs";
import { serveDist } from "./serve-dist.mjs";

// A smoke test of the page in a browser (ADR 0016, 段階 3): it serves a built DIST, opens it in
// a browser of Playwright and checks what scripts/check-page.mjs cannot see without the DOM:
// - the 辞書 panel shows hostile data as text (the dictionary JSON is replaced in flight),
// - running, the circle tree and the run from the circle use the selected pack,
// - a refused switch keeps the text, the pack and the selector, and says why in its own line,
// - the IF/ELSE/FOR headers of the circle follow the pack,
// - examples, written in latin, load converted into the pack,
// - after a heavy run a fresh WASM instance replaces the large one, runs answer as before, and the
//   memory of the large one is freed (only in Chromium, which can be asked to collect),
// - in a window 320px wide the page does not scroll sideways.
// Usage: node scripts/check-page-browser.mjs [DIST] [ENGINE] [touch]   (browser-engine.mjs; tools/check.sh runs it when Playwright is installed)
const { engine, touch, ...given } = options();
const dist = resolve(given.dist);
const packs = await import(pathToFileURL(`${dist}/packs.mjs`));
const urlCases = (await readFile(new URL("../internal/lexicon/packdata/testdata/source-urls.tsv", import.meta.url), "utf8"))
  .replace(/\n$/, "").split("\n").filter((line) => !line.startsWith("#")).map((line) => line.split("\t"));

const { origin, close: closeServer } = await serveDist(dist);

const draftID = "younger";
const hostile = '<img id="hostile" src="x" onerror="window.pwned = 1">';
const linked = "https://example.com/zoega/a.html";
let draft; // the dictionary of the draft as the page got it
let recycledBytes; // the WASM memory after the instance was replaced

const browser = await launch(engine, { gc: true });
const failures = [];
try {
  const page = await openPage(browser, { touch });
  page.on("pageerror", (error) => failures.push(`page error: ${error.message}`));
  page.on("console", (message) => message.type() === "error" && failures.push(`console: ${message.text()}`));
  page.on("dialog", (dialog) => {
    failures.push(`dialog: ${dialog.message()}`);
    dialog.dismiss();
  });
  // Hostile rows and title in the dictionary of the draft, without touching the files.
  await page.route(`**/packs/${draftID}.json`, async (route) => {
    const response = await route.fetch();
    draft = await response.json();
    draft.title_ja = `<b id="hostile-title">${draft.title_ja}</b>`;
    const row = (fields) => ({ ...Object.fromEntries(Object.keys(draft.rows[0]).map((k) => [k, "-"])), ...fields });
    draft.rows.push(
      row({ meaning: hostile, form: hostile, historical: hostile, attestation: hostile, adoption: "rejected",
        source: hostile, source_url: hostile }),
      row({ meaning: "NOTE", form: "x", attestation: "attested", adoption: "rejected", source: "javascript:alert(1)",
        source_url: "javascript:alert(1)" }),
      row({ meaning: "NOTE", form: "y", attestation: "attested", adoption: "rejected", source: linked, source_url: linked }),
    );
    await route.fulfill({ response, json: draft });
  });

  // Every WASM memory the page makes, held weakly.
  await page.addInitScript(() => {
    const instantiate = WebAssembly.instantiate;
    window.wasmMemories = [];
    WebAssembly.instantiate = async function (...args) {
      const result = await Reflect.apply(instantiate, this, args);
      const instance = result.instance ?? result;
      window.wasmMemories.push(new WeakRef(instance.exports.memory ?? instance.exports.mem));
      return result;
    };
  });
  await page.goto(`${origin}/`);
  await page.waitForFunction(() => /実行可能まで/.test(document.querySelector("#status").textContent));
  const warning = await page.textContent("#pack-note");
  assert.match(warning, /レイアウトが整え直されます/);

  // The browser's URL parser links exactly the sources that packdata.SourceURL links.
  const disagree = await page.evaluate(async (cases) => {
    const { sourceLink } = await import("./packs.mjs");
    return cases.filter(([answer, source]) => sourceLink({ source, source_url: source }) !== (answer === "link" ? source : null));
  }, urlCases);
  assert.deepEqual(disagree, [], "sourceLink in the browser and source-urls.tsv");

  const run = async () => {
    await page.click("#program button[type=submit]");
    return page.textContent("#result");
  };
  const latinText = await page.inputValue("#source");
  const latinRun = await run();
  assert.doesNotMatch(latinRun, /診断/);

  // A heavy run leaves the WASM memory large; a fresh instance replaces it after the run (ADR 0021),
  // and the next run answers as before.
  const replaced = () => page.$eval("#execution", (e) => [Number(e.dataset.wasmReplaced), Number(e.dataset.wasmMemory)]);
  await page.waitForFunction(() => document.querySelector("#execution").dataset.wasmReplaced !== undefined);
  assert.equal((await replaced())[0], 0, "an ordinary run keeps the instance");
  await page.fill("#source", "a := fill(8000000\u16eb 0)\u16ec print(len(a))");
  assert.equal(await run(), "8000000");
  await page.waitForFunction(() => document.querySelector("#execution").dataset.wasmReplaced === "1");
  const [, freshBytes] = await replaced();
  recycledBytes = freshBytes;
  assert.ok(freshBytes <= 32 << 20, `memory after the fresh instance: ${freshBytes}`);
  await page.fill("#source", latinText);
  assert.equal(await run(), latinRun, "a run after the instance was replaced");
  // Nothing keeps the replaced instance: its memory is freed (the fresh one stays).
  const live = hasGC(engine) && await page.evaluate(async () => {
    for (let i = 0; i < 10 && window.wasmMemories[0].deref() !== undefined; i++) {
      await new Promise((done) => setTimeout(done, 20));
      window.gc();
    }
    return window.wasmMemories.map((weak) => weak.deref() !== undefined);
  });
  if (hasGC(engine)) assert.deepEqual(live, [false, true], "the memories of the first and the fresh instance");
  assert.equal(await page.inputValue("#pack"), "latin");

  // A refused switch: the text, the pack and the selector stay; the warning stays too.
  await page.fill("#source", "print(");
  await page.selectOption("#pack", draftID);
  await page.waitForFunction(() => document.querySelector("#pack-status").textContent !== "");
  assert.equal(await page.inputValue("#pack"), "latin", "the selector after a refused switch");
  assert.equal(await page.inputValue("#source"), "print(");
  assert.equal(await page.isVisible("#pack-draft"), false, "no 試案 badge in latin");
  assert.match(await page.textContent("#pack-status"), /latin のままです/);
  assert.ok(await page.$eval("#pack-status", (p) => p.classList.contains("error")));
  assert.equal(await page.textContent("#pack-note"), warning, "the warning after a switch");
  // Choosing the same pack again changes nothing, the message included.
  const refusal = await page.textContent("#pack-status");
  await page.$eval("#pack", (select) => select.dispatchEvent(new Event("change")));
  assert.equal(await page.textContent("#pack-status"), refusal);

  // The pack is used to run, to draw the circle and to run the circle.
  await page.fill("#source", latinText);
  await page.selectOption("#pack", draftID);
  await page.waitForFunction(() => /変換しました/.test(document.querySelector("#pack-status").textContent));
  assert.equal(await page.inputValue("#pack"), draftID);
  assert.equal(await page.textContent("#pack-note"), warning);
  // younger is adopted (ADR 0016, 段階 4), so no pack of the build is a draft; scripts/check-page.mjs
  // tests the label of a draft.
  assert.equal(await page.isVisible("#pack-draft"), false, "no 試案 badge in the adopted younger");
  const draftText = await page.inputValue("#source");
  assert.notEqual(draftText, latinText);
  assert.ok(draftText.includes(packs.spelling(draft, "FUNC")), draftText);
  assert.equal(await run(), latinRun, "running the draft text in the draft");
  await page.waitForFunction(() => !document.querySelector("#run-circle").disabled);
  assert.doesNotMatch(await page.textContent("#circle-note"), /描けません/);
  await page.click("#run-circle");
  assert.equal(await page.textContent("#result"), latinRun, "running the circle in the draft");

  // Examples load converted, and the circle marks the headers in the draft's spellings.
  await page.selectOption("#example", "fizzbuzz");
  await page.waitForFunction(() => /FizzBuzz/.test(document.querySelector("#source").value));
  const fizzbuzz = await page.inputValue("#source");
  assert.ok(fizzbuzz.includes(packs.spelling(draft, "IF")) && !/\bIF\b/.test(fizzbuzz), fizzbuzz);
  const header = packs.headerPattern(draft);
  await page.waitForFunction(() => document.querySelectorAll("#circle-preview .text.header").length > 0, null, { timeout: 5000 })
    .catch(() => {});
  const headers = await page.$$eval("#circle-preview .text.header", (texts) => texts.map((t) => t.getAttribute("aria-label")));
  assert.equal(headers.length, 5, `headers ${JSON.stringify(headers)}`);
  for (const text of headers) assert.ok(header.test(text) && !/^(IF|ELSE|FOR)\b/.test(text), text);
  const fizzRun = await run();
  assert.match(fizzRun, /FizzBuzz/);
  assert.doesNotMatch(fizzRun, /診断/);

  // The 辞書 panel: the hostile data is text, only the https source is a link.
  await page.click("#dictionary summary");
  await page.waitForFunction((n) => document.querySelectorAll("#dictionary-table tbody tr").length === n, draft.rows.length);
  assert.equal(await page.$$eval("#dictionary img, #dictionary script, #hostile-title, #hostile", (x) => x.length), 0);
  assert.ok((await page.textContent("#dictionary-caption")).includes('<b id="hostile-title">'));
  const last = await page.$$eval("#dictionary-table tbody tr", (rows) => rows.slice(-3).map((r) => [...r.cells].map((c) => c.textContent)));
  assert.ok(last[0].filter((text) => text.includes(hostile)).length >= 4, JSON.stringify(last[0]));
  assert.ok(last[1].includes("javascript:alert(1)"));
  const links = await page.$$eval("#dictionary-table a", (as) => as.map((a) => [a.getAttribute("href"), a.rel, a.target]));
  // The adopted rows of younger link their https sources too (ADR 0016, 段階 4); the injected link comes last.
  const sources = draft.rows.slice(0, -3).filter((r) => r.source_url !== "").map((r) => [r.source_url, "noopener noreferrer", "_blank"]);
  assert.ok(sources.length > 0 && sources.every(([href]) => href.startsWith("https://")), JSON.stringify(sources));
  assert.deepEqual(links, [...sources, [linked, "noopener noreferrer", "_blank"]]);
  for (const cell of await page.$$("#dictionary-table tbody tr:nth-last-child(-n+3) td")) await cell.hover();
  assert.equal(await page.evaluate(() => window.pwned), undefined);

  // Nothing is cut off on a narrow phone: with every panel open the page does not scroll sideways at 320px.
  await page.evaluate(() => document.querySelectorAll("details").forEach((d) => (d.open = true)));
  await page.setViewportSize({ width: 320, height: 740 });
  const wide = await page.evaluate(() => [document.documentElement.scrollWidth, document.documentElement.clientWidth]);
  assert.ok(wide[0] <= wide[1], `the page is ${wide[0]}px wide in a window of ${wide[1]}px`);
  // Opening the panels may read the dictionary again: let that end before the browser is closed.
  await page.waitForLoadState("networkidle");
  await page.unrouteAll({ behavior: "wait" });
  assert.deepEqual(failures, []);
} finally {
  await browser.close();
  closeServer();
}
console.log(JSON.stringify({ browser: dist, [engine]: browser.version(), touch, memoryFreed: hasGC(engine) ? "ok" : "not checked", sourceURLs: urlCases.length, recycledBytes }));
