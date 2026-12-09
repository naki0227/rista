# 作業報告: 空間エディタの編集の核（ADR 0017 段階 5 の一部、試案）

- 日時: 2026-12-09T03:58Z（作業環境の `date -u`）
- ブランチ: `claude/editor-core`（`claude/debug-call-identity` の上）

## 目的

Phase 3 の終了条件は「小さな術式を描いて実行できる、回転/拡大縮小・再保存で意味が保たれる」。編集の操作と undo が無いと描けない。ファイルの入れ物（ADR 0017 Q1）はオーナーの判断待ちなので、それに頼らない DOM なしの編集の核を、ページの今の魔法陣のデータの上に作る。

## 変更

- `web/editor/structure.mjs`・`ops.mjs`・`history.mjs`（新規）。
- `scripts/check-editor.mjs`（新規）。`tools/check.sh` に `node --check` と実行を足した。
- `scripts/build-wasm.sh`: `web/editor/` を `dist/editor/` に写す。
- ADR 0017 に「段階 5（一部）で実装したこと」、TODO。

## 理由・代替

- 図を毎回コピーして返す（`structuredClone`）。履歴は図そのものを持つだけで済み、操作の逆を一つずつ書かなくてよい。図は最大 1000 円・1000 区切りなので、コピーの費用は小さい。
- 規則の判定は `geometry.mjs`（Go と同じ例で確かめ済み）を使い、別に書かない。
- 構造の操作（`insertHeader`・`insertElse`・`moveStep`）は画面ができるまで作らない。要るかは画面で決める。

## 影響

- ページの画面・WASM は変えていない。`dist/editor/` に 3 ファイルが増えるだけ（ページはまだ読まない）。
- 主の TinyGo の WASM: 441,347 バイトのまま。

## 検証

- `node scripts/check-editor.mjs dist`: `{"drawings":13,"checks":209,"applied":11518,"refused":3482}`、約 26 秒。
- 変異: `structure.mjs` の読み順の隙間を 0 にする、または円の接触を見ないと落ちる。
- `sh tools/check.sh`: 通過。

## 未確認

- 標準 Go の WASM（`dist-go`）での `check-editor.mjs`（JS は同じで、WASM は幾何の誤りの有無だけに使う。CI の時間のため `dist` だけ）。
- 画面での使い勝手（段階 6）。ファイルへの保存（Q1）。
- 共通知識 Vault は参照も更新もしていない（この環境では使えない）。

## 次回の最初のファイル・コマンド

- 段階 6 の画面 `web/editor/view.mjs` を `web/circle.mjs` の `renderCircle` の上に重ねる。`node scripts/check-editor.mjs dist`。
