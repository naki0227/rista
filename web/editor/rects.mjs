// The editing operations of the rectangles of STRUCTs (docs/adr/0017-spatial-editor.md, 試案 2026-12-11).
// As in ops.mjs, each takes a diagram and returns a new one, or throws EditError and leaves it as it was;
// every result passes the structure check of structure.mjs (the rules of spatial.Structure). A rectangle
// is {id, label, corners: [4 points clockwise from the top-left], fields: [{id, x, y, text}]}; its fields
// are read from the top down (rectFields).
//
// - setRectLabel and setFieldText change texts only; the structure stays the same.
// - addField puts a new field below the last one. The rectangle grows by one line, half up and half down,
//   so its centre, and with it its place in the reading order of its circle, stays; the fields keep their
//   place in it. The grown rectangle must keep the margin (SAFETY) inside its circle and from the others.
// - removeField is its inverse: the rectangle shrinks by one line and closes the gap; where that would
//   change the order (fields drawn unevenly by hand), only the field goes. The last field cannot go: a
//   STRUCT needs one (Rect.source), and removing the rectangle with it would surprise; removeRect does that.
// - moveField swaps the places of a field and the one above (-1) or below (1): the order changes by that
//   swap alone, and the gaps stay as they were.
// - addRect draws an upright rectangle with the proportions of web/layout.mjs in the circle, like addChild;
//   moveRect, resizeRect and removeRect move, scale (about its centre) and remove one rectangle.
// No DOM.
import { rectCircle, rectFields, relation, transform } from "../geometry.mjs";
import { box, placeBox } from "../layout.mjs";
import { EditError, sameStructure, shapes, structure } from "./structure.mjs";
import { SAFETY, at, checkText, circleOf, commit, degrees, fresh, nextCircleID, roomAt, round, roundRect, taken, tooClose } from "./ops.mjs";

const rectsOf = (d) => d.rects ?? [];

function rectOf(d, id) {
  const rect = rectsOf(d).find((r) => r.id === id);
  if (!rect) throw new EditError(`no rectangle ${id}`);
  return rect;
}

function fieldOf(d, id) {
  for (const rect of rectsOf(d)) {
    const field = rect.fields.find((f) => f.id === id);
    if (field) return { rect, field };
  }
  throw new EditError(`no field ${id}`);
}

// orderOf is the IDs of the fields of rect from the top down.
function orderOf(rect) {
  const read = rectFields(rect);
  if (!read.order) throw new EditError(`segment ${read.id} ${read.problem}`);
  return read.order;
}

// frame is the rectangle in its own axes, as in rect.go: from corner 0, across to corner 1, down to 3.
function frame(rect) {
  const [o, b, , d] = rect.corners;
  const width = Math.hypot(b.x - o.x, b.y - o.y);
  const height = Math.hypot(d.x - o.x, d.y - o.y);
  return { width, height, across: { x: (b.x - o.x) / width, y: (b.y - o.y) / width }, down: { x: (d.x - o.x) / height, y: (d.y - o.y) / height } };
}

// local is how far across and down from corner 0 the point p is.
function local(rect, f, p) {
  const o = rect.corners[0];
  return { a: (p.x - o.x) * f.across.x + (p.y - o.y) * f.across.y, h: (p.x - o.x) * f.down.x + (p.y - o.y) * f.down.y };
}

// shift moves p by k along the unit vector v, rounded.
const shift = (p, v, k) => ({ ...p, x: round(p.x + v.x * k), y: round(p.y + v.y * k) });

// settle checks the result: clear, with the same structure as before but for the order of the fields of
// rectangle id, which must be want.
function settle(before, after, id, want) {
  const s = structure(after);
  const b = structure(before);
  b.order.set(id, want);
  if (!sameStructure(b, s)) throw new EditError(`this would change the program around rectangle ${id}`);
  return after;
}

// roomFor refuses a rectangle whose circle, grown by SAFETY, is not apart from every other shape but the
// circles that hold it.
function roomFor(after, rect, what) {
  const own = rectCircle(rect);
  const grown = { ...own, radius: own.radius * SAFETY };
  for (const o of shapes(after)) {
    if (o.id === rect.id) continue;
    const r = relation(o, grown);
    if (r !== "apart" && (r !== "contains" || o.rect)) throw new EditError(`${what}: ${tooClose(o).message}`);
  }
}

export function setRectLabel(d, id, label) {
  const after = structuredClone(d);
  rectOf(after, id).label = checkText(label);
  return commit(d, after, "all");
}

export function setFieldText(d, id, text) {
  const after = structuredClone(d);
  fieldOf(after, id).field.text = checkText(text);
  return commit(d, after, "all");
}

// half is half a line of a rectangle of height with n fields (the label takes a line too), rounded, so
// that addField and removeField undo each other on an upright rectangle.
const half = (height, n) => Math.max(0.01, round(height / (n + 1) / 2));

// addField writes text as a new field below the last field of rectangle id.
export function addField(d, id, text) {
  checkText(text);
  const after = structuredClone(d);
  const rect = rectOf(after, id);
  const order = orderOf(rect);
  const f = frame(rect);
  const k = half(f.height, rect.fields.length);
  const last = rect.fields.find((x) => x.id === order.at(-1));
  const place = last ? local(rect, f, last) : { a: f.width * 0.1, h: f.height - k };
  rect.corners = rect.corners.map((p, i) => shift(p, f.down, i < 2 ? -k : k));
  rect.fields = rect.fields.map((x) => shift(x, f.down, -k));
  const fid = fresh(taken(after), `${rect.id}-`);
  const o = rect.corners[0];
  const down = place.h + 2 * k;
  rect.fields.push({ id: fid, x: round(o.x + f.across.x * place.a + f.down.x * down), y: round(o.y + f.across.y * place.a + f.down.y * down), text });
  roomFor(after, rect, `no room for another field in rectangle ${id}; make its circle larger or move it`);
  return settle(d, after, id, [...order, fid]);
}

