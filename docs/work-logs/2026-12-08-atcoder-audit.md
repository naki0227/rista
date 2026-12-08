# 作業報告: AtCoder の典型問題で Rista の不足を洗い出す

- 日時: 2026-12-08。問題を書いて測る作業は別の2つの作業で 20:12 UTC 頃まで（書き手 A・B）。この報告の作業（確かめ直し・例の取り込み・文書・検証）は 20:16 UTC 頃〜20:30 UTC 頃（`date -u` で取得。最初の取得が 20:16:51、検証の開始が 20:19:17・20:24:02、文書の終わりが 20:26:43）。レビューへの対応は 20:35〜20:52 UTC 頃（開始 20:35:13、検証 20:42:44〜20:50:32）
- ブランチ: `claude/atcoder-audit`（`claude/string-append` の `fa9c537` の上）。コミット・push はしていない
- 環境: Go 1.27.4、TinyGo 0.45.0、Node 24.23.0、g++ 13.3.0、clang 18.1.3、Playwright + Chromium 158.0.8127.88。時間は手元の VM の壁時計で、1回の計測（ゆれは ±10% 程度）

## 目的

TODO「AtCoder の問題を解けるようにする」の点検。ABC によく出る型の問題を Rista で書いて、`rista run` と生成 C++ の両方で解けるか、どこで詰まるかを調べる。解けた問題を回帰の材料として CI に入れ、詰まったところを、直せるバグと、設計の判断が要る不足に分けて記録する。

## したこと

1. 2人の書き手が、それぞれ別に問題を書いた（A: 16 本、B: 15 本。問題文と入力は自作で、AtCoder の問題文や入力は写していない）。期待する出力は、Rista とは別に書いた Python（編集距離だけ C++）の参照解で作った。中くらいの入力では 31 本すべてが両方の実行系で期待どおり。上限いっぱいの入力（N = 2×10^5 など）では、`rista run` が最後まで動いたのは 9 本、21 本は実行の上限、1 本は Int のあふれで止まった。生成 C++ はあふれの 1 本と深い再帰の 1 本（既定の 8 MB のスタック）を除いて全部通った。
2. 報告された不足を、今の木で最小の再現を書いて1つずつ確かめた（下の表）。どれも報告どおりに再現した。
3. 16 本を小さい入力（数十〜数百バイト）にして [examples/atcoder/](../../examples/atcoder/README.md) に置いた。入力は書き手の生成器を小さい大きさで回して作り、出力は参照解で作った。上限いっぱいの入力はリポジトリに入れていない。
4. 不足を [docs/atcoder-gaps.md](../atcoder-gaps.md) に G-1〜G-16 としてまとめ、オーナーへの問いを [owner-decisions.md](../owner-decisions.md) の新しい節「AtCoder の不足」に載せた（「先に答えてほしい」8件には足していない）。

## 変更

- `examples/atcoder/`（新規）: 16 本の `.rist`・`.in`・`.out` と `README.md`（問題の説明の表）。Rista にはコメントがない（G-14）ので、問題の説明はファイルの頭ではなく README の表に書いた。`tsp_bitdp.rist` だけ書き手の版から `rista fmt` で整形し直した（`s & (1 << u)` の括弧が外れる。今の優先順位（D0010-1 の案 A）では意味は同じ。atcoder-gaps.md の G-12）。
- `cmd/rista/main_test.go`: `exampleDirs`・`examplePaths` を足し、`TestExamples` が `examples/` と `examples/atcoder/` の両方を読むようにした（整形・終了コード・標準エラー・`.out`、対になる `.rist` のない `.in`・`.out` の検出）。
- `cmd/rista/packs_test.go`: `TestFmtConvertExamples`（`younger-draft` との往復と、変換後の実行）も `examplePaths` を使う。
- `scripts/check-cpp.sh`: 生成 C++ の例の繰り返しに `examples/atcoder/*.rist` を足した。名前は `example-atcoder-<名前>` にして、2つのディレクトリで同じ名前があってもぶつからないようにした。パターンに合うファイルがないときは、黙って抜けずに失敗する。
- `cmd/rista/atcoder_test.go`（新規）: `TestAtCoderEdgeCases`。`.in` が通らない -1 の分かれ道と、1 マス・1 頂点の入力。
- `cmd/rista/atcoder_max_test.go`・`atcoder_max_graph_test.go`・`atcoder_max_seq_test.go`・`atcoder_max_dp_test.go`（新規、レビューへの対応 2）: `TestAtCoderMax`。上限いっぱいの入力を固定の種で作り、16 本がどの上限で止まるかを表 `maxCases` で固定する。`RISTA_ATCODER_MAX=1` のときだけ動く。
- `internal/interp/examples_test.go`・`race_on_test.go`・`race_off_test.go`（新規）と `circle_equiv_test.go`・`debug_test.go`: 魔法陣の同値性とデバッガの試験が atcoder の例も読む（デバッガは `-race` のときだけ除く）。`scripts/check-circle-invariance.mjs` も同じ。
- 文書: `docs/atcoder-gaps.md`（新規）、`docs/owner-decisions.md`（`G-` の ID の説明と「AtCoder の不足」の節）、`examples/README.md`（atcoder への案内）、`TODO.md`（AtCoder の行）。

