import assert from "node:assert/strict";

// A million objects of a CLASS alive while the collector runs (ADR 0024, 8 and stage 6): a part of
// check-wasm-collector.mjs with a file of its own. Each object is a small array with up to three
// slices (internal/interp/object.go), so a million nodes are some million small allocations: the
// shape of heap that made TinyGo's collector slow (ADR 0014, ADR 0015). The same list and tree
// with arrays and indices instead of objects run too, so that the log shows what objects cost.
//
// Each program starts in a new instance, like the other programs of the collector. The sizes keep
// within the limits of a run (ADR 0005): a million FOR iterations in all, so each loop makes or
// visits four nodes (or three) per iteration; 16,777,216 elements, of which a node counts
// 8 + its fields (ADR 0024, 11), so the list counts 10,000,000 and the tree 11,000,000 besides the
// million references of the array that builds it.
//
// After the whole structure is made (for the tree, after the array is dropped, so that the nodes
// are reachable only through the root) and before it is walked, the program drops garbage, so
// that the collector runs while all the million objects are alive: 4,000 arrays of 1,000 Ints
// (32 MB, 4,032,000 elements with the cost of each array) and 7,000 Strings of 2,048 characters
// (43 MB as stored, about 14.3 million of the 16,777,216 characters). It has to be larger than
// what the heap has free when the structure is finished, or nothing is collected over it. TinyGo
// doubles its heap: a build of the page that printed every collection (2026-12-14, TinyGo 0.45.0)
// showed the heap at 125 MB after the build of either structure, and the next collection after
// about 3,660 (list) or 3,170 (tree) of the arrays, or, without the arrays, after about 4,790 or
// 4,140 of the Strings: each half alone was enough, so the margin is about twice. With the 3,000
// arrays of before, no collection came after the build. The tree uses most of the element budget,
// so the rest of the garbage is Strings, whose budget is separate.
//
// After the structure is made, the program reads one Int of its input and goes on only if it is 1
// (gate): with the input 0 it stops there and prints nothing. checkNodes runs it both ways, each in
// a new instance, and reads the number of collections of the instance before and after the run
// (ristaCollections, cmd/rista-wasm/main.go). Up to the gate the two runs are the same program with
// the same input of the same length in the same fresh instance, so they collect alike; the run that
// goes on has to collect more, and what it collects more comes after the structure was finished,
// while all of it is alive. Without the garbage (or with too little of it) the counts are equal.
//
// rist turns ; into ᛬ and , into ᛫, so the one String literal is written with \u169b and \u169c.
const rist = (text) => text.replaceAll(";", "᛬").replaceAll(",", "᛫");

const churn = `VAR k Int;
FOR k < 4000 {
    b := fill(1000, 0);
    k = k + 1;
}
w := \u169bx\u169c;
k = 0;
FOR k < 10 {
    w = w + w;
    k = k + 1;
}
k = 0;
FOR k < 7000 {
    u := w + w;
    k = k + 1;
}`;

const gate = `IF readInt() == 1 {
${churn}`;

// A list of a million nodes, made at the front, then walked from the head and summed.
const classList = rist(`CLASS Node {
    val Int;
    next Node;
}
VAR head Node;
VAR i Int;
FOR i < 1000000 {
    head = Node(i, head);
    head = Node(i + 1, head);
    head = Node(i + 2, head);
    head = Node(i + 3, head);
    i = i + 4;
}
${gate}
VAR c Int;
VAR t Int;
p := head;
FOR p != NIL {
    t = t + p.val;
    p = p.next;
    t = t + p.val;
    p = p.next;
    t = t + p.val;
    p = p.next;
    t = t + p.val;
    p = p.next;
    c = c + 4;
}
print(c);
print(t);
}`);

const arrayList = rist(`VAR val []Int;
VAR next []Int;
head := -1;
VAR i Int;
FOR i < 1000000 {
    push(val, i);
    push(next, head);
    push(val, i + 1);
    push(next, i);
    push(val, i + 2);
    push(next, i + 1);
    push(val, i + 3);
    push(next, i + 2);
    head = i + 3;
    i = i + 4;
}
${gate}
VAR c Int;
VAR t Int;
p := head;
FOR p >= 0 {
    t = t + val[p];
    p = next[p];
    t = t + val[p];
    p = next[p];
    t = t + val[p];
    p = next[p];
    t = t + val[p];
    p = next[p];
    c = c + 4;
}
print(c);
print(t);
}`);

