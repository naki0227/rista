// The ステップ実行 panel (ADR 0018, 段階 3 and step over and out of 段階 4): buttons, the position, the calls with their variables,
// the output so far and the error. The current statement is marked on the drawn magic circle when
// the circle is what runs (web/debug/locate.mjs); for linear source the panel tells the line and
// column, since marking a range in the text area waits for the owner (ADR 0018, Q5). Every text
// from the program is set with textContent, so it is never read as markup.
import { createDebugger } from "./session.mjs";
import { highlight, where } from "./locate.mjs";

const $ = (selector) => document.querySelector(selector);

function element(name, className, text) {
  const node = document.createElement(name);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

// frameList draws the calls, innermost first, the top level last. The WASM sends the innermost
// calls and the top level (ADR 0018, Frames); depth tells how many calls there are in all.
function frameList(list, state, program) {
  const frames = state.frames ?? [];
  const items = frames.map((frame, i) => {
    const li = element("li", "frame");
    const head = li.appendChild(element("p", "frame-head"));
    head.append(element("strong", "", frame.func || "最上位"), ` — ${where(frame.pos, program)}`);
    if (i === 0) head.prepend(element("span", "here", "▶ "));
    if (frame.vars.length === 0) {
      li.append(element("p", "note", "（見える変数なし）"));
      return li;
    }
    const table = li.appendChild(element("table", "vars"));
    for (const v of frame.vars) {
      const row = table.insertRow();
      row.append(element("th", "", v.name), element("td", "type", v.type), element("td", "value", v.value));
    }
    return li;
  });
  const hidden = (state.depth ?? 0) + 1 - frames.length;
  if (hidden > 0 && items.length > 1) items.splice(-1, 0, element("li", "note", `… 呼び出し ${hidden} 個を省略`));
  list.replaceChildren(...items);
}

// attachDebugger wires the panel. wasmURL is the debug WASM of the page's edition. source and stdin
// are the text areas; circle() draws the current code and returns its magic-circle data, or null
// when it cannot be drawn; options() is the options of a run ({pack}). A change of anything in
// watch (the code, the input, the pack, the example) stops the session, whose positions would no
// longer match what the page shows. The caller calls redrawn() of the result when it draws the
// preview from anything but the code.
export function attachDebugger({ wasmURL, preview, source, stdin, circle, options, watch }) {
  const debug = createDebugger(wasmURL);
  const ui = {
    target: $("#debug-target"),
    start: $("#debug-start"),
    step: $("#debug-step"),
    cont: $("#debug-continue"),
    over: $("#debug-over"),
    out: $("#debug-out"),
    stop: $("#debug-stop"),
    status: $("#debug-status"),
    pos: $("#debug-pos"),
    steps: $("#debug-steps"),
    frames: $("#debug-frames"),
    output: $("#debug-output"),
    error: $("#debug-error"),
  };
  let program = null; // what the session runs: {kind: "source", text} or {kind: "circle", diagram}
  let loading = false;
  let turn = 0; // a start or a stop makes what was awaited before it stale

  function buttons() {
    const paused = debug.active && !debug.running;
    ui.start.disabled = loading || debug.running;
    ui.target.disabled = loading || debug.running;
    ui.step.disabled = !paused;
    ui.over.disabled = !paused;
    ui.out.disabled = !paused;
    ui.cont.disabled = !debug.active;
    ui.cont.textContent = debug.running ? "一時停止" : "続ける";
    ui.stop.disabled = !debug.active && !loading;
  }

  function render(state, message) {
    const failed = !state || !("steps" in state);
    const paused = debug.active && !failed && !state.done;
    ui.steps.textContent = failed ? "—" : String(state.steps);
    ui.pos.textContent = paused ? where(state.pos, program) : "—";
    if (paused) frameList(ui.frames, state, program);
    else ui.frames.replaceChildren();
    ui.output.textContent = state?.output || "（出力なし）";
    ui.error.hidden = !state?.error;
    ui.error.textContent = state?.error ? `診断 — ${state.error}` : "";
    highlight(preview, paused && program?.kind === "circle" ? state.pos.unit : "");
    ui.status.textContent = message ?? status(state);
    buttons();
  }

  function status(state) {
    if (!state) return "";
    if (!("steps" in state)) return "開始できませんでした";
    if (state.done) return state.error ? `誤りで終わりました（${state.steps} 歩）` : `終わりました（${state.steps} 歩）`;
    if (debug.running) return `実行中（${state.steps} 歩）`;
    if (state.reached === false) return `ステップの途中で止まっています（${state.steps} 歩）。同じボタンで続きを進めます`;
    return state.steps === 0 ? "最初の文の前で止まっています" : `止まっています（${state.steps} 歩）`;
  }

  ui.start.addEventListener("click", async () => {
    const kind = ui.target.value === "circle" ? "circle" : "source";
    const diagram = kind === "circle" ? circle() : null;
    if (kind === "circle" && !diagram) {
      debug.stop();
      render(null, "魔法陣を描けないので開始できません");
      return;
    }
    program = kind === "circle" ? { kind, diagram } : { kind, text: source.value };
    const mine = ++turn;
    loading = true;
    render(null, debug.active ? "やり直しています" : "デバッグ用の WASM を読み込み中");
    try {
      const state = await debug.start(kind, kind === "circle" ? diagram : source.value, stdin.value, options());
      if (mine !== turn) return;
      loading = false;
      render(state);
    } catch (error) {
      if (mine !== turn) return;
      loading = false;
      render(null, `起動エラー — ${error.message}`);
    }
  });
  ui.step.addEventListener("click", () => render(debug.step(1)));
  // drive runs frame by frame (web/debug/session.mjs): 続ける to the end, ステップオーバー and
  // ステップアウト to where they go. While it runs, 続ける is 一時停止 and pauses any of them.
  async function drive(how) {
    const mine = turn;
    const last = debug.continue((state) => render(state), how);
    buttons();
    const state = await last;
    if (mine === turn) render(state);
  }
  ui.cont.addEventListener("click", () => (debug.running ? debug.pause() : drive("step")));
  ui.over.addEventListener("click", () => drive("over"));
  ui.out.addEventListener("click", () => drive("out"));
  const stop = (message) => {
    if (!debug.active && !loading) return;
    turn++;
    loading = false;
    debug.stop();
    render(debug.state, message);
  };
  ui.stop.addEventListener("click", () => stop("止めました"));
  for (const node of watch) {
    for (const type of ["input", "change"]) node.addEventListener(type, () => stop("コードか入力が変わったので止めました"));
  }
  ui.start.disabled = false;
  buttons();
  return {
    // redrawn tells that the preview now shows other data (the JSON of 魔法陣データ): a session of
    // the circle stops, since its segments are no longer the ones drawn. One of the code goes on.
    redrawn() {
      if (program?.kind === "circle") stop("魔法陣データを表示したので止めました");
    },
  };
}
