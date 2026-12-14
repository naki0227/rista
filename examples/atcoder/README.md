# AtCoder の典型問題

AtCoder Beginner Contest（ABC）によく出る型の問題を、Rista（`latin` パック）で解いた例。問題文と入力はこのリポジトリで書いたもので、AtCoder の問題文や入力を写したものではない。Rista にはまだコメントがない（[atcoder-gaps.md](../../docs/atcoder-gaps.md) の G-14）ので、問題の説明はこの表に書く。

どれも `<名前>.in` を標準入力にして `<名前>.out` を出す。`cmd/rista` の `TestExamples` がインタプリタで、`scripts/check-cpp.sh` が `rista cpp` の生成 C++（警告をエラーにし、サニタイザつき）で確かめる。`TestFmtConvertExamples` は `younger` パックとの往復も確かめる。`.in` が通らない分かれ道（届かないときの -1、閉路、1 マス・1 頂点）は `cmd/rista` の `TestAtCoderEdgeCases` が確かめる。魔法陣の同値性（`internal/interp` と `scripts/check-circle-invariance.mjs`）とデバッガの試験もこの例を読む（デバッガの試験は、遅くなりすぎるので `-race` のときだけ除く）。

```sh
go run ./cmd/rista run examples/atcoder/grid_bfs.rist < examples/atcoder/grid_bfs.in
```

入力は小さい。上限いっぱいの入力（N = 2×10^5 など）は、インタプリタでは実行の上限（反復 1,000,000 回・出力 1 MiB・配列 16,777,216 要素）に届くものが多いので、ファイルとしては置かない。代わりに `cmd/rista/atcoder_max_test.go` の `TestAtCoderMax` が、上限いっぱいの入力を固定の種で作り、19 本それぞれが最後まで動くか、どの上限で止まるかを確かめる（結果の表は atcoder-gaps.md の G-1）。数 MB の入力を作って数秒かかるので、環境変数をつけたときだけ動く（CI では飛ばす）:

```sh
RISTA_ATCODER_MAX=1 go test -count=1 ./cmd/rista -run TestAtCoderMax -v         # 既定の上限で、G-1 の表どおりか（約 4 秒）
RISTA_ATCODER_MAX=next go test -count=1 ./cmd/rista -run TestAtCoderMax -v      # 止まった上限だけを外して、次に止まる上限が表どおりか（約 7 秒）
RISTA_ATCODER_MAX=nolimits go test -count=1 ./cmd/rista -run TestAtCoderMax -v  # 上限を外して、19 本とも正しい出力か（約 9 秒）
```

例を足したり、例の書き方を変えたりしたら、このテストの表（`maxCases`）と生成器も直す。計測と、届く理由は [docs/atcoder-gaps.md](../../docs/atcoder-gaps.md) と [作業報告](../../docs/work-logs/2026-12-08-atcoder-audit.md)。

### 深い再帰を手元の生成 C++ で動かすとき（G-5）

生成 C++ には再帰の深さの上限がなく、深すぎる再帰は OS のスタックが尽きて `Segmentation fault`（終了コード 139）で落ちる（[ADR 0005](../../docs/adr/0005-execution-limits.md)）。Linux や macOS の既定のスタックは 8 MB のことが多い。手元で確かめるときは、同じシェルで先にスタックを広げる:

```sh
ulimit -s 65536   # 64 MB。このシェルとその子だけに効く
./a.out < input.txt
```

測った目安（2026-12-09、g++ 13.3 `-O2`、x86-64 Linux）: 一直線の木 2×10^5 頂点を再帰の DFS（[作業報告](../../docs/work-logs/2026-12-08-atcoder-audit.md) の `dfs_rec`）でたどると、16 MB では落ち、32 MB で通る。1段あたりの大きさはコンパイラと最適化で変わるので、余裕をもって広げる。提出先のジャッジのスタックの大きさは、ここでは確かめていない（ジャッジの説明を見る）。スタックを広げられないときは、配列をスタックにして再帰をやめる（[components.rist](components.rist)）。インタプリタ（`rista run`・ページ）は自前のスタックで動くので OS のスタックでは落ちず、スタックの上限（1,000,000 個）に届くと `stack limit exceeded` の診断になる（この 2×10^5 頂点の例は届く）（[ADR 0011](../../docs/adr/0011-stack-machine.md)）。

