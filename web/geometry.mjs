// Pure geometry of magic circles, the same rules as internal/spatial
// (docs/adr/0017-spatial-editor.md, 段階 1). No DOM: the page, the editor and
// the checks in Node share it. Coordinates are y-down as in SVG, so a
// growing angle turns clockwise on screen. A circle is
// {center: {x, y}, radius, start: {x, y}, ...}; other fields are kept as is.
//
// internal/spatial/testdata/relation-cases.json pins both sides of every
// tolerance; scripts/check-circle-invariance.mjs checks this file against it.

// spatial.RadiusTolerance and spatial.MinAngleGap (provisional values,
// specification/spatial-grammar.md).
export const TOLERANCE = 0.15;
export const MIN_GAP_DEG = 3;

const distance = (p, q) => Math.hypot(p.x - q.x, p.y - q.y);

// relation says how b lies with respect to a: "contains" (b is inside a),
// "inside" (a is inside b), "apart", or "ambiguous" (touching, crossing or
// too close to either). The anchor band of each circle (its radius ± 15%)
// must stay clear of the other, as spatial.relation checks.
export function relation(a, b) {
  const d = distance(a.center, b.center);
  if (d + b.radius * (1 + TOLERANCE) < a.radius * (1 - TOLERANCE)) return "contains";
  if (d + a.radius * (1 + TOLERANCE) < b.radius * (1 - TOLERANCE)) return "inside";
  if (d > (a.radius + b.radius) * (1 + TOLERANCE)) return "apart";
  return "ambiguous";
}

// parents maps every circle (the object itself, so circles without an ID
// or with a repeated one still work) to the smallest circle that contains
// it, or null. Ambiguous pairs are not nested; lowering reports them.
export function parents(circles) {
  const result = new Map();
  for (const circle of circles) {
    let best = null;
    for (const other of circles) {
      if (other === circle) continue;
      if (relation(other, circle) === "contains" && (!best || other.radius < best.radius)) best = other;
    }
    result.set(circle, best);
  }
  return result;
}

// clockwiseDeg is the clockwise angle of p around center, measured from
// the direction of start, in [0, 360).
export function clockwiseDeg(center, start, p) {
  const a = Math.atan2(p.y - center.y, p.x - center.x) - Math.atan2(start.y - center.y, start.x - center.x);
  const deg = (((a % (2 * Math.PI)) + 2 * Math.PI) % (2 * Math.PI)) * (180 / Math.PI);
  return deg >= 360 ? 0 : deg;
}

// ambiguousAt returns the index in points of the first point, in reading
// order, that is within MIN_GAP_DEG of the start marker or of the point
// before it, or -1 when the order is clear (spatial's reading order).
export function ambiguousAt(center, start, points) {
  const order = points
    .map((p, i) => ({ i, angle: clockwiseDeg(center, start, p) }))
    .sort((a, b) => a.angle - b.angle || a.i - b.i);
  for (let k = 0; k < order.length; k++) {
    const { i, angle } = order[k];
    if (angle < MIN_GAP_DEG || angle > 360 - MIN_GAP_DEG) return i;
    if (k > 0 && angle - order[k - 1].angle < MIN_GAP_DEG) return i;
  }
  return -1;
}

// transform returns a copy of diagram ({circles: [...]} or one circle)
// scaled by scale and turned clockwise by rotateDeg about the point about,
// then moved by (dx, dy). It never mirrors, so the meaning is kept. The
// result is not rounded; IDs, labels and texts are unchanged.
export function transform(diagram, { rotateDeg = 0, scale = 1, dx = 0, dy = 0, about = { x: 0, y: 0 } } = {}) {
  if (!(Number.isFinite(scale) && scale > 0)) throw new RangeError("scale must be a positive finite number");
  if (![rotateDeg, dx, dy, about.x, about.y].every(Number.isFinite)) throw new RangeError("transform needs finite numbers");
  const a = (rotateDeg * Math.PI) / 180;
  const cos = Math.cos(a);
  const sin = Math.sin(a);
  const map = ({ x, y }) => {
    const u = x - about.x;
    const v = y - about.y;
    return { x: about.x + dx + scale * (u * cos - v * sin), y: about.y + dy + scale * (u * sin + v * cos) };
  };
  const one = (circle) => ({
    ...circle,
    center: map(circle.center),
    radius: circle.radius * scale,
    start: map(circle.start),
    segments: (circle.segments ?? []).map((s) => ({ ...s, ...map(s) })),
  });
  return Array.isArray(diagram.circles) ? { ...diagram, circles: diagram.circles.map(one) } : one(diagram);
}
