import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { band, doubled, line, nestedBand, program, ring, start as startMark, word } from "./stroke-samples.mjs";

// Drawing by hand without a browser (web/recognize/strokes.mjs and found.mjs; docs/adr/0020-recognition.md, 段階 3):
// undo and the limits of the strokes, and that no reading comes out while a line is not read, a circle has no
// start or a text is blank. The recognizer and the gate are the real ones of DIST, and the last step is the
// state of the confirmation screen (draft.mjs), which still lets nothing run before every element is confirmed.
// scripts/check-draw-browser.mjs checks the panel itself.
// Usage: node scripts/check-draw.mjs [dir]   (default: dist)
const dir = process.argv[2] ?? "dist";
const base = new URL(`../${dir}/`, import.meta.url);
await import(new URL("wasm_exec.js", base));
const load = (name) => import(new URL(`recognize/${name}.mjs`, base));
const { MAX_POINTS, MAX_STROKES, createStrokes, pathOf } = await load("strokes");
const { LEFTOVER, NO_CIRCLE, createFound } = await load("found");
const { createDraft } = await load("draft");
const { createGate } = await load("gate");
const { start } = await import(new URL("wasm.mjs", base));
const gate = createGate(URL.createObjectURL(new Blob([await readFile(new URL("rista-recognize.wasm", base))], { type: "application/wasm" })));
const rista = await start(await WebAssembly.compile(await readFile(new URL("rista.wasm", base))));

let checks = 0;
const part = (name) => console.error(`draw: ${name} (${Math.round(performance.now())} ms)`); // where it was, if it hangs
const same = (got, want, what) => (assert.deepEqual(got, want, what), checks++);
const says = (got, want, what) => (assert.match(got, want, what), checks++);

// draw puts strokes [x, y, x, y, …] on the paper as the pen does.
function draw(paper, ...strokes) {
  for (const s of strokes) {
    assert.ok(paper.begin(s[0], s[1]));
    for (let i = 2; i < s.length; i += 2) assert.ok(paper.extend(s[i], s[i + 1]));
    paper.end();
  }
  return paper;
}
const lines = (paper) => paper.items.map((s) => s.points);

// Strokes and undo.
part("strokes");
{
  const paper = createStrokes();
  same([paper.undo(), paper.canUndo, paper.extend(1, 1)], [null, false, false], "an empty paper");
  draw(paper, [10, 10, 20, 20], [30, 30], [40, 40, 40.5, 40, 50, 40]);
  same(lines(paper), [[10, 10, 20, 20], [30, 30], [40, 40, 50, 40]], "a dot is a stroke, and a point too close to the last is left out");
  same(pathOf(paper.items), "M10 10L20 20M30 30h0M40 40L50 40");
  paper.begin(1, 1);
  same(paper.begin(2, 2), false, "one stroke at a time");
  const at = paper.revision;
  paper.cancel();
  same([lines(paper).length, paper.revision, paper.current], [3, at, null], "a cancelled stroke leaves nothing");
  const [first, second, third] = paper.items.map((s) => s.id);
  paper.remove([second]);
  same(paper.items.map((s) => s.id), [first, third]);
  paper.remove([99]);
  draw(paper, [5, 5]);
  paper.clear();
  paper.clear();
  same([lines(paper), paper.canUndo], [[], true]);
  const before = paper.revision;
  same(paper.undo(), "clear");
  same([paper.items.length, paper.revision > before], [3, true], "clear is taken back in one step, and is a change");
  same([paper.undo(), paper.undo()], ["stroke", "remove"]);
  same(paper.items.map((s) => s.id), [first, second, third], "at its place, with its ID");
  same([paper.undo(), paper.undo(), paper.undo(), paper.undo(), paper.items.length], ["stroke", "stroke", "stroke", null, 0]);
  draw(paper, [-5, 2000, 3000, -7]);
  same(lines(paper), [[0, 1000, 1000, 0]], "a stroke stays on the paper");
  assert.ok(paper.items[0].id > third);
}

