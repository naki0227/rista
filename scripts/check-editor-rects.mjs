import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

// Rectangles of STRUCTs in the editor (docs/adr/0017-spatial-editor.md, 試案 2026-12-11): web/editor/ops.mjs
// keeps them through every operation. They move, turn and scale with the circle they are in and with the
// whole drawing, go when that circle is removed, keep their margin from what the editor adds, never lend
// their names to new IDs, and editing one is refused with EditError. The program of the drawing is kept
// where the operation keeps it (the WASM runs it). scripts/check-editor.mjs also puts a drawing with a
// rectangle among its random sequences of operations.
// Usage: node scripts/check-editor-rects.mjs [dir]   (default: dist)
const dir = process.argv[2] ?? "dist";
const base = new URL(`../${dir}/`, import.meta.url);
const ops = await import(new URL("editor/ops.mjs", base));
const { structure } = await import(new URL("editor/structure.mjs", base));
const { layout } = await import(new URL("layout.mjs", base));
const { loadRista } = await import(new URL("wasm.mjs", base));
const wasm = await readFile(new URL("rista.wasm", base));
const rista = await loadRista(URL.createObjectURL(new Blob([wasm], { type: "application/wasm" })));
const { EditError } = ops;

const freeze = (v) => {
  if (v && typeof v === "object") {
    Object.freeze(v);
    Object.values(v).forEach(freeze);
  }
  return v;
};
const json = (d) => JSON.stringify(d);
const run = (d) => {
  const { output, error, linear } = rista.runCircle(d, "");
  return { output, error, linear };
};
const refuses = (op, re, what) => assert.throws(op, (e) => e instanceof EditError && re.test(e.message), what);
const records = "STRUCT Edge { to Int᛬ cost Int }᛬ FUNC w(e Edge) Int { RETURN e.cost }᛬ VAR h Heap[Edge]᛬ push(h᛫ Edge(2᛫ 5))᛬ push(h᛫ Edge(1᛫ 9))᛬ print(w(top(h)))";

let checks = 0;
{
  const d = freeze(layout(rista.tree(records).tree));
  const [r] = d.rects;
  const outer = d.circles[0];
  const want = run(d);
  assert.equal(want.output, "9\n", JSON.stringify(want));
  const moved = ops.moveCircle(d, outer.id, 10, -5);
  assert.deepEqual(moved.rects[0].corners, r.corners.map((p) => ({ x: Math.round((p.x + 10) * 100) / 100, y: Math.round((p.y - 5) * 100) / 100 })), "a rect moves with its circle");
  assert.deepEqual(moved.rects[0].fields.map((f) => f.x), r.fields.map((f) => Math.round((f.x + 10) * 100) / 100));
  for (const after of [moved, ops.rotateAll(d, 137), ops.scaleAll(d, 0.7), ops.resizeCircle(d, outer.id, 1.3)]) {
    assert.equal(after.rects.length, 1);
    assert.deepEqual(run(after), { ...want, linear: run(after).linear }, "the program is kept");
    assert.ok(after.rects[0].corners.every((p) => Math.round(p.x * 100) / 100 === p.x && Math.round(p.y * 100) / 100 === p.y), "corners are rounded");
  }
  assert.deepEqual(ops.removeCircle(d, outer.id), { ...d, circles: [], rects: [] }, "a rect goes with its circle");
  // New IDs never take a rectangle's or a field's name.
  const root = ops.addRoot(d, { x: 5000, y: 0 }, 50);
  assert.ok(!d.rects.some((x) => x.id === root.circles.at(-1).id) && root.circles.at(-1).id === `c${d.circles.length + 2}`, root.circles.at(-1).id);
  const fresh = ops.addSegment(d, outer.id, 200, "print(1)");
  assert.ok(!r.fields.some((f) => f.id === fresh.circles[0].segments.at(-1).id));
  // What the editor adds keeps its margin from a rectangle; editing one is refused.
  const rectDeg = structure(d).order.get(outer.id).indexOf(r.id);
  assert.equal(rectDeg, 0, "the rect is the first item");
  const deg = ((Math.atan2(r.corners[0].y + r.corners[2].y, r.corners[0].x + r.corners[2].x) * 180) / Math.PI + 90 + 360) % 360;
  refuses(() => ops.addSegment(d, outer.id, deg + 1, "print(1)"), new RegExp(`too close to ${r.id}`), "a statement next to a rect");
  refuses(() => ops.addChild(d, outer.id, deg, 10), new RegExp(`this would overlap rectangle ${r.id}`), "a circle on a rect");
  refuses(() => ops.setText(d, r.fields[0].id, "to Float"), /field c2-1 is part of rectangle c2; rectangles cannot be edited yet/);
  refuses(() => ops.moveSegment(d, r.fields[0].id, 10), /rectangles cannot be edited yet/);
  refuses(() => ops.removeSegment(d, r.fields[0].id), /rectangles cannot be edited yet/);
  refuses(() => ops.resizeCircle(d, r.id, 2), /rectangle c2 is part of rectangle c2; rectangles cannot be edited yet/);
  refuses(() => ops.removeCircle(d, r.id), /rectangles cannot be edited yet/);
  refuses(() => ops.setLabel(d, r.id, "STRUCT F"), /rectangles cannot be edited yet/);
  // A rectangle in an inner circle moves, scales and goes with it, and nothing else.
  const nested = freeze(layout({ items: [{ text: "print(1)" }, { circle: { items: [{ struct: { label: "STRUCT P", fields: ["a Int", "b Bool"] } }] } }, { text: "print(2)" }] }));
  const inner = nested.circles[1].id;
  const shifted = ops.moveCircle(nested, inner, 3, 4);
  assert.equal(shifted.rects[0].corners[0].x, Math.round((nested.rects[0].corners[0].x + 3) * 100) / 100);
  assert.equal(ops.moveCircle(nested, nested.circles[0].id, 0, 0).rects[0].corners[0].x, nested.rects[0].corners[0].x);
  const grown = ops.resizeCircle(nested, inner, 0.9);
  assert.equal(json(structure(grown).order), json(structure(nested).order));
  assert.notEqual(grown.rects[0].corners[1].x - grown.rects[0].corners[0].x, nested.rects[0].corners[1].x - nested.rects[0].corners[0].x, "scaled");
  assert.deepEqual(ops.removeCircle(nested, inner).rects, []);
  assert.equal(ops.removeSegment(nested, "c1-1").rects.length, 1);
  refuses(() => ops.moveCircle(nested, inner, 1000, 0), /touch|move a circle/, "a circle with its rect moved out");
  checks += 26;
}
console.log(JSON.stringify({ editorRects: dir, checks }));
