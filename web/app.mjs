import { loadRista } from "./wasm.mjs";

const form = document.querySelector("#program");
const button = form.querySelector("button");
const source = document.querySelector("#source");
const status = document.querySelector("#status");
const result = document.querySelector("#result");
const execution = document.querySelector("#execution");

try {
  const rista = await loadRista(new URL("./rista.wasm", import.meta.url));
  status.textContent = `実行可能まで ${rista.readyMs.toFixed(2)} ms（WASM ${rista.wasmBytes} bytes）`;
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const run = rista.run(source.value);
    result.textContent = run.error ? `診断 — ${run.error}` : run.output;
    execution.textContent = `実行 ${run.runMs.toFixed(3)} ms`;
  });
  button.disabled = false;
} catch (error) {
  status.textContent = `起動エラー — ${error.message}`;
}
