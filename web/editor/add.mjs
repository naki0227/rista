// The buttons of the editor screen that add statements and circles and that make room on a ring, and the text
// field, whose text shows on the arc while it is written (docs/adr/0017-spatial-editor.md, 段階 6, 試案).
import * as ops from "./ops.mjs";
import { find, freeAngle } from "./place.mjs";
import { addAfter, addLast, childAfter, displaced, spread, tight } from "./spread.mjs";
import { EditError } from "./structure.mjs";

// attachAddButtons wires them. now() returns {d, it, id, text}: the present drawing, what is chosen (find) and its
// ID, and the text field's value; fit shows the whole drawing; preview paints a drawing that is not kept, choose
// chooses an ID. It returns {left()}: what to say when the drawing is run or written while a draft is on it, or "".
export function attachAddButtons($, { apply, now, fit, preview, choose, tell }) {
  $("add-segment").addEventListener("click", () => {
    const { d, it, id, text } = now();
    const c = it.circle.id;
    apply((x) => addAfter(x, c, it.segment ? id : null, freeAngle(d, c), text), "文を足");
  });
  $("add-child").addEventListener("click", () => {
    const { d, it, id: after } = now();
    const { id, radius } = it.circle;
    apply((x) => (it.segment ? childAfter(x, id, after) : ops.addChild(x, id, freeAngle(d, id), radius / 4)), "子の円を足");
  });
  $("add-root").addEventListener("click", () => {
    // Right of everything, as large as the largest circle.
    const cs = now().d.circles;
    const r = cs.length ? Math.max(...cs.map((c) => c.radius)) : 100;
    const x = cs.length ? Math.max(...cs.map((c) => c.center.x + c.radius)) + 1.5 * r : 0;
    const y = cs.length ? cs[0].center.y : 0;
    if (apply((d) => ops.addRoot(d, { x, y }, r), "外側の円を足")) fit();
  });
  $("spread").addEventListener("click", () => {
    const { d, it } = now();
    const small = tight(d);
    const id = it?.circle && (small.length === 0 || planned(d, it.circle, small)) ? it.circle.id : find(d, small[0])?.circle.id;
    if (!id || apply((x) => spread(x, id), `円 ${id} の文の間を広げ直`)) return;
    const none = tight(d).some((s) => find(d, s).circle.id === id)
      ? "分け直しても場所が足りません。中の円や四角形を小さくするか動かす、または文を短くしてください"
      : "文の間は、もう広げてあります";
    tell(new EditError(`円 ${id}: ${none}`));
  });
  const field = $("text");
  field.addEventListener("input", () => {
    const { d, it, id, text } = now();
    if (!it?.segment || text === it.segment.text) return it?.segment ? preview(d) : undefined;
    const draft = structuredClone(d);
    find(draft, id).segment.text = text;
    preview(draft);
    // The band of a draft is dashed. The dashes are a path of their own: in .hit their gaps would let presses through.
    const g = $("canvas").querySelector(`g.text[data-id="${CSS.escape(id)}"]`);
    const dashes = g.querySelector(".hit").cloneNode();
    const wide = Number(dashes.getAttribute("stroke-width"));
    dashes.setAttribute("class", "dashes");
    dashes.setAttribute("stroke-dasharray", `${wide / 2} ${wide / 3}`);
    g.classList.add("draft");
    g.querySelector(".hit").after(dashes);
    tell(`図の文 ${id} は下書きです。Enter か「書き換える」で決まります。「文を足す」なら、${id} はそのままで、すぐ後に足します`);
  });
  field.addEventListener("keydown", (event) => {
    // The Enter that ends a composition is not for us; Safari sends it after the end, with the key code 229.
    if (event.key !== "Enter" || event.isComposing || event.keyCode === 229 || $("set-text").disabled) return;
    event.preventDefault();
    const { it, text } = now();
    const c = it.segment ? null : it.circle;
    if (!c) return $("set-text").click();
    // With a circle chosen Enter writes the next line of its program, and the circle stays chosen for the one after.
    if (c.label) return tell(`円 ${c.id} には署名があります。欄の文を円に足すなら「文を足す」、署名にするなら「書き換える」を押してください`);
    if (text.trim() === "") return;
    if (!apply((x) => addLast(x, c.id, text), "文を足")) return;
    choose(c.id);
    tell(`円 ${c.id} の最後に文を足しました。続けて次の文を書けます`);
  });
  return {
    left() {
      const id = $("canvas").querySelector("g.text.draft")?.dataset.id;
      return id ? `図の文 ${id} の下書きは入っていません（Enter か「書き換える」で決まります）` : "";
    },
  };
}

const planned = (d, circle, small) => (circle.segments ?? []).some((s) => small.includes(s.id));

// roomNote says which statements of d have too little room, and which signatures are not at the centre, or "".
export const roomNote = (d) => [statementNote(d), ...displaced(d).map(({ id, place }) =>
  `円 ${id} の署名は、中の円が中心をふさいでいるので、${place === "over" ? "その上に重ねて" : "空いた所に"}描いています（意味は同じ）。中の円を動かすと中心に戻ります`)].filter(Boolean).join("。");

function statementNote(d) {
  const small = tight(d);
  if (small.length === 0) return "";
  const names = small.slice(0, 5).join("、") + (small.length > 5 ? ` ほか ${small.length - 5} 個` : "");
  return `次の文までの隙間が足りず、小さく描いた文があります（色のついた帯）: ${names}。「文の間を広げる」で、意味を変えずに分け直せることがあります`;
}
