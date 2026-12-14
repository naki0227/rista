import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFile } from "node:fs/promises";
import { performance } from "node:perf_hooks";
import { fileURLToPath } from "node:url";

import { checkCollector } from "./check-wasm-collector.mjs";
import { checkPacks } from "./check-wasm-packs.mjs";
import { checkRecycle } from "./check-wasm-recycle.mjs";
import { checkStack } from "./check-wasm-stack.mjs";

const [variant, ...extraArgs] = process.argv.slice(2);
if (extraArgs.length || (variant !== undefined && !["go", "tinygo"].includes(variant))) {
  console.error("Usage: node scripts/check-wasm.mjs [go|tinygo]");
  process.exit(2);
}

if (variant === undefined) {
  const script = fileURLToPath(import.meta.url);
  // --expose-gc lets check-wasm-recycle.mjs see that the memory of a replaced instance is freed.
  const check = (name, ...flags) => JSON.parse(execFileSync(process.execPath, ["--expose-gc", ...flags, script, name], { encoding: "utf8" }));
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
  const wasmModule = await import(new URL("wasm.mjs", directory));
  const { loadRista } = wasmModule;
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
        error: "1:52: call limit exceeded (more than 1000000 function calls; sorting or reversing a long array and comparing long strings count as calls)",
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
      // build: it must survive every shape at the nesting limit (stack_size in scripts/build-wasm.sh).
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
      [`s := \u169bab\u169c${sep} FOR { s = s + s }`, { output: "", error: "1:24: string limit exceeded (more than 16777216 characters of strings made in one run)" }],
    ];
    // Arrays (ADR 0008): shared on assignment, copy() for a deep copy, checked indexes.
    const arrayCases = [
      [`a := [3\u16eb 1\u16eb 4]${sep} b := a${sep} b[0] = 9${sep} c := copy(a)${sep} c[1] = 0${sep} push(a\u16eb 5)${sep} print(a)${sep} print(c)${sep} print(len(b))`, { output: "9 1 4 5\n9 0 4\n4\n" }],
      [`g := fill(2\u16eb fill(3\u16eb FALSE))${sep} g[1][2] = TRUE${sep} print(g[0])${sep} print(g[1])`, { output: "false false false\nfalse false true\n" }],
      [`a := [1]${sep} print(a[1])`, { output: "", error: "1:18: index 1 is out of range for an array of length 1" }],
      [`VAR a []String${sep} print(pop(a))`, { output: "", error: "1:23: pop from an empty array" }],
      [`a := fill(20000000\u16eb 0)`, { output: "", error: "1:6: array limit exceeded (more than 16777216 elements made in one run)" }],
      [`a := [[1]]${sep} print(a)`, { error: "1:19: cannot print [][]Int; print each row" }],
      // Heaps (ADR 0015): the smallest comes out first, and a heap is shared like an array.
      [`VAR q Heap[String]${sep} push(q\u16eb \u169bb\u169c)${sep} push(q\u16eb \u169ba\u169c)${sep} r := q${sep} print(pop(r) + top(q))${sep} print(len(q))${sep} pop(q)${sep} print(top(q))`, { output: "ab\n1\n", error: "1:110: the heap is empty" }],
      // Sets (ADR 0015): keys in order, no duplicates, the bounds, and a set is shared like an array.
      [`VAR s Set[String]${sep} add(s\u16eb \u169bb\u169c)${sep} add(s\u16eb \u169ba\u169c)${sep} add(s\u16eb \u169bb\u169c)${sep} t := s${sep} print(join(keys(t)\u16eb \u169b,\u169c))${sep} print(atLeast(s\u16eb \u169baa\u169c\u16eb \u169b-\u169c) + below(s\u16eb \u169ba\u169c\u16eb \u169b-\u169c))${sep} delete(t\u16eb \u169ba\u169c)${sep} delete(s\u16eb \u169bb\u169c)${sep} print(len(s))${sep} print(last(s))`, { output: "a,b\nb-\n0\n", error: "1:198: the set is empty" }],
      // Maps (ADR 0015): get, keys in order, a map is shared like an array, and a missing key is an error.
      [`VAR m Map[String]Int${sep} m[\u169bb\u169c] = 2${sep} m[\u169ba\u169c] = get(m\u16eb \u169ba\u169c\u16eb 0) + 1${sep} n := m${sep} n[\u169bb\u169c] = m[\u169bb\u169c] + 1${sep} print(join(keys(m)\u16eb \u169b,\u169c))${sep} print(m[\u169ba\u169c] + m[\u169bb\u169c])${sep} print(first(m))${sep} print(m[\u169bc\u169c])`, { output: "a,b\n4\na\n", error: "1:168: the key is not in the map" }],
      // Records (ADR 0015): a value copy on assignment, a field set, equality, and a nested field.
      [`STRUCT P { x Int\u16ec name String }${sep} p := P(3\u16eb \u169bab\u169c)${sep} q := p${sep} q.x = 10${sep} print(p.x + q.x)${sep} print(p == P(3\u16eb \u169bab\u169c))${sep} ps := [p]${sep} ps[0].name = \u169bz\u169c${sep} print(ps[0].name + p.name)`, { output: "13\ntrue\nzab\n" }],
      // Classes (ADR 0024, 段階 1): an object is shared and changes in place, fill shares it, == is identity, NIL fails.
      [`CLASS N { v Int\u16ec next N }${sep} a := N(1\u16eb NIL)${sep} b := N(2\u16eb a)${sep} b.next.v = 5${sep} ns := fill(2\u16eb b)${sep} ns[1].v = 4${sep} print(a.v + b.v)${sep} print(ns[0] == b && b.next == a)${sep} print(a.next.v)`, { output: "9\ntrue\n", error: "1:167: the object is NIL" }],
      // Ordered records (ADR 0015, stage 3): <, sort, a heap and a set of records.
      [`STRUCT P { x Int\u16ec name String }${sep} a := [P(2\u16eb \u169bb\u169c)\u16eb P(1\u16eb \u169bz\u169c)\u16eb P(2\u16eb \u169ba\u169c)]${sep} sort(a)${sep} print(a[0].name + a[1].name + a[2].name)${sep} VAR h Heap[P]${sep} push(h\u16eb a[2])${sep} push(h\u16eb a[0])${sep} print(pop(h).name)${sep} VAR s Set[P]${sep} add(s\u16eb a[1])${sep} add(s\u16eb P(2\u16eb \u169bb\u169c))${sep} print(len(s))${sep} print(a[0] < a[1])`, { output: "zab\nz\n2\ntrue\n" }],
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

    // Characters, parts and conversions of Strings (ADR 0012).
    const long = `s := \u169b0\u169c${sep} VAR i Int${sep} FOR i < 20 { s = s + s${sep} i = i + 1 }${sep} `;
    const textCases = [
      [`s := \u169bᚱᛁᛊᛏᚨ\u169c${sep} print(s[1])${sep} print(slice(s \u16eb 1 \u16eb 3))${sep} c := chars(s)${sep} reverse(c)${sep} print(join(c \u16eb \u169b-\u169c))${sep} print(ord(s[0]))${sep} print(chr(5825) + toString(42) + toFixed(3.14159 \u16eb 2))${sep} print(toInt(\u169b-12\u169c) + 1)${sep} print(toFloat(\u169b2.5\u169c) * 2.0)${sep} print(\u169bab\u169c < \u169bb\u169c)`, "",
        { output: "ᛁ\nᛁᛊ\nᚨ-ᛏ-ᛊ-ᛁ-ᚱ\n5809\nᛁ423.14\n-11\n5\ntrue\n" }],
      [`s := \u169babc\u169c${sep} print(s[3])`, "", { output: "", error: "1:20: index 3 is out of range for a string of length 3" }],
      [`s := \u169babc\u169c${sep} s[0] = \u169bx\u169c`, "", { error: "1:14: cannot assign to a character of a String: a String does not change (make a new one with + or join)" }],
      ["print(toInt(readLine()))", "12x\n", { output: "", error: "1:7: toInt: the string is not an integer (an optional sign and decimal digits)" }],
      ["print(slice(\u169babc\u169c \u16eb 2 \u16eb 1))", "", { output: "", error: "1:7: slice: the range 2 to 1 is out of range for a string of length 3" }],
      ["print(chr(55296))", "", { output: "", error: "1:7: chr: 55296 is not a Unicode code point (0 to 1114111, except 55296 to 57343)" }],
      ["print(ord(\u169bab\u169c))", "", { output: "", error: "1:7: ord: the string has 2 characters, not one" }],
      ["print(toFixed(1.5 \u16eb 101))", "", { output: "", error: "1:7: toFixed: the number of digits 101 is outside 0 to 100" }],
      // join counts an element as a character; comparing long Strings counts as calls.
      [`a := fill(1000000 \u16eb \u169b\u169c)${sep} FOR { s := join(a \u16eb \u169b\u169c) }`, "", { output: "", error: "1:37: string limit exceeded (more than 16777216 characters of strings made in one run)" }],
      [long + `t := s + \u169b1\u169c${sep} u := s + \u169b1\u169c${sep} VAR n Int${sep} FOR t == u { n = n + 1 }`, "", {
        output: "",
        error: "1:104: call limit exceeded (more than 1000000 function calls; sorting or reversing a long array and comparing long strings count as calls)",
      }],
    ];
    for (const [source, input, expected] of textCases) {
      const { runMs, ...result } = rista.run(source, input);
      assert.deepEqual(result, expected, JSON.stringify([source, input]));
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
      [{ circles: sampleNested.circles, rects: "r" }, { error: "circle: rects must be an array" }],
      [{ circles: sampleNested.circles, rects: [{ id: "r", label: "STRUCT P", corners: [], fields: [] }] }, { error: "rect r: corners must be an array of 4 points" }],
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
    // Every example of the page runs to the end with its input. The last
    // ones (ADR 0015, ADR 0024) are pinned; the TinyGo and Go builds must agree on all.
    const { examples, inputs } = await import(new URL("examples.mjs", directory));
    const pinned = {
      heap: "0 3 1 4 7\n",
      set: "5\n1 3 5 9 12\n3 5\n9 9\n12 -1\n",
      map: "circle 1\nrune 2\n\u16b1\u16c1\u16ca\u16cf\u16a8 3\ntrue\n",
      classes: "rect 10\nsquare 16\n26\n",
    };
    for (const [name, source] of Object.entries(examples)) {
      const run = rista.run(source, inputs[name] ?? "");
      assert.equal(run.error, undefined, `example ${name}`);
      assert.notEqual(run.output, "", `example ${name}`);
      if (name in pinned) assert.equal(run.output, pinned[name], `example ${name}`);
      results.push({ example: name, output: run.output });
    }
    for (const name of Object.keys(pinned)) assert.ok(name in examples, `example ${name}`);

    const { layout } = await import(new URL("layout.mjs", directory));
    const roundTrips = [
      `x := 7 - 3${sep} VAR big Bool = x > 3${sep} print(x)${sep} print(big)`,
      `VAR i Int${sep} FOR i < 5 { i = i + 1${sep} IF i == 3 { CONTINUE } ELSE IF i > 4 { BREAK } ELSE { {} } print(i * i) }`,
      `FUNC fact(n Int) Int { IF n <= 1 { RETURN 1 } RETURN n * fact(n - 1) }${sep} FUNC p(a Int\u16eb b Bool) { IF b { print(a) } }${sep} p(fact(10)\u16eb TRUE)${sep} FOR { BREAK }`,
      // A STRUCT is drawn as a rectangle (specification/spatial-grammar.md).
      `STRUCT Edge { to Int${sep} cost Int }${sep} FUNC w(e Edge) Int { RETURN e.cost }${sep} VAR h Heap[Edge]${sep} push(h\u16eb Edge(2\u16eb 5))${sep} push(h\u16eb Edge(1\u16eb 9))${sep} print(w(top(h)))`,
      // A CLASS is a circle with its fields on the circumference and a circle per method; an INTERFACE a circle
      // with a signature per segment (ADR 0024, 10). The variable before the class circle may have its type.
      `VAR h Node${sep} INTERFACE Sum { FUNC sum() Int }${sep} CLASS Node { v Int${sep} next Node${sep} FUNC sum() Int { IF SELF.next == NIL { RETURN SELF.v }${sep} RETURN SELF.v + SELF.next.sum() } }${sep} h = Node(3\u16eb h)${sep} h = Node(5\u16eb h)${sep} VAR s Sum = h${sep} print(s.sum())${sep} print(h.next.next == NIL)`,
    ];
    for (const source of roundTrips) {
      const { tree, error } = rista.tree(source);
      assert.equal(error, undefined, source);
      const direct = rista.run(source);
      const drawn = rista.runCircle(layout(tree));
      assert.equal(drawn.error, direct.error, source);
      assert.equal(direct.error, undefined, source);
      assert.equal(drawn.output, direct.output, source);
      results.push({ tree, output: drawn.output });
    }
    assert.deepEqual(rista.tree("print(1"), { error: "1:8: unexpected end of input, expected \")\"" });
    const page = await import(new URL("packs.mjs", directory));
    results.push(...checkPacks(rista, { sampleCircle, layout, sep, examples, inputs, page }));
    // Every entry point at the nesting limit (scripts/check-wasm-stack.mjs).
    results.push(...checkStack(rista, { sep }));

    const iterations = 1000;
    const start = performance.now();
    for (let i = 0; i < iterations; i++) {
      assert.equal(rista.run("print(7 - 3)").output, "4\n");
    }
    const meanRunMs = (performance.now() - start) / iterations;

    // Only TinyGo's collector must run over the million objects (check-wasm-nodes.mjs).
    const collectorMs = await checkCollector(loadRista, url, sep, { afterBuild: variant === "tinygo" });
    const recycle = await checkRecycle(wasmModule, wasm, url, sep);
    return {
      results,
      metrics: { wasmBytes: rista.wasmBytes, readyMs: rista.readyMs, firstRunMs, meanRunMs, iterations, collectorMs, recycle },
    };
  } finally {
    URL.revokeObjectURL(url);
  }
}
