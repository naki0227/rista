import assert from "node:assert/strict";

// Tests of web/recycle.mjs in Node, without the WASM (run by scripts/check-page.mjs). The
// instances are stand-ins whose memory the test sets; defer is in the test's hands, so it decides
// when a fresh instance starts being made.
import { RECYCLE_BYTES, recycler } from "../web/recycle.mjs";

const MB = 1 << 20;
assert.equal(RECYCLE_BYTES, 32 * MB);

function setup({ limit, firstBytes = 8 * MB, freshBytes = 8 * MB, fail = false } = {}) {
  let made = 0;
  const queued = [];
  const instance = (name, bytes) => ({ name, bytes, memory() { return this.bytes; } });
  const start = async () => {
    made++;
    if (fail) throw new Error("no memory");
    return instance(`fresh${made}`, freshBytes);
  };
  const first = instance("first", firstBytes);
  const r = recycler(first, start, { limit, defer: (f) => queued.push(f) });
  const release = async () => {
    queued.splice(0).forEach((f) => f());
    await r.settled();
  };
  return { r, first, release, made: () => made, queued };
}

// At or under the limit: nothing happens.
{
  const { r, first, queued } = setup();
  first.bytes = RECYCLE_BYTES;
  r.after();
  assert.equal(queued.length, 0);
  assert.equal(r.current, first);
}
// Over the limit: calls go to the old instance until the fresh one is ready; one at a time.
{
  const { r, first, release, made, queued } = setup();
  first.bytes = 64 * MB;
  r.after();
  assert.equal(r.current, first, "the old instance until the fresh one is ready");
  assert.equal(queued.length, 1);
  r.after();
  r.after();
  assert.equal(queued.length, 1, "one fresh instance at a time");
  assert.equal(made(), 0, "made only once the deferred call runs");
  await release();
  assert.equal(made(), 1);
  assert.equal(r.current.name, "fresh1");
  assert.equal(r.replaced, 1);
  assert.equal(r.failure, null);
  r.after();
  assert.equal(queued.length, 0, "a fresh instance under the limit stays");
  // The fresh instance grows in turn and is replaced in turn.
  r.current.bytes = 128 * MB;
  r.after();
  await release();
  assert.equal(r.current.name, "fresh2");
  assert.equal(r.replaced, 2);
}
// A failure keeps the old instance and says why; the next call over the limit tries again.
{
  const { r, first, release, made } = setup({ fail: true });
  first.bytes = 64 * MB;
  r.after();
  await release();
  assert.equal(r.current, first);
  assert.equal(r.replaced, 0);
  assert.equal(r.failure.message, "no memory");
  r.after();
  await release();
  assert.equal(made(), 2);
}
// The limit can be set; an instance that was over it when made is replaced only once it grows.
{
  const { r, release, queued } = setup({ limit: 4 * MB, firstBytes: 8 * MB, freshBytes: 8 * MB });
  r.after();
  assert.equal(queued.length, 0, "not replaced for its size when made");
  r.current.bytes = 16 * MB;
  r.after();
  await release();
  assert.equal(r.current.name, "fresh1");
  r.after();
  assert.equal(queued.length, 0, "the fresh instance, as large as a fresh one, stays");
}
// The default defer is a timer: the fresh instance is made after the current task.
{
  let made = 0;
  let bytes = 8 * MB;
  const first = { memory: () => bytes };
  const r = recycler(first, async () => {
    made++;
    return { memory: () => 8 * MB };
  });
  bytes = 64 * MB;
  r.after();
  await Promise.resolve();
  assert.equal(made, 0, "not in the same task");
  await r.settled();
  assert.equal(made, 1);
}