パックのゴールデン（`internal/syntax/testdata/packs/`）と認識の評価の試験は、今までどおり `examples/*.rist` だけを読む。16 本ぶんのゴールデンを増やさないため。魔法陣の同値性・デバッガの試験と `scripts/check-circle-invariance.mjs` は、レビューを受けて atcoder の例も読むようにした（下の「レビューへの対応」）。

## 理由

- 例をサブディレクトリに分けたのは、言語の機能を1つずつ見せる `examples/` の例と、問題を解く例とで役割が違うため。もう1つの案は `internal/compiler/testdata` のゴールデンにすることだったが、あれは生成 C++ の文面（`.cpp.golden`）を固定する場所で、問題を解く例には重い。
- 入力を小さくしたのは、CI の時間の増え方を小さくし（インタプリタで各 0.04 秒以下、全体で 1 秒未満）、インタプリタの上限に届かないため。ただし CI の時間は増える。`scripts/check-cpp.sh` は例ごとにサニタイザつきでコンパイルするので、16 本ぶんで g++ 約 21 秒・clang++ 約 17 秒（既存の 10 本は g++ 約 9 秒。レビューでの計測、4 コア）、各ジョブの約 2〜2.5 割にあたる。Go のテストの増分は、下の「レビューへの対応」を見てほしい。`scripts/check-cpp.sh` のコンパイルを並列にするのは、別の PR の候補。上限いっぱいの入力での計測は、この報告と atcoder-gaps.md に残した。
- 「ただのバグ」（結果が違う、落ちる、生成 C++ がコンパイルできない、インタプリタと違う）は見つからなかったので、直したコードはない。生成 C++ の遅さ（G-3・G-4・G-8）は設計の判断は要らないが、G-3 は単純に参照を返すと `g[0][f(g)]` で参照がぶら下がるので、評価の順序を変えない形を設計して差分テストで確かめる必要がある。点検の PR に混ぜず、別の PR にする。
- 上限の値（G-1・G-6・G-7）、レコード（G-2）、構文（G-10・G-11・G-14）は、ADR 0005 でオーナーが決めた枠組みや未決定の問いに関わるので、実装せず問いにした。

## 確かめた不足（2026-12-08、この木で）

