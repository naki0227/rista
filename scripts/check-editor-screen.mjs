import assert from "node:assert/strict";

// The helpers of the editor screen (docs/adr/0017-spatial-editor.md, 段階 6, 試案) without a browser:
// where an addition goes (web/editor/place.mjs), how a refusal is worded (words.mjs), and the detail of
// the refusals that structure.mjs makes for a drawing read from JSON. scripts/check-editor-browser.mjs
// checks the screen itself.
// Usage: node scripts/check-editor-screen.mjs [dir]   (default: dist)
const dir = process.argv[2] ?? "dist";
const base = new URL(`../${dir}/`, import.meta.url);
const { added, asDiagram, find, freeAngle, names } = await import(new URL("editor/place.mjs", base));
const { refusal } = await import(new URL("editor/words.mjs", base));
const { EditError, measured, structure } = await import(new URL("editor/structure.mjs", base));
const ops = await import(new URL("editor/ops.mjs", base));
const rects = await import(new URL("editor/rects.mjs", base));
let checks = 0;
const check = (fn) => (fn(), checks++);

const circle = (id, x, y, r, segs = []) => ({ id, center: { x, y }, radius: r, start: { x, y: y - r }, segments: segs });
const on = (c, id, deg, text = "print(1)") => {
  const a = ((deg - 90) * Math.PI) / 180;
  return { id, x: Math.round((c.center.x + c.radius * Math.cos(a)) * 100) / 100, y: Math.round((c.center.y + c.radius * Math.sin(a)) * 100) / 100, text };
};
const c1 = circle("c1", 0, 0, 100);
c1.segments = [on(c1, "a", 30), on(c1, "b", 120), on(c1, "d", 300)];
const d = { circles: [c1] };

// freeAngle: the middle of the widest gap, the marker counting at 0° and 360°.
check(() => assert.ok(Math.abs(freeAngle(d, "c1") - 210) < 0.01, `freeAngle ${freeAngle(d, "c1")}`));
check(() => assert.equal(freeAngle({ circles: [circle("e", 0, 0, 10)] }, "e"), 180));
check(() => assert.equal(freeAngle(d, "none"), 180));
const child = ops.addChild(d, "c1", freeAngle(d, "c1"), 20);
check(() => assert.equal(added(d, child), "c2"));
check(() => assert.ok(Math.abs(freeAngle(child, "c1") - 75) < 0.01, "the child counts as an item"));
check(() => assert.equal(added(d, d), null));
check(() => assert.deepEqual([...names(d)].sort(), ["a", "b", "c1", "d"]));
check(() => assert.equal(find(d, "b").segment.text, "print(1)"));
check(() => assert.equal(find(d, "c1").segment, undefined));
check(() => assert.equal(find(null, "c1"), null));

// asDiagram: {circles}, one circle (ID c1 when it has none), or null.
check(() => assert.deepEqual(asDiagram(d), d));
check(() => assert.equal(asDiagram({ center: { x: 0, y: 0 }, radius: 1, start: { x: 0, y: -1 } }).circles[0].id, "c1"));
check(() => assert.deepEqual(asDiagram({ center: { x: 0, y: 0 } }).circles[0].segments, []));
for (const bad of [null, 3, "x", [], { circles: 1 }, {}]) check(() => assert.equal(asDiagram(bad), null, JSON.stringify(bad)));

