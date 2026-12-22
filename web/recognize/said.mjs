// What the confirmation screen says about a draft (web/recognize/view.mjs; ADR 0020, 段階 2), without DOM.
import { nameOf } from "./row.mjs";

export const EARLY = "検査が終わる前に押した「確認した」は、受け付けていません。";

// answerText is what the gate said about draft, as {text, error}. early tells whether 確認した was pressed before
// the answer, and cancelled how many confirmations went with a change.
export function answerText(draft, early, cancelled) {
  const went = `${early ? EARLY : ""}${cancelled ? `書き換えで確認を ${cancelled} 個取り消しました。` : ""}`;
  if (draft.phase === "error") return { text: `${went}この読み取りは読めません — ${draft.problem}`, error: true };
  const asked = draft.rows.filter((r) => r.reasons.length);
  if (draft.phase === "rejected") {
    const names = asked.map(nameOf).join("、");
    return { text: `${went}この読み取りは実行できません${names ? `（${names}）` : ""} — ${draft.problem}`, error: true };
  }
  const found = asked.length ? `自動の検査で、疑いのある要素が ${asked.length} 個見つかりました。` : "自動の検査では疑いが見つかりませんでした。見落としが無いという意味ではありません。";
  return { text: `${went}${found}図と見比べて、残り ${draft.left} 個を確かめてください。`, error: false };
}

// leftText says what is still missing before draft can run.
export function leftText({ phase, left, rows }) {
  if (phase !== "ready") return "検査が通るまで、確認も実行もできません。";
  return left > 0 ? `未確認: ${left} 個（全 ${rows.length} 個）。すべて確かめるまで実行できません。` : `${rows.length} 個をすべて確かめました。実行できます。`;
}

// rowOfError finds the element at fault: an error in a drawing starts with its ID, "s2:1:9: integer division by zero".
export const rowOfError = ({ rows }, error) =>
  rows.filter((r) => r.id && error.startsWith(`${r.id}:`)).sort((a, b) => b.id.length - a.id.length)[0];
