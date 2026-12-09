# 作業報告: ステップオーバー・アウトを呼び出しの同一性で比べる（ADR 0018 段階 4、試案）

- 日時: 2026-12-09T03:48Z（作業環境の `date -u`）
- ブランチ: `claude/debug-call-identity`（`claude/debug-collections` の上）

## 目的

レビュー（談話室スレッド 1 の #2664〜#2669）で、`g(1) + g(2)` の `g(1)` からステップオーバーすると `g(2)` の中で止まるのは、使う側から見て「戻ったはずなのに別の関数の中」で混乱しやすい、と指摘された。直す手として、デバッグのビルドだけで呼び出しに通し番号を付ける案が出た（co・na）。それを試案として作る。Q2（深さか同一性か）はオーナーの判断のまま残す。

## 変更

- `internal/interp/debug_on.go`・`debug_off.go`: `callIDs`（呼び出しの番号の列）。タグなしでは空の型と空のメソッド。
- `internal/interp/interp.go`: `machine` の先頭に `callIDs`。`vm.go`: `opCall` と `opReturn` に `if debugBuild { ... }` を 1 つずつ。
- `internal/interp/debug_over.go`: `Goal`・`GoalOver`・`GoalOut`・`StepTo(goal, max)`。`bases`・`follow` を消した。
- `internal/interp/debug.go`: `Depth()` を列の長さに（O(1)）。`Call()` を足した。
- `cmd/rista-wasm`: 途中の目標を `interp.Goal` で覚える。状態に `call` を足した。
- `web/index.html`: ボタンの説明を新しい意味に。`web/debug/session.mjs` の状態の説明に `call`。
- 試験: `debug_over_test.go`（絞り方を同一性に、番号をスタックと照らす、`g(2)` を飛ばす golden、`TestDebugCallsDeep`）、`scripts/check-debug-wasm.mjs`（`call` からの絞り方、`g(1) + g(2)` のプログラムと直接の確認）。
- ADR 0018: 「呼び出しの同一性で比べる」の節、Q2 の書き直し。TODO。

## 理由・代替

- 戻り先（`stack[base-1]` の `戻り先pc<<32 | 呼び出し元base`）で見分ける案も考えた（チャットの #2670）。VM に触れずに済むが、正しさが「同じ呼び出し元の同じ pc から次の呼び出しへ移るには、ループの見出しで必ず止まる」という推論と、祖先の一致を追う手間に頼る。番号なら一意で、一番内側を比べるだけで済み、`Depth()` も速くなる。ふつうのビルドを変えないことを、主の WASM のバイト一致と `machine.run` の逆アセンブルで確かめられるので、番号を選んだ。戻り先の推論は、番号をスタックと照らす試験の側で使った。
- `m.calls`（呼び出しの上限の数え）は sort などの重い処理も数えるので、番号には使えない。

## 影響

- 主の TinyGo の WASM: 441,347 バイトのまま（`cmp` で同じ）。
- 標準 Go: ネイティブの `cmd/rista` で `machine.run` の逆アセンブル（アドレスを除く）が同じ 1,777 命令。バイナリそのものは `vm.go` の行が動いたので違う。標準 Go の主の WASM は 3,094,930 → 3,094,924 バイト（同じ理由と見ているが、命令の比較はしていない）。
- デバッグの WASM: TinyGo 476,893 → 474,804、標準 Go 3,183,420 → 3,182,149 バイト。
- ステップオーバー・アウトの止まる所が変わる（同じ深さの別の呼び出しでは止まらない）。

## 検証

- `gofmt -l`（空）、`go vet ./...`、`GOOS=js GOARCH=wasm go vet -tags ristadebug ./cmd/rista-wasm`、`go test -tags ristadebug ./internal/interp`（通過）。
- 変異: `enter` で番号を増やさないと `TestDebugStepOverFilters`・`TestDebugCallsDeep`・`TestDebugStepOverGolden` が落ちる。
- `sh tools/check.sh`（通過。`check-debug-wasm.mjs` 27 本・307 状態で両ビルド一致、Chromium のデバッグのページの検査が `dist`・`dist-go` で通過）。

## 未確認

- 標準 Go の主の WASM の命令の比較（ネイティブの `machine.run` だけ比べた）。
- デバッグのビルドの速さの比較は node の 1 歩と 10,000 歩の時間だけ（0.44 ms・0.90 ms、TinyGo。前と同程度）。
- 共通知識 Vault は参照も更新もしていない（この環境では使えない）。

## 次回の最初のファイル・コマンド

- オーナーの Q2 の答えを見る。深さに戻すなら、このコミットを revert する。`go test -tags ristadebug ./internal/interp -run 'StepOver|Calls'`。

## 追記 2026-12-09T03:53Z（`date -u`）: レビューの端のケース

- レビュー（#2671・#2672）の依頼で、試験のプログラムに 3 本を足した。`g(1) + g(2)`、本体が空の FOR の条件の中の同じ呼び出し `FOR g(a) > 0 { }`、`g(g(1))`。`debugPrograms` に入れたので、絞り方の試験と、番号をスタックと照らす検査の両方を通る。
- `TestDebugStepOverGolden` に 2 本を足した。空の FOR では、f が条件の前に毎回 FOR で止まり、g からのオーバーは次の g ではなく FOR（6:1）で止まる。`g(g(1))` では、内側の g からのオーバーが外側の g（同じ深さ）で止まらず、最上位の次の文（9:1）まで進む。
- 前提「関数の中の後ろへの飛び先は、どれも FOR の `opStmt`」を `compile.go` の `loop` のコメントに書いた（コメントだけ。主の TinyGo の WASM はバイト一致のまま）。
- `go test -tags ristadebug ./internal/interp`、`sh tools/check.sh` は通過。
