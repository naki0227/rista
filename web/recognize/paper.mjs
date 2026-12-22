// What the paper shows (ADR 0020, 段階 3, 試案): the person's strokes, and over them a mark for everything that the
// recognizer found: a dashed ring (two for a circle with two lines) and a box with the element's place in the
// reading order, "!" at lines that were not read, and a dotted circle at a doubt. The marks differ in shape and words, not only in colour.
import { element } from "../circle.mjs";
import { SIZE, pathOf } from "./strokes.mjs";

const MARK_PX = 14; // the height of a mark's letters on the screen

const box = ({ min, max }, pad, attributes) =>
  element("rect", { x: min.x - pad, y: min.y - pad, width: max.x - min.x + 2 * pad, height: max.y - min.y + 2 * pad, ...attributes });

// createPaper draws into svg, whose view is the whole paper.
export function createPaper(svg) {
  const [ink, live, marks] = ["ink", "ink", "found"].map((name) => svg.appendChild(element("g", { class: name })));
  let line = null; // the stroke being drawn

  return {
    // strokes draws all that is kept, and nothing that is being drawn.
    strokes(items) {
      ink.replaceChildren(...items.map((s) => element("path", { d: pathOf([s]) })));
      live.replaceChildren();
      line = null;
    },
    // ended moves the stroke being drawn to the kept ones.
    ended(stroke) {
      ink.append(element("path", { d: pathOf([stroke]) }));
      live.replaceChildren();
      line = null;
    },
    current(stroke) {
      line ??= live.appendChild(element("path", {}));
      line.setAttribute("d", pathOf([stroke]));
    },
    // found draws the marks of found (found.mjs), or none for null. chosen is the ID of the element in use.
    found(found, chosen) {
      marks.replaceChildren();
      if (!found) return;
      const size = (MARK_PX * SIZE) / (svg.getBoundingClientRect().width || SIZE);
      const names = []; // [x, y, half the width] of those that are placed
      const halfOf = (text) => text.length * size * 0.3;
      // label adds a name and returns what puts it at a place.
      const label = (text, kind) => {
        const node = marks.appendChild(element("text", { class: `name ${kind}`, "font-size": size }, text));
        return (px, py) => {
          const [x, y] = [Math.max(size, px), Math.max(size * 0.7, py)];
          node.setAttribute("x", x);
          node.setAttribute("y", y);
          names.push([x, y, halfOf(text)]);
        };
      };
      const name = (x, y, text, kind) => label(text, kind)(x, y);
      const free = (x, y, half) => names.every(([a, b, h]) => Math.abs(x - a) >= half + h || Math.abs(y - b) >= size * 0.9);
      const circles = []; // their names give way to those of the texts, which stand at a box
      for (const row of found.rows) {
        const state = row.id === chosen ? "chosen" : "";
        if (row.kind === "circle") {
          marks.append(...row.lines.map((l) => element("circle", { class: `ring-found ${state}`, "data-id": row.id, cx: l.center.x, cy: l.center.y, r: l.radius })));
          circles.push([row, label(row.path, state)]);
        } else {
          marks.append(box(row.box, 10, { class: `text-found ${state}`, "data-id": row.id }));
          name(row.box.min.x - 10, row.box.min.y - 10, row.path, state);
        }
        for (const d of row.doubts) marks.append(element("circle", { class: "doubt-found", cx: d.x, cy: d.y, r: size * 0.8 }));
      }
      found.leftovers.forEach((l, i) => {
        marks.append(box(l.box, 10, { class: "leftover-found" }));
        name(l.box.min.x - 10, l.box.min.y - 10, `!${i + 1}`, "leftover");
      });
      // At the side of the ring where its name is least in the way of ᛭: the lower left, inside. Where another name
      // is there, as in a small circle on a phone, to the lower right, and then outside the ring.
      for (const [row, put] of circles) {
        const [outer, inner] = [row.lines[0], row.lines.at(-1)];
        const places = [[inner, inner.radius - size], [outer, outer.radius + size]].flatMap(([{ center }, d]) => [-1, 1].map((side) => [center.x + side * d * 0.71, center.y + d * 0.71]));
        put(...(places.find(([x, y]) => free(x, y, halfOf(row.path))) ?? places[0]));
      }
    },
  };
}

// cutOut is a small picture of what the person drew inside a box of the paper.
export function cutOut(strokes, { min, max }) {
  const side = Math.max(max.x - min.x, max.y - min.y, 20) * 1.2;
  const view = [(min.x + max.x - side) / 2, (min.y + max.y - side) / 2, side, side].join(" ");
  const svg = element("svg", { viewBox: view, "aria-hidden": "true" });
  svg.append(element("path", { class: "ink", d: pathOf(strokes) }));
  return svg;
}
