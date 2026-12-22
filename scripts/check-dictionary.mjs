import assert from "node:assert/strict";
import { readdir, readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";

// Checks the dictionaries of the page, <dist>/packs/<id>.json, which scripts/build-wasm.sh makes
// from packs/*.tsv (ADR 0016, 段階 3): one file per pack and no other, the rows and columns of the
// TSV exactly, the https-only rule of source_url, and the spellings the WASM reads.
// Usage: node scripts/check-dictionary.mjs DIST...
const dirs = process.argv.slice(2);
if (dirs.length === 0) {
  console.error("Usage: node scripts/check-dictionary.mjs DIST...");
  process.exit(2);
}

const root = new URL("../", import.meta.url);
const columns = ["meaning", "form", "translit", "modern_is", "historical", "original_meaning", "period", "phonetic",
  "rune_spelling", "attestation", "source", "adoption", "note"];

// readTSV returns the data lines of a TSV after its header, split into fields.
async function readTSV(name, header) {
  const lines = (await readFile(new URL(`packs/${name}`, root), "utf8")).split("\n");
  const data = lines.filter((line) => line !== "" && !line.startsWith("#")).map((line) => line.split("\t"));
  assert.deepEqual(data[0], header, `${name} header`);
  return data.slice(1);
}

const heads = await readTSV("packs.tsv", ["id", "script", "status", "title_ja", "title_en"]);
const tsv = new Map();
for (const head of heads) tsv.set(head[0], { head, rows: await readTSV(`${head[0]}.tsv`, columns) });

// The rule of a linkable source is packdata.SourceURL alone (canonical ASCII https with a path; its
// cases are internal/lexicon/packdata/testdata/source-urls.tsv). Here source_url is what Go wrote:
// the source itself or "", always the source when it starts like a URL (packdata refuses any other
// URL), and the page (sourceLink) links exactly it.
const looksLikeURL = (s) => /^https?:\/\//i.test(s);

const program = "STRUCT P { x Int }᛬ VAR a Int = 1᛬ VAR b Bool = TRUE || FALSE᛬ VAR c String᛬ VAR d Float᛬ " +
  "VAR h Heap[Int]᛬ VAR s Set[Int]᛬ VAR m Map[String]Int᛬ FUNC f() Int { RETURN 1 }᛬ " +
  "FOR { IF b { BREAK } ELSE { CONTINUE } }";
const meanings = ["VAR", "TRUE", "FALSE", "IF", "ELSE", "FOR", "BREAK", "CONTINUE", "FUNC", "RETURN", "STRUCT",
  "TYPE_INT", "TYPE_BOOL", "TYPE_STRING", "TYPE_FLOAT", "TYPE_HEAP", "TYPE_SET", "TYPE_MAP"];

let rowCount = 0;
for (const dir of dirs) {
  const base = pathToFileURL(resolve(dir) + "/");
  const { spelling, headerPattern, sourceLink } = await import(new URL("packs.mjs", base));
  const files = (await readdir(new URL("packs/", base))).sort();
  assert.deepEqual(files, [...tsv.keys()].map((id) => `${id}.json`).sort(), `${dir}/packs`);

  const { loadRista } = await import(new URL("wasm.mjs", base));
  const wasm = await readFile(new URL("rista.wasm", base));
  const url = URL.createObjectURL(new Blob([wasm], { type: "application/wasm" }));
  const rista = await loadRista(url);
  URL.revokeObjectURL(url);
  assert.deepEqual(rista.packs().map((p) => p.id), [...tsv.keys()], `${dir}: the packs of the WASM`);

  for (const [id, { head, rows }] of tsv) {
    const where = `${dir}/packs/${id}.json`;
    const dict = JSON.parse(await readFile(new URL(`packs/${id}.json`, base), "utf8"));
    assert.deepEqual(Object.keys(dict).sort(), ["id", "letters", "rows", "script", "status", "title_en", "title_ja"], where);
    assert.deepEqual([dict.id, dict.script, dict.status, dict.title_ja, dict.title_en], head, where);
    assert.equal(dict.rows.length, rows.length, `${where}: rows`);
    dict.rows.forEach((row, i) => {
      assert.deepEqual(Object.keys(row).sort(), [...columns, "source_url"].sort(), `${where} row ${i}`);
      columns.forEach((c, j) => assert.equal(row[c], rows[i][j], `${where} row ${i} ${c}`));
      for (const value of Object.values(row)) assert.equal(typeof value, "string", `${where} row ${i}`);
      assert.ok(row.source_url === "" || row.source_url === row.source, `${where} row ${i} source_url`);
      if (looksLikeURL(row.source)) assert.equal(row.source_url, row.source, `${where} row ${i}: a URL source not linked`);
      assert.equal(sourceLink(row), row.source_url || null, `${where} row ${i} link`);
      rowCount++;
    });

    // The letters of the rune palette (web/editor/palette.mjs): each is an identifier in the pack, no rune
    // outside them is, and they cover the spellings. A pack in Latin letters has none.
    const letters = dict.letters.map((l) => l.rune);
    assert.equal(new Set(letters).size, letters.length, `${where}: a letter twice`);
    assert.equal(letters.length === 0, head[1] === "latin", `${where}: letters of a ${head[1]} pack`);
    for (const l of dict.letters) assert.ok([...l.rune].length === 1 && l.key !== "", `${where}: ${JSON.stringify(l)}`);
    for (let code = 0x16a0; code <= 0x16ff; code++) {
      const rune = String.fromCodePoint(code);
      const run = rista.run(`${rune} := 7᛬ print(${rune})`, "", { pack: id });
      assert.equal(run.output === "7\n", letters.includes(rune), `${where}: ${rune} as an identifier: ${JSON.stringify(run)}`);
    }
    for (const row of dict.rows) {
      for (const rune of row.form) assert.ok(rune < "\u16a0" || letters.includes(rune), `${where}: ${rune} of ${row.form}`);
    }

    // The spellings the page takes from the dictionary are the ones the WASM writes.
    const converted = rista.convert(program, "latin", id);
    assert.equal(converted.error, undefined, `${id}: ${converted.error}`);
    const words = new Set(converted.text.split(/[^\p{L}\p{N}_]+/u));
    for (const meaning of meanings) {
      const form = spelling(dict, meaning);
      assert.ok(form && words.has(form), `${where}: ${meaning} is ${form}, not in ${converted.text}`);
    }
    const header = headerPattern(dict);
    assert.ok(converted.text.split("\n").some((line) => header.test(line) && line.includes(spelling(dict, "IF"))), id);
  }
}
console.log(JSON.stringify({ dictionaries: dirs, packs: tsv.size, rows: rowCount }));
