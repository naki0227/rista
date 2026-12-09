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

## 追記 2026-12-09T04:11Z（`date -u`）: 独立のレビューで見つかった誤り

別のエージェントによるレビュー（2 つの観点で探し、指摘ごとに再現で裏取り）で、9 件の指摘が本物と確かめられた。どれも「エディタは受け入れたが、WASM（`internal/spatial`）が図を断る」形。

- `structure.mjs` が Go より少なくしか見ていなかった。足した検査（`checkShapes`）: 半径が正、᛭ が円周の上、座標が有限で |v| < 1e7（ADR 0017 決定 2）、ID の形と重なり（円と区切りは同じ名前の空間）、円 1000・区切り 1000。0.01 への丸めで半径が 0 になる、小さな円の ᛭ が丸めで円周から外れる、`scaleAll`・`moveCircle` で無限大になる、を断るようになった。
- 新しい区切り・子の余白（1.5 × 3°）を、頼まれた角度ではなく丸めた後の点で確かめるようにした。
- 新しい ID は円と区切りのすべての名前を避け、正確に数えられない大きな番号は数えない。
- 最上位の円が 2 つ以上・円が無い・空の円は、ADR 0017 決定 2（下ろせない下書きも保存できる）に従って下書きとして残す。`ops.mjs` の頭のコメントが「ページが断る図は残さない」と書いていたのを、「幾何として断られる図は残さない」に直した。
- `check-editor.mjs`: 幾何の誤りを Go の誤りの文の一覧で判定するようにした（前の正規表現は「exactly one outermost circle」などを漏らし、上の誤りを捕まえられなかった）。レビューの再現をそれぞれ試験にした。前の `structure.mjs`・`ops.mjs` に戻すと落ちることを確かめた。
- `node scripts/check-editor.mjs dist`: `checks` 224、受け入れ 11,518・断り 3,482。`sh tools/check.sh` 通過。
- レビュー（#2684・#2685）の依頼で、乱数の試験に「半分 undo した後の、断られる操作」を足した。断られた操作は記録されないので、図も redo も残る（`keptRedo` 回確かめる。100 回より少ないと落ちる）。最初に受け入れた操作の記録で redo が消えることも確かめる。
