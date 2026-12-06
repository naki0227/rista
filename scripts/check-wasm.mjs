import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { performance } from "node:perf_hooks";

const variant = process.argv[2] ?? "go";
if (process.argv.length > 3 || !["go", "tinygo"].includes(variant)) {
  console.error("Usage: node scripts/check-wasm.mjs [go|tinygo]");
  process.exit(2);
}

const directory = new URL(variant === "go" ? "../dist/" : "../dist-tinygo/", import.meta.url);
const { loadRista } = await import(new URL("wasm.mjs", directory));
const wasm = await readFile(new URL("rista.wasm", directory));
const url = URL.createObjectURL(new Blob([wasm], { type: "application/wasm" }));
try {
  const rista = await loadRista(url);
  assert.equal(rista.wasmBytes, wasm.byteLength);

  const success = rista.run("print(7 - 3)");
  assert.equal(success.output, "4");
  assert.equal(rista.run("print(7 - 3);").error, "expected exactly one print(<integer> - <integer>)");
  assert.equal(rista.run("").error, "empty input: expected print(<integer> - <integer>)");
  assert.equal(rista.run("print(9223372036854775808 - 0)").error, "left operand exceeds the signed 64-bit integer range");
  assert.equal(rista.run("print(0 - 9223372036854775808)").error, "right operand exceeds the signed 64-bit integer range");
  assert.equal(rista.run("print(9223372036854775807 - 0)").output, "9223372036854775807");
  assert.equal(rista.run("print(0 - 9223372036854775807)").output, "-9223372036854775807");

  const iterations = 1000;
  const start = performance.now();
  for (let i = 0; i < iterations; i++) {
    assert.equal(rista.run("print(7 - 3)").output, "4");
  }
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
