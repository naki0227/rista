// Sample magic-circle data and an SVG preview. Coordinates are y-down (as in
// SVG); statements are read clockwise from the start marker ᛭.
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

// A circle inside another is a block. A header segment (IF, ELSE, FOR,
// FUNC) takes the child circle that follows it clockwise as its block.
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

function element(name, attributes, text) {
  const node = document.createElementNS(svgNS, name);
  for (const [key, value] of Object.entries(attributes)) node.setAttribute(key, String(value));
  if (text !== undefined) node.textContent = text;
  return node;
}

function validCircle(circle) {
  const { center, radius, start, segments } = circle ?? {};
  return [center?.x, center?.y, radius, start?.x, start?.y].every(Number.isFinite) && radius > 0 && Array.isArray(segments);
}

// renderCircle draws one circle or {circles: [...]} into svg. Text is set
// with textContent, so segment text is never interpreted as markup.
export function renderCircle(svg, data) {
  svg.replaceChildren();
  const circles = (Array.isArray(data?.circles) ? data.circles : [data]).filter(validCircle);
  if (circles.length === 0) return;
  // The largest circle frames the view and sets the text size.
  const outer = circles.reduce((a, b) => (b.radius > a.radius ? b : a));
  const { center, radius } = outer;
  const margin = radius * 0.6;
  svg.setAttribute("viewBox", `${center.x - radius - margin} ${center.y - radius - margin} ${2 * (radius + margin)} ${2 * (radius + margin)}`);
  for (const circle of circles) {
    // Text shrinks with small circles, within limits that keep it legible.
    const size = Math.min(radius * 0.1, Math.max(radius * 0.05, circle.radius * 0.2));
    svg.append(element("circle", { cx: circle.center.x, cy: circle.center.y, r: circle.radius, fill: "none", stroke: "currentColor" }));
    svg.append(element("text", { x: circle.start.x, y: circle.start.y, "text-anchor": "middle", "dominant-baseline": "middle", "font-size": size * 1.6 }, "᛭"));
    for (const segment of circle.segments) {
      if (!Number.isFinite(segment?.x) || !Number.isFinite(segment?.y)) continue;
      svg.append(element("circle", { cx: segment.x, cy: segment.y, r: size * 0.25, fill: "currentColor" }));
      svg.append(element("text", { x: segment.x, y: segment.y - size * 0.6, "text-anchor": "middle", "font-size": size }, String(segment.text)));
    }
  }
}
