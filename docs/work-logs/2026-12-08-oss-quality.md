# 作業報告: OSS 公開品質（Phase 7）の段階 1 — 再現手順・セキュリティ・版・例

- 日時: 2026-12-08 13:48〜14:13 UTC 頃（`date -u` で取得。最初の確認から最後の検証まで。各検証の時刻は下の表）。レビューへの対応は 14:21〜14:28 UTC 頃
- ブランチ: `claude/oss-quality`（`claude/step-debugger` の HEAD 801bdab の上）。コミット・push はしていない。
- 環境: Ubuntu 24.04.5 LTS x86-64（4 CPU、メモリ 15 GB）、Go 1.27.4、TinyGo 0.45.0（LLVM 22.1.4）、Node.js 24.23.0、g++ 13.3.0、clang 18.1.3、Playwright + Chromium 158.0.8127.88、Python 3.13.18。

## 目的

ロードマップの Phase 7「OSS公開品質」の終了条件「対応OS・ビルド・版管理・制約を説明し第三者が再現できる」に向けて、第三者がビルドと検査を再現でき、対応する環境・版・制約を知り、貢献の手順がわかるようにする。リリース・タグ・公開・ライセンスの選択は行わない（オーナーの判断）。

## 変更

- **CONTRIBUTING.md**（英語、書き直し）: 古い「コンパイラのコマンドは未実装」を消した。ci.yml の版（Go 1.27.x、TinyGo 0.45.0 と deb の SHA-256、Node 24）、Ubuntu での準備、`tools/check.sh` が実行するもの（`ristadebug` のテストと race、TinyGo のテスト、2つの WASM、辞書と魔法陣の不変性、Playwright があるときだけのブラウザの確認）、race、`scripts/check-cpp.sh`（g++ と clang）、CI と同じ差分テストのコマンドと `RISTA_CPP_DIFF`・`RISTA_CPP_DIFF_SEED`、ゴールデンの場所と更新（`-update` は `internal/compiler` と `internal/syntax` だけ）、ADR の手順（提案と採用、オーナーへの問い）、300 行の目安、PR の節（Why/What/Why not/Specification/Impact/Verification/Risk/Rollback/Remaining。レビューで Specification と Impact を追加）、史料の区別（attested/reconstructed/invented）、Private Vault は要らないこと。
- **SECURITY.md**（新規）: 範囲（実行の上限つきで未信頼のプログラムを動かす WASM のページ、CLI、パックと辞書、生成 C++ の文面）、サンドボックスでないもの（生成 C++ の実行）、プログラムにネットワーク・ファイルのアクセスが無いこと。報告は GitHub の private vulnerability reporting を提案し、有効にするか・連絡先はオーナーの判断と明記。メールアドレスや応答期限は書いていない。リリースが無いので、対応する版は無い。
- **docs/building.md**（新規）: 対応環境（CI の Ubuntu 24.04 だけ。他は未確認）、版、CI の3つの仕事の再現、2つの WASM のビルドの正確なフラグと大きさ、標準 Go 版の大きさがパスと VCS の刻印で変わること、ローカルでの配信、CLI、制約（上限、TinyGo のスタック 2 MB など）。README から辿れる。
- **docs/adr/0019-release-and-compatibility.md**（新規、提案）: 0.y.z、互換性を壊すものの線引き（言語・`.rist`・stable のパック・CLI・WASM の JS の API・パックのデータ。ADR 0017 のファイル形式は決めない）、CHANGELOG の方針、リリースの点検表、成果物、オーナーへの問い 7 つ。
- **`rista version`**（`cmd/rista/version.go`・`version_test.go`、`args.go`・`main.go`）: `runtime/debug.ReadBuildInfo` からモジュールの版、`vcs.revision`、`vcs.modified`、Go の版と OS/arch を出す。無ければ `(devel)`・`unknown`。`-version` は足していない（今の引数は副コマンドだけで、最上位のフラグが無いため。`rista -version` は使い方の誤りで 2）。`cmd/rista-wasm` は変えていない。
- **例**: `examples/README.md`（索引）、新しい例 `arrays.rist`・`strings.rist`・`dijkstra.rist`（+`.in`）・`wordcount.rist`（+`.in`）。すべての例に `.out` を足し、`TestExamples` が出力を `.out` と比べ、標準エラーが空であることも確かめるようにした。パックのゴールデン 8 件（`internal/syntax/testdata/packs/{latin,younger-draft}/`）を `-update` で作った。
- **試験の修正**: `internal/interp/circle_equiv_test.go` の `circleLayout`（試験だけの簡易な配置）は、子の円の半径を親の 1/10 に固定していた。項目が 14 個以上の円で子の円が隣り合うと、間隔 1.1r·sin(π/(k+1)) が必要な (r1+r2)(1+0.15) = 0.23r を下回り、`strings.rist`（最上位に 14 項目、隣り合う2つの関数）で「touches or crosses」になった。ページの `web/layout.mjs` は半径を計算するので問題ない（`check-circle-invariance.mjs` は新しい例でも成功）。子の半径を `r·min(0.1, 0.4·sin(π/(k+1)))` にして、どの k でも間隔を保つようにした。
- README（リンクと `rista version` の行）、TODO（Phase 7 の行）。

