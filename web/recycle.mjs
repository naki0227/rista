// Replacing the WASM instance after a call that left its memory large (ADR 0021, 提案).
//
// The linear memory of a WASM instance only grows: after a heavy run the page would keep 64-256 MB
// for as long as it is open. A fresh instance of the same compiled module starts small, and once
// nothing refers to the old one, the browser frees its memory. This file holds only the decision
// and the swap, so that it can be tested in Node without the WASM (scripts/check-page.mjs);
// web/wasm.mjs makes the instances.

// RECYCLE_BYTES is the proposed limit: an instance whose memory is larger than this after a call
// is replaced. A fresh instance has 8 MB (TinyGo) or 3 MB (Go), 16 MB after an ordinary run in the
// TinyGo build; the heap doubles from there (ADR 0014), so 32 MB keeps the instance after an
// ordinary run and replaces it after one that took 64 MB or more.
export const RECYCLE_BYTES = 32 * 1024 * 1024;

// recycler keeps the instance that calls go to. first and the results of start() are instances
// {memory(): bytes, ...}; start() makes a fresh one (asynchronously). After each call the page
// calls after(): if the memory is over limit, a fresh instance is made later (defer), and calls go
// to the old one until it is ready, so a run never waits for it and never sees half of it. Only
// one is made at a time. If making it fails, the old instance stays and the error is kept in
// failure; the next call over the limit tries again.
//
// An instance whose memory was already over the limit when it was made is not replaced for that
// alone (a limit below the size of a fresh instance would replace it after every call).
export function recycler(first, start, { limit = RECYCLE_BYTES, defer = (f) => setTimeout(f, 0) } = {}) {
  let current = first;
  let floor = first.memory();
  let pending = null;
  let replaced = 0;
  let failure = null;
  return {
    get current() {
      return current;
    },
    // replaced counts the instances made by the recycler; failure is the last error, or null.
    get replaced() {
      return replaced;
    },
    get failure() {
      return failure;
    },
    // settled resolves once no fresh instance is being made.
    settled() {
      return pending ?? Promise.resolve();
    },
    after() {
      if (pending) return;
      const bytes = current.memory();
      if (bytes <= limit || bytes <= floor) return;
      pending = new Promise((done) => defer(done))
        .then(start)
        .then(
          (fresh) => {
            current = fresh;
            floor = fresh.memory();
            replaced++;
            failure = null;
          },
          (error) => {
            failure = error;
          },
        )
        .finally(() => {
          pending = null;
        });
    },
  };
}
