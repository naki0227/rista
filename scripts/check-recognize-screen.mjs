import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

// The state of the confirmation screen without a browser (web/recognize/draft.mjs and order.mjs,
// docs/adr/0020-recognition.md, 段階 2): nothing comes out to run before every element is confirmed and the
// gate has answered about the present texts. The gate is the real one of DIST (rista-recognize.wasm), and
// the order of the rows is compared with the compiler's tree of the same program (rista.wasm).
// scripts/check-recognize-browser.mjs checks the screen itself.
// Usage: node scripts/check-recognize-screen.mjs [dir]   (default: dist)
const dir = process.argv[2] ?? "dist";
const base = new URL(`../${dir}/`, import.meta.url);
await import(new URL("wasm_exec.js", base));
const { createDraft, unseen } = await import(new URL("recognize/draft.mjs", base));
const { readingOrder } = await import(new URL("recognize/order.mjs", base));
const { samples } = await import(new URL("recognize/samples.mjs", base));
const { createGate } = await import(new URL("recognize/gate.mjs", base));
const { start } = await import(new URL("wasm.mjs", base));
const bytes = await readFile(new URL("rista-recognize.wasm", base));
const gate = createGate(URL.createObjectURL(new Blob([bytes], { type: "application/wasm" })));
const rista = await start(await WebAssembly.compile(await readFile(new URL("rista.wasm", base))));

let checks = 0;
const same = (got, want, what) => (assert.deepEqual(got, want, what), checks++);
const ask = async (draft) => draft.answered(draft.revision, await gate.check(draft.reading()));
const open = async (reading) => {
  const draft = createDraft(structuredClone(reading));
  await ask(draft);
  return draft;
};
const key = (draft, id) => draft.rows.find((r) => r.id === id).key;
const confirmAll = (draft) => draft.rows.forEach((r) => draft.confirm(r.key));
const confirmedIDs = (draft) => draft.rows.filter((r) => draft.isConfirmed(r.key)).map((r) => r.id);

// Every element, one by one: only the last one makes it runnable, also when the gate accepts.
{
  const clean = { diagram: samples.doubtful.diagram, sigma: 0 };
  const draft = await open(clean);
  same([draft.verdict, draft.phase, draft.left], ["accept", "ready", 5]);
  for (const row of draft.rows) {
    same(draft.runnable(), null, `before ${row.id}`);
    same(draft.confirm(row.key), true);
  }
  const run = draft.runnable();
  same(rista.evaluateCircle(run, "", {}).output, "4\ntrue\n");
  same(rista.evaluateCircle(run, "", {}).linear, draft.program, "what runs is the program that was shown");
  run.circles[0].segments[0].text = "x := 0"; // a copy: the draft does not follow it
  same(draft.textOf(draft.rows[1]), "x := 7 - 3");
  draft.confirm(draft.rows[2].key, false);
  same([draft.left, draft.runnable()], [1, null]);
}

// A change takes back the element and the circle around it at once; the others stay.
{
  const draft = await open(samples.doubtful);
  same([draft.verdict, draft.doubts.length, draft.rows[0].doubts[0].kind], ["confirm", 1, "missing"]);
  same(draft.rows[1].candidates, ["x := 7 - 3", "x := 1 - 3"]);
  confirmAll(draft);
  assert.ok(draft.runnable());
  const before = draft.revision;
  same(draft.setText(key(draft, "s1"), "x := 7 - 3"), 0, "the same text changes nothing");
  assert.ok(draft.runnable());
  same(draft.setText(key(draft, "s1"), "x := 1 - 3"), 2);
  same([draft.phase, draft.runnable(), confirmedIDs(draft)], ["checking", null, ["s2", "s3", "s4"]]);
  same(draft.confirm(key(draft, "s1")), false, "nothing is confirmed before the gate has answered");
  same(draft.reading().alternatives, { s1: ["x := 7 - 3"] }, "what was read is a candidate now");
  same(draft.answered(before, { verdict: "accept", elements: [], doubts: [] }), null, "an old answer");
  draft.failed(before, "old");
  same(draft.phase, "checking");
  same(await ask(draft), 0);
  same([draft.phase, confirmedIDs(draft)], ["ready", ["s2", "s3", "s4"]]);
  // Back to the first text: the confirmation does not come back by itself.
  draft.setText(key(draft, "s1"), "x := 7 - 3");
  await ask(draft);
  same([draft.left, draft.runnable()], [2, null]);
}

// The gate saying something new about an element takes its confirmation back.
{
  const draft = await open({ ...samples.doubtful, alternatives: { s3: ["print(z)"] } });
  confirmAll(draft);
  same(draft.rows[3].reasons, [], "print(z) is not valid yet");
  draft.setText(key(draft, "s2"), "z := x");
  draft.setText(key(draft, "s4"), "print(z)");
  same(await ask(draft), 1);
  same([draft.isConfirmed(key(draft, "s3")), draft.isConfirmed(key(draft, "s1"))], [false, true]);
}