| ID | 最小の再現 | 結果 |
|---|---|---|
| G-1 | `n := readInt()᛬ VAR i Int᛬ FOR i < n { i = i + 1᛬ }᛬ print(i)᛬`、入力 1000001 | `1:28: iteration limit exceeded` |
| G-2 | `examples/dijkstra.rist` に 2×10^5 頂点の一直線（重み 10^9） | 両方の実行系で `35:24: integer overflow` |
| G-2 | `sort([[1᛫ 2]᛫ [0᛫ 5]])`、`VAR h Heap[[]Int]` | 型エラー |
| G-3 | 50,000 文字の1行を `g[0][c]` で数える | 生成 C++ 4.69 秒、`run` 0.008 秒 |
| G-4 | 50,000 文字の s を `isA(s᛫ i)` に渡す | 生成 C++ 0.27 秒、`run` 0.009 秒 |
| G-5 | 10^5 頂点の一直線を再帰の DFS（下の `dfs_rec`） | `run` は `99999`、生成 C++ は既定の 8 MB で終了コード 139 |
| G-6 | 2×10^5 行の `print` | 95,325 行で `output limit exceeded` |
| G-7 | `fill(6000000᛫ 0)` を3回、`fill(5001᛫ fill(5001᛫ 0))` | `array limit exceeded` |
| G-8 | 10^6 個の `readInt` の和 | 生成 C++ 0.34 秒、`sync_with_stdio(false)` を手で足して 0.08 秒、`run` 0.16 秒 |
| G-9 | `x := 3037000500᛬ print(x * x)᛬` | `integer overflow` |
| G-10 | `x += 1`・`x++`・`a᛫ b = b᛫ a`・三節の `FOR` | 構文エラー |
| G-11 | 関数からトップレベルの `MOD`、トップレベルの `RETURN`、`exit(0)` | `undefined: MOD`・`RETURN is not inside a FUNC`・`undefined: exit` |
| G-12 | シャドーイング、`VAR x Int = 1e9`、`-9223372036854775808` | 仕様どおりのエラー |
| G-13 | `last := 0` | `last is predeclared and cannot be declared` |
| G-14 | `x := 1᛬ // hi` | `unexpected "/"` |
| G-15 | `Map[Int]Map[Int]Int`、`print([[1᛫ 2]᛫ [3]])` | 型エラー |
| G-16 | `gcd(4᛫ 6)` | `undefined: gcd` |

G-5 の再帰の DFS（書き手 A の `dfs_rec.rist`。例には入れていない）:

```
FUNC dfs(adj [][]Int᛫ depth []Int᛫ v Int᛫ p Int) {
    VAR e Int᛬
    FOR e < len(adj[v]) {
        u := adj[v][e]᛬
        IF u != p {
            depth[u] = depth[v] + 1᛬
            dfs(adj᛫ depth᛫ u᛫ v)᛬
        }
        e = e + 1᛬
    }
}
```

## 書き手の計測（上限いっぱいの入力）

上限を外した「診断用のビルド」は、書き手が作業用の写しで上限の定数を上げて作ったもので、リポジトリには入れていない。

| 本数 | `rista run` | 上限を外したビルド | 生成 C++（`-O2`） |
|---|---|---|---|
| A 16 本 | 4 本が通る（連結成分 0.46 秒、Union-Find 0.15 秒、Map のダイクストラ 0.31 秒・88 MB、尺取り 0.09 秒） | 0.15〜1.2 秒で全部通る（あふれ・深い再帰を除く） | 0.07〜0.48 秒。100×10,000 の迷路だけ 4.40 秒（G-3） |
| B 15 本 | 5 本が通る（gcd/lcm、ランレングス、Map の数え上げ、Float の出力、大きな入力） | 0.12〜1.93 秒で全部通る | 0.01〜0.43 秒。5×200,000 の迷路だけ 57.9 秒（G-3） |

上限を外したインタプリタは生成 C++ の 2〜14 倍（A の中央値 4〜5 倍）。

## 影響

- 言語・インタプリタ・生成 C++ は変えていない。CI で確かめる例が 10 本から 26 本になる（`TestExamples`・`TestFmtConvertExamples`・`scripts/check-cpp.sh`）。`scripts/check-cpp.sh` は g++ で約 100 秒（16 本ぶん、サニタイザつきのコンパイルが増えた。レビューの計測で g++ +21 秒・clang++ +17 秒）。
- WASM の大きさは変わらない（`dist/rista.wasm` 441,349 バイト。Go のコードを変えていない）。

## CI・検証（すべて今の木で実行。レビューへの対応のあと、20:42:44〜20:50:32 UTC）

