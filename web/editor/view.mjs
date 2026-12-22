// The editor screen of magic circles (docs/adr/0017-spatial-editor.md, 段階 6, 試案). It edits a diagram
// taken from the code's drawing or from the JSON of 魔法陣データ with the operations of ops.mjs, keeps the
// steps in a History, and runs the drawing with the page's WASM. It saves and opens files in the format
// that ADR 0017 proposes (file.mjs); the format is a draft until the owner answers questions 1, 2 and 14.
// The drawing can also go back to the JSON field.
//
// A drag moves a statement along its circle, the start marker ᛭ round its circle, or a circle with all it
// holds; the drawing follows the pointer as long as the operation is accepted, and a refusal is shown while
// the last accepted place stays. Letting go makes one step of undo. With the drawing focused, ← and → turn
// the chosen statement by 5°, and Delete removes what is chosen; Ctrl+Z and Ctrl+Shift+Z (or Ctrl+Y)
// undo and redo anywhere in the panel but in a text field. The rectangle of a STRUCT and its fields are
// chosen, rewritten, removed and scaled with the same buttons, and a drag moves the rectangle; chosen.mjs
// has their operations and the buttons that only they have (add a rectangle or a field, move a field).
import { renderCircle } from "../circle.mjs";
import { clockwiseDeg } from "../geometry.mjs";
import { History } from "./history.mjs";
import * as ops from "./ops.mjs";
import { moveRect } from "./rects.mjs";
import { attachRectButtons, describe, edits, textOf } from "./chosen.mjs";
import { EditError, structure } from "./structure.mjs";
import { attachPalette } from "./palette.mjs";
import { added, asDiagram, find, freeAngle } from "./place.mjs";
import { EXTENSION, MAX_BYTES, parseCircleFile, serializeCircleFile } from "./file.mjs";
import { refusal } from "./words.mjs";

const STEP_DEG = 5; // a key press
const TURN_DEG = 15; // the buttons that turn the whole drawing
const SCALE = 1.1;

