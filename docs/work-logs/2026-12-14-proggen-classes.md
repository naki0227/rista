# 作業報告: 乱択の差分テストにクラスと interface を入れる（2026-12-14）

- 日時: 2026-12-14T15:24Z（`date -u` で取得）
- ブランチ: `claude/proggen-classes`（`claude/class-interface`（#77）に `claude/proggen-collections`（#69）を合わせたもの）
- ADR: ADR 0024 段階 6 の最初の項目（「差分テストの乱択プログラムにクラス・メソッド・interface を入れる」）。ADR 本文は別ブランチ `claude/classes-adr` にある。

## 目的

インタプリタと生成 C++ が同じ出力・同じ誤り・同じ位置になることを、クラスと interface でも手書きの試験の外で確かめる。前回までの乱択プログラム（`progGen`）は Int・Bool・関数・レコード・`Heap`・`Set`・`Map` だけだった（[2026-12-11-proggen-collections](2026-12-11-proggen-collections.md)）。

## 変更

- `internal/compiler/proggen_classes_test.go`（新規）: 型の宣言。クラス 1〜3 個、interface 0〜2 個。欄は `v Int`・`b Bool` と、半々で `xs []Int`・`mp Map[Int]Int`・`nx`（自分のクラス、NIL になりうる）・`o`（あるクラス）・`sh`（interface）。メソッドは表から取り、ある interface のメソッドをすべて持つクラスはそれを構造的に満たす。interface はクラスの前にも後にも書く。
  - 止まること: メソッド i は番号が i より小さいメソッドだけを呼ぶ（関数と同じ形）。0 番は `dn(d Int) Int` で、`d <= 0` で返り、`SELF`・`SELF.nx`・`SELF.o`・`SELF.sh` の `dn(d - 1)` だけを呼ぶ（再帰。interface を通る振り分けを含む）。他から `dn` を呼ぶときは 0〜3 の定数を渡す。`d` は乱択の文が書き換えない。
  - メソッドの中では `SELF.v`・`SELF.b` が変数と同じに読み書きされ、`SELF` は代入できない物として範囲に入る。
- `proggen_objects_test.go`（新規）: 物の式。変数・欄・配列の要素・`C(...)`・`NIL`、欄の読み（`NIL` で誤り）、`len(o.xs)`・`get(o.mp…)`・`o.xs[i]`、メソッドの呼び出し、`==`・`!=`（同じ型どうしか `NIL`）、`has(o.mp…)`。配列と `Map` の欄は、別の物の欄を渡して共有させることもある。
- `proggen_objstmt_test.go`（新規）: 物の文。宣言（`VAR o I`、`o := C(...)`、`VAR a []I = [...]`）、代入、欄への書き込み、`push(o.xs᛫ …)`、`o.mp[k] = v`・`delete`・ない鍵の読み、メソッドの呼び出し（文と `print`）、物の配列への `push` と添字の代入。受け手を使う文は 5 回に 4 回 `IF o != NIL { … }` で守る。守らない分で「the object is NIL」とその位置を比べる。
- `proggen_funcs_test.go`（新規）: 関数の宣言・仮引数・呼び出しを `proggen_test.go` から移した（300 行の目安）。クラスのあるプログラムでは、関数とメソッドが物（クラスか interface）の仮引数を持つ。
- `proggen_test.go`: フラグ `classes` と範囲の物（`objs`・`oarrs`）、呼べるメソッドの数 `callable`。クラスが無いときは乱数を引かないので、今までのプログラムは前とまったく同じ（種 0〜2999 のプログラム全体の SHA-256 が変更前と一致することを一時的な試験で確かめた）。
- `cppclass_test.go`（新規）: `TestCPPClassDifferential`。`RISTA_CPP_DIFF`・`RISTA_CPP_DIFF_SEED` で動き、比べた本数・実行時エラーで止まった本数・作り直した本数（コンパイル時に断られた分と、インタプリタだけの上限で止まった分）を記録に出す。C++ の 1 回の実行は `runBounded` と同じ 60 s の上限（別の goroutine から使える `runBoundedErr` を `cppinput_test.go` に足した）。
  - クラスのある C++ は `std::deque`・`std::map` の見出しのためコンパイルに約 1 s かかる。そのため比べる本数は `RISTA_CPP_DIFF/2`（切り上げ）にし、ビルドと実行を CPU の数だけ並べた。
  - インタプリタだけの上限（ADR 0005）で止まったプログラムは作り直す。配列の予算（array limit）は C++ も数えるので比べる。今の生成器では上限で止まるものは出ていない（下の数）。
- `debug_test.go`: `TestDebugMatchesRunGenerated` の 5 本に 1 本をクラスのあるプログラムにした（ステップ実行と `Run` の一致）。
- CI（`.github/workflows/ci.yml`）: 差分テストの `-run` の 4 か所（arm を含む `platforms`、`cpp-macos`、`cpp` の GCC と Clang）に `Class` を足した。`docs/building.md`・`CONTRIBUTING.md` のコマンドも同じにした。

