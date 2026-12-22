# Rista

A spatial programming language inspired by historical runes.

Rista derives its name from Old Norse *rísta* (to carve or incise). Source files use the **`.rist`** extension.

Rista aims to make magic circles executable programs, combining historical writing systems with programming education. Elder Futhark is the primary script; Younger Futhark is planned as an alternative. The language targets static typing, object-oriented programming and C++ code generation.

**Status: early design; nothing has been released. A Go prototype implements the linear language of [Phase 1](specification/phase1.md) and [Phase 2](specification/phase2.md) (Int, Bool, Float, String, arrays, Heap, Set, Map and value records (STRUCT); variables, blocks, IF/ELSE, FOR, functions and recursion; standard input and built-in functions) and the reference classes of Phase 4 (CLASS with fields, methods and SELF, NIL, and structural INTERFACE; [ADR 0024](docs/adr/0024-classes.md)) with a type checker, an interpreter that runs on a stack of its own ([ADR 0011](docs/adr/0011-stack-machine.md)), checked C++ generation and a CLI. Magic circles nest as blocks and lower to the same AST ([spatial-grammar.md](specification/spatial-grammar.md)); rectangles are STRUCT records, and classes and interfaces have circles of their own (their details are a trial not yet tried on paper); keywords can be spelled in the language packs `latin` and `younger` ([ADR 0016](docs/adr/0016-language-packs.md)); a WASM page runs both. Methods on STRUCT (an optional stage of ADR 0024) are not built yet; the spatial editor, recognition (which does not know the CLASS and INTERFACE circles yet) and the step debugger have only their first stages (tests, evaluation tools and a core behind a build tag); see [TODO.md](TODO.md).**

## 開発方針
- [開発エージェント共通規約](AGENTS.md)
- [コントリビューションガイド](CONTRIBUTING.md)
- [ビルドと検査の再現手順（対応環境・版・制約）](docs/building.md)
- [セキュリティ（脆弱性の報告）](SECURITY.md)
- [版・互換性・リリース（提案）](docs/adr/0019-release-and-compatibility.md)
- [開発ロードマップ](docs/roadmap.md)
- [オーナーの判断待ちの問い（一覧）](docs/owner-decisions.md)

## 設計資料
- [背景・先行研究・命名](docs/research-and-background.md)
- [初期言語仕様](specification/language-spec.md)
- [字句規則草案](specification/lexical.regex)
- [線形構文の検証用草案](specification/syntax.ebnf)
- [Phase 1 実装済みの言語（試作）](specification/phase1.md)
- [Phase 2 実装済みの範囲（試作）](specification/phase2.md)
- [空間文法・レイアウト](specification/spatial-grammar.md)
- [歴史語彙・数詞・記号](specification/language-packs.md)
- [型・実行・デバッグ](specification/runtime.md)
- [ADR候補 0001（提案）](docs/adr/0001-frontend-semantics.md)
- [整数の意味](docs/adr/0004-integer-semantics.md)
- [実行の上限と生成 C++](docs/adr/0005-execution-limits.md)
- [文字列型（一部提案）](docs/adr/0006-strings.md)
- [標準入力（一部提案）](docs/adr/0007-standard-input.md)
- [配列（一部提案）](docs/adr/0008-arrays.md)
- [Float（一部提案）](docs/adr/0009-float.md)
- [組み込み関数（提案）](docs/adr/0010-builtin-functions.md)
- [Todo](TODO.md)
- [ADR の一覧](docs/adr/)
- [作業報告](docs/work-logs/)

ADR の状態: 採用は [0003](docs/adr/0003-tinygo-wasm-distribution.md)（WASM 配信の既定を TinyGo に）・[0004](docs/adr/0004-integer-semantics.md)・[0005](docs/adr/0005-execution-limits.md)。[0002](docs/adr/0002-minimal-compiler-prototype.md) は試作に採用、0006〜0009 は一部採用。0001 と 0010〜0024 は提案（実装済みのものを含む。多くはオーナーの確認待ち。[判断待ちの一覧](docs/owner-decisions.md)）。