// Detail, rounded away from the limit.
check(() => assert.deepEqual(measured("angle", 4.4999, 4.5), { measure: "angle", bound: "min", limit: 4.5, value: 4.49 }));
check(() => assert.deepEqual(measured("distance", 15.0001, 15, "max"), { measure: "distance", bound: "max", limit: 15, value: 15.01 }));
const refusedWith = (fn) => {
  try {
    fn();
  } catch (e) {
    assert.ok(e instanceof EditError, e.stack);
    return e;
  }
  assert.fail("not refused");
};
const close = refusedWith(() => ops.moveSegment(d, "b", 32));
// b at 32° from a at 30°: about 2° on the rounded points, shown rounded down.
check(() => assert.ok(close.detail.measure === "angle" && close.detail.bound === "min" && close.detail.limit === 4.5 && Math.abs(close.detail.value - 2) < 0.02, JSON.stringify(close.detail)));
check(() => assert.equal(refusal(close), `できません — too close to a（角度 ${close.detail.value}°。4.5° 以上あけてください）`));
const marker = refusedWith(() => ops.moveSegment(d, "a", 358));
check(() => assert.match(refusal(marker), /start marker of circle c1（角度 (1\.99|2)°。4\.5° 以上あけてください）$/));
const off = structuredClone(d);
off.circles[0].segments[0].x += 40;
const offError = refusedWith(() => structure(off));
check(() => assert.equal(offError.detail.bound, "max"));
check(() => assert.match(refusal(offError), /（距離 [\d.]+。15 以内にしてください）$/));
const startOff = structuredClone(d);
startOff.circles[0].start.y = -50;
check(() => assert.match(refusal(refusedWith(() => structure(startOff))), /start marker is not on the circumference（距離 50。15 以内にしてください）$/));
const centre = { circles: [circle("p", 0, 0, 100), circle("q", 5, 0, 10)] };
check(() => assert.match(refusal(refusedWith(() => structure(centre))), /too close to the centre of circle p（距離 5。15 以上あけてください）$/));
check(() => assert.equal(refusal(new EditError("no circle x")), "できません — no circle x"));
// Limits that are not round (review, 2026-12-09): the shown value never meets the shown limit.
const smallCentre = { circles: [circle("p", 0, 0, 1.01), circle("q", 0.151, 0, 0.05)] };
const small = refusedWith(() => structure(smallCentre)).detail;
check(() => assert.ok(small.bound === "min" && small.value < small.limit, JSON.stringify(small)));
const smallOff = { circles: [circle("p", 0, 0, 1.01, [{ id: "s", x: 1.01 + 0.1516, y: 0, text: "print(1)" }])] };
const offSmall = refusedWith(() => structure(smallOff)).detail;
check(() => assert.ok(offSmall.bound === "max" && offSmall.value > offSmall.limit, JSON.stringify(offSmall)));
for (let r = 0.37; r < 50; r += 0.731) {
  const k = refusedWith(() => structure({ circles: [circle("p", 0, 0, r), circle("q", 0.149 * r, 0, r / 20)] })).detail;
  const m = refusedWith(() => structure({ circles: [circle("p", 0, 0, r, [{ id: "s", x: r * 1.1501, y: 0, text: "" }])] })).detail;
  check(() => assert.ok(k.value < k.limit && m.value > m.limit, `r ${r}: ${JSON.stringify([k, m])}`));
}
check(() => assert.deepEqual(measured("distance", 15.0001, 0.15 * 100, "max"), { measure: "distance", bound: "max", limit: 15, value: 15.01 }));

// JSON of the wrong shape is refused with EditError, never a TypeError (review, 2026-12-09).
const one = { id: "c1", center: { x: 0, y: 0 }, radius: 10, start: { x: 0, y: -10 } };
const shapes = [
  { circles: [null] }, { circles: [3] }, { circles: [[]] }, { circles: [{ ...one, segments: {} }] },
  { circles: [{ ...one, segments: [null] }] }, { circles: [{ ...one, segments: [{ id: "s", x: 10, y: 0 }] }] },
  { circles: [{ ...one, segments: [{ id: "s", x: 10, y: 0, text: 5 }] }] }, { circles: [{ ...one, label: 7 }] },
];
for (const bad of shapes) check(() => assert.ok(refusedWith(() => structure(asDiagram(bad))), JSON.stringify(bad)));
// A circle of {circles} without segments gets an empty list, so that it is drawn and can be chosen.
check(() => assert.deepEqual(asDiagram({ circles: [one] }).circles[0].segments, []));
check(() => assert.doesNotThrow(() => structure(asDiagram({ circles: [one] }))));

