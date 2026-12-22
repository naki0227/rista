import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

// The editing core of magic circles (docs/adr/0017-spatial-editor.md, 段階 5): web/editor/ops.mjs and
// history.mjs, on the page's own drawings (tree -> layout) of its examples. Every operation, and every
// refusal, is checked; no operation changes its input (the inputs are frozen); the operations that keep
// the program (setText, setLabel, resizeCircle, rotateAll, scaleAll) run with the same output and linear
// text in the WASM; and random sequences of operations (mulberry32, 500 × 30) always leave a drawing
// that the WASM reads without a geometry error, and undo back to the start one step at a time and redo
// to the end, byte for byte; after undoing half, refused operations keep the redo (review, 2026-12-09);
// a refusal by an angle or a distance carries how far it was (EditError detail, 段階 6). A drawing with a
// STRUCT rectangle (試案 2026-12-11) is among them, and the operations of rectangles (web/editor/rects.mjs)
// among the operations; scripts/check-editor-rects.mjs checks the rectangles one operation at a time.
//
// Usage: node scripts/check-editor.mjs [dir]   (default: dist)

const dir = process.argv[2] ?? "dist";
const base = new URL(`../${dir}/`, import.meta.url);
const ops = await import(new URL("editor/ops.mjs", base));
const rects = await import(new URL("editor/rects.mjs", base));
const { History } = await import(new URL("editor/history.mjs", base));
const { shapes, structure } = await import(new URL("editor/structure.mjs", base));
const { clockwiseDeg } = await import(new URL("geometry.mjs", base));
const { layout } = await import(new URL("layout.mjs", base));
const { examples, inputs } = await import(new URL("examples.mjs", base));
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
const run = (d, name) => {
  const { output, error, linear } = rista.runCircle(d, inputs[name] ?? "");
  return { output, error, linear };
};
// A geometry error is one that internal/spatial reports about the circles and anchors themselves
// (circle.go, diagram.go). The editor must never keep one. A draft that is not yet a whole program may
// fail otherwise ("no circles", "exactly one outermost circle", "no statements", the lowering rules).
const GEOMETRY = [
  "must be finite and the radius positive", "start marker ᛭ is not on the circumference", "IDs must be", "duplicate",
  "anchor must be finite", "anchor is not on the circumference", "too close to the centre", "order is ambiguous",
  "touches or crosses", "more than 1000 circles", "nested more than",
  // Rectangles (internal/spatial/rect.go, diagram.go).
  "corners must", "two corners are at the same place", "is not a rectangle", "is not inside rectangle", "fields is ambiguous",
  "is inside rectangle", "the outermost shape must be a circle",
];
const geometryError = (r) => r.error !== undefined && GEOMETRY.some((m) => r.error.includes(m));

// A STRUCT is drawn as a rectangle (web/layout.mjs); STRUCT is only at the top level. The page example classes
// draws a CLASS and an INTERFACE as circles (ADR 0024, 段階 5).
const records = "STRUCT Edge { to Int᛬ cost Int }᛬ FUNC w(e Edge) Int { RETURN e.cost }᛬ VAR h Heap[Edge]᛬ push(h᛫ Edge(2᛫ 5))᛬ push(h᛫ Edge(1᛫ 9))᛬ print(w(top(h)))";
const drawable = Object.entries({ ...examples, records });
const drawings = drawable.map(([name, code]) => {
  const { tree, error } = rista.tree(code);
  assert.equal(error, undefined, name);
  return { name, drawing: freeze(layout(tree)) };
});

// refuses checks that op throws EditError with a message matching re.
const refuses = (op, re, what) => assert.throws(op, (e) => e instanceof EditError && re.test(e.message), what);

