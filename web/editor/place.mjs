// Where the editor screen puts what it adds, and what an operation added (docs/adr/0017-spatial-editor.md,
// 段階 6, 試案). No DOM.
import { clockwiseDeg, parents } from "../geometry.mjs";
import { shapes } from "./structure.mjs";

// freeAngle is the middle of the widest gap of circle id, between its start marker, its statements and its
// child circles and rectangles, in degrees clockwise from the marker: a new item there is the farthest from the others.
// The new item comes in that gap, so its place in the reading order is the gap's.
export function freeAngle(d, id) {
  const c = d.circles.find((o) => o.id === id);
  if (!c) return 180;
  const all = shapes(d);
  const of = parents(all);
  const angles = [
    0,
    360,
    ...(c.segments ?? []).map((s) => clockwiseDeg(c.center, c.start, s)),
    ...all.filter((o) => of.get(o) === c).map((o) => clockwiseDeg(c.center, c.start, o.center)),
  ].sort((a, b) => a - b);
  let widest = -1;
  let at = 180;
  for (let i = 1; i < angles.length; i++) {
    if (angles[i] - angles[i - 1] > widest) {
      widest = angles[i] - angles[i - 1];
      at = (angles[i] + angles[i - 1]) / 2;
    }
  }
  return at;
}

// names is every ID of d: circles, statements, rectangles and fields.
export const names = (d) => new Set([
  ...d.circles.flatMap((c) => [c.id, ...(c.segments ?? []).map((s) => s.id)]),
  ...(d.rects ?? []).flatMap((r) => [r.id, ...r.fields.map((f) => f.id)]),
]);

// added is the one ID that after has and before has not, or null. A new rectangle comes with its fields:
// then it is the rectangle.
export function added(before, after) {
  const old = names(before);
  const fresh = [...names(after)].filter((id) => !old.has(id));
  const tops = fresh.filter((id) => !fresh.includes(find(after, id)?.rect?.id) || find(after, id).rect.id === id);
  return tops.length === 1 ? tops[0] : null;
}

// find tells what id names in d: {circle} for a circle, {circle, segment} for a statement, {rect} for a
// rectangle, {rect, field} for a field of one, or null.
export function find(d, id) {
  for (const circle of d?.circles ?? []) {
    if (circle.id === id) return { circle };
    const segment = (circle.segments ?? []).find((s) => s.id === id);
    if (segment) return { circle, segment };
  }
  for (const rect of d?.rects ?? []) {
    if (rect.id === id) return { rect };
    const field = rect.fields.find((f) => f.id === id);
    if (field) return { rect, field };
  }
  return null;
}

// asDiagram takes the JSON of 魔法陣データ: {circles: [...]}, or one circle, which becomes the only one and
// gets the ID c1 when it has none; a circle without segments gets an empty list. It returns null for
// anything else; structure.mjs checks the rest.
export function asDiagram(data) {
  // A circle without segments is drawn by circle.mjs only with an empty list (review, 2026-12-09).
  if (Array.isArray(data?.circles)) {
    const withList = (c) => (c && typeof c === "object" && c.segments === undefined ? { ...c, segments: [] } : c);
    return { ...data, circles: data.circles.map(withList) };
  }
  if (data && typeof data === "object" && data.center && !("circles" in data)) {
    return { circles: [{ ...data, id: data.id ?? "c1", segments: data.segments ?? [] }] };
  }
  return null;
}