// Rectangles of STRUCTs (試案 2026-12-11): JSON of the wrong shape and unclear geometry are refused with
// EditError, as for circles; a rectangle counts as an item for freeAngle and keeps its place in asDiagram.
const box = (id, x, y, w, h, fields = []) => ({ id, label: "STRUCT P", corners: [{ x: x - w / 2, y: y - h / 2 }, { x: x + w / 2, y: y - h / 2 }, { x: x + w / 2, y: y + h / 2 }, { x: x - w / 2, y: y + h / 2 }], fields });
const outer = circle("c1", 0, 0, 100, [on(circle("c1", 0, 0, 100), "a", 90)]);
const withBox = { circles: [outer], rects: [box("r", -40, 0, 30, 20, [{ id: "f", x: -52, y: 0, text: "a Int" }])] };
check(() => assert.deepEqual(asDiagram(withBox), withBox));
check(() => assert.deepEqual(structure(withBox).order.get("c1"), ["a", "r"]));
check(() => assert.deepEqual(structure(withBox).order.get("r"), ["f"]));
check(() => assert.equal(structure(withBox).parent.get("r"), "c1"));
check(() => assert.ok(Math.abs(freeAngle(withBox, "c1") - 180) < 0.01, `freeAngle ${freeAngle(withBox, "c1")}: the rectangle counts`));
// find, names and added know rectangles and fields (web/editor/rects.mjs); a new rectangle is chosen, not its field.
check(() => assert.deepEqual([find(withBox, "r").rect.id, find(withBox, "f").field.text, find(withBox, "f").rect.id], ["r", "a Int", "r"]));
check(() => assert.deepEqual([...names(withBox)].sort(), ["a", "c1", "f", "r"]));
const withTwo = rects.addRect(withBox, "c1", freeAngle(withBox, "c1"), 12, "STRUCT Q", ["q Int"]);
check(() => assert.equal(added(withBox, withTwo), "c2"));
check(() => assert.equal(added(withBox, rects.addField(withBox, "r", "b Int")), "r-1"));
const boxes = [
  [{ ...withBox, rects: 1 }, /^rects must be an array$/],
  [{ ...withBox, rects: [null] }, /each rectangle must be an object/],
  [{ ...withBox, rects: [{ ...withBox.rects[0], label: 3 }] }, /the label must be a string/],
  [{ ...withBox, rects: [{ ...withBox.rects[0], corners: [] }] }, /corners must be an array of 4 points/],
  [{ ...withBox, rects: [{ ...withBox.rects[0], corners: [null, null, null, null] }] }, /corners must be an array of 4 points/],
  [{ ...withBox, rects: [{ ...withBox.rects[0], fields: [{ id: "f" }] }] }, /each field must be an object with a text/],
  [{ ...withBox, rects: [{ ...withBox.rects[0], fields: null }] }, /fields must be an array/],
  [{ ...withBox, rects: [{ ...withBox.rects[0], id: "a" }] }, /duplicate ID a/],
  [{ ...withBox, rects: [{ ...withBox.rects[0], id: "r 1" }] }, /rectangle IDs must be/],
  [{ ...withBox, rects: [box("r", -40, 0, 0, 20)] }, /two corners are at the same place/],
  [{ ...withBox, rects: [{ ...box("r", -40, 0, 30, 20), corners: box("r", -40, 0, 30, 20).corners.toReversed() }] }, /corners must go clockwise/],
  [{ ...withBox, rects: [{ ...box("r", -40, 0, 30, 20), corners: box("r", -40, 0, 30, 20).corners.with(2, { x: -15, y: 20 }) }] }, /is not a rectangle/],
  [{ circles: [], rects: [box("r", 0, 0, 30, 20)] }, /rectangle r: the outermost shape must be a circle/],
  [{ circles: [outer, circle("in", -40, 0, 2)], rects: [box("r", -40, 0, 30, 30)] }, /circle in is inside rectangle r/],
  [{ ...withBox, rects: [box("r", 0, 5, 20, 12)] }, /rectangle r is too close to the centre of circle c1/],
  [{ ...withBox, rects: [box("r", 90, 0, 30, 20)] }, /touch or cross/],
  [{ ...withBox, rects: [box("r", -40, 0, 30, 20, [{ id: "f", x: -52, y: 50, text: "" }])] }, /segment f is not inside rectangle r/],
];
for (const [bad, re] of boxes) check(() => assert.match(refusedWith(() => structure(asDiagram(bad))).message, re, JSON.stringify(bad)));
console.log(JSON.stringify({ editorScreen: dir, checks }));
