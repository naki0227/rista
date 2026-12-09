import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

// Tests of the page logic of the language packs (web/packs.mjs, ADR 0016 段階 3) in Node, without a
// browser and without the WASM: convert is a stand-in that records its calls.
import {
  DEFAULT_PACK, cell, exampleIn, headerPattern, historicalForm, included, packLabel, sourceLink, spelling, switchPack,
} from "../web/packs.mjs";

function fakeConvert(answers) {
  const calls = [];
  const convert = (text, from, to) => {
    calls.push([text, from, to]);
    return answers(text, from, to);
  };
  return { convert, calls };
}

assert.equal(DEFAULT_PACK, "latin");
assert.equal(packLabel({ id: "latin", draft: false }), "latin");
assert.equal(packLabel({ id: "younger-draft", draft: true }), "younger-draft（試案）");

// Switching converts and moves to the new pack.
{
  const { convert, calls } = fakeConvert((text, from, to) => ({ text: `${to}:${text}` }));
  assert.deepEqual(switchPack(convert, "VAR x Int", "latin", "younger-draft"), {
    pack: "younger-draft", text: "younger-draft:VAR x Int", note: "younger-draft に変換しました（レイアウトを整え直しました）",
  });
  assert.deepEqual(calls, [["VAR x Int", "latin", "younger-draft"]]);
  // The same pack and blank text are not converted (convert refuses an empty program).
  assert.deepEqual(switchPack(convert, "print(1)", "latin", "latin"), { pack: "latin", text: "print(1)", note: "" });
  assert.deepEqual(switchPack(convert, " \n", "latin", "younger-draft"), { pack: "younger-draft", text: " \n", note: "younger-draft に切り替えました" });
  assert.equal(calls.length, 1);
}
// A refusal keeps the text and the old pack and says why.
{
  const { convert } = fakeConvert(() => ({ error: '1:1: the identifier "if" transliterates like a reserved word' }));
  const got = switchPack(convert, "if := 1", "latin", "younger-draft");
  assert.equal(got.pack, "latin");
  assert.equal(got.text, "if := 1");
  assert.match(got.error, /^younger-draft に変換できません — 1:1: the identifier "if"/);
  assert.match(got.error, /latin のままです/);
  assert.equal(got.note, undefined);
}
// A broken answer (no text) is a refusal too, not an empty editor.
{
  const { convert } = fakeConvert(() => ({}));
  const got = switchPack(convert, "print(1)", "latin", "younger-draft");
  assert.equal(got.pack, "latin");
  assert.equal(got.text, "print(1)");
  assert.ok(got.error);
}

// Examples are latin: converted only for another pack.
{
  const { convert, calls } = fakeConvert((text, from, to) => (text === "bad" ? { error: "no" } : { text: `${from}>${to}` }));
  assert.deepEqual(exampleIn(convert, "print(1)", "latin"), { text: "print(1)" });
  assert.deepEqual(exampleIn(undefined, "print(1)", "latin"), { text: "print(1)" });
  assert.deepEqual(exampleIn(convert, "print(1)", "younger-draft"), { text: "latin>younger-draft" });
  assert.deepEqual(exampleIn(convert, "bad", "younger-draft"), { error: "例を younger-draft に変換できません — no" });
  assert.equal(calls.length, 2);
  // A broken answer (no text) is an error, not "undefined" in the editor.
  assert.deepEqual(exampleIn(() => ({}), "print(1)", "younger-draft"), { error: "例を younger-draft に変換できません — 結果がありません" });
  assert.ok(exampleIn(() => ({ text: 1 }), "print(1)", "younger-draft").error);
}

// Spellings follow the rule of tools/packgen: adopted rows, and candidates of a draft.
{
  const rows = [
    { meaning: "IF", form: "ᛁᚠ", adoption: "candidate" },
    { meaning: "ELSE", form: "ᛅᚾᛅᚱᛋ", adoption: "rejected" },
    { meaning: "FOR", form: "ᛘᛁᚦᛅᚾ", adoption: "adopted" },
  ];
  const draft = { status: "draft", rows };
  const stable = { status: "stable", rows };
  assert.equal(spelling(draft, "IF"), "ᛁᚠ");
  assert.equal(spelling(stable, "IF"), undefined);
  assert.equal(spelling(draft, "ELSE"), undefined);
  assert.equal(spelling(stable, "FOR"), "ᛘᛁᚦᛅᚾ");
  assert.equal(spelling(undefined, "IF"), undefined);
  assert.ok(included(draft, rows[0]) && !included(stable, rows[0]) && !included(draft, rows[1]));

  const runic = headerPattern(draft);
  assert.ok(runic.test("ᛁᚠ x > 1"));
  assert.ok(runic.test("  ᛘᛁᚦᛅᚾ i < 3"));
  assert.ok(runic.test("ELSE"), "a rejected spelling falls back to latin");
  assert.ok(!runic.test("ᛁᚠᛅ := 1"), "a longer identifier is not a header");
  assert.ok(!runic.test("IF x"), "the latin IF is not the draft's");
  const latin = headerPattern(undefined);
  for (const text of ["IF x > 1", "ELSE", "ELSE IF b", "FOR i < 3", " FOR"]) assert.ok(latin.test(text), text);
  for (const text of ["IFFY := 1", "FOR_2 := 1", "print(1)", "x := IF"]) assert.ok(!latin.test(text), text);
  // Characters of a spelling are not read as a pattern.
  assert.ok(!headerPattern({ status: "draft", rows: [{ meaning: "IF", form: "a.b", adoption: "candidate" }] }).test("axb"));
}

