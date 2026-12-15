# 例

線形表記の Rista のプログラム。どれも `rista run` で動き、`<名前>.out` がその出力（`<名前>.in` があれば、それを標準入力にしたときの出力）。`cmd/rista` の `TestExamples` が、正規の整形であること・終了コード 0・標準エラーが空・出力が `.out` と同じことを確かめる。ほかに、言語パックの往復（`latin` ⇄ `younger`）、魔法陣に描いたときの同値性と回転・拡大縮小での不変性、ステップ実行のデバッガ（ビルドタグ `ristadebug`）の試験も、ここのすべての例を読む。ただし魔法陣はまだ `CLASS`・`INTERFACE` を描けない（ADR 0024 段階 5）ので、それを含む bst・shapes は魔法陣の試験と誤認識の評価（`internal/recogeval`）から外している。

```sh
go run ./cmd/rista run examples/fizzbuzz.rist
go run ./cmd/rista run examples/dijkstra.rist < examples/dijkstra.in
```

| 例 | 入力 | 見せること |
|---|---|---|
| [answer.rist](answer.rist) | — | `VAR` の宣言（ゼロ値）、代入、`:=`、`+`、比較と論理（`==` `&&` `!` `<`）、`print`。Phase 1 の範囲 |
| [factorial.rist](factorial.rist) | — | `FOR` の条件つきの繰り返しと `*`。20! まで（Int は 64 ビット） |
| [fizzbuzz.rist](fizzbuzz.rist) | — | `IF`・`ELSE IF`・`ELSE`、`%`、文字列 `᚛…᚜` |
| [hello.rist](hello.rist) | — | 文字列の連結、ルーンの文字列、`FUNC` と `RETURN`、`len`（文字数） |
| [recursion.rist](recursion.rist) | — | 再帰（フィボナッチ）と、引数への代入（ユークリッドの互除法）、引数の区切り `᛫` |
| [sum.rist](sum.rist) | [sum.in](sum.in) | `readInt` で個数と数を読んで足す |
| [arrays.rist](arrays.rist) | — | 配列 `[]Int`: リテラル、`fill`、添字、`push`・`pop`、`copy` と参照の違い、`sort`、`max`、配列を返す関数（累積和）、2次元の配列 |
| [strings.rist](strings.rist) | — | 文字列の添字 `s[i]`、`slice`、`chars`・`reverse`・`join`（回文）、`ord`・`chr`（シーザー暗号）、`toString`・`toFixed`・`toInt`、文字列の順序の比較 |
| [dijkstra.rist](dijkstra.rist) | [dijkstra.in](dijkstra.in) | 優先度つきキュー `Heap[Int]`（最小ヒープ）でダイクストラ法。辺を配列の配列に持ち、距離と頂点を1つの Int に詰めて `push`・`pop` する。届かない頂点も出す |
| [wordcount.rist](wordcount.rist) | [wordcount.in](wordcount.in) | 順序つきの対応表 `Map[String]Int`（`m[k]`・`get`・`keys`・`first`・`last`）と集合 `Set[Int]`（`add`・`has`・`atLeast`・`keys`）。`readString` で語を読み、鍵の小さい順（コードポイント順）に出す |
| [bst.rist](bst.rist) | [bst.in](bst.in) | `CLASS` のつながった構造: `Node`（欄 `key`・`left`・`right`）と、メソッド `insert`・`has`・`inorder` を持つ二分探索木 `BST`。`NIL` との比較、`[]Node` を積んだ繰り返しの中順の走査、`NIL` を受ける再帰関数 `height`、代入でオブジェクトを共有すること（`alias == t`）（ADR 0024 段階 1・2） |
| [shapes.rist](shapes.rist) | — | `INTERFACE Shape`（`area`・`name`）を満たす 3 つのクラスを `[]Shape` に入れて呼び分ける。`sq.grow(1)` が配列の中の同じオブジェクトにも見えること、`NIL` から始める最大の探索、同一性の `==`（ADR 0024 段階 4） |
| [records.rist](records.rist) | — | 値のレコード `STRUCT`: 宣言と `Point(…)`、欄の読み書き、代入と引数は写し（元は変わらない）、レコードの欄にレコード、配列の `sort`（欄の宣言順の順序）、`Heap[Task]`、`Map[String]Point` の値、`==` と `<`。魔法陣では四角形に描く |

AtCoder の典型問題（幅優先探索・Union-Find・セグメント木・bit DP など 16 本）は [atcoder/](atcoder/README.md) にある。`TestExamples` と `scripts/check-cpp.sh` は、そこの例もインタプリタと生成 C++ で確かめる（パックのゴールデン・魔法陣・デバッガの試験は、このディレクトリの例だけを読む）。見つけた不足は [docs/atcoder-gaps.md](../docs/atcoder-gaps.md)。

言語の決まりは [specification/phase1.md](../specification/phase1.md) と [specification/phase2.md](../specification/phase2.md)。`Heap`・`Set`・`Map` と `STRUCT` は [ADR 0015](../docs/adr/0015-collections.md)（提案）、文字列の操作は [ADR 0012](../docs/adr/0012-string-operations.md)（提案）、配列は [ADR 0008](../docs/adr/0008-arrays.md)（一部採用）による試作で、変わりうる。

例を足すときは、`go run ./cmd/rista fmt` の出力どおりに整形し、実行した出力を `<名前>.out` に保存して、内容が正しいことを確かめる。続けて `go test ./internal/syntax -run TestPackGolden -update` でパックのゴールデン（`internal/syntax/testdata/packs/`）を作り、差分を確かめる。
