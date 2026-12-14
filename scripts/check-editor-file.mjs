import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

// The magic-circle file of the editor (docs/adr/0017-spatial-editor.md, 決定 2・3, 試案): web/editor/file.mjs.
// On the page's drawings of its examples: a saved file opens to a drawing that runs with the same output,
// error and linear text in the WASM; saving again gives the same bytes; a drawing turned, scaled and
// resized, saved and opened, still runs the same ("回転/拡大縮小・再保存で意味が保たれる"). Every rule of
// 決定 2 refuses with its message. Saving refuses exactly when rounding to 0.01 changes how the drawing
// reads (決定 3), checked on small circles where it does. Rectangles of STRUCTs (the key "rects", 試案
// 2026-12-11) are read and written with the same rules as internal/circlefile/rects.go; a file without them
// has no key "rects".
// Usage: node scripts/check-editor-file.mjs [dir]   (default: dist)
const dir = process.argv[2] ?? "dist";
const base = new URL(`../${dir}/`, import.meta.url);
const file = await import(new URL("editor/file.mjs", base));
const ops = await import(new URL("editor/ops.mjs", base));
const { EditError, structure } = await import(new URL("editor/structure.mjs", base));
const { layout } = await import(new URL("layout.mjs", base));
const { examples, inputs } = await import(new URL("examples.mjs", base));
const { loadRista } = await import(new URL("wasm.mjs", base));
const wasm = await readFile(new URL("rista.wasm", base));
const rista = await loadRista(URL.createObjectURL(new Blob([wasm], { type: "application/wasm" })));
const packs = rista.packs().map((p) => p.id);
const { parseCircleFile: parse, serializeCircleFile: save } = file;

let checks = 0;
const check = (fn) => (fn(), checks++);
const run = (d, name) => {
  const { output, error, linear } = rista.runCircle(d, inputs[name] ?? "");
  return { output, error, linear };
};
const refuses = (fn, re, what) => check(() => assert.throws(fn, (e) => e instanceof EditError && re.test(e.message), what));

// Round trips on every example, before and after turning, scaling and resizing; records draws a STRUCT.
// A page example with a CLASS or an INTERFACE has no drawing yet (ADR 0024, 段階 5; check-circle-invariance.mjs
// checks that its drawing is refused): a magic circle cannot hold one, and the text of a segment no newline.
const records = "STRUCT Edge { to Int᛬ cost Int }᛬ FUNC w(e Edge) Int { RETURN e.cost }᛬ VAR h Heap[Edge]᛬ push(h᛫ Edge(2᛫ 5))᛬ push(h᛫ Edge(1᛫ 9))᛬ print(w(top(h)))";
for (const [name, code] of Object.entries({ ...examples, records }).filter(([, c]) => !/^(CLASS|INTERFACE) /m.test(c))) {
  const { tree, error } = rista.tree(code);
  assert.equal(error, undefined, name);
  const drawing = layout(tree);
  const want = run(drawing, name);
  const outer = drawing.circles[0].id;
  const variants = {
    as: drawing,
    turned: ops.rotateAll(drawing, 137),
    scaled: ops.scaleAll(ops.scaleAll(drawing, 2.5), 0.7),
    resized: ops.resizeCircle(drawing, outer, 1.3),
  };
  for (const [how, d] of Object.entries(variants)) {
    const text = save(d, "latin");
    const opened = parse(text, packs);
    check(() => assert.equal(opened.pack, "latin"));
    check(() => assert.deepEqual(run(opened.diagram, name), want, `${name} ${how}: the opened file runs the same`));
    check(() => assert.equal(save(opened.diagram, "latin"), text, `${name} ${how}: saving again gives the same bytes`));
    check(() => assert.ok(text.endsWith("}\n") && !text.includes("\r"), `${name} ${how}: LF and a final newline`));
    check(() => assert.equal(text.includes('"rects"'), name === "records", `${name} ${how}: "rects" only with a rectangle`));
  }
}