// The cells of the dictionary.
assert.equal(cell("-"), "—");
assert.equal(cell(""), "未記入");
assert.equal(cell(undefined), "未記入");
assert.equal(cell("ef"), "ef");
assert.equal(historicalForm({ historical: "waritu", attestation: "reconstructed" }), "*waritu");
assert.equal(historicalForm({ historical: "*waritu", attestation: "reconstructed" }), "*waritu");
assert.equal(historicalForm({ historical: "-", attestation: "reconstructed" }), "—");
assert.equal(historicalForm({ historical: "skila < *skulōną", attestation: "reconstructed" }), "skila < *skulōną");
assert.equal(historicalForm({ historical: "ef 接", attestation: "attested" }), "ef 接");
assert.equal(historicalForm({ historical: "", attestation: "coined" }), "未記入");

// The source URL rule is the one of packdata.SourceURL: the cases of its test, read here too.
const link = (source, source_url = source) => sourceLink({ source, source_url });
const urlCases = (await readFile(new URL("../internal/lexicon/packdata/testdata/source-urls.tsv", import.meta.url), "utf8"))
  .replace(/\n$/, "").split("\n").filter((line) => !line.startsWith("#")).map((line) => line.split("\t"));
assert.ok(urlCases.length >= 40, "source-urls.tsv");
for (const [answer, source] of urlCases) {
  assert.ok(answer === "link" || answer === "text", answer);
  assert.equal(link(source), answer === "link" ? source : null, source);
}
assert.equal(link("Zoëga", "https://example.com/"), null, "source_url must be the source itself");
assert.equal(sourceLink({ source: "https://example.com/" }), null, "no source_url, no link");
assert.equal(sourceLink({ source: 1, source_url: 1 }), null);

// The words of the step debugger's position (web/debug/locate.mjs, ADR 0018 段階 3); its marks on
// the drawing and the session are checked in a browser (scripts/check-debug-browser.mjs).
{
  const { lineText, segmentText, where } = await import("../web/debug/locate.mjs");
  const text = "VAR i Int᛬\nFOR i < 3 {\r\n    i = i + 1\n}";
  assert.equal(lineText(text, 1), "VAR i Int᛬");
  assert.equal(lineText(text, 2), "FOR i < 3 {", "a CR before the LF is not part of the line");
  for (const n of [0, 5, 1.5, NaN, undefined]) assert.equal(lineText(text, n), null, String(n));
  assert.equal(where(null), "—");
  assert.equal(where({ unit: "", line: 3, col: 5 }, { kind: "source", text }), "行 3・列 5 「i = i + 1」");
  assert.equal(where({ unit: "", line: 9, col: 1 }, { kind: "source", text }), "行 9・列 1");
  const diagram = { circles: [{ id: "c1", segments: [{ id: "c1-1", text: " print(x) " }] }, { id: "c2" }] };
  assert.equal(segmentText(diagram, "c1-1"), " print(x) ");
  assert.equal(segmentText(diagram, "c1"), null, "a circle is not a segment");
  assert.equal(segmentText({ id: "x", segments: [{ id: 7, text: "a" }] }, "7"), "a", "one circle; IDs as strings");
  assert.equal(segmentText(null, "c1-1"), null);
  assert.equal(where({ unit: "c1-1", line: 1, col: 1 }, { kind: "circle", diagram }), "区切り c1-1（1:1） 「print(x)」");
  assert.equal(where({ unit: "zz", line: 1, col: 2 }, { kind: "circle", diagram }), "区切り zz（1:2）");
}

// Replacing the WASM instance after a heavy run (web/recycle.mjs, ADR 0021).
await import("./check-page-recycle.mjs");

console.log("page logic: ok");
