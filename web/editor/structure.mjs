// The structure of a magic circle that the geometry gives (docs/adr/0017-spatial-editor.md, 決定 1, 7):
// which circle each circle is inside and the reading order of each circle's statements and child
// circles. The editor compares it before and after an operation, so that a move or a turn that would
// change the program is refused. It applies the rules of internal/spatial (web/geometry.mjs); the
// margins of what the editor places itself are checked in ops.mjs. No DOM.
import { MIN_GAP_DEG, TOLERANCE, clockwiseDeg, parents, rectCircle, rectFields, rectProblem, relation } from "../geometry.mjs";

// EditError is an operation that the editor refuses; the diagram is unchanged. For a refusal by a
// measure, detail says how far the value was: {measure: "angle" (degrees) or "distance" (units of the
// drawing), value, limit, bound}, where bound "min" says that value must be at least limit (an angle, the
// distance of a child from its parent's centre) and "max" that it may be at most limit (how far an anchor
// or the start marker is off the circumference). The page words the fix (ADR 0017, 段階 6).
export class EditError extends Error {
  constructor(message, detail = null) {
    super(message);
    this.name = "EditError";
    this.detail = detail;
  }
}

// Both are rounded to 0.01, the value away from the limit and the limit toward the allowed side, so
// that the shown value never seems to meet the shown limit (review, 2026-12-09). The 1e-9 keeps a limit
// such as 0.15 × 100 = 15.000000000000002 at 15.
export const measured = (measure, value, limit, bound = "min") => ({
  measure,
  bound,
  limit: (bound === "min" ? Math.ceil(limit * 100 - 1e-9) : Math.floor(limit * 100 + 1e-9)) / 100,
  value: (bound === "min" ? Math.floor : Math.ceil)(value * 100) / 100,
});

const distance = (p, q) => Math.hypot(p.x - q.x, p.y - q.y);

// shapes is the circles of a diagram followed by the circle around each of its rectangles (rectCircle:
// {id, center, radius, rect}), which places the rectangle among the circles as internal/spatial does.
export const shapes = (diagram) => [...diagram.circles, ...(diagram.rects ?? []).map(rectCircle)];