## 例の出力の確かめ方

`.out` は実行して作り、内容を手で確かめた。`arrays`: 累積和 0 70 155 217 308 386、308−70=238、`copy` した側だけ並ぶ、`pop` は末尾から 91・85、`grid[1]` を別名で書き換えると元も変わる。`strings`: ᚱ は U+16B1 = 5809、`carve the rune` を3ずらすと `fduyh wkh uxqh`、23 ずらすと戻る。`dijkstra`（無向 6 頂点 7 辺）: 0→2→4 が 9+2=11、0→2→3 が 20、頂点 5 は届かない。`wordcount`: 10 語、`the` 3・`and` 2・`ᚠᛖᚺᚢ` 2、コードポイント順で `ᚠᛖᚺᚢ` が最後、語の長さの集合 {3,4,5,6}。新旧すべての例の生成 C++ を g++ と clang++（`-std=c++20 -Wall -Wextra -Wpedantic -Werror` とサニタイザ）でコンパイルして動かし、`.out` と一致、標準エラーは空、終了コード 0（13:51 UTC 頃。CI の仕事には入れていない）。

## 測定

| | 値 |
|---|---|
| `dist/rista.wasm`（TinyGo） | 432,821 バイト（前と同じ。`cmd/rista-wasm` は変えていない） |
| `dist-go/rista.wasm`（既定のビルド、この作業ツリー） | 3,070,733 バイト |
| 標準 Go、`-trimpath -buildvcs=false` | 3,057,459 バイト（ADR 0018 の作業報告と同じ） |
| 同じソースを git の外の別のパスでビルド | 標準 Go 既定 3,070,707、`-trimpath -buildvcs=false` 3,057,459（`cmp` 一致）、TinyGo 432,821（`cmp` 一致） |

## 検証

| 時刻（UTC） | コマンド | 結果 |
|---|---|---|
| 13:59:12 | `gofmt -l .` | 出力なし |
| 13:59:12 | `go vet ./...` | 成功 |
| 13:59:12 | `go test ./...` | 成功（14 パッケージ ok、8 秒） |
| 13:59:20 | `go test -tags ristadebug ./internal/...` | 成功（13 パッケージ ok） |
| 13:59:28 | `CXX=g++ sh scripts/check-cpp.sh` | `C++ goldens: 79 ok`（73 秒） |
| 14:00:41 | `CXX=clang++ sh scripts/check-cpp.sh` | `C++ goldens: 79 ok`（68 秒） |
| 14:01:49 | `CGO_ENABLED=1 go test -race ./...` | 成功（14 パッケージ ok、52 秒） |
| 14:02:47 | `RISTA_CPP_DIFF=200 go test -run 'TestCPP(Input\|Float\|Builtin\|Text\|Heap\|Set\|Map\|MapRef)?Differential' -v ./internal/compiler`（g++） | 成功（PASS 9、SKIP・FAIL 0、221 秒） |
| 14:06:28 | 同じく `CXX=clang++ RISTA_CPP_DIFF_SEED=100000`、CI と同じ7つ | 成功（PASS 8、SKIP・FAIL 0、219 秒） |
| 13:54:13 / 14:10:07 | `sh tools/check.sh` | 2回とも終了コード 0（140 秒・117 秒）。ブラウザの確認は Playwright があったので実行され、両方の版で成功。`dist/rista.wasm: 432821 bytes` |
| 13:52 頃 | `node scripts/check-circle-invariance.mjs dist dist-go` | 成功（48 プログラム、各 3,840 回の変換。新しい例を含む） |
| 13:52 | `python3 -m http.server` で `dist/` を配信 | `rista.wasm` が `application/wasm`、`index.html` の題が TinyGo 版 |
| 13:49〜13:53 頃 | `rista version`（`go run`・`go build`・`go build -buildvcs=false`） | `(devel)`/`unknown`、`v0.0.0-20261208134731-801bdab06114+dirty`/リビジョン (modified)、`(devel)`/`unknown` |