## 見つけた不具合（別のコミットで直した）

1. 型検査: interface のシグネチャが、後で宣言するクラスを名指すと「undefined type K」で断られた（`INTERFACE I { FUNC f(a K) Int }᛬ CLASS K { … }`）。ADR 0024 の 3 は CLASS と INTERFACE の名前を本体より先にすべて登録すると決めている。`declareInterfaces` がクラスを登録する前にシグネチャの型を調べていたため。シグネチャの型の検査を `ifaceClasses` に分け、`declareClasses` の後に動かした。回帰試験 `TestInterfaceNamesLaterClass`（8c0dbd3）。
2. 生成 C++: `2 ^ (0 ^ 2)` が `(2LL ^ 2LL)` になり、GCC の `-Wxor-used-as-pow` が `-Werror` で誤りになって、正しいプログラムがコンパイルできなかった（`(0 ^ 2) ^ 3`、`10 ^ (1 ^ 2)` も）。内側の xor は定数にたたまれるが、外側は Rista の両辺が字句の定数のときだけたたんでいた。C++ の文字列で両辺が定数かを見るようにした。ゴールデン `xor_literals`（6755749）。クラスに限らない不具合で、乱択の 2,000 本目あたりで初めて出た。

インタプリタと C++ の出力・誤り・位置が食い違ったものは無かった（下の本数）。

## 検証

- 種 7000 から 2,000 本（1,540 本目で上の 2 が出て止まり、直してから残りの 460 本）: 食い違いなし。
- `RISTA_CPP_DIFF=500 go test -run TestCPPClassDifferential -v ./internal/compiler`: PASS（79 s）。250 本を比較、109 本が実行時エラーで止まった。作り直し 192 回（コンパイル時）、0 回（上限）。
- `RISTA_CPP_DIFF=500 RISTA_CPP_DIFF_SEED=100000 …`: PASS（73 s）。250 本、93 本が実行時エラー、作り直し 212 回、0 回。
- 断られる割合: 種 0〜999 の生成で約 49%（定数のあふれ 301・0 除算 81・シフト量 104）。今の `TestCPPDifferential` と同じ程度（200 本に 180 回）。生成は速いので、作り直しは時間をほとんど使わない。型の誤りで断られたものは無い。
- 実行時エラーの内訳（種 0〜999、比較まで届いたもの）: 最後まで動いた 317、the object is NIL 56、整数のあふれ 42、0 除算 38、シフト量 28、添字 30、鍵が無い 1、heap が空 2。
- `RISTA_CPP_DIFF=200 go test -run 'TestCPP.*Differential' ./internal/compiler`: PASS（363 s）。`TestCPPClassDifferential` は 33.6 s（100 本、43 本が実行時エラー、作り直し 72 回、4 CPU）。
- `CXX=clang++ RISTA_CPP_DIFF=200 go test -run TestCPPClassDifferential ./internal/compiler`: PASS（26.5 s）。
- `sh scripts/check-cpp.sh`: PASS（ゴールデン 121、例 29、魔法陣 5。GCC 13.3）。
- `RISTA_DEBUG_GEN=20000 go test -tags ristadebug -run TestDebugMatchesRunGenerated ./internal/compiler`: PASS（11,065 本が動き、3,573 本が実行時エラー）。
- `gofmt -l .`: 出力なし。`go vet ./...`: 問題なし。`go test ./...`: すべて ok。
- `sh tools/check.sh`: exit 0（15:3xZ、ブラウザの検査を含む。`check-debug-browser.mjs` の揺れは出なかった）。

## 未確認・残り

- CI の runner での時間は測っていない（ここは 4 CPU）。CI の `cpp` ジョブ（25 分の上限）に GCC と Clang で約 1 分足される見込み。
- 生成器は欄の型・メソッドの形を少数に固定している（結果は Int と Bool だけ、物を返すメソッドは無い、`Map` の値はクラスにならない、`fill(n᛫ obj)` の共有は入れていない）。interface を通る呼び出しが文面に現れるのは、コンパイルできたプログラムの約 17%（種 0〜999 で数えた、一時的な試験）。
- 配列の予算で止まるほど大きなプログラムは作らない（予算の一致は `TestCPPDifferentialBudget` が見る）。
- 段階 6 の残り: `check-wasm-collector.mjs` の 10^6 ノード、例とページ、Phase 4 の終了報告。
- Vault: この環境では使えないため、参照も更新もしていない。

## 次回の最初

`RISTA_CPP_DIFF=200 go test -run TestCPPClassDifferential -v ./internal/compiler`、続けて `internal/compiler/proggen_classes_test.go`。
