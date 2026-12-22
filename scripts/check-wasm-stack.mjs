import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";

// The programs that make the WASM recurse deepest (docs/adr/0011-stack-machine.md, 「スタックの大きさの見直し」).
//
// The parser, the checker, the compiler to the stack machine, the formatter and the circle code
// recurse over the syntax tree. In the TinyGo build every call from the page runs on a goroutine
// stack of a fixed size (stack_size in scripts/build-wasm.sh). TinyGo does not catch an overflow of
// it in time: the call writes over the memory below the stack, and the program may still give the
// right answer, stop with "stack overflow" later, or hang. So a deep program that passes says
// little about the size; the size is checked by measurement (below).
//
// Each program here is at the nesting limit of package syntax (maxDepth, 200), alone or inside one
// magic circle, or at the circle limit (50) with the rest of the 200 levels inside, and goes through
// every entry point of the page that reaches that depth. The measured bytes can differ by a few
// hundred between runs of the same program (the collector may run at the deepest point). check-wasm.mjs runs them in both builds and in each tier of V8 (whose own
// stack the recursion also uses), and compares the results.
//
// Usage: node scripts/check-wasm-stack.mjs DIR STACK_BYTES
//   DIR holds a TinyGo build with the tag ristastack (cmd/rista-wasm/stack_on.go), whose calls report
//   the stack they used. The check fails unless STACK_BYTES, the -stack-size of the page's build,
//   is at least twice the most that any program here uses.
// stackCases returns [name, call] pairs; call(rista) returns a plain result.
export function stackCases(sep) {
  const n = 200;
  const deep = {
    parens: "print(" + "(".repeat(n) + "1" + ")".repeat(n) + ")",
    blocks: "{".repeat(n - 1) + "print(1)" + "}".repeat(n - 1),
    ifs: "IF TRUE { ".repeat(n) + "print(1)" + " }".repeat(n),
    fors: "FOR { ".repeat(n) + "print(1)" + sep + " BREAK }".repeat(n),
    elseIf: `x := 7${sep} IF x == 0 { print(0) }` + " ELSE IF x == 7 { print(7) }".repeat(n - 1),
    unary: `x := 1${sep} print(${"-".repeat(n)}x)`,
    binary: "print(1" + " + 1".repeat(n) + ")",
    // A chain at every precedence level: each "(1 + 2 * (" is four levels.
    mixed: "print(" + "(1 + 2 * (".repeat(49) + "1" + "))".repeat(49) + " > 0 || FALSE && TRUE)",
    // A call with two arguments, nested in the last one, goes a little deeper than with one
    // argument (up to 615,256 bytes against 614,944).
    calls: `FUNC e(x Int \u16eb y Int) Int { RETURN y }${sep} print(${"e(1 \u16eb ".repeat(n)}2${")".repeat(n)})`,
    builtins: `print(${"abs(".repeat(n)}1${")".repeat(n)})`,
    indexes: `a := [0]${sep} print(${"a[".repeat(n)}0${"]".repeat(n)})`,
    arrays: `print(len(${"[".repeat(n - 1)}1${"]".repeat(n - 1)}))`,
    strings: "print(" + "toString(len(".repeat(n / 2) + "\u169bx\u169c" + "))".repeat(n / 2) + ")",
    // Blocks around an expression, inside a function: the depths add up.
    function: `FUNC f(n Int) Int { ${"IF n > 0 { ".repeat(98)}RETURN ${"-".repeat(101)}n${" }".repeat(98)} RETURN 0 }${sep} print(f(1))`,
    // The checker fails at the deepest point: its error path unwinds the whole depth.
    typeError: "print(" + "(".repeat(n - 1) + "TRUE + 1" + ")".repeat(n - 1) + ")",
    tooDeep: "print(" + "(".repeat(n + 1) + "1" + ")".repeat(n + 1) + ")",
  };
  const cases = [];
  for (const [name, source] of Object.entries(deep)) {
    cases.push([`run ${name}`, (rista) => strip(rista.run(source))]);
    cases.push([`tree ${name}`, (rista) => rista.tree(source)]);
    cases.push([`convert ${name}`, (rista) => rista.convert(source, "latin", "younger")]);
  }
  // The circles nest 50 deep at most (internal/spatial maxNesting); the expression inside takes
  // the rest of the 200 levels. Lowering, checking, compiling and formatting the circle recurse.
  // The page's layout cannot draw circles this deep, so they are placed here: each child is
  // 0.55 times its parent and 0.16 of the parent's radius below its centre.
  // One circle holding 200 nested calls is the deepest path of all (615,792 bytes): the circle's
  // own frames come on top of the deepest expression. More circles leave less room for it.
  for (const [name, circle] of Object.entries(deepCircles())) {
    cases.push([`circle ${name}`, (rista) => strip(rista.runCircle(circle))]);
  }
  return cases;
}

