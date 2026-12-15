import { mkdir, writeFile } from "node:fs/promises";
import { readFile } from "node:fs/promises";

// Writes the golden files of internal/circlefile (docs/adr/0017-spatial-editor.md, 段階 3) with the page's
// own writer, so that the Go reader and writer are checked against the bytes the page saves: for some of
// the page's examples, NAME.ristc (the page's drawing saved by web/editor/file.mjs) and NAME.rist (the
// linear code it was drawn from). records is not an example of the page: it draws a STRUCT as a rectangle
// (the key "rects" of a file, 試案 2026-12-11). classes draws a CLASS and an INTERFACE as circles (ADR 0024, 10).
// Run it after scripts/build-wasm.sh when the page's layout or the
// format changes; scripts/check-editor-file.mjs checks that the page still reads and writes them the same.
// Usage: node scripts/make-circlefile-golden.mjs [dist]
const base = new URL(`../${process.argv[2] ?? "dist"}/`, import.meta.url);
const { serializeCircleFile } = await import(new URL("editor/file.mjs", base));
const ops = await import(new URL("editor/ops.mjs", base));
const { layout } = await import(new URL("layout.mjs", base));
const { examples } = await import(new URL("examples.mjs", base));
const { exampleIn } = await import(new URL("packs.mjs", base));
const { loadRista } = await import(new URL("wasm.mjs", base));
const wasm = await readFile(new URL("rista.wasm", base));
const rista = await loadRista(URL.createObjectURL(new Blob([wasm], { type: "application/wasm" })));

const out = new URL("../internal/circlefile/testdata/ok/", import.meta.url);
await mkdir(out, { recursive: true });
const drawing = (code, pack) => {
  const { tree, error } = rista.tree(code, { pack });
  if (error !== undefined) throw new Error(error);
  return layout(tree);
};
const cases = [
  ["fizzbuzz", "latin", (d) => d],
  ["fizzbuzz-turned", "latin", (d) => ops.scaleAll(ops.rotateAll(d, 137), 0.7)],
  ["functions", "latin", (d) => d],
  ["hello", "latin", (d) => d],
  ["strings", "latin", (d) => d],
  ["fizzbuzz-younger", "younger", (d) => d],
  ["records", "latin", (d) => d],
  ["records-turned", "latin", (d) => ops.scaleAll(ops.rotateAll(d, 137), 0.7)],
  ["classes", "latin", (d) => d],
  ["classes-younger", "younger", (d) => d],
];
const records =
  "STRUCT Edge { to Int\u16ec cost Int }\u16ec FUNC w(e Edge) Int { RETURN e.cost }\u16ec VAR h Heap[Edge]\u16ec push(h\u16eb Edge(2\u16eb 5))\u16ec push(h\u16eb Edge(1\u16eb 9))\u16ec print(w(top(h)))";
for (const [name, pack, change] of cases) {
  const example = name.split("-")[0];
  const { text: code, error } = exampleIn(rista.convert, examples[example] ?? records, pack);
  if (error !== undefined) throw new Error(error);
  await writeFile(new URL(`${name}.rist`, out), `${code}\n`);
  await writeFile(new URL(`${name}.ristc`, out), serializeCircleFile(change(drawing(code, pack)), pack));
}
console.log(JSON.stringify({ golden: cases.length }));
