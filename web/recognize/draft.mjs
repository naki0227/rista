// The state of the confirmation screen (ADR 0020, 段階 2), without DOM: a reading, what the gate said about
// it, and which elements a person has confirmed. A diagram comes out of it only when the gate has answered
// about exactly the present texts without a reject and every element is confirmed (D0020-1).
// scripts/check-recognize-screen.mjs checks these rules.
import { readingOrder } from "./order.mjs";

const point = ({ x, y }) => ({ x, y });
const texts = (list) => list.map(({ id, x, y, text }) => ({ id, x, y, text }));

// plain copies the parts of a diagram that the gate reads. Names it ignores are left out, so nothing the
// person was not shown reaches the run.
function plain({ circles, rects }) {
  const d = {
    circles: circles.map((c) => ({
      ...(c.id === undefined ? {} : { id: c.id }), label: c.label ?? "",
      center: point(c.center), radius: c.radius, start: point(c.start), segments: texts(c.segments),
    })),
  };
  if (rects) d.rects = rects.map((r) => ({ id: r.id, label: r.label, corners: r.corners.map(point), fields: texts(r.fields) }));
  return d;
}

const fieldOf = (row) => (row.kind === "circle" || row.kind === "rect" ? "label" : "text");

// unseen lists the characters of text that a person cannot see or cannot tell from a plain space: controls,
// line breaks, format characters, those that Unicode lets a font leave out (fillers, variation selectors), the
// other spaces and the empty braille pattern. The gate refuses those that turn the direction of a text around,
// but in a string not the rest. Letters that look like others (Cyrillic а) are not listed.
export function unseen(text) {
  const found = text.match(/(?! )[\p{Cc}\p{Cf}\p{Z}\p{Default_Ignorable_Code_Point}\u2800]/gu) ?? [];
  return [...new Set(found)].map((c) => `U+${c.codePointAt(0).toString(16).toUpperCase().padStart(4, "0")}`);
}

// createDraft holds a reading that the gate has read (its answer was not {error}). The caller hands every
// answer to answered with the revision that it was asked about; an answer about older texts is ignored.
//
// phase is "checking" (no answer about the present texts), "ready", "rejected", "error" (the texts are not
// a reading any more) or "failed" (the gate could not run). Only in "ready" can an element be confirmed.
export function createDraft(given) {
  const diagram = plain(given.diagram);
  const rows = readingOrder(diagram);
  const byKey = [...rows].sort((a, b) => a.key - b.key);
  const alternatives = new Map(Object.entries(given.alternatives ?? {}));
  for (const row of rows) {
    // What the recognizer read and its other candidates; the list stays while the text changes.
    const others = alternatives.get(row.id);
    row.candidates = others ? [...new Set([row.item[fieldOf(row)], ...others])] : [];
    row.reasons = [];
    row.doubts = [];
  }
  const confirmed = new Map(); // key -> what the element showed when it was confirmed
  let revision = 0;
  let phase = "checking";
  let answer = null; // the last answer that is not an error
  let problem = "";

  const textOf = (row) => row.item[fieldOf(row)];
  // A circle or a rectangle is confirmed with what is directly in it and its order.
  const shown = (row) => JSON.stringify([
    textOf(row), row.reasons, row.doubts.map((d) => [d.kind, d.at]), rows.filter((r) => r.parent === row.key).map(textOf),
  ]);
  const drop = (keys) => keys.filter((key) => confirmed.delete(key)).length;

  function refuse(why) {
    phase = "error";
    problem = why;
    return 0;
  }

  return {
    rows,
    textOf,
    get revision() { return revision; },
    get phase() { return phase; },
    get problem() { return problem; },
    get verdict() { return phase === "ready" || phase === "rejected" ? answer.verdict : null; },
    get program() { return phase === "ready" ? answer.program : ""; },
    get doubts() { return rows.flatMap((r) => r.doubts); },
    get left() { return rows.length - confirmed.size; },
    get diagram() { return diagram; }, // for drawing only; runnable() is what may run
    isConfirmed: (key) => confirmed.has(key),

    // reading is what the gate is asked about now. The other candidates go along: when a person has taken
    // one, what the recognizer read becomes a candidate.
    reading() {
      const others = new Map(alternatives);
      for (const row of rows) if (row.candidates.length) others.set(row.id, row.candidates.filter((t) => t !== textOf(row)));
      return { diagram, sigma: given.sigma, alternatives: Object.fromEntries(others), doubts: given.doubts ?? [] };
    },

    // setText writes the text of an element. Its confirmation and that of the shape around it are gone at
    // once, and nothing can be confirmed or run until the gate has answered. It returns how many went.
    setText(key, text) {
      const row = byKey[key];
      if (textOf(row) === text) return 0;
      row.item[fieldOf(row)] = text;
      revision++;
      phase = "checking";
      return drop([key, row.parent]);
    },

    // answered takes the gate's answer about revision asked. It returns how many confirmations went: those
    // of the elements about which the gate now says something else. null means that the answer was too old.
    answered(asked, result) {
      if (asked !== revision) return null;
      if (typeof result?.error === "string") return refuse(result.error);
      const list = result?.elements;
      const fits = Array.isArray(list) && list.length === byKey.length && byKey.every((r) => list[r.key].id === r.id && list[r.key].kind === r.kind);
      if (!fits || !["accept", "confirm", "reject"].includes(result.verdict)) return refuse("the answer is not about this reading");
      answer = result;
      problem = "";
      for (const row of rows) {
        row.reasons = list[row.key].reasons;
        row.doubts = result.doubts.filter((d) => d.id === row.id && (d.kind === "missing") === (fieldOf(row) === "label"));
      }
      if (result.verdict === "reject") {
        phase = "rejected";
        problem = result.reason;
        return drop(rows.filter((r) => r.reasons.length).map((r) => r.key));
      }
      phase = "ready";
      return drop(rows.filter((r) => confirmed.has(r.key) && confirmed.get(r.key) !== shown(r)).map((r) => r.key));
    },

    // failed says that the gate could not answer about revision asked.
    failed(asked, why) {
      if (asked !== revision) return;
      phase = "failed";
      problem = why;
    },

    // confirm sets or clears the confirmation of one element. It returns whether the element is confirmed.
    confirm(key, on = true) {
      if (on && phase === "ready") confirmed.set(key, shown(byKey[key]));
      if (!on) confirmed.delete(key);
      return confirmed.has(key);
    },

    // runnable is a copy of the confirmed diagram, or null while anything is missing.
    runnable() {
      if (phase !== "ready" || rows.length === 0 || !rows.every((r) => confirmed.get(r.key) === shown(r))) return null;
      return structuredClone(diagram);
    },
  };
}
