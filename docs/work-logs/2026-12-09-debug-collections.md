# 作業報告: ステップ実行でコレクションの中身を見せる（ADR 0018 段階 4、試案）

- 日時: 2026-12-09T03:33Z（作業環境の `date -u`）
- ブランチ: `claude/debug-collections`（`claude/debug-stepover` の上）

## 目的

ステップ実行の変数の欄で、Heap・Set・Map が `(size n)` としか出なかった。AtCoder のダイクストラ（Heap）や数える例（Map）を 1 歩ずつ追うとき、中身が見えないと役に立たない。ADR 0018 の段階 4 のうち、コレクションの中身の表示を作る。

## 変更

- `internal/interp/debug_collections.go`（新規、タグ `ristadebug`）: Heap は格納順で `(size n) [a b c]`、Set は鍵の順で `(size n) {a b c}`、Map は鍵の順で `(size n) {k: v}`。木は中順に歩き、幅を使い切ったら止まる。
- `internal/interp/debug_show.go`: Heap・Set・Map を上の関数に回す。
- 試験: `debug_collections_test.go`（新規）と、`debug_trace_test.go` の期待値の直し。
- ADR 0018: 「段階 4（コレクション）で実装したこと」、決定 6 の一文、Q6 に試案を書き足した。

## 理由・代替

- Heap を並べて見せる案は、止まるたびに O(n log n) かかり、上の段階 4 の方針（並べるのはオーナーが望むときだけ）にも反するので取らなかった。
- 大きさを先に書く: 幅で切れても大きさが見える。`(size n)` だけの段階 1 の形とも前方が一致する。
- 木を歩くのは再帰（深さは AVL の高さ 46 未満）。

## 影響

- 主の WASM: TinyGo 441,347 バイトのまま（`cmp` で同じ）。ふつうの実行は変えていない。
- デバッグの WASM（TinyGo）: 473,920 → 476,893 バイト（+2,973）。

## 検証

- `gofmt -l`（空）、`go vet ./...`、`go vet -tags ristadebug ./internal/interp`、`go test ./...`（通過）、`go test -tags ristadebug ./internal/interp`（通過、19.2 秒）。
- `sh tools/check.sh`（通過。`check-debug-wasm.mjs` で TinyGo と標準 Go のデバッグ WASM の歩みが 24 本・296 状態で一致、Chromium のデバッグのページの検査が `dist`・`dist-go` で通過）。

## 未確認

- 幅で止まる歩みの「訪れない」こと自体は、出力の正しさでしか試していない（歩みを数える仕掛けは入れていない）。2^20 個の Set の表示は試験全体で 0.6 秒以内（そのほとんどは Set を作る時間）。
- ページ送り、Heap を並べて見せる切り替え（Q6）。
- 共通知識 Vault は参照も更新もしていない（この環境では使えない）。

## 次回の最初のファイル・コマンド

- オーナーの Q6 の答えを見て `internal/interp/debug_collections.go` の形を直す。`go test -tags ristadebug ./internal/interp -run 'TestShow'`。
