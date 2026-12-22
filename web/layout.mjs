// layout turns a circle tree from the compiler ({label, items: [{text} |
// {circle} | {struct: {label, fields}}]}) into magic-circle data with
// coordinates: {circles, rects}, rects only when there is a STRUCT. It keeps the margins
// that internal/spatial checks: a child circle sits inside its parent's
// anchor band and apart from its siblings, so lowering the result gives
// back the same program. Every statement gets the part of the ring that its text
// needs (arc.mjs), and the ring is as large as its longest text asks.
import { CHILD_WEIGHTS, fits, need, share } from "./arc.mjs";
import { TOLERANCE } from "./geometry.mjs"; // spatial.RadiusTolerance

const SAFETY = 1.08;
const MIN_RADIUS = 46;
const LETTER = 4.6; // the least size of a letter on a ring: the largest one on the smallest ring
// The centre of a child, as a fraction of the parent's radius: near the centre one child can be large,
// farther out there is room for several. With a signature the centre stays free for it.
const DISTANCES = [0.3, 0.4, 0.5, 0.6];
const DISTANCES_LABEL = [0.5, 0.55, 0.6];
const LABEL_ROOM = 0.2; // of the radius, around the centre
// A STRUCT rectangle: one line for the label, one per field.
const BOX_LINE = 18;
const BOX_PAD = 8;
const BOX_CHAR = 9;
const BOX_MIN_WIDTH = 60;

const round = (v) => Math.round(v * 100) / 100;

// box sizes a STRUCT rectangle; half its diagonal places it like a child circle. The editor
// (web/editor/rects.mjs) draws a new rectangle with box and placeBox too.
export function box(struct) {
  const units = Math.max(struct.label.length, ...struct.fields.map((f) => f.length));
  const w = Math.max(BOX_MIN_WIDTH, BOX_CHAR * units + 16);
  const h = BOX_LINE * (struct.fields.length + 1) + BOX_PAD;
  return { box: struct, w, h, radius: Math.hypot(w, h) / 2 };
}

// measure returns the radius a circle needs, with the angles of its items, the distance of its children
// and their radii: of the ways to place the children (DISTANCES, and the room they get on the ring) the one
// that is best for a small circle with large letters.
function measure(tree) {
  const items = tree.items.map((item) =>
    item.circle ? { ...item, sized: measure(item.circle) } : item.struct ? { ...item, sized: box(item.struct) } : item,
  );
  const texts = items.map((item) => (item.sized ? null : item.text));
  const needs = texts.map((text) => (text === null ? null : need(text)));
  const least = Math.max(MIN_RADIUS, tree.label ? 9 * tree.label.length : 0);
  const kids = items.flatMap((item, i) => (item.sized ? [{ i, r: item.sized.radius * SAFETY }] : []));
  let best = null;
  for (const child of kids.length ? CHILD_WEIGHTS : [0]) {
    const at = share(needs, child);
    const letter = fits(texts, at);
    const ring = Math.max(least, LETTER / letter);
    for (const distance of !kids.length ? [0] : tree.label ? DISTANCES_LABEL : DISTANCES) {
      const radius = around(kids, at, distance, ring, Boolean(tree.label));
      const cost = radius / (letter * Math.sqrt(letter));
      if (best === null || cost < best.cost * 0.999) best = { cost, radius, at, distance };
    }
  }
  const radii = grown(kids, best.at, best.distance, best.radius, Boolean(tree.label));
  kids.forEach(({ i }, k) => (items[i] = { ...items[i], scale: radii[k] / items[i].sized.radius }));
  return { ...best, items, label: tree.label };
}

