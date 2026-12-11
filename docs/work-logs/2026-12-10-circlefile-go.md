# 作業報告: 魔法陣ファイルの Go 側（ADR 0017 段階 3）

- 日時: 2026-12-10T04:41Z（`date -u` で取得）
- ブランチ: `claude/circlefile-go`（`claude/editor-file`、#54 の上に積む）

## 目的

オーナーが ADR 0017 の Q1（JSON・`.ristc`）・Q2（`pack` 必須、`auto` は断る、食い違いは誤り）を提案どおりと答え、Q14（紙の実験の前に試案として段階 3・4 を取り込む）を「よい」と答えた（2026-12-10）。そこで段階 3、Go の `internal/circlefile` を作った。CLI（段階 4）が魔法陣のファイルを読み書きする土台になる。

## 変更

- `internal/circlefile/file.go`: `Decode`。ページの `parseCircleFile` と同じ決まり（鍵の厳格な検査、`format`・`version`・`pack`、文の制御文字・双方向文字、1 MiB）に加えて、UTF-8 でないファイルを断る。
- `internal/circlefile/encode.go`: `Quantize`・`Encode`。ページの `serializeCircleFile` と同じバイトを書く（鍵の順、2 字下げ、`Math.round` と同じ丸め（半分は上へ）、-0 は 0、`JSON.stringify` と同じ文字列の書き方）。丸めで断られる・読み順が変わるときは円を名指しして断る。
- `internal/spatial/structure.go`: `Structure`。図の親と読み順。下書きは受け入れ、曖昧な幾何は断る。ページの `structure.mjs` の Go 側で、`spatial` の `relation`・`order`・`check` をそのまま使う。
- `scripts/make-circlefile-golden.mjs`: ページの書き手でゴールデンを作る。`scripts/check-editor-file.mjs` は、ゴールデンをページで読んで同じバイトを書き、元のコードと同じ出力になることを確かめる（6 件）。
- `tools/check.sh`: ページの WASM が `internal/circlefile` と `encoding/json` を読み込んでいないことを確かめる。
- ADR 0017（「段階 3 で実装したこと」）・TODO。

## 理由と選んだこと

- 形の比べ方を Go にも置いた。`Quantize` は文を変えないので、親と読み順が同じなら同じプログラムになる。ADR の計画の `Quantize(f, pk)` から、パックの引数を外した。
- ゴールデンはページに書かせた。Go とページのどちらかだけが変わると、Go の試験かページの検査のどちらかが落ちる。
- 曖昧な図は、ページと同じく保存も読み込みも断る（Q6 はまだ答えがない）。

## 検証

- `sh tools/check.sh`: exit 0（2026-12-10、手元）。`dist/rista.wasm` は 441,318 バイトで、前の 441,347 バイトより 29 バイト小さい。この PR は WASM から呼ばれるコードを変えていないので、原因は調べていない。
- `go test -fuzz=FuzzDecode -fuzztime=60s ./internal/circlefile`: 失敗なし（313,269 回）。
- 試験の中身: ゴールデン 6 件（例 5 本と回転・縮小、younger-draft）を読むと元のコードと同じプログラムになり、書き直すと同じバイト。回転・拡大縮小・平行移動の 4 通りで保存し開いても同じプログラム。誤りの文 28 件の完全一致、下書き 3 件の往復、丸めの境界（断るものと保存するものの両方がある）、`Encode` の断り 4 件、数の丸めと文字列の書き方。

## 追記: arm64 の CI で丸めが違った（2026-12-10）

CI の Go tests（ubuntu-24.04-arm と macos-latest）で `num(r2(2.675))` が 2.67 になった（amd64 と JavaScript は 2.68）。arm64 の Go は `v*100` を次の引き算に融合（FMA）してよく、丸める前の積で比べていた。`float64(v * 100)` の変換で積を丸めてから比べるようにした（Go の仕様では明示の変換が融合を止める）。arm64 の機械語で `FMULD` と `FSUBD` が別々になったことを確かめた。`spatial` のほかの浮動小数点の式も arm64 で融合されうるが、境界の試験（`relation-cases.json`）は arm64 の CI で通っている。

## 影響

- WASM・ページの挙動は変えていない（`check-editor-file` に Go のゴールデンの検査を足しただけ）。
- 保存したファイルの互換は約束しない（version 0）。

## 未確認

- JSON の `\ud800` のような対にならないサロゲートは、Go では U+FFFD になり、ページではそのまま残る。どちらの書き手も書かない文字だが、手で書いたファイルでは Go とページの読みが違うことがある。
- CI ではまだ fuzz を回していない（`go test` はシードだけを使う）。
- Private Vault は参照していない（この環境では使えない）。

## 次回

- 段階 4: `cmd/rista/circle.go`。`run`・`check`・`cpp`・`fmt` が `.ristc` を読み、`-pack` がファイルのパックと違えば終了コード 2（Q2）。最初に読むのは `cmd/rista/main.go` の引数の扱い。