// A complete binary tree of a million nodes (the children of node i are 2i+1 and 2i+2) whose keys
// come from a linear congruential generator. With objects, the array that builds it is dropped:
// afterwards the nodes are reachable only through the root. The walk keeps a stack and visits a
// node and its two children in one iteration.
const lcg = "x = (x * 1103515245 + 12345) % 2147483648;";
const four = (make) => [0, 1, 2, 3].map((d) => `${lcg}\n    ${make(d === 0 ? "i" : `i + ${d}`, "x % 1000000")}`).join("\n    ");
const tree = ({ decl, make, link, root, drop, isNode, key, left, right }) => rist(`${decl}
VAR i Int;
x := 1;
FOR i < 1000000 {
    ${four(make)}
    i = i + 4;
}
i = 1;
FOR i + 3 < 1000000 {
    ${link("left", "(i - 1) / 2", "i")}
    ${link("right", "i / 2", "i + 1")}
    ${link("left", "(i + 1) / 2", "i + 2")}
    ${link("right", "(i + 2) / 2", "i + 3")}
    i = i + 4;
}
FOR i < 1000000 {
    IF i % 2 == 1 {
        ${link("left", "(i - 1) / 2", "i")}
    } ELSE {
        ${link("right", "(i - 1) / 2", "i")}
    }
    i = i + 1;
}
${drop}
${gate}
VAR c Int;
VAR t Int;
st := [${root}];
FOR len(st) > 0 {
    p := pop(st);
    c = c + 1;
    t = t + ${key("p")};
    ${["left", "right"].map((side) => {
      const q = side === "left" ? "l" : "r";
      return `${q} := ${side === "left" ? left("p") : right("p")};
    IF ${isNode(q)} {
        c = c + 1;
        t = t + ${key(q)};
        IF ${isNode(left(q))} {
            push(st, ${left(q)});
        }
        IF ${isNode(right(q))} {
            push(st, ${right(q)});
        }
    }`;
    }).join("\n    ")}
}
print(c);
print(t);
}`);

const classTree = tree({
  decl: `CLASS Tree {
    key Int;
    left Tree;
    right Tree;
}
nodes := fill(1000000, Tree(0, NIL, NIL));`,
  make: (at, key) => `nodes[${at}] = Tree(${key}, NIL, NIL);`,
  link: (side, parent, child) => `nodes[${parent}].${side} = nodes[${child}];`,
  root: "root",
  drop: "root := nodes[0];\nVAR none []Tree;\nnodes = none;",
  isNode: (e) => `${e} != NIL`,
  key: (e) => `${e}.key`,
  left: (e) => `${e}.left`,
  right: (e) => `${e}.right`,
});

const arrayTree = tree({
  decl: `key := fill(1000000, 0);
left := fill(1000000, -1);
right := fill(1000000, -1);`,
  make: (at, key) => `key[${at}] = ${key};`,
  link: (side, parent, child) => `${side}[${parent}] = ${child};`,
  root: "0",
  drop: "",
  isNode: (e) => `${e} >= 0`,
  key: (e) => `key[${e}]`,
  left: (e) => `left[${e}]`,
  right: (e) => `right[${e}]`,
});

// The expected sums: 0 + 1 + ... + 999,999, and the million keys of the generator (from the same
// generator in JavaScript, and from the native interpreter and the generated C++).
const listOutput = "1000000\n499999500000\n";
const treeOutput = "1000000\n499676091104\n";

export const nodePrograms = { classList, arrayList, classTree, arrayTree };

// run runs source with input in a new instance and returns its result and how many collections
// the instance ran during it. The instance is not replaced after the run (web/recycle.mjs), so the
// count after it is that instance's.
async function run(loadRista, url, source, input) {
  const rista = await loadRista(url, { recycleBytes: Infinity });
  const before = rista.collections();
  const result = rista.run(source, input);
  const after = rista.collections();
  // -1 from a build that does not count (cmd/rista-wasm/collections_go.go).
  return { result, collections: before < 0 || after < 0 ? -1 : after - before };
}

// Returns how long each program took and how many collections came after its structure was made,
// for the log of the run. With afterBuild, that number must not be 0. check-wasm.mjs asks it of the
// TinyGo build only: the collector of standard Go runs when the heap has grown by as much as was
// alive after the last collection (GOGC=100), and after the list of objects (122 MB alive in that
// build, 2026-12-14) that is more than the arrays and Strings above can make within the limits of
// a run (ADR 0005). That build does not count its collections (ristaCollections gives -1, see
// cmd/rista-wasm/collections_go.go), so its afterBuild is null in the log.
export async function checkNodes(loadRista, url, { afterBuild: required = true } = {}) {
  const ms = {};
  const afterBuild = {};
  for (const [name, source, output] of [
    ["classList", classList, listOutput],
    ["arrayList", arrayList, listOutput],
    ["classTree", classTree, treeOutput],
    ["arrayTree", arrayTree, treeOutput],
  ]) {
    const built = await run(loadRista, url, source, "0");
    const builtResult = { ...built.result };
    delete builtResult.runMs;
    assert.deepEqual(builtResult, { output: "" }, `${name}: a million nodes, made only`);
    const whole = await run(loadRista, url, source, "1");
    const { runMs, ...result } = whole.result;
    assert.deepEqual(result, { output }, `${name}: a million nodes`);
    ms[name] = Math.round(runMs);
    assert.ok(runMs < 20000, `${name}: a million nodes took ${ms[name]} ms`);
    const counted = built.collections >= 0 && whole.collections >= 0;
    assert.ok(counted || !required, `${name}: this build does not count its collections`);
    afterBuild[name] = counted ? whole.collections - built.collections : null;
    assert.ok(!required || afterBuild[name] > 0, `${name}: no collection after the million nodes were made (${built.collections} while making them, ${whole.collections} in all)`);
  }
  return { ms, afterBuild };
}
