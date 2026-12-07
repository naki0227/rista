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

const svgNS = "http://www.w3.org/2000/svg";

function element(name, attributes, text) {
  const node = document.createElementNS(svgNS, name);
  for (const [key, value] of Object.entries(attributes)) node.setAttribute(key, String(value));
  if (text !== undefined) node.textContent = text;
  return node;
}

// renderCircle draws circle data into svg. Text is set with textContent, so
// segment text is never interpreted as markup.
export function renderCircle(svg, circle) {
  svg.replaceChildren();
  const { center, radius, start, segments } = circle;
  if (![center?.x, center?.y, radius, start?.x, start?.y].every(Number.isFinite) || !Array.isArray(segments)) {
    return;
  }
  const margin = radius * 0.6;
  svg.setAttribute("viewBox", `${center.x - radius - margin} ${center.y - radius - margin} ${2 * (radius + margin)} ${2 * (radius + margin)}`);
  svg.append(element("circle", { cx: center.x, cy: center.y, r: radius, fill: "none", stroke: "currentColor" }));
  svg.append(element("text", { x: start.x, y: start.y, "text-anchor": "middle", "dominant-baseline": "middle", "font-size": radius * 0.16 }, "᛭"));
  for (const segment of segments) {
    if (!Number.isFinite(segment?.x) || !Number.isFinite(segment?.y)) continue;
    svg.append(element("circle", { cx: segment.x, cy: segment.y, r: radius * 0.025, fill: "currentColor" }));
    svg.append(element("text", { x: segment.x, y: segment.y - radius * 0.06, "text-anchor": "middle", "font-size": radius * 0.1 }, `${segment.id}: ${segment.text}`));
  }
}
