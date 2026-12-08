import assert from "node:assert/strict";

// The checks of the language packs (ADR 0016, 段階 2): a part of check-wasm.mjs with a file of its
// own. rista is a loaded instance (web/wasm.mjs); sampleCircle and layout come from the page.
//
// Every program here is run in each pack. The results go into the list that check-wasm.mjs
// compares between the TinyGo and the Go builds.
export function checkPacks(rista, { sampleCircle, layout, sep, examples, inputs, page }) {
  const results = [];
  const unknown = 'unknown pack "elder"; the packs are latin, younger-draft';

  const list = rista.packs();
  assert.deepEqual(list, [
    { id: "latin", script: "latin", draft: false },
    { id: "younger-draft", script: "younger", draft: true },
  ]);
  results.push({ packs: list });

  // One program in each pack: written in latin, converted, run, and converted back.
  const programs = [
    `VAR i Int${sep} FOR i < 5 { i = i + 1${sep} IF i == 2 { CONTINUE } ELSE IF i > 3 { BREAK } ELSE { print(i * i == 9) } }`,
    `FUNC fact(n Int) Int { IF n <= 1 { RETURN 1 }${sep} RETURN n * fact(n - 1) }${sep} VAR ok Bool = FALSE${sep} print(fact(10))${sep} print(ok || TRUE)`,
    `VAR m Map[String]Int${sep} m[᚛a᚜] = readInt()${sep} print(m[᚛a᚜] + 1)`,
  ];
  for (const latin of programs) {
    const want = rista.run(latin, "41");
    assert.equal(want.error, undefined, latin);
    const canonical = rista.convert(latin, "latin", "latin");
    for (const { id } of list) {
      const converted = rista.convert(latin, "latin", id);
      assert.equal(converted.error, undefined, `${latin} to ${id}`);
      const { runMs, ...got } = rista.run(converted.text, "41", { pack: id });
      assert.deepEqual(got, { output: want.output }, `${latin} in ${id}`);
      assert.deepEqual(rista.convert(converted.text, id, "latin"), canonical, `${latin} back from ${id}`);
      results.push({ pack: id, text: converted.text, ...got });
    }
  }
  const draft = rista.convert(programs[0], "latin", "younger-draft").text;
  assert.ok(draft.startsWith(`ᛒᚱᛅᚢᛏᛅ i Int${sep}\nᛘᛁᚦᛅᚾ i < 5 {`), draft);

  // In the default pack the runic reserved words are errors, and the other way round.
  const misread = [
    [draft, undefined],
    [draft, {}],
    [draft, null],
    [draft, { pack: "latin" }],
    [programs[0], { pack: "younger-draft" }],
  ];
  for (const [source, options] of misread) {
    const got = options === undefined ? rista.run(source) : rista.run(source, "", options);
    assert.ok(got.error && got.output === undefined, JSON.stringify([source, options]));
    results.push({ error: got.error });
  }

  // Conversion is refused when an identifier would read differently in the other pack.
  const refusals = [
    [`if := 1${sep} print(if)`, "latin", "younger-draft",
      '1:1: cannot convert to pack younger-draft: the identifier "if" transliterates like the reserved word "ᛁᚠ"; rename it first'],
    [`ᛒᛁᚾᛏ := 1`, "younger-draft", "latin",
      '1:1: cannot convert to pack latin: the identifier "ᛒᛁᚾᛏ" has characters that the pack does not allow in an identifier'],
    ["print(1 +)", "latin", "younger-draft", '1:10: unexpected ")", expected an expression'],
    ["print(1)", "elder", "latin", unknown],
    ["print(1)", "latin", "elder", unknown],
  ];
  for (const [source, from, to, error] of refusals) {
    assert.deepEqual(rista.convert(source, from, to), { error }, JSON.stringify([source, from, to]));
  }

  // The options object: an unknown pack and wrong types are errors of their own.
  const badOptions = [
    [{ pack: "elder" }, unknown],
    [{ pack: 1 }, "options: pack must be a string"],
    ["younger-draft", 'options: expected an object such as {pack: "latin"}'],
  ];
  for (const [options, error] of badOptions) {
    const { runMs, ...run } = rista.run("print(1)", "", options);
    assert.deepEqual(run, { error }, JSON.stringify(options));
    assert.deepEqual(rista.tree("print(1)", options), { error }, JSON.stringify(options));
    const { runMs: circleMs, ...circle } = rista.runCircle(sampleCircle, "", options);
    assert.deepEqual(circle, { error }, JSON.stringify(options));
  }
  // The raw functions: the old calls work, and too many arguments are refused.
  assert.deepEqual(globalThis.ristaEvaluate("print(2)"), { output: "2\n" });
  assert.deepEqual(globalThis.ristaEvaluate("print(readInt())", "3"), { output: "3\n" });
  assert.deepEqual(globalThis.ristaEvaluate("print(readInt())", "3", undefined), { output: "3\n" });
  // null options and a null pack mean latin, like undefined ones.
  for (const options of [null, { pack: null }]) {
    assert.deepEqual(globalThis.ristaEvaluate("print(2)", "", options), { output: "2\n" });
    assert.equal(globalThis.ristaCircleTree("print(2)", options).error, undefined);
    assert.equal(globalThis.ristaEvaluateCircle(sampleCircle, "", options).output, "4\ntrue\n");
  }
  // Options in the input's place are refused rather than ignored.
  const misplaced = { error: "input must be a string; options go third" };
  assert.deepEqual(globalThis.ristaEvaluate("print(2)", { pack: "younger-draft" }), misplaced);
  assert.deepEqual(globalThis.ristaEvaluateCircle(sampleCircle, {}), misplaced);
  assert.deepEqual(globalThis.ristaEvaluate("print(1)", "", {}, {}), {
    error: "expected a source string, an optional input string and optional options",
  });
  assert.deepEqual(globalThis.ristaCircleTree("print(1)", {}, {}), { error: "expected a source string and optional options" });
  assert.deepEqual(globalThis.ristaConvert("print(1)", "latin"), { error: "expected a source string and two pack IDs" });

  // A magic circle with runic labels lowers to the same program as the latin one, and its linear
  // text is in the pack.
  const runic = {
    ...sampleCircle,
    segments: sampleCircle.segments.map((s) => ({ ...s, text: s.text.replace("VAR", "ᛒᚱᛅᚢᛏᛅ") })),
  };
  {
    const { runMs, ...got } = rista.runCircle(runic, "", { pack: "younger-draft" });
    assert.deepEqual(got, {
      linear: `x := 7 - 3${sep}\nᛒᚱᛅᚢᛏᛅ big Bool = x > 3${sep}\nprint(x)${sep}\nprint(big)${sep}\n`,
      output: "4\ntrue\n",
    });
    results.push(got);
    assert.ok(rista.runCircle(runic).error, "runic labels in the default pack");
  }
  // Code -> circle tree -> layout -> lowering in the draft gives back the same run.
  for (const latin of programs.slice(0, 2)) {
    const text = rista.convert(latin, "latin", "younger-draft").text;
    const { tree, error } = rista.tree(text, { pack: "younger-draft" });
    assert.equal(error, undefined, text);
    const drawn = rista.runCircle(layout(tree), "", { pack: "younger-draft" });
    assert.equal(drawn.output, rista.run(latin).output, text);
    assert.equal(drawn.linear, text, text);
    results.push({ tree, output: drawn.output });
  }

  // The page (段階 3): every example, written in latin, loads in each pack and runs the same; switching
  // back gives the formatted latin text. A refused switch keeps the text and the pack.
  for (const [name, latin] of Object.entries(examples)) {
    const want = rista.run(latin, inputs[name] ?? "");
    const canonical = rista.convert(latin, "latin", "latin").text;
    for (const { id } of list) {
      const loaded = page.exampleIn(rista.convert, latin, id);
      assert.equal(loaded.error, undefined, `example ${name} in ${id}`);
      const { runMs, ...got } = rista.run(loaded.text, inputs[name] ?? "", { pack: id });
      assert.deepEqual(got, { output: want.output }, `example ${name} in ${id}`);
      const back = page.switchPack(rista.convert, loaded.text, id, "latin");
      assert.equal(back.pack, "latin", `example ${name} back from ${id}`);
      assert.equal(back.text, id === "latin" ? loaded.text : canonical, `example ${name} back from ${id}`);
      results.push({ example: name, pack: id, text: loaded.text });
    }
  }
  const refused = page.switchPack(rista.convert, `if := 1${sep} print(if)`, "latin", "younger-draft");
  assert.deepEqual([refused.pack, refused.text], ["latin", `if := 1${sep} print(if)`]);
  assert.match(refused.error, /the identifier "if" transliterates like the reserved word/);
  results.push({ refused: refused.error });
  return results;
}
