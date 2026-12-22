import assert from "node:assert/strict";
import { resolve } from "node:path";
import { hasGC, launch, openPage, options } from "./browser-engine.mjs";
import { serveDist } from "./serve-dist.mjs";

// The ステップ実行 panel in a browser (docs/adr/0018-step-debugger.md, 段階 3). It serves a built DIST,
// opens it in a browser of Playwright and checks that:
// - the page fetches rista-debug.wasm only when a session starts, and once for all sessions,
// - a session of the code stops before the first statement, steps, shows the position, the calls and
//   the variables (fact of the example functions, recursively), and 続ける ends with the output of 実行,
// - a session of the magic circle marks the current segment of the drawing, the mark moves as it steps,
//   and its output equals 魔法陣から実行,
// - 続ける can be paused, and 止める ends the session, takes the mark off and frees the debug instance's
//   memory (the page's own instance stays; only in Chromium, which can be asked to collect),
// - 一時停止 and 続ける at once leave one loop of CHUNK steps a frame,
// - ステップオーバー and ステップアウト (段階 4) run CHUNK steps a frame, can be paused and finished by the same
//   button, step out of one call of a recursion, run to the end at the top level, and can be stopped,
// - drawing the JSON of 魔法陣データ stops a session of the circle (not one of the code),
// - a change of the code, the input, the pack or the example stops the session, a syntax error is
//   shown, and the page still runs as before,
// - there are no page or console errors.
// Usage: node scripts/check-debug-browser.mjs [DIST] [ENGINE] [touch]   (scripts/check-browser.sh runs it with Playwright)
const { engine, touch, ...given } = options();
const dist = resolve(given.dist);
const { origin, close: closeServer } = await serveDist(dist);

