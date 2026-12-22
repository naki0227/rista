// Sample magic-circle data and an SVG preview. Coordinates are y-down (as in
// SVG); statements are read clockwise from the start marker ᛭.
import { clockwiseDeg, parents as findParents } from "./geometry.mjs";

export const sampleCircle = {
  center: { x: 120, y: 120 },
  radius: 90,
  start: { x: 120, y: 30 },
  segments: [
    { id: "s1", x: 165, y: 42.06, text: "x := 7 - 3" },
    { id: "s2", x: 197.94, y: 165, text: "VAR big Bool = x > 3" },
    { id: "s3", x: 75, y: 197.94, text: "print(x)" },
    { id: "s4", x: 42.06, y: 75, text: "print(big)" },
  ],
};

// parseCircle reads the JSON of magic-circle data: {circle} or {error}.
export function parseCircle(text) {
  try {
    return { circle: JSON.parse(text) };
  } catch (error) {
    return { error: `JSON — ${error.message}` };
  }
}

const round = (v) => Math.round(v * 100) / 100;
const polar = (cx, cy, r, degrees) => {
  const a = ((degrees - 90) * Math.PI) / 180;
  return { x: round(cx + r * Math.cos(a)), y: round(cy + r * Math.sin(a)) };
};

// ring builds a circle with its start marker at the top and statements at
// the given clockwise angles (degrees).
function ring(id, center, radius, texts, degrees) {
  return {
    id,
    center,
    radius,
    start: { x: center.x, y: round(center.y - radius) },
    segments: texts.map((text, i) => ({ id: `${id}-${i + 1}`, ...polar(center.x, center.y, radius, degrees[i]), text })),
  };
}

// A circle inside another is a block. A header segment (IF, ELSE, FOR)
// takes the child circle that follows it clockwise as its block. A function
// is a child circle with its FUNC signature at the centre (label).
const mainCenter = { x: 160, y: 160 };
const loopCenter = polar(mainCenter.x, mainCenter.y, 48, 130);
export const sampleNested = {
  circles: [
    ring("main", mainCenter, 120, ["VAR i Int", "FOR i < 3", "print(i)"], [20, 60, 300]),
    ring("loop", loopCenter, 36, ["i = i + 1", "IF i == 2", "ELSE"], [30, 120, 240]),
    ring("then", polar(loopCenter.x, loopCenter.y, 16, 180), 8, ["print(0)"], [90]),
    ring("else", polar(loopCenter.x, loopCenter.y, 16, 290), 8, ["print(i)"], [90]),
  ],
};

const svgNS = "http://www.w3.org/2000/svg";

// element makes an SVG element, for the marks of web/recognize/drawing.mjs too.
export function element(name, attributes, text) {
  const node = document.createElementNS(svgNS, name);
  for (const [key, value] of Object.entries(attributes)) node.setAttribute(key, String(value));
  if (text !== undefined) node.textContent = text;
  return node;
}

// label is a text of a drawing (web/recognize/drawing.mjs writes its marks with it too). Small letters are
// written at 16 units and scaled down: WebKit lays text out in 1/64 of a unit and finds the text under the
// pointer in whole units, so in a drawing of radius 1 a press on a statement met the start marker instead
// (CI, 2026-12-22).
const SMALL = 4;
export function label({ x, y, "font-size": size, ...attributes }, text) {
  if (!(size < SMALL)) return element("text", { x, y, "font-size": size, ...attributes }, text);
  const k = size / 16;
  return element("text", { x: x / k, y: y / k, "font-size": 16, transform: `scale(${k})`, ...attributes }, text);
}

function validCircle(circle) {
  const { center, radius, start, segments } = circle ?? {};
  return [center?.x, center?.y, radius, start?.x, start?.y].every(Number.isFinite) && radius > 0 && Array.isArray(segments);
}

const HEADER = /^\s*(IF|ELSE|FOR)\b/;