// A rejected reading names the element and cannot be confirmed; the other candidate mends it.
{
  const draft = await open(samples.rejected);
  same([draft.phase, draft.verdict, draft.program], ["rejected", "reject", ""]);
  same(draft.rows.filter((r) => r.reasons.length).map((r) => r.id), ["s3"]);
  confirmAll(draft);
  same([confirmedIDs(draft), draft.runnable()], [[], null]);
  draft.setText(key(draft, "s3"), "print(x)");
  await ask(draft);
  confirmAll(draft);
  assert.ok(draft.runnable());
  // Rejected again after everything was confirmed.
  draft.setText(key(draft, "s1"), "x := 7 -");
  await ask(draft);
  same([draft.phase, draft.runnable(), draft.isConfirmed(key(draft, "s1"))], ["rejected", null, false]);
  // Too long to be a reading, then a gate that cannot run, then an answer about something else.
  draft.setText(key(draft, "s1"), "x".repeat(5000));
  await ask(draft);
  same([draft.phase, draft.runnable(), draft.confirm(0)], ["error", null, false]);
  assert.match(draft.problem, /longer than 4096 bytes/);
  draft.setText(key(draft, "s1"), "x := 7 - 3");
  const good = await gate.check(draft.reading());
  draft.failed(draft.revision, "HTTP 404");
  same([draft.phase, draft.runnable(), draft.confirm(0)], ["failed", null, false]);
  const odd = [undefined, null, {}, { ...good, verdict: "yes" }, { ...good, verdict: undefined }, { ...good, elements: good.elements.slice(1) }, { ...good, elements: [...good.elements].reverse() }];
  for (const answer of odd) {
    draft.answered(draft.revision, answer);
    confirmAll(draft);
    same([draft.phase, draft.runnable()], ["error", null], JSON.stringify(answer)?.slice(0, 80));
  }
  draft.answered(draft.revision, good);
  confirmAll(draft);
  assert.ok(draft.runnable());
  draft.failed(draft.revision, "stopped");
  same([draft.left, draft.runnable()], [0, null], "all confirmed, but no answer that holds");
}

// Repeated IDs are refused, and are not mixed up; names that the gate ignores do not reach the run.
{
  const twice = structuredClone(samples.rejected);
  twice.diagram.circles[0].segments[1].id = "s1";
  const draft = await open(twice);
  same([draft.phase, draft.rows.length, new Set(draft.rows.map((r) => r.key)).size], ["rejected", 5, 5]);
  const extra = structuredClone(samples.doubtful);
  Object.assign(extra.diagram.circles[0], { note: "x" });
  Object.assign(extra.diagram.circles[0].segments[0], { shown: "no" });
  const other = await open(extra);
  confirmAll(other);
  assert.ok(!/note|shown/.test(JSON.stringify(other.runnable())));
  same((await open({ diagram: { circles: [] }, sigma: 0 })).runnable(), null, "no elements");
}
same(unseen("print(\u202e1)\n\u200b\u200b"), ["U+202E", "U+000A", "U+200B"]);
same(unseen("print(᚛ᚱᛁᛊᛏᚨ  日本᚜)"), []);
// Fillers, a joiner, variation selectors, the empty braille pattern, a soft hyphen and the spaces that are not U+0020.
const hidden = ["U+3164", "U+115F", "U+FFA0", "U+034F", "U+FE0F", "U+E0100", "U+2800", "U+00AD", "U+00A0", "U+2003", "U+3000"];
for (const name of hidden) same(unseen(`a ${String.fromCodePoint(parseInt(name.slice(2), 16))}b`), [name]);

// The order of the rows is the order in which the drawing is read: the compiler's tree of the program that
// the gate lowered has the same shapes at the same places. Noise in the texts is as the gate read them.
const flat = (tree, path, out) => {
  out.push(path);
  tree.items.forEach((item, i) => {
    const next = `${path}.${i + 1}`;
    if (item.circle) flat(item.circle, next, out);
    else out.push(next, ...(item.struct?.fields ?? []).map((_, k) => `${next}.${k + 1}`));
  });
  return out;
};
const cases = JSON.parse(await readFile(new URL("../internal/recoggate/testdata/verdicts.json", import.meta.url), "utf8"));
let ordered = 0;
let nested = 0;
let rects = 0;
for (const c of [...cases, ...Object.values(samples).map((reading) => ({ name: "sample", reading, options: {} }))]) {
  const want = c.want ?? (await gate.check(c.reading));
  if (want.error) continue;
  const rows = readingOrder(c.reading.diagram);
  same(rows.map((r) => r.key).sort((a, b) => a - b), want.elements.map((_, i) => i), `${c.name}: every element once`);
  if (want.verdict === "reject") continue;
  const { tree, error } = rista.circleTree(want.program, c.options ?? {});
  assert.equal(error, undefined, c.name);
  same(rows.map((r) => r.path), flat(tree, "1", []), `${c.name}: paths`);
  const shapes = [];
  const read = (t) => (shapes.push(t.label ?? ""), t.items.forEach((i) => (i.circle ? read(i.circle) : i.struct ? shapes.push(i.struct.label, ...i.struct.fields) : shapes.push(i.text))));
  read(tree);
  same(rows.map((r) => (r.item.label ?? r.item.text ?? "").replace(/\s+/g, "")), shapes.map((t) => t.replace(/\s+/g, "")), `${c.name}: texts`);
  ordered++;
  if (rows.some((r) => r.depth > 1)) nested++;
  if (c.reading.diagram.rects?.length) rects++;
}
assert.ok(ordered > 50 && nested > 20, `${ordered} drawings compared, ${nested} nested`);
console.log(JSON.stringify({ recognizeScreen: "ok", dir, checks, ordered, nested, rects }));
process.exit(0); // the instances wait for calls
