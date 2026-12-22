// The confirmation screen (ADR 0020, 段階 2, 試案): a reading is drawn and listed in the order it is read, a
// person confirms every element, and only then can it run (D0020-1). The rules are in draft.mjs; this file
// shows them. The WASM of the gate is loaded by the first reading, not with the page.
//
// Every text of a reading is set with textContent or as the value of a field, never as markup. The fields
// are in no form and confirming is a checkbox, so Enter never confirms or runs anything by itself; after a
// load the focus is on an element that is not confirmed.
import { parseCircle } from "../circle.mjs";
import { createDraft, unseen } from "./draft.mjs";
import { drawDraft } from "./drawing.mjs";
import { createGate } from "./gate.mjs";
import { samples } from "./samples.mjs";

const TYPING_MS = 400; // the gate holds the page while it checks, so it waits for a pause in typing
const OPTIONS = { pack: "latin" }; // as the JSON field of the page
const KINDS = { circle: "円", segment: "文", rect: "四角形", field: "欄" };
const STATES = { checking: "… 検査中", error: "✕ 読めません", failed: "✕ 検査できません" };

// element makes an element; children that are texts become text nodes.
function element(name, attributes = {}, ...children) {
  const node = document.createElement(name);
  for (const [key, value] of Object.entries(attributes)) node.setAttribute(key, value);
  node.append(...children);
  return node;
}

const nameOf = (row) => `${KINDS[row.kind]} ${row.id || "（ID なし）"}`;

function doubtText(row, doubt) {
  if (doubt.kind === "extra") return "この文は余分かもしれません";
  const where = row.kind === "circle" ? `᛭ から時計回りに ${Math.round(doubt.at * 360)}° の所` : `上から ${Math.round(doubt.at * 100)}% の所`;
  return `${where}に、文が足りないかもしれません`;
}

