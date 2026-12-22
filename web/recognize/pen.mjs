// Drawing on the paper with a pen, a finger or a mouse (ADR 0020, 段階 3, 試案): the pointer events of one
// pointer at a time become strokes (strokes.mjs). The paper is an HTML element, whose box gives the units.
import { SIZE } from "./strokes.mjs";

// attachPen wires paper. on has open() (whether the paper takes strokes now), began(), drew() for every move,
// ended() when a stroke is kept, cancelled() when the system took the pointer away, and full() when there is no
// room for more.
export function attachPen(paper, strokes, on) {
  let active = null; // the pointer that draws
  let byTouch = false; // it is a finger, or the hand

  const place = (event) => {
    const box = paper.getBoundingClientRect(); // of now: the page may have moved
    return [((event.clientX - box.left) / box.width) * SIZE, ((event.clientY - box.top) / box.height) * SIZE];
  };

  function finish(keep) {
    active = null;
    if (keep) strokes.end();
    else strokes.cancel();
    (keep ? on.ended : on.cancelled)();
  }

  // draw goes on to where event is. When there is no room for the point, the stroke ends there.
  function draw(event) {
    const fits = strokes.extend(...place(event));
    if (!fits) {
      finish(true);
      on.full();
    }
    return fits;
  }

  paper.addEventListener("pointerdown", (event) => {
    if (!on.open()) return;
    event.preventDefault(); // no selection of text, and the focus stays where it is
    // A second finger, or the hand beside the pen, draws nothing; neither does the right button.
    if (event.button !== 0) return;
    if (active !== null) {
      if (event.pointerType !== "pen" || !byTouch) return;
      // The hand was put down before the pen: its line goes and the pen draws.
      strokes.cancel();
      active = null;
    }
    if (!strokes.begin(...place(event))) return on.full();
    active = event.pointerId;
    byTouch = event.pointerType === "touch";
    try {
      paper.setPointerCapture(active); // the stroke goes on when the pointer leaves the paper
    } catch {
      // The pointer is gone already.
    }
    on.began();
  });
  paper.addEventListener("pointermove", (event) => {
    if (event.pointerId !== active) return;
    // The button was let go where the page did not see it, or while another button is held, which is no pointerup.
    if (!(event.buttons & 1)) return finish(true);
    const all = event.getCoalescedEvents?.() ?? [];
    for (const e of all.length ? all : [event]) if (!draw(e)) return;
    on.drew();
  });
  paper.addEventListener("pointerup", (event) => {
    if (event.pointerId === active && draw(event)) finish(true);
  });
  paper.addEventListener("pointercancel", (event) => event.pointerId === active && finish(false));
  // Comes after pointerup and pointercancel too, when nothing is left to do.
  paper.addEventListener("lostpointercapture", (event) => event.pointerId === active && finish(true));
  // Without this Chromium takes a quick stroke of a finger for a fling, and the next tap, on a button, for the one
  // that stops it: the button is not pressed.
  paper.addEventListener("touchstart", (event) => on.open() && event.cancelable && event.preventDefault(), { passive: false });
  // A long press with a finger opens no menu over the drawing.
  paper.addEventListener("contextmenu", (event) => on.open() && event.preventDefault());
}
