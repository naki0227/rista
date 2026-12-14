import "./wasm_exec.js";
import { recycler } from "./recycle.mjs";

// The functions that cmd/rista-wasm registers on globalThis.
const names = {
  evaluate: "ristaEvaluate",
  evaluateCircle: "ristaEvaluateCircle",
  circleTree: "ristaCircleTree",
  convert: "ristaConvert",
  packs: "ristaPacks",
  // How many collections the instance has run; only the checks read it (scripts/check-wasm-nodes.mjs).
  collections: "ristaCollections",
};

// start makes an instance of the compiled module and runs its main, which registers the functions
// and waits. The page keeps no state in the WASM between calls: every call gets all it needs in
// its arguments, so a fresh instance answers as the old one did (ADR 0021). Exported for the checks.
export async function start(module) {
  const go = new globalThis.Go();
  const instance = await WebAssembly.instantiate(module, go.importObject);
  // The functions of the previous instance are taken off globalThis first: then a function found
  // there afterwards is this instance's, and nothing in this closure keeps the previous instance's
  // functions, and with them its Go object and memory, alive (the returned object keeps this
  // closure). The page reaches the previous instance only through its own object.
  for (const name of Object.values(names)) delete globalThis[name];
  const runtime = go.run(instance);
  const fns = Object.fromEntries(Object.entries(names).map(([key, name]) => [key, globalThis[name]]));
  if (Object.values(fns).some((f) => typeof f !== "function")) {
    // Not awaited: the standard Go build's go.run never resolves, and the recycler would wait forever.
    Promise.resolve(runtime).catch(() => {});
    throw new Error("WASM の起動時に評価関数が登録されませんでした");
  }
  const memory = instance.exports.memory ?? instance.exports.mem; // TinyGo, Go
  return { ...fns, memory: () => memory.buffer.byteLength };
}

// loadRista fetches and compiles the WASM once. options.recycleBytes overrides the memory limit
// after which a fresh instance replaces the current one (web/recycle.mjs).
export async function loadRista(wasmURL, options = {}) {
  const begin = performance.now();
  const response = await fetch(wasmURL, { cache: "no-store" });
  if (!response.ok) {
    throw new Error(`WASM の取得に失敗しました (HTTP ${response.status})`);
  }

  const bytes = await response.arrayBuffer();
  const module = await WebAssembly.compile(bytes);
  const instances = recycler(await start(module), () => start(module), { limit: options.recycleBytes });
  // call runs the function name of the current instance, then lets the recycler look at its
  // memory. The function gets no this: a this would be handed to Go as a value on every call,
  // which made each call about 10% slower.
  const call = (name, ...args) => {
    try {
      return Reflect.apply(instances.current[name], undefined, args);
    } finally {
      instances.after();
    }
  };
  const timed = (name, ...args) => {
    const t0 = performance.now();
    const result = call(name, ...args);
    return { ...result, runMs: performance.now() - t0 };
  };

  return {
    wasmBytes: bytes.byteLength,
    readyMs: performance.now() - begin,
    // run evaluates source; input is its standard input (ADR 0007) and
    // options.pack the language pack it is written in (ADR 0016; default latin).
    run(source, input = "", options = {}) {
      return timed("evaluate", source, input, options);
    },
    // tree returns {tree: {label, items: [{text} | {circle}]}} or {error};
    // the labels are in options.pack.
    tree(source, options = {}) {
      return call("circleTree", source, options);
    },
    runCircle(circle, input = "", options = {}) {
      return timed("evaluateCircle", circle, input, options);
    },
    // convert rewrites source from one pack to another: {text} or {error}.
    // Like formatting, it lays the program out again.
    convert(source, from, to) {
      return call("convert", source, from, to);
    },
    // packs lists the packs, the default first: [{id, script, draft}].
    packs() {
      return call("packs");
    },
    // The number of collections that the current instance has run so far (for the checks).
    collections() {
      return call("collections");
    },
    // The memory of the current instance in bytes, how many instances replaced the first, and a
    // promise that resolves once none is being made (for the checks and the page's data attributes).
    memoryBytes: () => instances.current.memory(),
    get replaced() {
      return instances.replaced;
    },
    get recycleFailure() {
      return instances.failure;
    },
    settled: () => instances.settled(),
  };
}
