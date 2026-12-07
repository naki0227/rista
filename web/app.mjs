import { loadRista } from "./wasm.mjs";
import { renderCircle, sampleCircle, sampleNested } from "./circle.mjs";

const form = document.querySelector("#program");
const button = form.querySelector("button");
const source = document.querySelector("#source");
const status = document.querySelector("#status");
const result = document.querySelector("#result");
const execution = document.querySelector("#execution");

const circleForm = document.querySelector("#circle-program");
const circleButton = circleForm.querySelector("button");
const circleSource = document.querySelector("#circle-source");
const circlePreview = document.querySelector("#circle-preview");
const circleLinear = document.querySelector("#circle-linear");
const circleResult = document.querySelector("#circle-result");

function show(target, run) {
  const lines = [];
  if (run.output) lines.push(run.output.replace(/\n$/, ""));
  if (run.error) lines.push(`診断 — ${run.error}`);
  target.textContent = lines.join("\n");
  execution.textContent = `実行 ${run.runMs.toFixed(3)} ms`;
}

function parseCircle() {
  try {
    return { circle: JSON.parse(circleSource.value) };
  } catch (error) {
    return { error: `JSON — ${error.message}` };
  }
}

function loadSample(sample) {
  circleSource.value = JSON.stringify(sample, null, 2);
  renderCircle(circlePreview, sample);
}
loadSample(sampleCircle);
document.querySelector("#sample-single").addEventListener("click", () => loadSample(sampleCircle));
document.querySelector("#sample-nested").addEventListener("click", () => loadSample(sampleNested));
circleSource.addEventListener("input", () => {
  const { circle } = parseCircle();
  if (circle) renderCircle(circlePreview, circle);
});

try {
  const rista = await loadRista(new URL("./rista.wasm", import.meta.url));
  status.textContent = `実行可能まで ${rista.readyMs.toFixed(2)} ms（WASM ${rista.wasmBytes} bytes）`;
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    show(result, rista.run(source.value));
  });
  circleForm.addEventListener("submit", (event) => {
    event.preventDefault();
    const { circle, error } = parseCircle();
    if (error) {
      circleLinear.textContent = "";
      circleResult.textContent = `診断 — ${error}`;
      return;
    }
    const run = rista.runCircle(circle);
    circleLinear.textContent = run.linear ?? "";
    show(circleResult, run);
  });
  button.disabled = false;
  circleButton.disabled = false;
} catch (error) {
  status.textContent = `起動エラー — ${error.message}`;
}