// The limits: of the page, and that they are those of the recognizer.
part("limits");
{
  const paper = createStrokes({ maxStrokes: 3, maxPoints: 6 });
  draw(paper, [0, 0, 10, 0], [0, 0, 10, 0]);
  paper.begin(0, 0);
  same([paper.extend(10, 0), paper.extend(20, 0), paper.extend(20, 0)], [true, false, false], "no room for a seventh point");
  paper.end();
  same([lines(paper)[2], paper.begin(0, 0)], [[0, 0, 10, 0], false], "what was drawn stays");
  paper.undo();
  same([paper.begin(0, 0), paper.cancel(), paper.begin(0, 0)], [true, undefined, true], "undo and cancel make room");
  // Undo and clear in the middle of a stroke: its points still count.
  for (const less of ["undo", "clear"]) {
    const drawing = createStrokes({ maxPoints: 6 });
    draw(drawing, [0, 0, 10, 0]);
    drawing.begin(0, 0);
    drawing.extend(10, 0);
    drawing[less]();
    same([20, 30, 40, 50, 60].map((x) => drawing.extend(x, 0)), [true, true, true, true, false], `${less} in the middle of a stroke`);
  }
  const few = createStrokes({ maxStrokes: 1 });
  draw(few, [0, 0]);
  same(few.begin(1, 1), false);
  few.clear();
  same(few.begin(1, 1), true);
  const kind = async (strokes) => (await gate.read(strokes)).kind;
  const dots = (n) => Array.from({ length: n }, (_, i) => [i % 50, Math.floor(i / 50)]);
  same([await kind(dots(MAX_STROKES + 1)), await kind(dots(MAX_STROKES)) === "too-large"], ["too-large", false], "MAX_STROKES");
  const long = (n) => [Array.from({ length: 2 * n }, (_, i) => i % 1000)];
  same([await kind(long(MAX_POINTS + 1)), await kind(long(MAX_POINTS)) === "too-large"], ["too-large", false], "MAX_POINTS");
}

const read = async (paper, texts = new Map()) => {
  const answer = await gate.read(lines(paper));
  assert.equal(answer.error, undefined);
  return createFound(answer, paper.items, texts);
};
const ids = (rows) => rows.map((r) => r.id);

// A whole program: found, typed, checked, confirmed and run.
part("program");
{
  const texts = new Map();
  const paper = draw(createStrokes(), ...program());
  let found = await read(paper, texts);
  same([ids(found.rows), found.rows.map((r) => r.path), found.blocked, found.problems, found.notes], [["r1", "r1-s1", "r1-s2"], ["1", "1.1", "1.2"], false, [], []]);
  same([ids(found.blanks()), found.fill()], [["r1-s1", "r1-s2"], null]);
  same(found.rows.map(found.hasField), [false, true, true], "the circle has nothing at its centre");
  found.setText("r1-s1", "x := 7 - 3");
  // Every space of Go's strings.TrimSpace, as recogstroke.Fill has it.
  for (const space of ["", ..."\t\n\v\f\r \u0085\u00a0\u1680\u2000\u2005\u200a\u2028\u2029\u202f\u205f\u3000"]) {
    found.setText("r1-s2", space + space);
    same([ids(found.blanks()), found.fill()], [["r1-s2"], null], `blank ${JSON.stringify(space)}`);
  }
  found.setText("r1-s2", "print(x)");
  const reading = found.fill();
  const draft = createDraft(reading);
  draft.answered(draft.revision, await gate.check(draft.reading()));
  same([draft.phase, draft.runnable(), draft.left], ["ready", null, 3], "nothing is confirmed by typing");
  for (const row of draft.rows) {
    same(draft.runnable(), null);
    draft.confirm(row.key);
  }
  same(rista.evaluateCircle(draft.runnable(), "", { pack: "latin" }).output, "4\n");

  // A press on the paper means the smallest text there, a circle's line, or the circle around the point.
  const middle = ({ min, max }) => [(min.x + max.x) / 2, (min.y + max.y) / 2];
  same([found.at(...middle(found.rowOf("r1-s2").box))?.id, found.at(500, 842)?.id, found.at(500, 500)?.id, found.at(5, 5)], ["r1-s2", "r1", "r1", null]);

  // Another reading: the texts stay with the same strokes, and only there.
  draw(paper, ...word(500, 500, 340, 150, 3));
  found = await read(paper, texts);
  same(found.rows.map((r) => [r.id, found.textOf(r), r.kept]), [["r1", "", false], ["r1-s1", "x := 7 - 3", true], ["r1-s2", "", false], ["r1-s3", "print(x)", true]], "print(x) was r1-s2");
  same(found.fill(), null, "the new text is blank");
  draw(paper, ...word(500, 500, 340, 76, 1));
  found = await read(paper, texts);
  same(found.rows.map(found.textOf), ["", "", "", "print(x)"], "one more letter is another text");
  paper.undo();
  found = await read(paper, texts);
  same(found.rows.map(found.textOf), ["", "x := 7 - 3", "", "print(x)"], "undo brings it back");
  // A text that a circle got on the confirmation screen is kept too, and then has a field.
  found.setText("r1", "FUNC f() Int");
  same([found.hasField(found.rowOf("r1")), found.rowOf("r1").needed], [true, false]);
}

