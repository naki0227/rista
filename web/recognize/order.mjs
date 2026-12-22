// The elements of a recognized drawing in the order they are read (ADR 0020, 段階 2): the rows of the
// confirmation screen. No DOM. It uses the page's geometry (web/geometry.mjs), which the drawing uses too;
// scripts/check-recognize-screen.mjs compares the order with the tree of the compiler.
import { clockwiseDeg, parents, rectCircle, rectFields } from "../geometry.mjs";

// readingOrder returns one row for each circle, segment, rectangle and field of diagram, whose shape the
// gate has accepted: {key, kind, id, item, parent, path, depth}. key is the place of the element in the
// gate's list (internal/recoggate/check.go: each circle with its segments, then each rectangle with its
// fields), so that repeated or missing IDs do not mix elements up. item is the object in diagram, parent
// the key of the circle or the rectangle around it (null outside), and path the place in the reading
// order, e.g. "2.1" for the first element in the second one.
export function readingOrder(diagram) {
  const shapes = []; // {row, circle: the shape as a circle, texts: [rows], rect?}
  let count = 0;
  const add = (kind, item) => ({ key: count++, kind, id: item.id ?? "", item, parent: null, path: "", depth: 0 });
  for (const c of diagram.circles) {
    shapes.push({ row: add("circle", c), circle: c, texts: c.segments.map((s) => add("segment", s)) });
  }
  for (const r of diagram.rects ?? []) {
    shapes.push({ row: add("rect", r), circle: rectCircle(r), texts: r.fields.map((f) => add("field", f)), rect: r });
  }
  const around = parents(shapes.map((s) => s.circle));
  const inside = new Map(shapes.map((s) => [s.circle, []]));
  const outer = [];
  for (const s of shapes) (inside.get(around.get(s.circle)) ?? outer).push(s);

  const rows = [];
  const put = (row, parent, path, depth) => rows.push(Object.assign(row, { parent, path, depth }));
  const walk = (shape, parent, path, depth) => {
    put(shape.row, parent, path, depth);
    const { center, start } = shape.circle;
    // A drawing with an unclear order is refused by the gate; its rows still come in some order.
    const fields = shape.rect ? (rectFields(shape.rect).order ?? []) : [];
    const items = [
      ...shape.texts.map((row) => ({ row, at: shape.rect ? fields.indexOf(row.id) : clockwiseDeg(center, start, row.item) })),
      ...inside.get(shape.circle).map((child) => ({ child, at: shape.rect ? Infinity : clockwiseDeg(center, start, child.circle.center) })),
    ];
    items.sort((a, b) => (a.at === b.at ? 0 : a.at - b.at));
    items.forEach(({ row, child }, i) => {
      const next = `${path}.${i + 1}`;
      if (child) walk(child, shape.row.key, next, depth + 1);
      else put(row, shape.row.key, next, depth + 1);
    });
  };
  outer.forEach((shape, i) => walk(shape, null, String(i + 1), 0));
  return rows;
}
