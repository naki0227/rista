// Where the step debugger has paused (ADR 0018, 段階 3): the elements of a drawn magic circle and
// the words that tell the position. Positions are {unit, line, col} (cmd/rista-wasm/debug.go): in a
// run of a circle, unit is the ID of a segment and line and col count within its text; in linear
// source, unit is "" and line and col count in the whole text (col in code points). Kept free of
// the WASM so that it can be tested alone.

const CURRENT = "current";

// segments returns the drawn elements of the segment unit (web/circle.mjs gives each anchor and text
// the segment's data-id). Circles carry data-id too, so only anchors and texts are looked at; IDs
// are compared as strings, never put into a selector.
export function segments(svg, unit) {
  if (!svg || typeof unit !== "string" || unit === "") return [];
  return [...svg.querySelectorAll(".anchor[data-id], .text[data-id]")].filter((e) => e.dataset.id === unit);
}

// highlight marks the segment unit as the current statement and unmarks every other; with no unit
// it only unmarks. It returns how many elements it marked.
export function highlight(svg, unit) {
  if (!svg) return 0;
  for (const e of svg.querySelectorAll(`.${CURRENT}`)) e.classList.remove(CURRENT);
  const found = segments(svg, unit);
  for (const e of found) e.classList.add(CURRENT);
  return found.length;
}

// segmentText finds the text of the segment id in magic-circle data ({circles} or one circle).
export function segmentText(diagram, id) {
  const circles = Array.isArray(diagram?.circles) ? diagram.circles : [diagram];
  for (const circle of circles) {
    const s = circle?.segments?.find?.((seg) => String(seg?.id) === id);
    if (s) return String(s.text);
  }
  return null;
}

// lineText is line n (1-based) of text, or null. Lines end at \n, as the lexer counts them.
export function lineText(text, n) {
  const lines = String(text).split("\n");
  return Number.isInteger(n) && n >= 1 && n <= lines.length ? lines[n - 1].replace(/\r$/, "") : null;
}

// where tells pos in words. program is what the session runs: {kind: "source", text} or
// {kind: "circle", diagram}. The statement's own text follows when it can be found.
export function where(pos, program) {
  if (!pos) return "—";
  const at = `${pos.line}:${pos.col}`;
  if (pos.unit) {
    const text = program?.kind === "circle" ? segmentText(program.diagram, pos.unit) : null;
    return `区切り ${pos.unit}（${at}）${text === null ? "" : ` 「${text.trim()}」`}`;
  }
  const line = program?.kind === "source" ? lineText(program.text, pos.line) : null;
  return `行 ${pos.line}・列 ${pos.col}${line === null ? "" : ` 「${line.trim()}」`}`;
}
