// The texts along the ring of a magic circle (docs/adr/0017-spatial-editor.md, 2026-12-22, 試案): how wide a
// text is, how much of the ring it gets, and how large its letters are. No DOM: web/layout.mjs places the
// statements with it, web/circle.mjs draws them, and the editor tells which text has too little room.
//
// A text begins at its anchor and runs clockwise in the band just outside the ring line, up to the next anchor
// or the start marker. The band is at most BAND × TEXT_MAX of the radius wide, so it stays inside the 15% that
// no other circle may enter (geometry.mjs TOLERANCE), in every drawing whose reading is clear.
import { TOLERANCE, clockwiseDeg } from "./geometry.mjs";

// Sizes of letters are fractions of the radius of their ring.
export const TEXT_MAX = 0.1;
export const READABLE = 0.045; // smaller only where the whole ring has no room for more
export const BAND = 1.36; // the width of the band, in letters
const BEFORE = 0.4; // between an anchor and its text, and
const AFTER = 0.7; // between a text and what comes next, both in letters
const MARKER_DEG = 10; // kept free before the start marker

const rad = (deg) => (deg * Math.PI) / 180;

// Combining marks and joiners: they stand on the letter before them.
const MARKS = [[0x300, 0x36f], [0x1ab0, 0x1aff], [0x1dc0, 0x1dff], [0x200b, 0x200d], [0x20d0, 0x20ff], [0x3099, 0x309a], [0xfe00, 0xfe0f], [0xfe20, 0xfe2f]];
const NARROW = " .,:;'`|!ijlI()[]{}᛫᛬ᛁ";
const WIDE = "mwMW@%ᛗᛞᛥ᛭";

// width is the room of one character, in letters. It is a table and not a measure of the font, so that Node, the
// Go copy (internal/recogeval/arc.go) and every browser place the texts alike whatever font has the runes.
export function width(ch) {
  const c = ch.codePointAt(0);
  if (MARKS.some(([a, b]) => c >= a && c <= b)) return 0;
  if (NARROW.includes(ch)) return 0.42;
  if (WIDE.includes(ch)) return 0.95;
  if (c >= 0x1100 && !(c >= 0x1680 && c <= 0x2fff)) return 1.1; // CJK, fullwidth letters, emoji
  return c >= 0x41 && c <= 0x5a ? 0.74 : 0.66;
}

export function advance(text) {
  let sum = 0;
  for (const ch of text) sum += width(ch);
  return sum;
}

// need is the room of a text with the space around it.
export const need = (text) => BEFORE + advance(text) + AFTER;

// fit is the largest size at which text fits in gap degrees; the last text of a ring ends before the marker.
export function fit(text, gap, last) {
  return rad(last ? gap - Math.min(MARKER_DEG, gap * 0.3) : gap) / need(text);
}

// share spreads the items of a ring over it: needs has the need of each text and null for a circle or a
// rectangle, which counts as child letters. It returns the angle of each item. The ring is shared by need, with
// APART letters more for every text, so that the space after a short one is wider than one between two words; every
// item gets at least FLOOR_DEG (or an even part of the ring, when there are too many). FRONT_DEG is from the start
// marker to the first item. People draw what they see on the page: with less room (APART 0, FRONT_DEG 15 or 30) the
// recognizer of pen strokes joined short texts, and took a text for a part of ᛭, more often (TestBenchStrokes).
const APART = 12;
const FRONT_DEG = 40;
const FLOOR_DEG = 5;
export function share(needs, child) {
  const front = Math.min(FRONT_DEG, 360 / (needs.length + 1));
  const floor = Math.min(FLOOR_DEG, front);
  const back = Math.min(MARKER_DEG, Math.max(0, 360 - front - floor * needs.length)); // from the last item to the marker
  const weights = needs.map((w) => (w === null ? child : w + APART));
  // Those that need less than the floor get it, and the others share what is left; that can put more under it.
  const low = weights.map(() => false);
  let each = 0; // degrees a letter
  for (let more = true; more; ) {
    more = false;
    let left = 360 - front - back;
    let total = 0;
    weights.forEach((w, i) => (low[i] ? (left -= floor) : (total += w)));
    each = total > 0 ? left / total : 0;
    weights.forEach((w, i) => {
      if (!low[i] && w * each < floor) low[i] = more = true;
    });
  }
  let from = front;
  return weights.map((w, i) => {
    const slot = low[i] ? floor : w * each;
    const at = needs[i] === null ? from + (slot - floor) / 2 : from;
    from += slot;
    return at;
  });
}

