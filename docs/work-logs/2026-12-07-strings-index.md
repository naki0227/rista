# 作業報告: 文字列の添字・比較・関数（`s[i]`・`<`・`slice`・`chars`・`join`・`ord`・`chr`・`toString`・`toFixed`・`toInt(s)`・`toFloat(s)`・`reverse`）

- 日時: 2026-12-08 05:27 UTC 頃（`date -u` で取得。`claude/string-box` の2回目のレビューの修正を取り込み、検証が終わった時刻。作業は 2026-12-07 から）
- ブランチ: `claude/strings-index`（`claude/string-box` の上に積んだ）
- 設計と判断は [ADR 0012](../adr/0012-string-operations.md)（提案。オーナーの確認待ち）。

## 目的

AtCoder 対応の5段目。オーナーの依頼「AtCoder の問題を全部解けるくらいにする」（2026-12-07）。文字列の問題でふつうに使う、i 番目の文字、文字どうしの比較、部分文字列、逆順、文字と番号の変換、数と文字列の変換、桁数を決めた小数の出力を書けるようにする。

## 経緯

1. 最初は構文木をたどるインタプリタの上で作った。そこで、深い再帰と長い文字列の組み合わせでページが落ちる問題が見つかり、先にインタプリタを自前のスタックで動く機械にした（[ADR 0011](../adr/0011-stack-machine.md)、`claude/vm`）。
2. 機械の命令に移した版では、部分文字列が元の String のメモリを共有していた。TinyGo の GC は、大きなデータの途中を指す参照1つごとに、そこからデータの終わりまでをたどる。長い String の部分を配列にためると GC が極端に遅くなるので、先に String の持ち方を直した（[ADR 0013](../adr/0013-string-values.md)・[ADR 0014](../adr/0014-collector-pacing.md)、`claude/string-box`）。
3. この版は、`claude/string-box` の最終の状態の上に、上の版を3方向マージで載せ直したもの。ぶつかったのは2か所（`TODO.md` の GC の行は `claude/string-box` の文を採った。`internal/interp/str_test.go` は `claude/string-box` のテストを、1文字3バイトの持ち方に合わせて直した）。

## 変更

- **型検査** `internal/check`: `s[i]`（添字は Int、結果は長さ1の String）、`s[i] = …` を禁止、`<` `>` `<=` `>=` を String どうしにも、関数11個（`convCall` が `toInt`・`toFloat`・`toString` の引数の型で結果を決める）。リテラルは型検査のときに1回だけ、インタプリタの持ち方に直す（`Info.Strs`）。
- **`internal/text`**（新規）: String の持ち方（1文字3バイト、上の桁から）、UTF-8 との変換、数との変換、診断の文。型検査・インタプリタ・生成 C++ が同じ規則と文を使う。
- **インタプリタ** `internal/interp/text.go`・`pages.go`:
  - `len`・`s[i]` は定数時間。比較はバイト列の比較（コードポイント順と一致する）。
  - 1文字の String は、実行ごとの「文字の表」から返す。コードポイント1つにつき箱1つ。中身は 256 文字分ずつの小さな文字列に置き、元の String を指さない。
  - `slice` は部分を写す。String 全体・空の部分・1文字は何も作らない。
  - String を作る操作はすべて `made` を通る。`made` はペーサー（ADR 0014）を呼び、文字列の上限に数える。
  - 何も作らずに長い String を読む操作（比較、`toInt`・`toFloat`）と `reverse` は、呼び出し回数の上限に数える。
- **標準入力** `internal/stdin`: `readInt` の語と `toInt` の String が同じ関数（`Scan`）で読まれる。
- **C++** `internal/cppgen/text.go`・`textlib.go`・`binary.go`: String は `std::u32string`。リテラルは `U"…"` で、ASCII 以外は `\U…` の形。UTF-8 との変換は入出力の補助関数だけ。`s = s + x` は `s += x`。補助関数どうしの依存を表（`needs`）にした。
- **生成 C++ の補助関数を WASM から外した**（このマージで見つけた）: `textlib.go` の初期化で `fmt.Sprint` を1回呼んでいたため、TinyGo がコンパイル時に表を作れず、C++ の補助関数の文字列すべてと `fmt` がページの WASM に残っていた（+70 KB）。数を定数（`floats.MaxFixedDigitsText`）にして、451,697 → 381,511 バイトになった。`tools/check.sh` は、TinyGo 版の WASM に補助関数の文字列（`rista_overflow`）があれば失敗する。
- **WASM の検査**: GC の検査を `scripts/check-wasm-collector.mjs` に分けた（`check-wasm.mjs` が 300 行を超えるため）。文字列の関数の正常系・実行時エラー・上限の 10 件を足した。`chars` の時間の検査は、ほかの GC の検査と同じく作りたての WASM で動かし、時間を `collectorMs.longChars` に出す。
- **ページ**: 例「文字列の添字と関数」を足した。
- 文書: ADR 0012（新規）、ADR 0005・ADR 0006 の追記、`specification/phase2.md`、`TODO.md`。

## 測定

作業環境（4 コア）、Node 24.23.0。どれも作りたての WASM で1回ずつ。同じ機械で別のレビューが動いていたので、値は目安。

### 部分を写すか、共有するか（TinyGo 版）

| プログラム | 部分が元の String を共有（`claude/vm` の上の版） | 部分を写す（この版） |
|---|---|---|
| 1 MB の String の部分（2文字）2 万個を配列に持ち、短い配列（要素 1,000）を 16,000 個作る | 8.0 秒 | 0.13 秒 |
| 同じく部分 20 万個 | 30.0 秒（48 MB） | 0.24 秒（64 MB） |

