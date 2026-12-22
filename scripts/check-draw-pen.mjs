import assert from "node:assert/strict";
import { resolve } from "node:path";
import { launch, options } from "./browser-engine.mjs";
import { openDraw } from "./draw-page.mjs";
import { serveDist } from "./serve-dist.mjs";

// What the paper makes of pointers (web/recognize/pen.mjs; docs/adr/0020-recognition.md, 段階 3) that the mouse of a check
// cannot make: a pen, the hand that lies beside it, a button that is let go unseen, and points that the browser
// gives together. The events are made in the page, so they are the same in every browser; that a browser makes
// such events of a real pen is not checked here. scripts/check-draw-care.mjs has the real touches of Chromium.
// Usage: node scripts/check-draw-pen.mjs [DIST] [ENGINE]   (browser-engine.mjs; scripts/check-browser.sh runs it)
const { engine, ...given } = options();
const { origin, close: closeServer } = await serveDist(resolve(given.dist));
const browser = await launch(engine);

try {
  const at = await openDraw({ browser, engine, origin });
  const { page } = at;
  await at.show();
  // send makes pointer events on the paper, in one go: [type, x, y, more], x and y in the units of the paper.
  // more has pointerId, pointerType, button and buttons; together is the earlier points of the same event, and
  // scroll moves the page after the event.
  const send = (...events) => page.evaluate((list) => {
    const paper = document.querySelector("#draw-paper");
    const make = (type, x, y, more) => {
      const b = paper.getBoundingClientRect();
      const up = type !== "pointerdown" && type !== "pointermove";
      return new PointerEvent(type, {
        bubbles: true, cancelable: true, isPrimary: true, pointerId: 50, pointerType: "mouse", button: type === "pointermove" ? -1 : 0, buttons: up ? 0 : 1,
        clientX: b.x + (x / 1000) * b.width, clientY: b.y + (y / 1000) * b.height, ...more,
      });
    };
    for (const [type, x, y, { together, scroll, ...more } = {}] of list) {
      const event = make(type, x, y, more);
      const all = together ? [...together.map(([p, q]) => make(type, p, q, more)), event] : [];
      Object.defineProperty(event, "getCoalescedEvents", { value: () => all });
      paper.dispatchEvent(event);
      if (scroll) window.scrollBy({ top: scroll, behavior: "instant" });
    }
  }, events);
  // drawn gives the strokes on the paper as whole numbers and takes them away.
  const drawn = async () => {
    const paths = (await at.paths()).map((d) => [...d.matchAll(/[ML]([\d.]+) ([\d.]+)/g)].map(([, x, y]) => [Math.round(x), Math.round(y)]));
    while (await page.isEnabled("#draw-undo")) await page.click("#draw-undo");
    await at.show();
    return paths;
  };
  const [down, move, up, cancel] = ["pointerdown", "pointermove", "pointerup", "pointercancel"];

  await send([down, 100, 100], [move, 200, 100, { together: [[130, 140], [160, 90]] }], [up, 260, 120]);
  assert.deepEqual(await drawn(), [[[100, 100], [130, 140], [160, 90], [200, 100], [260, 120]]], "every point, also those given together and that of the end");

  // The page moves in the middle of a stroke: the point is where the paper is then.
  const y0 = (await at.box()).y;
  await send([down, 100, 500, { scroll: -40 }], [move, 200, 500], [up, 200, 500]);
  assert.ok(Math.abs((await at.box()).y - y0 - 40) < 1, `the page went from ${y0} to ${(await at.box()).y}`);
  assert.deepEqual(await drawn(), [[[100, 500], [200, 500]]], "after a scroll");

  // The button is let go where the page does not see it, or while the right one is held.
  for (const buttons of [0, 2]) {
    await send([down, 100, 100], [move, 200, 100], [move, 300, 100, { buttons }], [move, 400, 100, { buttons }]);
    assert.deepEqual(await drawn(), [[[100, 100], [200, 100]]], `buttons ${buttons}`);
  }
  await send([down, 100, 100], [move, 200, 100, { buttons: 3 }], [up, 300, 100]);
  assert.deepEqual(await drawn(), [[[100, 100], [200, 100], [300, 100]]], "the right button beside the left one");

  // One pointer at a time: what another one does is nothing, also when it is lifted or taken away.
  const [pen, hand, finger] = [{ pointerType: "pen", pointerId: 60 }, { pointerType: "touch", pointerId: 70 }, { pointerType: "touch", pointerId: 71 }];
  for (const [first, second] of [[pen, hand], [hand, finger], [pen, { ...pen, pointerId: 61 }]]) {
    await send([down, 100, 100, first], [down, 700, 700, second], [move, 720, 700, second], [up, 720, 700, second], [cancel, 720, 700, second], [move, 200, 100, first], [up, 200, 100, first]);
    assert.deepEqual([await at.status(), await drawn()], ["", [[[100, 100], [200, 100]]]], `${first.pointerType}, then ${second.pointerType}`);
  }

  // But a hand that was put down before the pen gives way to it, and leaves nothing.
  await send([down, 700, 700, hand], [move, 720, 710, hand], [down, 100, 100, pen], [move, 730, 700, hand], [move, 200, 100, pen]);
  assert.equal(await page.locator("#draw-canvas path").count(), 1, "only the line of the pen is shown");
  await send([up, 200, 100, pen], [move, 740, 700, hand], [down, 300, 300, pen], [move, 400, 300, pen], [up, 400, 300, pen], [up, 740, 700, hand]);
  assert.deepEqual([await at.status(), await drawn()], ["", [[[100, 100], [200, 100]], [[300, 300], [400, 300]]]], "the hand, then the pen");

  assert.deepEqual(at.seen.failures, []);
  console.log(JSON.stringify({ drawPen: "ok", dist: given.dist, [engine]: browser.version() }));
} finally {
  await browser.close();
  closeServer();
}