const browser = await launch(engine, { gc: true });
const failures = [];
const seen = {};
try {
  const page = await openPage(browser, { touch });
  page.on("pageerror", (error) => failures.push(`page error: ${error.message}`));
  page.on("console", (message) => message.type() === "error" && failures.push(`console: ${message.text()}`));
  let debugFetches = 0;
  page.on("request", (request) => new URL(request.url()).pathname === "/rista-debug.wasm" && debugFetches++);
  // Every WASM memory the page makes, held weakly, in the order made.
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
  await page.waitForFunction(() => !document.querySelector("#debug-start").disabled);
  assert.equal(debugFetches, 0, "rista-debug.wasm before any session");
  for (const id of ["#debug-step", "#debug-continue", "#debug-over", "#debug-out", "#debug-stop"]) assert.ok(await page.isDisabled(id), id);

  const text = (selector) => page.textContent(selector);
  const status = () => text("#debug-status");
  const waitStatus = (pattern) =>
    page.waitForFunction((source) => new RegExp(source).test(document.querySelector("#debug-status").textContent), pattern.source);
  const run = async (button) => {
    await page.click(button);
    return text("#result");
  };
  const marked = () => page.$$eval("#circle-preview .current", (es) => es.map((e) => `${e.tagName}:${e.dataset.id}`));
  const debugOutput = async () => (await text("#debug-output")).replace(/\n$/, "");

  // The code: the example with recursive calls.
  await page.selectOption("#example", "functions");
  const want = await run("#program button[type=submit]");
  assert.doesNotMatch(want, /診断/);
  await page.click("#debug-start");
  await waitStatus(/最初の文の前で止まっています/);
  assert.equal(debugFetches, 1, "rista-debug.wasm when a session starts");
  assert.match(await text("#debug-pos"), /^行 \d+・列 \d+ 「.+」$/);
  assert.equal(await text("#debug-steps"), "0");
  let deepest = 0;
  const positions = new Set([await text("#debug-pos")]);
  for (let i = 1; i <= 12; i++) {
    await page.click("#debug-step");
    assert.equal(await text("#debug-steps"), String(i));
    positions.add(await text("#debug-pos"));
    const frames = await page.$$eval("#debug-frames > li.frame", (lis) => lis.map((li) => li.querySelector("strong").textContent));
    assert.equal(frames.at(-1), "最上位", JSON.stringify(frames));
    deepest = Math.max(deepest, frames.filter((f) => f === "fact").length);
  }
  assert.ok(deepest >= 2, `fact calls seen: ${deepest}`);
  assert.ok(positions.size >= 3, `positions: ${[...positions]}`);
  const vars = await page.$$eval("#debug-frames li.frame:first-child tr", (rows) => rows.map((r) => [...r.cells].map((c) => c.textContent)));
  assert.deepEqual(vars.map((v) => v.slice(0, 2)), [["n", "Int"]], JSON.stringify(vars));
  assert.equal(await page.$$eval("#circle-preview .current", (es) => es.length), 0, "no mark for a session of the code");
  await page.click("#debug-continue");
  await waitStatus(/^終わりました/);
  assert.equal(await debugOutput(), want, "the output of the session and of 実行");
  assert.equal(await text("#debug-pos"), "—");
  assert.equal(await page.$$eval("#debug-frames li", (lis) => lis.length), 0);
  assert.ok(await page.isDisabled("#debug-step"));

  // The magic circle: the mark moves from segment to segment.
  await page.selectOption("#example", "control");
  await page.waitForFunction(() => !document.querySelector("#run-circle").disabled);
  const wantCircle = await run("#run-circle");
  await page.selectOption("#debug-target", "circle");
  await page.click("#debug-start");
  await waitStatus(/最初の文の前で止まっています/);
  assert.equal(debugFetches, 1, "one fetch for all sessions");
  const marks = [];
  for (let i = 0; i < 8; i++) {
    const now = await marked();
    const id = now[0]?.split(":")[1];
    assert.deepEqual(now.sort(), [`circle:${id}`, `text:${id}`], `step ${i}: ${JSON.stringify(now)}`);
    assert.match(await text("#debug-pos"), new RegExp(`^区切り ${id}（\\d+:\\d+） 「.+」$`));
    marks.push(id);
    await page.click("#debug-step");
  }
  assert.ok(new Set(marks).size >= 3, `marks: ${marks}`);
  seen.marks = marks;
  await page.click("#debug-continue");
  await waitStatus(/^終わりました/);
  assert.equal(await debugOutput(), wantCircle, "the output of the circle's session and of 魔法陣から実行");
  assert.deepEqual(await marked(), [], "no mark after the end");

  // Drawing the JSON of 魔法陣データ over the preview stops a session of the circle, not one of the code.
  await page.click("details:has(#circle-program) > summary");
  for (const [target, stops] of [["circle", true], ["source", false]]) {
    await page.selectOption("#debug-target", target);
    await page.click("#debug-start");
    await waitStatus(/最初の文の前で止まっています/);
    await page.click("#debug-step");
    await page.click("#circle-program button[type=submit]");
    await page.waitForFunction(() => document.querySelector("#circle-result").textContent !== "");
    if (stops) {
      await waitStatus(/^魔法陣データを表示したので止めました$/);
      assert.ok(await page.isDisabled("#debug-step"), "1歩 after the JSON is drawn");
      assert.deepEqual(await marked(), [], "no mark on the JSON's drawing");
    } else {
      assert.match(await status(), /^止まっています（1 歩）$/);
      await page.click("#debug-stop");
    }
  }
  await page.selectOption("#example", "control"); // the preview shows the code again
  await page.selectOption("#debug-target", "source");

  // 続ける on a long loop: pause, then stop.
  await page.selectOption("#debug-target", "source");
  await page.fill("#source", "VAR i Int᛬ FOR i < 100000000 { i = i + 1 }");
  await page.click("#debug-start");
  await waitStatus(/最初の文の前で止まっています/);
  await page.click("#debug-continue");
  await page.waitForFunction(() => Number(document.querySelector("#debug-steps").textContent) >= 30000);
  assert.equal(await text("#debug-continue"), "一時停止");
  assert.match(await status(), /^実行中/);
  await page.click("#debug-continue");
  await waitStatus(/^止まっています/);
  const pausedAt = await text("#debug-steps");
  await page.waitForTimeout(100);
  assert.equal(await text("#debug-steps"), pausedAt, "no steps after a pause");
  assert.equal(await text("#debug-continue"), "続ける");
  assert.match(await text("#debug-frames"), /i\s*Int/);
  await page.click("#debug-continue");
  await page.waitForFunction((n) => Number(document.querySelector("#debug-steps").textContent) > n, Number(pausedAt));
  // 一時停止 and 続ける in one task: still one loop, CHUNK (10,000) steps a frame at most.
  const perFrame = await page.evaluate(async () => {
    const button = document.querySelector("#debug-continue");
    button.click();
    button.click();
    const frame = () => new Promise((done) => requestAnimationFrame(done));
    const steps = () => Number(document.querySelector("#debug-steps").textContent);
    await frame();
    const deltas = [];
    for (let i = 0, last = steps(); i < 6; i++, last = steps()) {
      await frame();
      deltas.push(steps() - last);
    }
    return deltas;
  });
  assert.ok(perFrame.every((d) => d <= 10_000) && perFrame.some((d) => d > 0), `steps a frame: ${perFrame}`);
  assert.equal(await text("#debug-continue"), "一時停止");
  await page.click("#debug-stop");
  await waitStatus(/^止めました$/);
  const stoppedAt = await text("#debug-steps");
  await page.waitForTimeout(100);
  assert.equal(await text("#debug-steps"), stoppedAt, "no steps after stop");
  for (const id of ["#debug-step", "#debug-continue", "#debug-stop"]) assert.ok(await page.isDisabled(id), `${id} after stop`);
  assert.equal(await text("#debug-pos"), "—");

  // Every debug instance is freed; the page's first instance stays (no heavy run replaced it).
  const live = hasGC(engine) && await page.evaluate(async () => {
    const alive = () => window.wasmMemories.map((weak) => weak.deref() !== undefined);
    for (let i = 0; i < 20 && alive().slice(1).some(Boolean); i++) {
      await new Promise((done) => setTimeout(done, 20));
      window.gc();
    }
    return alive();
  });
  if (hasGC(engine)) assert.deepEqual(live, [true, false, false, false, false, false], "the memories of the page's instance and of the five sessions");

  // ステップオーバー and ステップアウト (段階 4) on a recursion 30,000 deep: CHUNK steps a frame at most,
  // 一時停止 keeps the step over, which the same button finishes, and step out at the top level ends.
  const steps = async () => Number(await text("#debug-steps"));
  const calls = () => page.$$eval("#debug-frames strong", (es) => es.filter((e) => e.textContent === "r").length);
  await page.fill("#source", "FUNC r(n Int) Int {\nIF n == 0 { RETURN 0 }\ny := r(n - 1)᛬\nRETURN y + 1\n}\nx := r(30000)᛬\nprint(x)");
  const restart = async () => {
    await page.click("#debug-start");
    await waitStatus(/最初の文の前で止まっています/);
  };
  await restart();
  const overFrames = await page.evaluate(async () => {
    document.querySelector("#debug-over").click();
    const frame = () => new Promise((done) => requestAnimationFrame(done));
    const steps = () => Number(document.querySelector("#debug-steps").textContent);
    const deltas = [];
    const paused = () => /^止まっています/.test(document.querySelector("#debug-status").textContent);
    for (let last = steps(); !paused() && deltas.length < 300; last = steps()) {
      await frame();
      deltas.push(steps() - last);
    }
    return deltas;
  });
  assert.ok(overFrames.length >= 9 && overFrames.every((d) => d <= 10_000), `steps a frame: ${overFrames}`);
  assert.equal(await steps(), 1 + 3 * 30000 + 2);
  assert.match(await text("#debug-pos"), /^行 7・列 1 /);
  assert.equal(await calls(), 0);
  assert.equal(await debugOutput(), "（出力なし）");
  // The step over takes about nine frames, fewer than a round trip of Playwright may: a click sent once
  // min steps are seen from here can land after the deepest call or the end. The page clicks second in
  // the first frame with min steps; it returns whether first was disabled (running) then.
  const clickDuring = (first, min, second) =>
    page.evaluate(async ([first, min, second]) => {
      document.querySelector(first).click();
      const steps = () => Number(document.querySelector("#debug-steps").textContent);
      for (let i = 0; steps() < min; i++) {
        if (i >= 300) throw new Error(`${min} steps not reached: ${steps()}`);
        await new Promise((done) => requestAnimationFrame(done));
      }
      const running = document.querySelector(first).disabled;
      document.querySelector(second).click();
      return running;
    }, [first, min, second]);
  await restart();
  // 一時停止 (#debug-continue) deep in the recursion: at 20,000 or 30,000 steps, 10,000 or 15,000 calls.
  assert.ok(await clickDuring("#debug-over", 20000, "#debug-continue"), "ステップオーバー while it runs");
  await waitStatus(/^ステップの途中で止まっています/);
  const halfway = await steps();
  await page.waitForTimeout(100);
  assert.equal(await steps(), halfway, "no steps after a pause");
  const hidden = Number((await text("#debug-frames")).match(/呼び出し (\d+) 個を省略/)?.[1]);
  assert.ok(hidden > 1000 && (await calls()) === 16, `paused deep in the recursion: ${hidden}`);
  await page.click("#debug-over");
  await waitStatus(/^止まっています/);
  assert.deepEqual([await steps(), await calls()], [1 + 3 * 30000 + 2, 0], "the same button finishes the step over");
  // Into the recursion, then out of one call: the run stops at RETURN y + 1 of the caller.
  await restart();
  for (const [line, depth] of [[2, 1], [3, 1], [2, 2]]) {
    await page.click("#debug-step");
    assert.deepEqual([(await text("#debug-pos")).split("・")[0], await calls()], [`行 ${line}`, depth]);
  }
  // The status says 止まっています before and after: wait until 続ける is back (一時停止 while it runs).
  const out = async () => {
    await page.click("#debug-out");
    await page.waitForFunction(() => document.querySelector("#debug-continue").textContent === "続ける");
  };
  await out();
  assert.deepEqual([(await text("#debug-pos")).split("・")[0], await calls()], ["行 4", 1]);
  await out();
  assert.match(await text("#debug-pos"), /^行 7・/);
  await page.click("#debug-out"); // at the top level: to the end
  await waitStatus(/^終わりました/);
  assert.equal(await debugOutput(), "30000");
  for (const id of ["#debug-over", "#debug-out"]) assert.ok(await page.isDisabled(id), `${id} after the end`);
  // 止める during a step over.
  await restart();
  await clickDuring("#debug-over", 10000, "#debug-stop");
  await waitStatus(/^止めました$/);
  const stoppedOver = await steps();
  await page.waitForTimeout(100);
  assert.equal(await steps(), stoppedOver, "no steps after stop");

  // A change of the input, the pack or the example stops the session, as one of the code does.
  const otherPack = await page.$eval("#pack", (select) => [...select.options].find((o) => o.value !== select.value).value);
  for (const [what, change] of [
    ["input", () => page.fill("#stdin", "1 2 3")],
    ["pack", () => page.selectOption("#pack", otherPack)],
    ["example", () => page.selectOption("#example", "basic")],
  ]) {
    await page.click("#debug-start");
    await waitStatus(/最初の文の前で止まっています/);
    await change();
    await waitStatus(/変わったので止めました/).catch(async () => assert.fail(`${what}: ${await status()}`));
    assert.ok(await page.isDisabled("#debug-step"), `1歩 after a change of the ${what}`);
  }
  await page.selectOption("#pack", "latin");

  // A change of the code stops the session; a syntax error is shown.
  await page.click("#debug-start");
  await waitStatus(/最初の文の前で止まっています/);
  await page.fill("#source", "print(");
  await waitStatus(/変わったので止めました/);
  await page.click("#debug-start");
  await waitStatus(/^開始できませんでした$/);
  assert.match(await text("#debug-error"), /^診断 — /);
  assert.ok(await page.isVisible("#debug-error"));

  // The page runs as before.
  await page.selectOption("#example", "functions");
  assert.equal(await run("#program button[type=submit]"), want, "実行 after the sessions");
  assert.deepEqual(failures, []);
  seen.fetches = debugFetches;
} finally {
  await browser.close();
  closeServer();
}
console.log(JSON.stringify({ debugBrowser: dist, [engine]: browser.version(), touch, memoryFreed: hasGC(engine) ? "ok" : "not checked", ...seen }));