表の `|` は、Markdown の表のためにエスケープしてある。実際のコマンドは CONTRIBUTING.md と building.md のとおり。

## レビューへの対応

2026-12-08 14:21〜14:28 UTC 頃（`date -u`。最初に取った時刻が 14:21:48 で、それより前の編集の時刻は取っていない）。レビューは別の作業ツリーの写しで行われ、挙動を変える不具合の指摘は無かった。指摘 13 件のうち 12 件を直し、1 件は一部を残した。

| # | 指摘 | 対応 |
|---|---|---|
| 1 | CONTRIBUTING の PR の節に仕様・影響が無い。作業報告の項目に変更理由・影響・CI が無い | PR の節に **Specification**・**Impact** を、作業報告の項目に変更理由・影響・CI を足した（AGENTS.md と同じ） |
| 2 | 書き直しで旧 CONTRIBUTING の3つの決まりが消えた | 「大きな言語・互換性・依存・設計の変更は実装前に issue で相談する」「最新の `main` から始める」「バグには回帰テスト、言語の変更には `examples/` の例」を戻した |
| 3 | ADR 0019 の「`main` から手でデプロイ」「2つのドメイン」 | 「手でデプロイしている。配信中のコミットは記録・表示していない（TODO の再配信の行はデプロイ時点の HEAD を未確認とする）」に直し、README に残る3つ目のページ `rista-wasm-tiny` にも触れた |
| 4 | SECURITY.md が GC のペーシングを決まったことのように書く | ADR 0014 が提案でオーナーの確認待ち（TinyGo の内部・ヒープが上限に達した後）と書き、実行で伸びた WASM のメモリはページを読み直すまで戻らないことを足した |
| 5 | 上限の「配列の要素」が狭い | SECURITY.md は「arrays and collections (Heap, Set, Map)」、building.md は「1回の実行で作った配列（`chars` の結果を含む）とコレクション（Heap・Set・Map）の要素の合計」に直した（`m.alloc`/`m.count` を確かめた） |
| 6 | ADR 0019 の点検表 4 が、check-cpp が例を確かめるように読める | check-cpp が確かめるのは `internal/compiler/testdata/*.cpp.golden` だけで、例の生成 C++ は check-cpp が例を含むまで手で確かめる、と書いた |
| 7 | building.md の「実際に実行した」が準備の手順にまで及ぶ | 準備の手順は ci.yml から写したものと明記した。そのうえで直した手順を 14:21:48 UTC（building.md）と 14:23:21 UTC（CONTRIBUTING.md）に書いたとおり実行した。SHA-256 の照合は成功、`dpkg -i` は同じ 0.45.0 を入れ直し、`apt-get` は1回目に `libclang-rt-dev` だけを新しく入れ、2回目は何も入れなかった。Go と Node.js の入れ方は確かめていないと書いた |
| 8 | 手順がリポジトリのルートに未追跡のファイルを残す | CLI の手順は `t=$(mktemp -d)` の下に `rista`・`a.rist`・`answer.cpp`・`answer` を作るようにし、`-trimpath` の行は `"${TMPDIR:-/tmp}/rista-go.wasm"` に、deb は `dir=$(mktemp -d)` の下に置くようにした（ci.yml の `$RUNNER_TEMP` と同じ形）。14:22:21 UTC に CLI の手順を書いたとおり実行（終了コード 0、42/true、ダイクストラ、パックの往復、C++、`packs`、`version`）。`-trimpath` の行は 3,057,459 バイト。どちらの後も `git status` に新しい未追跡のファイルは無い。`.gitignore` は変えていない |
| 9 | SECURITY.md の「`go build` ならコミットが出る」 | 「git の作業ツリーで `go build` したとき。`go run`・`-buildvcs=false`・ソースのアーカイブ・`go install` は `revision: unknown` なので、コミットを手で書く」に直した。README の `version` の行の注も同じ理由で「git の作業ツリーで」を足した |
| 10 | SECURITY.md がオーナーの決めていない方針を約束する | 「修正は `main` へ」「maintainers が best-effort で対応」を消して「未決定（ADR 0019 の問い 3）」にし、公開 issue で私的な窓口を求める手順は「提案で、決まった方針ではない」とした。ドメインの「owned and operated by the repository owner」は確かめられないので消した。ADR 0019 の問い 3 に、修正を出す枝と担当、代わりの手順、デモのドメインの運営者を書くかを足した |
| 11 | `TestExamples` の報告 | `.out` が無ければ `continue`。終了コード・標準エラーと標準出力の不一致を別の文で報告する。`examples/*.out`・`*.in` に対応する `.rist` が無ければ失敗する。変異で確かめた: `sum.out` を消すと「needs its expected output」の1件だけ、`orphan.in` を置くと「has no matching .rist」で FAIL、戻すと ok |
| 12 | README が古い | 一部対応。差分テストの行を CI と同じ正規表現と `-v` にし、clang の行は building.md を指すようにした。14:23:45 UTC に書いたとおり実行して成功（PASS 9、FAIL・SKIP 0。同じコマンドを 14:02:47 に実行した結果が Go のテストのキャッシュから返った）。**残した**: README の「実装言語…は未決定」と Status の文、`answer.cpp` をルートに作る README の CLI の行。実装言語の記述は、ADR 0003（採用）と ADR 0001（proposed）をどう README に要約するかの判断を含み、この PR の目的（再現手順）から外れるので、README を整える別の PR に回す |
| 13 | CONTRIBUTING の check-cpp の説明に `-fno-sanitize-recover=all` が無い | 足した（`scripts/check-cpp.sh` の 19 行目と同じ） |

