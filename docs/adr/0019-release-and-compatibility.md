# ADR 0019 — 版の付け方・互換性・リリースの手順（Phase 7）

- 状態: 提案（2026-12-08。日時は作業環境の `date -u` から取得したもので、計測した時刻ではない）。**オーナーの確認待ち**。この ADR を書いた作業では、リリース・タグ・公開を一つも行っていない。実装したのは `rista version`（ビルドに刻まれた版を表示するだけ）。
  - オーナーが決めていること: Phase 7 は「OSS公開品質」。範囲はドキュメント、サンプル、互換性、リリース、セキュリティ、CI/E2E、貢献者向け資料。終了条件は「対応OS・ビルド・版管理・制約を説明し第三者が再現できる」（[roadmap.md](../roadmap.md)）。
  - この ADR が提案すること: 1.0 より前の版の番号の付け方、何を互換性の対象とし何を壊すと版を上げるか、CHANGELOG の方針、リリースの点検表、リリースの成果物。
  - オーナーの答え（2026-12-11）: ライセンスはコードが MIT、文書・仕様・パックのデータが CC BY 4.0（問い 1）。
  - オーナーの答え（2026-12-22）: 問い 2 は C（タグと GitHub Releases、公開用のビルドは `+dirty` で失敗）、問い 4 は A（対応を段階に分けて書く、`go.mod` は 1.27）。問い 3・5〜8 は開いたままなので、この ADR 全体の状態は提案のまま。リリース・タグ・公開は、この答えの後もまだ行っていない。
  - この ADR は決めないこと: セキュリティの連絡先、最初の版の番号、魔法陣のファイル形式（[ADR 0017](0017-spatial-editor.md)、提案）。下に「オーナーに決めてほしいこと」として挙げる。
- 関連: [docs/building.md](../building.md)、[SECURITY.md](../../SECURITY.md)、[CONTRIBUTING.md](../../CONTRIBUTING.md)、[ADR 0003](0003-tinygo-wasm-distribution.md)、[ADR 0005](0005-execution-limits.md)、[ADR 0016](0016-language-packs.md)、[ADR 0017](0017-spatial-editor.md)

## 背景

### 今の状態（読み取った事実、HEAD 801bdab）

- リリースは無い。git には作業用のタグ（`wip-…`）があるだけで、版のタグは無い。CHANGELOG も無い。
- **LICENSE ファイルが無い**（この ADR を書いた時点。2026-12-11 に追加した）。 README は「実装言語・既存コードの再利用・ライセンスは未決定」とする。ライセンスの無いコードは、公開されていても第三者が使い・改変し・配布する権利がはっきりしない。
- Go のモジュールは `github.com/naki0227/rista`、`go.mod` は `go 1.23.0`（2026-12-22 に `go 1.27.0` に上げた）。Go のパッケージはすべて `internal/` の下にあり、外から import できる Go の API は無い。
- `go build` は `runtime/debug.ReadBuildInfo` に疑似版（例 `v0.0.0-20261208134731-801bdab06114+dirty`）と VCS のリビジョンを刻む。`go run` や `-buildvcs=false` では `(devel)` になる。`rista version` はこれを表示する（この作業で追加）。
- 配信は Cloudflare のドメインで、今は TinyGo 版と標準 Go 版の2つ（README には以前の TinyGo 比較用ページ `rista-wasm-tiny` へのリンクも残る）。手でデプロイしている。配信中のコミットは記録・表示していない（2026-12-14 からビルドしたページが自分のコミットを表示する。公開ドメインに出るのは次の手でのデプロイから。TODO の「公開ドメインへの再配信」の行は、デプロイ時点の HEAD を未確認とする）。
- CI は3つの仕事（`check`・`race`・`cpp`）。TinyGo の WASM の大きさは表示するだけで、予算は無い（ADR 0018 の問い 1・8）。

### 互換性の対象になりうるもの