let checks = 0;
for (const { name, drawing } of drawings) {
  const want = run(drawing, name);
  assert.equal(geometryError(want), false, `${name}: the layout reads`);
  const top = drawing.circles[0];
  const seg = top.segments[0];
  // Operations that keep the program.
  for (const [what, after] of [
    ["rotateAll 37", ops.rotateAll(drawing, 37)],
    ["rotateAll -90", ops.rotateAll(drawing, -90)],
    ["scaleAll 2.5", ops.scaleAll(drawing, 2.5)],
    ["scaleAll 0.8", ops.scaleAll(drawing, 0.8)],
    ["resizeCircle 1.25", ops.resizeCircle(drawing, top.id, 1.25)],
    ["setText same", ops.setText(drawing, seg.id, seg.text)],
  ]) {
    assert.deepEqual(run(after, name), want, `${name}: ${what}`);
    assert.ok(after.circles.every((c) => [c.center.x, c.center.y, c.radius].every((v) => Math.round(v * 100) / 100 === v)), `${name}: ${what} rounds`);
    checks++;
  }
  // A segment added in the middle between ᛭ and the first item, then removed again.
  const first = structure(drawing).order.get(top.id)[0];
  const item = top.segments.find((s) => s.id === first) ?? shapes(drawing).find((s) => s.id === first).center;
  const added = ops.addSegment(drawing, top.id, clockwiseDeg(top.center, top.start, item) / 2, "print(1)");
  const id = added.circles[0].segments.at(-1).id;
  assert.equal(id, `${top.id}-${Math.max(...top.segments.map((s) => Number(s.id.split("-")[1])) ) + 1}`, `${name}: new segment ID`);
  assert.equal(json(ops.removeSegment(added, id)), json(drawing), `${name}: add then remove`);
  checks += 2;
  // Refusals leave the drawing as it was (it is frozen; a change would throw a TypeError instead).
  refuses(() => ops.addSegment(drawing, top.id, 1, "x"), /start marker/, `${name}: next to the marker`);
  refuses(() => ops.addSegment(drawing, "nope", 90, "x"), /no circle nope/, `${name}: no circle`);
  refuses(() => ops.setText(drawing, seg.id, "a‮b"), /U\+202E/, `${name}: bidi control`);
  refuses(() => ops.setText(drawing, seg.id, "a\nb"), /U\+000A/, `${name}: line break`);
  refuses(() => ops.scaleAll(drawing, 0), /positive/, `${name}: scale 0`);
  refuses(() => ops.moveSegment(drawing, "nope", 10), /no segment/, `${name}: no segment`);
  refuses(() => ops.addRoot(drawing, top.center, 10), /too close to circle/, `${name}: root on another`);
  checks += 7;
}

// Circles: a child that fits, one that does not, a move into a sibling, a resize that swallows one.
{
  const d = freeze(layout({ items: [{ text: "x := 1" }, { circle: { items: [{ text: "print(x)" }] } }, { text: "print(2)" }, { circle: { items: [{ text: "print(3)" }] } }] }));
  const [outer, a, b] = d.circles;
  const child = ops.addChild(d, outer.id, 80, 5);
  assert.equal(child.circles.at(-1).id, "c4");
  assert.equal(structure(child).parent.get("c4"), outer.id);
  refuses(() => ops.addChild(d, outer.id, 80, outer.radius), /does not fit/, "a child as large as its parent");
  refuses(() => ops.moveCircle(d, a.id, b.center.x - a.center.x, b.center.y - a.center.y), /touch|move a circle/, "a circle onto its sibling");
  refuses(() => ops.resizeCircle(d, a.id, 2.5), /change the program|touch/, "a circle grown over its sibling");
  const moved = ops.moveCircle(d, a.id, 1, 1);
  assert.equal(json(structure(moved).parent), json(structure(d).parent));
  const gone = ops.removeCircle(d, a.id);
  assert.deepEqual(gone.circles.map((c) => c.id), [outer.id, b.id]);
  const labelled = ops.setLabel(d, a.id, "FUNC f() Int");
  assert.equal(labelled.circles[1].label, "FUNC f() Int");
  assert.equal(ops.setLabel(labelled, a.id, "").circles[1].label, undefined);
  const root = ops.addRoot(d, { x: 1000, y: 0 }, 50);
  assert.deepEqual(root.circles.at(-1), { id: "c4", center: { x: 1000, y: 0 }, radius: 50, segments: [], start: { x: 1000, y: -50 } });
  checks += 9;
}