// fits is the size at which every text fits, up to TEXT_MAX: texts has the text of each item or null, at their
// angles in reading order.
export function fits(texts, at) {
  let size = TEXT_MAX;
  texts.forEach((text, i) => {
    if (text !== null) size = Math.min(size, fit(text, (at[i + 1] ?? 360) - at[i], i === texts.length - 1));
  });
  return size;
}

export const CHILD_WEIGHTS = [4, 8, 16, 32];

// ringPlan says how the texts of circle are drawn; inside are the centres of the circles and rectangles in it.
// size is the size of the letters of the ring, texts has for each statement (in reading order) its angle from
// ᛭, its own size and tight: it has so little room before the next anchor that its letters are smaller than
// the others, though the ring has room when its statements are spread. Nothing is cut, and nothing overlaps but
// tight letters at the smallest size, TINY.
const TINY = 0.001;
export function ringPlan(circle, inside = []) {
  const angle = (p) => clockwiseDeg(circle.center, circle.start, p);
  const items = [
    ...circle.segments.filter((s) => Number.isFinite(s?.x) && Number.isFinite(s?.y)).map((s) => ({ s, text: String(s.text), at: angle(s) })),
    ...inside.map((p) => ({ s: null, text: null, at: angle(p) })),
  ].sort((a, b) => a.at - b.at);
  const texts = items.filter((t) => t.s);
  const spread = share(items.map((t) => (t.s ? need(t.text) : null)), CHILD_WEIGHTS.at(-1));
  const floor = Math.min(READABLE, 0.9 * fits(items.map((t) => t.text), spread));
  texts.forEach((t, i) => (t.fit = fit(t.text, (texts[i + 1]?.at ?? 360) - t.at, i === texts.length - 1)));
  const size = Math.min(TEXT_MAX, ...texts.map((t) => t.fit).filter((f) => f >= floor));
  return { size, texts: texts.map(({ s, text, at, fit }) => ({ s, text, at, size: Math.max(TINY, Math.min(size, fit)), tight: fit < floor })) };
}

// letters splits text into what stands together (a letter with its marks) and gives each the angle of its
// middle from ᛭, in degrees, for a text of ringPlan.
const together = typeof Intl.Segmenter === "function" ? new Intl.Segmenter("und", { granularity: "grapheme" }) : null;
export function letters({ text, at, size }) {
  let from = BEFORE;
  const deg = (em) => at + (em * size * 180) / Math.PI;
  const out = [];
  for (const ch of together ? Array.from(together.segment(text), (g) => g.segment) : text) {
    const w = advance(ch);
    if (ch.trim() !== "") out.push({ ch, at: deg(from + w / 2) });
    from += w;
  }
  return { letters: out, end: deg(from) };
}

// lines breaks a signature for the centre of a circle, after a space, "(" or "᛫", into the fewest lines whose
// letters are enough in a disc of radius 1, or else those with the largest letters. It returns {lines, size}.
export function lines(signature, enough) {
  const parts = signature.match(/[^\s(᛫]*[(᛫]*\s*/gu).filter((p) => p !== "");
  const total = advance(signature);
  let best = { lines: [signature], size: 0 };
  for (let limit = total; limit > 0 && best.size < enough; limit -= Math.max(1, total / 40)) {
    const rows = [];
    for (const p of parts) {
      if (rows.length && advance((rows.at(-1) + p).trimEnd()) <= limit) rows[rows.length - 1] += p;
      else rows.push(p);
    }
    const far = Math.max(...rows.map((row, i) => Math.hypot(advance(row.trimEnd()) / 2, Math.abs(i - (rows.length - 1) / 2) * LINE + 0.5)));
    if (1 / far > best.size) best = { lines: rows.map((row) => row.trimEnd()), size: 1 / far };
  }
  return best;
}
export const LINE = 1.2;

// centreRoom is the radius of the disc around the centre of circle that no band of the circles inside enters.
export function centreRoom(circle, inside) {
  return Math.min(0.85 * circle.radius, ...inside.map((c) => Math.hypot(c.center.x - circle.center.x, c.center.y - circle.center.y) - c.radius * (1 + TOLERANCE)));
}