文字の表を使わず、1文字の String が元の String の中を指すようにわざと壊した版では、100 万文字の String の `chars` を繰り返す検査が 176 秒、`chars` の結果を持ったまま短い配列を 15,000 個作るプログラムが 85 秒かかった（この版は 0.47 秒と 0.21 秒）。新しいテスト `TestPartsAreCopies` は、この壊し方で失敗する。

### 文字列の操作の速さ

3回の中央値（ms）。かっこは WASM のメモリ。

| プログラム | TinyGo 版 | 標準 Go 版 |
|---|---|---|
| 52 万文字の String を `s[i]` で1文字ずつ見る | 113（16 MB） | 375（7 MB） |
| 50 万桁の数字の行を読み、`ord(s[i]) - ord(᚛0᚜)` を足す | 123（16 MB） | 398（5.5 MB） |
| `slice(s᛫ i᛫ i + 5)` を 50 万回 | 163（32 MB） | 550（7.4 MB） |
| 52 万文字を `chars`・`reverse`・`join` で逆順にする、を8回 | 554（32 MB） | 619（32 MB） |
| `toString(i)` と `toInt` を 30 万回 | 322（16 MB） | 420（7.4 MB） |
| `toFixed(x᛫ 6)` を 20 万回 | 264（16 MB） | 392（7.4 MB） |
| `ord(chr(n))` を 50 万回 | 94（16 MB） | 340（3.5 MB） |
| 20 万語（8文字）を読んで `sort` | 352（32 MB） | 522（20 MB） |
| 20 万語を読み、隣どうしを `<` と `<=` で比べる | 300（32 MB） | 578（20 MB） |

### 上限の数え方の根拠

比較と `toInt`・`toFloat` は、読んだ長さに応じて呼び出し回数の上限に数える（ADR 0012 の 7）。50 万回の操作で、長い String と短い String の時間の差から、1バイトあたりの時間を測った。

| | TinyGo 版 | 標準 Go 版 |
|---|---|---|
| 比較（512 文字の String） | 0.55 ns/バイト | 0.49 ns/バイト |
| `toInt`（32 文字） | 8.8 ns/バイト（比較の 16 倍） | 4.5 ns/バイト（9 倍） |
| `toFloat`（32 文字） | 9.0 ns/バイト（16 倍） | 8.5 ns/バイト（17 倍） |

`parseUnit = workUnit / 16` は、配る版（TinyGo）の比に合わせた。

### サイズ

- TinyGo: 361,206 → 381,511 バイト（+20,305）。補助関数の文字列が残っていたときは 451,697。
- 標準 Go: 約 2,875,700 → 約 2,942,900 バイト（標準 Go 版のサイズはビルドする場所のパスの長さで少し変わる）。

## 検証

2026-12-08 05:19〜05:25 UTC に、この版の最終の状態（`claude/string-box` のレビューの修正を取り込んだ後）で動かした（Go 1.27.4、TinyGo 0.45.0、Node 24.23.0、g++ 13.3.0、clang 18.1.3）。どれも終了コード 0。

| コマンド | 結果 |
|---|---|
| `sh tools/check.sh` | 成功。`dist/rista.wasm` は 381,511 バイト。`collectorMs`: TinyGo 154・523・344・489 ms、標準 Go 248・767・783・978 ms（上限は 20,000・4,000・20,000・20,000） |
| `CGO_ENABLED=1 go test -count=1 -race ./...` | 成功 |
| `CXX=g++ sh scripts/check-cpp.sh` | `C++ goldens: 54 ok`（文字列の 12 件を追加） |
| `RISTA_CPP_DIFF=200 go test -count=1 -run 'TestCPP(Input\|Float\|Builtin\|Text)?Differential' -v ./internal/compiler` | PASS（111 秒） |
| `CXX=clang++ sh scripts/check-cpp.sh` | `C++ goldens: 54 ok` |
| `CXX=clang++ RISTA_CPP_DIFF=200 RISTA_CPP_DIFF_SEED=100000 go test -count=1 -run 'TestCPP(Float\|Builtin\|Text)?Differential' -v ./internal/compiler` | PASS |

- `TestCPPTextDifferential`: 乱択の String（ルーン・ASCII・空）に添字・`slice`・比較・変換を行い、インタプリタと生成 C++ の出力・診断・終了コードが一致する。
- わざと壊した版: 1文字の String が元の String を指す版で `TestPartsAreCopies` が失敗する（測定の節）。
- 文書を除いた1つ目のコミットの状態でも `sh tools/check.sh` が成功する（381,511 バイト）。
- Playwright（Chromium）で TinyGo 版・標準 Go 版のページを開き、例「文字列の添字と関数」を線形表記と魔法陣の両方で実行した。出力は同じで、コンソールのエラーはなかった。

## 未確認・残り

- ADR 0012 の提案部分がオーナーの確認待ち（添字の形、`len` の単位、関数の名前と形、上限の数え方）。
- `s = s + c` をくり返して長い String を作ると、インタプリタでは約 5,800 回で文字列の上限に届く（生成 C++ は `+=` で速い）。インタプリタでは配列に `push` して `join` する。上限の値はオーナーの判断（ADR 0005）。
- 検索（`find`）・分割（`split`）・大文字小文字の変換はない。
- ブラウザの実機は Chromium（Playwright）だけ。

## 次回の最初の作業

- `TODO.md` の AtCoder の行を読む。残りは map/set・優先度つきキュー・構造体。
- map は、キーの型（Int と String）と、生成 C++ で `std::map` か `std::unordered_map` かを ADR で決めるところから。値が箱を指す決まり（ADR 0013）と、ペーサー（ADR 0014）を守る。
