import assert from "node:assert/strict";
import { readdir, readFile } from "node:fs/promises";

// A magic circle keeps its meaning when it is moved, scaled or turned (docs/adr/0017-spatial-editor.md,
// 段階 1). For each built page (dist, dist-go) and each pack, every example of the page is drawn as the page
// draws it (tree -> layout), sent through a table of similarities (web/geometry.mjs transform) and run.
// Output, error and linear text must equal those of the untransformed drawing, which must run like the
// code itself. web/geometry.mjs must also answer internal/spatial/testdata/relation-cases.json as Go does.
//
// Usage: node scripts/check-circle-invariance.mjs [dir...]   (default: dist dist-go)

const dirs = process.argv.slice(2);
const root = new URL("../", import.meta.url);
const cases = JSON.parse(await readFile(new URL("internal/spatial/testdata/relation-cases.json", root), "utf8"));

const SCALES = [1e-3, 0.013, 7.5, 1e3];
const TURNS = Array.from({ length: 10 }, (_, i) => i * 37); // 0°..333°
const MOVES = [[1e5, -1e5], [-1e5, 1e5]];
const PACKS = ["latin", "younger"];

// Programs besides the page examples: the examples of the CLI (examples/*.rist and examples/atcoder/*.rist,
// with <name>.in as input), and one that fails while running, so that errors are compared too.
const extra = {
  overflow: "m := 9223372036854775807᛬ print(m)᛬ IF m > 0 { print(m + 1) } ELSE { print(0) }",
};
const extraInputs = {};
for (const dir of ["examples/", "examples/atcoder/"]) {
  const files = (await readdir(new URL(dir, root))).filter((f) => f.endsWith(".rist")).sort();
  assert.ok(files.length > 0, `no examples in ${dir}`);
  for (const file of files) {
    const name = `${dir}${file}`;
    const src = await readFile(new URL(name, root), "utf8");
    // A magic circle cannot hold a CLASS or an INTERFACE yet (ADR 0024, 段階 5): such an example has no circle to compare.
    if (/^(CLASS|INTERFACE) /m.test(src)) continue;
    extra[name] = src;
    const input = new URL(name.replace(/\.rist$/, ".in"), root);
    extraInputs[name] = await readFile(input, "utf8").catch(() => "");
  }
}

function checkGeometry(geometry) {
  const { relation, parents, clockwiseDeg, ambiguousAt, transform } = geometry;
  for (const { name, a, b, want } of cases.relations) assert.equal(relation(a, b), want, name);
  const center = { x: 0, y: 0 };
  const start = { x: 0, y: -100 };
  // Absolute angles: y is down, so right of a top marker is a quarter turn clockwise. The gap cases mirror
  // each other and would pass with the direction reversed.
  for (const [p, want] of [[{ x: 100, y: 0 }, 90], [{ x: 0, y: 100 }, 180], [{ x: -100, y: 0 }, 270], [start, 0]]) {
    assert.ok(Math.abs(clockwiseDeg(center, start, p) - want) < 1e-9, `clockwiseDeg to ${JSON.stringify(p)} is ${want}`);
  }
  for (const { name, points, at } of cases.gaps) assert.equal(ambiguousAt(center, start, points), at, name);
  for (const { name, circles, parents: want } of cases.parents) {
    const got = parents(circles);
    for (const c of circles) assert.equal(got.get(c)?.id ?? null, want[c.id], `${name}: ${c.id}`);
  }
  // transform keeps the shape and refuses a mirror or a collapse.
  const c = { id: "c1", label: "L", center: { x: 1, y: 2 }, radius: 3, start: { x: 1, y: -1 }, segments: [{ id: "s", x: 4, y: 2, text: "t" }] };
  const t = transform({ circles: [c] }, { rotateDeg: 90, scale: 2, dx: 10, dy: 0, about: { x: 1, y: 2 } }).circles[0];
  assert.deepEqual([t.id, t.label, t.radius, t.segments[0].text], ["c1", "L", 6, "t"]);
  assert.ok(Math.abs(t.segments[0].x - 11) < 1e-12 && Math.abs(t.segments[0].y - 8) < 1e-12, JSON.stringify(t));
  assert.equal(c.center.x, 1, "transform must not change its input");
  for (const scale of [0, -1, NaN, Infinity]) assert.throws(() => transform(c, { scale }), RangeError);
  return cases.relations.length + cases.gaps.length + cases.parents.length;
}

