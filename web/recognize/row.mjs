// The row of one element in the table of the confirmation screen (web/recognize/view.mjs; ADR 0020, 段階 2).
// It is built once and then its parts change, so that typing is not disturbed and the focus stays. Every text
// is set with textContent or as the value of a field, never as markup.
import { unseen } from "./draft.mjs";

const KINDS = { circle: "円", segment: "文", rect: "四角形", field: "欄" };
const STATES = { checking: "… 検査中", error: "✕ 読めません", failed: "✕ 検査できません" };

// element makes an element; children that are texts become text nodes.
function element(name, attributes = {}, ...children) {
  const node = document.createElement(name);
  for (const [key, value] of Object.entries(attributes)) node.setAttribute(key, value);
  node.append(...children);
  return node;
}

export const nameOf = (row) => `${KINDS[row.kind]} ${row.id || "（ID なし）"}`;

// numbered names an element by its place in the reading order, which stands at it on the paper (paper.mjs) and in
// the first column of the table here. The IDs that the recognizer gives are not on the paper.
export const numbered = (row) => `${KINDS[row.kind]} ${row.path}`;

// doubtText says a doubt of a reading about row; web/recognize/found.mjs says it too.
export function doubtText(row, doubt) {
  if (doubt.kind === "extra") return "この文は余分かもしれません";
  const where = row.kind === "circle" ? `᛭ から時計回りに ${Math.round(doubt.at * 360)}° の所` : `上から ${Math.round(doubt.at * 100)}% の所`;
  return `${where}に、文が足りないかもしれません`;
}

// makeRow builds the row of an element. on has what a person can do with it: change(text, typed),
// confirm(checked), early() for a press on 確認した while that is off, choose() and show().
export function makeRow(row, parent, on) {
  const name = nameOf(row);
  // A field that grows with its text (fitFields): a text cut off at the edge would be confirmed unseen.
  const input = element("textarea", { rows: "1", "aria-label": `${name} の文`, spellcheck: "false", autocomplete: "off", autocapitalize: "off" });
  if (row.kind === "circle") input.placeholder = "関数の円なら署名";
  input.addEventListener("keydown", (event) => event.key === "Enter" && !event.isComposing && event.preventDefault());
  input.addEventListener("input", () => on.change(input.value, true));
  const candidates = row.candidates.map((text) => {
    const button = element("button", { type: "button" });
    button.addEventListener("click", () => on.change(text, false));
    return { text, button };
  });
  const box = element("input", { type: "checkbox", "aria-label": `${name} を確認した` });
  box.addEventListener("change", () => on.confirm(box.checked));
  const confirm = element("label", { class: "confirm" }, box, "確認した");
  // A press that began while 確認した was off confirms nothing, even if it ends after the answer is on the screen.
  // A click of the keyboard (detail 0) has no such beginning.
  let began = false;
  confirm.addEventListener("pointerdown", () => (began = box.disabled));
  confirm.addEventListener("click", (event) => {
    if (!box.disabled && !(began && event.detail > 0)) return;
    event.preventDefault();
    on.early();
  });
  const state = element("span", { class: "state", id: `recognize-state-${row.key}` });
  const why = element("ul", { class: "why", id: `recognize-why-${row.key}` });
  box.setAttribute("aria-describedby", `${state.id} ${why.id}`);
  const show = element("button", { type: "button", class: "narrow", "aria-label": `${name} を図で見る` }, "図で見る");
  show.addEventListener("click", on.show);
  const doubts = element("td", { role: "cell" });
  const text = element("td", { role: "cell" }, input);
  if (candidates.length > 1) text.append(element("div", { class: "candidates", role: "group", "aria-label": `${name} の候補` }, "候補:", ...candidates.map((c) => c.button)));
  const tr = element("tr", { role: "row", tabindex: "-1", "data-key": row.key },
    element("td", { role: "cell" }, row.path),
    element("th", { role: "rowheader", scope: "row" }, element("strong", {}, name),
      element("small", {}, `${row.kind === "circle" ? "᛭ の位置と中の順も。" : ""}${parent ? `${nameOf(parent)} の中` : "いちばん外"}`)),
    text, doubts, element("td", { role: "cell" }, confirm, state, show));
  tr.addEventListener("focusin", on.choose);
  return { tr, input, candidates, box, state, why, doubts };
}

// updateRow shows what draft says about row. open tells whether elements can be confirmed now.
export function updateRow({ tr, input, candidates, box, state, why, doubts }, row, draft, open) {
  const text = draft.textOf(row);
  const done = draft.isConfirmed(row.key);
  if (input !== document.activeElement || input.value !== text) input.value = text;
  for (const c of candidates) {
    // Not ✓, which means confirmed on this screen.
    c.button.textContent = `${c.text === text ? "● " : ""}${c.text || "（なし）"}`;
    c.button.setAttribute("aria-pressed", String(c.text === text));
  }
  box.checked = done;
  box.disabled = !open;
  const bad = draft.phase === "rejected" && row.reasons.length > 0;
  state.textContent = bad ? "✕ 実行できない原因" : (STATES[draft.phase] ?? (done ? "✓ 確認済み" : "? 未確認"));
  tr.classList.toggle("done", draft.phase === "ready" && done);
  const hidden = unseen(text);
  const lines = [
    ...(hidden.length ? [element("li", { class: "doubt" }, `見えない文字か、空白と見分けにくい文字があります: ${hidden.join(" ")}`)] : []),
    ...row.doubts.map((d) => element("li", { class: "doubt" }, doubtText(row, d))),
    ...row.reasons.map((r) => element("li", { lang: "en" }, r)), // the gate's words, not translated (試案)
  ];
  why.replaceChildren(...lines);
  doubts.replaceChildren(...(lines.length ? [why] : []));
}

// fitFields makes every field as high as its text. All are measured before any is set: one layout, not one each.
// box, which is around them, keeps its height meanwhile: a page that shrinks for a moment is scrolled by the browser.
export function fitFields(inputs, box) {
  box.style.minHeight = `${box.offsetHeight}px`;
  for (const input of inputs) input.style.height = "auto";
  const heights = inputs.map((input) => input.scrollHeight + input.offsetHeight - input.clientHeight);
  inputs.forEach((input, i) => (input.style.height = `${heights[i]}px`));
  box.style.minHeight = "";
}