// What stands in the way. Each stops even when every text is there.
part("what stops");
async function stopped(what, strokes, problem, leftovers = 0) {
  const found = await read(draw(createStrokes(), ...strokes));
  for (const row of found.rows) found.setText(row.id, "print(1)");
  same([found.blocked, found.leftovers.length, found.fill()], [true, leftovers, null], what);
  if (problem) says(found.problems.join(), problem, what);
  return found;
}
{
  const [cx, cy, r] = [500, 500, 340];
  const none = await stopped("no circle", [line(100, 100, 300, 120)], /円が見つかりません/, 1);
  same([none.problems, none.rows], [[NO_CIRCLE], []]);
  await stopped("no start", [ring(cx, cy, r), ...word(cx, cy, r, 60)], /^円 1 に、読み始めの印 ᛭ が見つかりません/);
  await stopped("two starts", [...program(), line(cx - 24, cy + r, cx + 24, cy + r), line(cx, cy + r - 24, cx, cy + r + 24)], /^円 1 に、᛭ に見える十字が 2 つ以上/);
  const stain = await stopped("a leftover", [...program(), line(450, 640, 480, 660)], null, 1);
  same([stain.problems, stain.leftovers[0].box.min], [[], { x: 450, y: 640 }]);
  says(LEFTOVER, /先へは進めません/);
  same(stain.rowOf("r1").doubts.length, 1, "it is a doubt of its circle too");
  await stopped("a rectangle", [...program(), [400, 400, 600, 400, 600, 600, 400, 600, 400, 400]], null, 1);
}