| コマンド | 結果 | 時間 |
|---|---|---|
| `gofmt -l .` | 出力なし | 0 秒 |
| `go vet ./...` | 成功 | 1 秒未満（キャッシュ） |
| `go test -count=1 ./...` | 成功 | 12 秒 |
| `go test -count=1 -tags ristadebug ./internal/...` | 成功 | 23 秒（対応前 12 秒。デバッガの試験が atcoder の例も読むため） |
| `CGO_ENABLED=1 go test -count=1 -race ./...` | 成功 | 56 秒 |
| `sh tools/check.sh` | 成功（ブラウザの検査も実行。魔法陣の不変性は 80 本 × 6,400 回、`dist/rista.wasm` 441,349 バイト） | 185 秒（対応前 156 秒） |
| `CXX=g++ sh scripts/check-cpp.sh` | 成功（ゴールデン 81、例 26） | 100 秒 |
| `CXX=clang++ sh scripts/check-cpp.sh` | 成功（ゴールデン 81、例 26） | 92 秒 |

ログは作業用の一時ディレクトリに置いた（リポジトリには入れない）。対応前の検証（20:19〜20:27 UTC）も同じ8つがすべて成功した。

`TestExamples` が atcoder の例を見ていることは、`lis.out` を一時的に書き換えて失敗することで確かめた（戻してから上の検証をした）。

## レビューへの対応（20:35〜20:52 UTC）

敵対的レビューの指摘 8 件をすべて受け入れた。

1. 対話型の問題が両方の実行系で止まる → G-17 として問いにした（`rista run` の `io.ReadAll`、生成 C++ の `istreambuf_iterator` と flush なしを、二分探索で数を当てるプログラムと Python のジャッジで再現。どちらも `timeout 5` で 124）。この PR では決めない。
2. Float の数学関数が `sqrt` だけ → G-18（ADR 0009・0010 に関係。10 個の関数が `undefined` になることを再現）。三角関数で Go と C++ の最後の桁が違いうることを、同値性の問いとして足した。
3. `/`・`%` が 0 方向に切り捨て → G-12 に回避策（`((a % m) + m) % m` と床の除算。`-7 / 2` → `-3`、`-7 % 3` → `-1` を両方で再現し、回避策の関数も確かめた）、G-16 に組み込みの問いを足した。
4. 「CI の時間を増やさず」は誤り → 直し、check-cpp の増分（レビューの計測）を書いた。
5. 魔法陣の同値性・デバッガの試験が atcoder の例を読まない → `internal/interp/examples_test.go` に共通の `examplePaths` を置き、両方の試験と `scripts/check-circle-invariance.mjs` が atcoder も読むようにした。名前は `atcoder/lis.rist` のように、ディレクトリを含める。ただし、レビューの「約 0.5 秒」は `ristadebug` のタグなしの計測で、デバッガの試験は入っていなかった。測ると、`go test -tags ristadebug ./internal/interp` が 2 秒 → 16 秒、`tools/check.sh` の `-race -tags ristadebug` が 16 秒 → 121 秒（4 コア）。そこで、デバッガの試験は `-race` のときだけ atcoder を除く（`race_on_test.go`・`race_off_test.go` の `raceEnabled`）。タグなしの魔法陣の試験は `-race` でも全部読む（5 秒）。一時的な試験で、`-race` なしでは 16 本すべて、`-race` では 0 本が入ることを確かめた。
6. G-3・G-4 の「設計の判断は不要」と D0008-7 → atcoder-gaps.md・owner-decisions.md・TODO に「D0008-7 の表現（`shared_ptr<vector>`）は変えず、補助関数の内側だけを変える」と書いた。
7. 2 つの例が D0010-1（優先順位、確認待ち）の案 A に頼る → G-12 に書き、`rista fmt` が括弧を残すかを問いにした。
8. 細かい点: G-6 の出典を phase2.md の表に直した（ADR 0005 は値を書いていない）。G-14 に ADR 0001 の欠点を引いた。owner-decisions.md の冒頭に日付つきの追記を書いた。`.in` が通らない -1 の分かれ道は `cmd/rista/atcoder_test.go` の `TestAtCoderEdgeCases`（10 件）で確かめ、同じ入力で生成 C++（g++ -O2）の出力も一致することを手で確かめた。

## レビューへの対応 2: 上限いっぱいの入力を作るテスト（2026-12-08 22:24〜22:27 UTC 頃）

PR #43 のレビュー: 点検の上限いっぱいの入力がリポジトリにないので、不足を直しても誰も再現できない。生成器を残し、各問題がどの上限で止まるかを記録して、次に止まる所を追えるようにしてほしい。

