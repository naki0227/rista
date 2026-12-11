import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFile } from "node:fs/promises";
import { performance } from "node:perf_hooks";
import { fileURLToPath } from "node:url";

const [variant, ...extraArgs] = process.argv.slice(2);
if (extraArgs.length || (variant !== undefined && !["go", "tinygo"].includes(variant))) {
  console.error("Usage: node scripts/check-wasm.mjs [go|tinygo]");
  process.exit(2);
}

if (variant === undefined) {
  const script = fileURLToPath(import.meta.url);
  const check = (name, ...flags) => JSON.parse(execFileSync(process.execPath, [...flags, script, name], { encoding: "utf8" }));
  const tinygo = check("tinygo");
  const go = check("go");
  assert.deepEqual(tinygo.results, go.results, "WASM output and diagnostics differ");
  // V8 first runs WASM with a baseline compiler and later with an optimising one, whose
  // stack frames are larger: code that recurses can pass when fresh and overflow the
  // stack once it is optimised. Run the TinyGo build in each tier alone as well.
  for (const flag of ["--liftoff-only", "--no-liftoff"]) {
    assert.deepEqual(check("tinygo", flag).results, go.results, `WASM output and diagnostics differ with ${flag}`);
  }
  console.log(JSON.stringify({ tinygo: tinygo.metrics, go: go.metrics }));
} else {
  const directory = new URL(variant === "go" ? "../dist-go/" : "../dist/", import.meta.url);
  console.log(JSON.stringify(await checkVariant(directory)));
}