// renderCircle draws one circle or {circles: [...]} into svg. A header
// statement (IF, ELSE, FOR) is linked to the child circle that holds its
// block; a function circle shows its signature at the centre. Text is set
// with textContent, so it is never interpreted as markup. header matches
// those statements in the language pack of the text (packs.mjs headerPattern).
export function renderCircle(svg, data, header = HEADER) {
  svg.replaceChildren();
  const circles = (Array.isArray(data?.circles) ? data.circles : [data]).filter(validCircle);
  if (circles.length === 0) return;
  const outer = circles.reduce((a, b) => (b.radius > a.radius ? b : a));
  const { center, radius } = outer;
  const margin = radius * 0.35;
  svg.setAttribute("viewBox", `${center.x - radius - margin} ${center.y - radius - margin} ${2 * (radius + margin)} ${2 * (radius + margin)}`);
  // Nesting as lowering sees it, with the 15% margins (geometry.mjs).
  const parents = findParents(circles);
  const depth = (c) => (parents.get(c) ? depth(parents.get(c)) + 1 : 0);
  const links = svg.appendChild(element("g", { class: "links" }));
  for (const circle of [...circles].sort((a, b) => b.radius - a.radius)) {
    const level = depth(circle);
    const size = Math.min(radius * 0.075, Math.max(radius * 0.03, circle.radius * 0.16));
    const g = svg.appendChild(element("g", { class: `circle level-${level % 4}${circle.label ? " function" : ""}`, "data-id": String(circle.id ?? "") }));
    // The whole disc takes the click, so a circle can be chosen for zooming.
    g.append(element("circle", { class: "ring", cx: circle.center.x, cy: circle.center.y, r: circle.radius }));
    g.append(element("circle", { class: "ring inner", cx: circle.center.x, cy: circle.center.y, r: circle.radius * 0.94 }));
    g.append(label({ class: "start", x: circle.start.x, y: circle.start.y, "font-size": size * 1.5 }, "᛭"));
    if (circle.label) {
      // Shrink a long signature so it stays inside the inner ring.
      const signature = String(circle.label);
      const fit = (1.7 * circle.radius) / (0.62 * Math.max(1, signature.length));
      g.append(label({ class: "label", x: circle.center.x, y: circle.center.y, "font-size": Math.min(size * 1.1, fit) }, signature));
    }
    // Reading order: segments and child circles by clockwise angle.
    const children = circles.filter((c) => parents.get(c) === circle);
    const items = [
      ...circle.segments.filter((s) => Number.isFinite(s?.x) && Number.isFinite(s?.y)).map((s) => ({ s, angle: clockwiseDeg(circle.center, circle.start, s) })),
      ...children.map((c) => ({ c, angle: clockwiseDeg(circle.center, circle.start, c.center) })),
    ].sort((a, b) => a.angle - b.angle);
    items.forEach((item, i) => {
      if (!item.s) return;
      const { s } = item;
      const isHeader = header.test(String(s.text));
      // The segment's ID, which the step debugger gets back as pos.unit (web/debug/locate.mjs).
      const seg = { "data-id": String(s.id ?? "") };
      g.append(element("circle", { class: isHeader ? "anchor header" : "anchor", cx: s.x, cy: s.y, r: size * 0.28, ...seg }));
      // Text sits just outside the anchor, on the side away from the centre.
      const dx = s.x - circle.center.x;
      const dy = s.y - circle.center.y;
      const len = Math.hypot(dx, dy) || 1;
      const tx = s.x + (dx / len) * size * 0.9;
      const ty = s.y + (dy / len) * size * 0.9;
      const anchor = Math.abs(dx / len) < 0.3 ? "middle" : dx > 0 ? "start" : "end";
      g.append(label({ class: isHeader ? "text header" : "text", x: tx, y: ty, "font-size": size, "text-anchor": anchor, ...seg }, String(s.text)));
      const next = items[i + 1];
      if (isHeader && next?.c) {
        // Stop the line at the child's ring.
        const cx = next.c.center.x - s.x;
        const cy = next.c.center.y - s.y;
        const cl = Math.hypot(cx, cy) || 1;
        const end = Math.max(0, cl - next.c.radius) / cl;
        links.append(element("line", { class: "link", x1: s.x, y1: s.y, x2: s.x + cx * end, y2: s.y + cy * end }));
      }
    });
  }
  for (const rect of Array.isArray(data?.rects) ? data.rects : []) drawRect(svg, rect, radius);
  focus(svg, null);
}

function validRect(rect) {
  const points = Array.isArray(rect?.corners) && rect.corners.length === 4 ? rect.corners : [];
  return points.length === 4 && points.every((p) => Number.isFinite(p?.x) && Number.isFinite(p?.y)) && Array.isArray(rect.fields);
}

// drawRect draws a STRUCT rectangle: its outline, the label on the top line
// and each field at its anchor. The text size follows the line spacing.
function drawRect(svg, rect, outerRadius) {
  if (!validRect(rect)) return;
  const [a, b, , d] = rect.corners;
  const size = Math.min(outerRadius * 0.075, (Math.hypot(d.x - a.x, d.y - a.y) / (rect.fields.length + 1)) * 0.7);
  const g = svg.appendChild(element("g", { class: "rect struct", "data-id": String(rect.id ?? "") }));
  g.append(element("polygon", { class: "ring", points: rect.corners.map((p) => `${p.x},${p.y}`).join(" ") }));
  // The label sits on the top line, like the first field above the others.
  const across = { x: (b.x - a.x) / 2, y: (b.y - a.y) / 2 };
  const step = { x: (d.x - a.x) / (rect.fields.length + 1), y: (d.y - a.y) / (rect.fields.length + 1) };
  g.append(label({ class: "label", x: a.x + across.x + step.x / 2, y: a.y + across.y + step.y / 2, "font-size": size, "text-anchor": "middle" }, String(rect.label ?? "")));
  for (const f of rect.fields) {
    if (!Number.isFinite(f?.x) || !Number.isFinite(f?.y)) continue;
    const seg = { "data-id": String(f.id ?? "") };
    g.append(element("circle", { class: "anchor", cx: f.x, cy: f.y, r: size * 0.2, ...seg }));
    g.append(label({ class: "text", x: f.x + size * 0.5, y: f.y, "font-size": size, "text-anchor": "start", ...seg }, String(f.text)));
  }
}

// focus fits the view to one drawn circle (by id) with its statements, or
// to the whole drawing for null. It returns whether that circle exists.
// getBBox needs a rendered page, so without one the view set above stays.
export function focus(svg, id) {
  const target = id === null ? svg : [...svg.querySelectorAll("g.circle")].find((g) => g.dataset.id === id);
  if (!target) return false;
  try {
    const box = target.getBBox();
    if (box.width > 0 && box.height > 0) {
      const pad = Math.max(box.width, box.height) * 0.04;
      svg.setAttribute("viewBox", `${box.x - pad} ${box.y - pad} ${box.width + 2 * pad} ${box.height + 2 * pad}`);
    }
  } catch {
    // Not rendered (for example in a hidden panel); keep the current view.
  }
  return true;
}
