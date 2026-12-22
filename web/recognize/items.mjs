// The parts of the list under the paper (web/recognize/draw.mjs; ADR 0020, 段階 3): an element that was found, with
// the field for its text, a line that was not read, and what a person must see. Texts are never markup.
import { numbered } from "./row.mjs";

function element(name, attributes = {}, ...children) {
  const node = document.createElement(name);
  for (const [key, value] of Object.entries(attributes)) node.setAttribute(key, value);
  node.append(...children);
  return node;
}

function button(text, press, attributes = {}) {
  const node = element("button", { type: "button", ...attributes }, text);
  node.addEventListener("click", press);
  return node;
}

// note is something to see: kind "stop" for what must be mended first, "look" for what may be right, "plain" for how it was read.
export const note = (text, kind) => element("li", { class: kind }, `${{ stop: "✕ ", look: "? ", plain: "" }[kind]}${text}`);

// leftoverItem shows a line that was not read, and offers to take it away.
export const leftoverItem = (name, why, picture, erase) =>
  element("li", { class: "stop leftover" }, picture, element("span", {}, element("strong", {}, name), ` ${why}`), button("この線を消す", erase, { "aria-label": `${name} の線を消す` }));

// foundItem builds the item of row: {item, input}. on has picture (what was drawn), text (null for no field) and
// what a person can do: typed(text), choose(), entered() for Enter, show() and erase().
export function foundItem(row, on) {
  const name = numbered(row);
  const show = button(on.picture, on.show, { class: "picture", "aria-label": `${name} を図で見る` });
  const label = element("span", { class: "of" }, element("strong", {}, name));
  const item = element("li", { "data-id": row.id, tabindex: "-1" }, show);
  let input = null;
  if (on.text === null) {
    item.append(element("div", { class: "text" }, label, element("small", {}, "中心に何も書いていないので、文は要りません")));
  } else {
    input = element("input", { type: "text", "aria-label": `${name} の文`, spellcheck: "false", autocomplete: "off", autocapitalize: "off", placeholder: row.kind === "circle" ? "例: FUNC f(n Int) Int" : "例: print(1)" });
    input.value = on.text;
    input.addEventListener("input", () => on.typed(input.value));
    input.addEventListener("keydown", (event) => {
      if (event.key !== "Enter" || event.isComposing) return;
      event.preventDefault();
      on.entered();
    });
    item.append(element("div", { class: "text" }, label, input));
  }
  if (row.kind === "segment") item.append(button("線を消す", on.erase, { "aria-label": `${name} の線を消す` }));
  if (row.doubts.length) item.append(element("ul", { class: "why" }, ...row.doubts.map((d) => element("li", {}, `? ${d.text}`))));
  item.addEventListener("focusin", on.choose);
  return { item, input };
}
