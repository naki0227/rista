// The buttons of the editor screen that add statements and circles and that make room on a ring, and the text
// field, whose text shows on the arc while it is written (docs/adr/0017-spatial-editor.md, 段階 6, 試案).
import * as ops from "./ops.mjs";
import { find, freeAngle } from "./place.mjs";
import { addAfter, childAfter, spread, tight } from "./spread.mjs";

// attachAddButtons wires them. now() returns {d, it, id, text}: the present drawing, what is chosen (find) and its
// ID, and the text field's value; fit shows the whole drawing; preview paints a drawing that is not kept.
export function attachAddButtons($, { apply, now, fit, preview, tell }) {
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
    if (id) apply((x) => spread(x, id), `円 ${id} の文の間を広げ直`);
  });
  const field = $("text");
  field.addEventListener("input", () => {
    const { d, it, id, text } = now();
    if (!it?.segment || text === it.segment.text) return it?.segment ? preview(d) : undefined;
    const draft = structuredClone(d);
    find(draft, id).segment.text = text;
    preview(draft);
    tell(`図の文 ${id} は下書きです。Enter か「書き換える」で決まります。「文を足す」なら、${id} はそのままで、すぐ後に足します`);
  });
  field.addEventListener("keydown", (event) => {
    if (event.key !== "Enter" || event.isComposing || $("set-text").disabled) return;
    event.preventDefault();
    $("set-text").click();
  });
}

const planned = (d, circle, small) => (circle.segments ?? []).some((s) => small.includes(s.id));

// roomNote says which statements of d have too little room, or "".
export function roomNote(d) {
  const small = tight(d);
  if (small.length === 0) return "";
  const names = small.slice(0, 5).join("、") + (small.length > 5 ? ` ほか ${small.length - 5} 個` : "");
  return `次の文までの隙間が足りず、小さく描いた文があります（色のついた帯）: ${names}。「文の間を広げる」で、意味を変えずに場所を分け直せます`;
}
