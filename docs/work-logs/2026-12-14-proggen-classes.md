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

## レビュー対応（2026-12-14 15:59Z、`date -u`）

レビュー（55fc4fd..4bbd635）の 4 点を確かめた。インタプリタと C++ の食い違い・製品コードの誤りの指摘は無く、指摘はどれも試験の網羅と分かりやすさについて。

1. **生成したクラスのコードのほとんどが実行されない（中、受け入れて直した）**。最上位の文は 2〜9 個で、物は NIL が多く、受け手の 5 回に 4 回は `IF o != NIL` で守るため、メソッドが実際に動くプログラムは約 1/8、interface の振り分けは約 1/20、1 つの呼び出しが 2 つ以上のクラスに振り分けられるのは 2 万本に 5 本というレビューの数を、文面だけを数えていた前の報告（約 17%）は示していなかった。
   - 先に失敗する試験: `TestClassProgramsReachMethods`（`cppclass_test.go`、C++ なしで 300 本をインタプリタで動かす、通常の `go test` で約 0.2 s）。直す前は 0/300 で失敗した（目印が無いので 0。直す前の実行の割合はレビューの計測を採る）。
   - 直し方（`proggen_probe_test.go`、新規）: クラスのあるプログラムの最後に必ず「probe」を足す。メソッドのある各クラスの新しい物を、失敗しない引数（字句・`mkM()`・`NIL`・前に作った probe の物）だけで作り、満たす interface の型の変数に置く（4 回に 3 回）。`print(᚛probe᚜)` の後、2 つ以上のクラスが満たす interface があれば、それらの物の配列を回して 1 つの呼び出し位置から振り分け、2 回目の呼び出しの直前に `print(᚛poly᚜)` を出す。続けて各変数のメソッドをすべて字句の引数で呼ぶ（守りなし）。乱択の文は String を出さないので、出力の `probe` の行は「メソッドがこれから動く」、`poly` の行は「1 つの呼び出し位置が 1 つ目のクラスに振り分け終わり、2 つ目に振り分ける」ことを表す。
   - クラスの無いプログラムは今までと同じ（probe は `classes` のときだけで、それ以外は乱数を引かない）。
   - 計測（種 1・100000・200000・3000000 から各 2,000 本、比較する本数の数え方は `TestCPPClassDifferential` と同じ）: probe まで届く 53〜54%、`poly` 10.6〜11.3%。実行時エラーで止まる割合は約 41% から約 77% に上がった（probe のメソッドの本体が NIL の欄・あふれ・0 除算などで止まる。誤りの種類は NIL・添字・0 除算・あふれ・シフト量・鍵が無い・heap が空と散らばっている）。止まる位置と誤りも比べるので比較の価値は残るが、最後まで動くプログラムは約 59% から約 23% に減った。
2. **`RISTA_CPP_DIFF=N` でクラスは ceil(N/2) 本だけ（低、仕様どおりとして残し、書き足した）**。1 本のコンパイルに約 1 s かかり、CI の 200 で GCC と Clang の時間を抑えるため。テストの記録の行に「(RISTA_CPP_DIFF/2)」を入れ、`docs/building.md`・`CONTRIBUTING.md` のコマンドの説明にも半分になることを書いた。別の環境変数にすることも考えたが、CI の 4 か所と文書の書き換えが増えるだけなので見送った。
3. **クラスのコードに届いた本数の下限が無い（低、受け入れて直した）**。`classGenStats.floor`: 100 本以上比べたとき、probe まで届いた本数が 35% 未満、`poly` が 3% 未満なら失敗する。`TestCPPClassDifferential` と `TestClassProgramsReachMethods` の両方で使う。下限は計測値（54%・11%）より十分低く、別の種の 100 本でも偶然には落ちない幅にした（`poly` は 100 本で平均 11、標準偏差約 3.1）。生成と作り直しは `genClassProgram` にまとめた。
4. **C++ は `-fsanitize=undefined` だけ（細かい点、変えない）**。`cppdiff_test.go` と同じ。物は解放しない `std::deque` に置くので AddressSanitizer で見つかるものは少ない。ゴールデンは `check-cpp.sh` が `address,undefined` で見ている。

### レビュー対応の検証

- `gofmt -l .`: 出力なし。`go vet ./...`: 問題なし。`go test ./...`: すべて ok（`internal/compiler` 19.5 s）。
- `TestClassProgramsReachMethods`: 直す前 FAIL（0/300）、直した後 PASS（300 本、157 本が probe まで、41 本が `poly`）。
- `RISTA_CPP_DIFF=500 go test -run TestCPPClassDifferential -v ./internal/compiler`: PASS（92.7 s）。250 本を比較、195 本が実行時エラー、133 本が probe まで、33 本が `poly`、作り直し 192 回（コンパイル時）、0 回（上限）。
- `RISTA_CPP_DIFF=200 RISTA_CPP_DIFF_SEED=100000 …`: PASS（38.7 s）。100 本、71 本が実行時エラー、57 本が probe、15 本が `poly`。
- `CXX=clang++ RISTA_CPP_DIFF=200 …`: PASS（29.8 s）。100 本、78 本が実行時エラー、51 本が probe、14 本が `poly`。
- `go test -tags ristadebug -run TestDebugMatchesRunGenerated ./internal/compiler`: PASS。
- `sh scripts/check-cpp.sh`: exit 0（ゴールデン 121、例 29、魔法陣 5。GCC 13.3）。
- `sh tools/check.sh`: 1 回目は exit 1。`check-debug-browser.mjs` の標準 Go 版（`dist-go`）で `page.waitForFunction: Timeout 30000ms exceeded`（既知の揺れ。今回の変更は試験の生成器だけで WASM・ページに触れない）。2 回目はそのまま exit 0（16:02Z）。
- 未確認: CI の runner での時間、AddressSanitizer での乱択の掃引、1,000 本規模の Clang。

### 次回の最初（レビュー対応後）

`go test -run TestClassProgramsReachMethods -v ./internal/compiler`、続けて `RISTA_CPP_DIFF=200 go test -run TestCPPClassDifferential -v ./internal/compiler`。
