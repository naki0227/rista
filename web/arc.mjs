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
const NARROW = " .,:;'`|!ijlI()[]{}᛫᛬ᛁ‘’‚‹›";
const WIDE = "mwMW@%ᛗᛞᛥ᛭ЖМФШЩЫЮжмфшщыюÆŒæœ©®";

// width is the room of one character, in letters. It is a table and not a measure of the font, so that Node, the
// Go copy (internal/recogeval/arc.go) and every browser place the texts alike whatever font has the runes.
export function width(ch) {
  const c = ch.codePointAt(0);
  if (c >= 0x300 && MARKS.some(([a, b]) => c >= a && c <= b)) return 0;
  if (NARROW.includes(ch)) return 0.42;
  if (WIDE.includes(ch)) return 0.95;
  if (c >= 0x1100 && !(c >= 0x1680 && c < 0x2010)) return 1.1; // dashes, signs, CJK, fullwidth letters, emoji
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
// the others, though the ring has room when its statements are spread. Nothing is cut, and by
// the table of width no text reaches the next but at the smallest size, TINY; a font whose letters are wider than
// the table can let neighbours of one text touch.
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
// middle from ᛭, in degrees, for a text of ringPlan. With run more than 1, so many of them stand together: each
// is an element of the page, and a drawing with more than LETTERS of them (a file may hold 1 MiB) would stop it.
// Letters of such drawings are far too small for the bend to be seen, and nothing is left out.
const LETTERS = 12000;
export const runOf = (chars) => Math.max(1, Math.ceil(chars / LETTERS));
const together = typeof Intl.Segmenter === "function" ? new Intl.Segmenter("und", { granularity: "grapheme" }) : null;
export function letters({ text, at, size }, run = 1) {
  let from = BEFORE;
  const deg = (em) => at + (em * size * 180) / Math.PI;
  const out = [];
  const all = together ? Array.from(together.segment(text), (g) => g.segment) : Array.from(text);
  for (let i = 0; i < all.length; i += run) {
    const ch = run === 1 ? all[i] : all.slice(i, i + run).join("");
    const w = advance(ch);
    if (ch.trim() !== "") out.push({ ch, at: deg(from + w / 2) });
    from += w;
  }
  return { letters: out, end: deg(from) };
}

// lines breaks a signature for the centre of a circle, after a space, "(" or "᛫", into the fewest lines whose
// letters are enough in a disc of radius 1, or else those with the largest letters. It returns {lines, size}. It
// runs at every redraw: each part is measured once, and a break that is too high for a better size ends the search.
const PARTS = 4000; // more are joined first
export function lines(signature, enough) {
  let parts = signature.match(/[^\s(᛫]*[(᛫]*\s*/gu).filter((p) => p !== "");
  const run = Math.ceil(parts.length / PARTS);
  if (run > 1) parts = Array.from({ length: Math.ceil(parts.length / run) }, (_, i) => parts.slice(i * run, (i + 1) * run).join(""));
  const wide = parts.map((p) => ({ all: advance(p), bare: advance(p.trimEnd()) }));
  let best = { from: [0], size: 0 };
  for (let limit = wide.reduce((sum, w) => sum + w.all, 0); limit > 0 && best.size < enough; limit -= Math.max(1, limit / 20)) {
    const from = []; // the first part of each row, and
    const widths = []; // the width of each row without the space at its end
    let sum = 0;
    wide.forEach(({ all, bare }, i) => {
      if (i === 0 || sum + bare > limit) {
        from.push(i);
        widths.push(0);
        sum = 0;
      }
      if (bare > 0) widths[widths.length - 1] = sum + bare;
      sum += all;
    });
    const high = (k) => Math.abs(k - (widths.length - 1) / 2) * LINE + 0.5;
    if (high(0) * best.size >= 1) break; // narrower rows are only more
    const far = widths.reduce((max, w, k) => Math.max(max, Math.hypot(w / 2, high(k))), 0);
    if (1 / far > best.size) best = { from, size: 1 / far };
  }
  return { lines: best.from.map((i, k) => parts.slice(i, best.from[k + 1]).join("").trimEnd()), size: best.size };
}
export const LINE = 1.2;

// roomAt is the radius of the disc around p that no band of the circles inside enters, within the ring.
const roomAt = (circle, inside, p) =>
  inside.reduce(
    (room, c) => Math.min(room, Math.hypot(c.center.x - p.x, c.center.y - p.y) - c.radius * (1 + TOLERANCE)),
    (1 - TOLERANCE) * circle.radius - Math.hypot(p.x - circle.center.x, p.y - circle.center.y),
  );

// labelPlan says where the signature of circle stands: {lines, size, center, place}. It stands at the centre. Where
// a circle inside leaves too little room there (its letters would be under LABEL_MIN of the radius, or as small
// as the signature is anyway), it stands "beside", in the widest free place; without one it stands at the centre,
// "over" what is inside, and never smaller. What it means does not depend on its place.
const LABEL_MAX = 0.13;
export const LABEL_MIN = 0.04; // every signature of the examples has more
export function labelPlan(circle, inside) {
  const r = circle.radius;
  const text = String(circle.label);
  const within = (center) => {
    const room = Math.max(roomAt(circle, inside, center), r * 1e-3);
    const { lines: rows, size } = lines(text, (LABEL_MAX * r) / room);
    return { lines: rows, size: Math.min(LABEL_MAX * r, size * room), center };
  };
  const all = lines(text, LABEL_MAX / (1 - TOLERANCE));
  const least = r * Math.min(LABEL_MIN, 0.4 * all.size);
  const centre = within(circle.center);
  if (centre.size >= least) return { ...centre, place: "centre" };
  let free = circle.center;
  for (let far = 0.1; far < 0.8; far += 0.05) {
    for (let deg = 0; deg < 360; deg += 10) {
      const p = { x: circle.center.x + far * r * Math.sin(rad(deg)), y: circle.center.y - far * r * Math.cos(rad(deg)) };
      if (roomAt(circle, inside, p) > roomAt(circle, inside, free)) free = p;
    }
  }
  const beside = within(free);
  if (beside.size >= least) return { ...beside, place: "beside" };
  return { lines: all.lines, size: least, center: circle.center, place: "over" };
}
