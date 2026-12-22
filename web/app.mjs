import { loadRista } from "./wasm.mjs";
import { focus, parseCircle, renderCircle, sampleCircle, sampleNested } from "./circle.mjs";
import { layout } from "./layout.mjs";
import { close, examples, inputAt, inputs, item, open, sep } from "./examples.mjs";
import { DEFAULT_PACK, exampleIn, headerPattern, packLabel, switchPack } from "./packs.mjs";
import { loadDictionary, renderDictionary } from "./dictionary.mjs";
import { attachDebugger } from "./debug/view.mjs";
import { attachEditor } from "./editor/view.mjs";
import { attachRecognition } from "./recognize/panel.mjs";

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

// The language pack of the editor (ADR 0016, 決定 8). Running, the circle
// tree and its labels follow it; examples are written in latin.
const packSelect = $("#pack");
const packStatus = $("#pack-status"); // the last switch; #pack-note keeps the warning before any switch
const packDraft = $("#pack-draft");
const dictionary = $("#dictionary");
let pack = DEFAULT_PACK;
let packs = [];
let header; // the IF/ELSE/FOR pattern of the pack for the circle; latin by default
const withPack = () => ({ pack });

function show(target, run, label) {
  const lines = [];
  if (run.output) lines.push(run.output.replace(/\n$/, ""));
  if (run.error) lines.push(`診断 — ${run.error}`);
  if (lines.length === 0) lines.push("（出力なし）");
  target.textContent = lines.join("\n");
  target.classList.toggle("error", Boolean(run.error) && !run.output);
  execution.textContent = `${label} ${run.runMs.toFixed(3)} ms`;
  // After a run that left the WASM memory large, a fresh instance replaces it (web/recycle.mjs);
  // the attributes, not shown, let scripts/check-page-browser.mjs see that.
  rista.settled().then(() => {
    execution.dataset.wasmMemory = rista.memoryBytes();
    execution.dataset.wasmReplaced = rista.replaced;
  });
}

let rista;
let debugPanel; // the ステップ実行 panel, once the page's WASM is ready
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
  const tree = rista.tree(source.value, withPack());
  if (tree.error) {
    note.textContent = `描けません — ${tree.error}`;
    runCircleButton.disabled = true;
    return;
  }
  diagram = layout(tree.tree);
  renderCircle(preview, diagram, header);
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
  const got = exampleIn(rista?.convert, examples[event.target.value], pack);
  if (got.error) {
    tellPack(got.error, true);
    return;
  }
  source.value = got.text;
  stdin.value = inputs[event.target.value] ?? "";
  draw();
});

function tellPack(text, error = false) {
  packStatus.textContent = text;
  packStatus.classList.toggle("error", error);
}

// showDictionary fills the 辞書 panel with the current pack while it is open.
async function showDictionary() {
  if (!dictionary.open) return;
  const caption = $("#dictionary-caption");
  const id = pack;
  try {
    const dict = await loadDictionary(id);
    if (id === pack) renderDictionary($("#dictionary-table"), caption, dict);
  } catch (error) {
    if (id === pack) caption.textContent = `辞書 — ${error.message}`;
  }
}
dictionary.addEventListener("toggle", showDictionary);

// usePack makes id the pack of the page after the text is in it.
async function usePack(id) {
  pack = id;
  packSelect.value = id;
  packDraft.hidden = !packs.find((p) => p.id === id)?.draft;
  header = undefined;
  draw();
  showDictionary();
  if (id === DEFAULT_PACK) return;
  try {
    const pattern = headerPattern(await loadDictionary(id));
    if (id === pack) {
      header = pattern;
      draw();
    }
  } catch {
    // Without the dictionary the circle still draws; only the IF/ELSE/FOR marks stay latin.
  }
}

packSelect.addEventListener("change", () => {
  if (packSelect.value === pack) return; // nothing to convert, and the last message stays
  const got = switchPack(rista.convert, source.value, pack, packSelect.value);
  if (got.error) {
    packSelect.value = pack;
    tellPack(got.error, true);
    return;
  }
  source.value = got.text;
  tellPack(got.note);
  usePack(got.pack);
});
$("#insert-sep").addEventListener("click", () => inputAt(source, sep));
$("#insert-item").addEventListener("click", () => inputAt(source, item));
$("#insert-string").addEventListener("click", () => inputAt(source, open, close));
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
    show(result, rista.run(source.value, stdin.value, withPack()), "コードの実行");
  });
  runCircleButton.addEventListener("click", () => {
    if (diagram) show(result, rista.runCircle(diagram, stdin.value, withPack()), "魔法陣の実行");
  });
  circleForm.addEventListener("submit", (event) => {
    event.preventDefault();
    const { circle, error } = parseCircle(circleSource.value);
    if (error) {
      circleLinear.textContent = "";
      circleResult.textContent = `診断 — ${error}`;
      return;
    }
    debugPanel?.redrawn();
    renderCircle(preview, circle);
    zoom(null);
    note.textContent = "JSON の魔法陣を表示しています";
    const run = rista.runCircle(circle);
    circleLinear.textContent = run.linear ?? "";
    show(circleResult, run, "魔法陣データの実行");
  });
  packs = rista.packs();
  packSelect.replaceChildren(
    ...packs.map((p) => {
      const option = document.createElement("option");
      option.value = p.id;
      option.textContent = packLabel(p);
      return option;
    }),
  );
  packSelect.value = pack;
  packSelect.disabled = false;
  runButton.disabled = false;
  circleButton.disabled = false;
  draw();
  // The step debugger (ADR 0018) loads its own WASM only when a session starts.
  const codeDiagram = () => (draw(), runCircleButton.disabled ? null : diagram);
  attachEditor({ root: $("#circle-editor"), rista, stdin, codeDiagram, codeOptions: withPack, codeHeader: () => header,
    packIDs: () => packs.map((p) => p.id), circleSource, show });
  attachRecognition({ draw: $("#draw"), root: $("#recognize"), wasmURL: new URL("./rista-recognize.wasm", import.meta.url), rista, stdin, show });
  debugPanel = attachDebugger({ wasmURL: new URL("./rista-debug.wasm", import.meta.url), preview, source, stdin, options: withPack,
    circle: codeDiagram, watch: [source, stdin, packSelect, $("#example")] });
} catch (error) {
  status.textContent = `起動エラー — ${error.message}`;
}
