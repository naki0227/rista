# ADR 0007 — 標準入力（readInt・readString・readLine）

- 状態: 一部採用（2026-12-07）
  - オーナーが決めたこと: AtCoder の問題を解けるようにすること。入力は空白で区切って読む関数（C++ の `cin >>` に近いもの）と、1行を読む `readLine()` にすること。
  - 提案のまま（オーナーの確認待ち）: 下の細かい規則（空白の範囲、整数の書式、`readLine` の読み飛ばし、エラー、上限）。
- 関連: [ADR 0004](0004-integer-semantics.md)（整数）、[ADR 0005](0005-execution-limits.md)（実行の上限）、[ADR 0006](0006-strings.md)（文字列）、[specification/phase2.md](../../specification/phase2.md)

## 背景

AtCoder の問題は標準入力から数と文字列を読む。生成した C++ をそのまま提出できるように、インタプリタ（ページ・CLI）と生成 C++ が同じ入力から同じ結果を出す必要がある。入力の読み方は実行意味と互換性に関わるので ADR に残す。

## 決定

予約された関数を3つ加える。どれも引数はない。

| 関数 | 型 | 読むもの |
|---|---|---|
| `readInt()` | `Int` | 次の語を整数として |
| `readString()` | `String` | 次の語 |
| `readLine()` | `String` | 行の残り（改行の手前まで） |

- **語**: 空白（スペース・タブ・CR・LF の4つ）以外のバイトが続く部分。前の空白は読み飛ばす。全角スペースなど、ほかの空白は語の一部になる（C++ の `isspace` はロケールで変わるので使わず、4つに固定した）。
- **整数**: 語全体が「`+` か `-` を1つまで、その後に10進の数字1つ以上」で、Int の範囲（ADR 0004）に入ること。`-9223372036854775808` も読める。`1.5`・`0x10`・全角数字・`12abc` はエラー。C++ の `cin >> long long` は `12abc` の `12` だけを読むが、入力の誤りを見逃さないように語全体を見る。
- **readLine**: 次の LF までを返し、LF とその直前の CR 1つを取り除く。最後の行に LF がなくても読める。
  - **直前の読み取りが `readInt` か `readString` で、その行の残りが空白だけなら、行の残りを読み飛ばしてから次の行を読む。** `3\nhello world\n` は `readInt()` で 3、`readLine()` で `hello world` になる。C++ の `getline` は空文字列を返すため、初心者がよくつまずく。行の残りに空白以外があれば、そこから行末までを返す（`3 abc\n` なら ` abc`）。
- **エラー**（どれも呼び出しの位置を指す実行時エラー。それまでの出力は残る）:
  - 読むものが残っていない: `readInt: no more input`（`readString`・`readLine` も同様）。空白だけが残っている場合も同じ。
  - 整数でない: `readInt: the input is not an integer (an optional sign and decimal digits)`
  - 範囲外: `readInt: the input integer is outside the Int range`
  - 語の形を範囲より先に見る。`99999999999999999999x` は桁があふれる長さでも「整数でない」。先頭の 0 は何個あっても範囲に数えない（`000…0001` は 1）。インタプリタと生成 C++ で同じ（`internal/stdin` の `TestParseInt` と `TestCPPInputDifferential`）。
  - 入力が不正な UTF-8: `standard input is not valid UTF-8`。入力全体を最初の読み取りのときに検査する（読まないプログラムは検査しない）。`String` は常に正しい UTF-8 なので、`len` の数え方（ADR 0006）がインタプリタと C++ で一致する。
- 入力の終わりを調べる関数はまだない。AtCoder の入力は最初に個数が書かれているので、当面は要らない。
- 値を使わない呼び出しの文（`readInt()᛬`）は書ける。1語を読み飛ばす意味がある（`len(...)` だけの文はエラーのまま）。
- 読み取りは式の評価順（左から右）に起こる。`readInt() - readInt()` は1つ目から2つ目を引く。

## 実装

- 規則と診断文は `internal/stdin` に1つだけ置き、インタプリタ（`internal/interp/input.go`）と C++ の補助関数（`internal/cppgen/input.go`）の両方が使う。
- C++ は最初の読み取りで `std::cin` を `std::istreambuf_iterator` で最後まで読み、Go の `utf8.ValidString` と同じ規則（冗長な符号化・サロゲート・U+10FFFF 超を拒否）で検査する。速さは `cin >>` を1つずつ呼ぶより速い。
- 差分テスト `TestCPPInputDifferential` で、UTF-8 の境界のバイト・符号・Int の境界の数・空白と改行を混ぜたランダムな入力を両方に与え、出力・診断・終了コードが一致することを確かめる（CI の C++ ジョブ）。
- 生成 C++ の入出力の速さ（`std::ios::sync_with_stdio(false)` など）は、配列を入れて大きな入力を扱うときに測って決める。
  - 2026-12-08 に測って入れた（[atcoder-gaps.md](../atcoder-gaps.md) の G-8、[作業報告](../work-logs/2026-12-08-cpp-speed.md)）。生成 C++ の `main` の最初で `std::ios::sync_with_stdio(false)` と `std::cin.tie(nullptr)` を呼ぶ。生成 C++ は C の stdio を使わず、入力は最初の読み取りで最後まで読むので、どちらも意味を変えない。実行時エラーは `std::cerr` に書く前に `std::cout` を flush する。語は入力の `std::string_view` として読み、語ごとの `std::string` を作らない。10^6 個の `readInt` が 0.30 秒から 0.075 秒になった（g++ 13.3 `-O2`）。対話型の問題（G-17、未決定）は、この変更では扱わない。

## 実行環境での入力

- CLI: `rista run FILE` のとき、プログラムが読み取り関数を使っていれば標準入力を最後まで読み、それを入力にする（64 MiB まで）。使っていなければ標準入力を読まない（端末で待たされない）。`rista run -`（ソースを標準入力から読む）のときは入力は空。
- ページ: 「標準入力」の欄の内容を入力にする。WASM の `ristaEvaluate(source, input)`・`ristaEvaluateCircle(circle, input)` の2つ目の引数（省略すると空）。

## 欠点

- `readLine` の読み飛ばしは C++ の `getline` と違う。C++ に慣れた人は驚くかもしれない。
- 整数の書式が `cin >>` より厳しい。
- 入力全体をメモリに置く。AtCoder の入力（数 MiB）では問題ない。

## 見直し条件

- 入力の終わりまで読む問題が必要になったとき（`hasNext()` のような関数）。
- Float を入れるとき（`readFloat()` と書式）。
- 配列を入れるとき（1行の数を配列に読む関数）。
- 学習者が `readLine` の読み飛ばしで混乱する例が見つかったとき。