// What review found (2026-12-09): each was accepted, and the WASM refused the drawing.
{
  const d = freeze(layout({ items: [{ text: "print(1)" }, { circle: { items: [] } }, { text: "print(2)" }] }));
  refuses(() => ops.resizeCircle(d, "c2", 0.0001), /radius positive/, "a radius rounded to 0");
  refuses(() => ops.scaleAll(d, 1e-6), /radius positive/, "a drawing scaled to nothing");
  refuses(() => ops.addChild(d, "c1", 20, 0.001), /radius positive/, "a new radius rounded to 0");
  refuses(() => ops.resizeCircle(ops.rotateAll(d, 5), "c2", 0.0012), /start marker is not on/, "a start marker rounded off its circle");
  refuses(() => ops.scaleAll(d, 1e300), /finite/, "a drawing scaled past the limits");
  refuses(() => ops.moveCircle(d, "c1", 2e7, 0), /finite/, "a drawing moved past the limits");
  refuses(() => structure({ circles: [{ id: "c1", center: { x: 0, y: 0 }, radius: 100, start: { x: 0, y: -30 }, segments: [] }] }), /start marker/, "a start marker inside");
  refuses(() => structure({ circles: [{ id: "c1", center: { x: 0, y: 0 }, radius: 100, start: { x: 0, y: -100 }, segments: [{ id: "c1", x: 100, y: 0, text: "x" }] }] }), /duplicate ID c1/, "a segment named as a circle");
  refuses(() => structure({ circles: [{ id: "c1", center: { x: 0, y: 0 }, radius: 100, start: { x: 0, y: -100 }, segments: [{ id: "s", x: NaN, y: 0, text: "x" }] }] }), /finite/, "a NaN anchor");
  // IDs: a segment named c2 is taken, and a number too large to count exactly does not repeat a name.
  const named = freeze({ circles: [{ ...d.circles[0], segments: [...d.circles[0].segments, { id: "c4", ...d.circles[0].segments[0], text: "print(5)" }].slice(1) }, ...d.circles.slice(1)] });
  assert.notEqual(ops.addRoot(ops.removeCircle(named, "c2"), { x: 5000, y: 0 }, 10).circles.at(-1).id, "c4", "a new circle takes a segment's name");
  const huge = freeze({ circles: [{ id: "c9007199254740993", center: { x: 0, y: 0 }, radius: 100, start: { x: 0, y: -100 }, segments: [] }] });
  assert.equal(ops.addRoot(huge, { x: 5000, y: 0 }, 10).circles.at(-1).id, "c1", "a huge number is left out");
  // A drawing that is a draft is kept: the WASM refuses it only as a program.
  for (const draft of [ops.addRoot(d, { x: 1000, y: 0 }, 50), ops.removeCircle(d, "c1")]) {
    assert.equal(geometryError(run(draft, "")), false, JSON.stringify(run(draft, "")));
  }
  // The margin of a new segment holds for the rounded point: on a tiny circle rounding moves it.
  const tiny = freeze({ circles: [{ id: "c1", center: { x: 0.004, y: 0 }, radius: 0.3, start: { x: 0.004, y: -0.3 }, segments: [] }] });
  for (let deg = 4; deg < 6; deg += 0.25) {
    try {
      const got = ops.addSegment(tiny, "c1", deg, "x").circles[0].segments[0];
      const at = Math.atan2(got.y, got.x - 0.004) * (180 / Math.PI) + 90;
      assert.ok(at >= 4.5 - 1e-9, `the margin at ${deg}°: ${at}°`);
    } catch (e) {
      if (!(e instanceof EditError)) throw e;
    }
  }
  checks += 15;
}

// History: coalesced steps, limits, and undo after a new commit drops the redo.
{
  const h = new History("a", { limit: 3 });
  h.commit("b");
  h.commit("c", { coalesce: "drag" });
  h.commit("d", { coalesce: "drag" });
  assert.equal(h.undo(), "b", "a coalesced drag is one step");
  assert.equal(h.redo(), "d");
  h.commit("e");
  h.commit("f");
  h.commit("g");
  assert.equal([h.undo(), h.undo(), h.undo(), h.undo()].join(""), "fedd", "the limit drops the oldest");
  assert.equal(h.canUndo, false);
  h.commit("x");
  assert.equal(h.canRedo, false, "a commit drops the redo");
  checks += 5;
}

