import assert from "node:assert/strict";

import { checkNodes } from "./check-wasm-nodes.mjs";

// The checks of the garbage collector (ADR 0013, ADR 0014): a part of check-wasm.mjs with a file of
// its own. loadRista(url) gives a new instance of the WASM at url, and sep separates statements.
// options.afterBuild: a collection must come after each structure of a million nodes is made.
//
// How often the collector runs during a program depends on the size of the heap that the program
// finds. The instance in which check-wasm.mjs runs its other cases has a heap that has grown, so
// each program here starts in a new instance, whose heap is 16 MB.
//
// Returns how long each program that has a time bound took, for the log of the run.
export async function checkCollector(loadRista, url, sep, options) {
  const collectorMs = {};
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
  // The characters of a long String (chars, ADR 0012) do not point into it: each comes from the pages
  // of the run (internal/interp/pages.go). 16 arrays with the million characters of one String are
  // made here. With characters that pointed into the String this run took three minutes; it takes
  // half a second.
  {
    const source = `s := \u169b0\u169c${sep} VAR i Int${sep} FOR i < 20 { s = s + s${sep} i = i + 1 }${sep} FOR { c := chars(s) }`;
    const { runMs, ...result } = (await loadRista(url)).run(source);
    assert.deepEqual(result, { output: "", error: "1:70: array limit exceeded (more than 16777216 elements made in one run)" }, "chars of a long String");
    collectorMs.longChars = Math.round(runMs);
    assert.ok(runMs < 20000, `the characters of a long String took ${collectorMs.longChars} ms`);
  }
  // Appending to a String in place (ADR 0022, internal/interp/append.go): a million appends of one
  // character, then 15,000 short-lived arrays while the String of 3 MB is alive. Each append wrote
  // the whole String again until the string limit stopped the run at 5,788 characters; it now
  // writes after the end of the String and copies only when its buffer doubles. The run takes
  // about a tenth of a second.
  {
    const source = `VAR i Int${sep} VAR s String${sep} FOR i < 500000 { s = s + \u169bx\u169c${sep} s = s + \u169by\u169c${sep} i = i + 1 }${sep} VAR k Int${sep} FOR k < 15000 { b := fill(1000\u16eb 0)${sep} k = k + 1 }${sep} print(len(s))${sep} print(s[0] + s[999999])`;
    const { runMs, ...result } = (await loadRista(url)).run(source);
    assert.deepEqual(result, { output: "1000000\nxy\n" }, "a million characters appended one at a time");
    collectorMs.append = Math.round(runMs);
    assert.ok(runMs < 4000, `a million appends took ${collectorMs.append} ms`);
  }
  // Dijkstra with records (ADR 0015, stage 3): 100,000 vertices and 200,000 edges made by a
  // linear congruential generator, kept as arrays of Edge records, and a Heap[Item]. Every push
  // makes a small record, which is the shape of heap that makes TinyGo's collector slow (ADR 0014),
  // so the time is bounded here. The expected sums come from the same graph in JavaScript.
  {
    const lcg = `x = (x * 1103515245 + 12345) % 2147483648`;
    const source = `STRUCT Edge { to Int\u16ec cost Int }${sep} STRUCT Item { dist Int\u16ec node Int }${sep} n := 100000${sep} m := 200000${sep} VAR g [][]Edge${sep} VAR i Int${sep} FOR i < n { VAR row []Edge${sep} push(g\u16eb row)${sep} i = i + 1 }${sep} x := 1${sep} i = 0${sep} FOR i < m { ${lcg}${sep} a := x % n${sep} ${lcg}${sep} b := x % n${sep} ${lcg}${sep} push(g[a]\u16eb Edge(b\u16eb x % 1000 + 1))${sep} i = i + 1 }${sep} dist := fill(n\u16eb -1)${sep} VAR q Heap[Item]${sep} push(q\u16eb Item(0\u16eb 0))${sep} FOR len(q) > 0 { it := pop(q)${sep} IF dist[it.node] < 0 { dist[it.node] = it.dist${sep} VAR k Int${sep} FOR k < len(g[it.node]) { e := g[it.node][k]${sep} IF dist[e.to] < 0 { push(q\u16eb Item(it.dist + e.cost\u16eb e.to)) }${sep} k = k + 1 } } }${sep} VAR t Int${sep} VAR r Int${sep} i = 0${sep} FOR i < n { IF dist[i] >= 0 { t = t + dist[i]${sep} r = r + 1 }${sep} i = i + 1 }${sep} print(r)${sep} print(t)`;
    const { runMs, ...result } = (await loadRista(url)).run(source);
    assert.deepEqual(result, { output: "79702\n652288736\n" }, "Dijkstra with a heap of records");
    collectorMs.dijkstra = Math.round(runMs);
    assert.ok(runMs < 20000, `Dijkstra with 200,000 edges took ${collectorMs.dijkstra} ms`);
  }
  // A list and a tree of a million objects, and the same with arrays (check-wasm-nodes.mjs).
  const { ms, afterBuild } = await checkNodes(loadRista, url, options);
  Object.assign(collectorMs, ms, { afterBuild });
  return collectorMs;
}
