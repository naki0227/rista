# Phase 4（実用型）の終了報告

- 日時: 2026-12-14T17:07Z〜（`date -u` で取得。検証の時刻は [作業報告](work-logs/2026-12-14-phase4-report.md)）
- 対象: ブランチ `claude/phase4-report`（PR #79 `claude/class-collector` の上）。**判定の時点**: コード・試験の証拠は `claude/class-collector` のコミット `6642993d5b675f3b8ef6fd5b8e642866d4a62468`（PR #79 の head）、ADR 0024 と D0024 の答えは `claude/classes-adr`（PR #64）のコミット `ff9bc196fdd0769f07df64ca648c094849633200` で読んだ。ブランチは動くので、後で確かめるときはこのコミットを見る。`main` では、下の「満たす」はまだ満たしていない。
- **前提（重要）**: ここで挙げる証拠の多くは、まだ `main` にマージされていない PR のスタックにある。#64（ADR 0024）、#71（クラスの欄）、#72（綴り）、#74（C++ の配列の予算）、#75（メソッド）、#76（型の表）、#77（INTERFACE）、#78（乱択の差分テストのクラス）、#79（10^6 個のオブジェクト）と、取り込んだ #69（乱択の差分テストの入れ物）は、2026-12-14 に GitHub の API で見て、すべて open だった。#61〜#79 のどれもマージされていない。**Phase 4 は、これらがマージされたときに初めて「完了」と言える。** この報告の判定は「PR スタックの上での状態」である。
- ADR 0024 はこのブランチに無い。本文は `git show origin/claude/classes-adr:docs/adr/0024-classes.md`（PR #64）で読んだ。以下では「ADR 0024（PR #64）」と書く。
- 共通知識 Vault はこの作業環境では使えなかった（参照していない）。
- 2026-12-15 に上の PR はすべて `main` にマージされた。`main`（`d31566d`）についての判定は末尾の「main での判定（2026-12-15 の追記）」にある。2026-12-22 に W-3 の答えで Phase 4 は**達成**とした（末尾の「W-3 の答えによる判定」）。この節から「判定」までの本文は、判定の時点のまま変えていない（例外は「GC」の節の測定値 1 つの誤記の訂正で、その場に書いた）。

## 終了条件と、その読み方

[roadmap.md](roadmap.md) の Phase 4:

- 目的: 配列/文字列/クラス/メソッド、所有権と寿命、境界、interface 等
- 次へ進む条件: 型・メモリ・実行意味の ADR と回帰テスト、配列でも固定レイアウト

条件を次の 5 項目に分けて判定する（分け方はこの報告の書き手のもの）。

1. 型の ADR
2. メモリ（所有・寿命・GC・上限）の ADR
3. 実行意味（評価順・誤り・境界）の ADR
4. 回帰テスト
5. 配列でも固定レイアウト

「ADR がある」と「ADR が採用された」は分けて書く。ADR の状態は各 ADR の「状態」の行と [owner-decisions.md](owner-decisions.md) を見て要約した。表の「状態」の列は ADR の行をそのまま写したものではなく、括弧の中はこの報告の書き手の要約である。

## ADR の状態（Phase 4 に関わるもの）

| ADR | 内容 | 状態（要約） | 残る問い（owner-decisions.md の ID） |
|---|---|---|---|
| [0004](adr/0004-integer-semantics.md) | 整数のあふれ・除算 | accepted | D0004-1 |
| [0005](adr/0005-execution-limits.md) | 実行の上限 | 採用（2026-12-07、オーナーが決定）。状態の行とは別に、2026-12-14 の「追記」の節（生成 C++ も要素の上限で同じ診断で止まる） | G-1・G-6・G-7（値と CLI の扱い） |
| [0006](adr/0006-strings.md) | 文字列型 | 一部採用（型の範囲は採用、記号・`len` の単位・上限は提案） | D0006-1〜4、X-STRUNIT |
| [0007](adr/0007-standard-input.md) | 標準入力 | 一部採用 | D0007-1〜5 |
| [0008](adr/0008-arrays.md) | 配列（参照の意味） | 一部採用（参照・`copy`・C++ の vector への参照は採用、細部は提案） | D0008-1〜7、X-MEM |
| [0009](adr/0009-float.md) | Float | 一部採用 | D0009-1〜7 |
| [0010](adr/0010-builtin-functions.md) | 組み込み関数とビット演算子 | 提案 | D0010-1〜4 |
| [0011](adr/0011-stack-machine.md) | 自前のスタックの機械 | 提案（実装済み） | D0011-1・2 |
| [0012](adr/0012-string-operations.md) | 文字列の添字・比較・関数 | 提案（実装済み、オーナーの確認待ち） | D0012-1〜7 |
| [0013](adr/0013-string-values.md) | 文字列の箱（GC） | 提案（実装済み。オーナーへの問いは無い） | — |
| [0014](adr/0014-collector-pacing.md) | GC のペーサー | 提案（実装済み） | D0014-1・2 |
| [0015](adr/0015-collections.md) | Heap・Set・Map・`STRUCT` | 提案（D0015-1 は答え済み: A の値の `STRUCT`） | D0015-2〜11 |
| [0022](adr/0022-string-append.md) | 文字列の追記 | 提案（実装済み） | D0022-1・2 |
| 0024（PR #64） | クラス・メソッド・interface・所有と寿命 | 採用（2026-12-14、「おすすめで」。D0024-1〜17 は答え済み。PR #64 の owner-decisions.md に記録） | このブランチの owner-decisions.md には D0024 の行がまだ無い（PR #64 のマージで入る） |

まとめ: Phase 4 の各機能に ADR はある。採用されたのは 0004・0005・0024（PR #64）と、0006〜0009 の一部。0010〜0015・0022 は「提案」のまま。

## 機能ごとの ADR・回帰テスト・残り