async function checkVariant(directory) {
  const { loadRista } = await import(new URL("wasm.mjs", directory));
  const { sampleCircle, sampleNested } = await import(new URL("circle.mjs", directory));
  const wasm = await readFile(new URL("rista.wasm", directory));
  const url = URL.createObjectURL(new Blob([wasm], { type: "application/wasm" }));
  try {
    const rista = await loadRista(url);
    assert.equal(rista.wasmBytes, wasm.byteLength);

    const sep = "\u16ec";
    const cases = [
      ["print(7 - 3)", { output: "4\n" }],
      [`x := 40${sep} VAR ok Bool = x + 2 > 41${sep} print(x + 2)${sep} print(ok)`, { output: "42\ntrue\n" }],
      ["print(7 - 3);", { error: '1:13: unexpected character ";", expected \u16ec or end of input' }],
      ["", { error: "1:1: empty input: expected a statement such as print(7 - 3)" }],
      ["print(9223372036854775808 - 0)", { error: "1:7: integer literal 9223372036854775808 exceeds the Int range (0 to 9223372036854775807)" }],
      ["print(0 - 9223372036854775808)", { error: "1:11: integer literal 9223372036854775808 exceeds the Int range (0 to 9223372036854775807)" }],
      ["print(9223372036854775807 - 0)", { output: "9223372036854775807\n" }],
      ["print(-9223372036854775807 - 1)", { output: "-9223372036854775808\n" }],
      ["print(TRUE + 1)", { error: "1:12: operator + needs two Int, two Float or two String operands, got Bool and Int" }],
      [`m := 9223372036854775807${sep} print(m)${sep} print(m + 1)`, {
        output: "9223372036854775807\n",
        error: "1:45: integer overflow: the result is outside the Int range",
      }],
      [`i := 0${sep} FOR i < 5 { i = i + 1${sep} IF i == 2 { CONTINUE } ELSE IF i > 3 { BREAK }${sep} print(i) }`, { output: "1\n3\n" }],
      [`i := 0${sep} FOR { i = i + 1 }`, { output: "", error: "1:9: iteration limit exceeded (more than 1000000 FOR iterations)" }],
      [`{ x := 1 }${sep} print(x)`, { error: "1:19: undefined: x" }],
      ["print(2 + 3 * 4 - -7 / 2 % 3)", { output: "14\n" }],
      [`d := 2${sep} FOR { d = d - 1${sep} print(10 / d) }`, { output: "10\n", error: "1:35: integer division by zero" }],
      ["print(7 % (1 - 1))", { error: "1:9: integer division by zero" }],
      [`FUNC fact(n Int) Int { IF n <= 1 { RETURN 1 }${sep} RETURN n * fact(n - 1) }${sep} print(fact(20))`, { output: "2432902008176640000\n" }],
      [`FUNC f(a Int\u16eb b Bool) { IF b { print(a) } }${sep} f(7\u16eb TRUE)${sep} f(8\u16eb FALSE)`, { output: "7\n" }],
      [`FUNC f() {}${sep} print(f())`, { error: "1:20: f(...) has no value" }],
      // A recursion that needs no FOR stops at the call limit instead of running for days.
      [`FUNC f(n Int) Int { IF n == 0 { RETURN 1 }${sep} RETURN f(n - 1) + f(n - 1) }${sep} print(f(8))${sep} print(f(40))`, {
        output: "256\n",
        error: "1:52: call limit exceeded (more than 1000000 function calls; a sort counts as several calls)",
      }],
      // The interpreter keeps the calls in progress on a stack of its own (ADR 0011): a recursion of
      // any shape is as deep as the stack limit allows and never overflows the TinyGo or V8 stack.
      [`FUNC d(n Int) Int { IF n == 0 { RETURN 0 }${sep} RETURN e(e(e(e(e(e(e(e(1 + d(n - 1))))))))) }${sep} FUNC e(x Int) Int { RETURN x }${sep} print(d(50000))`, { output: "50000\n" }],
      [`FUNC d(n Int) Int { IF n == 0 { RETURN 0 }${sep} ${"{".repeat(190)} RETURN abs(min(0 - 1\u16eb 0 - 1 - d(n - 1))) ${"}".repeat(190)} }${sep} print(d(100000))`, { output: "100000\n" }],
      [`FUNC d(n Int) Int { RETURN e(e(e(e(e(e(e(e(d(n - 1))))))))) }${sep} FUNC e(x Int) Int { RETURN x }${sep} print(d(1))`, {
        output: "",
        error: "1:44: stack limit exceeded (the calls in progress hold more than 1000000 values; recursion too deep)",
      }],
      // The parser, the checker and the compilers recurse over the tree, on V8's stack in the TinyGo
      // build: it must survive every shape at the nesting limit (scripts/build-wasm.sh -stack-size).
      ["print(" + "(".repeat(200) + "-1" + ")".repeat(200) + ")", { error: "1:207: nesting is too deep (more than 200 levels of blocks, parentheses or operators)" }],
      ["{".repeat(100) + "print(" + "(".repeat(99) + "1" + ")".repeat(99) + ")" + "}".repeat(100), { output: "1\n" }],
      ["print(" + "(".repeat(200) + "1" + ")".repeat(200) + ")", { output: "1\n" }],
      ["{".repeat(201) + "}".repeat(201), { error: "1:201: nesting is too deep (more than 200 levels of blocks, parentheses or operators)" }],
      ["print(1" + " + 1".repeat(200) + ")", { output: "201\n" }],
      [`x := 1${sep} print(${"-".repeat(200)}x)`, { output: "1\n" }],
      [`FUNC e(x Int) Int { RETURN x }${sep} print(${"e(".repeat(200)}1${")".repeat(200)})`, { output: "1\n" }],
      [`print(${"abs(".repeat(200)}1${")".repeat(200)})`, { output: "1\n" }],
      [`a := [0]${sep} print(${"a[".repeat(200)}0${"]".repeat(200)})`, { output: "0\n" }],
      ["IF TRUE { ".repeat(200) + "print(1)" + " }".repeat(200), { output: "1\n" }],
      ["FOR { ".repeat(200) + "print(1)" + sep + " BREAK }".repeat(200), { output: "1\n" }],
      [`x := 7${sep} IF x == 0 { print(0) }` + " ELSE IF x == 7 { print(7) }".repeat(199), { output: "7\n" }],
      // Strings (ADR 0006): ᚛…᚜ literals, + joins, len counts code points.
      [`print(\u169bHello, world\u169c)${sep} s := \u169bᚱᛁᛊᛏᚨ\u169c + \u169b\\n!\u169c${sep} print(s)${sep} print(len(s))`, { output: "Hello, world\nᚱᛁᛊᛏᚨ\n!\n7\n" }],
      ["print(\u169babc)", { error: "1:7: unterminated string literal: expected \u169c" }],
      ["print(\u169ba\u202eb\u169c)", { error: "1:9: bidirectional control character U+202E in string literal" }],
      [`s := \u169bab\u169c${sep} FOR { s = s + s }`, { output: "", error: "1:24: string limit exceeded (strings made by + total more than 16777216 bytes in one run)" }],
    ];
    // Arrays (ADR 0008): shared on assignment, copy() for a deep copy, checked indexes.
    const arrayCases = [
      [`a := [3\u16eb 1\u16eb 4]${sep} b := a${sep} b[0] = 9${sep} c := copy(a)${sep} c[1] = 0${sep} push(a\u16eb 5)${sep} print(a)${sep} print(c)${sep} print(len(b))`, { output: "9 1 4 5\n9 0 4\n4\n" }],
      [`g := fill(2\u16eb fill(3\u16eb FALSE))${sep} g[1][2] = TRUE${sep} print(g[0])${sep} print(g[1])`, { output: "false false false\nfalse false true\n" }],
      [`a := [1]${sep} print(a[1])`, { output: "", error: "1:18: index 1 is out of range for an array of length 1" }],
      [`VAR a []String${sep} print(pop(a))`, { output: "", error: "1:23: pop from an empty array" }],
      [`a := fill(20000000\u16eb 0)`, { output: "", error: "1:6: array limit exceeded (more than 16777216 elements made in one run)" }],
      [`a := [[1]]${sep} print(a)`, { error: "1:19: cannot print [][]Int; print each row" }],
    ];
    for (const [source, expected] of arrayCases) {
      const { runMs, ...result } = rista.run(source);
      assert.deepEqual(result, expected, JSON.stringify(source));
    }

    // Float (ADR 0009).
    const floatCases = [
      [`x := 1.5${sep} print(x * 2.0 + 0.1 + 0.2)${sep} print([toFloat(3)\u16eb 1e-7\u16eb 1e15])${sep} print(toInt(-2.9))${sep} print(sqrt(2.0))`, "", { output: "3.3000000000000003\n3 1e-07 1e+15\n-2\n1.4142135623730951\n" }],
      [`x := 0.0${sep} print(1.0 / x)`, "", { output: "", error: "1:21: float division by zero" }],
      [`x := 1e300${sep} print(x * x)`, "", { output: "", error: "1:21: float overflow: the result is too large for a Float" }],
      ["print(readFloat() / 4.0)", " -2.5e1\n", { output: "-6.25\n" }],
      ["print(readFloat())", "1e-400", { output: "", error: "1:7: readFloat: the input number is outside the Float range" }],
    ];
    for (const [source, input, expected] of floatCases) {
      const { runMs, ...result } = rista.run(source, input);
      assert.deepEqual(result, expected, JSON.stringify([source, input]));
    }

    // min, max, abs, sort, write and the bit operators (ADR 0010).
    const builtinCases = [
      [`a := [3\u16eb -1\u16eb 2]${sep} sort(a)${sep} write(a)${sep} write(\u169b|\u169c)${sep} print(min(4\u16eb max(1\u16eb abs(-9))))${sep} print(1 << 4 ^ -8 >> 2)${sep} print(~5 & 6 | 1)${sep} print(6 & 3 == 2)`, { output: "-1 2 3|4\n-18\n3\ntrue\n" }],
      [`n := 64${sep} print(1 << n)`, { output: "", error: "1:18: shift count out of range: << and >> take a count from 0 to 63" }],
      ["print(1 << 64)", { error: "1:9: shift count out of range: << and >> take a count from 0 to 63" }],
      [`x := 1${sep} print(x << 63)`, { output: "", error: "1:17: integer overflow: the result is outside the Int range" }],
      ["print(TRUE | FALSE)", { error: "1:12: operator | needs Int operands, got Bool and Bool; use || for Bool" }],
    ];
    for (const [source, expected] of builtinCases) {
      const { runMs, ...result } = rista.run(source);
      assert.deepEqual(result, expected, JSON.stringify(source));
    }

    // Standard input (ADR 0007): the second argument of run and runCircle.
    const inputCases = [
      [`print(readInt() + readInt())${sep} print(readString())${sep} print(readLine())`, "2 -5\nᚱᛁ  \nrunes  and spaces\r\n", { output: "-3\nᚱᛁ\nrunes  and spaces\n" }],
      [`print(1)${sep} print(readInt())`, "", { output: "1\n", error: "1:17: readInt: no more input" }],
      ["print(readInt())", "12x", { output: "", error: "1:7: readInt: the input is not an integer (an optional sign and decimal digits)" }],
      ["print(readInt())", "9223372036854775808", { output: "", error: "1:7: readInt: the input integer is outside the Int range" }],
    ];
    for (const [source, input, expected] of inputCases) {
      const { runMs, ...result } = rista.run(source, input);
      assert.deepEqual(result, expected, JSON.stringify([source, input]));
    }
    const readCircle = { ...sampleCircle, segments: [{ ...sampleCircle.segments[0], text: "print(readInt() * 2)" }] };
    {
      const { runMs, ...result } = rista.runCircle(readCircle, "21");
      assert.deepEqual(result, { linear: `print(readInt() * 2)${sep}\n`, output: "42\n" }, "circle with input");
    }

    let firstRunMs;
    const results = cases.map(([source, expected], index) => {
      const { runMs, ...result } = rista.run(source);
      if (index === 0) firstRunMs = runMs;
      assert.deepEqual(result, expected, JSON.stringify(source));
      return result;
    });

    const rotate = (circle, angle) => {
      const { x: cx, y: cy } = circle.center;
      const turn = ({ x, y }) => ({
        x: cx + (x - cx) * Math.cos(angle) - (y - cy) * Math.sin(angle),
        y: cy + (x - cx) * Math.sin(angle) + (y - cy) * Math.cos(angle),
      });
      return {
        ...circle,
        start: turn(circle.start),
        segments: circle.segments.map((segment) => ({ ...segment, ...turn(segment) })),
      };
    };
    const withSegments = (update) => ({ ...sampleCircle, segments: sampleCircle.segments.map(update) });
    const sampleLinear = `x := 7 - 3${sep}\nVAR big Bool = x > 3${sep}\nprint(x)${sep}\nprint(big)${sep}\n`;
    const circleCases = [
      [sampleCircle, { linear: sampleLinear, output: "4\ntrue\n" }],
      [rotate(sampleCircle, 2.2), { linear: sampleLinear, output: "4\ntrue\n" }],
      [withSegments((s) => (s.id === "s4" ? { ...s, x: 75, y: 197.94 } : s)), {
        error: "segment s4: anchor is within 3.0° of segment s3, so their order is ambiguous",
      }],
      [withSegments((s) => (s.id === "s2" ? { ...s, text: "VAR big Bool = x >" } : s)), {
        error: "s2:1:19: unexpected end of input, expected an expression",
      }],
      [{ ...sampleCircle, center: null }, { error: "circle: center must have x and y" }],
      [{ ...sampleCircle, segments: "s1" }, { error: "circle: segments must be an array" }],
      [sampleNested, {
        linear: `VAR i Int${sep}\nFOR i < 3 {\n    i = i + 1${sep}\n    IF i == 2 {\n        print(0)${sep}\n    } ELSE {\n        print(i)${sep}\n    }\n}\nprint(i)${sep}\n`,
        output: "1\n0\n3\n3\n",
      }],
      [{ circles: sampleNested.circles.slice(0, 2) }, {
        error: "segment loop-2: this header needs a child circle right after it, which holds its block",
      }],
      [{ circles: [...sampleNested.circles, { ...sampleNested.circles[3], id: "else2" }] }, {
        error: "circle else: touches or crosses circle else2; draw it clearly inside or clearly apart",
      }],
      [{ circles: "main" }, { error: "circle: circles must be an array" }],
    ];
    const circleResults = circleCases.map(([circle, expected], index) => {
      const { runMs, ...result } = rista.runCircle(circle);
      assert.deepEqual(result, expected, `circle case ${index}`);
      return result;
    });
    results.push(...circleResults);

    // Code -> circle structure -> page layout -> lowering must give back the
    // same program and the same run, so the drawing is the program.
    const { layout } = await import(new URL("layout.mjs", directory));
    const roundTrips = [
      `x := 7 - 3${sep} VAR big Bool = x > 3${sep} print(x)${sep} print(big)`,
      `VAR i Int${sep} FOR i < 5 { i = i + 1${sep} IF i == 3 { CONTINUE } ELSE IF i > 4 { BREAK } ELSE { {} } print(i * i) }`,
      `FUNC fact(n Int) Int { IF n <= 1 { RETURN 1 } RETURN n * fact(n - 1) }${sep} FUNC p(a Int\u16eb b Bool) { IF b { print(a) } }${sep} p(fact(10)\u16eb TRUE)${sep} FOR { BREAK }`,
    ];
    for (const source of roundTrips) {
      const { tree, error } = rista.tree(source);
      assert.equal(error, undefined, source);
      const direct = rista.run(source);
      const drawn = rista.runCircle(layout(tree));
      assert.equal(drawn.error, direct.error, source);
      assert.equal(drawn.output, direct.output, source);
      results.push({ tree, output: drawn.output });
    }
    assert.deepEqual(rista.tree("print(1"), { error: "1:8: unexpected end of input, expected \")\"" });

    const iterations = 1000;
    const start = performance.now();
    for (let i = 0; i < iterations; i++) {
      assert.equal(rista.run("print(7 - 3)").output, "4\n");
    }
    const meanRunMs = (performance.now() - start) / iterations;

    // The garbage collector (ADR 0013). How often the collector runs during a program depends on
    // the size of the heap that the program finds. The instance above has run all the cases and its
    // heap has grown, so each program below starts in a new instance, whose heap is 16 MB.
    const collectorMs = {}; // how long each program that has a bound took, for the log of the run
    // What is alive stays intact while the collector runs. Each of these two programs drops more
    // than fits in the heap that it finds, so the collector runs while the data that is checked at
    // the end is alive.
    {
      const small = await loadRista(url);
      // 2,000 Strings are kept; 2,000 other Strings (4 MB) and 2,000 arrays (16 MB) are dropped.
      // Then every kept String is compared with one that is built again.
      const strings = `VAR a []String${sep} VAR s String${sep} VAR i Int${sep} FOR i < 2000 { s = s + \u169bab\u169c${sep} push(a\u16eb s)${sep} t := s + \u169bx\u169c${sep} b := fill(1000\u16eb 0)${sep} i = i + 1 }${sep} VAR n Int${sep} VAR r String${sep} VAR same Int${sep} i = 0${sep} FOR i < 2000 { n = n + len(a[i])${sep} r = r + \u169bab\u169c${sep} IF a[i] == r { same = same + 1 }${sep} i = i + 1 }${sep} print(n)${sep} print(same)`;
      assert.equal(small.run(strings).output, "4002000\n2000\n", "Strings kept while others are collected");
      // 100,000 arrays are kept and grow; 300,000 other arrays and the storage that the kept ones
      // outgrow are dropped: 60 MB in all.
      const arrays = `VAR g [][]Int${sep} VAR i Int${sep} FOR i < 100000 { push(g\u16eb [i])${sep} i = i + 1 }${sep} i = 0${sep} FOR i < 300000 { x := [i]${sep} push(g[i % 100000]\u16eb i)${sep} i = i + 1 }${sep} VAR t Int${sep} i = 0${sep} FOR i < 100000 { t = t + g[i][0] + g[i][len(g[i]) - 1]${sep} i = i + 1 }${sep} print(t)`;
      assert.equal(small.run(arrays).output, "29999900000\n", "arrays kept while others are collected");
    }
    // A million references to one String of a megabyte, then 16,000 short-lived arrays. TinyGo's
    // collector takes time in proportion to the size of an object for every reference to its
    // start: while a value held the bytes of a String directly, this run took 100 seconds in a new
    // instance (27 in the instance above, where the collector ran less often). With a small object
    // in between (internal/interp/str.go) it takes a fifth of a second, a third in the Go build.
    {
      const source = `s := \u169b0\u169c${sep} VAR i Int${sep} FOR i < 20 { s = s + s${sep} i = i + 1 }${sep} a := fill(1000000\u16eb s)${sep} FOR { b := fill(1000\u16eb 0) }`;
      const { runMs, ...result } = (await loadRista(url)).run(source);
      assert.deepEqual(result, { output: "", error: "1:93: array limit exceeded (more than 16777216 elements made in one run)" }, "references to a long string");
      collectorMs.longString = Math.round(runMs);
      assert.ok(runMs < 20000, `a million references to a long String took ${collectorMs.longString} ms`);
    }
    // 400,000 words of the standard input kept in an array, read in turn by readString and by
    // readLine, then 15,000 short-lived arrays. A String that pointed into the input cost the
    // collector the distance from the word to the end of the input, at every collection. A String
    // now has its own copy of the word (boxCopy in internal/interp/str.go): the run takes 0.4
    // seconds, one second in the Go build, and 20 seconds as soon as one of the two functions
    // does not copy (30 seconds when neither does).
    {
      const words = 400000;
      const input = `${words}\n` + "abcdefghi\n".repeat(words);
      const source = `n := readInt()${sep} VAR a []String${sep} VAR i Int${sep} FOR i < n { push(a\u16eb readString())${sep} push(a\u16eb readLine())${sep} i = i + 2 }${sep} VAR k Int${sep} FOR k < 15000 { b := fill(1000\u16eb 0)${sep} k = k + 1 }${sep} VAR same Int${sep} i = 0${sep} FOR i < n { IF a[i] == \u169babcdefghi\u169c { same = same + 1 }${sep} i = i + 1 }${sep} print(len(a))${sep} print(same)`;
      const { runMs, ...result } = (await loadRista(url)).run(source, input);
      assert.deepEqual(result, { output: `${words}\n${words}\n` }, "words of the input kept while arrays are collected");
      collectorMs.inputWords = Math.round(runMs);
      assert.ok(runMs < 4000, `400,000 words of the input kept in an array took ${collectorMs.inputWords} ms`);
    }
    // Free memory in small pieces (ADR 0014). 200,000 Strings stay alive, each between seven that are
    // dropped, so most of the heap is free and no free piece is as long as an array of 100 elements.
    // Then 20,000 such arrays are made and dropped. TinyGo's collector found room for one or two of
    // them after every collection and so never made the heap larger: it ran 20,000 times, each time
    // over all the Strings, and the run took six minutes and more. The pacer (internal/pace) sees
    // collections that come too often and makes the heap larger: a third of a second. The test of
    // internal/pace builds such a heap itself and checks that the collector alone still does that.
    {
      const kept = 200000;
      const { runMs, ...result } = (await loadRista(url)).run(
        `tmp := [fill(100\u16eb 0)\u16eb fill(100\u16eb 0)\u16eb fill(100\u16eb 0)]${sep} a := fill(${kept}\u16eb \u169b\u169c)${sep} s := \u169bx\u169c${sep} VAR i Int${sep} FOR i < ${kept} { u := s + s${sep} u = s + s${sep} u = s + s${sep} u = s + s${sep} u = s + s${sep} u = s + s${sep} u = s + s${sep} a[i] = s + s${sep} i = i + 1 }${sep} pop(tmp)${sep} pop(tmp)${sep} pop(tmp)${sep} VAR k Int${sep} FOR k < 20000 { b := fill(100\u16eb 0)${sep} k = k + 1 }${sep} print(len(a))${sep} print(a[0] == a[${kept} - 1] && a[0] == \u169bxx\u169c)`,
      );
      assert.deepEqual(result, { output: `${kept}\ntrue\n` }, "arrays made between small Strings");
      collectorMs.smallPieces = Math.round(runMs);
      assert.ok(runMs < 20000, `20,000 arrays made between small Strings took ${collectorMs.smallPieces} ms`);
    }
    return {
      results,
      metrics: { wasmBytes: rista.wasmBytes, readyMs: rista.readyMs, firstRunMs, meanRunMs, iterations, collectorMs },
    };
  } finally {
    URL.revokeObjectURL(url);
  }
}
