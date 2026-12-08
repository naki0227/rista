import "./wasm_exec.js";

export async function loadRista(wasmURL) {
  const start = performance.now();
  const response = await fetch(wasmURL, { cache: "no-store" });
  if (!response.ok) {
    throw new Error(`WASM の取得に失敗しました (HTTP ${response.status})`);
  }

  const go = new globalThis.Go();
  const bytes = await response.arrayBuffer();
  const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
  const runtime = go.run(instance);
  const evaluate = globalThis.ristaEvaluate;
  const evaluateCircle = globalThis.ristaEvaluateCircle;
  const circleTree = globalThis.ristaCircleTree;
  const convert = globalThis.ristaConvert;
  const packs = globalThis.ristaPacks;
  if ([evaluate, evaluateCircle, circleTree, convert, packs].some((f) => typeof f !== "function")) {
    await runtime;
    throw new Error("WASM の起動時に評価関数が登録されませんでした");
  }

  return {
    wasmBytes: bytes.byteLength,
    readyMs: performance.now() - start,
    // run evaluates source; input is its standard input (ADR 0007) and
    // options.pack the language pack it is written in (ADR 0016; default latin).
    run(source, input = "", options = {}) {
      const start = performance.now();
      const result = evaluate(source, input, options);
      return { ...result, runMs: performance.now() - start };
    },
    // tree returns {tree: {label, items: [{text} | {circle}]}} or {error};
    // the labels are in options.pack.
    tree(source, options = {}) {
      return circleTree(source, options);
    },
    runCircle(circle, input = "", options = {}) {
      const start = performance.now();
      const result = evaluateCircle(circle, input, options);
      return { ...result, runMs: performance.now() - start };
    },
    // convert rewrites source from one pack to another: {text} or {error}.
    // Like formatting, it lays the program out again.
    convert(source, from, to) {
      return convert(source, from, to);
    },
    // packs lists the packs, the default first: [{id, script, draft}].
    packs() {
      return packs();
    },
  };
}