テストの名前は、このブランチで `grep` して有るものだけを書いた。「ゴールデン」は `internal/compiler/testdata/<名前>.rist` と `.out`・`.err`・`.cpp.golden` の組で、`TestGolden`（出力・誤り・生成 C++ の文字列を比べる）と `scripts/check-cpp.sh`（全部の `.cpp.golden` を g++・clang で `-Werror`・ASan・UBSan つきでコンパイル・実行して `.out`・`.err` と比べる。CI のジョブ `cpp`）の両方で使う。ゴールデンは 121 組。「差分テスト」は CI の `RISTA_CPP_DIFF=200 go test -run 'TestCPP(Input|Float|Builtin|Text|Heap|Set|Map|MapRef|Elem|Class)?Differential|TestCPPSpeed'`（`.github/workflows/ci.yml`。`go test -run` の正規表現は先頭に固定されない部分一致なので `TestCPPDifferentialBudget`・`TestCPPSpeedClasses` も入る）。

### 配列

- ADR: 0008（一部採用）、0005（上限）。
- 回帰: ゴールデン `arrays`・`array_index`・`array_set`・`array_pop`・`array_fill`・`array_copy_shared`・`elem_ref`・`elem_ref_bool`・`elem_ref_order`。`TestArrayErrors`・`TestArrayFormat`・`TestArrayLimit`、`TestCPPElemDifferential`、`internal/arrays` の `TestDefaultElementsText`・`TestCostTexts`。
- 残り: 構文・関数・上限の細部（D0008-1〜7）。固定長の値の配列 `[N]T` は無い（下の「固定レイアウト」）。

### 文字列

- ADR: 0006（一部採用）、0012・0013・0022（提案）。
- 回帰: ゴールデン `strings`・`string_parens`・`string_append`・`string_append_error`・`text`・`text_index`・`text_index_negative`・`text_slice`・`text_slice_order`・`text_chr`・`text_ord`・`text_fixed`・`text_to_int`・`text_to_int_range`・`text_to_float`・`text_to_float_range`。`TestStringErrors`・`TestStringLimit`・`TestTextErrors`・`TestTextRun`、`TestCPPTextDifferential`、`internal/interp` の `TestAppend*`（`TestAppendDifferential`・`TestAppendLimit` など 9 件）、`internal/text` の 7 件。
- 残り: X-STRUNIT（`len` の単位と上限の数え方）、D0022-1・2。

### Float

- ADR: 0009（一部採用）。
- 回帰: ゴールデン `floats`・`float_div_zero`・`float_overflow`・`float_read`・`float_read_bad`・`float_read_range`・`float_sqrt`・`float_to_int`。`TestFloatErrors`・`TestFloatFormat`、`TestCPPFloatDifferential`、`internal/floats` の `TestFormat`・`TestArith`・`TestToInt`・`TestParse`・`TestFixedDigitsText`。
- 残り: D0009-1〜7、G-18（数学関数）。

### 組み込み関数・ビット演算

- ADR: 0010（提案）、0004（accepted）。
- 回帰: ゴールデン `builtins`・`abs_overflow`・`shift_range`・`shl_overflow`・`xor_literals`。`TestBuiltinErrors`、`TestCPPBuiltinDifferential`、`internal/intops` の `TestEdges`・`TestBits`・`TestAbs`・`TestNegAndMessages`。
- 残り: D0010-1（優先順位）〜4、G-9・G-16。

### Heap・Set・Map

- ADR: 0015（提案）。
- 回帰: ゴールデン `heap_*`（6 組）・`set_*`（8 組）・`map_*`（9 組）・`dijkstra`。`TestHeapErrors`・`TestHeapFormat`・`TestHeapLimit`、`TestSet*`・`TestMap*` の同じ 3 件ずつ、`TestCPPHeapDifferential`・`TestCPPSetDifferential`・`TestCPPMapDifferential`・`TestCPPMapRefDifferential`、乱択の差分テストの入れ物（PR #69、`proggen_collections_test.go`）、`internal/interp` の `TestHeapElementLimit`・`TestSetElementLimit`・`TestMapElementLimit` ほか。
- 残り: D0015-2〜11、G-15。

### STRUCT（値のレコード）

- ADR: 0015 の 4（答え済み A）と段階 2・3（細部は試案）。型の表をプログラムごとにした（PR #76）。
- 回帰: ゴールデン `record_basic`・`record_dijkstra`・`record_index_error`・`record_map_key_missing`・`record_map_missing`・`record_order`・`record_sort_fields`。`TestRecordErrors`・`TestRecordFormat`・`TestRecordLimit`・`TestRecordOrderLimit`・`TestRecordOrder`、`TestRecordTablePerProgram`・`TestKeyedMapTablePerProgram`・`TestRecordTableConcurrent` ほか、`internal/ast` の `TestRecordTable`（`keyed_test.go`、`Offset` の値）、乱択の差分テスト（`proggen_records_test.go`）。
- 残り: 魔法陣は `STRUCT` を断る（`internal/spatial/lower.go`「a magic circle cannot hold a STRUCT yet」）。四角形 = `STRUCT` は別のスタック（PR #61・#63・#65〜#68・#70、未マージ）。

### CLASS・メソッド・SELF・INTERFACE

