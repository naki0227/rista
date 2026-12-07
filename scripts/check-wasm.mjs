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

    const sep = "\u16ec";
    const cases = [
      ["print(7 - 3)", { output: "4\n" }],
      [`x := 40${sep} VAR ok Bool = x + 2 > 41${sep} print(x + 2)${sep} print(ok)`, { output: "42\ntrue\n" }],
      ["print(7 - 3);", { error: '1:13: unexpected character ";", expected \u16ec or end of input' }],
      ["", { error: "1:1: empty input: expected a statement such as print(7 - 3)" }],
      ["print(9223372036854775808 - 0)", { error: "1:7: integer literal 9223372036854775808 exceeds the Int range (0 to 9223372036854775807)" }],
      ["print(0 - 9223372036854775808)", { error: "1:11: integer literal 9223372036854775808 exceeds the Int range (0 to 9223372036854775807)" }],
      ["print(9223372036854775807 - 0)", { output: "9223372036854775807\n" }],
      ["print(-9223372036854775807 - 1)", { output: "-9223372036854775808\n" }],
      ["print(TRUE + 1)", { error: "1:12: operator + needs Int operands, got Bool and Int" }],
      [`m := 9223372036854775807${sep} print(m)${sep} print(m + 1)`, {
        output: "9223372036854775807\n",
        error: "1:45: integer overflow: the result is outside the Int range",
      }],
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
      assert.equal(rista.run("print(7 - 3)").output, "4\n");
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
