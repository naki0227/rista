import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

// Rectangles of STRUCTs in the editor (docs/adr/0017-spatial-editor.md, 試案 2026-12-11): web/editor/ops.mjs
// keeps them through every operation. They move, turn and scale with the circle they are in and with the
// whole drawing, go when that circle is removed, keep their margin from what the editor adds, and never
// lend their names to new IDs; an operation of circles or statements on one is refused with EditError.
// The program of the drawing is kept where the operation keeps it (the WASM runs it). Then each operation
// of web/editor/rects.mjs, its refusals, and undo through History: every result runs in the WASM to the
// program expected. scripts/check-editor.mjs also puts a drawing with a rectangle, and the operations of
// rectangles, among its random sequences of operations.
// Usage: node scripts/check-editor-rects.mjs [dir]   (default: dist)
const dir = process.argv[2] ?? "dist";
const base = new URL(`../${dir}/`, import.meta.url);
const ops = await import(new URL("editor/ops.mjs", base));
const rects = await import(new URL("editor/rects.mjs", base));
const { History } = await import(new URL("editor/history.mjs", base));
const { structure } = await import(new URL("editor/structure.mjs", base));
const { freeAngle } = await import(new URL("editor/place.mjs", base));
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
  refuses(() => ops.setText(d, r.fields[0].id, "to Float"), /c2-1 is a field of rectangle c2, not a statement of a circle/);
  refuses(() => ops.moveSegment(d, r.fields[0].id, 10), /is a field of rectangle c2/);
  refuses(() => ops.removeSegment(d, r.fields[0].id), /is a field of rectangle c2/);
  refuses(() => ops.resizeCircle(d, r.id, 2), /c2 is a rectangle, not a circle/);
  refuses(() => ops.removeCircle(d, r.id), /c2 is a rectangle, not a circle/);
  refuses(() => ops.setLabel(d, r.id, "STRUCT F"), /c2 is a rectangle, not a circle/);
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
// The operations of rectangles (web/editor/rects.mjs): what each result runs to in the WASM, the refusals,
// and undo. structs is the STRUCTs of the linear text, one line each (none when the program does not
// lower); written is the label and the fields of the first rectangle from the top down, as drawn.
{
  const d = freeze(layout(rista.tree(records).tree));
  const [r] = d.rects;
  const outer = d.circles[0];
  const structs = (after) => [...(run(after).linear ?? "").matchAll(/STRUCT [^{]*\{[^}]*\}/g)].map((m) => m[0].replace(/\s+/g, " "));
  const edge = "STRUCT Edge { to Int᛬ cost Int᛬ }";
  const written = (after) => [after.rects[0].label, ...structure(after).order.get(after.rects[0].id).map((id) => after.rects[0].fields.find((f) => f.id === id).text)];
  const output = (after) => run(after).output ?? "";
  const deg = ((Math.atan2(r.corners[0].y + r.corners[2].y, r.corners[0].x + r.corners[2].x) * 180) / Math.PI + 90 + 360) % 360;
  const center = (rect) => ({ x: (rect.corners[0].x + rect.corners[2].x) / 2, y: (rect.corners[0].y + rect.corners[2].y) / 2 });
  // Texts.
  const arc = rects.setRectLabel(d, r.id, "STRUCT Arc");
  assert.deepEqual(written(arc), ["STRUCT Arc", "to Int", "cost Int"]);
  assert.match(run(arc).error, /undefined type Edge/);
  const dest = rects.setFieldText(d, "c2-1", "dest Int");
  assert.deepEqual([structs(dest), output(dest)], [["STRUCT Edge { dest Int᛬ cost Int᛬ }"], "9\n"]);
  refuses(() => rects.setRectLabel(d, r.id, "a\nb"), /U\+000A/);
  refuses(() => rects.setRectLabel(d, outer.id, "STRUCT X"), /no rectangle c1/);
  refuses(() => rects.setFieldText(d, "c1-1", "x Int"), /no field c1-1/);
  // A new field never repeats a name: x Int, then x2 Int, skipping names already used.
  assert.equal(rects.freshField(r), "x Int");
  assert.equal(rects.freshField({ fields: [{ text: "x Int" }, { text: "x2  Bool" }] }), "x3 Int");
  // A field added at the bottom: the rectangle grows about its centre, and removing it gives back the drawing.
  const grown = rects.addField(d, r.id, "w Int");
  assert.deepEqual(written(grown), ["STRUCT Edge", "to Int", "cost Int", "w Int"]);
  assert.match(run(grown).error, /Edge has 3 field/);
  assert.ok(Math.hypot(center(grown.rects[0]).x - center(r).x, center(grown.rects[0]).y - center(r).y) < 0.011, "the centre stays");
  assert.equal(json(structure(grown).order.get(outer.id)), json(structure(d).order.get(outer.id)));
  assert.equal(json(rects.removeField(grown, "c2-3")), json(d), "add then remove");
  refuses(() => rects.addField(d, r.id, "w‮Int"), /U\+202E/);
  const nested = freeze(layout({ items: [{ text: "print(1)" }, { circle: { items: [{ struct: { label: "STRUCT P", fields: ["a Int", "b Bool"] } }] } }, { text: "print(2)" }] }));
  refuses(() => rects.addField(nested, "c3", "c Int"), /no room for another field in rectangle c3; make its circle larger or move it: too close to circle c2/);
  const roomy = rects.addField(rects.moveRect(nested, "c3", 0, -12), "c3", "c Int"); // nearer the centre of c2
  assert.deepEqual(structure(roomy).order.get("c3"), ["c3-1", "c3-2", "c3-3"]);
  // Removing: the rest closes up; the last field stays.
  const one = rects.removeField(d, "c2-1");
  assert.deepEqual(written(one), ["STRUCT Edge", "cost Int"]);
  assert.match(run(one).error, /Edge has 1 field/);
  assert.ok(one.rects[0].corners[3].y - one.rects[0].corners[0].y < r.corners[3].y - r.corners[0].y, "it shrinks");
  refuses(() => rects.removeField(one, "c2-2"), /a STRUCT needs at least one field: remove rectangle c2 instead/);
  // Unevenly spaced fields (review, 2026-12-11): closing the gap would push a field out of the smaller
  // outline, so only the field goes and the rest stay inside the rectangle.
  for (const [ys, gone] of [[[-40, 35, 45], "f3"], [[-40, -30, 45], "f1"]]) {
    const uneven = freeze({ circles: [{ id: "c1", center: { x: 0, y: 0 }, radius: 500, start: { x: 0, y: -500 }, segments: [] }],
      rects: [{ id: "r", label: "STRUCT S", corners: [{ x: 100, y: -50 }, { x: 200, y: -50 }, { x: 200, y: 50 }, { x: 100, y: 50 }],
        fields: ys.map((y, i) => ({ id: `f${i + 1}`, x: 110, y, text: `a${i} Int` })) }] });
    const left = rects.removeField(uneven, gone).rects[0];
    const [top, bottom] = [left.corners[0].y, left.corners[3].y];
    assert.ok(left.fields.every((f) => f.y >= top && f.y <= bottom), `${gone}: every field stays inside ${json(left)}`);
  }
  // Reordering: cost before to, so the heap orders by cost first and the top is Edge(1, 9).
  const swapped = rects.moveField(d, "c2-2", -1);
  assert.deepEqual([structs(swapped), output(swapped)], [["STRUCT Edge { cost Int᛬ to Int᛬ }"], "1\n"]);
  assert.equal(json(rects.moveField(swapped, "c2-2", 1)), json(d), "down again");
  refuses(() => rects.moveField(d, "c2-1", -1), /field c2-1 is already the first of rectangle c2/);
  refuses(() => rects.moveField(d, "c2-2", 1), /already the last/);
  refuses(() => rects.moveField(d, "c2-1", 2), /one place/);
  // A new rectangle in the widest gap, with its own IDs; one too large, without fields, in a rectangle, on one.
  const added = rects.addRect(d, outer.id, freeAngle(d, outer.id), outer.radius / 4, "STRUCT P", ["a Int", "b Int"]);
  const p = added.rects[1];
  assert.deepEqual([p.id, p.fields.map((f) => f.id)], ["c4", ["c4-1", "c4-2"]], `IDs ${p.id}`);
  assert.deepEqual([structs(added).sort(), output(added)], [[edge, "STRUCT P { a Int᛬ b Int᛬ }"], "9\n"]);
  refuses(() => rects.addRect(d, outer.id, 200, outer.radius, "STRUCT P", ["a Int"]), /does not fit in circle c1/);
  refuses(() => rects.addRect(d, outer.id, 200, 20, "STRUCT P", []), /at least one field/);
  refuses(() => rects.addRect(d, r.id, 200, 20, "STRUCT P", ["a Int"]), /c2 is a rectangle, not a circle/);
  refuses(() => rects.addRect(d, outer.id, deg, 20, "STRUCT P", ["a Int"]), /no room for the rectangle there: this would overlap rectangle c2/);
  // Moving, scaling and removing one rectangle.
  const shifted = rects.moveRect(d, r.id, 4, -3);
  assert.deepEqual(shifted.rects[0].corners[0], { x: Math.round((r.corners[0].x + 4) * 100) / 100, y: Math.round((r.corners[0].y - 3) * 100) / 100 });
  assert.equal(output(shifted), "9\n");
  refuses(() => rects.moveRect(d, r.id, 5000, 0), /outermost shape must be a circle/);
  const big = rects.resizeRect(d, r.id, 1.2);
  assert.ok(Math.abs(big.rects[0].corners[1].x - big.rects[0].corners[0].x - 1.2 * (r.corners[1].x - r.corners[0].x)) < 0.02);
  assert.equal(output(big), "9\n");
  refuses(() => rects.resizeRect(d, r.id, 4), /touch|change the program/);
  refuses(() => rects.resizeRect(d, r.id, 0), /positive/);
  const gone = rects.removeRect(d, r.id);
  assert.deepEqual([gone.rects, gone.circles], [[], d.circles]);
  assert.match(run(gone).error, /undefined type Edge/);
  refuses(() => rects.removeRect(d, "nope"), /no rectangle nope/);
  // Undo and redo through every operation, byte for byte.
  const h = new History(d);
  const steps = [
    (x) => rects.addField(x, r.id, "w Int"), (x) => rects.moveField(x, "c2-3", -1), (x) => rects.setFieldText(x, "c2-3", "dest Int"),
    (x) => rects.setRectLabel(x, r.id, "STRUCT Arc"), (x) => rects.addRect(x, outer.id, freeAngle(x, outer.id), 40, "STRUCT Q", ["q Int"]),
    (x) => rects.moveRect(x, r.id, 2, 2), (x) => rects.resizeRect(x, r.id, 0.9), (x) => rects.removeField(x, "c2-3"), (x) => rects.removeRect(x, "c4"),
  ];
  const states = [d];
  for (const step of steps) states.push(freeze(h.commit(step(h.present))));
  assert.deepEqual(written(h.present), ["STRUCT Arc", "to Int", "cost Int"]);
  for (let i = states.length - 1; i > 0; i--) assert.equal(json(h.undo()), json(states[i - 1]), `undo ${i}`);
  for (let i = 1; i < states.length; i++) assert.equal(json(h.redo()), json(states[i]), `redo ${i}`);
  assert.equal(output(rects.setRectLabel(h.present, r.id, "STRUCT Edge")), "9\n", "back to the program");
  checks += 43;
}
console.log(JSON.stringify({ editorRects: dir, checks }));