- ADR: 0024（PR #64、採用）。実装は段階 1（#71）、1a 綴り（#72）、2 メソッドと `SELF`（#75）、4 `INTERFACE`（#77）、6 の一部（#78 乱択の差分テスト、#79 10^6 個の測定・例・ページの例）。
- 回帰: ゴールデン `class_*`（15 組: `class_list`・`class_bfs_tree`・`class_cycle`・`class_deep_chain`・`class_methods`・`class_unionfind`・`class_segtree`・`class_nil_read`・`class_nil_write`・`class_method_nil` など）、`iface_*`（5 組: `iface_shapes`・`iface_identity`・`iface_nil_call`・`iface_places`・`iface_empty`）、`obj_pin_receiver`・`obj_pin_arg`（ADR 0024 段階 2 が名指しした評価順と別名の検査）。`TestClassErrors`・`TestClassFormat`・`TestClassRecordCopy`・`TestClassNilArrayLiteral`、`TestClassTablePerProgram` ほか 4 件、`TestMethodErrors`・`TestMethodFormat`・`TestMethodLimits`・`TestMethodNilOrder`・`TestMethodSelfNotShadowed`、`TestInterfaceConversionSites`（`assignable()` を通す所ごとの否定）・`TestInterfaceErrors`・`TestInterfaceVtables` ほか、`iface_review_test.go` の 5 件、`TestCPPClassDifferential`（CI の差分テスト）・`TestClassProgramsReachMethods`（`go test` で毎回。乱択のプログラムがメソッドと振り分けを動かす割合の下限）、`TestCPPSpeedClasses`、`internal/ast` の `TestClassType`・`TestInterfaceType`、例 `examples/bst.rist`・`shapes.rist`・`atcoder/unionfind_class.rist`・`segtree_rmq_class.rist`・`segtree_monoid.rist`（`TestExamples`）、パックのゴールデン `internal/syntax/testdata/packs/{latin,younger}/`、魔法陣が断ることの `internal/spatial/class_test.go`。
- 残り: 段階 5（魔法陣のクラスと interface の円）が未着手で、魔法陣は `CLASS`・`INTERFACE` を断る。段階 3（`STRUCT` のメソッド）は任意で未着手。デバッガで欄の中身と初出順の番号を見せること。D0024-16（`CONST` をメソッドから見る）は `CONST` が無いので未実装（G-11）。段階 6 の `docs/atcoder-gaps.md` の更新はしていない（クラスの記述が無い）。
- 直したもの（残りではない）: 生成 C++ で `SELF.t[i]` が配列の `shared_ptr` を読むたびに写していた件（クラス版のセグメント木が関数版より約 18% 遅かった）は、PR #75 のレビュー対応で直した。`internal/cppgen/class.go` の `fieldRef` が `this->m_t` を直接読み、ゴールデン `class_field_ref` が試す。測り直しはセグメント木で関数版 103.8 ms・クラス版 94.6 ms（直す前のクラス版は 119.6 ms。[作業報告](work-logs/2026-12-14-class-methods.md)の「レビュー対応」）。

### 所有と寿命

- ADR: 0008（配列は参照、採用）、0024 の 7（PR #64、採用: 共有する参照、取り戻す時点は観測できない、C++ はクラスごとの置き場 `std::deque` で終了時に解放）。0015（レコードは値、`copy`・`fill` は共有）。
- 回帰: ゴールデン `array_copy_shared`・`heap_share`・`set_share`・`map_share`・`class_cycle`（循環。LeakSanitizer が通る）・`class_deep_chain`（10^6 個の鎖。破棄でスタックがあふれない）・`obj_pin_receiver`・`obj_pin_arg`、`TestClassRecordCopy`。差分テスト（寿命が観測できないので二つの実装の出力が同じであること）。
- 残り: 所有の注釈・move・借用は入れない（ADR 0024 の 7 の本文。PR #64、採用）。並行性を入れるときに見直す（ADR 0024 の見直す条件）。

### 境界

- ADR: 0008（添字）、0012（文字列の添字）、0015（無い鍵・空の入れ物）、0024 の 6・7.6（`NIL` の検査、受け手 → 引数 → `NIL` の順）。
- 回帰: ゴールデン `array_index`・`text_index_negative`・`record_index_error`・`map_missing_key`・`map_missing_string`・`heap_pop_empty`・`heap_top_empty`・`set_first_empty`・`set_last_empty`・`map_first_empty`・`class_nil_read`・`class_nil_write`・`class_method_nil`・`iface_nil_call`。`TestMethodNilOrder`、`internal/interp` の `TestMapMissingKey`・`TestErrorInArgument`。評価順の `eval_order`（整数のあふれで評価順を見る）は実行意味の試験として「生成 C++ の安全」に挙げた。
- 残り: 静的に null を除く型（`?C`）は入れない（D0024-3 の答え (a)）。

### GC

- ADR: 0013・0014（提案）、0024 の 7.3・段階 6。
- 回帰: `internal/pace` の `TestFragmentedHeap`・`TestCollected`（`tools/check.sh` で TinyGo の WASM の中でも動かす）、`internal/interp` の `TestAllocationsCallThePacer`、`scripts/check-wasm-collector.mjs`（長い文字列・細切れの空き・ダイクストラ）と `scripts/check-wasm-nodes.mjs`（10^6 個のクラスの連結リストと完全二分木、上限 20 s。作り終えた後に GC が走ったことを `ristaCollections` の回数で確かめ、TinyGo 版では走らなければ失敗する。標準 Go 版の WASM は回数を数えない（`-1`）。`tools/check.sh` が `scripts/check-wasm.mjs` から動かす）、`internal/pace` の `TestCollectionsCounts`。
- 測定（PR #79 の作業報告）: TinyGo の WASM でクラス版のリスト 0.69〜0.86 s・木 1.05〜1.37 s（2026-12-15 に、作業報告に無い 0.93 を作業報告の値 0.86 に直した）。ADR 0024 の見直す条件（時間の上限を超える）に当たらない。
- 残り: 標準 Go 版の WASM でも作り終えた後の GC を求めるか（今のごみでは足りない。TODO の判断待ち）、D0014-1（TinyGo の公開されていない関数）、D0014-2（256 MB の後）、TinyGo 本体への報告。

### 上限