| 対象 | 今の形 | 正本 |
|---|---|---|
| 言語の構文と意味 | 線形の `.rist`（`᛬` `᛫` `᚛…᚜`、予約語、型、組み込み関数、実行時エラー） | `specification/phase1.md`・`phase2.md`、ADR 0004〜0015（一部採用・提案が混ざる） |
| `.rist` のファイル | 今は線形のテキスト（UTF-8）。魔法陣の保存形式は未決定 | [ADR 0017](0017-spatial-editor.md)（提案） |
| 言語パック | `latin`（安定）と `younger`（安定。綴りは ADR 0016 段階 4 で、オーナーの委任により 2026-12-11 に決めた。それまでは試案 `younger-draft`） | [ADR 0016](0016-language-packs.md)（提案） |
| CLI | `rista run`・`check`・`fmt`・`cpp`（`[-pack ID] FILE`）、`fmt -to ID`、`packs`、`version`。終了コード 0・1（コンパイル・実行時エラー）・2（使い方）。診断は `FILE:行:列: 文` | `cmd/rista` |
| WASM の JS の API | `ristaEvaluate(src, input?, {pack}?)` → `{output?, error?}`、`ristaEvaluateCircle(diagram, input?, {pack}?)` → `{linear?, output?, error?}`、`ristaCircleTree(src, {pack}?)` → `{tree}` か `{error}`、`ristaConvert(src, from, to)` → `{text}` か `{error}`、`ristaPacks()` → `[{id, script, draft}]`。`ristaCollections()`（GC の回数）は検査のためだけのもので、互換性の対象ではない | `cmd/rista-wasm` |
| パックのデータ | `packs/packs.tsv`・`packs/<id>.tsv`（列は見出し行）、ページ用の `dist/packs/<id>.json` | `tools/packgen`、ADR 0016 |
| 生成 C++ | C++20 の1ファイル。文面は版ごとに変わりうる | `internal/cppgen`、ADR 0005 |
| 実行の上限 | `DefaultLimits` の値 | ADR 0005（上限は言語の意味ではない） |

## 選択肢

### 版の番号

1. **SemVer の 0.y.z**（提案）: 1.0 までは、互換性を壊す変更で y を上げ、壊さない追加と修正で z を上げる。Go のモジュールのタグ（`v0.y.z`）とそのまま合う。
2. 日付の版（CalVer、例 `2026.12.0`）: いつのものかはわかるが、互換性を壊したかどうかが番号からわからない。Go のモジュールのタグとしては `v2026.12.0` になり、メジャー版の規則（v2 以上はパスに `/v2026` が要る）とぶつかる。
3. 版を付けず、コミットだけで示す: 今と同じ。第三者が「どの版で再現したか」を言いにくい。
4. 構成要素ごとに別の版（言語・CLI・WASM の API・ファイル形式）: 正確だが、今の規模では管理の手間が大きい。ファイル形式の版だけは、ファイルの中に持つ（ADR 0017 の提案）。

### CHANGELOG

