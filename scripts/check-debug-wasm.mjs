import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFile } from "node:fs/promises";
import { performance } from "node:perf_hooks";
import { fileURLToPath } from "node:url";

// The entry points of the step debugger (docs/adr/0018-step-debugger.md, 段階 2). Each build runs in a
// process of its own (the TinyGo and the Go shims both set globalThis.Go): its page build must not have
// ristaDebug*, and its debug build (rista-debug.wasm) steps the programs below one statement at a time,
// in chunks of 7, and must end with the output and error of ristaEvaluate; its step over and step out
// (段階 4) must pause exactly at the single steps in the call they started in or one of its callers
// (the calls told apart by their numbers, call in the state). The parent compares the
// states of every step between the two builds, with the keys of every object sorted (Go maps have no
// order), and prints the sizes and the times of one step and of 10,000 steps.
//
// Usage: node scripts/check-debug-wasm.mjs [dist dist-go]   (default: dist dist-go)

const args = process.argv.slice(2);
const root = new URL("../", import.meta.url);

// canonical copies v with the keys of every object sorted.
function canonical(v) {
  if (Array.isArray(v)) return v.map(canonical);
  if (v && typeof v === "object") return Object.fromEntries(Object.keys(v).sort().map((k) => [k, canonical(v[k])]));
  return v;
}

const debugNames = ["ristaDebugStart", "ristaDebugStartCircle", "ristaDebugStep", "ristaDebugStepOver", "ristaDebugStepOut", "ristaDebugStop"];

// instantiate runs the main of a WASM file, which registers its functions on globalThis and waits.
async function instantiate(file) {
  for (const name of [...debugNames, "ristaEvaluate", "ristaEvaluateCircle"]) delete globalThis[name];
  const bytes = await readFile(file);
  const go = new globalThis.Go();
  const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
  Promise.resolve(go.run(instance)).catch(() => {}); // the Go build's run never resolves
  return bytes.byteLength;
}

const call = (name, ...a) => canonical(globalThis[name](...a));

async function child(dir) {
  const base = new URL(`${dir}/`, root);
  await import(new URL("wasm_exec.js", base));
  const { examples, inputs, sep } = await import(new URL("examples.mjs", base));
  const { sampleCircle, sampleNested } = await import(new URL("circle.mjs", base));
  const metrics = {};

  // The page's build has none of the debugger.
  metrics.mainBytes = await instantiate(new URL("rista.wasm", base));
  assert.equal(typeof globalThis.ristaEvaluate, "function", `${dir}/rista.wasm registers ristaEvaluate`);
  for (const name of debugNames) assert.equal(globalThis[name], undefined, `${dir}/rista.wasm must not register ${name}`);

  metrics.debugBytes = await instantiate(new URL("rista-debug.wasm", base));
  for (const name of debugNames) assert.equal(typeof globalThis[name], "function", `${dir}/rista-debug.wasm registers ${name}`);

  const siblings = "FUNC g(n Int) Int {\nRETURN n\n}\nFUNC f() Int {\nRETURN g(1) + g(2)\n}\nx := f()" + sep + "\nprint(x)";
  const linear = {
    basic: [examples.basic, ""],
    control: [examples.control, ""],
    functions: [examples.functions, ""],
    arrays: [examples.arrays, inputs.arrays],
    strings: [examples.strings, inputs.strings],
    // An error in the middle of a loop, and readInt with no input left.
    index: [`VAR a []Int${sep} push(a᛫ 1)${sep} VAR i Int${sep} FOR i < 3 { print(a[i])${sep} i = i + 1 }`, ""],
    noInput: [`x := readInt()${sep} print(x)`, ""],
    // Two calls of g at the same depth: a step over in g(1) does not pause in g(2) (ADR 0018, Q2).
    siblings: [siblings, ""],
  };
  const circles = { sampleCircle, sampleNested };
  call("ristaDebugStart", siblings, "");
  const inG1 = call("ristaDebugStep", 2); // into f, then into g(1)
  const past = call("ristaDebugStepOver");
  assert.deepEqual([inG1.depth, past.reached, past.depth, past.pos?.line], [2, true, 0, 8], "step over g(1) goes past g(2)");
  const traces = {};
  const limit = 5000;
  const walk = (name, start, want, chunk) => {
    const states = [call(...start)];
    while (!states.at(-1).done) {
      assert.ok(states.length < limit, `${name}: more than ${limit} steps`);
      states.push(call("ristaDebugStep", chunk));
    }
    const last = states.at(-1);
    assert.equal(last.output, want.output ?? "", `${name}: output`);
    assert.equal(last.error, want.error, `${name}: error`);
    return states;
  };
  for (const [name, [src, input]] of Object.entries(linear)) {
    const want = call("ristaEvaluate", src, input);
    traces[name] = walk(name, ["ristaDebugStart", src, input], want, 1);
    const sevens = walk(name, ["ristaDebugStart", src, input], want, 7);
    assert.equal(sevens.at(-1).steps, traces[name].at(-1).steps, `${name}: steps in chunks of 7`);
    assert.ok(traces[name].slice(1, -1).every((s) => s.pos && s.frames.length >= 1), `${name}: paused states have pos and frames`);
    for (const out of [false, true]) traces[`${name} ${out ? "out" : "over"}`] = checkOver(name, src, input, traces[name], out);
  }
  for (const [name, circle] of Object.entries(circles)) {
    const want = call("ristaEvaluateCircle", circle, "");
    traces[name] = walk(name, ["ristaDebugStartCircle", circle, ""], want, 1);
    assert.equal(traces[name][0].linear, want.linear, `${name}: linear text`);
    // Every pause of a circle is at one of its segments.
    for (const s of traces[name].filter((s) => s.pos)) assert.notEqual(s.pos.unit, "", `${name}: pos.unit`);
  }
  checkCalls(sep);
  traces.calls = [call("ristaDebugStop")];
  Object.assign(metrics, timeSteps(sep));
  return { traces, metrics };
}

