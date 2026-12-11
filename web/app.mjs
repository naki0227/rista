import { loadRista } from "./wasm.mjs";
import { focus, renderCircle, sampleCircle, sampleNested } from "./circle.mjs";
import { layout } from "./layout.mjs";

const sep = "᛬";
const item = "᛫";
const open = "᚛";
const close = "᚜";
const examples = {
  hello: `print(${open}Hello, world${close})${sep}\nFUNC greet(name String) String {\n    RETURN ${open}ᚺᚨᛚ ${close} + name + ${open}!${close}\n}\nprint(greet(${open}ᚱᛁᛊᛏᚨ${close}))${sep}\nprint(len(${open}ᚱᛁᛊᛏᚨ${close}))`,
  basic: `x := 7 - 3${sep}\nVAR big Bool = x > 3${sep}\nprint(x)${sep}\nprint(big)`,
  control: `VAR i Int${sep}\nFOR i < 5 {\n    i = i + 1${sep}\n    IF i == 3 {\n        CONTINUE\n    }\n    print(i * i)\n}`,
  fizzbuzz: `VAR i Int${sep}\nFOR i < 15 {\n    i = i + 1${sep}\n    IF i % 15 == 0 {\n        print(${open}FizzBuzz${close})\n    } ELSE IF i % 3 == 0 {\n        print(${open}Fizz${close})\n    } ELSE IF i % 5 == 0 {\n        print(${open}Buzz${close})\n    } ELSE {\n        print(i)\n    }\n}`,
  input: `n := readInt()${sep}\nVAR sum Int${sep}\nVAR i Int${sep}\nFOR i < n {\n    sum = sum + readInt()${sep}\n    i = i + 1\n}\nprint(sum)${sep}\nprint(${open}Hello, ${close} + readString())${sep}\nprint(readLine())`,
  arrays: `n := readInt()${sep}\nVAR a []Int${sep}\nVAR i Int${sep}\nFOR i < n {\n    push(a${item} readInt())${sep}\n    i = i + 1\n}\nb := a${sep}\nb[0] = 100${sep}\nprint(a)${sep}\ngrid := fill(2${item} fill(3${item} 0))${sep}\ngrid[1][2] = len(a)${sep}\nprint(grid[0])${sep}\nprint(grid[1])`,
  float: `n := readInt()${sep}\nVAR sum Float${sep}\nVAR i Int${sep}\nFOR i < n {\n    sum = sum + readFloat()${sep}\n    i = i + 1\n}\nprint(sum / toFloat(n))${sep}\nprint(sqrt(2.0))${sep}\nprint(toInt(-7.9))${sep}\nprint(0.1 + 0.2)`,
  builtins: `n := readInt()${sep}\nVAR a []Int${sep}\nVAR i Int${sep}\nFOR i < n {\n    push(a${item} readInt())${sep}\n    i = i + 1\n}\nsort(a)${sep}\nprint(a)${sep}\nwrite(min(a[0]${item} 10))${sep}\nwrite(${open} ${close})${sep}\nprint(max(abs(-3)${item} 2))${sep}\nVAR mask Int${sep}\nFOR mask < 1 << 3 {\n    IF mask & 1 == 1 {\n        write(mask)${sep}\n        write(${open} ${close})\n    }${sep}\n    mask = mask + 1\n}\nprint(${open}${close})`,
  strings: `s := readLine()${sep}\nprint(len(s))${sep}\nprint(s[0] + s[len(s) - 1])${sep}\nc := chars(s)${sep}\nreverse(c)${sep}\nprint(join(c${item} ${open}${close}))${sep}\nVAR i Int${sep}\nVAR digits Int${sep}\nFOR i < len(s) {\n    IF s[i] >= ${open}0${close} && s[i] <= ${open}9${close} {\n        digits = digits + ord(s[i]) - ord(${open}0${close})\n    }${sep}\n    i = i + 1\n}\nprint(digits)${sep}\nprint(toString(digits) + ${open} / 3 = ${close} + toFixed(toFloat(digits) / 3.0${item} 2))${sep}\nprint(toInt(slice(s${item} 6${item} 10)) + 1)`,
  functions: `FUNC fact(n Int) Int {\n    IF n <= 1 {\n        RETURN 1\n    }\n    RETURN n * fact(n - 1)\n}\nFUNC gcd(a Int${item} b Int) Int {\n    FOR b != 0 {\n        t := a % b${sep}\n        a = b${sep}\n        b = t\n    }\n    RETURN a\n}\nprint(fact(10))${sep}\nprint(gcd(1071${item} 462))`,
};

// inputs is the standard input each example starts with.
const inputs = { input: "3\n10 20 30\nᚱᛁᛊᛏᚨ\nrunes and spaces\n", arrays: "4\n3 1 4 1\n", float: "3\n1.5 2.25 -0.5\n", builtins: "5\n3 1 4 1 5\n", strings: "ᚱᛁᛊᛏᚨ 2026\n" };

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
