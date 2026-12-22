import assert from "node:assert/strict";
import { readdir, readFile } from "node:fs/promises";

// The texts along the rings (web/arc.mjs) and the editor's operations that make room for them
// (web/editor/spread.mjs; docs/adr/0017-spatial-editor.md, 2026-12-22, 試案), without a browser:
// - in the drawing of every example, in every pack, each text ends before the next anchor and before ᛭, none is
//   drawn small for want of room, the band of each ring stays inside the 15% that is its own, and circles and
//   rectangles keep their margins,
// - every signature stands at the centre there, a long one is broken into lines in time, and one whose centre is
//   covered moves beside or over what covers it and stays large enough to see,
// - in rings with anchors at random places no two texts overlap, and a text with too little room is marked,
// - spreading a ring and adding a statement keep the program: order, texts, nesting, and the run.
// Usage: node scripts/check-arc.mjs [dist]
const base = new URL(`../${process.argv[2] ?? "dist"}/`, import.meta.url);
const root = new URL("../", import.meta.url);
const arc = await import(new URL("arc.mjs", base));
const { MIN_GAP_DEG, TOLERANCE, clockwiseDeg, parents, relation } = await import(new URL("geometry.mjs", base));
const { layout } = await import(new URL("layout.mjs", base));
const { examples, inputs } = await import(new URL("examples.mjs", base));
const { shapes, structure } = await import(new URL("editor/structure.mjs", base));
const ops = await import(new URL("editor/ops.mjs", base));
const { addAfter, addLast, childAfter, displaced, spread, tight } = await import(new URL("editor/spread.mjs", base));
const { loadRista } = await import(new URL("wasm.mjs", base));
const rista = await loadRista(URL.createObjectURL(new Blob([await readFile(new URL("rista.wasm", base))], { type: "application/wasm" })));

const near = (a, b, what) => assert.ok(Math.abs(a - b) < 1e-9, `${what}: ${a}, wanted ${b}`);
const inside = (d, c) => {
  const all = shapes(d);
  const of = parents(all);
  return all.filter((o) => of.get(o) === c);
};
const planOf = (d, c) => arc.ringPlan(c, inside(d, c).map((o) => o.center));

// endsBefore checks that no text of plan reaches the next anchor or the start marker.
function endsBefore(plan, what) {
  plan.texts.forEach((t, i) => {
    const end = arc.letters(t).end;
    const next = plan.texts[i + 1]?.at ?? 360;
    assert.ok(end < next, `${what}: ${t.s.id} ends at ${end}°, the next is at ${next}°`);
    assert.ok(t.size > 0 && t.size <= plan.size && plan.size <= arc.TEXT_MAX, `${what}: ${t.s.id} has letters of ${t.size}, the ring of ${plan.size}`);
  });
}

