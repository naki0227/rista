// The step debugger's session on the page (ADR 0018, 段階 3).
//
// The debugger is a WASM of its own (rista-debug.wasm, built with the tag ristadebug next to the
// page's rista.wasm of the same edition). It is fetched and compiled the first time a session
// starts, never before, so the page that only runs programs loads nothing more. Every session gets
// a fresh instance, and the instance is dropped when the session ends or is stopped: the linear
// memory of an instance only grows (ADR 0021), and once nothing refers to it the browser frees it.
// The compiled module is kept, so the next session does not fetch again.

// CHUNK is how many statements 続ける, ステップオーバー and ステップアウト run in one animation frame.
export const CHUNK = 10_000;

const names = {
  start: "ristaDebugStart",
  startCircle: "ristaDebugStartCircle",
  step: "ristaDebugStep",
  over: "ristaDebugStepOver",
  out: "ristaDebugStepOut",
  stop: "ristaDebugStop",
};
// The debug build registers the functions of the page's build too (cmd/rista-wasm/main.go).
const pageNames = ["ristaEvaluate", "ristaEvaluateCircle", "ristaCircleTree", "ristaConvert", "ristaPacks", "ristaCollections"];

// instantiate makes an instance of module and returns its functions. The page's functions on
// globalThis are put back as they were, and the debugger's are taken off it: only the returned
// object reaches the instance, so dropping it frees the instance. Nothing is awaited between
// taking the globals and putting them back, so web/wasm.mjs, which reads them right after its own
// go.run, never sees the debugger's.
async function instantiate(module) {
  const go = new globalThis.Go();
  const instance = await WebAssembly.instantiate(module, go.importObject);
  const all = [...pageNames, ...Object.values(names)];
  const saved = new Map(all.filter((name) => name in globalThis).map((name) => [name, globalThis[name]]));
  let fns;
  let runtime;
  try {
    for (const name of all) delete globalThis[name];
    runtime = go.run(instance);
    fns = Object.fromEntries(Object.entries(names).map(([key, name]) => [key, globalThis[name]]));
  } finally {
    for (const name of all) delete globalThis[name];
    for (const [name, value] of saved) globalThis[name] = value;
  }
  // Not awaited: the standard Go build's go.run never resolves.
  Promise.resolve(runtime).catch(() => {});
  if (Object.values(fns).some((f) => typeof f !== "function")) {
    throw new Error("デバッグ用の WASM が関数を登録しませんでした");
  }
  return fns;
}

// debugger makes the page's one debugging session (ADR 0018, 決定 3) for the WASM at wasmURL.
// Every method returns the last state of ristaDebugStep: {steps, output, done, error?, pos?, depth?,
// call?, frames?, linear?, reached?}, or {error} when a session could not start. reached is there after a
// step over or out: false when it ran out of statements before it got there (ADR 0018, 段階 4).
export function createDebugger(wasmURL) {
  let module = null; // the compiled WASM, kept between sessions
  let fns = null; // the functions of the current session's instance; null when there is none
  let state = null;
  let generation = 0; // a start or a stop makes the sessions before it stale
  let running = false;
  let loop = 0; // a continue, a pause or a stop makes the frame loop before it stale

  // The function gets no this, as in web/wasm.mjs.
  const call = (name, ...args) => Reflect.apply(fns[name], undefined, args);

  // release drops the instance; its memory can then be freed.
  function release() {
    if (fns) call("stop");
    fns = null;
  }

  // settle frees the instance once the run has ended: its state is kept here.
  function settle(next) {
    state = next;
    if (state.done || !("steps" in state)) release();
    return state;
  }

  return {
    get active() {
      return fns !== null;
    },
    get running() {
      return running;
    },
    get state() {
      return state;
    },
    // start begins a session on program, linear source (kind "source") or a circle (kind "circle"),
    // with input and options as ristaEvaluate takes them. It replaces the session before it.
    async start(kind, program, input, options) {
      this.stop();
      const mine = ++generation;
      if (!module) {
        const response = await fetch(wasmURL, { cache: "no-store" });
        if (!response.ok) throw new Error(`デバッグ用の WASM の取得に失敗しました (HTTP ${response.status})`);
        const compiled = await WebAssembly.compile(await response.arrayBuffer());
        module ??= compiled;
      }
      const made = await instantiate(module);
      if (mine !== generation) {
        // A later start or a stop came first; this instance is never used.
        Reflect.apply(made.stop, undefined, []);
        return state;
      }
      fns = made;
      return settle(call(kind === "circle" ? "startCircle" : "start", program, input, options));
    },
    // step starts at most n statements.
    step(n = 1) {
      if (!fns) return state;
      return settle(call("step", n));
    },
    // continue runs CHUNK statements in each animation frame until the run ends, pause or stop is
    // called, or another session starts. With how "over" or "out" it steps over or out instead, and
    // also ends where that gets to; after a pause, the same how goes on to the same place (the WASM
    // keeps an unfinished step over or out). onState sees the state after every frame. It resolves
    // to the last state.
    continue(onState = () => {}, how = "step") {
      if (!fns || running) return Promise.resolve(state);
      running = true;
      const mine = ++loop;
      return new Promise((done) => {
        const frame = () => {
          // A loop of its own, never a shared flag: pause and continue within one frame would
          // otherwise leave the old loop running next to the new one.
          if (mine !== loop) {
            done(state);
            return;
          }
          if (!fns) {
            running = false;
            done(state);
            return;
          }
          const next = settle(call(how, CHUNK));
          onState(next);
          if (how !== "step" && next.reached !== false) {
            running = false;
            done(state);
            return;
          }
          requestAnimationFrame(frame);
        };
        requestAnimationFrame(frame);
      });
    },
    pause() {
      loop++;
      running = false;
    },
    // stop ends the session and frees its instance. The last state stays readable.
    stop() {
      generation++;
      loop++;
      running = false;
      release();
    },
  };
}
