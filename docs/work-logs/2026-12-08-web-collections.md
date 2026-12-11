# 作業報告: ページの例と説明に Heap・Set・Map（ADR 0015 の段階 8）

- 日時: 2026-12-08 08:51 UTC 頃（`date -u` で取得）
- ブランチ: `claude/web-collections`（`claude/maps` の上に積んだ）

## 目的

`Heap`・`Set`・`Map` を足したが、ページの説明と例になかった（`Heap` のレビューから残っていた）。ページを開いた人が使い方を知れるようにする。

## 変更

- `web/examples.mjs`（新規）: 例とその標準入力を `web/app.mjs` から移した。中身は変えていない。例を3つ足した。
  - 優先度つきキュー（ダイクストラ）: 距離と頂点を1つの Int にまとめて `Heap[Int]` に積む（レコードが入るまでの書き方）。
  - 順序つきの集合: 重複を除いて数え、`atMost`・`atLeast` で近い値を探す。
  - 対応表で数える: `count[w] = get(count᛫ w᛫ 0) + 1`。
- `web/index.html`: 例の選択肢と、3つの型の説明を足した。
- `scripts/check-wasm.mjs`: ページの例をすべて、その入力で最後まで動かし、誤りがなく出力があることを確かめる。新しい3つは出力も固定した。TinyGo 版と標準 Go 版の結果が同じことも、既存の比較に含まれる。
- `scripts/build-wasm.sh`・`tools/check.sh`: `examples.mjs` を配信物に入れ、構文を確かめる。

## 検証

- `sh tools/check.sh`: 終了コード 0（TinyGo 0.45.0、Go 1.27.4、Node 24.23.0）。
- 固定した出力をわざと変えると、`node scripts/check-wasm.mjs tinygo` が `example heap` で失敗した。
- Chromium（Playwright）で `dist` のページを開き、3つの例を選んで実行した。出力は固定した値と同じで、コンソールの誤りはなかった。

## 未確認・残り

- 差分テストのランダムなプログラム（`proggen_test.go`）に `Heap`・`Set`・`Map` を入れること。
- 魔法陣から実行するボタンで、新しい例は試していない。
- 説明の段落が長くなった。ページの説明の構成は Phase 7（公開品質）で見直す。

## 次回の最初の作業

- ADR 0015 のオーナーの判断を確認する。なければ、`internal/compiler/proggen_test.go` に集合と対応表を足す。
