// The words of the editor screen for a refusal (docs/adr/0017-spatial-editor.md, 段階 6, 試案). The
// operations say what is wrong in English, as the Go side does; detail (structure.mjs EditError) says by
// how much, and here becomes what to change. No DOM.
const MEASURE = { angle: "角度", distance: "距離" };

// refusal words an EditError: its message and, when it has detail, the value and how far it must go.
export function refusal(error) {
  const d = error.detail;
  if (!d) return `できません — ${error.message}`;
  const unit = d.measure === "angle" ? "°" : "";
  const fix = d.bound === "min" ? `${d.limit}${unit} 以上あけてください` : `${d.limit}${unit} 以内にしてください`;
  return `できません — ${error.message}（${MEASURE[d.measure] ?? d.measure} ${d.value}${unit}。${fix}）`;
}