試作は Go、WASM は TinyGo で書いているが、全体の実装言語の正式決定と既存コードの再利用は未決定（[TODO](TODO.md)、判断待ちの一覧の T-1・T-2）。ライセンスは、コードが [MIT](LICENSE)、文書・仕様・言語パックのデータが [CC BY 4.0](LICENSE-docs)（オーナーの決定 2026-12-11、[D0019-1](docs/owner-decisions.md)）。どのファイルがどれか、他から取ったデータ（新フサルクの碑文の例は Scandinavian Runic-text Database の条件のまま）は [LICENSING.md](LICENSING.md)。

## CLI（試作）

線形表記の `.rist` と、魔法陣のファイル `.ristc`（[ADR 0017](docs/adr/0017-spatial-editor.md)。形式は試案で、version 0 は互換を約束しない）を扱う。`.ristc` はファイルに書かれたパックで読み、`-pack` を付けるならファイルと同じパックにする（違えば終了コード 2）。

```sh
go run ./cmd/rista run examples/answer.rist    # インタプリタで実行
go run ./cmd/rista check examples/answer.rist  # 構文と型の検査のみ
go run ./cmd/rista fmt examples/answer.rist    # 正規の整形を出力
# 生成 C++ は隔離も実行の上限も無いネイティブのプログラム。信頼できないプログラムは run で（SECURITY.md）
go run ./cmd/rista cpp examples/answer.rist > answer.cpp && c++ -std=c++20 answer.cpp -o answer && ./answer
go run ./cmd/rista packs                       # 言語パックの一覧（ADR 0016、提案）
go run ./cmd/rista fmt -to younger examples/answer.rist  # 新フサルク（ADR 0016 段階 4 で採った綴り）に変換
go run ./cmd/rista run internal/circlefile/testdata/ok/fizzbuzz.ristc       # 魔法陣のファイルを実行
go run ./cmd/rista fmt -linear internal/circlefile/testdata/ok/hello.ristc # 魔法陣が読める線形のプログラム
go run ./cmd/rista version                     # 版・VCS のリビジョン・Go の版（git の作業ツリーで go build したものはリビジョンも出る）
```

例の一覧と、それぞれが見せる機能は [examples/README.md](examples/README.md)。ツールの版と手順は [docs/building.md](docs/building.md)。

ファイル名に `-` を渡すと標準入力を読む。終了コードはコンパイル・実行時エラーで 1、使い方の誤りで 2。

## WASM 試作

WASM の標準ツールチェーンは TinyGo とし、今後の機能は TinyGo で動く形で実装する。TinyGo に必要な機能が足りない場合は、TinyGo で動く実装に変えるか TinyGo 自体を改良する案と、標準 Go 版へ切り替える案を、サイズ・速さ・実装や保守の手間で比較し、切り替え前にオーナーの判断を仰ぐ。

TinyGo 0.45、Go 1.27 以降、Node.js 24 を用意する。引数なしまたは `tinygo` は `dist/` に、`go` は比較用の `dist-go/` に出力する。どちらもビルドしたツールチェーンの `wasm_exec.js` を同梱する。入力範囲と整数の扱いは [ADR 0002](docs/adr/0002-minimal-compiler-prototype.md)、配信方針は [ADR 0003](docs/adr/0003-tinygo-wasm-distribution.md) を参照。

```sh
sh tools/check.sh  # 両版をビルドし、別々の Node.js プロセスで出力と診断の一致を確認
sh scripts/check-cpp.sh  # 生成 C++ のゴールデンを C++20・警告エラー・サニタイザ付きでコンパイルし、Go インタプリタと同じ出力・診断か確認
RISTA_CPP_DIFF=200 go test -run 'TestCPP(Input|Float|Builtin|Text|Heap|Set|Map|MapRef)?Differential' -v ./internal/compiler  # ランダムなプログラムで同じ比較（CI と同じ。clang の行は docs/building.md）
python3 -m http.server 8000 --bind 127.0.0.1 --directory dist
```

