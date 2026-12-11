import assert from "node:assert/strict";
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { createRequire } from "node:module";
import { extname, resolve, sep } from "node:path";
import { pathToFileURL } from "node:url";

// A smoke test of the page in a browser (ADR 0016, 段階 3): it serves a built DIST, opens it in
// Chromium with Playwright and checks what scripts/check-page.mjs cannot see without the DOM:
// - the 辞書 panel shows hostile data as text (the dictionary JSON is replaced in flight),
// - running, the circle tree and the run from the circle use the selected pack,
// - a refused switch keeps the text, the pack and the selector, and says why in its own line,
// - the IF/ELSE/FOR headers of the circle follow the pack,
// - examples, written in latin, load converted into the pack,
// - after a heavy run a fresh WASM instance replaces the large one, runs answer as before, and the
//   memory of the large one is freed.
// Usage: node scripts/check-page-browser.mjs [DIST]   (tools/check.sh runs it when Playwright is installed)
const dist = resolve(process.argv[2] ?? "dist");
const { chromium } = createRequire(import.meta.url)("playwright");
const packs = await import(pathToFileURL(`${dist}/packs.mjs`));
const urlCases = (await readFile(new URL("../internal/lexicon/packdata/testdata/source-urls.tsv", import.meta.url), "utf8"))
  .replace(/\n$/, "").split("\n").filter((line) => !line.startsWith("#")).map((line) => line.split("\t"));

const types = { ".html": "text/html", ".mjs": "text/javascript", ".js": "text/javascript", ".css": "text/css",
  ".json": "application/json", ".wasm": "application/wasm" };
const server = createServer(async (request, response) => {
  const path = resolve(dist, "." + decodeURIComponent(new URL(request.url, "http://x").pathname).replace(/\/$/, "/index.html"));
  try {
    if (!path.startsWith(dist + sep)) throw new Error("outside");
    const body = await readFile(path);
    response.writeHead(200, { "content-type": types[extname(path)] ?? "application/octet-stream" });
    response.end(body);
  } catch {
    response.writeHead(404).end();
  }
});
await new Promise((done) => server.listen(0, "127.0.0.1", done));
const origin = `http://127.0.0.1:${server.address().port}`;

const draftID = "younger-draft";
const hostile = '<img id="hostile" src="x" onerror="window.pwned = 1">';
const linked = "https://example.com/zoega/a.html";
let draft; // the dictionary of the draft as the page got it
let recycledBytes; // the WASM memory after the instance was replaced

// --expose-gc lets the check see that the memory of the replaced WASM instance is freed.
const browser = await chromium.launch({ args: ["--js-flags=--expose-gc"] });
const failures = [];
try {
  const page = await browser.newPage();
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
  const live = await page.evaluate(async () => {
    for (let i = 0; i < 10 && window.wasmMemories[0].deref() !== undefined; i++) {
      await new Promise((done) => setTimeout(done, 20));
      window.gc();
    }
    return window.wasmMemories.map((weak) => weak.deref() !== undefined);
  });
  assert.deepEqual(live, [false, true], "the memories of the first and the fresh instance");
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
  assert.equal(await page.isVisible("#pack-draft"), true, "the 試案 badge in the draft");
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
  await page.waitForFunction(() => document.querySelectorAll("#circle-preview text.header").length > 0, null, { timeout: 5000 })
    .catch(() => {});
  const headers = await page.$$eval("#circle-preview text.header", (texts) => texts.map((t) => t.textContent));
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
  assert.deepEqual(links, [[linked, "noopener noreferrer", "_blank"]]);
  for (const cell of await page.$$("#dictionary-table tbody tr:nth-last-child(-n+3) td")) await cell.hover();
  assert.equal(await page.evaluate(() => window.pwned), undefined);
  assert.deepEqual(failures, []);
} finally {
  await browser.close();
  server.close();
}
console.log(JSON.stringify({ browser: dist, chromium: browser.version(), sourceURLs: urlCases.length, recycledBytes }));