| 例 | 型 | 問題（入力 → 出力） | 見せること・回避策 |
|---|---|---|---|
| [grid_bfs.rist](grid_bfs.rist) | 幅優先探索（グリッド） | H×W の迷路（`.` は通れる、`#` は壁）。左上から右下への最短の歩数、届かなければ -1 | 行を `[]String` に読み `g[y][x]` で1文字を見る。キューは配列と先頭の添字。生成 C++ では `g[y][x]` が行全体を写す（G-3） |
| [components.rist](components.rist) | 深さ優先探索（明示的なスタック） | N 頂点 M 辺の無向グラフ。連結成分の数と、最大の成分の頂点数 | 再帰の代わりに配列をスタックにする（深い再帰は G-5）。空の隣接リストは `VAR none []Int᛬ fill(n᛫ none)` |
| [unionfind.rist](unionfind.rist) | Union-Find | 「0 u v」で u と v をつなぐ、「1 u v」で同じ組かを Yes/No で答える | 経路圧縮と大きさによる併合。配列を引数で渡す（関数は上の変数を見ない、G-11） |
| [unionfind_class.rist](unionfind_class.rist) | Union-Find（クラス） | unionfind と同じ | 同じ処理を `CLASS UF` のメソッド `find`・`unite` で書く（ADR 0024 段階 2）。配列は欄 `SELF.par` に持つ。魔法陣でも書ける（ADR 0024 段階 5、PR #81） |
| [dijkstra_map.rist](dijkstra_map.rist) | ダイクストラ法 | 重みつき有向グラフで、頂点 1 から頂点 N への最短距離（届かなければ -1） | キューを `Map[Int][]Int`（距離ごとの頂点の束）にする。`Heap[Int]` に距離と頂点を詰める [../dijkstra.rist](../dijkstra.rist) の形は、距離が大きいとあふれる（G-2） |
| [toposort.rist](toposort.rist) | トポロジカルソート | 有向グラフの頂点を、辺の向きを守る順で、辞書順最小に並べる。閉路があれば -1 | `Heap[Int]`（最小ヒープ）で Kahn の方法 |
| [bsearch_answer.rist](bsearch_answer.rist) | 答えで二分探索 | N 本の丸太を合計 K 回まで切って、いちばん長い切れ端を最小にする（長さは整数に切り上げ） | 判定関数と `lo`・`hi` の二分探索 |
| [prefix2d.rist](prefix2d.rist) | 2次元累積和 | H×W の整数の表と Q 個の長方形。各長方形の和 | `fill(h + 1᛫ fill(w + 1᛫ 0))` の2次元配列。出力は `join` で1回に出す |
| [compress.rist](compress.rist) | 座標圧縮 | N 個の整数を、異なる値の中での小さい順の番号（0 から）に置き換える | `copy`・`sort`・重複の除去と、手書きの lower_bound |
| [bit_inversions.rist](bit_inversions.rist) | Fenwick 木（BIT） | 1〜N の順列の転倒数 | `i & -i` のビット演算 |
| [segtree_rmq.rist](segtree_rmq.rist) | セグメント木 | 「1 i x」で a[i] を x に、「2 l r」で a[l..r) の最小値を答える | 非再帰のセグメント木。`>>`・`&`・`min` |
| [segtree_rmq_class.rist](segtree_rmq_class.rist) | セグメント木（クラス） | segtree_rmq と同じ | `CLASS Seg` のメソッド `update`・`query`。生成 C++ は関数版と同じくらいの速さ（g++ `-O2` で関数版 103.8 ms・クラス版 94.6 ms。`SELF.t[i]` の読み取りごとに shared_ptr を写していた件は直した。`TestCPPSpeedClasses`、作業報告 2026-12-14-class-methods）。魔法陣でも書ける（ADR 0024 段階 5、PR #81） |
| [segtree_monoid.rist](segtree_monoid.rist) | セグメント木（INTERFACE） | segtree_rmq と同じ | AtCoder Library の `segtree<S, op, e>` のように、演算を `INTERFACE Monoid`（`op`・`e`）で渡す。`MinOp` を和や最大のクラスに替えれば同じ `Seg` で別の問題が解ける（ADR 0024 段階 4）。演算ごとに interface の呼び出しが 1 回あり、呼び出し回数の上限（G-1）に早く届く。魔法陣でも書ける（ADR 0024 段階 5、PR #81） |
| [lis.rist](lis.rist) | 最長増加部分列 | 数列の（狭義）最長増加部分列の長さ | 二分探索で O(N log N) |
| [tsp_bitdp.rist](tsp_bitdp.rist) | bit DP | N 都市（N ≤ 16）の距離の表。都市 1 から全都市を回って戻る最短の長さ | `1 << n` 個の状態の DP。`row := dp[s]` で行を一度だけ取り出す |
| [ncr.rist](ncr.rist) | 二項係数 mod 10^9+7 | Q 個の (n, r) に nCr mod 10^9+7（r が範囲外なら 0） | 階乗と逆元の表（逆元はフェルマーの小定理と繰り返し二乗法）。法は引数で渡す（定数がない、G-11） |
| [knapsack.rist](knapsack.rist) | 0/1 ナップサック | N 個の品物（重さと価値）と容量 W。価値の合計の最大 | 1次元の DP を後ろから更新 |
| [editdist.rist](editdist.rist) | 文字列の DP | 2つの文字列の編集距離、最長共通部分列の長さと、その1つ | 2次元の DP と、表をたどって復元する。`reverse`・`join` |
| [sortpairs.rist](sortpairs.rist) | 複数の鍵で並べる | N 個の点 (x, y)（0 ≤ x, y < 2^30）を x の小さい順、x が同じなら y の大きい順、それも同じなら入力の順に出す | 比較関数もレコードもない（G-2）ので、2つの鍵を1つの Int に詰め、同じ鍵の番号を `Map[Int][]Int` に持つ。鍵が3つ以上や範囲が広いと詰められない |

例を足すときは、[../README.md](../README.md) と同じく `go run ./cmd/rista fmt` の出力どおりに整形し、期待する出力は Rista とは別に書いた解（Python など）で作って確かめる。
