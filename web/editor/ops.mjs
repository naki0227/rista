// The editing operations of magic circles (docs/adr/0017-spatial-editor.md, 決定 7, 段階 5). Each takes a
// diagram ({circles: [...]} as web/layout.mjs makes it) and returns a new one, or throws EditError and
// leaves it as it was; nothing is changed in place. After every operation the geometry must be clear
// (structure.mjs), so the editor never keeps a drawing whose reading the page would refuse. What the
// editor places itself keeps a margin: 1.5 × MIN_GAP_DEG between items and SAFETY on the radii, as
// layout does; a move or a resize by the user only has to stay clear. Coordinates are rounded to 0.01;
// the margins are checked on the rounded points. A drawing that is not yet a whole program (no circle,
// several outermost circles, an empty circle) is kept as a draft (ADR 0017, 決定 2; structure.mjs).
// IDs never change; a new one is the largest c<n> + 1, or <circle>-<k> with the largest k + 1. No DOM.
import { MIN_GAP_DEG, clockwiseDeg, parents, relation, transform } from "../geometry.mjs";
import { EditError, measured, sameStructure, structure } from "./structure.mjs";

export { EditError };

export const GAP_MARGIN = 1.5;
export const SAFETY = 1.08; // layout.mjs

const round = (v) => Math.round(v * 100) / 100;
const roundPoint = (p) => ({ ...p, x: round(p.x), y: round(p.y) });

function circleOf(d, id) {
  const c = d.circles.find((c) => c.id === id);
  if (!c) throw new EditError(`no circle ${id}`);
  return c;
}

function segmentOf(d, id) {
  for (const circle of d.circles) {
    const segment = (circle.segments ?? []).find((s) => s.id === id);
    if (segment) return { circle, segment };
  }
  throw new EditError(`no segment ${id}`);
}

function degrees(deg) {
  if (!Number.isFinite(deg)) throw new EditError("the angle must be a finite number");
  return ((deg % 360) + 360) % 360;
}

// at is the point at deg clockwise from the start marker of c, at distance r from its centre.
function at(c, deg, r = c.radius) {
  const a = Math.atan2(c.start.y - c.center.y, c.start.x - c.center.x) + (deg * Math.PI) / 180;
  return { x: round(c.center.x + r * Math.cos(a)), y: round(c.center.y + r * Math.sin(a)) };
}

// checkText refuses what a file may not hold (ADR 0017, 決定 2): control characters, the line and
// paragraph separators, bidirectional controls and the byte order mark.
export function checkText(text) {
  if (typeof text !== "string") throw new EditError("the text must be a string");
  for (const ch of text) {
    const c = ch.codePointAt(0);
    if (c < 0x20 || (c >= 0x7f && c < 0xa0) || c === 0x2028 || c === 0x2029 || c === 0xfeff || c === 0x061c ||
      c === 0x200e || c === 0x200f || (c >= 0x202a && c <= 0x202e) || (c >= 0x2066 && c <= 0x2069)) {
      throw new EditError(`the text may not hold U+${c.toString(16).toUpperCase().padStart(4, "0")}`);
    }
  }
  return text;
}

// commit checks the result: clear, and with the same structure as before when keep is "all", or the
// same parents when keep is "parents".
function commit(before, after, keep) {
  const s = structure(after);
  if (keep) {
    const b = structure(before);
    const same = keep === "all" ? sameStructure(b, s) : JSON.stringify([...b.parent].sort()) === JSON.stringify([...s.parent].sort());
    if (!same) throw new EditError(keep === "all" ? "this would change the program" : "this would move a circle into or out of another");
  }
  return after;
}

// roomAt refuses a place for the item id of circle c, at point, that is closer than the margin to the
// start marker or to another item of c in after.
function roomAt(after, c, id, point) {
  const deg = clockwiseDeg(c.center, c.start, point); // of the rounded point
  const gap = MIN_GAP_DEG * GAP_MARGIN;
  if (deg < gap || deg > 360 - gap) throw new EditError(`too close to the start marker of circle ${c.id}`, measured("angle", Math.min(deg, 360 - deg), gap));
  const parentOf = parents(after.circles);
  const others = [
    ...(c.segments ?? []).filter((s) => s.id !== id).map((s) => ({ id: s.id, p: s })),
    ...after.circles.filter((o) => o.id !== id && parentOf.get(o) === c).map((o) => ({ id: o.id, p: o.center })),
  ];
  for (const o of others) {
    const diff = Math.abs(clockwiseDeg(c.center, c.start, o.p) - deg);
    if (Math.min(diff, 360 - diff) < gap) throw new EditError(`too close to ${o.id}`, measured("angle", Math.min(diff, 360 - diff), gap));
  }
}

// taken is every name in d: circles and segments share them (internal/spatial).
const taken = (d) => new Set(d.circles.flatMap((o) => [o.id, ...(o.segments ?? []).map((s) => s.id)]));

// fresh is prefix + the smallest k above the numbers that names of the form prefix<k> use, and above
// any name in use. Numbers too large to count exactly are left out; the loop still skips what is taken.
function fresh(names, prefix) {
  let k = 0;
  for (const id of names) {
    const m = id.startsWith(prefix) ? /^\d{1,9}$/.exec(id.slice(prefix.length)) : null;
    if (m) k = Math.max(k, Number(m[0]));
  }
  while (names.has(`${prefix}${++k}`));
  return `${prefix}${k}`;
}

const nextCircleID = (d) => fresh(taken(d), "c");

const nextSegmentID = (d, c) => fresh(taken(d), `${c.id}-`);