// What does not stop, and is said: an open ring, a start beside a letter, more in the line of a ring, and doubts.
part("what does not");
{
  const [cx, cy, r] = [500, 500, 340];
  const open = await read(draw(createStrokes(), ring(cx, cy, r, 60, 0.86), ...program().slice(1)));
  same([open.blocked, open.notes.length], [false, 1]);
  says(open.notes[0], /^円 1 の線に、大きな切れ目/);
  const near = await read(draw(createStrokes(), ring(cx, cy, r), ...startMark(cx, cy, r), ...word(cx, cy, r, 6, 3)));
  says(near.notes.join(), /᛭ は、すぐそばに文字がある/);
  const [doubt] = near.rowOf("r1").doubts;
  says(doubt.text, /᛭ から時計回りに 0° の所に、文が足りないかもしれません。.*描き直してください/);
  assert.ok(Math.hypot(doubt.x - cx, doubt.y - (cy - r)) < 5, `the place of the doubt: ${doubt.x}, ${doubt.y}`);
  const tail = ring(cx, cy, r);
  tail.push(cx, cy - r + 90);
  says((await read(draw(createStrokes(), tail, ...program().slice(1)))).notes.join(), /円ではない部分が続いています/);
  // The place of a doubt is clockwise from ᛭, and the doubt and sigma go to the gate, which weighs them.
  const paper = draw(createStrokes(), ring(cx, cy, r, 60, 0.86), ...startMark(cx, cy, r), ...word(cx, cy, r, 60, 4), ...word(cx, cy, r, 82, 3), ...word(cx, cy, r, 200, 3));
  const answer = await gate.read(lines(paper));
  const gap = createFound(answer, paper.items, new Map());
  const [there] = gap.rowOf("r1").doubts;
  const deg = (Math.atan2(there.x - cx, cy - there.y) * 180) / Math.PI;
  assert.ok(Math.abs(deg - there.at * 360) < 2 && deg > 60 && deg < 90, `the doubt at ${there.at * 360}° is drawn at ${deg}°`);
  same(gap.tableNotes.map((t) => t.slice(0, 8)), ["1 円 r1 の"], "named as in the table of the confirmation");
  for (const row of gap.rows) if (row.needed) gap.setText(row.id, "print(1)");
  const filled = gap.fill();
  assert.ok(answer.reading.sigma > 0 && answer.reading.doubts.length > 0, JSON.stringify(answer.reading));
  same([filled.sigma, filled.doubts], [answer.reading.sigma, answer.reading.doubts]);
  // Two texts with little room between them, read as one or as two, with a doubt that names it.
  const close = await read(draw(createStrokes(), ring(cx, cy, r), ...startMark(cx, cy, r), ...word(cx, cy, r, 90, 3), ...word(cx, cy, r, 112, 3)));
  const doubts = close.rows.flatMap((row) => row.doubts);
  assert.ok(doubts.length > 0, `a doubt about ${ids(close.rows)}`);
  // A function's circle: what is at the centre needs a text.
  const named = await read(draw(createStrokes(), ...program(), ...[0, 1, 2].map((i) => line(480 + 20 * i, 480, 480 + 20 * i, 520))));
  same([ids(named.blanks()), named.rowOf("r1").needed], [["r1", "r1-s1", "r1-s2"], true]);
}