### 最後の検証

| 時刻（UTC） | コマンド | 結果 |
|---|---|---|
| 14:23:50 | `gofmt -l .` | 出力なし |
| 14:23:50 | `go vet ./...` | 成功 |
| 14:23:50 | `go test ./...` | 成功（14 パッケージ ok、10 秒） |
| 14:24:00 | `go test -tags ristadebug ./internal/...` | 成功（13 パッケージ ok、8 秒） |
| 14:24:08 | `sh tools/check.sh` | 終了コード 0（131 秒）。ブラウザの確認は両方の版で実行（Chromium 158.0.8127.88）。魔法陣 48 プログラム × 3,840 回。`dist/rista.wasm: 432821 bytes`（変わらず）、`dist-go/rista.wasm` 3,070,733 バイト |
| 14:26:19 | `CXX=g++ sh scripts/check-cpp.sh` | `C++ goldens: 79 ok`（g++ 13.3.0、75 秒） |

レビュー後に race・clang の check-cpp・clang の差分テストは再実行していない（変えたのは文書と `cmd/rista` のテストだけ。前の結果は上の「検証」の表）。

## 確かめていないこと

- Linux x86-64 以外（macOS・Windows・arm64）、Go 1.27 より前（`go.mod` は 1.23.0）、Chromium 以外のブラウザ、`file://` でページを開くこと。
- GitHub Actions 上での実行（push していない）。手元では CI と同じコマンドを実行した。
- タグからビルドしたときの `rista version`、`go install …@version`（タグを打っていない）。
- GitHub の private vulnerability reporting が有効かどうか（リポジトリの設定はオーナーの操作）。
- 共通知識 Vault は、この作業環境では参照していない（参照の権限を確かめていない）。Vault への反映もしていない。

## 次回

最初に読むファイルは `docs/adr/0019-release-and-compatibility.md` の「オーナーに決めてほしいこと」。最初のコマンドは `sh tools/check.sh`。オーナーの答えが出たら、ライセンス・SECURITY.md の窓口・CHANGELOG を別の PR で反映する。例の生成 C++ を `scripts/check-cpp.sh` で毎回確かめるかどうかも、別の PR で検討する。

## 談話室のレビューへの対応（2026-12-08 14:48 UTC)

- ライセンスが無いと他の人は複製・改変・配布できないので、参加を呼びかける前に決めるべき（#2495・#2497）: CONTRIBUTING.md の冒頭に「ライセンスはまだ無い。決まるまで貢献を受ける条件も決まらない」の注意を置き、ADR 0019 の問い 1 に「参加を広く呼びかけるより先に決める」ことを足した。ライセンスそのものは選んでいない。
- 「生成 C++ は隔離なし」を実行コマンドのすぐ横にも（#2498）: README と docs/building.md の `rista cpp … && ./answer` の直前の行に注釈を足した。
