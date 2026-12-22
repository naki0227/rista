// The strokes that a person has drawn (ADR 0020, 段階 3, 試案), without DOM: what is on the paper, the stroke
// being drawn, and undo. Nothing here is stored or sent; it is gone with the page.
//
// The paper is SIZE by SIZE units whatever its size on the screen, so a stroke keeps its place when the window
// changes. A stroke is {id, points: [x, y, x, y, …]}; the id is never used again, so that a text typed for some
// strokes can be found again after another reading (found.mjs). scripts/check-draw.mjs checks these rules.
export const SIZE = 1000;

// The limits of the recognizer (internal/recogstroke): scripts/check-draw.mjs compares them with it.
export const MAX_STROKES = 4000;
export const MAX_POINTS = 100_000;

const STEP = 1; // a point closer than this to the last one is not kept

const onPaper = (v) => Math.min(SIZE, Math.max(0, v));

// pathOf is the path of strokes for an SVG; a stroke of one point is a line of no length, drawn as a dot by
// round ends.
export const pathOf = (strokes) => strokes.map(({ points }) => {
  let d = `M${points[0]} ${points[1]}`;
  for (let i = 2; i < points.length; i += 2) d += `L${points[i]} ${points[i + 1]}`;
  return points.length === 2 ? `${d}h0` : d;
}).join("");

export function createStrokes({ maxStrokes = MAX_STROKES, maxPoints = MAX_POINTS } = {}) {
  let items = []; // replaced on every change, never changed in place
  const done = []; // what undo takes back: {kind, before: the items, or null for one stroke more}
  let current = null; // the stroke being drawn
  let count = 0; // of the points of items and current
  let ids = 0;
  let revision = 0;

  const change = (next) => {
    items = next;
    count = current ? current.points.length / 2 : 0; // undo and clear can come in the middle of a stroke
    for (const s of items) count += s.points.length / 2;
    revision++;
  };

  return {
    get items() { return items; },
    get current() { return current; },
    get revision() { return revision; }, // of items; a stroke counts when it has ended
    get canUndo() { return done.length > 0; },

    // begin starts a stroke at a point of the paper. It returns whether there is room for one.
    begin(x, y) {
      if (current || items.length >= maxStrokes || count >= maxPoints) return false;
      current = { id: ++ids, points: [onPaper(x), onPaper(y)] };
      count++;
      return true;
    },

    // extend draws on to a point. It returns false when the point has no room; the stroke stays as it was.
    extend(x, y) {
      if (!current) return false;
      const { points } = current;
      const [px, py] = [onPaper(x), onPaper(y)];
      if (Math.hypot(px - points.at(-2), py - points.at(-1)) < STEP) return true;
      if (count >= maxPoints) return false;
      points.push(px, py);
      count++;
      return true;
    },

    // end keeps the stroke, cancel drops it.
    end() {
      if (!current) return;
      const stroke = current;
      current = null;
      done.push({ kind: "stroke", before: null });
      change([...items, stroke]);
    },
    cancel() {
      if (!current) return;
      count -= current.points.length / 2;
      current = null;
    },

    // clear and remove take strokes away; undo brings them back, at their places.
    clear() {
      if (!items.length) return;
      done.push({ kind: "clear", before: items });
      change([]);
    },
    remove(gone) {
      const rest = items.filter((s) => !gone.includes(s.id));
      if (rest.length === items.length) return;
      done.push({ kind: "remove", before: items });
      change(rest);
    },

    // undo takes back the last stroke, clear or remove, and returns which it was, or null.
    undo() {
      const last = done.pop();
      if (!last) return null;
      change(last.before ?? items.slice(0, -1));
      return last.kind;
    },
  };
}