// A circle that is drawn with two lines, with the texts between them.
part("two lines");
{
  const [cx, cy, r] = [500, 500, 440];
  const found = await read(draw(createStrokes(), ...nestedBand()));
  same([found.blocked, found.problems, ids(found.rows)], [false, [], ["r1", "r1-s1", "r2", "r2-s1", "r1-s2", "r1-s3", "r3", "r3-s1"]], "one circle for two lines");
  same([found.notes, found.plain], [[], ["円 1、円 1.2、円 1.5 は、二重の線で描いた 1 つの円と読みました。"]], "it is told, and is no doubt");
  same(found.tableNotes, ["1 円 r1、1.2 円 r2、1.5 円 r3 は、二重の線で描いた 1 つの円と読みました。"]);
  const [one] = found.rows;
  same(one.strokes.length, 4, "both lines and ᛭ are its strokes");
  assert.ok(one.lines.length === 2 && one.lines.every((l, i) => Math.abs(l.radius - [440, 339][i]) < 2), JSON.stringify(one.lines));
  same([[500, 939], [500, 838], [500, 890], [500, 500]].map(([x, y]) => found.at(x, y)?.id), ["r1", "r1", "r1", "r1"], "a press on either line, between them or inside");
  const texts = { "r1-s1": "IF 2 > 1", "r2-s1": "print(1)", "r1-s2": "print(2)", "r1-s3": "FOR FALSE", "r3-s1": "print(3)" };
  for (const [id, text] of Object.entries(texts)) found.setText(id, text);
  const verdict = await gate.check(found.fill());
  same([verdict.verdict, verdict.program], ["accept", "IF 2 > 1 {\n    print(1)᛬\n}\nprint(2)᛬\nFOR FALSE {\n    print(3)᛬\n}\n"]);
  // A line that is no second line stops, with its own words; one that may be a block is told.
  const wide = await stopped("lines too far apart", [ring(cx, cy, r), ring(cx, cy, 0.6 * r), ...startMark(cx, cy, r), ...word(cx, cy, r, 60)], /^円 1\.\d の中心が、まわりの円の中心とほとんど同じです/);
  same(wide.problems.length, 1, "not that ᛭ is missing too");
  await stopped("a ᛭ on each line", [ring(cx, cy, r), ring(cx, cy, 0.8 * r), ...startMark(cx, cy, r), ...startMark(cx, cy, 0.8 * r, 20), ...word(cx, cy, r, 60)], /中心とほとんど同じ/);
  await stopped("no ᛭", [ring(cx, cy, r), ring(cx, cy, 0.8 * r), ...word(cx, cy, r, 60)], /^円 1 に、読み始めの印 ᛭ が見つかりません/);
  const two = await read(draw(createStrokes(), ...doubled(cx, cy, 380), ...band(cx, cy, 310, 360, 90), ...word(cx, cy, 380, 200)));
  same([two.blocked, two.notes.map((t) => t.split("。")[0]), two.plain, two.rowOf("r1").doubts.length], [false, ["円 1 は、二重の線で描いた 1 つの円と読みましたが、内側の線は別の円かもしれません"], [], 1]);
  // Letters that stand evenly all the way round are one text for the recognizer: that is told.
  const even = (n, step) => Array.from({ length: n }, (_, i) => band(cx, cy, 361, 414, (i + 1) * step, 1)).flat();
  const long = await read(draw(createStrokes(), ring(cx, cy, r), ring(cx, cy, 0.77 * r), ...startMark(cx, cy, r), ...even(31, 11.25)));
  same([long.blocked, ids(long.rows)], [false, ["r1", "r1-s1"]]);
  says(long.notes.join(), /文 1\.1 は、円を半分より長く回る 1 つの長い文と読みました。.*間を/);
  const half = await read(draw(createStrokes(), ring(cx, cy, r), ring(cx, cy, 0.77 * r), ...startMark(cx, cy, r), ...band(cx, cy, 361, 414, 95, 15, 11.25)));
  same([ids(half.rows), half.notes], [["r1", "r1-s1"], []], "half of the way is no long text");
  // A cross alone between the lines and ᛭ beside a text: neither is taken for sure.
  const cross = (deg) => { const [x, y] = [cx + 0.885 * r * Math.sin((deg * Math.PI) / 180), cy - 0.885 * r * Math.cos((deg * Math.PI) / 180)]; return [line(x - 26, y, x + 26, y), line(x, y - 26, x, y + 26)]; };
  const lone = await read(draw(createStrokes(), ring(cx, cy, r), ring(cx, cy, 0.77 * r), ...cross(0), ...cross(180), ...band(cx, cy, 361, 414, 12)));
  says(lone.notes.join(), /^円 1 の ᛭ は、すぐそばに文字があるか、ほかにも ᛭ に見える十字がある/);
  same(lone.rowOf("r1").doubts.map((d) => [Math.round(d.x), d.y > cy]), [[cx, true]], "the doubt is where ᛭ was read");
}

// A small circle at the centre of the outermost one, inside a circle that is not: a lawful block in a block.
part("a block at the centre of the outer circle");
{
  const block = (x, y, r, deg) => [ring(x, y, r), ...startMark(x, y, r), ...word(x, y, r, deg, 3, 5)];
  const found = await read(draw(createStrokes(), ...block(500, 500, 400, 40), ...block(600, 500, 200, 200), ...block(500, 500, 40, 180)));
  same([found.blocked, found.problems, found.notes, ids(found.rows)], [false, [], [], ["r1", "r1-s1", "r2", "r2-s1", "r3", "r3-s1"]]);
  for (const [id, text] of [["r1-s1", "IF 2 > 1"], ["r2-s1", "IF 3 > 1"], ["r3-s1", "print(7)"]]) found.setText(id, text);
  const { verdict, program: read7 } = await gate.check(found.fill());
  same([verdict, read7], ["accept", "IF 2 > 1 {\n    IF 3 > 1 {\n        print(7)᛬\n    }\n}\n"]);
}
console.log(JSON.stringify({ draw: "ok", dir, checks }));
process.exit(0); // the instances wait for calls
