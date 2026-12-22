// Readings for trying the confirmation screen (ADR 0020, 段階 2). There is no recognizer yet: a person wrote
// these, with the kinds of mistakes and doubts that one could report.
import { sampleCircle, sampleNested } from "../circle.mjs";

const one = { id: "c", ...sampleCircle };
const withText = (id, text) => ({ ...one, segments: one.segments.map((s) => (s.id === id ? { ...s, text } : s)) });

export const samples = {
  // 7 or 1, and perhaps a statement that was not found.
  doubtful: {
    diagram: { circles: [one] },
    sigma: 0.02,
    alternatives: { s1: ["x := 1 - 3"] },
    doubts: [{ kind: "missing", id: "c", at: 0.5 }],
  },
  // Blocks in a circle, and a statement that may be a stain.
  nested: {
    diagram: sampleNested,
    sigma: 0.01,
    alternatives: { "main-2": ["FOR i < 8"] },
    doubts: [{ kind: "extra", id: "main-3" }],
  },
  // y is not defined, so it is rejected; the other candidate for s3 is right.
  rejected: {
    diagram: { circles: [withText("s3", "print(y)")] },
    sigma: 0.01,
    alternatives: { s3: ["print(x)"] },
  },
};