1. **手で書く `CHANGELOG.md`**（提案。[Keep a Changelog](https://keepachangelog.com/) の節: Added・Changed・Deprecated・Removed・Fixed・Security。先頭に「Unreleased」）。
2. コミットや PR の題から自動で作る: 今の PR の題は互換性を壊すかどうかを書いていないので、そのままでは使えない。
3. 作業報告（`docs/work-logs/`）で代える: 日本語の細かい記録で、利用者が版の差を知るには長すぎる。

## 決定（提案）

### 1. 版は 0.y.z、互換性を壊すと y を上げる

1.0 までは次のどれかを変えたら y を上げ、CHANGELOG の「Changed」か「Removed」に **Breaking** と書く。

- 言語: 今まで通ったプログラムが通らなくなる、または出力・実行時エラーが変わる変更（予約語・型・組み込み関数の名前と意味、整数・Float・文字列・コレクションの意味、評価順）。新しい予約語や組み込みの名前は、それを名前に使っていたプログラムを壊すので、これに入る。
- `.rist` のファイル: 今まで読めたファイルが読めなくなる変更。魔法陣のファイル形式は ADR 0017 が決まるまで互換性の対象にしない（決まったら、ファイルの中の版で移行を扱う）。
- 言語パック: `stable` のパックの綴りの変更。`draft`（試案）のパックは互換性の対象にしない（ADR 0016 の「試案」の印のとおり）。
- CLI: 副コマンド・フラグの名前と意味、終了コード、`rista packs` の列。
- WASM の JS の API: 上の表の関数の名前・引数・戻り値の鍵。
- パックのデータ: `packs/*.tsv` の列と `dist/packs/<id>.json` の鍵。

次は互換性の対象にしない（z で出せる）。CHANGELOG には書く。

- 診断の文面と位置（`FILE:行:列: 文` の形は保つ）。生成 C++ の文面（C++20 でコンパイルでき、同じ出力になることは保つ）。
- 実行の上限の値（ADR 0005。上限は実行環境のもの）。ただし下げるときは CHANGELOG の Changed に書く。
- WASM の大きさ、速さ、ページの見た目、`internal/` の Go のコード。

### 2. 版の示し方

- 版のタグは `v0.y.z`（Go のモジュールの規則）。`rista version` はタグからビルドするとその版を出す（Go のツールチェーンの仕組み）。
- ページは、ビルドしたコミット（`git rev-parse --short=12 HEAD`、コミット前の変更があれば `+dirty`、git が無ければ `unknown`）を `scripts/build-wasm.sh` で `index.html` に埋めて見出しの下に出す（2026-12-14。WASM の大きさを変えないため、WASM には入れない）。表示が示すのは HTML を作ったコミットで、WASM は同じビルドで作るが、キャッシュに古い WASM が残れば動いている WASM とは一致しない（WASM の中に版を持たせて照らし合わせるのは、大きさが増えるのでしていない）。公開用のビルド（`sh scripts/build-wasm.sh --release`、2026-12-22、問い 2 の答え）は、`+dirty` か `unknown` なら失敗する。既定のビルドは前と同じく印を付けるだけ。ページにタグの名前も出すかは決まっていない（今はコミットだけ。デプロイは手で行っている）。

### 3. CHANGELOG

- ルートに `CHANGELOG.md`（英語。CONTRIBUTING と合わせる）を、最初のリリースを決めたときに作る。それまでは作らない（空の CHANGELOG は誤解を招く）。
- PR の説明の「What」に、互換性を壊すかどうかを書く。リリースを作る人が CHANGELOG にまとめる。

### 4. リリースの点検表

実際に使う点検表は [docs/release-checklist.md](../release-checklist.md)（2026-12-22、問い 2 の答えに合わせて書いた）。下は提案した時点のもの。

1. `main` の最新のコミットで CI の3つの仕事がすべて成功している（skip は成功と数えない。ブラウザの確認は Playwright のある環境で手で実行し、結果を書く）。
2. 手元で [docs/building.md](../building.md) の手順を、書いてある版のツールで最初から実行し、同じ結果になる。
3. 両方の WASM をビルドし、大きさを記録する（TinyGo 版、標準 Go 版は `-trimpath -buildvcs=false` の値も）。前のリリースとの差を CHANGELOG に書く。
4. `examples/` のすべての例が `.out` どおりに動く（`TestExamples`）。生成 C++ を GCC と Clang でコンパイルして動かし、同じ出力になる（`scripts/check-cpp.sh` が `internal/compiler/testdata/*.cpp.golden` に続けて `examples/*.rist` の生成 C++ も確かめる。CI の `cpp` の仕事。2026-12-08 から。それまでは手で確かめる項目だった）。
5. CHANGELOG の「Unreleased」を版の節にし、日付を入れる。README・building.md の版の記述を直す。
6. オーナーが注釈つきのタグ `v0.y.z` を打つ。タグを打つ・公開する・配信するのはオーナー（または任された人）だけ。
7. 配信するなら、タグのコミットからビルドした `dist/` を配り、配ったものの SHA-256 を記録する。

### 5. リリースの成果物（提案）

- ソース: タグのコミット（GitHub が作るアーカイブで足りる）。
- WASM のページ: `dist/` 一式（`rista.wasm`・`wasm_exec.js`・`*.mjs`・`style.css`・`index.html`・`packs/*.json`）を1つのアーカイブにし、SHA-256 を添える。標準 Go 版は比較用で、成果物には入れない（2026-12-22、問い 2 の答え C）。
- CLI のバイナリ: 最初は出さない（`go install github.com/naki0227/rista/cmd/rista@v0.y.z` で作れる）。出すなら、確かめたプラットフォームだけ、`-trimpath` で作る。
- どの成果物にも、ライセンスが決まるまでは出さない（下の問い 1）。

## 欠点

- 0.y.z では、ほとんどの変更が「互換性を壊す」に入り、y がすぐ大きくなる。言語の多くが「提案」のままなので避けにくい。
- 診断の文面を対象から外すと、診断の文面を比べる教材やツールが版の z で壊れうる。
- 手で書く CHANGELOG は書き忘れが起きる。点検表で補うだけで、CI では確かめない。
- 版のタグを打つ人が限られるので、リリースが遅れうる。

## 見直し条件

- ライセンス・リリースの有無・連絡先をオーナーが決めたとき（この ADR の大半はそれを前提にしている）。
- ADR 0017 の魔法陣のファイル形式、ADR 0016 の綴りの採用が決まったとき（互換性の対象が増える）。
- 外から使う Go の API（`internal/` の外のパッケージ）を作るとき。
- 1.0 を目指すとき（何を凍らせるかを改めて決める）。

## オーナーに決めてほしいこと

1. ~~**ライセンス**~~: 答え済み（2026-12-11）。コードは MIT（`LICENSE`）、文書・仕様・言語パックのデータは CC BY 4.0（`LICENSE-docs`）。範囲と、他から取ったデータの扱いは `LICENSING.md`。著作権者の行は「naki0227 and the Rista contributors」（2026-12-14 のオーナーの答え）。リリースを出すかどうかは問い 2 のまま。
2. **答え（2026-12-22）: C**。タグを打ち、GitHub Releases に TinyGo 版のページ一式と SHA-256 を置く。公開ドメインはタグのコミットから配信する。標準 Go 版は比べる用のページとして残し、成果物には入れない。公開用のビルドが `+dirty` なら失敗させる。準備として点検表（[release-checklist.md](../release-checklist.md)）と `scripts/build-wasm.sh --release`（試験は `scripts/check-release-guard.sh`）を入れた。タグ・GitHub Releases・配信はオーナーの操作で、まだ行っていない。もとの問い: **リリースを出すかどうか、出す場所**: タグを打つか、GitHub Releases を使うか、配信中の2つのドメインを版に結びつけるか。標準 Go 版の WASM を成果物に入れるか。
3. **セキュリティの連絡先**: GitHub の private vulnerability reporting を有効にするか、ほかの連絡先（メールなど）を置くか。応答の目安を約束するか。誰がどの枝で修正を出すか（SECURITY.md は「未決定」と書いている）。私的な窓口が無いときの代わりの手順（SECURITY.md は「秘密の報告があるとだけ書いた公開 issue で私的な連絡先を求める」を提案として書いた）。公開デモのドメインの運営者を SECURITY.md に書くか（今は書いていない）。
4. **答え（2026-12-22）: A**。段階を分けて書く（正本は [building.md](../building.md#対応する環境)）。Linux x86-64 はすべて「対応」。macOS arm64・Windows x86-64・Linux arm64 は CLI を CI で確かめている。ブラウザは最新の Chromium 系で確かめていて、ほかは未確認。`go.mod` は 1.27 に上げた。`go 1.27` ではなく `go 1.27.0` と書いたのは、古い Go が自動で取りに行くツールチェーンの名前が `go1.27.0` で、`go1.27` は配布されていないため（2026-12-22 に proxy.golang.org で前者は有り、後者は 404）。もとの問い: **対応するプラットフォーム**: CI で確かめている Linux x86-64（Ubuntu 24.04）だけを「対応」とするか。macOS・Windows・arm64 を CI に加えるか。対応するブラウザ。`go.mod` の `go 1.23.0` を、確かめている 1.27 に上げるか。
5. **最初の版の番号**: `v0.1.0` から始めるか、ほかの番号にするか。どの時点（例: Phase 7 の終了）で最初のリリースにするか。
6. **互換性の範囲**: 上の決定 1 の線引き（診断の文面・生成 C++・上限の値を対象から外すこと、試案のパックを外すこと）でよいか。
7. **CHANGELOG の言語**: 英語（提案）か日本語か、両方か。
8. **碑文データベースへの報告**（2026-12-11 に追加）: 新フサルクのパックは Scandinavian Runic-text Database の碑文を例に引いている。その英語のページは「自分のアプリケーションで使うなら Uppsala runforum に報告する」ことを求める（`LICENSING.md` に原文）。報告するか。外への連絡なので、開発側はしていない。

## 確かめていないこと

- タグからビルドしたときの `rista version` の表示（タグを打っていないので）。Go のツールチェーンの仕様では、タグ `v0.y.z` のコミットから `go build` すると `v0.y.z` が入るが、この作業では実行していない。
- `go install …@version` の動き（公開されたタグが無いので）。
- Linux x86-64 以外での手順。