- ADR: 0005（採用）、0011（提案、スタック 1,000,000）、0024 の 11（オブジェクトは 8 + 欄の数を要素の予算に）、D0024-17 (b)（生成 C++ も同じ予算で止まる、PR #74）。
- 回帰: ゴールデン `budget_arrays`・`budget_class_array`・`budget_collections`・`budget_exact`・`budget_fill_over`・`budget_push`・`class_budget`（.err は「array limit exceeded (more than 16777216 elements made in one run)」で、C++ も同じ）、`loop_overflow`・`recursion_overflow`。`TestRunLimits`・`TestCallLimit`・`TestStackLimit`・`TestDeepRecursion`・`TestNestingLimitAccepts200`、`TestCPPDifferentialBudget`、`TestMethodLimits`・`TestInterfaceLimits`、`cmd/rista` の `TestAtCoderMax`・`TestSourceLimit`。
- 残り: G-1・G-6・G-7、D0008-4・5、D0011-1・2、X-MEM。

### 生成 C++ の安全

- ADR: 0004・0008・0012・0015・0024 の 9（`new`・`delete`・`reinterpret_cast` を出さない、接頭辞 `c_`・`i_`・`f_`・`m_`・`r_`）。
- 回帰: `scripts/check-cpp.sh`（`-std=c++20 -Wall -Wextra -Wpedantic -Werror -fsanitize=address,undefined`、g++ と clang、CI のジョブ `cpp`）、ゴールデン `cpp_names`・`eval_order`・`elem_ref_order`・`obj_pin_*`、`internal/cppgen` の `TestName`・`TestCString`・`TestBare`、差分テスト一式、`TestCPPSpeed`・`TestCPPSpeedClasses`（`-O2` の速さ）。
- 残り: Apple clang（D0023-6）、Windows（D0023-3）。

## 「配列でも固定レイアウト」

### 意味（決まっている）

ADR 0024（PR #64）の 7.7 は、この条件を「クラスの欄の並びと数はコンパイル時に決まり、配列の欄は参照の欄 1 つ。C++ では `sizeof(c_T)` が定数で、中の `STRUCT` は値として埋め込む。レイアウトは配列の長さによらない」と解釈し、別の解釈 (b)「固定長の値の配列 `[N]T` を `STRUCT`・`CLASS` に埋め込む」と並べてオーナーに問うた（D0024-15）。オーナーは 2026-12-14 に「おすすめで」と答え、D0024-15 は提案の (a) に決まった（PR #64 の owner-decisions.md「欄の並びが固定、配列は参照の欄1つ」）。この報告は (a) で判定する。(b) は Phase 4 の対象にしていない。

### 固定であるもの（証拠）

| 対象 | インタプリタ（`internal/interp`） | 生成 C++ | 証拠 |
|---|---|---|---|
| `STRUCT` の欄 | 変わらない `*array` に、Int・Bool・Float の葉を `ints`、String を `strs` に欄の順で並べ、欄の `STRUCT` は平たく埋め込む（`record.go`、`ast.Record.Offset`） | `struct r_P { std::int64_t m_x{}; std::u32string m_name{}; };`、欄の `STRUCT` は値の欄 `r_P m_from{}` | `record_basic.cpp.golden`、`internal/ast/keyed_test.go`（`Offset(1)`） |
| `CLASS` の欄 | `classLayout`（`object.go`）がクラスごとに欄の置き場を 1 度決める。`STRUCT` の欄は `ints`・`strs` に平たく、配列・入れ物・オブジェクトの欄は `arrs` の 1 つ | `struct c_Box { r_P m_p; std::u32string m_name; rista_array<std::int64_t> m_items; };`。配列の欄は `std::shared_ptr<std::vector<T>>` 1 つで、`sizeof(c_Box)` は配列の長さによらない | `class_list.rist` と `class_list.cpp.golden` |
| `STRUCT` の配列 | `arrs []*array`（要素は変わらないレコードへのポインタ。共有してよいのはレコードが変わらないから） | `rista_array<r_P>` = `std::shared_ptr<std::vector<r_P>>`。要素は値で、連続して並ぶ | `record_basic.cpp.golden` の `rista_make<r_P>({v_p, v_q})` |
| `CLASS` の配列 | `arrs`（オブジェクトの頭へのポインタ） | `rista_array<o_Cell>`（`o_Cell = c_Cell*`） | `class_bfs_tree.cpp.golden` |

`TestGolden` が生成 C++ の文字列を `.cpp.golden` と比べるので、上の C++ の構造体の形が変われば試験が落ちる。

### 固定でないもの・確かめていないもの

- 固定長の値の配列 `[N]T` は無い。配列はどこでも参照（ADR 0008）で、長さは実行時に決まる。欄に配列を持つ `STRUCT` は書けない（ADR 0015）。
- インタプリタの `STRUCT` の配列は、要素を値で並べず、ポインタの列で持つ。言語の意味（値のレコード）は変わらないが、メモリの並びは C++ と違う。D0024-15 (a) はクラスの欄の並びを言うので、これを違反とは読まないが、「配列の中のレコードが連続して並ぶ」ことはインタプリタでは成り立たない。
- `sizeof` を `static_assert` で固定する試験は無い。固定の証拠はゴールデンの構造体の文字列だけ。
- 魔法陣の形（ADR 0024 の 10「配列の欄は円周に `par []Int` と型だけ書く」）は段階 5 が未着手なので、確かめていない。

## 判定

時点は上の「判定の時点」のコミット（`6642993`・`ff9bc196`）。`main` の状態ではない。