// checkOver steps over (or out) from every pause in turn, with room and one statement at a time, and
// checks that it pauses at the next single step in the call before or one of its callers (in one of
// its callers). Between two pauses only the innermost call can be new, so the numbers of the calls in
// progress at each single step follow from the depth and the number of the innermost (chains).
function checkOver(name, src, input, singles, out) {
  const fn = out ? "ristaDebugStepOut" : "ristaDebugStepOver";
  const key = (s) => JSON.stringify([s.steps, s.done, s.pos, s.depth, s.call, s.output, s.error]);
  const chains = [];
  for (const s of singles) {
    const before = chains.at(-1) ?? [];
    chains.push(s.done || s.depth === 0 ? [] : [...before.slice(0, s.depth - 1), s.call]);
  }
  // inGoal: the pause with the calls now is in one of the first d calls of from.
  const inGoal = (now, from, d) => d >= 0 && now.length <= d && (now.length === 0 || now.at(-1) === from[now.length - 1]);
  const states = [call("ristaDebugStart", src, input)];
  let at = 0;
  while (!states.at(-1).done) {
    let next = at + 1;
    const d = singles[at].depth - (out ? 1 : 0);
    while (!singles[next].done && !inGoal(chains[next], chains[at], d)) next++;
    const got = call(fn, 1_000_000);
    assert.equal(got.reached, true, `${name}: ${fn} reached`);
    assert.equal(key(got), key(singles[next]), `${name}: ${fn} from step ${singles[at].steps}`);
    states.push(got);
    at = next;
  }
  // In parts of one statement: the calls that run out keep going to the same calls.
  call("ristaDebugStart", src, input);
  for (const want of states.slice(1)) {
    let got;
    do got = call(fn, 1);
    while (!got.reached);
    assert.equal(key(got), key(want), `${name}: ${fn} one statement at a time`);
  }
  return states;
}

