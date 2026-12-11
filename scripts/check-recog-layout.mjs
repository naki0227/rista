import assert from "node:assert/strict";
import { readFile, writeFile } from "node:fs/promises";
import { layout } from "../web/layout.mjs";

// internal/recogeval lays circle trees out with a Go copy of web/layout.mjs, so that the evaluation of
// misrecognition (docs/adr/0020-recognition.md, 段階 1) measures the margins the page draws. Both sides are
// pinned by internal/recogeval/testdata/layout-golden.json: Go by TestLayoutGolden, the page by this script.
// The trees in the file come from the compiler (spatial.FromProgramIn); the diagrams from web/layout.mjs.
//
// Usage: node scripts/check-recog-layout.mjs [--write]   (--write recomputes the diagrams of the file)

const file = new URL("../internal/recogeval/testdata/layout-golden.json", import.meta.url);
const golden = JSON.parse(await readFile(file, "utf8"));
const write = process.argv.includes("--write");
for (const c of golden.cases) {
  const got = layout(c.tree);
  if (write) c.diagram = got;
  else assert.deepEqual(got, c.diagram, c.name);
}
if (write) await writeFile(file, JSON.stringify(golden, null, 1) + "\n");
console.log(`recognition layout: ${golden.cases.length} trees ${write ? "written" : "match web/layout.mjs"}`);
