// What the editor screen can do with what is chosen (docs/adr/0017-spatial-editor.md, 段階 6, 試案): a
// circle, a statement, the rectangle of a STRUCT or a field of one (place.mjs find). view.mjs words the
// choice with describe, puts textOf in the text field, and runs the operations of edits; the buttons of
// rectangles are wired here. No DOM but the buttons given.
import * as ops from "./ops.mjs";
import * as rects from "./rects.mjs";
import { freeAngle } from "./place.mjs";

export function describe(it, id) {
  if (!it) return "（何も選んでいません）";
  if (it.segment) return `文 ${id}`;
  if (it.field) return `欄 ${id}（四角形 ${it.rect.id}）`;
  if (it.rect) return `四角形 ${id}（${it.rect.label}）`;
  return `円 ${id}${it.circle.label ? `（関数 ${it.circle.label}）` : ""}`;
}

// textOf is what the text field shows: a statement, a field, the label of a rectangle or the signature of
// a function circle.
export const textOf = (it) => (it.segment?.text ?? it.field?.text ?? it.rect?.label ?? it.circle.label) ?? "";

// edits returns, for what id names (it), the operation that writes text, the one that removes it, and the
// one that scales it (null for a statement or a field), each as [op(d), label] for apply.
export function edits(it, id, text) {
  if (it.segment) return { write: [(d) => ops.setText(d, id, text), "文を書き換え"], remove: [(d) => ops.removeSegment(d, id), "文を消"], resize: null };
  if (it.field) return { write: [(d) => rects.setFieldText(d, id, text), "欄を書き換え"], remove: [(d) => rects.removeField(d, id), "欄を消"], resize: null };
  if (it.rect) {
    return {
      write: [(d) => rects.setRectLabel(d, id, text), "四角形の見出しを書き換え"],
      remove: [(d) => rects.removeRect(d, id), "四角形を消"],
      resize: (factor) => [(d) => rects.resizeRect(d, id, factor), factor > 1 ? "四角形を大きく" : "四角形を小さく"],
    };
  }
  return {
    write: [(d) => ops.setLabel(d, id, text), text ? "関数の署名を書き換え" : "署名を消"],
    remove: [(d) => ops.removeCircle(d, id), "円を消"],
    resize: (factor) => [(d) => ops.resizeCircle(d, id, factor), factor > 1 ? "円を大きく" : "円を小さく"],
  };
}

// A new rectangle: the text field gives the label when it starts with STRUCT, and one field to edit.
const NEW_LABEL = "STRUCT Rec";
const NEW_FIELD = "x Int";

// attachRectButtons wires the buttons of rectangles. now() returns {d, it, id, text}: the present
// drawing, what is chosen (find) and its ID, and the text field's value.
export function attachRectButtons($, apply, now) {
  $("add-rect").addEventListener("click", () => {
    const { it, text } = now();
    const c = it.circle;
    const label = /^\s*STRUCT\s/.test(text) ? text : NEW_LABEL;
    // Half as large as a new child circle (radius / 4): a record of a line or two is small beside a block.
    apply((d) => rects.addRect(d, c.id, freeAngle(d, c.id), c.radius / 8, label, [NEW_FIELD]), "四角形（STRUCT）を足");
  });
  $("add-field").addEventListener("click", () => {
    const { it, text } = now();
    // Choosing a rectangle or a field puts its label or text in the text field: adding that again
    // would make a field of the label or a second field of the same name, so a new one is x Int.
    const again = !text || /^\s*STRUCT\s/.test(text) || it.rect.fields.some((f) => f.text === text);
    apply((d) => rects.addField(d, it.rect.id, again ? NEW_FIELD : text), "欄を足");
  });
  for (const [button, step, label] of [["field-up", -1, "欄を上へ動か"], ["field-down", 1, "欄を下へ動か"]]) {
    $(button).addEventListener("click", () => {
      const { id } = now();
      apply((d) => rects.moveField(d, id, step), label);
    });
  }
}