| 終了条件の項目 | 判定 | 理由 |
|---|---|---|
| 型の ADR | 一部 | 全機能に ADR がある。採用は 0024（PR #64、未マージ）と 0006・0008・0009 の一部、0004。0010・0012・0015 は提案のまま |
| メモリの ADR | 一部 | 所有と寿命は 0024 の 7 で採用（PR #64）、配列の参照は 0008 で採用。GC の 0013・0014 は提案、メモリの上限（X-MEM・D0014-2）は未決定 |
| 実行意味の ADR | 一部 | 0004・0005 は採用、0024 の 6（評価順と `NIL`）は採用（PR #64）。0010（優先順位）・0011・0012・0022 は提案 |
| 回帰テスト | 満たす（線形表記で、PR スタックの上で。合否は各 PR の CI と作業報告による） | 機能ごとにゴールデン（121 組）・否定テスト・差分テスト（CI）・ASan/UBSan の C++・GC の WASM の検査がある。合否はこのブランチで全部を動かして確かめたものではなく、各 PR の CI と作業報告に頼る（この作業で動かしたのは `go test ./...` だけ）。`main` に入るのは #64・#69・#71・#72・#74〜#79 のマージ後。ADR 0024 の 10 と段階 5 が求める、クラス・interface の線形表記と円の同値性（`circle_equiv_test.go`）と `check-wasm.mjs` の往復の検査は無い（魔法陣のクラスは実装も試験も無い） |
| 配列でも固定レイアウト | 満たす（D0024-15 (a)、線形表記・インタプリタ・C++ について、PR スタックの上で） | クラス・`STRUCT` の欄の並びはコンパイル時に決まり、配列の欄は参照 1 つ（ゴールデンで固定）。`static_assert` の試験は無く、インタプリタの `STRUCT` の配列は値の連続ではなくポインタの列。ADR 0024 の 10 はこの条件を魔法陣にも結ぶ（「配列の欄は円周に `par []Int` と型だけ書く」）が、魔法陣は `CLASS` を断り、円の側（段階 5）は確かめていない。(b) の `[N]T` は対象外 |
| 目的の範囲（配列/文字列/クラス/メソッド/所有権と寿命/境界/interface） | 一部 | 線形表記ではすべて動く。魔法陣はクラス・interface・`STRUCT` を断る（ADR 0024 段階 5、四角形の `STRUCT` は別の未マージのスタック） |
| **Phase 4 全体** | **一部（未完了）** | 上の PR がマージされていない。採用されていない ADR と、オーナーの判断待ちが残る |

## 残る作業

- PR #64・#69・#71・#72・#74〜#79 のレビューとマージ（マージはオーナーの操作）。マージの後、このブランチの `docs/owner-decisions.md` に D0024 の行が入ることを確かめる。
- ADR 0024 段階 5（魔法陣のクラスと interface）、任意の段階 3（`STRUCT` のメソッド）。
- `docs/atcoder-gaps.md` にクラスで書けるようになったもの（Union-Find・セグメント木・二分探索木）を書く（ADR 0024 段階 6 の項目）。
- デバッガで欄の中身と初出順の番号を見せる。
- 固定レイアウトを `static_assert` などで直接確かめる試験を足すか（任意。今はゴールデンの文字列だけ）。

## オーナーの判断待ち（Phase 4 に関わるもの）

[owner-decisions.md](owner-decisions.md) と [TODO.md](../TODO.md) から写した。開発側は答えていない。この報告の本文で「残り」に挙げた問いをすべて載せる。