// attachEditor wires the panel root. codeDiagram returns the drawing of the code, or null when the code has
// an error; codeOptions are the options the code runs with (its pack). show(target, run, label) prints a run.
// codeHeader is the IF/ELSE/FOR pattern of the code's pack (packs.mjs), for drawing its links; packIDs the
// IDs of the packs the page knows, for a file.
export function attachEditor({ root, rista, stdin, codeDiagram, codeOptions, codeHeader, packIDs, circleSource, show }) {
  const $ = (id) => root.querySelector(`#edit-${id}`);
  const svg = $("canvas");
  const message = $("message");
  const text = $("text");
  const palette = attachPalette($, text);
  let history = null;
  let options = {}; // the pack the drawing is written in
  let header; // its IF/ELSE/FOR pattern; latin when undefined
  let chosen = null; // an ID of the present drawing, or null
  let view = null; // the viewBox kept while editing, so that the drawing does not jump
  let drag = null;
  let loads = 0; // counts loads and edits, so that a file that opens late does not overwrite a newer drawing

  function tell(what) {
    message.textContent = what instanceof EditError ? refusal(what) : what;
    message.classList.toggle("error", what instanceof EditError);
  }

  function paint(d) {
    renderCircle(svg, d, header);
    if (view) svg.setAttribute("viewBox", view);
    else view = svg.getAttribute("viewBox");
    if (!chosen) return;
    const it = find(d, chosen);
    const marks = svg.querySelectorAll(`[data-id="${CSS.escape(chosen)}"]${it?.segment || it?.field ? ":not(g)" : ":is(g.circle, g.rect)"}`);
    for (const m of marks) m.classList.add("chosen");
  }

  function render() {
    const d = history?.present;
    if (d && chosen && !find(d, chosen)) chosen = null;
    if (d) paint(d);
    else svg.replaceChildren();
    const it = d && chosen ? find(d, chosen) : null;
    $("chosen").textContent = describe(it, chosen);
    const whole = it && !it.segment && !it.field;
    const on = {
      undo: history?.canUndo, redo: history?.canRedo, "to-json": d, save: d, run: d, fit: d, "turn-left": d, "turn-right": d,
      "zoom-in": d, "zoom-out": d, "add-root": d, "add-segment": it?.circle, "add-child": it?.circle, "set-text": it, remove: it,
      grow: whole, shrink: whole, "add-rect": it?.circle, "add-field": it?.rect, "field-up": it?.field, "field-down": it?.field,
    };
    for (const [id, enabled] of Object.entries(on)) $(id).disabled = !enabled;
  }

  // choose selects id and puts its text (or a circle's signature) in the text field.
  function choose(id) {
    chosen = id;
    const it = find(history?.present, id);
    if (it) text.value = textOf(it);
    render();
  }

  // apply runs an operation on the present drawing: one step of undo, or a refusal and no change.
  function apply(op, label, { coalesce = null } = {}) {
    try {
      const before = history.present;
      const next = op(before);
      history.commit(next, { label, coalesce });
      loads++;
      tell(`${label}しました`);
      const fresh = added(before, next);
      if (fresh) chosen = fresh;
      render();
      return true;
    } catch (error) {
      if (!(error instanceof EditError)) throw error;
      tell(error);
      return false;
    }
  }

  function load(d, how, pattern, label) {
    const diagram = asDiagram(d);
    if (!diagram) return tell("魔法陣データは {circles: [...]} か円1つの形で書いてください");
    try {
      structure(diagram);
    } catch (error) {
      if (!(error instanceof EditError)) throw error;
      return tell(error);
    }
    history = new History(structuredClone(diagram));
    loads++;
    options = how;
    header = pattern;
    palette.show(options.pack ?? "latin");
    chosen = null;
    view = null;
    tell(`${label}を読み込みました`);
    render();
  }

  // The circle that an addition goes into: the chosen circle, or the circle of the chosen statement.
  const circleOfChosen = () => find(history.present, chosen)?.circle.id;

  $("from-code").addEventListener("click", () => {
    const d = codeDiagram();
    if (!d) return tell("コードに誤りがあるので、図にできません");
    load(structuredClone(d), codeOptions(), codeHeader(), "コードの魔法陣");
  });
  $("from-json").addEventListener("click", () => {
    try {
      load(JSON.parse(circleSource.value), {}, undefined, "JSON の魔法陣");
    } catch (error) {
      if (!(error instanceof SyntaxError)) throw error;
      tell(`JSON — ${error.message}`);
    }
  });
  $("to-json").addEventListener("click", () => {
    circleSource.value = JSON.stringify(history.present, null, 2);
    tell(options.pack && options.pack !== "latin" ? "JSON 欄に書き出しました（JSON 欄はラテン文字のパックで読みます）" : "JSON 欄に書き出しました");
  });
  // A file (file.mjs; ADR 0017 Q1・Q2): it opens only in the pack the page is in (a file in another pack
  // is refused with words that name both), and the drawing keeps the pack it was saved in.
  $("save").addEventListener("click", () => {
    const pack = options.pack ?? "latin";
    let text;
    try {
      text = serializeCircleFile(history.present, pack);
    } catch (error) {
      if (!(error instanceof EditError)) throw error;
      return tell(error);
    }
    const a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob([text], { type: "application/json" }));
    a.download = `circle${EXTENSION}`;
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 60_000); // not at once: a browser may still be reading it
    tell(`ファイル circle${EXTENSION} に保存しました（パック ${pack}）`);
  });
  $("open").addEventListener("change", async () => {
    const file = $("open").files[0];
    $("open").value = "";
    if (!file) return;
    if (file.size > MAX_BYTES) return tell(new EditError(`the file is larger than ${MAX_BYTES} bytes`));
    const mine = ++loads;
    try {
      const read = await file.text();
      if (mine !== loads) return; // a newer file, load or edit came while this one was read
      const { pack, diagram } = parseCircleFile(read, packIDs(), codeOptions().pack);
      load(diagram, { pack }, codeHeader(), `ファイル ${file.name}（パック ${pack}）`);
    } catch (error) {
      if (!(error instanceof EditError)) throw error;
      if (mine === loads) tell(error);
    }
  });
  $("undo").addEventListener("click", () => (history.undo(), tell("元に戻しました"), render()));
  $("redo").addEventListener("click", () => (history.redo(), tell("やり直しました"), render()));
  $("fit").addEventListener("click", () => ((view = null), render()));
  $("turn-left").addEventListener("click", () => apply((d) => ops.rotateAll(d, -TURN_DEG), `全体を左に ${TURN_DEG}° 回`));
  $("turn-right").addEventListener("click", () => apply((d) => ops.rotateAll(d, TURN_DEG), `全体を右に ${TURN_DEG}° 回`));
  $("zoom-in").addEventListener("click", () => apply((d) => ops.scaleAll(d, SCALE), "全体を拡大"));
  $("zoom-out").addEventListener("click", () => apply((d) => ops.scaleAll(d, 1 / SCALE), "全体を縮小"));
  $("grow").addEventListener("click", () => apply(...edits(find(history.present, chosen), chosen).resize(SCALE)));
  $("shrink").addEventListener("click", () => apply(...edits(find(history.present, chosen), chosen).resize(1 / SCALE)));
  $("add-segment").addEventListener("click", () => {
    const id = circleOfChosen();
    apply((d) => ops.addSegment(d, id, freeAngle(d, id), text.value), "文を足");
  });
  $("add-child").addEventListener("click", () => {
    const id = circleOfChosen();
    const r = find(history.present, id).circle.radius / 4;
    apply((d) => ops.addChild(d, id, freeAngle(d, id), r), "子の円を足");
  });
  $("add-root").addEventListener("click", () => {
    // Right of everything, as large as the largest circle.
    const cs = history.present.circles;
    const r = cs.length ? Math.max(...cs.map((c) => c.radius)) : 100;
    const x = cs.length ? Math.max(...cs.map((c) => c.center.x + c.radius)) + 1.5 * r : 0;
    const y = cs.length ? cs[0].center.y : 0;
    if (apply((d) => ops.addRoot(d, { x, y }, r), "外側の円を足")) (view = null), render();
  });
  $("set-text").addEventListener("click", () => apply(...edits(find(history.present, chosen), chosen, text.value).write));
  const remove = () => {
    const it = find(history.present, chosen);
    if (it) apply(...edits(it, chosen).remove);
  };
  attachRectButtons($, apply, () => ({ it: find(history.present, chosen), id: chosen, text: text.value }));
  $("remove").addEventListener("click", remove);
  $("run").addEventListener("click", () => {
    const run = rista.runCircle(history.present, stdin.value, options);
    $("linear").textContent = run.linear ?? "";
    show($("result"), run, "編集した魔法陣の実行");
  });

  root.addEventListener("keydown", (event) => {
    if (!history || /^(INPUT|TEXTAREA|SELECT)$/.test(event.target.tagName)) return;
    if (drag) return event.preventDefault(); // a key while the button is down would be lost by the drop
    const key = event.key.toLowerCase();
    if ((event.ctrlKey || event.metaKey) && (key === "z" || key === "y")) {
      event.preventDefault();
      if (key === "y" || event.shiftKey) history.redo();
      else history.undo();
      render();
    }
  });
  svg.addEventListener("keydown", (event) => {
    const it = history && find(history.present, chosen);
    if (!it || drag) return;
    if (event.key === "Delete" || event.key === "Backspace") {
      event.preventDefault();
      remove();
    } else if (it.segment && (event.key === "ArrowLeft" || event.key === "ArrowRight")) {
      event.preventDefault();
      const deg = clockwiseDeg(it.circle.center, it.circle.start, it.segment) + (event.key === "ArrowRight" ? STEP_DEG : -STEP_DEG);
      apply((d) => ops.moveSegment(d, chosen, deg), "文を動か", { coalesce: `key:${chosen}` });
    }
  });

  // Dragging. The point is in the drawing's coordinates.
  const point = (event) => new DOMPoint(event.clientX, event.clientY).matrixTransform(svg.getScreenCTM().inverse());
  svg.addEventListener("pointerdown", (event) => {
    if (!history || event.button !== 0) return;
    const g = event.target.closest?.("g.circle, g.rect");
    if (!g) return choose(null);
    const own = event.target.getAttribute("data-id");
    const rect = g.matches("g.rect");
    if (rect && own) return choose(own), svg.focus({ preventScroll: true }); // a field is chosen, not dragged
    const kind = rect ? "rect" : own ? "segment" : event.target.classList.contains("start") ? "start" : "circle";
    const id = own ?? g.dataset.id;
    choose(kind === "segment" ? id : g.dataset.id);
    drag = { kind, id, base: history.present, from: point(event), x: event.clientX, y: event.clientY, next: null };
    svg.setPointerCapture(event.pointerId);
    svg.focus({ preventScroll: true });
  });
  svg.addEventListener("pointermove", (event) => {
    if (!drag || (!drag.next && Math.hypot(event.clientX - drag.x, event.clientY - drag.y) < 3)) return;
    const p = point(event);
    const { kind, id, base } = drag;
    try {
      if (kind === "circle" || kind === "rect") drag.next = (kind === "rect" ? moveRect : ops.moveCircle)(base, id, p.x - drag.from.x, p.y - drag.from.y);
      else {
        const c = find(base, id).circle;
        const deg = clockwiseDeg(c.center, c.start, p);
        drag.next = kind === "segment" ? ops.moveSegment(base, id, deg) : ops.moveStart(base, id, deg);
      }
      tell("");
    } catch (error) {
      if (!(error instanceof EditError)) throw error;
      tell(error);
    }
    if (drag.next) paint(drag.next);
  });
  const drop = (keep) => {
    if (!drag) return;
    const { kind, next, base } = drag;
    drag = null;
    // Only onto the drawing the drag started from: anything that changed it meanwhile wins (review, 2026-12-09).
    if (keep && next && history.present === base) {
      history.commit(next, { label: "動かす" });
      loads++;
      tell(`${{ segment: "文", start: "᛭ ", rect: "四角形" }[kind] ?? "円"}を動かしました`);
    }
    render();
  };
  // The focus is given again when the button is let go, for the keys: the press redraws the drawing, and WebKit
  // then takes the focus away, since the mousedown goes to the text that is no longer there (CI, 2026-12-22).
  svg.addEventListener("pointerup", () => (svg.focus({ preventScroll: true }), drop(true)));
  svg.addEventListener("pointercancel", () => drop(false));
  $("from-code").disabled = false;
  $("from-json").disabled = false;
  render();
}
