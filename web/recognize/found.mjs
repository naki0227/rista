// What the recognizer found in the strokes (ADR 0020, 段階 3, 試案), without DOM: the elements in the order they
// are read, the texts that a person types for them, and what stands in the way. A reading comes out of it only when
// nothing was left unread and no text is blank (recogstroke.Fill has the same rule for the texts). What comes
// out is not confirmed: draft.mjs asks the person about every element after this (D0020-1).
// scripts/check-draw.mjs checks these rules.
import { readingOrder } from "./order.mjs";
import { doubtText, nameOf, numbered } from "./row.mjs";

// Both what Go's strings.TrimSpace and what JavaScript's trim take for a space.
const blank = (text) => /^[\s\u0085]*$/.test(text);

// What a person can do about an issue of a circle. Those in STOPS have no place to begin reading.
const STOPS = {
  "no-start": "に、読み始めの印 ᛭ が見つかりません。円の線の上に、短い線を 2 本、十字に重ねて描いてください。文字とくっつくと読めないので、まわりを空けてください。",
  "many-starts": "に、᛭ に見える十字が 2 つ以上あります。どれが読み始めか分かりません。1 つだけになるように、「1 つ戻す」で戻すか、描き直してください。",
  "same-centre": "の中心が、まわりの円の中心とほとんど同じです。1 つの円を二重の線で描くなら、線は 2 本まで、線の間は半径の 4 分の 1 までにして、᛭ は 1 つだけ描いてください。中の円（ブロック）なら、中心をずらして描いてください。",
};
const NOTES = {
  "doubtful-rings": "は、二重の線で描いた 1 つの円と読みましたが、内側の線は別の円かもしれません。中の円（ブロック）のつもりなら、中心をずらして描き、᛭ も描いてください。",
  "open-ring": "の線に、大きな切れ目があります。1 つの円のつもりか、見てください。",
  "doubtful-start": "の ᛭ は、すぐそばに文字があるか、ほかにも ᛭ に見える十字があるので、違うかもしれません。図の点線の小さい丸の所が読み始めか、見てください。",
  "long-text": "は、円を半分より長く回る 1 つの長い文と読みました。2 つ以上の文のつもりなら、文と文の間を、文字 3 つ分くらい空けて描き直してください。",
  "extra-ink": "の線に、円ではない部分が続いています。円と続けて文字を描いたなら、そこは読んでいません。離して描き直してください。",
};
const DOUBLE = "は、二重の線で描いた 1 つの円と読みました。";
const ADVICE = {
  missing: "2 つの文が 1 つに見えているときは、間を広く空けて描き直してください。",
  extra: "1 つの文が 2 つに分かれているときは、間を詰めて描き直してください。",
};

export const NO_CIRCLE = "円が見つかりません。始めと終わりがつながるように、丸い円を 1 つ描いてください（細長い楕円は読めません）。";
export const LEFTOVER = "どの円や文にもならなかった線です。読んでいない線があると、先へは進めません。消すか、円の線のすぐ外側か、二重の線の間に描き直してください（四角形はまだ読めません）。";

const inTable = (row) => `${row.path} ${nameOf(row)}`;
const areaOf = ({ min, max }) => (max.x - min.x) * (max.y - min.y);
const holds = ({ min, max }, x, y, pad) => x >= min.x - pad && x <= max.x + pad && y >= min.y - pad && y <= max.y + pad;