// Widths and letters.
near(arc.advance("ᚠᚢᚦ"), 3 * arc.width("ᚠ"), "runes have one width");
near(arc.advance("e\u0301"), arc.width("e"), "a combining mark has no width");
for (const [text, want] of [["ab c", ["a", "b", "c"]], ["e\u0301x", ["e\u0301", "x"]], ["\u{1f600}ᛅ", ["\u{1f600}", "ᛅ"]], ["", []], ["   ", []]]) {
  const got = arc.letters({ text, at: 90, size: 0.1 });
  assert.deepEqual(got.letters.map((l) => l.ch), want, JSON.stringify(text));
  assert.ok(got.letters.every((l, i) => l.at > (got.letters[i - 1]?.at ?? 90)), `${JSON.stringify(text)} runs clockwise`);
}
// A signature: nothing is lost but the spaces at the breaks, and one line stays one when it is large enough.
for (const label of ["FUNC insert(k Int) Bool", "CLASS BST", "FUNC f(a Int᛫ b Int) Int", "ᚠ", "", "x".repeat(400)]) {
  const got = arc.lines(label, 0.2);
  assert.equal(got.lines.join("").replaceAll(" ", ""), label.replaceAll(" ", ""), label);
  assert.ok(got.lines.length === 1 || got.size > arc.lines(label, 0).size, `${label}: broken into ${got.lines.length} lines for smaller letters`);
}
assert.equal(arc.lines("CLASS BST", 0.1).lines.length, 1);
assert.ok(arc.lines("FUNC insert(k Int) Bool", 0.2).lines.length > 1);
// A file may hold a signature, or a statement, of 1 MiB: both are planned at every redraw. The first breaking of lines
// took 88 s for 2,000 parameters.
const parameters = (n) => `FUNC f(${Array.from({ length: n }, (_, i) => `a${i} Int`).join("᛫ ")}) Int`;
for (const [n, most] of [[2000, 2000], [100000, 10000]]) {
  const from = performance.now();
  const got = arc.lines(parameters(n), 0.2);
  const ms = performance.now() - from;
  assert.ok(ms < most, `${n} parameters took ${ms} ms`);
  assert.equal(got.lines.join("").replaceAll(" ", ""), parameters(n).replaceAll(" ", ""), `${n} parameters`);
  assert.ok(got.lines.length > 10 && got.size > 0, `${n} parameters: ${got.lines.length} lines`);
}
for (const [chars, most] of [[5000, 1], [12000, 1], [12001, 2], [1 << 20, 88]]) assert.equal(arc.runOf(chars), most, `${chars} letters`);
{
  const t = { text: "print(᚛e\u0301 b᚜) ᚠ", at: 10, size: 0.01 };
  const [one, three] = [arc.letters(t), arc.letters(t, 3)];
  assert.equal(three.letters.map((l) => l.ch).join("").replaceAll(" ", ""), t.text.replaceAll(" ", ""), "letters in runs lose nothing");
  assert.equal(three.end, one.end);
  assert.ok(three.letters.length < one.letters.length / 2 && three.letters.every((l, i) => l.at > (three.letters[i - 1]?.at ?? 10)));
}

// Signatures with a circle over the centre: beside it while there is room, and over it when there is none.
{
  const c = { id: "c1", center: { x: 3, y: -4 }, radius: 100, start: { x: 3, y: -104 }, segments: [], label: "FUNC f(n Int) Int" };
  const child = (x, y, radius) => ({ id: "c2", center: { x: 3 + x, y: -4 + y }, radius, start: { x: 3 + x, y: -4 + y - radius }, segments: [] });
  for (const [x, y, radius, want] of [[60, 0, 15, "centre"], [0, 0, 25, "beside"], [20, 5, 25, "beside"], [0, 0, 70, "over"], [16, 0, 59, "beside"]]) {
    const kid = child(x, y, radius);
    for (const label of [c.label, "CLASS BST", parameters(60)]) {
      const what = `${label.slice(0, 20)} with a circle of ${radius} at ${x},${y}`;
      const p = arc.labelPlan({ ...c, label }, [kid]);
      if (label === c.label) assert.equal(p.place, want, what);
      const block = Math.max(...p.lines.map((row, i) => Math.hypot(arc.advance(row) / 2, Math.abs(i - (p.lines.length - 1) / 2) * arc.LINE + 0.5))) * p.size;
      const off = Math.hypot(p.center.x - c.center.x, p.center.y - c.center.y);
      assert.ok(off + block <= 100, `${what}: it reaches ${off + block} of 100`);
      if (label !== parameters(60)) assert.ok(p.size >= 100 * arc.LABEL_MIN, `${what}: letters of ${p.size}`);
      else assert.ok(p.size > 1, `${what}: letters of ${p.size}`);
      const apart = Math.hypot(p.center.x - kid.center.x, p.center.y - kid.center.y);
      if (p.place !== "over") assert.ok(apart > block + radius * (1 + TOLERANCE) - 1e-9, `${what}: ${apart} from the circle, ${block} and ${radius}`);
    }
    assert.deepEqual(displaced({ circles: [c, kid] }), want === "centre" ? [] : [{ id: "c1", place: want }]);
  }
}