const strip = ({ runMs, ...rest }) => rest;

async function checkDir(dir) {
  const base = new URL(`${dir}/`, root);
  const geometry = await import(new URL("geometry.mjs", base));
  const geometryCases = checkGeometry(geometry);
  const { layout } = await import(new URL("layout.mjs", base));
  const { examples, inputs } = await import(new URL("examples.mjs", base));
  const { loadRista } = await import(new URL("wasm.mjs", base));
  const wasm = await readFile(new URL("rista.wasm", base));
  const url = URL.createObjectURL(new Blob([wasm], { type: "application/wasm" }));
  const results = [];
  let runs = 0;
  try {
    const rista = await loadRista(url);
    for (const [name, latin] of Object.entries({ ...examples, ...extra })) {
      const input = inputs[name] ?? extraInputs[name] ?? "";
      for (const pack of PACKS) {
        const label = `${dir} ${name} ${pack}`;
        const converted = rista.convert(latin, "latin", pack);
        assert.equal(converted.error, undefined, label);
        const text = converted.text;
        const { tree, error } = rista.tree(text, { pack });
        assert.equal(error, undefined, label);
        const drawing = layout(tree);
        const want = strip(rista.runCircle(drawing, input, { pack }));
        const direct = strip(rista.run(text, input, { pack }));
        // A page example with a CLASS or an INTERFACE (ADR 0024) runs from the code; its drawing is refused
        // until a magic circle can hold one (段階 5), so it has no meaning to keep under the transforms.
        if (/^(CLASS|INTERFACE) /m.test(latin)) {
          assert.equal(direct.error, undefined, `${label}: code`);
          assert.match(want.error ?? "", /a magic circle cannot hold (a CLASS|an INTERFACE) yet/, `${label}: drawing refused`);
          results.push({ name, pack, refused: want.error });
          continue;
        }
        assert.equal(want.output, direct.output, `${label}: drawing and code`);
        assert.equal(want.error === undefined, direct.error === undefined, `${label}: drawing and code`);
        assert.equal(want.linear, text, `${label}: linear text`);
        assert.equal(want.error !== undefined, name === "overflow", `${label}: error`);
        for (const scale of SCALES) {
          for (const rotateDeg of TURNS) {
            for (const [dx, dy] of MOVES) {
              const got = strip(rista.runCircle(geometry.transform(drawing, { scale, rotateDeg, dx, dy }), input, { pack }));
              runs++;
              assert.deepEqual(got, want, `${label}: scale ${scale}, turn ${rotateDeg}°, move ${dx},${dy}`);
            }
          }
        }
        // A mirror image reads the other way round: another program, or an error. Every program here has
        // more than one statement, so the order matters.
        const mirrored = strip(rista.runCircle({ circles: drawing.circles.map(mirror) }, input, { pack }));
        assert.ok(mirrored.error !== undefined || mirrored.linear !== want.linear, `${label}: mirror kept the meaning`);
        results.push({ name, pack, ...want });
      }
    }
  } finally {
    URL.revokeObjectURL(url);
  }
  return { results, runs, geometryCases, wasmBytes: wasm.byteLength };
}

// mirror reflects a circle across the vertical line x = 0.
function mirror(c) {
  const flip = (p) => ({ ...p, x: -p.x });
  return { ...c, center: flip(c.center), start: flip(c.start), segments: c.segments.map(flip) };
}

const report = {};
let first;
for (const dir of dirs.length ? dirs : ["dist", "dist-go"]) {
  const { results, runs, geometryCases, wasmBytes } = await checkDir(dir);
  if (first) assert.deepEqual(results, first, `${dir} differs from the first build`);
  first ??= results;
  report[dir] = { programs: results.length, transformedRuns: runs, geometryCases, wasmBytes };
}
console.log(JSON.stringify(report));
