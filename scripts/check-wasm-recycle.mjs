import assert from "node:assert/strict";
import { performance } from "node:perf_hooks";

// The checks of replacing the WASM instance after a heavy run (web/recycle.mjs, ADR 0021): a part
// of check-wasm.mjs with a file of its own. wasm is the module web/wasm.mjs of the build, bytes the
// WASM, url a URL of it, and sep separates statements. The logic alone is checked in
// scripts/check-page.mjs.
//
// Returns the measurements for the log of the run.
export async function checkRecycle(wasm, bytes, url, sep) {
  const comma = "᛫";
  const heavy = `a := fill(8000000${comma} 0)${sep} print(len(a))`;
  const normal = `VAR i Int${sep} VAR s String${sep} FOR i < 10 { s = s + toString(i * i)${sep} i = i + 1 }${sep} print(s)${sep} print(readInt() + 1)`;
  const circle = `FUNC f(n Int) Int { IF n <= 1 { RETURN 1 }${sep} RETURN n * f(n - 1) }${sep} print(f(10))`;
  const strip = ({ runMs, ...result }) => result;
  // What a fresh instance answers: every call gets all it needs in its arguments.
  const answers = (r) => {
    const { tree } = r.tree(circle);
    return {
      run: strip(r.run(normal, "41")),
      tree,
      convert: r.convert(circle, "latin", "younger-draft"),
      packs: r.packs(),
      error: strip(r.run(`print(1)${sep} print(1 / (1 - 1))`)),
    };
  };
  const fresh = answers(await wasm.loadRista(url));

  const rista = await wasm.loadRista(url);
  const freshBytes = rista.memoryBytes();
  assert.deepEqual(answers(rista), fresh, "a first instance");
  assert.equal(rista.replaced, 0, "an ordinary run does not replace the instance");
  await rista.settled();
  assert.equal(rista.replaced, 0, "an ordinary run does not replace the instance");

  // A heavy run: the memory grows past the limit, and a fresh instance is made after the run.
  assert.deepEqual(strip(rista.run(heavy)), { output: "8000000\n" });
  const heavyBytes = rista.memoryBytes();
  assert.ok(heavyBytes > 32 << 20, `memory after a heavy run: ${heavyBytes} bytes`);
  // Until the fresh instance is ready, calls go to the old one, and answer as before; a second
  // heavy run does not start a second instance.
  assert.equal(rista.replaced, 0, "the instance is replaced after the run, not during it");
  assert.deepEqual(answers(rista), fresh, "calls while the fresh instance is being made");
  assert.deepEqual(strip(rista.run(heavy)), { output: "8000000\n" });
  await rista.settled();
  assert.equal(rista.recycleFailure, null);
  assert.equal(rista.replaced, 1, "one fresh instance after two heavy runs in a row");
  assert.equal(rista.memoryBytes(), freshBytes, "the memory of the fresh instance");
  assert.deepEqual(answers(rista), fresh, "the fresh instance answers as a first one");
  await rista.settled();
  assert.equal(rista.replaced, 1);

  // A heavy run that ends in a diagnostic is replaced too, and the diagnostic is unchanged.
  assert.deepEqual(strip(rista.run(`a := fill(8000000${comma} 0)${sep} print(a[8000000])`)), {
    output: "",
    error: "1:31: index 8000000 is out of range for an array of length 8000000",
  });
  await rista.settled();
  assert.equal(rista.replaced, 2);
  assert.deepEqual(answers(rista), fresh, "after a heavy run that failed");

  // The memory of the instance that loadRista replaced can be freed as soon as it is replaced:
  // nothing keeps it, not the fresh instance (which once kept the functions of the previous one,
  // and with them its memory, until the next replacement), and not the standard Go build's go.run,
  // which never resolves. Needs node --expose-gc.
  let freed = "not checked (no --expose-gc)";
  if (typeof globalThis.gc === "function") {
    const memories = [];
    const instantiate = WebAssembly.instantiate;
    WebAssembly.instantiate = async function (...args) {
      const result = await Reflect.apply(instantiate, this, args);
      const instance = result.instance ?? result;
      memories.push(new WeakRef(instance.exports.memory ?? instance.exports.mem));
      return result;
    };
    try {
      const one = await wasm.loadRista(url);
      assert.deepEqual(strip(one.run(heavy)), { output: "8000000\n" });
      await one.settled();
      assert.equal(one.replaced, 1);
      assert.deepEqual(strip(one.run("print(1)")), { output: "1\n" });
      for (let i = 0; i < 10 && memories[0].deref() !== undefined; i++) {
        await new Promise((done) => setTimeout(done, 20));
        globalThis.gc();
      }
      assert.equal(memories.length, 2);
      assert.equal(memories[0].deref(), undefined, "the memory of the replaced instance is freed");
      assert.notEqual(memories[1].deref(), undefined);
      freed = true;
    } finally {
      WebAssembly.instantiate = instantiate;
    }
  }

  // A WASM whose main registers nothing: start() fails at once, without waiting for a go.run that
  // never resolves (the standard Go build's), so the recycler keeps the old instance and can retry.
  {
    const Go = globalThis.Go;
    globalThis.Go = class {
      importObject = {};
      run() {
        return new Promise(() => {});
      }
    };
    try {
      const empty = await WebAssembly.compile(new Uint8Array([0, 0x61, 0x73, 0x6d, 1, 0, 0, 0]));
      const timeout = new Promise((done) => setTimeout(() => done("timeout"), 1000));
      const failed = wasm.start(empty).then(() => "started", (error) => error.message);
      assert.equal(await Promise.race([failed, timeout]), "WASM の起動時に評価関数が登録されませんでした");
    } finally {
      globalThis.Go = Go;
    }
  }

  // How long a fresh instance takes to make.
  const module = await WebAssembly.compile(bytes);
  const times = [];
  for (let i = 0; i < 10; i++) {
    const t0 = performance.now();
    await wasm.start(module);
    times.push(performance.now() - t0);
  }
  times.sort((a, b) => a - b);
  return {
    freshBytes,
    heavyBytes,
    startMs: { median: +times[times.length >> 1].toFixed(2), max: +times[times.length - 1].toFixed(2) },
    freed,
  };
}
