// Room for the texts along a ring (docs/adr/0017-spatial-editor.md, 2026-12-22, 試案): which statements have too
// little of it, and the operations that make more without changing the program. As in ops.mjs an operation returns
// a new diagram or throws EditError. No DOM.
import { CHILD_WEIGHTS, labelPlan, need, ringPlan, share } from "../arc.mjs";
import { MIN_GAP_DEG, clockwiseDeg, parents, transform } from "../geometry.mjs";
import { EditError, addChild, addSegment, at, checkText, circleOf, commit, fresh, GAP_MARGIN, roundAll, roundRect, subtree, taken } from "./ops.mjs";
import { freeAngle } from "./place.mjs";
import { sameStructure, shapes, structure } from "./structure.mjs";

const GAP = MIN_GAP_DEG * GAP_MARGIN + 0.1; // the margin of ops.mjs, with room for the rounding

// itemsOf is what stands on circle c in reading order: {id, at, s} for a statement, {id, at, shape} for a circle
// or rectangle inside.
function itemsOf(d, c) {
  const all = shapes(d);
  const of = parents(all);
  return [
    ...(c.segments ?? []).map((s) => ({ id: s.id, at: clockwiseDeg(c.center, c.start, s), s })),
    ...all.filter((o) => of.get(o) === c).map((shape) => ({ id: shape.id, at: clockwiseDeg(c.center, c.start, shape.center), shape })),
  ].sort((a, b) => a.at - b.at);
}

const planOf = (d, c) => ringPlan({ ...c, segments: c.segments ?? [] }, itemsOf(d, c).filter((i) => i.shape).map((i) => i.shape.center));

// tight is the IDs of the statements that are drawn smaller than they could be, for want of room before the next one.
export const tight = (d) => d.circles.flatMap((c) => planOf(d, c).texts.filter((t) => t.tight).map((t) => t.s.id));

// displaced is the functions whose signature is not drawn at the centre, for want of room there: {id, place} (arc.mjs labelPlan).
export const displaced = (d) => d.circles.filter((c) => c.label)
  .map((c) => ({ id: c.id, place: labelPlan(c, itemsOf(d, c).filter((i) => i.shape).map((i) => i.shape)).place }))
  .filter((c) => c.place !== "centre");

// placed puts items at the angles, those of the shapes too, with all they hold.
function placed(after, c, items, angles) {
  items.forEach(({ s, shape, at: was }, i) => {
    if (s) return void Object.assign(s, at(c, angles[i]));
    if (Math.abs(angles[i] - was) < 0.01) return;
    const far = Math.hypot(shape.center.x - c.center.x, shape.center.y - c.center.y);
    const to = at(c, angles[i], far);
    const by = { dx: to.x - shape.center.x, dy: to.y - shape.center.y };
    const { circles, rects } = shape.rect ? { circles: [], rects: new Set([shape.rect]) } : subtree(after, shape.id);
    for (const o of circles) Object.assign(o, roundAll(transform(o, by)));
    if (after.rects) after.rects = after.rects.map((r) => (rects.has(r) ? roundRect(transform({ circles: [], rects: [r] }, by).rects[0]) : r));
  });
  return after;
}

// ways are the angles to try for items: the shares of the ring with the circles moved along, and with the
// circles where they are.
function ways(items) {
  const out = CHILD_WEIGHTS.map((w) => share(items.map((i) => (i.s ? need(i.s.text) : null)), w));
  const texts = share(items.filter((i) => i.s).map((i) => need(i.s.text)), 0);
  const still = items.map((i) => (i.s ? texts.shift() : i.at));
  items.forEach((i, k) => i.s && (still[k] = Math.max(still[k], (still[k - 1] ?? 0) + GAP)));
  for (let k = items.length - 1; k >= 0; k--) if (items[k].s) still[k] = Math.min(still[k], (still[k + 1] ?? 360) - GAP);
  return [...out, still];
}

