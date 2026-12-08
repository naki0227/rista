import { loadRista } from "./wasm.mjs";
import { focus, renderCircle, sampleCircle, sampleNested } from "./circle.mjs";
import { layout } from "./layout.mjs";
import { close, examples, inputs, item, open, sep } from "./examples.mjs";

const $ = (selector) => document.querySelector(selector);
const form = $("#program");
const runButton = form.querySelector("button[type=submit]");
const source = $("#source");
const stdin = $("#stdin");
const status = $("#status");
const result = $("#result");
const execution = $("#execution");
const preview = $("#circle-preview");
const note = $("#circle-note");
const runCircleButton = $("#run-circle");

const circleForm = $("#circle-program");
const circleButton = circleForm.querySelector("button[type=submit]");
const circleSource = $("#circle-source");
const circleLinear = $("#circle-linear");
const circleResult = $("#circle-result");

function show(target, run, label) {
  const lines = [];
  if (run.output) lines.push(run.output.replace(/\n$/, ""));
  if (run.error) lines.push(`診断 — ${run.error}`);
  if (lines.length === 0) lines.push("（出力なし）");
  target.textContent = lines.join("\n");
  target.classList.toggle("error", Boolean(run.error) && !run.output);
  execution.textContent = `${label} ${run.runMs.toFixed(3)} ms`;
}

// insert puts text at the cursor; with after, the cursor ends up between
// text and after (for a string literal's marks).
function insert(text, after = "") {
  const { selectionStart: a, selectionEnd: b, value } = source;
  source.value = value.slice(0, a) + text + after + value.slice(b);
  source.selectionStart = source.selectionEnd = a + text.length;
  source.focus();
  source.dispatchEvent(new Event("input"));
}

let rista;
let diagram = null;
let zoomed = null; // id of the circle shown close up, or null for all
const zoomOut = $("#zoom-out");

// zoom shows one circle close up, so the small inner circles can be read.
function zoom(id) {
  zoomed = id !== null && focus(preview, id) ? id : null;
  if (zoomed === null) focus(preview, null);
  preview.classList.toggle("zoomed", zoomed !== null);
  zoomOut.hidden = zoomed === null;
}
preview.addEventListener("click", (event) => {
  const g = event.target.closest?.("g.circle");
  const id = g?.dataset.id || null;
  // The outermost circle, or the one already close up, goes back to all.
  zoom(id === zoomed || g === preview.querySelector("g.circle") ? null : id);
});
zoomOut.addEventListener("click", () => zoom(null));

// draw turns the code into a magic circle. A syntax error keeps the last
// drawing and says why.
function draw() {
  if (!rista) return;
  const tree = rista.tree(source.value);
  if (tree.error) {
    note.textContent = `描けません — ${tree.error}`;
    runCircleButton.disabled = true;
    return;
  }
  diagram = layout(tree.tree);
  renderCircle(preview, diagram);
  zoom(zoomed);
  note.textContent = `円 ${diagram.circles.length} 個、文 ${diagram.circles.reduce((n, c) => n + c.segments.length, 0)} 個 — 円をクリックすると拡大します`;
  runCircleButton.disabled = false;
}

let timer;
source.addEventListener("input", () => {
  clearTimeout(timer);
  timer = setTimeout(draw, 150);
});
$("#example").addEventListener("change", (event) => {
  source.value = examples[event.target.value];
  stdin.value = inputs[event.target.value] ?? "";
  draw();
});
$("#insert-sep").addEventListener("click", () => insert(sep));
$("#insert-item").addEventListener("click", () => insert(item));
$("#insert-string").addEventListener("click", () => insert(open, close));

function parseCircle() {
  try {
    return { circle: JSON.parse(circleSource.value) };
  } catch (error) {
    return { error: `JSON — ${error.message}` };
  }
}
function loadSample(sample) {
  circleSource.value = JSON.stringify(sample, null, 2);
}
loadSample(sampleCircle);
$("#sample-single").addEventListener("click", () => loadSample(sampleCircle));
$("#sample-nested").addEventListener("click", () => loadSample(sampleNested));

try {
  rista = await loadRista(new URL("./rista.wasm", import.meta.url));
  status.textContent = `実行可能まで ${rista.readyMs.toFixed(2)} ms（WASM ${rista.wasmBytes} bytes）`;
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    show(result, rista.run(source.value, stdin.value), "コードの実行");
  });
  runCircleButton.addEventListener("click", () => {
    if (diagram) show(result, rista.runCircle(diagram, stdin.value), "魔法陣の実行");
  });
  circleForm.addEventListener("submit", (event) => {
    event.preventDefault();
    const { circle, error } = parseCircle();
    if (error) {
      circleLinear.textContent = "";
      circleResult.textContent = `診断 — ${error}`;
      return;
    }
    renderCircle(preview, circle);
    zoom(null);
    note.textContent = "JSON の魔法陣を表示しています";
    const run = rista.runCircle(circle);
    circleLinear.textContent = run.linear ?? "";
    show(circleResult, run, "魔法陣データの実行");
  });
  runButton.disabled = false;
  circleButton.disabled = false;
  draw();
} catch (error) {
  status.textContent = `起動エラー — ${error.message}`;
}
