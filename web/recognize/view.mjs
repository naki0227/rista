// The confirmation screen (ADR 0020, 段階 2, 試案): a reading is drawn and listed in the order it is read, a
// person confirms every element, and only then can it run (D0020-1). The rules are in draft.mjs; this file
// shows them. The WASM of the gate is loaded by the first reading, not with the page.
//
// Nothing is confirmed by accident. The gate holds the page for up to some seconds, and what is pressed in
// that time arrives after its answer, so 確認した is off until the answer has been painted. The focus moves
// by itself only from the button that was pressed, and to a row, never to a checkbox: neither Enter nor a
// space typed elsewhere confirms or runs anything. The row in use stays where it is in the window.
import { parseCircle } from "../circle.mjs";
import { createDraft } from "./draft.mjs";
import { drawDraft } from "./drawing.mjs";
import { fitFields, makeRow, nameOf, updateRow } from "./row.mjs";
import { EARLY, answerText, leftText, rowOfError } from "./said.mjs";
import { samples } from "./samples.mjs";
import { createToggle } from "./toggle.mjs";

const TYPING_MS = 400; // the gate holds the page while it checks, so it waits for a pause in typing
const OPTIONS = { pack: "latin" }; // as the JSON field of the page

// afterPaint calls then when what was changed just now is on the screen and the presses made before are over.
const afterPaint = (then) => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(then, 0)));