// attachConfirmation wires the panel root. rista runs a circle (web/wasm.mjs), stdin is the page's input,
// and show(target, run, label) writes a result as the page does.
export function attachConfirmation({ root, wasmURL, rista, stdin, show }) {
  const $ = (id) => root.querySelector(`#recognize-${id}`);
  const [source, status, retry, zoom, screen, svg, table, program, left, runButton, result] =
    ["source", "status", "retry", "zoom", "screen", "canvas", "table", "program", "left", "run", "result"].map($);
  const body = table.tBodies[0];
  const gate = createGate(wasmURL);
  let draft = null;
  let cells = new Map(); // key -> the parts of a row that change
  let chosen = null;
  let turn = 0; // a new reading, a change or a cancel makes what was awaited before it stale
  let timer;
  let cancelled = 0; // confirmations that went since the last answer

  function tell(text, error = false) {
    if (status.textContent !== text) status.textContent = text;
    status.classList.toggle("error", error);
  }

  // makeRow builds the row of an element once; refresh changes its parts, so that typing is not disturbed.
  function makeRow(row) {
    const name = nameOf(row);
    const parent = draft.rows.find((r) => r.key === row.parent);
    // A field that grows with its text (fit): a text cut off at the edge would be confirmed unseen.
    const input = element("textarea", { rows: "1", "aria-label": `${name} の文`, spellcheck: "false", autocomplete: "off", autocapitalize: "off" });
    if (row.kind === "circle") input.placeholder = "関数の円なら署名";
    input.addEventListener("keydown", (event) => event.key === "Enter" && !event.isComposing && event.preventDefault());
    input.addEventListener("input", () => change(row, input.value, TYPING_MS));
    const candidates = row.candidates.map((text) => {
      const button = element("button", { type: "button" });
      button.addEventListener("click", () => change(row, text, 0));
      return { text, button };
    });
    const box = element("input", { type: "checkbox", "aria-label": `${name} を確認した` });
    box.addEventListener("change", () => confirm(row, box.checked));
    const state = element("span", { class: "state", id: `recognize-state-${row.key}` });
    const why = element("ul", { class: "why", id: `recognize-why-${row.key}` });
    box.setAttribute("aria-describedby", `${state.id} ${why.id}`);
    const doubts = element("td", { role: "cell" });
    const text = element("td", { role: "cell" }, input);
    if (candidates.length > 1) text.append(element("div", { class: "candidates", role: "group", "aria-label": `${name} の候補` }, "候補:", ...candidates.map((c) => c.button)));
    const tr = element("tr", { role: "row", tabindex: "-1", "data-key": row.key },
      element("td", { role: "cell" }, row.path),
      element("th", { role: "rowheader", scope: "row" }, element("strong", {}, name),
        element("small", {}, `${row.kind === "circle" ? "᛭ の位置と中の順も。" : ""}${parent ? `${nameOf(parent)} の中` : "いちばん外"}`)),
      text, doubts, element("td", { role: "cell" }, element("label", { class: "confirm" }, box, "確認した"), state));
    tr.addEventListener("focusin", () => choose(row.key));
    cells.set(row.key, { tr, input, candidates, box, state, why, doubts });
    return tr;
  }

  const draw = () => drawDraft(svg, draft, chosen, zoom.getAttribute("aria-pressed") === "true");

  function choose(key) {
    if (chosen === key) return;
    chosen = key;
    draw();
  }

  // fit makes every field as high as its text. All are measured before any is set: one layout, not one each.
  function fit() {
    const inputs = [...cells.values()].map((c) => c.input);
    for (const input of inputs) input.style.height = "auto";
    const heights = inputs.map((input) => input.scrollHeight + input.offsetHeight - input.clientHeight);
    inputs.forEach((input, i) => (input.style.height = `${heights[i]}px`));
  }

  function refresh() {
    const ready = draft.phase === "ready";
    for (const row of draft.rows) {
      const { tr, input, candidates, box, state, why, doubts } = cells.get(row.key);
      const text = draft.textOf(row);
      const done = draft.isConfirmed(row.key);
      if (input !== document.activeElement || input.value !== text) input.value = text;
      for (const c of candidates) {
        c.button.textContent = `${c.text === text ? "✓ " : ""}${c.text || "（なし）"}`;
        c.button.setAttribute("aria-pressed", String(c.text === text));
      }
      box.checked = done;
      box.disabled = !ready;
      const bad = draft.phase === "rejected" && row.reasons.length > 0;
      state.textContent = bad ? "✕ 実行できない原因" : (STATES[draft.phase] ?? (done ? "✓ 確認済み" : "? 未確認"));
      tr.classList.toggle("done", ready && done);
      const hidden = unseen(text);
      const lines = [
        ...(hidden.length ? [element("li", { class: "doubt" }, `見えない文字があります: ${hidden.join(" ")}`)] : []),
        ...row.doubts.map((d) => element("li", { class: "doubt" }, doubtText(row, d))),
        ...row.reasons.map((r) => element("li", { lang: "en" }, r)), // the gate's words, not translated (試案)
      ];
      why.replaceChildren(...lines);
      doubts.replaceChildren(...(lines.length ? [why] : []));
    }
    fit();
    draw();
    program.textContent = draft.program;
    const rest = draft.left;
    runButton.disabled = draft.runnable() === null;
    left.textContent = !ready ? "検査が通るまで、確認も実行もできません。" : rest > 0 ? `未確認: ${rest} 個（全 ${draft.rows.length} 個）。すべて確かめるまで実行できません。` : `${draft.rows.length} 個をすべて確かめました。実行できます。`;
  }

  // focusFirst puts the focus on the first element that is not confirmed, on the one that is refused, or on
  // 取り消す; never on 実行.
  function focusFirst() {
    const bad = draft.phase === "rejected" && draft.rows.find((r) => r.reasons.length);
    const open = draft.phase === "ready" && draft.rows.find((r) => !draft.isConfirmed(r.key));
    if (bad) cells.get(bad.key).tr.focus();
    else if (open) cells.get(open.key).box.focus();
    else $("cancel").focus();
  }

  function report() {
    const went = cancelled ? `書き換えで確認を ${cancelled} 個取り消しました。` : "";
    cancelled = 0;
    if (draft.phase === "error") return tell(`${went}この読み取りは読めません — ${draft.problem}`, true);
    if (draft.phase === "rejected") {
      const names = draft.rows.filter((r) => r.reasons.length).map(nameOf).join("、");
      return tell(`${went}この読み取りは実行できません${names ? `（${names}）` : ""} — ${draft.problem}`, true);
    }
    const asked = draft.rows.filter((r) => r.reasons.length).length;
    const found = asked ? `自動の検査で、疑いのある要素が ${asked} 個見つかりました。` : "自動の検査では疑いが見つかりませんでした。見落としが無いという意味ではありません。";
    tell(`${went}${found}図と見比べて、残り ${draft.left} 個を確かめてください。`);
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
    retry.hidden = true;
    return ask(draft.reading(), (answer) => {
      cancelled += draft.answered(asked, answer);
      refresh();
      report();
      then();
    }, (why) => {
      draft.failed(asked, why);
      retry.hidden = false;
      refresh();
      tell(`検査できませんでした — ${why}。実行はできません。`, true);
    });
  }

  function change(row, text, wait) {
    if (draft.textOf(row) === text) return;
    clearTimeout(timer);
    turn++;
    cancelled += draft.setText(row.key, text);
    result.textContent = "";
    refresh();
    tell(`${nameOf(row)} を書き換えました。${cancelled ? `確認を ${cancelled} 個取り消しました。` : ""}検査しています…`);
    timer = setTimeout(() => recheck(), wait);
  }

  function confirm(row, on) {
    draft.confirm(row.key, on);
    if (!on) result.textContent = "";
    refresh();
    tell(`${nameOf(row)} ${on ? "を確認しました" : "の確認を外しました"}。${draft.left ? `残り ${draft.left} 個です。` : "すべて確かめました。実行できます。"}`);
  }

  function clear() {
    clearTimeout(timer);
    turn++;
    draft = null;
    chosen = null;
    cancelled = 0;
    cells = new Map();
    body.replaceChildren();
    svg.replaceChildren();
    program.textContent = "";
    result.textContent = "";
    runButton.disabled = true;
    retry.hidden = true;
    screen.hidden = true;
  }

  function load() {
    clear();
    const { circle: given, error } = parseCircle(source.value);
    if (error) return tell(`読み取りを読めません — ${error}`, true);
    tell("検査しています…（最初は確認用の WASM を読み込みます）");
    return ask(given, (answer) => {
      if (answer.error) return tell(`読み取りを読めません — ${answer.error}`, true);
      draft = createDraft(given);
      draft.answered(draft.revision, answer);
      body.replaceChildren(...draft.rows.map(makeRow));
      screen.hidden = false;
      refresh();
      report();
      focusFirst();
    }, (why) => tell(`確認用の WASM を使えません — ${why}。確認も実行もできません。もう一度押すと、やり直します。`, true));
  }

  $("load").addEventListener("click", load);
  for (const button of root.querySelectorAll("[data-sample]")) {
    button.addEventListener("click", () => {
      source.value = JSON.stringify(samples[button.dataset.sample], null, 2);
      load();
    });
    button.disabled = false;
  }
  $("load").disabled = false;
  retry.addEventListener("click", () => {
    tell("検査しています…");
    recheck(focusFirst);
  });
  $("cancel").addEventListener("click", () => {
    clear();
    tell("取り消しました。何も実行していません。");
    $("load").focus();
  });
  zoom.addEventListener("click", () => {
    zoom.setAttribute("aria-pressed", String(zoom.getAttribute("aria-pressed") !== "true"));
    zoom.textContent = zoom.getAttribute("aria-pressed") === "true" ? "✓ 選んだ要素の円を拡大" : "選んだ要素の円を拡大";
    draw();
  });
  window.addEventListener("resize", fit);
  // A press on an element of the drawing goes to its row.
  svg.addEventListener("click", (event) => {
    const id = event.target.closest?.("[data-id]")?.dataset.id;
    const row = draft?.rows.find((r) => r.id === id);
    if (row) cells.get(row.key).tr.focus();
  });
  runButton.addEventListener("click", () => {
    const diagram = draft?.runnable();
    if (diagram) show(result, rista.runCircle(diagram, stdin.value, OPTIONS), "確かめた魔法陣の実行");
  });
}