- 時刻（`date -u`）: この節の作業はコンテナの再起動で一度中断し、途中の変更を読み直して続けた。中断前の時刻は取れていない。再開後の検証は 22:24:12〜22:25:23 UTC。
- 追加: `cmd/rista/atcoder_max_test.go`（`TestAtCoderMax`、結果の表 `maxCases`、比較の補助）と生成器 3 ファイル（`atcoder_max_graph_test.go`・`atcoder_max_seq_test.go`・`atcoder_max_dp_test.go`、各 300 行以下）。新しい依存はない。Python はリポジトリに入れていない（点検の生成器 `gen.py` の形・制約を Go で書き直した）。
- しくみ: 16 本それぞれについて、固定の種（`rand.NewPCG`）で上限いっぱいの入力と、Rista と別に Go で書いた解の出力を作り、`rista run` と同じ `run` 関数（既定の上限）で動かす。最後まで動く例は出力全体を、止まる例は診断の先頭（`iteration limit exceeded` など。行:列は除く）と、そこまでの出力が期待の先頭であることを確かめる。表と違えば、`maxCases` と atcoder-gaps.md の G-1 の表を直すよう促して失敗する（表の 2 行を一時的に書き換えて、その文面で失敗することを確かめ、戻した）。
- 環境変数で分けた: `RISTA_ATCODER_MAX` がないと `t.Skip`（実行のしかたを表示）。既定の `go test` と CI では動かない。`=1` で既定の上限、`=nolimits` で上限を外して 16 本とも Go の解と同じ出力になるかを見る。
- 結果（既定の上限）: 最後まで動く 3 本（components・dijkstra_map・unionfind）、反復の上限 9 本（bit_inversions・bsearch_answer・compress・grid_bfs・knapsack・lis・prefix2d・segtree_rmq・tsp_bitdp）、出力の上限 3 本（ncr・sortpairs・toposort）、配列の上限 1 本（editdist）。表は atcoder-gaps.md の G-1。
- 点検の入力との突き合わせ: 点検の `_max.in`（書き手 A・B）を、今の木で作ったバイナリと examples/atcoder の `.rist` で動かした。16 本とも、このテストと同じ結果（同じ上限で止まる、または最後まで動く）で、最後まで動く 3 本は `_max.out` と一致、止まる 13 本は出力が `_max.out` の先頭と一致した。止まる位置は反復の上限では入力で変わる（bit_inversions は点検の入力で 2:5、このテストで 19:1。segtree_rmq は 4:5 と 13:5。ほかは同じ位置）ので、テストは位置を記録するだけにした。

| コマンド | 結果 | 時間 |
|---|---|---|
| `RISTA_ATCODER_MAX=1 go test -count=1 ./cmd/rista -run TestAtCoderMax -v` | 成功（16 本が表どおり） | テスト 3.8 秒、コンパイルを含め 7.7 秒 |
| `RISTA_ATCODER_MAX=nolimits go test -count=1 ./cmd/rista -run TestAtCoderMax -v` | 成功（16 本とも Go の解と同じ出力。最長は editdist の 2.1 秒） | テスト 8.3 秒 |
| `gofmt -l .` | 出力なし | 0 秒 |
| `go vet ./...` | 成功 | 1 秒 |
| `go test -count=1 ./...` | 成功（`TestAtCoderMax` は SKIP） | 14 秒 |

race・`tools/check.sh`・`scripts/check-cpp.sh` はこの対応では回していない（変更はテストのファイルと文書だけで、既定では飛ぶテスト）。

## レビューへの対応 3: 次に止まる上限・種（2026-12-08 22:29〜22:34 UTC）

`TestAtCoderMax` のレビュー（阻むものはなし、直す指摘 4 つ）への対応。