// Every example in every pack.
const programs = { ...examples };
for (const dir of ["examples/", "examples/atcoder/"]) {
  for (const file of (await readdir(new URL(dir, root))).filter((f) => f.endsWith(".rist"))) programs[dir + file] = await readFile(new URL(dir + file, root), "utf8");
}
let texts = 0;
let smallest = 1;
const drawings = [];
for (const [name, latin] of Object.entries(programs)) {
  for (const { id: pack } of rista.packs()) {
    const what = `${name} ${pack}`;
    const { tree, error } = rista.tree(rista.convert(latin, "latin", pack).text, { pack });
    assert.equal(error, undefined, what);
    const d = layout(tree);
    drawings.push({ what, d, pack, name });
    assert.deepEqual(displaced(d), [], `${what}: signatures away from the centre`);
    const { order } = structure(d); // clear: gaps of 3°, nesting, margins
    for (const c of d.circles) {
      const plan = planOf(d, c);
      endsBefore(plan, `${what} ${c.id}`);
      assert.deepEqual(plan.texts.filter((t) => t.tight).map((t) => t.s.id), [], `${what} ${c.id}: texts without room`);
      assert.deepEqual(plan.texts.map((t) => t.s.id), order.get(c.id).filter((id) => c.segments.some((s) => s.id === id)), `${what} ${c.id}: the reading order`);
      assert.ok(plan.size * arc.BAND < TOLERANCE, `${what} ${c.id}: the band is ${plan.size * arc.BAND} of the radius`);
      texts += plan.texts.length;
      smallest = Math.min(smallest, plan.size);
    }
    const all = shapes(d);
    all.forEach((a, i) => all.slice(i + 1).forEach((b) => assert.notEqual(relation(a, b), "ambiguous", `${what}: ${a.id} and ${b.id}`)));
  }
}
// As many statements as a ring can hold at 3°, short and long.
for (const n of [1, 2, 30, 70, 118]) {
  const d = layout({ items: Array.from({ length: n }, (_, i) => ({ text: i % 7 ? "x = 1" : "print(someFunction(x᛫ y))" })) });
  assert.equal(structure(d).order.get("c1").length, n);
  assert.deepEqual(tight(d), [], `${n} statements`);
  endsBefore(planOf(d, d.circles[0]), `${n} statements`);
}

