// The magic-circle file (docs/adr/0017-spatial-editor.md, 決定 2・3・4, 段階 5). The owner answered (2026-12-10):
// the container is JSON with the extension .ristc (Q1); a file must name its pack, "auto" is refused, and a
// pack that differs from the one the reader was asked for is an error, not an override (Q2); and the format
// may come in as 試案 before the paper experiment (Q14). Version 0 is "experimental": no promise of
// compatibility yet (Q3 is open).
//
// A file holds only what the geometry needs (決定 1): format, version, pack, and the circles with their
// segments in the order they were saved; and, only when there are any, the rectangles of STRUCTs with their
// fields under the key "rects" (試案, 2026-12-11; internal/circlefile/rects.go). Parents, reading order and the linear text are derived each
// time. A file is valid apart from the program (決定 2): a draft that does not lower can be saved and
// opened. Saving rounds to 0.01 and refuses, naming the element, when that rounding would change what
// the geometry says (決定 3). No DOM.
//
// Narrower than 決定 2 for now (review, 2026-12-09): a file whose geometry is not clear (circles that touch
// or cross, items closer than 3°) is refused, when opening and when saving, because the editor never keeps
// such a drawing. Drafts with clear geometry that do not lower (no circle, several outermost circles, an
// empty circle) are files. Whether to keep ambiguous drawings in files is the owner's question 6.
import { parents } from "../geometry.mjs";
import { checkText } from "./ops.mjs";
import { EditError, shapes, structure } from "./structure.mjs";

export const FORMAT = "rista-circle";
export const VERSION = 0;
export const EXTENSION = ".ristc";
export const MAX_BYTES = 1 << 20; // as Decode in the Go plan
export const MAX_DEPTH = 50; // internal/spatial maxNesting

const KEYS = { file: ["format", "version", "pack", "circles", "rects"], circle: ["id", "center", "radius", "start", "label", "segments"],
  rect: ["id", "label", "corners", "fields"], point: ["x", "y"], segment: ["id", "x", "y", "text"] };
const REQUIRED = { file: ["format", "version", "pack", "circles"], circle: ["id", "center", "radius", "start", "segments"], rect: KEYS.rect,
  point: KEYS.point, segment: KEYS.segment };

function keys(v, kind, where) {
  if (v === null || typeof v !== "object" || Array.isArray(v)) throw new EditError(`${where}: must be an object`);
  for (const k of Object.keys(v)) if (!KEYS[kind].includes(k)) throw new EditError(`${where}: unknown key "${k}"`);
  for (const k of REQUIRED[kind]) if (!(k in v)) throw new EditError(`${where}: missing key "${k}"`);
}

// parseCircleFile reads the text of a file into {pack, diagram}, or throws EditError. packs is the list of
// the pack IDs the page knows; "auto" is refused (the file must say its pack). expected, when given, is the
// pack the reader works in (the page's choice, or -pack): a file in another pack is refused (Q2).
export function parseCircleFile(text, packs, expected) {
  if (typeof text !== "string") throw new EditError("the file must be text");
  if (new TextEncoder().encode(text).length > MAX_BYTES) throw new EditError(`the file is larger than ${MAX_BYTES} bytes`);
  let data;
  try {
    data = JSON.parse(text);
  } catch (error) {
    throw new EditError(`not JSON: ${error.message}`);
  }
  keys(data, "file", "file");
  if (data.format !== FORMAT) throw new EditError(`format must be "${FORMAT}"`);
  if (!Number.isInteger(data.version) || data.version < 0) throw new EditError("version must be a whole number");
  if (data.version > VERSION) throw new EditError(`version ${data.version} was written by a newer Rista (this one reads ${VERSION})`);
  if (data.pack === "auto") throw new EditError('the pack must be named; "auto" is not allowed in a file');
  if (typeof data.pack !== "string" || !packs.includes(data.pack)) throw new EditError(`unknown pack ${JSON.stringify(data.pack)}`);
  if (expected !== undefined && data.pack !== expected) {
    throw new EditError(`the file is written in pack ${data.pack}, but the page is in pack ${expected}; switch to ${data.pack} first`);
  }
  if (!Array.isArray(data.circles)) throw new EditError("circles must be an array");
  const circles = data.circles.map((c, i) => {
    keys(c, "circle", `circle ${i + 1}`);
    for (const p of ["center", "start"]) keys(c[p], "point", `circle ${c.id}: ${p}`);
    if (!Array.isArray(c.segments)) throw new EditError(`circle ${c.id}: segments must be an array`);
    c.segments.forEach((s, k) => keys(s, "segment", `circle ${c.id}: segment ${k + 1}`));
    if (c.label !== undefined) checkText(c.label);
    for (const s of c.segments) checkText(s.text);
    return c;
  });
  const diagram = { circles };
  if ("rects" in data) diagram.rects = parseRects(data.rects);
  structure(diagram); // IDs, numbers, limits, and geometry that is clear
  checkDepth(diagram);
  return { pack: data.pack, diagram };
}