// around is the radius, at least radius, of a circle whose children (their place i, their radius r) lie at
// distance from its centre.
function around(kids, at, distance, radius, label) {
  kids.forEach(({ i, r }, k) => {
    // d + r(1 + t) < R(1 - t) with d = distance * R; the signature is at least LABEL_ROOM * R away.
    radius = Math.max(radius, (r * (1 + TOLERANCE)) / (1 - TOLERANCE - distance));
    if (label) radius = Math.max(radius, (r * (1 + TOLERANCE)) / (distance - LABEL_ROOM));
    for (const other of kids.slice(k + 1)) {
      // Siblings apart: chord > (r1 + r2)(1 + t).
      radius = Math.max(radius, ((r + other.r) * (1 + TOLERANCE)) / chord(at, i, other.i, distance));
    }
  });
  return radius;
}

// grown returns the radii of the children in a circle of radius, so that the letters of small ones can be
// read: first the smaller ones grow to one size, as far as the same margins allow, and then each one that
// still has room, up to the largest. What is inside grows with them.
function grown(kids, at, distance, radius, label) {
  const alone = (Math.min(1 - TOLERANCE - distance, label ? distance - LABEL_ROOM : 1) * radius) / (1 + TOLERANCE);
  const both = (a, b) => (chord(at, a.i, b.i, distance) * radius) / (1 + TOLERANCE); // of two radii
  let size = alone;
  kids.forEach((a, k) => {
    for (const b of kids.slice(k + 1)) {
      const large = Math.max(a.r, b.r);
      size = Math.min(size, both(a, b) / 2 >= large ? both(a, b) / 2 : both(a, b) - large);
    }
  });
  const radii = kids.map(({ r }) => Math.max(r, size));
  const largest = Math.max(...radii);
  kids.forEach((a, k) => {
    const room = Math.min(largest, alone, ...kids.map((b, j) => (j === k ? largest : both(a, b) - radii[j])));
    radii[k] = Math.max(radii[k], room);
  });
  return radii.map((r) => r / SAFETY);
}

// chord is the distance of the centres of items i and j in a circle of radius 1.
function chord(at, i, j, distance) {
  const gap = (Math.abs(at[j] - at[i]) * Math.PI) / 180;
  return 2 * distance * Math.sin(Math.min(gap, 2 * Math.PI - gap) / 2);
}

function polar(center, r, degrees) {
  const a = ((degrees - 90) * Math.PI) / 180;
  return { x: round(center.x + r * Math.cos(a)), y: round(center.y + r * Math.sin(a)) };
}

// placeBox draws a STRUCT rectangle upright: corners clockwise from the top
// left, each field anchored at the left of its line. scale is how much larger than box says.
export function placeBox(sized, center, id, depth, scale = 1) {
  const [w, h] = [sized.w * scale, sized.h * scale];
  const left = round(center.x - w / 2);
  const top = round(center.y - h / 2);
  const right = round(center.x + w / 2);
  const bottom = round(center.y + h / 2);
  const corners = [
    { x: left, y: top },
    { x: right, y: top },
    { x: right, y: bottom },
    { x: left, y: bottom },
  ];
  const fields = sized.box.fields.map((text, k) => ({ id: `${id}-${k + 1}`, x: round(left + 6 * scale), y: round(top + (BOX_PAD / 2 + BOX_LINE * (k + 1.5)) * scale), text }));
  return { id, depth, label: sized.box.label, corners, fields };
}

export function layout(tree) {
  const circles = [];
  const rects = [];
  let count = 0;
  const place = (sized, center, depth, scale) => {
    const id = `c${++count}`;
    if (sized.box) {
      rects.push(placeBox(sized, center, id, depth, scale));
      return;
    }
    const { at, distance } = sized;
    const radius = sized.radius * scale;
    const circle = { id, depth, center, radius: round(radius), start: { x: center.x, y: round(center.y - radius) }, segments: [] };
    if (sized.label) circle.label = sized.label;
    circles.push(circle);
    sized.items.forEach((item, i) => {
      if (item.sized) {
        place(item.sized, polar(center, distance * radius, at[i]), depth + 1, scale * item.scale);
      } else {
        circle.segments.push({ id: `${id}-${i + 1}`, ...polar(center, radius, at[i]), text: item.text });
      }
    });
  };
  place(measure(tree), { x: 0, y: 0 }, 0, 1);
  return rects.length ? { circles, rects } : { circles };
}