// mulberry32: a small seeded generator, so a failure names its seed.
function mulberry32(seed) {
  return () => {
    seed = (seed + 0x6d2b79f5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

// A refusal by an angle or a distance says how far it was (段階 6, review 2026-12-09): value on the wrong
// side of limit. The relation of two circles ("too close to circle c2") has no one number.
let measured = 0;
function measuredRefusal(e, seed) {
  const d = e.detail;
  if (/too close to (?!circle )|not on the circumference/.test(e.message)) assert.ok(d, `seed ${seed}: ${e.message} without detail`);
  if (!d) return;
  assert.ok(d.measure === "angle" || d.measure === "distance", `seed ${seed}: measure ${d.measure}`);
  assert.ok(d.bound === "min" ? d.value < d.limit : d.bound === "max" && d.value > d.limit, `seed ${seed}: ${e.message} ${JSON.stringify(d)}`);
  measured++;
}

let applied = 0;
let refused = 0;
let keptRedo = 0; // refusals after an undo, with the redo kept
for (let seed = 1; seed <= 500; seed++) {
  const rand = mulberry32(seed);
  const pick = (xs) => xs[Math.floor(rand() * xs.length)];
  const { name, drawing } = pick(drawings);
  const h = new History(drawing, { limit: 1000 });
  const states = [drawing];
  const randomOp = (d) => {
    const c = pick(d.circles) ?? { id: "none", radius: 50, center: { x: 0, y: 0 } };
    const segs = d.circles.flatMap((o) => o.segments);
    const deg = rand() * 360;
    const rect = pick(d.rects ?? [])?.id ?? "none";
    const field = () => pick((d.rects ?? []).flatMap((r) => r.fields))?.id ?? "none";
    // Rectangles (two of the choices): a new one in a drawing without any, else one of their edits.
    const newRect = () => rects.addRect(d, c.id, deg, c.radius * (0.05 + rand() * 0.3), pick(["STRUCT R", ""]), ["a Int", "b Bool"].slice(0, 1 + Math.floor(rand() * 2)));
    const rectOp = () => (rect === "none" ? newRect : pick([
      newRect,
      () => rects.addField(d, rect, pick(["c Int", "ᚠ"])),
      () => rects.removeField(d, field()),
      () => rects.moveField(d, field(), pick([-1, 1])),
      () => rects.setFieldText(d, field(), pick(["d Int", ""])),
      () => rects.setRectLabel(d, rect, pick(["STRUCT S", ""])),
      () => rects.moveRect(d, rect, (rand() - 0.5) * c.radius, (rand() - 0.5) * c.radius),
      () => rects.resizeRect(d, rect, 0.7 + rand() * 0.6),
      () => rects.removeRect(d, rect),
    ]))();
    const choices = [
      () => ops.addSegment(d, c.id, deg, pick(["print(1)", "x := 2", "ᚠ"])),
      () => ops.moveSegment(d, pick(segs)?.id ?? "none", deg),
      () => ops.removeSegment(d, pick(segs)?.id ?? "none"),
      () => ops.setText(d, pick(segs)?.id ?? "none", pick(["print(4)", ""])),
      () => ops.addChild(d, c.id, deg, c.radius * (0.05 + rand() * 0.3)),
      () => ops.moveCircle(d, c.id, (rand() - 0.5) * c.radius, (rand() - 0.5) * c.radius),
      () => ops.resizeCircle(d, c.id, 0.7 + rand() * 0.6),
      () => ops.moveStart(d, c.id, deg),
      () => ops.rotateAll(d, deg),
      () => ops.scaleAll(d, 0.5 + rand() * 2),
      () => ops.removeCircle(d, c.id),
      () => ops.addRoot(d, { x: (rand() - 0.5) * 4000, y: (rand() - 0.5) * 4000 }, 20 + rand() * 200),
      rectOp,
      rectOp,
    ];
    try {
      return freeze(pick(choices)());
    } catch (e) {
      if (!(e instanceof EditError)) throw new Error(`seed ${seed}: ${e.stack}`);
      measuredRefusal(e, seed);
      return null;
    }
  };
  for (let k = 0; k < 30; k++) {
    const d = h.present;
    const next = randomOp(d);
    if (next === null) {
      assert.equal(h.present, d, `seed ${seed}: a refusal kept the drawing`);
      refused++;
      continue;
    }
    const r = run(next, name);
    assert.equal(geometryError(r), false, `seed ${seed} step ${k}: the WASM refused the drawing: ${r.error}`);
    h.commit(next);
    states.push(next);
    applied++;
  }
  for (let i = states.length - 1; i > 0; i--) assert.equal(json(h.undo()), json(states[i - 1]), `seed ${seed}: undo ${i}`);
  assert.equal(h.canUndo, false);
  for (let i = 1; i < states.length; i++) assert.equal(json(h.redo()), json(states[i]), `seed ${seed}: redo ${i}`);
  // After undoing half, refused operations leave both the drawing and the redo as they were (they are
  // never committed); the first accepted one, committed, drops the redo.
  const half = Math.floor((states.length - 1) / 2);
  const back = states.length - 1 - half;
  for (let i = 0; i < back; i++) h.undo();
  for (let tries = 0; tries < 20; tries++) {
    const before = h.present;
    const next = randomOp(before);
    if (next !== null) {
      h.commit(next);
      assert.equal(h.canRedo, false, `seed ${seed}: a commit drops the redo`);
      break;
    }
    assert.equal(h.present, before);
    assert.equal(h.canRedo, back > 0, `seed ${seed}: a refusal after undo keeps the redo`);
    if (back > 0) keptRedo++;
  }
  if (h.canRedo) for (let i = half + 1; i < states.length; i++) assert.equal(json(h.redo()), json(states[i]), `seed ${seed}: redo after refusals ${i}`);
}
assert.ok(keptRedo > 100, `only ${keptRedo} refusals after an undo`);
assert.ok(measured > 100, `only ${measured} refusals with detail`);
console.log(JSON.stringify({ editor: dir, drawings: drawings.length, checks, applied, refused, keptRedo, measured }));