// The rules of 決定 2.
const one = { id: "c1", center: { x: 0, y: 0 }, radius: 100, start: { x: 0, y: -100 }, segments: [{ id: "s1", x: 100, y: 0, text: "print(1)" }] };
const fileOf = (over = {}, circle = {}) => JSON.stringify({ format: "rista-circle", version: 0, pack: "latin", circles: [{ ...one, ...circle }], ...over });
check(() => assert.deepEqual(parse(fileOf(), packs).diagram.circles[0], one));
refuses(() => parse("{", packs), /^not JSON/);
refuses(() => parse("[]", packs), /file: must be an object/);
refuses(() => parse(fileOf({ format: "rista" }), packs), /format must be "rista-circle"/);
refuses(() => parse(fileOf({ version: 1 }), packs), /version 1 was written by a newer Rista/);
refuses(() => parse(fileOf({ version: 0.5 }), packs), /version must be a whole number/);
refuses(() => parse(fileOf({ pack: "auto" }), packs), /"auto" is not allowed/);
refuses(() => parse(fileOf({ pack: "klingon" }), packs), /unknown pack "klingon"/);
// Q2 (owner, 2026-12-10): a file in another pack than the reader's is an error, not an override.
check(() => assert.equal(parse(fileOf(), packs, "latin").pack, "latin"));
refuses(() => parse(fileOf({ pack: "younger" }), packs, "latin"), /written in pack younger, but the page is in pack latin; switch to younger first/);
refuses(() => parse(fileOf(), packs, "younger"), /written in pack latin, but the page is in pack younger/);
refuses(() => parse(fileOf({ pack: "klingon" }), packs, "klingon"), /unknown pack "klingon"/);
refuses(() => parse(fileOf({ extra: 1 }), packs), /file: unknown key "extra"/);
refuses(() => parse(JSON.stringify({ format: "rista-circle", version: 0, pack: "latin" }), packs), /missing key "circles"/);
refuses(() => parse(fileOf({}, { colour: "red" }), packs), /circle 1: unknown key "colour"/);
refuses(() => parse(fileOf({}, { id: undefined }), packs), /circle 1: missing key "id"/);
refuses(() => parse(fileOf({}, { center: { x: 0, y: 0, z: 0 } }), packs), /centre?: unknown key "z"|center: unknown key "z"/);
refuses(() => parse(fileOf({}, { segments: [{ id: "s1", x: 100, y: 0 }] }), packs), /segment 1: missing key "text"/);
refuses(() => parse(fileOf({}, { segments: [{ id: "s1", x: 100, y: 0, text: "a‮b" }] }), packs), /U\+202E/);
refuses(() => parse(fileOf({}, { label: "f\u0007" }), packs), /U\+0007/);
refuses(() => parse(fileOf({}, { radius: 1e7 }), packs), /must be finite/);
refuses(() => parse(fileOf({}, { id: "c 1" }), packs), /IDs must be/);
refuses(() => parse(`${fileOf()}${" ".repeat(file.MAX_BYTES)}`, packs), /larger than/);
// Drafts are files (決定 2): two outermost circles, an empty circle, no circle.
check(() => assert.equal(parse(JSON.stringify({ format: "rista-circle", version: 0, pack: "latin", circles: [] }), packs).diagram.circles.length, 0));
const two = JSON.stringify({ format: "rista-circle", version: 0, pack: "latin", circles: [one, { ...one, id: "c2", center: { x: 500, y: 0 }, start: { x: 500, y: -100 }, segments: [] }] });
check(() => assert.equal(parse(two, packs).diagram.circles.length, 2));
// Nesting deeper than 50 cannot be drawn within the limits: a child is at most 0.565 of its parent away
// from the centre (15% margins), so the 51st circle of a 1e7 one is below 0.01 and rounds to radius 0.
// file.mjs checks the depth anyway, as internal/spatial does.
// The pack of a file is named.
refuses(() => save({ circles: [one] }, "auto"), /the pack must be named/);
for (const id of packs) check(() => assert.equal(parse(save({ circles: [one] }, id), packs).pack, id));
// Geometry that is not clear is refused when saving and when opening (narrower than 決定 2 for now, Q6),
// and so is a diagram that the file could not hold (review, 2026-12-09): save writes only what opens.
const touching = { circles: [one, { ...one, id: "c2", center: { x: 150, y: 0 }, start: { x: 150, y: -100 }, segments: [] }] };
refuses(() => save(touching, "latin"), /touch or cross/);
refuses(() => parse(JSON.stringify({ format: "rista-circle", version: 0, pack: "latin", circles: touching.circles }), packs), /touch or cross/);
const tight = { circles: [{ ...one, segments: [{ id: "a", x: 100, y: 0, text: "x" }, { id: "b", x: 99.9, y: 4, text: "y" }] }] };
refuses(() => save(tight, "latin"), /too close to/);
refuses(() => save({ circles: [{ ...one, radius: Number.NaN }] }, "latin"), /must be finite/);
refuses(() => save({ circles: [{ ...one, id: undefined }] }, "latin"), /IDs must be/);
refuses(() => save({ circles: [{ ...one, label: "f\u202e" }] }, "latin"), /U\+202E/);
// An empty label is not written.
check(() => assert.ok(!save({ circles: [{ ...one, label: "" }] }, "latin").includes("label")));

