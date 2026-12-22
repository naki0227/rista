import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

// The rune palette (web/editor/palette.mjs, ADR 0017 段階 7c, D0017-8) without a browser: the letters come
// from the dictionary alone, the keys that move in it, and where a letter goes in the field
// (web/examples.mjs insertAt). scripts/check-palette-browser.mjs checks the palette itself.
// Usage: node scripts/check-palette.mjs [dir]   (default: dist)
const dir = process.argv[2] ?? "dist";
const base = new URL(`../${dir}/`, import.meta.url);
const { lettersOf, moveTo } = await import(new URL("editor/palette.mjs", base));
const { close, inputAt, insertAt, open } = await import(new URL("examples.mjs", base));
let checks = 0;
const same = (got, want, why) => (assert.deepEqual(got, want, why), checks++);

const dictionary = async (id) => JSON.parse(await readFile(new URL(`packs/${id}.json`, base), "utf8"));
const younger = await dictionary("younger");
same(lettersOf(younger), younger.letters);
same(lettersOf(younger).length, 16, "the long-branch row");
same(lettersOf(await dictionary("latin")), [], "a pack in Latin letters has none");
same(lettersOf({ letters: [{ rune: "ᚨ", key: "a" }] }), [{ rune: "ᚨ", key: "a" }], "any alphabet the data gives");
for (const bad of [undefined, null, {}, { letters: null }, { letters: "ᚠ" }, { letters: [null, 3, "ᚠ", { rune: "ᚠ" }, { key: "f" }] }]) {
  same(lettersOf(bad), [], JSON.stringify(bad));
}
// No rune letter is written in the palette's own code: the alphabet is data.
const code = await readFile(new URL("editor/palette.mjs", base), "utf8");
same(code.match(/[\u16a0-\u16ea]/g), null, "a rune letter in palette.mjs");

same(["ArrowRight", "ArrowLeft", "Home", "End"].map((k) => moveTo(k, 1, 4)), [2, 0, 0, 3]);
same([moveTo("ArrowRight", 3, 4), moveTo("ArrowLeft", 0, 4)], [0, 3], "round the ends");
same(["Enter", " ", "Tab", "a", "ArrowUp"].map((k) => moveTo(k, 1, 4)), [-1, -1, -1, -1, -1]);

// put runs insert on a field with [ and ] round the selection, or | for the caret, and shows it so again.
function put(insert, shown, ...args) {
  const start = shown.search(/[[|]/);
  const end = shown.includes("]") ? shown.indexOf("]") - 1 : start;
  const events = [];
  const field = { value: shown.replace(/[[\]|]/g, ""), selectionStart: start, selectionEnd: end,
    focus: () => events.push("focus"), dispatchEvent: (event) => events.push(event.type) };
  insert(field, ...args);
  assert.equal(field.selectionStart, field.selectionEnd);
  return [field.value.slice(0, field.selectionStart) + "|" + field.value.slice(field.selectionStart), ...events];
}
same(put(insertAt, "|", "ᛅ"), ["ᛅ|", "input"], "an empty field");
same(put(insertAt, "|ab", "ᛅ"), ["ᛅ|ab", "input"]);
same(put(insertAt, "a|b", "ᛅ"), ["aᛅ|b", "input"]);
same(put(insertAt, "ab|", "ᛅ"), ["abᛅ|", "input"]);
same(put(insertAt, "a[bc]d", "ᛅ"), ["aᛅ|d", "input"], "the selection is replaced");
same(put(insertAt, "[abcd]", "ᛅ"), ["ᛅ|", "input"]);
same(put(insertAt, "print(|)", open, close), ["print(᚛|᚜)", "input"], "between the marks");
same(put(inputAt, "a|b", "᛫"), ["a᛫|b", "input", "focus"], "inputAt also gives the focus");
console.log(JSON.stringify({ palette: dir, checks }));