ブラウザで `http://127.0.0.1:8000/` を開き、実行を押すとサンプルの出力 `4` と `true` が表示される。末尾に `;` を加えると位置つきの診断が表示される。下の「魔法陣」では、円1つの魔法陣データ（JSON）を SVG で確認し、同じ意味の線形表記と実行結果を表示できる。文は円の線に沿って時計回りに並び、押すと横書きで読める（描き方は試案、[ADR 0017](docs/adr/0017-spatial-editor.md)）。「言語パック」で予約語の綴り（`latin` と新フサルクの試案 `younger`）を切り替えると、コードを変換し（レイアウトは整え直される）、下の「辞書」で綴りの由来と出典を見られる（[ADR 0016](docs/adr/0016-language-packs.md)、提案）。「魔法陣を手で描いて実行する」（試案）では、ペン・指・マウスで描いた円・᛭・文の場所を読み取り、文は人が打つ（文字と写真は読まない。描いた線は送らず保存もしない）。続く「読み取った魔法陣を確かめてから実行する」で、人が要素をすべて確かめると実行できる（[ADR 0020](docs/adr/0020-recognition.md)、提案）。標準 Go 版だけをビルドするときは `sh scripts/build-wasm.sh go` を実行し、`dist-go/` を配信する。

### Cloudflare Workers Static Assets

- [TinyGo 版の本命ドメイン](https://rista-wasm.enludus.com/)
- [標準 Go 版の比較用ドメイン](https://rista-wasm-go.enludus.com/)
- [以前の TinyGo 比較用ページ](https://rista-wasm-tiny.enludus.com/)

workshop では検査済みの `dist-go/` を name と subdomain がともに `rista-wasm-go` の指定で公開し、`dist/` を両指定が `rista-wasm` の指定で公開する。公開結果は [切り替えの作業報告](docs/work-logs/2026-12-06-tinygo-default.md) を参照。

CLI ではリポジトリのルートで次を実行する。`cloudflare.config.ts` は本命の Worker `ai-rista-wasm` を指定する。初回のカスタムドメイン割り当ては Cloudflare 側で確認する。[Cloudflare CLI 公式手順](https://developers.cloudflare.com/cf/projects/#deploy-a-static-assets-directory)

```sh
sh tools/check.sh
cf auth login
cf deploy ./dist
```

デプロイ結果に表示された公開 URL を開き、ローカルと同じ正常入力と不正入力を確認する。計測時は同じブラウザと端末を使い、開発者ツールでキャッシュを無効化してページを5回再読み込みする。各回の「実行可能まで」と、初回クリック時の「実行」を記録する。WASM サイズは画面に表示される展開後のバイト数を使う。起動時間は WASM の取得開始から Go の評価関数が呼び出せるまで、実行時間は JavaScript から評価関数を呼び出して結果を受け取るまで。計測には HTML と JavaScript の取得や画面描画は含まれない。ブラウザのバージョン、端末、回線、日時とともに記録する。

CI（`.github/workflows/ci.yml`）は push to main と PR で `tools/check.sh`、`go test -race ./...`、`scripts/check-cpp.sh` を実行する。TinyGo は公式リリースの deb を SHA-256 照合して導入する。さらに、Playwright（`tools/e2e` で版を固定）の Chromium・Firefox・WebKit で、1つずつ別のジョブとして両版のページを確かめ（skip を許さない）、macOS・Windows・Linux arm64 で Go の `go vet`・`go test`・`go build` を動かす。これらのジョブは 2026-12-08 に足し、最初の CI ですべて通った（naki0227/rista#45 の CI、head 06620bf、2026-12-08）。ただしこのときのブラウザは Chromium だけで、Firefox と WebKit は 2026-12-22 に足し、同じ日の CI で通った（head 315cd73。Playwright の WebKit は Safari そのものではない）。他の OS のジョブを毎回の PR で動かすのは、オーナーの判断（D0023-2）が出るまでの仮の既定。対応するのは Linux x86-64 で、ほかの OS は CI で確かめているだけ（オーナーの答え 2026-12-22、[building.md](docs/building.md#対応する環境)、[ADR 0023](docs/adr/0023-ci-browser-and-platforms.md)、[ADR 0019](docs/adr/0019-release-and-compatibility.md) の D0019-4）。

ローカルの Node.js 実測と条件は [WASM 作業報告](docs/work-logs/2026-12-05-wasm-prototype.md) を参照。
TinyGo とのオフライン比較は [TinyGo 作業報告](docs/work-logs/2026-12-06-tinygo-wasm.md) を参照。
公開 URL の転送量と TTFB は [公開比較の作業報告](docs/work-logs/2026-12-06-public-wasm-comparison.md) を参照。
