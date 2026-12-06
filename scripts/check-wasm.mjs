import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFile } from "node:fs/promises";
import { performance } from "node:perf_hooks";
import { fileURLToPath } from "node:url";

const [variant, ...extraArgs] = process.argv.slice(2);
if (extraArgs.length || (variant !== undefined && !["go", "tinygo"].includes(variant))) {
  console.error("Usage: node scripts/check-wasm.mjs [go|tinygo]");
  process.exit(2);
}

if (variant === undefined) {
  const script = fileURLToPath(import.meta.url);
  const tinygo = JSON.parse(execFileSync(process.execPath, [script, "tinygo"], { encoding: "utf8" }));
  const go = JSON.parse(execFileSync(process.execPath, [script, "go"], { encoding: "utf8" }));
  assert.deepEqual(tinygo.results, go.results, "WASM output and diagnostics differ");
  console.log(JSON.stringify({ tinygo: tinygo.metrics, go: go.metrics }));
} else {
  const directory = new URL(variant === "go" ? "../dist-go/" : "../dist/", import.meta.url);
  console.log(JSON.stringify(await checkVariant(directory)));
}

async function checkVariant(directory) {
  const { loadRista } = await import(new URL("wasm.mjs", directory));
  const wasm = await readFile(new URL("rista.wasm", directory));
  const url = URL.createObjectURL(new Blob([wasm], { type: "application/wasm" }));
  try {
    const rista = await loadRista(url);
    assert.equal(rista.wasmBytes, wasm.byteLength);

    const cases = [
      ["print(7 - 3)", { output: "4" }],
      ["print(7 - 3);", { error: "expected exactly one print(<integer> - <integer>)" }],
      ["", { error: "empty input: expected print(<integer> - <integer>)" }],
      ["print(9223372036854775808 - 0)", { error: "left operand exceeds the signed 64-bit integer range" }],
      ["print(0 - 9223372036854775808)", { error: "right operand exceeds the signed 64-bit integer range" }],
      ["print(9223372036854775807 - 0)", { output: "9223372036854775807" }],
      ["print(0 - 9223372036854775807)", { output: "-9223372036854775807" }],
    ];
    let firstRunMs;
    const results = cases.map(([source, expected], index) => {
      const { runMs, ...result } = rista.run(source);
      if (index === 0) firstRunMs = runMs;
      assert.deepEqual(result, expected, JSON.stringify(source));
      return result;
    });

    const iterations = 1000;
    const start = performance.now();
    for (let i = 0; i < iterations; i++) {
      assert.equal(rista.run("print(7 - 3)").output, "4");
    }
    const meanRunMs = (performance.now() - start) / iterations;
    return {
      results,
      metrics: { wasmBytes: rista.wasmBytes, readyMs: rista.readyMs, firstRunMs, meanRunMs, iterations },
    };
  } finally {
    URL.revokeObjectURL(url);
  }
}
