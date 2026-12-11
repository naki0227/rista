// layout turns a circle tree from the compiler ({label, items: [{text} |
// {circle} | {struct: {label, fields}}]}) into magic-circle data with
// coordinates: {circles, rects}, rects only when there is a STRUCT. It keeps the margins
// that internal/spatial checks: a child circle sits inside its parent's
// anchor band and apart from its siblings, so lowering the result gives
// back the same program.
import { TOLERANCE } from "./geometry.mjs"; // spatial.RadiusTolerance

const CHILD_DISTANCE = 0.5; // child centre, as a fraction of the parent radius
const SAFETY = 1.08;
// A STRUCT rectangle: one line for the label, one per field.
const BOX_LINE = 18;
const BOX_PAD = 8;
const BOX_CHAR = 9;
const BOX_MIN_WIDTH = 60;

const round = (v) => Math.round(v * 100) / 100;

function angles(n) {
  return Array.from({ length: n }, (_, i) => ((i + 1) * 360) / (n + 1));
}

// box sizes a STRUCT rectangle; half its diagonal places it like a child circle. The editor
// (web/editor/rects.mjs) draws a new rectangle with box and placeBox too.
export function box(struct) {
  const units = Math.max(struct.label.length, ...struct.fields.map((f) => f.length));
  const w = Math.max(BOX_MIN_WIDTH, BOX_CHAR * units + 16);
  const h = BOX_LINE * (struct.fields.length + 1) + BOX_PAD;
  return { box: struct, w, h, radius: Math.hypot(w, h) / 2 };
}

// measure returns the radius a circle needs, with its children's radii.
function measure(tree) {
  const items = tree.items.map((item) =>
    item.circle ? { ...item, sized: measure(item.circle) } : item.struct ? { ...item, sized: box(item.struct) } : item,
  );
  const n = items.length;
  let radius = Math.max(46, 14 * n, tree.label ? 9 * tree.label.length : 0);
  const at = angles(n);
  const children = items.map((item, i) => ({ item, angle: at[i] })).filter(({ item }) => item.sized);
  for (const { item } of children) {
    // d + r(1 + t) < R(1 - t) with d = CHILD_DISTANCE * R.
    radius = Math.max(radius, (SAFETY * item.sized.radius * (1 + TOLERANCE)) / (1 - TOLERANCE - CHILD_DISTANCE));
  }
  for (let i = 0; i < children.length; i++) {
    for (let j = i + 1; j < children.length; j++) {
      // Siblings apart: chord > (r1 + r2)(1 + t).
      const gap = ((children[j].angle - children[i].angle) * Math.PI) / 180;
      const chord = 2 * CHILD_DISTANCE * Math.sin(Math.min(gap, 2 * Math.PI - gap) / 2);
      const need = (SAFETY * (children[i].item.sized.radius + children[j].item.sized.radius) * (1 + TOLERANCE)) / chord;
      radius = Math.max(radius, need);
    }
  }
  return { radius, items, label: tree.label };
}

function polar(center, r, degrees) {
  const a = ((degrees - 90) * Math.PI) / 180;
  return { x: round(center.x + r * Math.cos(a)), y: round(center.y + r * Math.sin(a)) };
}

// placeBox draws a STRUCT rectangle upright: corners clockwise from the top
// left, each field anchored at the left of its line.
export function placeBox(sized, center, id, depth) {
  const left = round(center.x - sized.w / 2);
  const top = round(center.y - sized.h / 2);
  const right = round(center.x + sized.w / 2);
  const bottom = round(center.y + sized.h / 2);
  const corners = [
    { x: left, y: top },
    { x: right, y: top },
    { x: right, y: bottom },
    { x: left, y: bottom },
  ];
  const fields = sized.box.fields.map((text, k) => ({ id: `${id}-${k + 1}`, x: round(left + 6), y: round(top + BOX_PAD / 2 + BOX_LINE * (k + 1.5)), text }));
  return { id, depth, label: sized.box.label, corners, fields };
}

export function layout(tree) {
  const circles = [];
  const rects = [];
  let count = 0;
  const place = (sized, center, depth) => {
    const id = `c${++count}`;
    if (sized.box) {
      rects.push(placeBox(sized, center, id, depth));
      return;
    }
    const { radius } = sized;
    const circle = { id, depth, center, radius: round(radius), start: { x: center.x, y: round(center.y - radius) }, segments: [] };
    if (sized.label) circle.label = sized.label;
    circles.push(circle);
    const at = angles(sized.items.length);
    sized.items.forEach((item, i) => {
      if (item.sized) {
        place(item.sized, polar(center, CHILD_DISTANCE * radius, at[i]), depth + 1);
      } else {
        circle.segments.push({ id: `${id}-${i + 1}`, ...polar(center, radius, at[i]), text: item.text });
      }
    });
  };
  place(measure(tree), { x: 0, y: 0 }, 0);
  return rects.length ? { circles, rects } : { circles };
}
