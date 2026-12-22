// The two panels of recognition (ADR 0020, 試案): drawing (draw.mjs) and the confirmation screen (view.mjs), which
// share the WASM of the recognizer and the gate. It is fetched when one of them is first used.
import { attachDrawing } from "./draw.mjs";
import { createGate } from "./gate.mjs";
import { attachConfirmation } from "./view.mjs";

// attachRecognition wires the panels draw and root; the rest is as in view.mjs.
export function attachRecognition({ draw, root, wasmURL, rista, stdin, show }) {
  const gate = createGate(wasmURL);
  attachDrawing({ root: draw, gate, confirmation: attachConfirmation({ root, gate, rista, stdin, show }) });
}
