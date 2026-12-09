import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

// The editing core of magic circles (docs/adr/0017-spatial-editor.md, 段階 5): web/editor/ops.mjs and
// history.mjs, on the page's own drawings (tree -> layout) of its examples. Every operation, and every
// refusal, is checked; no operation changes its input (the inputs are frozen); the operations that keep
// the program (setText, setLabel, resizeCircle, rotateAll, scaleAll) run with the same output and linear
// text in the WASM; and random sequences of operations (mulberry32, 500 × 30) always leave a drawing
// that the WASM reads without a geometry error, and undo back to the start one step at a time and redo
// to the end, byte for byte.
//
// Usage: node scripts/check-editor.mjs [dir]   (default: dist)

const dir = process.argv[2] ?? "dist";
const base = new URL(`../${dir}/`, import.meta.url);
const ops = await import(new URL("editor/ops.mjs", base));
const { History } = await import(new URL("editor/history.mjs", base));
const { structure } = await import(new URL("editor/structure.mjs", base));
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
// A geometry error is one that internal/spatial reports about the drawing, not the program in it.
const geometryError = (r) => r.error !== undefined && /touches or crosses|not on the circumference|ambiguous|centre is too close/.test(r.error);

const drawings = Object.entries(examples).map(([name, code]) => {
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
  // A segment added at the middle of the largest gap, then removed again.
  const angles = structure(drawing).order.get(top.id).length;
  const added = ops.addSegment(drawing, top.id, 360 / (angles + 1) / 2, "print(1)");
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
  const child = ops.addChild(d, outer.id, 36, 5);
  assert.equal(child.circles.at(-1).id, "c4");
  assert.equal(structure(child).parent.get("c4"), outer.id);
  refuses(() => ops.addChild(d, outer.id, 36, outer.radius), /does not fit/, "a child as large as its parent");
  refuses(() => ops.moveCircle(d, a.id, b.center.x - a.center.x, b.center.y - a.center.y), /touch|move a circle/, "a circle onto its sibling");
  refuses(() => ops.resizeCircle(d, a.id, 10), /change the program|touch/, "a circle grown over its sibling");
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

let applied = 0;
let refused = 0;
for (let seed = 1; seed <= 500; seed++) {
  const rand = mulberry32(seed);
  const pick = (xs) => xs[Math.floor(rand() * xs.length)];
  const { name, drawing } = pick(drawings);
  const h = new History(drawing, { limit: 1000 });
  const states = [drawing];
  for (let k = 0; k < 30; k++) {
    const d = h.present;
    const c = pick(d.circles) ?? { id: "none", radius: 50, center: { x: 0, y: 0 } };
    const segs = d.circles.flatMap((o) => o.segments);
    const deg = rand() * 360;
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
    ];
    let next;
    try {
      next = freeze(pick(choices)());
    } catch (e) {
      if (!(e instanceof EditError)) throw new Error(`seed ${seed} step ${k}: ${e.stack}`);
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
}
console.log(JSON.stringify({ editor: dir, drawings: drawings.length, checks, applied, refused }));