// addSegment writes text on circle circleID at deg clockwise from its start marker.
export function addSegment(d, circleID, deg, text) {
  const after = structuredClone(d);
  const c = circleOf(after, circleID);
  const id = nextSegmentID(after, c);
  deg = degrees(deg);
  const p = at(c, deg);
  (c.segments ??= []).push({ id, ...p, text: checkText(text) });
  roomAt(after, c, id, p);
  return commit(d, after);
}

// moveSegment moves a segment along its circle to deg; its place in the order may change.
export function moveSegment(d, id, deg) {
  const after = structuredClone(d);
  const { circle, segment } = segmentOf(after, id);
  deg = degrees(deg);
  Object.assign(segment, at(circle, deg));
  roomAt(after, circle, id, segment);
  return commit(d, after);
}

export function setText(d, id, text) {
  const after = structuredClone(d);
  segmentOf(after, id).segment.text = checkText(text);
  return commit(d, after, "all");
}

export function removeSegment(d, id) {
  const after = structuredClone(d);
  const { circle } = segmentOf(after, id);
  circle.segments = circle.segments.filter((s) => s.id !== id);
  return commit(d, after);
}

// setLabel writes the signature of a function circle, or makes it a plain block when label is "".
export function setLabel(d, id, label) {
  const after = structuredClone(d);
  const c = circleOf(after, id);
  if (checkText(label) === "") delete c.label;
  else c.label = label;
  return commit(d, after, "all");
}

// addChild draws a circle of radius inside parentID, its centre halfway to the circumference at deg.
export function addChild(d, parentID, deg, radius) {
  if (!(Number.isFinite(radius) && radius > 0)) throw new EditError("the radius must be a positive number");
  const after = structuredClone(d);
  const p = circleOf(after, parentID);
  deg = degrees(deg);
  const center = at(p, deg, p.radius / 2);
  const r = round(radius);
  const c = { id: nextCircleID(after), center, radius: r, start: { x: center.x, y: round(center.y - r) }, segments: [] };
  const grown = { ...c, radius: r * SAFETY };
  if (relation(p, grown) !== "contains") throw new EditError(`circle of radius ${r} does not fit in circle ${p.id} there`);
  for (const o of after.circles) {
    // Apart from every circle but those that hold it: p and the circles around p.
    const r = relation(o, grown);
    if (r !== "apart" && r !== "contains") throw new EditError(`too close to circle ${o.id}`);
  }
  after.circles.push(c);
  if (parents(after.circles).get(c) !== p) throw new EditError(`the new circle would not be a child of circle ${p.id}`);
  roomAt(after, p, c.id, c.center);
  return commit(d, after);
}

// addRoot draws a circle at the top level, apart from every circle by the margin.
export function addRoot(d, center, radius) {
  if (!(Number.isFinite(radius) && radius > 0 && Number.isFinite(center?.x) && Number.isFinite(center?.y))) {
    throw new EditError("the centre and radius must be finite, the radius positive");
  }
  const after = structuredClone(d);
  const c = { id: nextCircleID(after), center: roundPoint(center), radius: round(radius), segments: [] };
  c.start = { x: c.center.x, y: round(c.center.y - c.radius) };
  for (const o of after.circles) {
    if (relation(o, { ...c, radius: c.radius * SAFETY }) !== "apart") throw new EditError(`too close to circle ${o.id}`);
  }
  after.circles.push(c);
  return commit(d, after);
}

// subtree is circle id with every circle inside it.
function subtree(d, id) {
  const of = parents(d.circles);
  const inside = new Set([circleOf(d, id)]);
  for (let grew = true; grew; ) {
    grew = false;
    for (const c of d.circles) if (!inside.has(c) && inside.has(of.get(c))) grew = inside.add(c) && true;
  }
  return inside;
}

// moveCircle moves a circle with all it holds by (dx, dy). It stays in the same circle; its place among
// the items of that circle may change.
export function moveCircle(d, id, dx, dy) {
  if (!Number.isFinite(dx) || !Number.isFinite(dy)) throw new EditError("the move must be finite");
  const after = structuredClone(d);
  for (const c of subtree(after, id)) Object.assign(c, roundAll(transform(c, { dx, dy })));
  return commit(d, after, "parents");
}

// resizeCircle scales a circle with all it holds about its centre; the program must stay the same.
export function resizeCircle(d, id, factor) {
  if (!(Number.isFinite(factor) && factor > 0)) throw new EditError("the factor must be a positive number");
  const after = structuredClone(d);
  const about = circleOf(after, id).center;
  for (const c of subtree(after, id)) Object.assign(c, roundAll(transform(c, { scale: factor, about })));
  return commit(d, after, "all");
}

export function removeCircle(d, id) {
  const gone = subtree(d, id);
  const after = structuredClone({ ...d, circles: d.circles.filter((c) => !gone.has(c)) });
  return commit(d, after);
}

// moveStart puts the start marker of a circle at deg clockwise from where it is; the order may change.
export function moveStart(d, id, deg) {
  const after = structuredClone(d);
  const c = circleOf(after, id);
  c.start = at(c, degrees(deg));
  return commit(d, after);
}

// rotateAll and scaleAll turn or scale the whole drawing about the origin; the program stays the same.
export const rotateAll = (d, deg) => wholly(d, { rotateDeg: degrees(deg) });
export function scaleAll(d, factor) {
  if (!(Number.isFinite(factor) && factor > 0)) throw new EditError("the factor must be a positive number");
  return wholly(d, { scale: factor });
}

function wholly(d, how) {
  const after = structuredClone(d);
  after.circles = transform(after, how).circles.map(roundAll);
  return commit(d, after, "all");
}

function roundAll(c) {
  return { ...c, center: roundPoint(c.center), radius: round(c.radius), start: roundPoint(c.start), segments: (c.segments ?? []).map(roundPoint) };
}