// createFound holds answer, what gate.mjs read from strokes (not an {error}). texts is a Map that lives longer
// than one reading: a text is kept under the strokes that it was typed for, so an element that is read again
// from the same strokes has it again, and one with another stroke does not.
export function createFound(answer, strokes, texts) {
  const idsOf = (source) => source.strokes.map((i) => strokes[i].id);
  const by = (list) => new Map(list.map((s) => [s.id, s]));
  const [rings, starts, segments, centres] = [answer.rings, answer.starts, answer.segments, answer.centres].map(by);
  const doubles = by(answer.doubles);
  const { diagram, sigma, doubts } = answer.reading;
  const nowhere = { x: NaN, y: NaN };
  const rows = readingOrder({ circles: diagram.circles.map((c) => ({ ...c, start: c.start ?? nowhere })) });
  for (const row of rows) {
    const circle = row.kind === "circle";
    const written = circle ? centres.get(row.id) : segments.get(row.id);
    const source = circle ? rings.get(row.id) : written;
    row.box = { min: source.min, max: source.max };
    row.strokes = [...idsOf(source), ...(circle ? [starts.get(row.id), written] : []).flatMap((s) => (s ? idsOf(s) : []))];
    if (circle) row.lines = doubles.has(row.id) ? [doubles.get(row.id).outer, doubles.get(row.id).inner] : [row.item]; // as it was drawn
    row.needed = written !== undefined;
    row.sameAs = `${row.kind} ${written ? idsOf(written).join(" ") : `without a text ${idsOf(source).join(" ")}`}`;
    row.kept = texts.has(row.sameAs) && !blank(texts.get(row.sameAs));
    row.doubts = doubts.filter((d) => d.id === row.id).map((d) => ({ ...d, text: `${doubtText(row, d)}。${ADVICE[d.kind]}`, ...placeOf(row, d) }));
  }
  const rowOf = (id) => rows.find((r) => r.id === id);
  const leftovers = answer.leftovers.map((l) => ({ strokes: idsOf(l), box: { min: l.min, max: l.max } }));
  // A line at the centre of a circle needs no ᛭ of its own. Letters spaced evenly between two lines are one text.
  const has = (kind, id) => answer.issues.some((i) => i.kind === kind && i.id === id);
  const issues = [
    ...answer.issues.filter((i) => i.kind !== "no-start" || !has("same-centre", i.id)),
    ...diagram.circles.filter((c) => doubles.has(c.id)).flatMap((c) => c.segments.filter((s) => reach(segments.get(s.id).strokes.map((i) => strokes[i]), c.center) > 180)).map((s) => ({ kind: "long-text", id: s.id })),
  ];
  // Circles with two lines are told in one line, which is no warning.
  const pairs = rows.filter((r) => doubles.has(r.id) && !has("doubtful-rings", r.id));
  const plain = (name) => (pairs.length ? [`${pairs.map(name).join("、")} ${DOUBLE}`] : []);
  const said = (table, name = numbered) => issues.filter((i) => table[i.kind]).map((i) => `${name(rowOf(i.id))} ${table[i.kind]}`);
  const problems = [...(answer.noCircle ? [NO_CIRCLE] : []), ...said(STOPS)];
  const textOf = (row) => texts.get(row.sameAs) ?? "";
  const blanks = () => rows.filter((r) => r.needed && blank(textOf(r)));

  return {
    rows,
    leftovers, // lines that belong to nothing
    problems, // the other reasons to stop, in words
    notes: said(NOTES), // what does not stop but must be seen
    plain: plain(numbered), // how it was read, where nothing is in doubt
    tableNotes: [said(NOTES, inTable), plain(inTable)].flat(), // both, named as in the table of view.mjs
    blocked: problems.length + leftovers.length > 0,
    rowOf,
    textOf,
    blanks,
    // hasField: a circle with nothing at its centre needs no text, but may have got one on the confirmation screen.
    hasField: (row) => row.needed || !blank(textOf(row)),
    setText: (id, text) => void texts.set(rowOf(id).sameAs, text),

    // at returns the element that a press at a point of the paper means, or null: the smallest text whose lines
    // are there, else the circle whose line is near, else the smallest circle around the point.
    at(x, y) {
      const small = (list, size) => list.sort((a, b) => size(a) - size(b))[0] ?? null;
      const from = (l) => Math.hypot(x - l.center.x, y - l.center.y) - l.radius;
      const off = (r) => r.lines.map(from).sort((a, b) => Math.abs(a) - Math.abs(b))[0];
      const circles = rows.filter((r) => r.kind === "circle");
      return small(rows.filter((r) => r.kind === "segment" && holds(r.box, x, y, 12)), (r) => areaOf(r.box))
        ?? small(circles.filter((r) => Math.abs(off(r)) < 25), (r) => Math.abs(off(r)))
        ?? small(circles.filter((r) => from(r.lines[0]) < 0), (r) => r.item.radius);
    },

    // fill returns the reading with the texts for the gate, or null while something stands in the way.
    fill() {
      if (problems.length + leftovers.length + blanks().length > 0) return null;
      const text = (id) => textOf(rowOf(id));
      const circles = diagram.circles.map((c) => ({ ...c, label: text(c.id), segments: c.segments.map((s) => ({ ...s, text: text(s.id) })) }));
      return structuredClone({ diagram: { circles }, sigma, doubts });
    },
  };
}

// placeOf is the point of a doubt: at a text, or at the part at of the way round its circle from the start.
function placeOf({ kind, item }, { at = 0 }) {
  if (kind !== "circle") return { x: item.x, y: item.y };
  const [a, dx, dy] = [at * 2 * Math.PI, item.start.x - item.center.x, item.start.y - item.center.y];
  return { x: item.center.x + dx * Math.cos(a) - dy * Math.sin(a), y: item.center.y + dx * Math.sin(a) + dy * Math.cos(a) };
}

// reach is how far lines go round center, in degrees: all the way but the widest gap between their points.
function reach(lines, center) {
  const angles = lines.flatMap(({ points: p }) => Array.from({ length: p.length / 2 }, (_, i) => Math.atan2(p[2 * i + 1] - center.y, p[2 * i] - center.x))).sort((a, b) => a - b);
  const gaps = angles.map((a, i) => (i ? a - angles[i - 1] : a + 2 * Math.PI - angles.at(-1)));
  return 360 - (Math.max(...gaps) * 180) / Math.PI;
}
