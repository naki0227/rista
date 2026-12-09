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
  if ([evaluate, evaluateCircle, circleTree].some((f) => typeof f !== "function")) {
    await runtime;
    throw new Error("WASM の起動時に評価関数が登録されませんでした");
  }

  return {
    wasmBytes: bytes.byteLength,
    readyMs: performance.now() - start,
    // run evaluates source; input is its standard input (ADR 0007).
    run(source, input = "") {
      const start = performance.now();
      const result = evaluate(source, input);
      return { ...result, runMs: performance.now() - start };
    },
    // tree returns {tree: {label, items: [{text} | {circle}]}} or {error}.
    tree(source) {
      return circleTree(source);
    },
    runCircle(circle, input = "") {
      const start = performance.now();
      const result = evaluateCircle(circle, input);
      return { ...result, runMs: performance.now() - start };
    },
  };
}
