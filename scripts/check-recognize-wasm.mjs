import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFile, stat } from "node:fs/promises";
import { createServer } from "node:http";
import { performance } from "node:perf_hooks";
import { resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { deepCircles } from "./check-wasm-stack.mjs";
import { line, program, ring } from "./stroke-samples.mjs";

// The gate for recognized drawings on the page (docs/adr/0020-recognition.md, 段階 2) and, in the same WASM, the
// recognizer of pen strokes (段階 3): scripts/stroke-samples.mjs draws for it, and it must refuse what is not strokes. Each build runs
// in a process of its own (the TinyGo and the Go shims both set globalThis.Go): rista-recognize.wasm,
// loaded by web/recognize/gate.mjs as the page does, must answer every reading of
// internal/recoggate/testdata/verdicts.json as the host's gate did (TestVerdictCases), refuse what is
// not a reading, and take the deepest programs; a WASM that does not come in time and a check that stops in
// the middle are failures that the next check gets over. The other WASM files of the build must not have it.
//
// Usage: node scripts/check-recognize-wasm.mjs [dist dist-go]   (default: dist dist-go)
//        node scripts/check-recognize-wasm.mjs --stack DIR STACK_BYTES
//   as in check-wasm-stack.mjs: DIR holds a build with the tag ristastack, and the gate must use at
//   most half of STACK_BYTES, the -stack-size of the page's build.

const args = process.argv.slice(2);
const root = new URL("../", import.meta.url);
const NAME = "ristaCheckReading";
const READ = "ristaReadStrokes";
const wasmURL = (bytes) => URL.createObjectURL(new Blob([bytes], { type: "application/wasm" }));

// near is deepEqual, but a number may differ in its last digits (as in TestVerdictCases).
function near(got, want, path) {
  if (typeof want === "number" && typeof got === "number") {
    assert.ok(Math.abs(got - want) <= 1e-9 * Math.max(1, Math.abs(want)), `${path}: ${got}, want ${want}`);
  } else if (want && typeof want === "object") {
    assert.ok(got && typeof got === "object" && Array.isArray(got) === Array.isArray(want), path);
    assert.deepEqual(Object.keys(got).sort(), Object.keys(want).sort(), path);
    for (const key of Object.keys(want)) near(got[key], want[key], `${path}.${key}`);
  } else {
    assert.equal(got, want, path);
  }
}

const circle = (segments) => ({ id: "c", center: { x: 0, y: 0 }, radius: 100, start: { x: 0, y: -100 }, segments });
// drawnCalls nests n calls of a function with two arguments that is a circle of its own: the deepest
// drawing for the gate.
function drawnCalls(n) {
  const outer = circle([{ id: "s", x: -100, y: 0, text: `print(${"e(1 \u16eb ".repeat(n)}2${")".repeat(n)})` }]);
  const e = { id: "e", label: "FUNC e(x Int \u16eb y Int) Int", center: { x: 50, y: 0 }, radius: 20, start: { x: 50, y: -20 } };
  return { circles: [outer, { ...e, segments: [{ id: "r", x: 50, y: 20, text: "RETURN y" }] }] };
}
const deepDrawings = () => ({ ...deepCircles(), drawnCalls: drawnCalls(200) });

const good = () => ({ diagram: { circles: [circle([{ id: "s", x: 100, y: 0, text: "print(1)" }])] }, sigma: 0 });

// checkBad gives the gate what is not a reading: every answer is {error}, and the gate goes on.
async function checkBad(gate) {
  const cyclic = good();
  cyclic.diagram.self = cyclic;
  const deep = good();
  for (let i = 0, at = (deep.diagram.x = {}); i < 10_000; i++) at = at.x = {};
  const wide = good();
  wide.diagram.circles[0].segments = Array.from({ length: 60_000 }, () => null);
  const sparse = good();
  sparse.diagram.circles = new Array(4_000_000_000);
  const long = good();
  long.diagram.circles[0].segments[0].text = "x".repeat(2 ** 21);
  const nan = good();
  nan.diagram.circles[0].radius = NaN;
  const getter = good();
  Object.defineProperty(getter, "sigma", { enumerable: true, get() { throw new Error("no"); } });
  const bad = [
    [undefined, /must be an object/], [null, /must be an object/], ["x", /must be an object/], [[], /must be an object/],
    [new Map(), /diagram is missing/], [new Date(0), /diagram is missing/], [new Uint8Array(4), /must be an object|diagram is missing/],
    [{ ...good(), sigma: 1n }, /not data/], [{ ...good(), sigma: Infinity }, /sigma must be a finite number/],
    [{ ...good(), sigma: () => 0 }, /not plain data/], [getter, /not plain data/],
    [new Proxy(good(), { ownKeys() { throw new Error("no"); } }), /not plain data/],
    [cyclic, /nested more than 8 deep/], [deep, /nested more than 8 deep|not plain data/], [wide, /more than 50000 values/],
    [sparse, /more than 50000 values/], [long, /more than 1048576 characters/], [nan, /radius must be a finite number/],
    [{ ...good(), ["__proto__"]: 1 }, /name that is not known/], [{ ...good(), "\u{1F600}\uD800": 1 }, /name that is not known/],
  ];
  for (const [i, [reading, want]] of bad.entries()) {
    const got = await gate.check(reading);
    assert.match(got.error ?? "", want, `bad reading ${i}: ${JSON.stringify(got).slice(0, 200)}`);
    assert.deepEqual(Object.keys(got), ["error"], `bad reading ${i}`);
  }
  for (const options of [7, { pack: 7 }, { pack: "elder" }, { pack: "x".repeat(2 ** 21) }]) {
    assert.ok((await gate.check(good(), options)).error, `options ${String(options)}`);
  }
  assert.equal((await gate.check(good())).verdict, "accept", "after the bad readings");
  assert.equal((await gate.check(good(), { pack: null })).program, "print(1)\u16ec\n");
}

// hostile strokes, at the limits of internal/recogstroke: each is read or refused, within a few seconds.
const hostile = () => ({
  "one stroke": [ring(500, 500, 300, 99_999)],
  "many rings": Array.from({ length: 4000 }, (_, k) => ring(500, 500, 1 + k / 10, 24)),
  "a star": Array.from({ length: 4000 }, (_, k) => line(500, 500, 500 + 400 * Math.cos(k), 500 + 400 * Math.sin(k))),
  "a grid": Array.from({ length: 3999 }, (_, k) => (k % 2 ? line(0, k / 4, 1000, k / 4) : line(k / 4, 0, k / 4, 1000))),
});

// checkRead gives the recognizer drawings and what is none. It returns the answers, to compare the builds.
async function checkRead(gate, bytesOf) {
  const seen = await gate.read(program());
  assert.deepEqual([seen.noCircle, seen.segments.map((s) => s.id), seen.leftovers, seen.issues, seen.reading.doubts], [false, ["r1-s1", "r1-s2"], [], [], []]);
  assert.match((await gate.check(seen.reading)).verdict, /reject|accept|confirm/, "the reading has the shape that the gate takes");
  const none = await gate.read([line(0, 0, 9, 9)]);
  assert.deepEqual([none.noCircle, none.leftovers.length], [true, 1]);
  const answers = [seen, none];
  const many = (n) => Array.from({ length: n }, () => [0, 0]);
  const points = (n) => [new Array(2 * n).fill(0)];
  const sparse = new Array(4_000_000_000);
  const getter = [];
  Object.defineProperty(getter, 0, { enumerable: true, get() { throw new Error("no"); } });
  const bad = [
    [undefined, "input"], [null, "input"], [7, "input"], ["x", "input"], [{}, "input"], [new Map(), "input"], [[7], "input"], [[[1]], "input"],
    [[["1", 2]], "input"], [[[1, null]], "input"], [[[1n, 2]], "input"], [[[{}, 2]], "input"], [[() => 0], "input"], [getter, "input"], [sparse, "input"],
    [[[[[[[[[[[1]]]]]]]]]], "input"], [["x".repeat(2 ** 21)], "input"], [points(200_000), "input"],
    [[], "empty"], [[[1, 2], []], "empty", 1], [[[1, NaN]], "bad-number", 0], [[[1, Infinity]], "bad-number", 0], [[[1, 2], [1e8, 0]], "bad-number", 1],
    [many(4001), "too-large"], [points(100_001), "too-large", 0],
  ];
  for (const [i, [strokes, kind, stroke = -1]] of bad.entries()) {
    const got = await gate.read(strokes);
    assert.deepEqual(Object.keys(got).sort(), ["error", "kind", "stroke"], `bad strokes ${i}`);
    assert.deepEqual([got.kind, got.stroke], [kind, stroke], `bad strokes ${i}: ${got.error}`);
  }
  assert.equal((await gate.read(many(4000))).error, undefined, "4000 strokes are read");
  assert.equal((await gate.read(points(100_000))).error, undefined, "100000 points are read");
  let slowest = 0;
  for (const [name, strokes] of Object.entries(hostile())) {
    const t0 = performance.now();
    const got = await gate.read(strokes);
    slowest = Math.max(slowest, performance.now() - t0);
    assert.ok(got.kind === "too-complex" || got.reading, `${name}: ${got.error}`);
  }
  // Wrong calls of the function itself, which the loader never makes.
  const go = new globalThis.Go();
  const { instance } = await WebAssembly.instantiate(bytesOf, go.importObject);
  Promise.resolve(go.run(instance)).catch(() => {});
  const { [READ]: read } = globalThis;
  delete globalThis[READ];
  delete globalThis[NAME];
  const extra = { strokes: program(), doubts: [] };
  for (const call of [[], [undefined], [extra], [{ strokes: program() }, {}], [{ strokes: [[1, 2]], ["__proto__"]: 1 }]]) assert.equal(read(...call).kind, "input", JSON.stringify(call));
  assert.equal(read({ strokes: program() }).error, undefined, "after the wrong calls");
  return { answers, slowest: Math.round(slowest) };
}

// checkLoader checks a WASM that does not come in time, and an instance that stops in the middle of a check.
async function checkLoader(createGate, url, bytes) {
  let asked = 0;
  const server = createServer((_, response) => (++asked === 1 ? response.write(bytes.subarray(0, 100)) : response.end(bytes)));
  await new Promise((done) => server.listen(0, "127.0.0.1", done));
  const slow = createGate(`http://127.0.0.1:${server.address().port}/`, { timeoutMs: 1000 });
  await assert.rejects(slow.check(good()), /取得が 1 秒で終わりませんでした/);
  assert.equal((await slow.check(good())).verdict, "accept", "the next check fetches it again");
  assert.equal(asked, 2);
  server.closeAllConnections();
  server.close();

  const gate = createGate(url);
  const realGo = globalThis.Go;
  globalThis.Go = class extends realGo {
    run() {
      globalThis[NAME] = () => {
        throw new WebAssembly.RuntimeError("unreachable");
      };
    }
  };
  assert.deepEqual(await gate.check(good()), { error: "the check stopped before it had an answer" });
  await assert.rejects(gate.read(program()), /関数を登録しませんでした/);
  globalThis.Go = realGo;
  assert.equal((await gate.check(good())).verdict, "accept", "the next check has an instance of its own");
}

async function child(dir) {
  const base = new URL(`${dir}/`, root);
  await import(new URL("wasm_exec.js", base));
  const { createGate } = await import(new URL("recognize/gate.mjs", base));

  // The other WASM files of the build do not register the gate.
  for (const file of ["rista.wasm", "rista-debug.wasm"]) {
    const go = new globalThis.Go();
    const { instance } = await WebAssembly.instantiate(await readFile(new URL(file, base)), go.importObject);
    Promise.resolve(go.run(instance)).catch(() => {});
    assert.equal(typeof globalThis.ristaEvaluate, "function", `${dir}/${file} registers ristaEvaluate`);
    for (const name of [NAME, READ]) assert.equal(globalThis[name], undefined, `${dir}/${file} must not register ${name}`);
    delete globalThis.ristaEvaluate;
  }

  // A WASM that cannot be fetched is a failure of the page, and the next check tries again.
  let fetches = 0;
  const bytes = await readFile(new URL("rista-recognize.wasm", base));
  const url = wasmURL(bytes);
  const realFetch = globalThis.fetch;
  globalThis.fetch = async (...a) => (++fetches === 1 ? new Response("", { status: 404 }) : realFetch(...a));
  const gate = createGate(url);
  assert.equal(fetches, 0, "nothing is fetched before the first check");
  await assert.rejects(gate.check(good()), /HTTP 404/);

  const before = Object.keys(globalThis).sort();
  const cases = JSON.parse(await readFile(new URL("internal/recoggate/testdata/verdicts.json", root), "utf8"));
  const answers = [];
  for (const c of cases) {
    const got = await gate.check(c.reading, c.options ?? undefined);
    near(got, c.want, c.name);
    answers.push(got);
  }
  await checkBad(gate);
  const read = await checkRead(gate, bytes);
  answers.push(...read.answers);
  // Two checks at once each get their own answer.
  const both = await Promise.all([gate.check(good()), gate.check({}), gate.read([])]);
  assert.deepEqual([both[0].verdict, both[1].error, both[2].kind], ["accept", "reading.diagram is missing", "empty"]);
  for (const [name, diagram] of Object.entries(deepDrawings())) {
    for (const sigma of [0, 0.001]) {
      const got = await gate.check({ diagram, sigma });
      assert.equal(got.verdict, name === "tooDeep" ? "reject" : sigma === 0 ? "accept" : got.verdict, name);
      answers.push({ deep: name, ...got });
    }
  }
  assert.equal(fetches, 2, "the WASM is fetched once more, then kept");
  globalThis.fetch = realFetch;
  await checkLoader(createGate, url, bytes);
  assert.deepEqual(Object.keys(globalThis).sort(), before, "nothing is left on globalThis");

  const golden = JSON.parse(await readFile(new URL("internal/recogeval/testdata/layout-golden.json", root), "utf8"));
  const { diagram } = golden.cases.find((c) => c.name === "examples/bst.rist");
  const t0 = performance.now();
  const page = await gate.check({ diagram, sigma: 0.01 });
  assert.equal(page.error, undefined, "a drawing of web/layout.mjs is a reading");
  return { cases: cases.length, answers, metrics: { bytes: (await stat(new URL("rista-recognize.wasm", base))).size, bstMs: Math.round(performance.now() - t0), slowestReadMs: read.slowest } };
}

async function stack(dir, stackBytes) {
  const base = pathToFileURL(resolve(dir) + "/");
  await import(new URL("wasm_exec.js", base));
  const go = new globalThis.Go();
  const { instance } = await WebAssembly.instantiate(await readFile(new URL("rista-recognize.wasm", base)), go.importObject);
  Promise.resolve(go.run(instance)).catch(() => {});
  let [deepest, most] = ["", 0];
  for (const [name, diagram] of Object.entries(deepDrawings())) {
    for (const sigma of [0, 0.001]) {
      const got = globalThis[NAME]({ diagram, sigma });
      assert.ok(Number.isSafeInteger(got.stackBytes), `${name}: no stackBytes; is ${dir} built with -tags ristastack?`);
      if (got.stackBytes > most) [deepest, most] = [`${name} sigma ${sigma}`, got.stackBytes];
    }
  }
  for (const [name, strokes] of Object.entries({ ...hostile(), program: program() })) {
    const got = globalThis[READ]({ strokes });
    assert.ok(Number.isSafeInteger(got.stackBytes), `${name}: no stackBytes`);
    if (got.stackBytes > most) [deepest, most] = [name, got.stackBytes];
  }
  assert.ok(most > 64 * 1024, `the deepest drawing used ${most} bytes; the measurement does not work`);
  console.log(JSON.stringify({ gate: true, stackBytes, deepest, most, margin: Number((stackBytes / most).toFixed(2)) }));
  assert.ok(most * 2 <= stackBytes, `the gate uses ${most} bytes of the goroutine stack, more than half of ${stackBytes}`);
}

if (args[0] === "--child") {
  console.log(JSON.stringify(await child(args[1]))); // no process.exit: it would cut a long line short
} else if (args[0] === "--stack") {
  assert.ok(args.length === 3 && Number.isSafeInteger(Number(args[2])) && Number(args[2]) > 0, "Usage: --stack DIR STACK_BYTES");
  await stack(args[1], Number(args[2]));
} else {
  const dirs = args.length ? args : ["dist", "dist-go"];
  const script = fileURLToPath(import.meta.url);
  const runs = dirs.map((dir) => ({ dir, ...JSON.parse(execFileSync(process.execPath, [script, "--child", dir], { encoding: "utf8", maxBuffer: 1 << 28 })) }));
  for (const run of runs.slice(1)) near(run.answers, runs[0].answers, `${run.dir} against ${runs[0].dir}`);
  console.log(JSON.stringify({ cases: runs[0].cases, builds: runs.map(({ dir, metrics }) => ({ dir, ...metrics })) }));
}