// removeField removes field id; the last field of a rectangle cannot go.
export function removeField(d, id) {
  const plain = structuredClone(d);
  const { rect, field } = fieldOf(plain, id);
  if (rect.fields.length === 1) throw new EditError(`a STRUCT needs at least one field: remove rectangle ${rect.id} instead`);
  const want = orderOf(rect).filter((x) => x !== id);
  const f = frame(rect);
  const k = half(f.height, rect.fields.length);
  const cut = local(rect, f, field).h;
  rect.fields = rect.fields.filter((x) => x !== field);
  const tidy = structuredClone(plain);
  const r = rectOf(tidy, rect.id);
  r.corners = r.corners.map((p, i) => shift(p, f.down, i < 2 ? k : -k));
  r.fields = r.fields.map((x) => shift(x, f.down, local(rect, f, x).h > cut ? -k : k));
  // Closing the gap must keep every field inside the smaller outline; on an unevenly spaced
  // rectangle it may not, and then the field alone goes.
  const g = frame(r);
  if (r.fields.some((x) => !(local(r, g, x).h >= -0.01 && local(r, g, x).h <= g.height + 0.01))) return settle(d, plain, rect.id, want);
  try {
    return settle(d, tidy, rect.id, want);
  } catch (error) {
    if (!(error instanceof EditError)) throw error;
    return settle(d, plain, rect.id, want);
  }
}

// moveField swaps field id with the field above it (step -1) or below it (step 1).
export function moveField(d, id, step) {
  if (step !== -1 && step !== 1) throw new EditError("a field moves one place: up (-1) or down (1)");
  const after = structuredClone(d);
  const { rect, field } = fieldOf(after, id);
  const want = orderOf(rect);
  const i = want.indexOf(id);
  const j = i + step;
  if (j < 0 || j >= want.length) throw new EditError(`field ${id} is already the ${step < 0 ? "first" : "last"} of rectangle ${rect.id}`);
  const other = rect.fields.find((x) => x.id === want[j]);
  [field.x, field.y, other.x, other.y] = [other.x, other.y, field.x, field.y];
  [want[i], want[j]] = [want[j], want[i]];
  return settle(d, after, rect.id, want);
}

// addRect draws the rectangle of a STRUCT (label, and fields from the top down) inside circle parentID,
// its centre halfway to the circumference at deg, and radius half its diagonal.
export function addRect(d, parentID, deg, radius, label, fields) {
  if (!(Number.isFinite(radius) && radius > 0)) throw new EditError("the radius must be a positive number");
  if (!Array.isArray(fields) || fields.length === 0) throw new EditError("a STRUCT needs at least one field");
  checkText(label);
  fields.forEach(checkText);
  const after = structuredClone(d);
  const p = circleOf(after, parentID);
  const center = at(p, degrees(deg), p.radius / 2);
  const sized = box({ label, fields });
  const id = nextCircleID(after);
  const { depth, ...drawn } = placeBox(sized, center, id, 0);
  const names = taken(after).add(id);
  for (const field of drawn.fields) names.add((field.id = fresh(names, `${id}-`)));
  const rect = roundRect(transform({ circles: [], rects: [drawn] }, { scale: radius / sized.radius, about: center }).rects[0]);
  const grown = { ...rectCircle(rect), radius: rectCircle(rect).radius * SAFETY };
  if (relation(p, grown) !== "contains") throw new EditError(`a rectangle of radius ${round(radius)} does not fit in circle ${p.id} there`);
  roomFor(after, rect, "no room for the rectangle there");
  (after.rects ??= []).push(rect);
  const placed = structure(after);
  if (placed.parent.get(id) !== p.id) throw new EditError(`the new rectangle would not be in circle ${p.id}`);
  roomAt(after, p, id, rectCircle(rect).center);
  return commit(d, after);
}

// moving applies how (transform's options) to rectangle id in a copy of d.
function moving(d, id, how) {
  const after = structuredClone(d);
  const rect = rectOf(after, id);
  after.rects = after.rects.map((r) => (r === rect ? roundRect(transform({ circles: [], rects: [r] }, how).rects[0]) : r));
  return after;
}

// moveRect moves rectangle id by (dx, dy); it stays in the same circle, its place in the order may change.
export function moveRect(d, id, dx, dy) {
  if (!Number.isFinite(dx) || !Number.isFinite(dy)) throw new EditError("the move must be finite");
  return commit(d, moving(d, id, { dx, dy }), "parents");
}

// resizeRect scales rectangle id about its centre; the program must stay the same.
export function resizeRect(d, id, factor) {
  if (!(Number.isFinite(factor) && factor > 0)) throw new EditError("the factor must be a positive number");
  return commit(d, moving(d, id, { scale: factor, about: rectCircle(rectOf(d, id)).center }), "all");
}

export function removeRect(d, id) {
  rectOf(d, id);
  return commit(d, { ...structuredClone(d), rects: structuredClone(d.rects.filter((r) => r.id !== id)) });
}

// freshField is the text of a new field that no field of the rectangle uses yet: x Int, else x2 Int, x3 Int, ...
export function freshField(rect) {
  const used = new Set(rect.fields.map((f) => f.text.trim().split(/\s+/)[0]));
  let name = "x";
  for (let i = 2; used.has(name); i++) name = `x${i}`;
  return `${name} Int`;
}
