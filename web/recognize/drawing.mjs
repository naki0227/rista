// The drawing of the confirmation screen (ADR 0020, 段階 2): the page's magic circle with a mark at every
// element (? not confirmed, ?! not confirmed and the
// gate gives a reason to doubt it, ✓ confirmed, ✕ the reason of a reject) and at every doubted place. The marks
// differ in shape, not only in colour.
import { element, focus, label, renderCircle } from "../circle.mjs";
import { rectCircle } from "../geometry.mjs";

const toward = (p, q, length) => {
  const d = Math.hypot(q.x - p.x, q.y - p.y) || 1;
  return { x: p.x + ((q.x - p.x) / d) * length, y: p.y + ((q.y - p.y) / d) * length };
};

// place says where the mark of row goes and how large its letters are: inside the circle, next to the
// anchor of a statement or the start marker of a circle; left of a field; at the top left of a rectangle.
function place(row, byKey, outer) {
  const shape = row.parent !== null && row.kind !== "circle" && row.kind !== "rect" ? byKey.get(row.parent).item : row.item;
  if (row.kind === "field" || row.kind === "rect") {
    const [a, , , d] = shape.corners;
    const size = Math.min(outer * 0.07, (Math.hypot(d.x - a.x, d.y - a.y) / (shape.fields.length + 1)) * 0.7);
    return { ...(row.kind === "rect" ? a : toward(row.item, rectCircle(shape).center, -size)), size };
  }
  const size = Math.min(outer * 0.07, Math.max(outer * 0.03, shape.radius * 0.16));
  const at = row.kind === "circle" ? shape.start : row.item;
  return { ...toward(at, shape.center, size * 1.3), size };
}

// drawDraft draws draft (web/recognize/draft.mjs) into svg; chosen is the key of the row in use, or null.
// With close the view is the circle of that row, so that small inner circles can be read. ink is the path of what
// a person drew by hand, which lies under the drawing, or "".
export function drawDraft(svg, draft, chosen, close = false, ink = "") {
  renderCircle(svg, draft.diagram);
  svg.classList.toggle("over-ink", ink !== "");
  if (ink) svg.prepend(element("path", { class: "ink", d: ink }));
  const byKey = new Map(draft.rows.map((r) => [r.key, r]));
  const outer = Math.max(0, ...draft.diagram.circles.map((c) => c.radius));
  const marks = element("g", { class: "marks" });
  for (const row of draft.rows) {
    const asked = row.reasons.length > 0;
    const [name, glyph] = asked && draft.phase === "rejected" ? ["bad", "✕"]
      : draft.isConfirmed(row.key) ? ["done", "✓"] : asked ? ["open asked", "?!"] : ["open", "?"];
    const { x, y, size } = place(row, byKey, outer);
    marks.append(label({ class: `mark ${name}`, "data-key": row.key, x, y, "font-size": size }, glyph));
    for (const doubt of row.doubts) {
      const g = marks.appendChild(element("g", { class: `doubt ${doubt.kind}` }));
      g.append(element("circle", { cx: doubt.x, cy: doubt.y, r: size * 0.8 }));
    }
  }
  svg.append(marks);
  focus(svg, null);
  const row = byKey.get(chosen);
  if (!row) return;
  const whole = row.kind === "circle" || row.kind === "rect";
  for (const m of svg.querySelectorAll(`[data-id="${CSS.escape(row.id)}"]${whole ? ":is(g.circle, g.rect)" : ":is(.anchor, .text)"}`)) m.classList.add("chosen");
  if (!close) return;
  let circle = row;
  while (circle.kind !== "circle" && circle.parent !== null) circle = byKey.get(circle.parent);
  focus(svg, circle.id);
}