// structure returns {parent: Map id -> parent id or null, order: Map id -> [item ids]} of a diagram
// ({circles, rects?}) whose geometry is clear, or throws EditError naming the first problem: circles that
// touch or cross, an anchor off its circle, a child at its parent's centre, or two items (or an item and
// the start marker) closer than MIN_GAP_DEG, and what checkShapes refuses. A rectangle of a STRUCT
// (spatial.Structure) is placed by the circle around it: it stands in its parent's order, its fields are
// read from the top down (order of the rectangle), it holds no circle, and it is never outermost. A
// drawing that is not yet a whole program is clear all the same (ADR 0017, 決定 2): no circle, more than
// one outermost circle, an empty circle or rectangle, or statements that do not lower (an IF without its
// circle). The page reports those when it runs.
export function structure(diagram) {
  const circles = diagram.circles;
  if (diagram.rects !== undefined && !Array.isArray(diagram.rects)) throw new EditError("rects must be an array");
  checkShapes(circles, diagram.rects ?? []);
  const all = shapes(diagram);
  for (let i = 0; i < all.length; i++) {
    for (let j = i + 1; j < all.length; j++) {
      if (relation(all[i], all[j]) === "ambiguous") {
        throw new EditError(`circles ${all[i].id} and ${all[j].id} touch or cross`);
      }
    }
  }
  const of = parents(all);
  const parent = new Map();
  const order = new Map();
  const children = new Map(all.map((c) => [c, []]));
  for (const c of all) {
    const p = of.get(c);
    if (!p && c.rect) throw new EditError(`rectangle ${c.id}: the outermost shape must be a circle; draw the rectangle of a STRUCT inside it`);
    if (p?.rect) throw new EditError(`circle ${c.id} is inside rectangle ${p.id}; a rectangle holds only the fields of its STRUCT`);
    parent.set(c.id, p ? p.id : null);
    if (p) children.get(p).push(c);
  }
  for (const c of all) {
    if (c.rect) {
      const fields = rectFields(c.rect);
      if (!fields.order) throw new EditError(`segment ${fields.id} ${fields.problem}`);
      order.set(c.id, fields.order);
      continue;
    }
    const items = [];
    for (const s of c.segments ?? []) {
      const off = Math.abs(distance(c.center, s) - c.radius);
      if (off > TOLERANCE * c.radius) {
        throw new EditError(`segment ${s.id} is not on the circumference of circle ${c.id}`, measured("distance", off, TOLERANCE * c.radius, "max"));
      }
      items.push({ id: s.id, angle: clockwiseDeg(c.center, c.start, s) });
    }
    for (const ch of children.get(c)) {
      const what = ch.rect ? "rectangle" : "circle";
      if (distance(c.center, ch.center) < TOLERANCE * c.radius) {
        throw new EditError(`${what} ${ch.id} is too close to the centre of circle ${c.id}`, measured("distance", distance(c.center, ch.center), TOLERANCE * c.radius));
      }
      items.push({ id: ch.id, angle: clockwiseDeg(c.center, c.start, ch.center) });
    }
    items.sort((a, b) => a.angle - b.angle);
    const gap = MIN_GAP_DEG;
    items.forEach((it, k) => {
      if (it.angle < gap || it.angle > 360 - gap) {
        throw new EditError(`${it.id} is too close to the start marker of circle ${c.id}`, measured("angle", Math.min(it.angle, 360 - it.angle), gap));
      }
      const diff = k > 0 ? it.angle - items[k - 1].angle : Infinity;
      if (diff < gap) throw new EditError(`${it.id} is too close to ${items[k - 1].id}`, measured("angle", diff, gap));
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

// checkShapes refuses what internal/spatial refuses about a circle, a rectangle or an anchor by itself: an ID that is
// not 1-64 of A-Z a-z 0-9 - _ or is used twice (circles and segments share the names), a coordinate that
// is not finite or not below MAX_COORD in size, a radius that is not positive, a start marker off the
// circumference, more than MAX_CIRCLES circles (with the rectangles) or MAX_SEGMENTS segments (with the
// fields), a rectangle whose corners are not those of a rectangle clockwise (rectProblem), and a circle,
// segments, segment, rectangle, corners, fields, label or text of the wrong JSON type.
function checkShapes(circles, rects) {
  if (circles.length > MAX_CIRCLES) throw new EditError(`more than ${MAX_CIRCLES} circles`);
  if (circles.length + rects.length > MAX_CIRCLES) throw new EditError(`more than ${MAX_CIRCLES} circles and rectangles`);
  const names = new Set();
  const name = (id, what) => {
    if (typeof id !== "string" || !ID.test(id)) throw new EditError(`${what} IDs must be 1-64 characters of A-Z, a-z, 0-9, '-' or '_'`);
    if (names.has(id)) throw new EditError(`duplicate ID ${id}`);
    names.add(id);
  };
  const inRange = (...vs) => vs.every((v) => Number.isFinite(v) && Math.abs(v) < MAX_COORD);
  let segments = 0;
  const object = (v) => v !== null && typeof v === "object" && !Array.isArray(v);
  for (const c of circles) {
    // The shapes of JSON that the page may read (review, 2026-12-09): anything else threw a TypeError.
    if (!object(c)) throw new EditError("each circle must be an object");
    if (c.segments !== undefined && !Array.isArray(c.segments)) throw new EditError(`circle ${c.id}: segments must be an array`);
    if (c.label !== undefined && typeof c.label !== "string") throw new EditError(`circle ${c.id}: the label must be a string`);
    for (const s of c.segments ?? []) {
      if (!object(s) || typeof s.text !== "string") throw new EditError(`circle ${c.id}: each segment must be an object with a text`);
    }
    name(c.id, "circle");
    if (!inRange(c.center?.x, c.center?.y, c.radius, c.start?.x, c.start?.y) || !(c.radius > 0)) {
      throw new EditError(`circle ${c.id}: centre, radius and start marker must be finite and the radius positive`);
    }
    const off = Math.abs(distance(c.center, c.start) - c.radius);
    if (off > TOLERANCE * c.radius) {
      throw new EditError(`circle ${c.id}: the start marker is not on the circumference`, measured("distance", off, TOLERANCE * c.radius, "max"));
    }
    for (const s of c.segments ?? []) {
      name(s.id, "segment");
      if (!inRange(s.x, s.y)) throw new EditError(`segment ${s.id}: the anchor must be finite`);
    }
    if ((segments += (c.segments ?? []).length) > MAX_SEGMENTS) throw new EditError(`more than ${MAX_SEGMENTS} segments`);
  }
  for (const r of rects) {
    if (!object(r)) throw new EditError("each rectangle must be an object");
    if (typeof r.label !== "string") throw new EditError(`rectangle ${r.id}: the label must be a string`);
    if (!Array.isArray(r.corners) || r.corners.length !== 4 || !r.corners.every(object)) throw new EditError(`rectangle ${r.id}: corners must be an array of 4 points`);
    if (!Array.isArray(r.fields)) throw new EditError(`rectangle ${r.id}: fields must be an array`);
    for (const f of r.fields) {
      if (!object(f) || typeof f.text !== "string") throw new EditError(`rectangle ${r.id}: each field must be an object with a text`);
    }
    name(r.id, "rectangle");
    if (!r.corners.every((p) => inRange(p.x, p.y))) throw new EditError(`rectangle ${r.id}: corners must be finite`);
    const problem = rectProblem(r);
    if (problem) throw new EditError(`rectangle ${r.id}: ${problem}`);
    for (const f of r.fields) {
      name(f.id, "segment");
      if (!inRange(f.x, f.y)) throw new EditError(`segment ${f.id}: the anchor must be finite`);
    }
    if ((segments += r.fields.length) > MAX_SEGMENTS) throw new EditError(`more than ${MAX_SEGMENTS} segments`);
  }
}
