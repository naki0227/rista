# 作業報告: 魔法陣ファイルの CLI（ADR 0017 段階 4）

- 日時: 2026-12-10T04:50Z（`date -u` で取得）
- ブランチ: `claude/circlefile-cli`（`claude/circlefile-go`、#55 の上に積む）

## 目的

段階 3 の `internal/circlefile` を CLI から使えるようにし、魔法陣のファイルを線形の `.rist` と同じように実行・検査・C++ 生成・整形できるようにする。オーナーの Q2 の答え（2026-12-10）のとおり、`-pack` とファイルのパックが違うときは誤りにする。

## 変更

- `cmd/rista/circle.go`（新規）: `.ristc` の読み手。`run`・`check`・`cpp` は `spatial.LowerDiagramIn` → `compiler.CompileAST` で線形と同じ道を通る。`fmt` は正準形、`fmt -linear` は線形のプログラム。
- `cmd/rista/args.go`: `-linear` の旗と、`-pack` を付けたかどうか（`packSet`）。`-to` と `-linear` の使い方の誤りは終了コード 2。
- `cmd/rista/main.go`: 実行・検査・C++ の部分を `execute` に分け、線形と魔法陣で共有する。誤りの文の頭は、線形は `FILE:`（位置が続く）、魔法陣は `FILE: `（区切りの ID が続く）。
- `cmd/rista/circle_test.go`、`scripts/check-cpp.sh`（魔法陣のゴールデン 5 件の C++）、README の CLI の節、ADR 0017（「段階 4 で実装したこと」）、TODO。

## 理由と選んだこと

- 拡張子で読み手を選ぶ（ADR の計画どおり）。標準入力は拡張子がないので線形のまま。
- `-pack` を付けなければファイルのパックで読む。付けたときだけ比べる。Q2 の「食い違ったら誤り」は、付けた値とファイルが違う場合と読んだ。

## 検証

- `go test ./cmd/rista`: ok。
- `sh scripts/check-cpp.sh`: C++ のゴールデン 83、例 26、魔法陣 5 件すべて ok（g++ 13.3）。
- `sh tools/check.sh`: exit 0（2026-12-10、手元）。`dist/rista.wasm` は 441,318 バイトで、段階 3 と同じ（CLI は WASM に入らない）。

## 未確認

- Windows でのパス（試験は `/` で組んでいる。CI の windows-latest で確かめる）。
- Private Vault は参照していない（この環境では使えない）。

## 次回

- 段階 2（ADR の合意）はオーナーが ADR 0017 全体を見てからになる。残る問いは `docs/owner-decisions.md`（D0017-3〜13・15・16）。