// checkCalls checks the answers to bad calls: errors, never a panic (which would end the instance).
function checkCalls(sep) {
  call("ristaDebugStop");
  const none = { error: "no debug session: call ristaDebugStart first" };
  assert.deepEqual(call("ristaDebugStep", 1), none);
  assert.deepEqual(call("ristaDebugStop"), { stopped: false });
  assert.deepEqual(call("ristaDebugStart", "print(᛬"), canonical({ error: call("ristaEvaluate", "print(᛬").error }));
  assert.deepEqual(call("ristaDebugStep"), none, "a failed start leaves no session");
  assert.match(call("ristaDebugStart").error, /expected a source string/);
  assert.match(call("ristaDebugStart", "print(1)", 5).error, /input must be a string/);
  // A null input is no input, as in ristaEvaluate (packs.go treats null options the same way).
  for (const fn of ["ristaDebugStart", "ristaEvaluate"]) assert.equal(call(fn, "print(1)", null).error, undefined, fn);
  assert.equal(call("ristaDebugStep", 1_000_000).output, call("ristaEvaluate", "print(1)", null).output);
  assert.match(call("ristaDebugStart", "print(1)", {}).error, /options go third/);
  assert.match(call("ristaDebugStart", "print(1)", "", { pack: "elder" }).error, /unknown pack/);
  assert.match(call("ristaDebugStartCircle", "not a circle").error, /expected an object/);
  // No argument of the wrong kind may panic (a panic stops a TinyGo instance): each is an error and
  // leaves no session, and the instance still answers afterwards.
  for (const bad of [null, undefined, 5, true, [], {}, { circles: 5 }, { circles: [null] }]) {
    assert.equal(typeof call("ristaDebugStartCircle", bad).error, "string", `startCircle(${JSON.stringify(bad)})`);
    assert.deepEqual(call("ristaDebugStep"), none, "a failed circle start leaves no session");
  }
  assert.equal(call("ristaDebugStartCircle").error !== undefined, true);
  // A run that fails is reported with done and error, so the page can turn its step buttons off.
  const failed = call("ristaDebugStart", `VAR a []Int${sep} push(a᛫ 1)${sep} print(a[5])`);
  const failedEnd = call("ristaDebugStep", 1_000_000);
  assert.deepEqual([failed.done, failedEnd.done, typeof failedEnd.error], [false, true, "string"]);
  const src = `VAR i Int${sep} FOR i < 3 { i = i + 1 }${sep} print(i)`;
  const first = call("ristaDebugStart", src);
  assert.deepEqual([first.done, first.steps, first.pos.line, first.pos.col], [false, 0, 1, 1]);
  for (const bad of [0, -1, 1.5, NaN, Infinity, 1_000_001, "1", null, {}]) {
    assert.match(call("ristaDebugStep", bad).error, /steps must be/, `step(${String(bad)})`);
  }
  assert.match(call("ristaDebugStep", 1, 2).error, /optional number/);
  assert.equal(call("ristaDebugStep", undefined).steps, 1, "a missing n is 1");
  const end = call("ristaDebugStep", 1_000_000);
  assert.deepEqual([end.done, end.output, end.pos, end.frames], [true, "3\n", undefined, undefined]);
  assert.deepEqual(call("ristaDebugStep", 5), end, "a step after the end changes nothing");
  // A new start replaces the session.
  call("ristaDebugStart", src);
  call("ristaDebugStart", "print(42)");
  assert.equal(call("ristaDebugStep", 10).output, "42\n");
  assert.match(call("ristaDebugStop", 1).error, /no arguments/);
  assert.deepEqual(call("ristaDebugStop"), { stopped: true });
  assert.deepEqual(call("ristaDebugStep", 1), none, "a step after stop");
  // Deep recursion: depth counts every call, frames are bounded.
  call("ristaDebugStart", `FUNC f(n Int) Int { IF n == 0 { RETURN 0 }${sep} RETURN f(n - 1) }${sep} print(f(1000))`);
  const deep = call("ristaDebugStep", 1999); // the IF of f(1000) is step 1, each call two more
  assert.equal(deep.depth, 1000, JSON.stringify(deep.pos));
  assert.equal(deep.frames.length, 17);
  assert.equal(deep.frames.at(-1).func, "");
  call("ristaDebugStop");
  checkOverCalls(sep, none);
}