// parseRects reads the rectangles of a file with the same rules as its circles.
function parseRects(rects) {
  if (!Array.isArray(rects)) throw new EditError("rects must be an array");
  return rects.map((r, i) => {
    keys(r, "rect", `rect ${i + 1}`);
    if (typeof r.id !== "string") throw new EditError(`rect ${i + 1}: the id must be a string`);
    if (typeof r.label !== "string") throw new EditError(`rect ${r.id}: the label must be a string`);
    checkText(r.label);
    if (!Array.isArray(r.corners) || r.corners.length !== 4) throw new EditError(`rect ${r.id}: corners must be an array of 4 points`);
    r.corners.forEach((p, k) => keys(p, "point", `rect ${r.id}: corner ${k + 1}`));
    if (!Array.isArray(r.fields)) throw new EditError(`rect ${r.id}: fields must be an array`);
    r.fields.forEach((f, k) => keys(f, "segment", `rect ${r.id}: field ${k + 1}`));
    for (const f of r.fields) checkText(f.text);
    return r;
  });
}

// checkDepth refuses circles and rectangles nested deeper than MAX_DEPTH, as internal/spatial does.
function checkDepth(diagram) {
  const all = shapes(diagram);
  const of = parents(all);
  for (const c of all) {
    let depth = 1;
    for (let p = of.get(c); p; p = of.get(p)) {
      if (++depth > MAX_DEPTH) throw new EditError(`circle ${c.id}: circles are nested more than ${MAX_DEPTH} deep`);
    }
  }
}

const r2 = (v) => Math.round(v * 100) / 100;
const point = (p) => ({ x: r2(p.x), y: r2(p.y) });

// canonical is the diagram as a file stores it: keys in a fixed order, numbers rounded to 0.01, the saved
// order of circles and segments kept.
function canonical(pack, diagram) {
  return {
    format: FORMAT,
    version: VERSION,
    pack,
    circles: diagram.circles.map((c) => ({
      id: c.id,
      center: point(c.center),
      radius: r2(c.radius),
      start: point(c.start),
      ...(c.label !== undefined && c.label !== "" ? { label: c.label } : {}),
      segments: (c.segments ?? []).map((s) => ({ id: s.id, ...point(s), text: s.text })),
    })),
    ...(diagram.rects?.length ? { rects: diagram.rects.map((r) => ({
      id: r.id,
      label: r.label,
      corners: r.corners.map(point),
      fields: r.fields.map((f) => ({ id: f.id, ...point(f), text: f.text })),
    })) } : {}),
  };
}

// changed names the circles, then the rectangles, whose parent or order differ between two structures:
// "circle a, b and rectangle r", as Quantize in internal/circlefile.
function changed(diagram, a, b) {
  const differs = (id) => a.parent.get(id) !== b.parent.get(id) || JSON.stringify(a.order.get(id)) !== JSON.stringify(b.order.get(id));
  const circles = diagram.circles.map((c) => c.id).filter(differs);
  const rects = (diagram.rects ?? []).map((r) => r.id).filter(differs);
  return [...(circles.length ? [`circle ${circles.join(", ")}`] : []), ...(rects.length ? [`rectangle ${rects.join(", ")}`] : [])].join(" and ");
}

// serializeCircleFile writes the file of a diagram in pack: canonical JSON, two spaces, LF, a final newline.
// The diagram must have clear geometry (what the editor keeps); its rectangles are written after the circles. Saving refuses, naming what changes, when
// rounding to 0.01 would change the structure the geometry gives or make it refuse (決定 3); and what it
// writes must open again (review, 2026-12-09).
export function serializeCircleFile(diagram, pack) {
  if (typeof pack !== "string" || pack === "" || pack === "auto") throw new EditError("the pack must be named");
  const before = structure(diagram);
  const file = canonical(pack, diagram);
  let after;
  try {
    after = structure(file);
  } catch (error) {
    if (!(error instanceof EditError)) throw error;
    throw new EditError(`rounding to 0.01 would refuse the drawing (${error.message}); move that item before saving`);
  }
  const what = changed(diagram, before, after);
  if (what !== "") throw new EditError(`rounding to 0.01 would change how ${what} reads; move its items before saving`);
  const text = `${JSON.stringify(file, null, 2)}\n`;
  parseCircleFile(text, [pack]);
  return text;
}