// deepCircles are the drawings of stackCases; scripts/check-recognize-wasm.mjs gives them to the gate.
export function deepCircles() {
  const n = 200;
  return {
    calls: nestedCircles(1, "", `print(${"abs(".repeat(n)}1${")".repeat(n)})`),
    deep: nestedCircles(50, "IF TRUE", `print(${"abs(".repeat(CIRCLE_EXPR)}1${")".repeat(CIRCLE_EXPR)})`),
    unary: nestedCircles(50, "IF TRUE", `print(${"-".repeat(CIRCLE_EXPR)}1)`),
    tooDeep: nestedCircles(51, "IF TRUE", "print(1)"),
  };
}

// CIRCLE_EXPR is the deepest expression that fits inside 49 IF blocks.
const CIRCLE_EXPR = 151;

// nestedCircles returns {circles} with depth circles, each but the last holding header and the
// next circle; the last holds inner.
function nestedCircles(depth, header, inner) {
  const circles = [];
  let center = { x: 0, y: 0 };
  let radius = 1e12;
  for (let i = 0; i < depth; i++) {
    const last = i === depth - 1;
    circles.push({
      id: `c${i}`,
      center,
      radius,
      start: { x: center.x, y: center.y - radius },
      segments: [{ id: `s${i}`, x: center.x + radius, y: center.y, text: last ? inner : header }],
    });
    center = { x: center.x, y: center.y + 0.16 * radius };
    radius *= 0.55;
  }
  return { circles };
}

function strip({ runMs, ...result }) {
  return result;
}

// checkStack runs every case and checks that the instance still answers afterwards. Returns the
// results, which check-wasm.mjs compares with the standard Go build (whose stacks grow).
export function checkStack(rista, { sep }) {
  const results = [];
  for (const [name, call] of stackCases(sep)) {
    const result = call(rista);
    assert.ok(result && typeof result === "object", name);
    results.push({ stack: name, ...result });
    assert.deepEqual(strip(rista.run("print(7 - 3)")), { output: "4\n" }, `after ${name}`);
  }
  return results;
}

const MARGIN = 2;

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) {
  const [dir, stackArg, ...extra] = process.argv.slice(2);
  const stackBytes = Number(stackArg);
  if (!dir || extra.length || !Number.isSafeInteger(stackBytes) || stackBytes <= 0) {
    console.error("Usage: node scripts/check-wasm-stack.mjs DIR STACK_BYTES");
    process.exit(2);
  }
  const base = pathToFileURL(resolve(dir) + "/");
  const { loadRista } = await import(new URL("wasm.mjs", base));
  const wasm = await readFile(new URL("rista.wasm", base));
  const rista = await loadRista(URL.createObjectURL(new Blob([wasm], { type: "application/wasm" })));
  const used = {};
  for (const [name, call] of stackCases("\u16ec")) {
    const result = call(rista);
    assert.ok(Number.isSafeInteger(result.stackBytes), `${name}: no stackBytes; is DIR built with -tags ristastack?`);
    used[name] = result.stackBytes;
  }
  const [deepest, most] = Object.entries(used).reduce((a, b) => (b[1] > a[1] ? b : a));
  // A measurement that sees nothing (the pattern not painted, or painted elsewhere) must not pass.
  assert.ok(most > 64 * 1024, `the deepest program used ${most} bytes; the measurement does not work`);
  console.log(JSON.stringify({ stackBytes, deepest, most, margin: Number((stackBytes / most).toFixed(2)) }));
  assert.ok(most * MARGIN <= stackBytes,
    `${deepest} uses ${most} bytes of the goroutine stack: -stack-size ${stackBytes} is less than ${MARGIN} times that ` +
    "(raise stack_size in scripts/build-wasm.sh, or make the deepest pass use less; docs/adr/0011-stack-machine.md)");
  process.exit(0);
}