// checkOverCalls checks the arguments of step over and out (those of ristaDebugStep), an unfinished
// step over that the next one continues, and what forgets it.
function checkOverCalls(sep, none) {
  for (const fn of ["ristaDebugStepOver", "ristaDebugStepOut"]) {
    call("ristaDebugStop");
    assert.deepEqual(call(fn), none, `${fn} with no session`);
    call("ristaDebugStart", "print(1)");
    for (const bad of [0, -1, 1.5, NaN, Infinity, 1_000_001, "1", null, {}]) {
      assert.match(call(fn, bad).error, /steps must be/, `${fn}(${String(bad)})`);
    }
    assert.match(call(fn, 1, 2).error, /optional number/);
    const end = call(fn); // at the top level both run to the end
    assert.deepEqual([end.done, end.reached, end.output, end.steps], [true, true, "1\n", 1]);
    assert.deepEqual(call(fn, 3), end, `${fn} after the end changes nothing`);
  }
  const src = `FUNC f(n Int) Int { IF n == 0 { RETURN 0 }${sep} y := f(n - 1)${sep} RETURN y + 1 }${sep} x := f(50)${sep} print(x)`;
  call("ristaDebugStart", src);
  const part = call("ristaDebugStepOver", 5);
  assert.deepEqual([part.reached, part.steps, part.depth], [false, 5, 3]);
  const rest = call("ristaDebugStepOver");
  assert.deepEqual([rest.reached, rest.depth, rest.pos.line, rest.steps], [true, 0, 1, 1 + 2 * 50 + 2 + 50]);
  // A single step or the other kind forgets the unfinished step over: the next one stops after the call
  // it is in (RETURN y + 1), not at the top level.
  for (const between of [["ristaDebugStep", 1], ["ristaDebugStepOut", 1]]) {
    call("ristaDebugStart", src);
    call("ristaDebugStepOver", 5);
    const moved = call(...between);
    const over = call("ristaDebugStepOver");
    assert.deepEqual([moved.depth, over.reached, over.depth], [3, true, 3], `step over after ${between[0]}`);
  }
  call("ristaDebugStop");
}

// timeSteps measures one call of ristaDebugStep(1) and of ristaDebugStep(10000) on a long loop: the best
// of 7 runs, each the mean of its calls.
function timeSteps(sep) {
  const src = `VAR i Int${sep} VAR s Int${sep} FOR i < 100000000 { s = s + i${sep} i = i + 1 }`;
  const best = (calls, n) => {
    let ms = Infinity;
    for (let run = 0; run < 7; run++) {
      call("ristaDebugStart", src);
      const t0 = performance.now();
      for (let i = 0; i < calls; i++) globalThis.ristaDebugStep(n);
      ms = Math.min(ms, (performance.now() - t0) / calls);
      assert.equal(call("ristaDebugStep", 1).steps, calls * n + 1);
    }
    call("ristaDebugStop");
    return Number(ms.toFixed(4));
  };
  return { step1Ms: best(1000, 1), step10kMs: best(20, 10000) };
}

if (args[0] === "--child") {
  console.log(JSON.stringify(await child(args[1])));
} else {
  const dirs = args.length ? args : ["dist", "dist-go"];
  const script = fileURLToPath(import.meta.url);
  const runs = dirs.map((dir) => ({ dir, ...JSON.parse(execFileSync(process.execPath, [script, "--child", dir], { encoding: "utf8", maxBuffer: 1 << 28 })) }));
  for (const run of runs.slice(1)) {
    assert.deepEqual(run.traces, runs[0].traces, `the steps of ${run.dir} differ from those of ${runs[0].dir}`);
  }
  const steps = Object.values(runs[0].traces).reduce((n, t) => n + t.length, 0);
  console.log(JSON.stringify({ programs: Object.keys(runs[0].traces).length, states: steps, builds: runs.map(({ dir, metrics }) => ({ dir, ...metrics })) }));
}
