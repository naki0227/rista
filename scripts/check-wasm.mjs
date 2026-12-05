import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { performance } from "node:perf_hooks";
import { loadRista } from "../dist/wasm.mjs";

const wasm = await readFile(new URL("../dist/rista.wasm", import.meta.url));
const url = URL.createObjectURL(new Blob([wasm], { type: "application/wasm" }));
try {
  const rista = await loadRista(url);
  assert.equal(rista.wasmBytes, wasm.byteLength);

  const success = rista.run("print(7 - 3)");
  assert.equal(success.output, "4");
  assert.match(rista.run("print(7 - 3);").error, /expected exactly one/);
  assert.match(rista.run("").error, /empty input/);
  assert.match(rista.run("print(9223372036854775808 - 0)").error, /left operand exceeds/);
  assert.equal(rista.run("print(0 - 9223372036854775807)").output, "-9223372036854775807");

  const iterations = 1000;
  const start = performance.now();
  for (let i = 0; i < iterations; i++) rista.run("print(7 - 3)");
  const meanRunMs = (performance.now() - start) / iterations;
  console.log(JSON.stringify({
    wasmBytes: rista.wasmBytes,
    readyMs: rista.readyMs,
    firstRunMs: success.runMs,
    meanRunMs,
    iterations,
  }));
} finally {
  URL.revokeObjectURL(url);
}
