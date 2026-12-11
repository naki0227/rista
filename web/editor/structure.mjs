// The structure of a magic circle that the geometry gives (docs/adr/0017-spatial-editor.md, 決定 1, 7):
// which circle each circle is inside and the reading order of each circle's statements and child
// circles. The editor compares it before and after an operation, so that a move or a turn that would
// change the program is refused. It applies the rules of internal/spatial (web/geometry.mjs); the
// margins of what the editor places itself are checked in ops.mjs. No DOM.
import { MIN_GAP_DEG, TOLERANCE, clockwiseDeg, parents, relation } from "../geometry.mjs";

// EditError is an operation that the editor refuses; the diagram is unchanged.
export class EditError extends Error {
  constructor(message) {
    super(message);
    this.name = "EditError";
  }
}

const distance = (p, q) => Math.hypot(p.x - q.x, p.y - q.y);

// structure returns {parent: Map id -> parent id or null, order: Map id -> [item ids]} of a diagram
// ({circles}) whose geometry is clear, or throws EditError naming the first problem: circles that touch
// or cross, an anchor off its circle, a child at its parent's centre, or two items (or an item and the
// start marker) closer than MIN_GAP_DEG, and what checkShapes refuses. A drawing that is not yet a whole
// program is clear all the same (ADR 0017, 決定 2): no circle, more than one outermost circle, an empty
// circle, or statements that do not lower (an IF without its circle). The page reports those when it runs.
export function structure(diagram) {
  const circles = diagram.circles;
  checkShapes(circles);
  for (let i = 0; i < circles.length; i++) {
    for (let j = i + 1; j < circles.length; j++) {
      if (relation(circles[i], circles[j]) === "ambiguous") {
        throw new EditError(`circles ${circles[i].id} and ${circles[j].id} touch or cross`);
      }
    }
  }
  const of = parents(circles);
  const parent = new Map();
  const order = new Map();
  const children = new Map(circles.map((c) => [c, []]));
  for (const c of circles) {
    const p = of.get(c);
    parent.set(c.id, p ? p.id : null);
    if (p) children.get(p).push(c);
  }
  for (const c of circles) {
    const items = [];
    for (const s of c.segments ?? []) {
      if (Math.abs(distance(c.center, s) - c.radius) > TOLERANCE * c.radius) {
        throw new EditError(`segment ${s.id} is not on the circumference of circle ${c.id}`);
      }
      items.push({ id: s.id, angle: clockwiseDeg(c.center, c.start, s) });
    }
    for (const ch of children.get(c)) {
      if (distance(c.center, ch.center) < TOLERANCE * c.radius) {
        throw new EditError(`circle ${ch.id} is too close to the centre of circle ${c.id}`);
      }
      items.push({ id: ch.id, angle: clockwiseDeg(c.center, c.start, ch.center) });
    }
    items.sort((a, b) => a.angle - b.angle);
    const gap = MIN_GAP_DEG;
    items.forEach((it, k) => {
      if (it.angle < gap || it.angle > 360 - gap) throw new EditError(`${it.id} is too close to the start marker of circle ${c.id}`);
      if (k > 0 && it.angle - items[k - 1].angle < gap) throw new EditError(`${it.id} is too close to ${items[k - 1].id}`);
    });
    order.set(c.id, items.map((it) => it.id));
  }
  return { parent, order };
}

// sameStructure reports whether two structures are equal.
export function sameStructure(a, b) {
  const key = (s) => JSON.stringify([[...s.parent].sort(), [...s.order].sort()]);
  return key(a) === key(b);
}

// Limits of internal/spatial (diagram.go) and of a file (ADR 0017, 決定 2).
export const MAX_CIRCLES = 1000;
export const MAX_SEGMENTS = 1000;
export const MAX_COORD = 1e7;
const ID = /^[A-Za-z0-9_-]{1,64}$/;

// checkShapes refuses what internal/spatial refuses about a circle or an anchor by itself: an ID that is
// not 1-64 of A-Z a-z 0-9 - _ or is used twice (circles and segments share the names), a coordinate that
// is not finite or not below MAX_COORD in size, a radius that is not positive, a start marker off the
// circumference, and more than MAX_CIRCLES circles or MAX_SEGMENTS segments.
function checkShapes(circles) {
  if (circles.length > MAX_CIRCLES) throw new EditError(`more than ${MAX_CIRCLES} circles`);
  const names = new Set();
  const name = (id, what) => {
    if (typeof id !== "string" || !ID.test(id)) throw new EditError(`${what} IDs must be 1-64 characters of A-Z, a-z, 0-9, '-' or '_'`);
    if (names.has(id)) throw new EditError(`duplicate ID ${id}`);
    names.add(id);
  };
  const inRange = (...vs) => vs.every((v) => Number.isFinite(v) && Math.abs(v) < MAX_COORD);
  let segments = 0;
  for (const c of circles) {
    name(c.id, "circle");
    if (!inRange(c.center?.x, c.center?.y, c.radius, c.start?.x, c.start?.y) || !(c.radius > 0)) {
      throw new EditError(`circle ${c.id}: centre, radius and start marker must be finite and the radius positive`);
    }
    if (Math.abs(distance(c.center, c.start) - c.radius) > TOLERANCE * c.radius) throw new EditError(`circle ${c.id}: the start marker is not on the circumference`);
    for (const s of c.segments ?? []) {
      name(s.id, "segment");
      if (!inRange(s.x, s.y)) throw new EditError(`segment ${s.id}: the anchor must be finite`);
    }
    if ((segments += (c.segments ?? []).length) > MAX_SEGMENTS) throw new EditError(`more than ${MAX_SEGMENTS} segments`);
  }
}
