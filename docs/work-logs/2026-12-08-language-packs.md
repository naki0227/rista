# 作業報告: 言語パックの仕組み（ADR 0016 の段階 1）

- 日時: 2026-12-08 09:45 UTC 頃（`date -u` で取得。検証が終わった時刻）
- ブランチ: `claude/language-packs`（`claude/web-collections` の上に積んだ。コードは集合・対応表に依らないが、衝突を避けるため積んだ）
- 設計と判断は [ADR 0016](../adr/0016-language-packs.md)（提案。オーナーの確認待ち）。

## 目的

ロードマップの Phase 2「歴史語彙の最小辞書」と Phase 5「Elder/Younger パック、辞書衝突検査」の土台。同じプログラムを英語の予約語でも、ルーン文字の古ノルド語の語彙でも書けるようにする。オーナーの記録では、正式な綴りは決まっていない（`breyta` は VAR の候補、`binda` は束縛の候補）。そこで綴りを決めずに作れる仕組みから進めた。

## 経緯

1. 語彙の調査と仕組みの設計を別々の担当で行い、ADR 0016 にまとめた。
   - 調査は、Zoëga の辞書のオンラインの翻刻を文字ごとに取得して見出し語を読み、Wiktionary で補った。確かめたものだけに「Zoëga ✔」を付けた。
   - Cleasby–Vigfusson は応答がなく、Íðorðabankinn はボット対策で読めず、ONP は問い合わせていない。確かめられなかったもの（*ósatt*、*halda áfram* の「続ける」、*heiltala* など）は「未確認」とした。
   - 新フサルクの綴りの決まりのうち、出典があるのは「母音の長短を書かない」「重子音を1つで書く」だけで、ほかは Rista の選択と明記した。古フサルクの綴りは、Järsberg 石の *waritu* を除いてゲルマン祖語の再建形の翻字で、ルーン学者のレビューが要る。
2. 段階 1 を実装した。予約語の綴りを `packs/*.tsv` に置き、`go generate` で「意味 → 綴り」だけの表を作る。出典などの付帯情報は WASM に入れない。
3. 別の担当がレビューした。ラテン文字の道は、前後の CLI の出力（85 個のプログラムと 19 個の誤ったプログラム、416 回の実行）、トークン、円の木、整形が1バイトも変わらないことを確かめた。誤りは見つからなかった。直したもの:
   - 試案のパックが受けるプログラム（ASCII の識別子 `sat` と、TRUE の ᛋᛅᛏ）を、同じパックへの変換が断っていた。同じパックへの変換は整え直すだけにした。
   - IF・FOR の円のラベルの条件をパックで書くこと（`TRUE` を ᛋᛅᛏ に）の試験がなかった。足した。ラテン文字で書く版が失敗するのを確かめた。
   - 型名を訳すパック（まだない）の道の試験がなかった。型名をルーンにした仮のパックで、入れ子の型と関数の署名の往復を試す試験を足した。`Map[` を固定で書く版が失敗するのを確かめた。

## 変更

- `internal/lexicon`: 意味（`MVar` など、型名を含めて 17 個）、パック、`Get`・`Latin`・`All`・`Form`・`Lookup`・`IdentRune`・`ValidIdent`・`Translit`。依存なし。
- `internal/lexicon/packdata`・`tools/packgen`: TSV の読み込み、ADR の決定 7 の検査（予約語・組み込みの名前との衝突、翻字の衝突、使えない文字、出典の要否、状態の値など）、表の生成。ホストだけで動き、WASM には入らない。
- `packs/`: `latin`（今の予約語と型名、`stable`）、`younger-draft`（予約語 10 個の仮の綴り、すべて `candidate`。型名はラテン文字のまま）。
- `internal/syntax`: パックを受け取る字句解析・構文解析・整形と `Convert`。今の関数は `latin` を渡す包み。ルーンのパックでは、ルーンの識別子、字母の外のルーン・数字のために空けたルーン（U+16EE〜）・文字体系を混ぜた語を誤りにする。
- `internal/spatial`・`internal/compiler`: `LowerDiagramIn`・`FromProgramIn`・`CompileIn`。円のラベルもパックで書く。
- 試験: 衝突と品質の検査（否定 33 件）、生成物が最新であること、字句の境界、全部の例とゴールデンを2つのパックで書いて AST・出力・実行時の誤り・生成 C++ が同じこと（列だけ除く）、パックごとの parse-format-parse、`latin → 試案 → latin` の往復、試案のラベルの魔法陣、パックごとのゴールデン。

## 測定

- WASM（TinyGo 版）: 411,157 → 419,268 バイト（+8,111）。ADR の見積もり +4〜10 KB の中。
- 標準 Go 版（`tools/check.sh` の測定）: 3,031,938 → 3,048,885 バイト（+16,947）。

## 検証

レビューの修正の後、2026-12-08 09:33〜09:45 UTC に、最終の状態で動かした（Go 1.27.4、TinyGo 0.45.0、Node 24.23.0、g++ 13.3.0、clang 18.1.3）。どれも終了コード 0。

| コマンド | 結果 |
|---|---|
| `sh tools/check.sh` | 成功。`dist/rista.wasm` は 419,268 バイト。`collectorMs`: TinyGo 160・584・455・465 ms、標準 Go 246・882・777・1,034 ms |
| `CGO_ENABLED=1 go test -count=1 -race ./...` | 成功 |
| `CXX=g++ sh scripts/check-cpp.sh` | `C++ goldens: 79 ok` |
| `RISTA_CPP_DIFF=200 go test -count=1 -run 'TestCPP(Input\|Float\|Builtin\|Text\|Heap\|Set\|Map\|MapRef)?Differential' -v ./internal/compiler` | PASS |
| `CXX=clang++ sh scripts/check-cpp.sh` | `C++ goldens: 79 ok` |
| `CXX=clang++ RISTA_CPP_DIFF=200 RISTA_CPP_DIFF_SEED=100000 go test -count=1 -run 'TestCPP(Float\|Builtin\|Text\|Heap\|Set\|Map\|MapRef)?Differential' -v ./internal/compiler` | PASS |

## 未確認・残り

- 綴りの採用、パックの決め方、型名・組み込み関数を訳すか、など ADR 0016 の 11 の判断はオーナーの確認待ち。
- 誤りの文はラテン文字のまま。誤りの列はパックで違う（予約語の長さが違うため）。
- ルーンの識別子を持つ生成 C++ のゴールデンがない（g++・clang で手で確かめただけ）。
- CLI・WASM・ページ（段階 2・3）、`web/packs/<id>.json` の辞書。
- Cleasby–Vigfusson・ONP・Íðorðabankinn での確認、ルーン学者のレビュー、数詞。

## 次回の最初の作業

- ADR 0016 の「オーナーに決めてほしいこと」への返事を確認する。
- 返事がなければ段階 2: `cmd/rista/main.go` に `-pack` と `rista packs`、`cmd/rista-wasm` に `ristaConvert`・`ristaPacks`。
