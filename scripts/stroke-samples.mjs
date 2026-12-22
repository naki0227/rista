// Strokes for the checks of drawing (scripts/check-recognize-wasm.mjs, scripts/check-draw.mjs and
// scripts/check-draw-browser.mjs), as a person could draw them on the paper of 1000 by 1000 units: each is
// [x, y, x, y, …]. The letters are staves, not runes: the recognizer reads no letters (ADR 0020, D0020-3).

export const line = (x0, y0, x1, y1) => [x0, y0, x1, y1];

// ring is a circle drawn clockwise from the top with n steps; part is how much of it is drawn.
export function ring(cx, cy, r, n = 60, part = 1) {
  const out = [];
  for (let i = 0; i <= n; i++) {
    const a = (i / n) * part * 2 * Math.PI;
    out.push(cx + r * Math.sin(a), cy - r * Math.cos(a));
  }
  return out;
}

// start is the two strokes of ᛭ at the top of a circle.
export const start = (cx, cy, r, h = 0.07 * r) => [line(cx - h, cy - r, cx + h, cy - r), line(cx, cy - r - h, cx, cy - r + h)];

// word is n staves outside a circle from the angle deg on, clockwise, step degrees apart.
export function word(cx, cy, r, deg, n = 4, step = 4) {
  return Array.from({ length: n }, (_, i) => {
    const a = ((deg + i * step) * Math.PI) / 180;
    return line(cx + 1.03 * r * Math.sin(a), cy - 1.03 * r * Math.cos(a), cx + 1.13 * r * Math.sin(a), cy - 1.13 * r * Math.cos(a));
  });
}

// program is a circle with ᛭ and two texts: ring 0, ᛭ 1 and 2, the texts 3–6 and 7–9.
export const program = (cx = 500, cy = 500, r = 340) => [ring(cx, cy, r), ...start(cx, cy, r), ...word(cx, cy, r, 60, 4), ...word(cx, cy, r, 250, 3)];