| ID | 問い（要約） | 出典 |
|---|---|---|
| G-1 | ページと CLI の `run` で実行の上限を分けるか、CLI の既定を上げるか | [atcoder-gaps.md](atcoder-gaps.md#g-1-反復呼び出し回数の上限) |
| G-6 | 出力の上限 1 MiB の値、CLI では上げるか | [atcoder-gaps.md](atcoder-gaps.md#g-6-出力の上限-1-mib) |
| G-7 | 配列の上限を「作った数の合計」で数えること、5000×5000 の DP | [atcoder-gaps.md](atcoder-gaps.md#g-7-配列の上限は作った数の合計) |
| D0022-1 | 見分けた追記 `s = s + …` の文字列の上限の数え方 | [ADR 0022](adr/0022-string-append.md) |
| D0022-2 | 配列・対応表の要素への追記も速くするか（任意） | 同上 |
| X-STRUNIT（D0006-3・4、D0012-2・7） | 文字列の単位と上限の数え方 | [owner-decisions.md](owner-decisions.md) |
| X-MEM（D0008-5、D0011-1、D0014-2） | メモリの上限（配列と文字列の予算、スタックの上限、256 MB の後） | 同上 |
| D0008-1〜7 | 配列の構文・関数・誤り・上限・表し方の細部 | [ADR 0008](adr/0008-arrays.md) |
| D0011-2 | 反復回数・呼び出し回数の上限を上げるか（G-1 と同じ問い） | [ADR 0011](adr/0011-stack-machine.md) |
| D0014-1 | TinyGo の公開されていない関数に頼ってよいか | [ADR 0014](adr/0014-collector-pacing.md) |
| D0015-2〜11 | 入れ物の型の書き方・名前・無い鍵・最大ヒープ・上限など。うち D0015-7（WASM の大きさ）は X-WASM に束ねられ、その大きさの部分は PR #64 の owner-decisions.md で答え済み（このブランチには未記入） | [ADR 0015](adr/0015-collections.md) |
| D0010-1〜4、D0012-1〜7、D0009-1〜7、D0006-1・2、D0007-1〜5 | 提案・一部採用の ADR の細部 | 各 ADR |
| D0021-4 | ページのソースの大きさの上限 | [ADR 0021](adr/0021-page-wasm-reinstantiation.md) |
| G-10・G-11 | 複合代入・`CONST`（D0024-16 の実装はこれを待つ） | [atcoder-gaps.md](atcoder-gaps.md) |
| D0004-1 | 性能用に実行時の検査を外すモードを設けるか | [ADR 0004](adr/0004-integer-semantics.md) |
| G-9 | 128 ビットの積か `mulMod` を組み込みに入れるか | [atcoder-gaps.md](atcoder-gaps.md#g-9-あふれは必ずエラー) |
| G-16 | `gcd`・`lcm`・`powMod`、床の除算・非負の剰余を組み込みに入れるか（G-9 と一緒に） | [atcoder-gaps.md](atcoder-gaps.md#g-16-gcdlcmpowmod-が組み込みにない) |
| G-15 | 両端キューを ADR 0015 の次の段階の候補にするか | [atcoder-gaps.md](atcoder-gaps.md#g-15-入れ物の制限) |
| G-18 | Float の数学関数と Int の累乗を入れるか | [atcoder-gaps.md](atcoder-gaps.md#g-18-float-の数学関数がない) |
| D0023-3 | Windows で生成 C++ を試すか | [ADR 0023](adr/0023-ci-browser-and-platforms.md) |
| D0023-6 | Apple clang の libc++ で生成 C++ が通らないときの扱い | 同上 |

ADR 0024 の問い（D0024-1〜17）と X-WASM の大きさの部分は 2026-12-14 に答え済み（PR #64）。X-WASM の (c)（別の遅延読み込みの WASM）は答えをもらっていない（PR #64 の owner-decisions.md）。

## 追記（2026-12-14T20:33Z、`date -u`）

上の判定は「判定の時点」のコミット（`6642993`・`ff9bc196`）のまま変えない。その後に分かったことだけを足す。

- ADR 0024 段階 5（魔法陣のクラスと interface の円）は PR #81（ブランチ `claude/circle-classes`、head `01ee5520d4629c10193b53c5e8873e3ed5c60911`）で実装した。線形と魔法陣が同じ命令に下がることを `internal/interp/circle_equiv_test.go` がクラスを含む例（bst・shapes・segtree_monoid・segtree_rmq_class・unionfind_class）で試す（[作業報告](work-logs/2026-12-14-circle-classes.md)）。主の TinyGo の WASM は段階 5 全体で +13,838 バイト。上の「固定でないもの・確かめていないもの」の魔法陣の項と、判定の表の「魔法陣の側は確かめていない」は、PR #81 の上ではこの試験が答える。PR #81 も未マージ。
- 固定レイアウトの直接の試験を足した（ブランチ `claude/class-followups`、PR #81 の上）。`internal/compiler/cpplayout_test.go` の `TestLayoutDoesNotDependOnArrays` は、配列の長さと中身だけが違うプログラムが同じ構造体の定義を生成することを確かめる（コンパイラは要らない）。`TestCPPDifferentialLayout`（`RISTA_CPP_DIFF` が正の数のとき。他の C++ の試験と同じく、コンパイラが無ければ飛ばさず失敗する）は、生成 C++ の後ろに欄の型の `static_assert`（配列の欄は `shared_ptr<vector<T>>` 1 つ、`STRUCT` の欄は値、オブジェクトの欄はポインタ）と、`main` の前に `sizeof` を出して終わる初期化を足してコンパイルし、`r_P`・`c_MinOp`・`c_Box`・`i_Op` の大きさが同じことを確かめる。生成するコードは変えていない。`std::is_standard_layout` は処理系によるので求めていない。上の「`sizeof` を `static_assert` で固定する試験は無い」への答えとしては、欄の型を `static_assert` で固定し、`sizeof` は 3 通りの間で同じことを実行で比べる（`RISTA_CPP_DIFF` のとき）。`sizeof` の値そのものを `static_assert` で固定してはいない。文字列の比較はいつも動く。示すのは「同じコンパイラ・同じ標準ライブラリの中で、配列の長さを変えても大きさが同じ」ことだけで、コンパイラや標準ライブラリをまたいだ大きさ（ABI）の一致は保証しない（g++ と clang++ で同じ値が出たのは手元の確認で、試験の条件ではない）。
- `docs/atcoder-gaps.md` にクラスの節を足した（ADR 0024 段階 6 の項目）。
- 残りは上の「残る作業」から、段階 5・atcoder-gaps・`static_assert` の試験を除いたもの（PR のマージ、任意の段階 3、デバッガの欄の中身、手書きの中心の語の認識）。

## main での判定（2026-12-15 の追記、`date -u` で 2026-12-15T10:08Z〜）

上の本文と判定は「判定の時点」のコミットのまま変えない。ここでは同じ終了条件の 5 項目を、`main` の `d31566d`（PR #82 のマージ）で判定し直す。

### 前提

- 2026-12-15 に PR #61〜#83 がすべて `main` にマージされた（`git log --merges` で #61〜#83 のマージを確かめた。うちクラスのスタックは #64・#71・#72・#74〜#82、四角形 = `STRUCT` のスタックは #61・#63・#65〜#68・#70、乱択の差分テストの入れ物は #69）。上の「前提（重要）」と「残る作業」の「PR のマージ」は、これで済んだ。
- ADR 0024 は `main` の [docs/adr/0024-classes.md](adr/0024-classes.md) にあり、D0024-1〜17 の答えは `main` の [owner-decisions.md](owner-decisions.md) にある（「答え済み」の行）。
- 魔法陣の側: `internal/spatial/lower.go` から「a magic circle cannot hold a STRUCT yet」は消え（`grep` で無し）、四角形 = `STRUCT`（`internal/spatial/rect.go`）とクラスと interface の円（`internal/spatial/class.go`）が入った。`internal/interp/circle_equiv_test.go` の `TestCircleCodeEqualsLinear` は `examples/` と `examples/atcoder/` の全部（`bst.rist`・`shapes.rist`・`atcoder/unionfind_class.rist`（欄 `par []Int`）などクラスの例を含む）で、線形と魔法陣が同じ命令に下がることを試す。

### この追記の作業で動かした検査（`main` の `d31566d`、go1.27.4 linux/amd64）

| 検査 | 時刻（UTC） | 結果 |
|---|---|---|
| `gofmt -l .` | 10:09:15Z | 出力なし |
| `go vet ./...` | 10:09Z | 通った |
| `go test -count=1 ./...` | 10:09:17Z〜10:10:13Z | 全パッケージ ok（`internal/check`・`tools/packgen` は試験なし。`internal/compiler` 31.0 s、`internal/recogeval` 52.4 s） |
| `sh scripts/check-cpp.sh`（g++ 13.3.0） | 10:14:22Z〜 | 終了コード 0。ゴールデン 121・例 32・魔法陣のファイル 9 |
| `CXX=clang++ sh scripts/check-cpp.sh`（clang 18.1.3） | 〜10:20:02Z | 終了コード 0。同じ 121・32・9 |
| `RISTA_CPP_DIFF=20 go test -count=1 -run "TestCPP(Class)?Differential\|TestCPPDifferentialLayout" -v ./internal/compiler`（g++） | 10:13:25Z〜10:14:10Z | ok。`TestCPPDifferentialBudget`・`TestCPPClassDifferential`・`TestCPPDifferential`・`TestCPPDifferentialLayout` が PASS |

動かしていないもの（手元）: `tools/check.sh`（TinyGo と標準 Go の WASM、`check-wasm-nodes.mjs` を含む WASM の検査、ブラウザの E2E）、`go test -race`、CI と同じ `RISTA_CPP_DIFF=200` の全部の差分テストと `TestCPPSpeed`。これらは下の CI の結果で見る。

### `main` の `d31566d` の CI（GitHub Actions の実行 49515070361）

`gh run view 49515070361 --json jobs` で見た（2026-12-15T10:26Z〜10:28Z、`date -u`）。開始はどれも 10:12:29Z〜10:12:32Z。

| ジョブ | 結果 | 終了（UTC） |
|---|---|---|
| Format, vet, test, build, WASM (TinyGo and Go)（`tools/check.sh`） | success | 10:18:43Z |
| Race test（`go test -race ./...`） | success | 10:14:37Z |
| Browser E2E (Playwright, Chromium) | success | 10:14:02Z |
| Go tests (macos-latest) | success | 10:13:22Z |
| Go tests (windows-latest) | success | 10:13:37Z |
| Go tests (ubuntu-24.04-arm) | success | 10:21:06Z |
| Generated C++ compiles and runs（`check-cpp.sh` と `RISTA_CPP_DIFF=200` の差分テスト・`TestCPPSpeed`） | success | 10:25:43Z |
| Generated C++ with Apple clang (experimental)（`continue-on-error: true`、ADR 0023） | failure（合否に入れない） | 10:26:45Z |

実行全体の結論は success（10:28Z に見た）。Apple clang のジョブは `RISTA_CPP_DIFF=200` の差分テストが `go test` の既定の 10 分で止まった（`panic: test timed out after 10m0s`）。このジョブはマージ前の `main` の実行（49509649372 の `e1ad59c`、49501191542 の `ca062a1`）でも failure で、マージで始まった失敗ではない（D0023-6 の扱い）。

### 判定（`main` の `d31566d`）

ADR の 3 項目は、上の本文の判定（「ADR がある」と「ADR が採用された」を分け、採用されていない ADR が残る項目を「一部」とする）をそのまま使う。上の本文で 3 項目を「一部」にした理由（0010・0012・0015・0013・0014・0011・0022 が提案のまま、X-MEM・D0014-2 が未決定）は、マージで何も変わっていない。マージで変わったのは「PR #64 未マージ」の部分だけである。終了条件の「ADR」を「全部の ADR の採用」と読むか「型・メモリ・実行意味の中心の決定の採用」と読むかは、この報告では決めない（オーナーの判断待ち。[owner-decisions.md](owner-decisions.md) の W-3）。

| 終了条件の項目 | 判定 | 理由 |
|---|---|---|
| 型の ADR | 一部（読み方次第） | 値の `STRUCT`（ADR 0015 の D0015-1、答え A）、参照の `CLASS`・`NIL`・メソッド・interface（ADR 0024、採用）、配列は参照（ADR 0008、一部採用）、整数（ADR 0004、accepted）が `main` にある。0006・0009 は一部採用、0010・0012・0015 は提案のまま（下のオーナーの判断待ち） |
| メモリの ADR | 一部（読み方次第） | 所有と寿命（ADR 0024 の 7、採用。インタプリタは GC、C++ はクラスごとの置き場）、配列の参照（ADR 0008、採用部分）、生成 C++ の累積の予算（D0024-17 (b)、答え済み、PR #74）。GC の 0013・0014 は提案（実装済み）、メモリの上限（X-MEM・D0014-2）は未決定 |
| 実行意味の ADR | 一部（読み方次第） | ADR 0004・0005（採用）、ADR 0024 の 6（評価順と `NIL`、採用）。0010（優先順位）・0011・0012・0022 は提案（実装済み） |
| 回帰テスト | 満たす（`main` で。手元の検査と CI による） | 上の表の手元の検査がすべて通り、上の CI の必須のジョブ（WASM の検査を含む `tools/check.sh`、race、ブラウザの E2E、3 つの OS の Go の試験、`RISTA_CPP_DIFF=200` の差分テストと `TestCPPSpeed`）がすべて success。ゴールデン 121 組（`internal/compiler/testdata`、うち `class_*`・`iface_*` 20 組）を `TestGolden` と g++・clang の `scripts/check-cpp.sh`（ASan・UBSan、`-Werror`）で、クラスの乱択の差分テスト `TestCPPClassDifferential`、魔法陣との同値 `TestCircleCodeEqualsLinear`。CI（`.github/workflows/ci.yml`）の差分テストの正規表現 `TestCPP(...\|Class)?Differential` は先頭に固定されない部分一致なので `TestCPPDifferentialLayout` も入る。実験扱いの Apple clang のジョブは合否に入れない |
| 配列でも固定レイアウト（D0024-15 (a)） | 満たす | `internal/compiler/cpplayout_test.go` の `TestLayoutDoesNotDependOnArrays`（配列の長さと中身だけが違うプログラムが同じ構造体の定義を生成する。`go test ./...` で通った）と `TestCPPDifferentialLayout`（欄の型の `static_assert` と、3 通りで `sizeof` が同じこと。上の表で PASS）。魔法陣でも配列の欄は円周に型だけ書き（`examples/atcoder/unionfind_class.rist` の `par []Int` が `TestCircleCodeEqualsLinear` を通る）、線形と同じ命令に下がる。示すのは同じコンパイラと標準ライブラリの中での一致で、ABI の一致は保証しない（上の 2026-12-14 の追記のとおり）。インタプリタの `STRUCT` の配列がポインタの列であることは変わらない（上の本文。D0024-15 (a) の違反とは読まない） |
| 目的の範囲（配列/文字列/クラス/メソッド/所有権と寿命/境界/interface） | 満たす | 線形表記と魔法陣の両方で書ける（`STRUCT` は四角形、クラスと interface は円）。`STRUCT` のメソッド（段階 3）は D0024-10 の答えで任意 |
| **Phase 4 全体** | **一部（条件付き）** | ADR 以外の条件（回帰テスト・配列でも固定レイアウト・目的の範囲）は `main` で満たす。ADR の 3 項目は読み方次第で、オーナーの判断待ち（W-3）。「中心の決定の採用」と読むなら達成、「全部の ADR の採用」と読むなら提案の ADR が採用されるまで未完了 |

### 残り（Phase 4 を止めない項目・オーナーの判断）

- 魔法陣のクラスの円を紙で試すこと（ADR 0024 の「欠点」の「紙で試してから決まりにする」）。円周の欄と文の見分けやすさ、メソッドの子の円とブロックの取り違えは試しておらず、円の細部は試案のまま（[作業報告](work-logs/2026-12-14-circle-classes.md)）。
- 円でも「欄はメソッドより前」を求めること（`internal/spatial/class.go` の誤り「the fields of a CLASS come before its methods」）。線形表記に合わせた実装上の選択で、オーナーの確認を受けていない。
- D0024-10 の段階 3（`STRUCT` のメソッド、任意）と、その図の形（決まっていない）。
- 標準 Go 版の WASM でも、10^6 個のノードを作った後に GC が走ることを検査で求めるか（今は TinyGo 版だけが求める。`scripts/check-wasm-nodes.mjs`。標準 Go 版は回数を数えず `-1`。GOGC=100 では今の形のごみが足りない。[TODO.md](../TODO.md) の判断待ち）。
- 手書きの円の中心の `CLASS`・`INTERFACE` の認識と、エディタの雛形。デバッガで欄の中身と初出順の番号を見せること。
- D0024-16（`CONST` をメソッドから見る）は `CONST`（G-11）が入るときに実装する。
- 終了条件の「ADR」の読み方（W-3: 全部の ADR の採用か、型・メモリ・実行意味の中心の決定の採用か）。答えで Phase 4 全体の判定が決まる。
- 提案のままの ADR の細部と、上の「オーナーの判断待ち」の表の問い（この追記では答えていない）。

## W-3 の答えによる判定（2026-12-22 の追記、`date -u` で 2026-12-22T01:03Z〜）

上の本文と 2026-12-15 の判定は、それぞれの時点のまま変えない。オーナーが 2026-12-22 に W-3 に **A** と答えた（「全部おすすめで」）: 終了条件の「型・メモリ・実行意味の ADR」は、**中心の決定が採用されていれば足りる**。この読み方で判定する。

| 終了条件の項目 | 判定 | 採用済みの中心の決定・証拠 |
|---|---|---|
| 型の ADR | 満たす | 整数（ADR 0004、accepted）、値の `STRUCT`（D0015-1、答え A）、参照の `CLASS`・`NIL`・メソッド・interface（ADR 0024、採用）、配列は参照（ADR 0008 の採用部分） |
| メモリの ADR | 満たす | 所有と寿命（ADR 0024 の 7、採用）、実行の上限（ADR 0005、採用）、生成 C++ の累積の予算（D0024-17、答え済み） |
| 実行意味の ADR | 満たす | あふれと除算（ADR 0004）、上限での停止（ADR 0005）、評価順と `NIL`（ADR 0024 の 6） |
| 回帰テスト | 満たす | 2026-12-15 の判定のとおり。`d31566d` から `4099c6e` までの差は文書と `.github/workflows/ci.yml` だけで、`main` の `4099c6e` の CI（実行 49724298751、2026-12-16）は 8 つのジョブがすべて success（普通のジョブになった Apple clang を含む。`gh api` で 2026-12-22 に見た） |
| 配列でも固定レイアウト | 満たす | 2026-12-15 の判定のとおり（`TestLayoutDoesNotDependOnArrays`・`TestCPPDifferentialLayout`） |
| **Phase 4 全体** | **達成** | 上の 5 項目。目的の範囲も 2026-12-15 の判定のとおり満たす |

この答えは、提案のままの ADR を採用にするものではない。次は開いたままで、**Phase 4 を止めない**:

- 提案の ADR 0010〜0015・0022 と、一部採用の 0006〜0009 の細部の問い、メモリの上限（X-MEM・D0014-2）。答えが今の実装と違えば、その時に直す。
- 上の「残り」の節のうち、W-3 と「標準 Go 版の GC の検査」（2026-12-16 に「求めない」と決まった）を除くもの: 魔法陣のクラスの円を紙で試すこと、円の「欄はメソッドより前」、任意の段階 3（`STRUCT` のメソッド）とその図の形、手書きの中心の語の認識とエディタの雛形、デバッガの欄の中身、`CONST`（G-11・D0024-16）。