// attachConfirmation wires the panel root and returns {open, close} for a reading that was drawn by hand
// (draw.mjs). gate checks readings (gate.mjs), rista runs a circle (web/wasm.mjs), stdin is the page's input,
// and show(target, run, label) writes a result as the page does.
export function attachConfirmation({ root, gate, rista, stdin, show }) {
  const $ = (id) => root.querySelector(`#recognize-${id}`);
  const [source, status, retry, zoom, back, screen, svg, table, program, left, runButton, result, redraw, overlay, notes] =
    ["source", "status", "retry", "zoom", "back", "screen", "canvas", "table", "program", "left", "run", "result", "redraw", "ink", "notes"].map($);
  const body = table.tBodies[0];
  let draft = null;
  let drawn = null; // what draw.mjs opened (open, below), also while the gate checks it
  let cells = new Map(); // key -> the parts of a row that change
  let chosen = null;
  let turn = 0; // a new reading, a change or a cancel makes what was awaited before it stale
  let timer;
  let cancelled = 0; // confirmations that went since the last answer
  let painted = false; // the last answer of the gate is on the screen
  let early = false; // 確認した was pressed while the gate was checking

  function tell(text, error = false) {
    if (status.textContent !== text) status.textContent = text;
    status.classList.toggle("error", error);
  }

  function addRow(row) {
    const parts = makeRow(row, draft.rows.find((r) => r.key === row.parent), {
      change: (text, typed) => change(row, text, typed ? TYPING_MS : 0),
      confirm: (on) => confirm(row, on),
      early: () => refuseEarly(),
      choose: () => choose(row.key),
      show: () => showInDrawing(row),
    });
    cells.set(row.key, parts);
    return parts.tr;
  }

  const [close, over] = [zoom, overlay].map((button) => createToggle(button, () => draw()));
  const draw = () => drawDraft(svg, draft, chosen, close.isOn(), over.isOn() ? drawn?.ink : "");

  function choose(key) {
    if (chosen === key) return;
    cells.get(chosen)?.tr.classList.remove("chosen");
    chosen = key;
    cells.get(key).tr.classList.add("chosen");
    draw();
  }

  // On a narrow window the drawing is above the table, not beside it: one button goes there, one comes back.
  function showInDrawing(row) {
    choose(row.key);
    back.focus({ preventScroll: true });
    svg.parentElement.scrollIntoView(); // begins with the drawing
  }

  function goToRow(key) {
    const tr = cells.get(key)?.tr;
    tr?.focus({ preventScroll: true });
    tr?.scrollIntoView({ block: "center" });
  }

  // steady does update and leaves the row in use where it was in the window, if any of it is seen: the texts above
  // it change their height, and the next press must not meet another row.
  function steady(update) {
    const tr = cells.get(chosen)?.tr;
    const { top, bottom } = tr?.getBoundingClientRect() ?? {};
    update();
    if (tr && bottom > 0 && top < window.innerHeight) window.scrollBy(0, tr.getBoundingClientRect().top - top);
  }

  const fit = () => fitFields([...cells.values()].map((c) => c.input), table.parentElement);

  // refresh shows the state of the draft. texts tells whether a text or what is said about one may have changed.
  function refresh(texts = true) {
    const ready = draft.phase === "ready";
    for (const row of draft.rows) updateRow(cells.get(row.key), row, draft, ready && painted);
    if (texts) fit();
    draw();
    program.textContent = draft.program;
    runButton.disabled = draft.runnable() === null;
    left.textContent = leftText(draft);
  }

  // answered shows what the gate said, and lets 確認した be pressed once that is on the screen.
  function answered() {
    const mine = turn;
    painted = false;
    refresh();
    report();
    afterPaint(() => {
      if (mine !== turn) return;
      painted = true;
      // Only this: drawing again would take away what a person is pressing in the drawing.
      for (const { box } of cells.values()) box.disabled = draft.phase !== "ready";
    });
  }

  function refuseEarly() {
    const checking = draft.phase === "checking";
    if (!checking && draft.phase !== "ready") return;
    if (checking) early = true; // said again with the answer
    if (!status.textContent.includes(EARLY)) steady(() => (status.textContent += EARLY));
  }

  // focusFirst puts the focus on the row of the first element that is not confirmed, or of the one that is
  // refused, or on 取り消す; never on a checkbox or 実行. It does nothing when the person has gone elsewhere
  // since pressed was pressed. What the gate said comes to the top of the window, with the drawing under it.
  function focusFirst(pressed) {
    if (![pressed, document.body, null].includes(document.activeElement)) return;
    const row = draft.rows.find((r) => (draft.phase === "rejected" ? r.reasons.length : !draft.isConfirmed(r.key)));
    (cells.get(row?.key)?.tr ?? $("cancel")).focus({ preventScroll: true });
    status.scrollIntoView();
  }

  function report() {
    const { text, error } = answerText(draft, early, cancelled);
    cancelled = 0;
    early = false;
    tell(text, error);
  }

  // ask hands reading to the gate and gives its answer to then, unless something newer came first.
  async function ask(reading, then, fail) {
    const mine = ++turn;
    await new Promise((done) => setTimeout(done, 20)); // let the page show what it is doing
    if (mine !== turn) return;
    try {
      const answer = await gate.check(reading, OPTIONS);
      if (mine === turn) then(answer);
    } catch (error) {
      if (mine === turn) fail(error.message);
    }
  }

  function recheck(then = () => {}) {
    const asked = draft.revision;
    return ask(draft.reading(), (answer) => {
      cancelled += draft.answered(asked, answer);
      steady(answered);
      then();
      retry.hidden = true; // not before: it may have the focus
    }, (why) => {
      draft.failed(asked, why);
      steady(() => {
        retry.hidden = false;
        refresh();
        tell(`検査できませんでした — ${why}。実行はできません。`, true);
      });
    });
  }

  function change(row, text, wait) {
    if (draft.textOf(row) === text) return;
    clearTimeout(timer);
    turn++;
    cancelled += draft.setText(row.key, text);
    drawn?.changed(row.id, text);
    choose(row.key);
    steady(() => {
      result.textContent = "";
      refresh();
      tell(`${nameOf(row)} を書き換えました。${cancelled ? `確認を ${cancelled} 個取り消しました。` : ""}検査しています…`);
    });
    timer = setTimeout(() => recheck(), wait);
  }

  function confirm(row, on) {
    choose(row.key);
    draft.confirm(row.key, on);
    steady(() => {
      if (!on) result.textContent = "";
      refresh(false);
      tell(`${nameOf(row)} ${on ? "を確認しました" : "の確認を外しました"}。${draft.left ? `残り ${draft.left} 個です。` : "すべて確かめました。実行できます。"}`);
    });
  }

  function clear() {
    const from = drawn;
    clearTimeout(timer);
    turn++;
    draft = null;
    drawn = null;
    chosen = null;
    cancelled = 0;
    early = false;
    cells = new Map();
    body.replaceChildren();
    svg.replaceChildren();
    program.textContent = "";
    result.textContent = "";
    runButton.disabled = true;
    retry.hidden = true;
    screen.hidden = true;
    from?.gone();
  }

  // load asks the gate about the reading of the JSON field, or of from (what draw.mjs opened), and shows it.
  function load(pressed, from = null) {
    clear();
    drawn = from;
    over.set(true); // off for the drawing before is not off for this one
    const { circle: given, error } = from ? { circle: from.reading } : parseCircle(source.value);
    if (error) return tell(`読み取りを読めません — ${error}`, true);
    tell("検査しています…（最初は確認用の WASM を読み込みます）");
    return ask(given, (answer) => {
      if (answer.error) return tell(`読み取りを読めません — ${answer.error}`, true);
      draft = createDraft(given);
      draft.answered(draft.revision, answer);
      body.replaceChildren(...draft.rows.map(addRow));
      for (const part of [redraw, overlay]) part.hidden = !drawn;
      notes.replaceChildren(...(drawn?.notes ?? []).map((text) => Object.assign(document.createElement("li"), { textContent: text })));
      screen.hidden = false;
      answered();
      focusFirst(pressed);
    }, (why) => tell(`確認用の WASM を使えません — ${why}。確認も実行もできません。もう一度押すと、やり直します。`, true));
  }

  $("load").addEventListener("click", () => load($("load")));
  for (const button of root.querySelectorAll("[data-sample]")) {
    button.addEventListener("click", () => {
      source.value = JSON.stringify(samples[button.dataset.sample], null, 2);
      load(button);
    });
    button.disabled = false;
  }
  $("load").disabled = false;
  retry.addEventListener("click", () => {
    clearTimeout(timer);
    tell("検査しています…");
    recheck(() => focusFirst(retry));
  });
  $("cancel").addEventListener("click", () => {
    const mended = draft.revision > 0;
    const from = drawn;
    clear();
    tell(`取り消しました。何も実行していません。${!mended ? "" : from ? "画面で書き換えた文は、描いた所の欄に入っています。" : "画面で書き換えた文は、JSON の欄に戻していません。"}`);
    if (from) from.cancelled();
    else $("load").focus();
  });
  redraw.addEventListener("click", () => {
    const from = drawn;
    clear();
    tell("描いた所に戻りました。何も実行していません。");
    from.back();
  });
  back.addEventListener("click", () => goToRow(chosen ?? draft.rows[0]?.key));
  window.addEventListener("resize", () => steady(fit));
  // A press on an element of the drawing goes to its row.
  svg.addEventListener("click", (event) => {
    const id = event.target.closest?.("[data-id]")?.dataset.id;
    const row = draft?.rows.find((r) => r.id === id);
    if (row) goToRow(row.key);
  });
  runButton.addEventListener("click", () => {
    const diagram = draft?.runnable();
    if (!diagram) return;
    const run = rista.runCircle(diagram, stdin.value, OPTIONS);
    show(result, run, "確かめた魔法陣の実行");
    if (!run.error) return tell("実行しました。");
    const at = rowOfError(draft, run.error);
    if (at) choose(at.key);
    tell(`実行は${at ? `${nameOf(at)} で` : ""}誤りになりました — ${run.error}`, true);
  });

  return {
    // open shows a reading that was drawn, as if it came from the JSON field. from has the reading, the ink that
    // lies under it, the notes to show, the button pressed, and what draw.mjs does about what happens here:
    // changed(id, text) for a text, gone() when the reading is left in any way, and after it back() or
    // cancelled() when the person asked for that. It resolves to {shown: true}, to {why} when there is nothing
    // to confirm, or to {} when the reading was left meanwhile.
    async open(from) {
      root.open = true;
      await load(from.pressed, from);
      if (drawn !== from) return {};
      return draft ? { shown: true } : { why: status.textContent };
    },
    // close drops a reading that was drawn, also one that the gate is checking, and says why. It leaves a
    // reading of the JSON field alone.
    close(why) {
      if (!drawn) return;
      clear();
      tell(why);
    },
  };
}
