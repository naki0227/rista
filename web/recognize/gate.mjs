// The recognizer of pen strokes (ADR 0020, 段階 3) and the gate between it and the person who confirms its
// reading (段階 2).
//
// It is a WASM of its own (rista-recognize.wasm, built with the tag ristarecognize next to the
// page's rista.wasm of the same edition), and holds nothing that runs a program. It is fetched and
// compiled at the first use, never before, and both functions share it. Every call gets a fresh instance, which is dropped
// after it: the memory of an instance only grows (ADR 0021), and a check that failed badly leaves
// nothing behind. The page has loaded wasm_exec.js already (web/wasm.mjs).

const [CHECK, READ] = ["ristaCheckReading", "ristaReadStrokes"];

function forget() {
  delete globalThis[CHECK];
  delete globalThis[READ];
}

// instantiate makes an instance of module and returns its function name; what it registers is taken off
// globalThis again. Nothing is awaited between putting it there and taking it off.
async function instantiate(module, name) {
  const go = new globalThis.Go();
  const instance = await WebAssembly.instantiate(module, go.importObject);
  let found;
  let runtime;
  try {
    forget();
    runtime = go.run(instance);
    found = globalThis[name];
  } finally {
    forget();
  }
  // Not awaited: the standard Go build's go.run never resolves.
  Promise.resolve(runtime).catch(() => {});
  if (typeof found !== "function") throw new Error("認識の確認用の WASM が関数を登録しませんでした");
  return found;
}

// createGate returns {check, read} for the WASM at wasmURL.
//
// check(reading, options) takes {diagram, sigma, alternatives?, doubts?} and {pack?}
// (internal/recoggate/input.go) and resolves to {error}, or to {verdict, program, ids, reason,
// elements, doubts} (internal/recoggate/check.go). "accept" is not a permission to run: a person
// confirms every one of elements first, whatever the verdict (D0020-1). The strings hold recognized
// text; write them with textContent. It rejects only when the WASM cannot be loaded, also when it has not come
// after timeoutMs; the next check then fetches it again.
//
// The check runs in the page's thread and holds it: about 1 s for a drawing of 150 points.
//
// read(strokes) takes the pen strokes of a drawing, each [x, y, x, y, …], and resolves to
// {error, kind, stroke} or to {reading, noCircle, rings, starts, segments, centres, leftovers, issues}
// (internal/recogstroke/plain.go). Its texts are empty: a person types them (web/recognize/found.mjs). It
// rejects as check does, and holds the page too: up to about 2 s at the limits of strokes and points.
export function createGate(wasmURL, { timeoutMs = 60_000 } = {}) {
  let module = null; // the compiled WASM, or the promise of it, shared by the checks

  async function load() {
    const signal = AbortSignal.timeout(timeoutMs); // for the body too
    let bytes;
    try {
      const response = await fetch(wasmURL, { cache: "no-store", signal });
      if (!response.ok) throw new Error(`認識の確認用の WASM の取得に失敗しました (HTTP ${response.status})`);
      bytes = await response.arrayBuffer();
    } catch (error) {
      throw signal.aborted ? new Error(`認識の確認用の WASM の取得が ${timeoutMs / 1000} 秒で終わりませんでした`) : error;
    }
    return WebAssembly.compile(bytes);
  }

  // call runs one function on a copy of its arguments; stopped is the answer when there is none.
  async function call(name, list, stopped) {
    module ??= load();
    let compiled;
    try {
      compiled = await module;
    } catch (error) {
      module = null; // the next call tries again
      throw error;
    }
    const run = await instantiate(compiled, name);
    try {
      return Reflect.apply(run, undefined, list) ?? stopped;
    } catch {
      return stopped; // the instance ran out of memory or stack; it is dropped
    }
  }

  // copied is what data is as plain data: a getter that throws, a proxy or a function fails here, not in the WASM.
  function copied(data) {
    try {
      return structuredClone(data);
    } catch {
      return null;
    }
  }

  return {
    async check(reading, options = {}) {
      const data = copied([reading, options]);
      return data ? call(CHECK, data, { error: "the check stopped before it had an answer" }) : { error: "the reading is not plain data" };
    },
    async read(strokes) {
      const data = copied([{ strokes }]);
      return data ? call(READ, data, { error: "the recognizer stopped before it had an answer", kind: "stopped", stroke: -1 })
        : { error: "the strokes are not plain data", kind: "input", stroke: -1 };
    },
  };
}