1. 表が最初の上限しか記録せず、次に止まる所を追えない → `maxCases` に `next`（止まった上限だけを外したときの結果）を足し、`RISTA_ATCODER_MAX=next` で確かめるようにした。G-1 の表に「次に止まる上限」の列を足した: compress・prefix2d・segtree_rmq は出力の上限（37:1・24:1・57:1）、editdist は反復の上限（25:5）、ほかの 9 本は最後まで動く。
2. 種が表の行の位置で決まり、例を足すと後ろの行の入力が変わる → 種を例の名前の FNV-64a から作るようにした。種が変わったので結果を測り直した。表は変わらず、反復の上限で止まる位置は bit_inversions が 19:1 から 9:5 に変わった（ほかは同じ）。2 回の実行で入力のバイト数は同じ。
3. 反復の上限で止まる 9 本は何も書かずに止まるので、`=1` では出力を確かめていない → 変更なし。G-1 の節に、出力全体は `next`・`nolimits` で確かめると書いた。
4. 呼び出し回数・スタック・文字列の上限の変更には気づけない → G-1 の節にそう書いた。
5. 一覧の G-1 の行の言い方 →「16 本の上限いっぱいの結果（G-6・G-7 で止まるものを含む）は G-1 の表」に直した。
6. 前の報告の segtree_rmq の位置の取り違え → 文書は正しかった。PR の説明に持ち込まない。

点検の入力との突き合わせ: 作業木の写しで `DefaultLimits` の反復・出力・配列の上限をそれぞれ 1<<40 にしたバイナリを作り、点検の `_max.in` で 16 本を動かした。止まる 13 本の次の結果は表と同じ（最後まで動く 9 本は `_max.out` と一致、ほか 4 本は同じ上限・同じ位置）。作業木の `internal/interp/interp.go` は変えていない（`cmp` で確認）。`compress` の `next` を一時的に `""` にすると、表を直すよう促して失敗することを確かめ、戻した。

| コマンド | 結果 | 時間 |
|---|---|---|
| `RISTA_ATCODER_MAX=1 go test -count=1 ./cmd/rista -run TestAtCoderMax -v` | 成功（16 本が表どおり） | テスト 3.8 秒、全体 4.3 秒 |
| `RISTA_ATCODER_MAX=next go test -count=1 ./cmd/rista -run TestAtCoderMax -v` | 成功（13 本が表どおり、最後まで動く 3 本は SKIP） | テスト 6.4 秒、全体 6.8 秒 |
| `RISTA_ATCODER_MAX=nolimits go test -count=1 ./cmd/rista -run TestAtCoderMax -v` | 成功（16 本とも Go の解と同じ出力） | テスト 8.9 秒、全体 9.1 秒 |
| `gofmt -l .` | 出力なし | 0.07 秒 |
| `go vet ./...` | 成功 | 0.2 秒（キャッシュあり） |
| `go test -count=1 ./...` | 成功（`TestAtCoderMax` は SKIP） | 13.2 秒 |

race・`tools/check.sh`・`scripts/check-cpp.sh` は回していない（変更はテストのファイルと文書だけ）。

## 未確認

- AtCoder のジャッジ（スタックの大きさ、コンパイラの版とフラグ）での提出。ADR 0011 の「AtCoder は 1 GB」は確かめていない。
- 書き手 A・B の上限いっぱいの計測は、この作業では一部（G-3・G-4・G-5・G-8 の再現）しか測り直していない。表の数字は書き手の報告による。
- 共通知識 Vault は参照も更新もしていない（この作業の環境では使えない）。

## 次回の最初のファイル・コマンド

- [docs/atcoder-gaps.md](../atcoder-gaps.md) の「次の作業」。上限や実行系を変えたら `RISTA_ATCODER_MAX=1 go test -count=1 ./cmd/rista -run TestAtCoderMax -v` と `RISTA_ATCODER_MAX=next …` で G-1 の表のどれが動くようになったか、次にどの上限で止まるかを確かめる。最初は G-3: `internal/cppgen/array.go` の `index`（`rista_get` が値で返す）と `internal/cppgen/text.go` の `rista_char`。`go test ./internal/compiler -run 'TestCPP.*Differential'` と `CXX=g++ sh scripts/check-cpp.sh` で評価の順序が変わらないことを確かめる。
- オーナーの答え（G-1・G-6・G-7・G-9・G-10・G-11・G-14・G-15、D0011-2、D0015-1）が来たら、atcoder-gaps.md と該当する ADR を直す。