function mulberry32(seed) {
  return () => {
    seed = (seed + 0x6d2b79f5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}
// Random rings, turned: the plan never overlaps, and spreading them helps or is refused.
let marked = 0;
let spreads = 0;
const samples = ["x := 1", "print(1)", "ᚠᚢᚦᛅᚱᚴ := 2", "", "print(join(chars(s)᛫ ᚛, ᚜))", "i = i + 1", "e\u0301 := 3", "RETURN SELF.left.size + SELF.right.size + 1"];
for (let seed = 1; seed <= 400; seed++) {
  const rand = mulberry32(seed);
  const turn = rand() * 360;
  const c = { id: "c1", center: { x: 5, y: -7 }, radius: 100, segments: [] };
  c.start = ops.at({ ...c, start: { x: 5, y: -107 } }, turn);
  for (let at = 5 + rand() * 20, k = 0; at < 355; at += 4.6 + rand() * 60) c.segments.push({ id: `s${k++}`, ...ops.at(c, at), text: samples[Math.floor(rand() * samples.length)] });
  const d = { circles: [c] };
  endsBefore(planOf(d, c), `seed ${seed}`);
  const before = tight(d);
  marked += before.length;
  try {
    const after = spread(d, "c1");
    assert.deepEqual([...structure(after).order], [...structure(d).order], `seed ${seed}: the order`);
    assert.deepEqual(tight(after), [], `seed ${seed}: spread, and still without room`);
    assert.deepEqual(after.circles[0].start, c.start, `seed ${seed}: ᛭ stays`);
    spreads++;
  } catch (error) {
    if (!(error instanceof ops.EditError)) throw error;
    assert.deepEqual(before, [], `seed ${seed}: ${error.message}`);
  }
}
assert.ok(marked > 50 && spreads > 100, `${marked} texts without room, ${spreads} spread`);

// Spreading and adding keep the program, with circles and rectangles inside. The statements of the outermost ring are
// first pushed against what follows, as a person might leave them.
let kept = 0;
let blocks = 0;
for (const { what, d, pack, name } of drawings.filter((x) => x.name in examples || x.name === "examples/records.rist")) {
  const run = (x) => (({ output, error, linear }) => ({ output, error, linear }))(rista.runCircle(x, inputs[name] ?? "", { pack }));
  const want = run(d);
  const crowded = structuredClone(d);
  const c = crowded.circles[0];
  const { order } = structure(d);
  const angles = order.get(c.id).map((id) => clockwiseDeg(c.center, c.start, c.segments.find((s) => s.id === id) ?? shapes(crowded).find((o) => o.id === id).center));
  order.get(c.id).forEach((id, i) => {
    const s = c.segments.find((o) => o.id === id);
    if (s) Object.assign(s, ops.at(c, (angles[i + 1] ?? 360) - 5));
  });
  assert.deepEqual(run(crowded), want, `${what}: crowded`);
  try {
    const after = spread(crowded, c.id);
    assert.deepEqual(run(after), want, `${what}: spread`);
    assert.deepEqual(after.circles.map((o) => [o.id, o.radius]), d.circles.map((o) => [o.id, o.radius]), `${what}: the radii`);
    kept++;
  } catch (error) {
    if (!(error instanceof ops.EditError)) throw error;
    assert.deepEqual(tight(crowded).filter((id) => c.segments.some((s) => s.id === id)), [], `${what}: ${error.message}`);
  }
  // A statement after each statement of the outermost ring: next in the order, but for the circles that follow.
  for (const s of d.circles[0].segments) {
    const after = addAfter(d, c.id, s.id, null, "print(1)");
    const [now, was] = [structure(after).order.get(c.id), order.get(c.id)];
    const fresh = now.find((id) => !was.includes(id));
    assert.deepEqual(now.filter((id) => id !== fresh), was, `${what}: added after ${s.id}`);
    const between = now.slice(now.indexOf(s.id) + 1, now.indexOf(fresh));
    // A circle right after it, before what follows; one may be refused where the circles leave no room.
    try {
      const block = structure(childAfter(d, c.id, s.id)).order.get(c.id);
      assert.ok(!was.includes(block[block.indexOf(s.id) + 1]) && block.length === was.length + 1, `${what}: a circle after ${s.id}`);
      blocks++;
    } catch (error) {
      if (!(error instanceof ops.EditError)) throw error;
    }
    assert.ok(between.every((id) => !d.circles[0].segments.some((o) => o.id === id)), `${what}: ${between} between ${s.id} and the new one`);
  }
}
assert.ok(blocks > 100, `only ${blocks} circles after a statement`);
assert.ok(kept > 5, `only ${kept} drawings spread`);

// A program written from an empty circle, each statement after the one before.
{
  let d = { circles: [{ id: "c1", center: { x: 0, y: 0 }, radius: 100, start: { x: 0, y: -100 }, segments: [] }] };
  let last = null;
  for (let i = 0; i < 40; i++) {
    const before = new Set(d.circles[0].segments.map((s) => s.id));
    d = addAfter(d, "c1", last, 180, `print(${i})`);
    last = d.circles[0].segments.find((s) => !before.has(s.id)).id;
    assert.deepEqual(tight(d), [], `${i + 1} statements`);
  }
  // The same with Enter: each line after the last statement, whatever circle stands there.
  let e = { circles: [{ ...d.circles[0], segments: [] }] };
  for (let i = 0; i < 40; i++) e = addLast(e, "c1", `print(${i})`);
  assert.deepEqual(e, d, "lines written one after the other");
  assert.equal(rista.runCircle(d).output, Array.from({ length: 40 }, (_, i) => `${i}\n`).join(""));
  assert.throws(() => addAfter(d, "c1", last, 180, "a\nb"), (e) => e instanceof ops.EditError && /U\+000A/.test(e.message));
  assert.throws(() => spread(d, "nope"), (e) => e instanceof ops.EditError && /no circle/.test(e.message));
  assert.ok(MIN_GAP_DEG === 3);
}
console.log(JSON.stringify({ arc: "ok", drawings: drawings.length, texts, smallest: Number(smallest.toFixed(4)), marked, spreads, kept, blocks }));