// best is the clear drawing of ways with the fewest tight texts and then the largest letters, or null. build
// makes a fresh {after, c, items} each time; the reading order must be that of items.
function best(build) {
  let found = null;
  for (let k = 0; k <= CHILD_WEIGHTS.length; k++) {
    const { after, c, items } = build();
    const want = items.map((i) => i.id).join(" ");
    placed(after, c, items, ways(items)[k]);
    try {
      if (structure(after).order.get(c.id).join(" ") !== want) continue;
    } catch (error) {
      if (!(error instanceof EditError)) throw error;
      continue;
    }
    const plan = planOf(after, c);
    const score = plan.size - plan.texts.filter((t) => t.tight).length;
    if (!found || score > found.score + 1e-6) found = { after, score };
  }
  return found;
}

// spread shares the ring of circle id among its statements by the length of their texts. The program stays the
// same: the order, the texts, and what is inside what.
export function spread(d, id) {
  const now = planOf(d, circleOf(d, id));
  const found = best(() => {
    const after = structuredClone(d);
    const c = circleOf(after, id);
    return { after, c, items: itemsOf(after, c) };
  });
  if (!found || found.score <= now.size - now.texts.filter((t) => t.tight).length + 1e-6) {
    throw new EditError(`there is no more room to share on circle ${id}`);
  }
  if (!sameStructure(structure(d), structure(found.after))) throw new EditError("this would change the program");
  return found.after;
}

// addAfter writes text on circle c after the statement id and the circles that follow it, or, without id, at deg.
// Where there is too little room for it, the statements of the circle are spread.
export function addAfter(d, circleID, id, deg, text) {
  checkText(text);
  const c = circleOf(d, circleID);
  const items = itemsOf(d, c);
  let next = items.findIndex((i) => i.at > deg);
  if (id !== null) for (next = items.findIndex((i) => i.id === id) + 1; items[next]?.shape; ) next++;
  if (next < 0) next = items.length;
  const from = items[next - 1]?.at ?? 0;
  const to = items[next]?.at ?? 360;
  let plain = null;
  try {
    plain = addSegment(d, circleID, items.length === 0 ? 15 : id === null ? deg : (from + to) / 2, text);
    if (tight(plain).length <= tight(d).length) return plain;
  } catch (error) {
    if (!(error instanceof EditError)) throw error;
  }
  const found = best(() => {
    const after = structuredClone(d);
    const circle = circleOf(after, circleID);
    const s = { id: fresh(taken(after), `${circleID}-`), x: 0, y: 0, text };
    const all = itemsOf(after, circle);
    all.splice(next, 0, { id: s.id, at: 0, s });
    (circle.segments ??= []).push(s);
    return { after, c: circle, items: all };
  });
  if (found) return commit(d, found.after);
  if (plain) return plain;
  throw new EditError(`there is no room for one more statement on circle ${circleID}`);
}

// addLast writes text on circle c after its last statement, as the next line of a program.
export function addLast(d, circleID, text) {
  const last = itemsOf(d, circleOf(d, circleID)).filter((i) => i.s).at(-1);
  return addAfter(d, circleID, last?.id ?? null, freeAngle(d, circleID), text);
}

// childAfter draws a circle inside circleID right after the statement id, where the block of a header belongs, as
// large as it fits there, up to a quarter of the radius. Where the next item is too near, the ring is spread first.
export function childAfter(d, circleID, id) {
  let refused = null;
  for (const make of [() => d, () => spread(d, circleID)]) {
    try {
      const from = make();
      const c = circleOf(from, circleID);
      const items = itemsOf(from, c);
      const k = items.findIndex((i) => i.id === id);
      const deg = (items[k].at + (items[k + 1]?.at ?? 360)) / 2;
      for (const part of [4, 5, 6, 8, 12]) {
        try {
          return addChild(from, circleID, deg, c.radius / part);
        } catch (error) {
          refused = refused ?? error;
          if (!(error instanceof EditError)) throw error;
        }
      }
    } catch (error) {
      if (!(error instanceof EditError)) throw error;
    }
  }
  throw refused;
}
