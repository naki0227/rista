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

// transform returns a copy of diagram ({circles: [...], rects?: [...]} or one circle)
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
  if (!Array.isArray(diagram.circles)) return one(diagram);
  const out = { ...diagram, circles: diagram.circles.map(one) };
  if (Array.isArray(diagram.rects)) out.rects = diagram.rects.map((r) => transformRect(r, map));
  return out;
}

// transformRect maps the corners and the field anchors of a STRUCT rectangle with map.
export const transformRect = (rect, map) => ({ ...rect, corners: rect.corners.map((p) => ({ ...p, ...map(p) })), fields: (rect.fields ?? []).map((f) => ({ ...f, ...map(f) })) });

// Rectangles of STRUCTs (internal/spatial/rect.go, 試案 2026-12-11): {id, label, corners: [4 points
// clockwise on screen from the top-left corner], fields: [{id, x, y, text}]}. spatial.RectAngleTolerance
// and spatial.MinFieldGap.
export const RECT_ANGLE_TOLERANCE = 0.15;
export const MIN_FIELD_GAP = 0.25;

// rectCircle is the circle around a rectangle (Rect.circle): it places the rectangle among the circles.
export function rectCircle(rect) {
  const c = rect.corners;
  const center = { x: c.reduce((s, p) => s + p.x / 4, 0), y: c.reduce((s, p) => s + p.y / 4, 0) };
  return { id: rect.id, center, radius: Math.max(...c.map((p) => distance(p, center))), rect };
}

// rectProblem says what Rect.check refuses about the corners of a rectangle with finite corners (two at
// one place, a corner far from a right angle, opposite sides of different lengths, corners that do not go
// clockwise), or returns null.
export function rectProblem(rect) {
  const c = rect.corners;
  for (let i = 0; i < 4; i++) {
    const [a, b, d] = [c[i], c[(i + 1) % 4], c[(i + 3) % 4]];
    const u = { x: b.x - a.x, y: b.y - a.y };
    const v = { x: d.x - a.x, y: d.y - a.y };
    const lu = Math.hypot(u.x, u.y);
    const lv = Math.hypot(v.x, v.y);
    if (lu === 0 || lv === 0) return "two corners are at the same place";
    if (Math.abs(u.x * v.x + u.y * v.y) / (lu * lv) > RECT_ANGLE_TOLERANCE) return "is not a rectangle: a corner is not close to a right angle";
  }
  for (let i = 0; i < 2; i++) {
    const s = distance(c[i + 1], c[i]);
    const t = distance(c[(i + 3) % 4], c[(i + 2) % 4]);
    if (Math.abs(s - t) > TOLERANCE * Math.max(s, t)) return "is not a rectangle: opposite sides differ in length";
  }
  if ((c[1].x - c[0].x) * (c[2].y - c[1].y) - (c[1].y - c[0].y) * (c[2].x - c[1].x) <= 0) {
    return "corners must go clockwise from the top-left corner of the rectangle";
  }
  return null;
}

// rectFields returns the fields of a rectangle from the top down ({order: [ids]}), or {id, problem} for
// the first field whose anchor is outside the rectangle or whose line is closer to the one above than
// MIN_FIELD_GAP of the even spacing (Rect.fieldOrder).
export function rectFields(rect) {
  const [o, b, , d] = rect.corners;
  const width = distance(b, o);
  const height = distance(d, o);
  const across = { x: (b.x - o.x) / width, y: (b.y - o.y) / width };
  const down = { x: (d.x - o.x) / height, y: (d.y - o.y) / height };
  const margin = TOLERANCE * Math.min(width, height);
  const placed = [];
  for (const f of rect.fields) {
    const a = (f.x - o.x) * across.x + (f.y - o.y) * across.y;
    const h = (f.x - o.x) * down.x + (f.y - o.y) * down.y;
    if (a < -margin || a > width + margin || h < -margin || h > height + margin) return { id: f.id, problem: `is not inside rectangle ${rect.id}` };
    placed.push({ id: f.id, h });
  }
  placed.sort((p, q) => p.h - q.h);
  for (let i = 1; i < placed.length; i++) {
    if (placed[i].h - placed[i - 1].h < (MIN_FIELD_GAP * height) / placed.length) {
      return { id: placed[i].id, problem: `is too close to the line of ${placed[i - 1].id}, so the order of the fields is ambiguous` };
    }
  }
  return { order: placed.map((p) => p.id) };
}
