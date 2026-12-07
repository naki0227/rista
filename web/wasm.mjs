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
  if (typeof evaluate !== "function" || typeof evaluateCircle !== "function") {
    await runtime;
    throw new Error("WASM の起動時に評価関数が登録されませんでした");
  }

  return {
    wasmBytes: bytes.byteLength,
    readyMs: performance.now() - start,
    run(source) {
      const start = performance.now();
      const result = evaluate(source);
      return { ...result, runMs: performance.now() - start };
    },
    runCircle(circle) {
      const start = performance.now();
      const result = evaluateCircle(circle);
      return { ...result, runMs: performance.now() - start };
    },
  };
}
