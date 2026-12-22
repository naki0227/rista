import { createRequire } from "node:module";

// The browser of the browser checks (scripts/check-browser.sh). ENGINE is chromium (default), firefox or
// webkit, of the Playwright pinned in tools/e2e. Playwright's WebKit is a build of the engine of Safari,
// not Safari itself: what it checks is not a check of Safari on macOS or iOS.
// An engine that is not installed is an error of launch, never a skip.
export const ENGINES = ["chromium", "firefox", "webkit"];

// options reads the arguments of a check: [DIST] [ENGINE] [touch].
export function options(argv = process.argv.slice(2)) {
  const [dist = "dist", engine = "chromium", input = "mouse"] = argv;
  if (!ENGINES.includes(engine)) throw new Error(`unknown browser ${engine}: ${ENGINES.join(", ")}`);
  if (!["mouse", "touch"].includes(input)) throw new Error(`unknown input ${input}: mouse, touch`);
  return { dist, engine, touch: input === "touch" };
}

// launch starts engine. gc makes window.gc for the checks that a replaced WASM memory is freed: only
// Chromium has the switch, so those checks ask hasGC and the others do not see whether it is freed.
export function launch(engine, { gc = false } = {}) {
  const playwright = createRequire(import.meta.url)("playwright");
  return playwright[engine].launch(gc && engine === "chromium" ? { args: ["--js-flags=--expose-gc"] } : {});
}
export const hasGC = (engine) => engine === "chromium";

// openPage makes a page. With touch its context has a touch screen, and page.click taps, so that a check
// written with clicks runs with a finger; page.pointAt(x, y) is a click or a tap at a point of the window.
export async function openPage(browser, { touch = false, ...context } = {}) {
  const page = await browser.newPage({ ...context, hasTouch: touch });
  if (touch) page.click = (selector) => page.tap(selector);
  page.pointAt = (x, y) => (touch ? page.touchscreen.tap(x, y) : page.mouse.click(x, y));
  return page;
}

// toMiddle brings the drawing svg to the middle of the window. It scrolls by the box of the drawing: in WebKit
// scrollIntoView of an svg can leave it below the window (CI, 2026-12-22).
export const toMiddle = (page, svg) => page.$eval(svg, (el) => {
  const box = (el.ownerSVGElement ?? el).getBoundingClientRect();
  scrollBy({ top: box.y + box.height / 2 - innerHeight / 2, behavior: "instant" });
});

// clickText clicks or taps the middle of a text of a drawing: of its own box, or for a statement along a ring
// (g.text of web/circle.mjs) of the arc under its letters. The point goes through the drawing's matrix and is not
// Playwright's box of the element: in WebKit that box was 110 to 450 px
// from the text, while the browser's own box and hit test were right, so page.click missed it (CI, 2026-12-22). The browser must find the text at that point, or the click is not made and the
// error says what is there and which boxes the browser and Playwright give.
export async function clickText(page, selector) {
  await toMiddle(page, selector);
  const seen = await page.$eval(selector, (el) => {
    const arc = el.querySelector(":scope > .hit");
    const b = el.getBBox();
    const middle = arc ? arc.getPointAtLength(arc.getTotalLength() / 2) : { x: b.x + b.width / 2, y: b.y + b.height / 2 };
    const p = new DOMPoint(middle.x, middle.y).matrixTransform(el.getScreenCTM());
    const name = (n) => (n ? `${n.localName}.${n.getAttribute("class") ?? ""}#${n.getAttribute("data-id") ?? n.id}` : "nothing");
    const at = (dx, dy) => name(document.elementFromPoint(p.x + dx, p.y + dy));
    const around = {};
    for (const dy of [-24, -16, -8, -4, 0, 4, 8, 16, 24]) around[dy] = [-16, 0, 16].map((dx) => at(dx, dy));
    const hit = document.elementFromPoint(p.x, p.y);
    return { x: p.x, y: p.y, hit: hit === el || (arc !== null && hit === arc), box: [b.x, b.y, b.width, b.height], rect: el.getBoundingClientRect().toJSON(), around };
  });
  if (!seen.hit) throw new Error(`${selector} is not at its middle: ${JSON.stringify({ ...seen, playwright: await page.locator(selector).boundingBox() })}`);
  await page.pointAt(seen.x, seen.y);
}

// drag moves from one point of the window to another with the button or, with finger, a finger down.
// Playwright has no touch drag; the finger is Chromium's own protocol, so only Chromium has it.
export async function drag(page, from, to, { steps = 8, finger = false } = {}) {
  if (!finger) {
    await page.mouse.move(from.x, from.y);
    await page.mouse.down();
    await page.mouse.move(to.x, to.y, { steps });
    await page.mouse.up();
    return;
  }
  const session = await page.context().newCDPSession(page);
  const send = (type, touchPoints) => session.send("Input.dispatchTouchEvent", { type, touchPoints });
  await send("touchStart", [from]);
  for (let i = 1; i <= steps; i++) {
    await send("touchMove", [{ x: from.x + ((to.x - from.x) * i) / steps, y: from.y + ((to.y - from.y) * i) / steps }]);
  }
  // The finger rests before it is lifted. Lifted in motion it is a fling to Chromium, which takes the next
  // tap as the one that stops the fling and makes no click of it.
  await page.waitForTimeout(150);
  await send("touchMove", [to]);
  await send("touchEnd", []);
  await session.detach();
}