// Rectangles: the same keys, texts and geometry as internal/circlefile (rects_test.go).
const rect = { id: "r1", label: "STRUCT P", corners: [{ x: -55, y: -12 }, { x: -25, y: -12 }, { x: -25, y: 12 }, { x: -55, y: 12 }],
  fields: [{ id: "f1", x: -53, y: -4, text: "a Int" }, { id: "f2", x: -53, y: 4, text: "b Bool" }] };
const withRect = (r = {}, top = {}) => fileOf({ rects: [{ ...rect, ...r }], ...top });
{
  const opened = parse(withRect(), packs).diagram;
  check(() => assert.deepEqual(opened.rects, [rect]));
  check(() => assert.equal(run(opened, "").output, "1\n"));
  const text = save(opened, "latin");
  check(() => assert.equal(save(parse(text, packs).diagram, "latin"), text, "rects: saving again gives the same bytes"));
  check(() => assert.ok(text.indexOf('"rects"') > text.indexOf('"circles"') && text.includes('"label": "STRUCT P",\n      "corners": [\n        {\n          "x": -55,')));
  check(() => assert.ok(!save(parse(fileOf({ rects: [] }), packs).diagram, "latin").includes("rects"), "an empty list is left out"));
  check(() => assert.ok(!save({ circles: [one], rects: [] }, "latin").includes("rects")));
  // A draft: an empty rectangle without a label is a file.
  check(() => assert.equal(parse(withRect({ label: "", fields: [] }), packs).diagram.rects[0].fields.length, 0));
}
refuses(() => parse(fileOf({ rects: {} }), packs), /^rects must be an array$/);
refuses(() => parse(fileOf({ rects: null }), packs), /^rects must be an array$/);
refuses(() => parse(fileOf({ rects: [1] }), packs), /^rect 1: must be an object$/);
refuses(() => parse(withRect({ colour: "red" }), packs), /^rect 1: unknown key "colour"$/);
refuses(() => parse(withRect({ label: undefined }), packs), /^rect 1: missing key "label"$/);
refuses(() => parse(withRect({ id: 1 }), packs), /^rect 1: the id must be a string$/);
refuses(() => parse(withRect({ label: null }), packs), /^rect r1: the label must be a string$/);
refuses(() => parse(withRect({ label: "STRUCT ‮P" }), packs), /U\+202E/);
refuses(() => parse(withRect({ corners: [...rect.corners, { x: 0, y: 0 }] }), packs), /^rect r1: corners must be an array of 4 points$/);
refuses(() => parse(withRect({ corners: 5 }), packs), /^rect r1: corners must be an array of 4 points$/);
refuses(() => parse(withRect({ corners: [rect.corners[0], rect.corners[1], { x: -25 }, rect.corners[3]] }), packs), /^rect r1: corner 3: missing key "y"$/);
refuses(() => parse(withRect({ fields: "a Int" }), packs), /^rect r1: fields must be an array$/);
refuses(() => parse(withRect({ fields: [rect.fields[0], { ...rect.fields[1], w: 1 }] }), packs), /^rect r1: field 2: unknown key "w"$/);
refuses(() => parse(withRect({ fields: [rect.fields[0], { ...rect.fields[1], text: "b\u0007" }] }), packs), /U\+0007/);
refuses(() => parse(withRect({ id: "c1" }), packs), /duplicate ID c1/);
refuses(() => parse(withRect({ fields: [rect.fields[0], { ...rect.fields[1], id: "s1" }] }), packs), /duplicate ID s1/);
refuses(() => parse(withRect({ corners: [rect.corners[0], rect.corners[1], { x: -15, y: 12 }, rect.corners[3]] }), packs), /rectangle r1: is not a rectangle: a corner/);
refuses(() => parse(withRect({ corners: [rect.corners[0], rect.corners[3], rect.corners[2], rect.corners[1]] }), packs), /rectangle r1: corners must go clockwise/);
refuses(() => parse(withRect({ fields: [rect.fields[0], { ...rect.fields[1], y: 40 }] }), packs), /segment f2 is not inside rectangle r1/);
refuses(() => parse(withRect({ fields: [rect.fields[0], { ...rect.fields[1], y: -3 }] }), packs), /segment f2 is too close to the line of f1, so the order of the fields is ambiguous/);
refuses(() => parse(withRect({ corners: [rect.corners[0], rect.corners[1], { x: -25, y: 1e7 }, rect.corners[3]] }), packs), /rectangle r1: corners must be finite/);
refuses(() => parse(withRect({}, { circles: [] }), packs), /rectangle r1: the outermost shape must be a circle/);
refuses(() => save({ circles: [one], rects: [{ ...rect, label: "STRUCT\tP" }] }, "latin"), /U\+0009/);
refuses(() => save({ circles: [one], rects: [{ ...rect, fields: [{ ...rect.fields[0], text: "a\u2066" }] }] }, "latin"), /U\+2066/);
// 決定 3 for rectangles: rounding that brings two fields of a small rectangle too close is refused, naming them.
let rectRefused = 0;
let rectSaved = 0;
for (let k = 0; k < 100; k++) {
  const y = 0.4705 + k * 0.0001;
  const d = { circles: [{ id: "c1", center: { x: 0, y: 0 }, radius: 1, start: { x: 0, y: -1 }, segments: [{ id: "s1", x: 1, y: 0, text: "print(1)" }] }],
    rects: [{ id: "r1", label: "STRUCT P", corners: [{ x: -0.1, y: 0.4 }, { x: 0.1, y: 0.4 }, { x: 0.1, y: 0.6 }, { x: -0.1, y: 0.6 }],
      fields: [{ id: "f1", x: -0.08, y: 0.4451, text: "a Int" }, { id: "f2", x: -0.08, y, text: "b Int" }] }] };
  structure(d);
  try {
    const text = save(d, "latin");
    check(() => assert.deepEqual([...structure(parse(text, packs).diagram).order], [...structure(d).order]));
    rectSaved++;
  } catch (e) {
    check(() => assert.ok(e instanceof EditError && /^rounding to 0\.01 would refuse the drawing \(segment f2 is too close to the line of f1/.test(e.message), e.message));
    rectRefused++;
  }
}
// internal/circlefile TestQuantizeRects counts the same on the same drawings.
assert.ok(rectRefused === 45 && rectSaved === 55, `rects rounding: ${rectRefused} refused, ${rectSaved} saved, want 45 and 55 as Go`);

// 決定 3: on a circle of radius 1, rounding to 0.01 moves an anchor by up to 0.4°. Saving refuses exactly
// when the rounded drawing reads differently from the drawing.
let refusedByRounding = 0;
let saved = 0;
for (let k = 0; k <= 400; k++) {
  const deg = 32.8 + k * 0.001;
  const at = (a) => ({ x: Math.sin((a * Math.PI) / 180), y: -Math.cos((a * Math.PI) / 180) });
  const d = { circles: [{ id: "c", center: { x: 0, y: 0 }, radius: 1, start: { x: 0, y: -1 }, segments: [{ id: "a", ...at(30), text: "x" }, { id: "b", ...at(deg), text: "y" }] }] };
  let before;
  try {
    before = structure(d);
  } catch {
    continue; // closer than 3° already
  }
  const rounded = { circles: [{ ...d.circles[0], segments: d.circles[0].segments.map((s) => ({ ...s, x: Math.round(s.x * 100) / 100, y: Math.round(s.y * 100) / 100 })) }] };
  let same = true;
  try {
    structure(rounded);
  } catch {
    same = false;
  }
  assert.ok(before);
  if (same) {
    check(() => assert.doesNotThrow(() => save(d, "latin"), `b at ${deg}°`));
    saved++;
  } else {
    // The refusal names what changes (決定 3): the circle whose order changes, or the item refused.
    refuses(() => save(d, "latin"), /rounding to 0\.01 would (change how circle c reads|refuse the drawing \(.*\b[ab]\b)/, `b at ${deg}°`);
    refusedByRounding++;
  }
}
assert.ok(refusedByRounding > 0 && saved > 0, `rounding: ${refusedByRounding} refused, ${saved} saved`);
// The goldens of internal/circlefile (scripts/make-circlefile-golden.mjs): Go and the page read them to the
// same program and write the same bytes, so a change on one side shows here or in the Go test.
const golden = new URL("../internal/circlefile/testdata/ok/", import.meta.url);
const { readdir } = await import("node:fs/promises");
let goldens = 0;
for (const name of (await readdir(golden)).filter((n) => n.endsWith(".ristc"))) {
  const text = await readFile(new URL(name, golden), "utf8");
  const code = await readFile(new URL(name.replace(/\.ristc$/, ".rist"), golden), "utf8");
  const { pack, diagram } = parse(text, packs);
  check(() => assert.equal(save(diagram, pack), text, `${name}: saving again gives the same bytes`));
  const input = inputs[name.split(/[-.]/)[0]] ?? "";
  const want = rista.run(code, input, { pack });
  const got = rista.runCircle(diagram, input, { pack });
  check(() => assert.equal(got.error, want.error, `${name}: the same error`));
  check(() => assert.equal(got.output, want.output, `${name}: the same output`));
  goldens++;
}
assert.ok(goldens >= 8, `goldens: ${goldens}`);
console.log(JSON.stringify({ editorFile: dir, checks, refusedByRounding, saved, rectRefused, rectSaved, goldens }));
