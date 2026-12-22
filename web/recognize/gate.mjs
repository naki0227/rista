// The gate between a recognizer and the person who confirms its reading (ADR 0020, 段階 2).
//
// It is a WASM of its own (rista-recognize.wasm, built with the tag ristarecognize next to the
// page's rista.wasm of the same edition), and holds nothing that runs a program. It is fetched and
// compiled at the first check, never before. Every check gets a fresh instance, which is dropped
// after it: the memory of an instance only grows (ADR 0021), and a check that failed badly leaves
// nothing behind. The page has loaded wasm_exec.js already (web/wasm.mjs).

const NAME = "ristaCheckReading";

// instantiate makes an instance of module and returns its one function, taken off globalThis again.
// Nothing is awaited between putting it there and taking it off.
async function instantiate(module) {
  const go = new globalThis.Go();
  const instance = await WebAssembly.instantiate(module, go.importObject);
  let check;
  let runtime;
  try {
    delete globalThis[NAME];
    runtime = go.run(instance);
    check = globalThis[NAME];
  } finally {
    delete globalThis[NAME];
  }
  // Not awaited: the standard Go build's go.run never resolves.
  Promise.resolve(runtime).catch(() => {});
  if (typeof check !== "function") throw new Error("認識の確認用の WASM が関数を登録しませんでした");
  return check;
}

// createGate returns {check} for the WASM at wasmURL.
//
// check(reading, options) takes {diagram, sigma, alternatives?, doubts?} and {pack?}
// (internal/recoggate/input.go) and resolves to {error}, or to {verdict, program, ids, reason,
// elements, doubts} (internal/recoggate/check.go). "accept" is not a permission to run: a person
// confirms every one of elements first, whatever the verdict (D0020-1). The strings hold recognized
// text; write them with textContent. It rejects only when the WASM cannot be loaded.
//
// The check runs in the page's thread and holds it: about 1 s for a drawing of 150 points.
export function createGate(wasmURL) {
  let module = null; // the compiled WASM, or the promise of it, shared by the checks

  async function load() {
    const response = await fetch(wasmURL, { cache: "no-store" });
    if (!response.ok) throw new Error(`認識の確認用の WASM の取得に失敗しました (HTTP ${response.status})`);
    return WebAssembly.compile(await response.arrayBuffer());
  }

  return {
    async check(reading, options = {}) {
      let data;
      try {
        // A copy is plain data: a getter that throws, a proxy or a function fails here, not in the WASM.
        data = structuredClone([reading, options]);
      } catch {
        return { error: "the reading is not plain data" };
      }
      module ??= load();
      let compiled;
      try {
        compiled = await module;
      } catch (error) {
        module = null; // the next check tries again
        throw error;
      }
      const run = await instantiate(compiled);
      let result;
      try {
        result = Reflect.apply(run, undefined, data);
      } catch {
        result = undefined; // the instance ran out of memory or stack; it is dropped
      }
      return result ?? { error: "the check stopped before it had an answer" };
    },
  };
}
