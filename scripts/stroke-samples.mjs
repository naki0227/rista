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

// band is n letters that stand between the distances from and to from the centre, turned with the ring: a stave
// with a twig, as most runes have. They go clockwise from the angle deg on.
export function band(cx, cy, from, to, deg, n = 4, step = 5) {
  const at = (r, d) => [cx + r * Math.sin((d * Math.PI) / 180), cy - r * Math.cos((d * Math.PI) / 180)];
  return Array.from({ length: n }, (_, i) => deg + i * step).flatMap((d) => [[...at(from, d), ...at(to, d)], [...at(to, d), ...at((from + 2 * to) / 3, d + step / 2)]]);
}

// doubled is a circle with two lines and ᛭ between them; the inner one is at the part inner of its radius.
export const doubled = (cx, cy, r, inner = 0.77) => [ring(cx, cy, r), ring(cx, cy, inner * r), ...start(cx, cy, ((1 + inner) / 2) * r, 0.07 * r)];

// nestedBand is a program in the manner of the owner's picture: two lines, letters between them, and two circles
// with two lines inside. r1 is strokes 0–3 and has three texts of 3 letters, 6 strokes each: 4–9, 10–15, 16–21.
export const nestedBand = (cx = 500, cy = 500, r = 440) => [
  ...doubled(cx, cy, r),
  ...[45, 200, 250].flatMap((deg) => band(cx, cy, 0.82 * r, 0.94 * r, deg, 3)),
  ...[80, 280].flatMap((deg) => {
    const [x, y] = [cx + 0.5 * r * Math.sin((deg * Math.PI) / 180), cy - 0.5 * r * Math.cos((deg * Math.PI) / 180)];
    return [...doubled(x, y, 0.2 * r), ...band(x, y, 0.16 * r, 0.19 * r, 120, 3, 8)];
  }),
];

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
