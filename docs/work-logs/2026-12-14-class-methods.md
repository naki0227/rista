# 2026-12-14 クラスのメソッドと `SELF`（ADR 0024 の段階 2）

- 実測日時: 最初の `date -u` は 2026-12-14T10:38:32Z（それより前の開始の時刻は記録しなかった）。全体の検査は 11:01Z〜11:14Z、終わりは 11:15Z（`date -u`、コミットの直前）
- ブランチ: `claude/class-methods`（段階 1 の PR #71、新フサルク綴りの #72、C++ の要素の予算の #74 の上）。ADR 0024 は `claude/classes-adr` にあり、このブランチにはないので ADR への追記はしていない

## 目的

ADR 0024（採用）の段階 2「メソッドと `SELF`」を実装する。オーナーの答え: 提案はすべて採用。D0024-13 は `SELF` の綴りを ADR 0016 の候補 ᛋᛁᛅᛚᚠᛦ（sialfʀ、sjálfr）に。D0024-16 は「一番外側の CONST はメソッドの中から見える」。

## 変えたこと

- 言語: `CLASS` の本体の欄の後に `FUNC` でメソッドを書ける。名前はクラスの中で一意、欄と同じ名前は誤り、組み込み関数と同じ名前（`push`・`len` など）はよい。`x.m(引数)`・`SELF.m(引数)` は式にも文にもなる（`ast.MethodCall`・`ast.MethodCallStmt`）。`SELF`（`ast.SelfExpr`）はメソッドの中だけで使え、代入できず、中では NIL にならない。修飾のない呼び出しは一番外側の関数を指し、欄は `SELF.f` でだけ読む。評価の順は「受け手 → 引数 → NIL 検査（the object is NIL）」で、インタプリタと C++ で同じ。仕様は `specification/language-spec.md` の「メソッドと `SELF`（段階 2）」。
- 字句・言語パック: `lexicon.MSelf`、`syntax.KwSelf`。`packs/latin.tsv` に `SELF`（coined、adopted）、`packs/younger.tsv` に ᛋᛁᛅᛚᚠᛦ（sialfʀ、attested、adopted、出典 Öl 39 ほか。ADR 0016 段階 4 の候補）。`go generate ./internal/lexicon` で表を作り直した。ADR 0016 の段階 4 の文書に採用を書いた。
- D0024-16: 言語に CONST がまだない（docs/atcoder-gaps.md の G-11 が未決定、予約語もない）ので作らなかった。CONST が入ったら D0024-16 を当てはめると仕様と `internal/check/method.go` に書いた。
- 型検査（`internal/check/method.go`）: 宣言の集め（欄との衝突・重複）、本体の検査（`c.self`）、呼び出しの検査（関数と共通の `c.args`）。誤りの文は関数の名前のところに `N.m` を使う（`missing RETURN in N.m` など）。欄をメソッドとして・メソッドを欄として使ったときと、`SELF.` を付け忘れた呼び出しには直し方を書く。
- インタプリタ: メソッドは `SELF` を引数 0 にした関数として `prog.funcs` に入れる。命令 `opCheckNil`（引数を積んだ後に受け手を調べる。スタックは変えない）を足した。呼び出し回数・スタックの上限は関数と同じに数える。
- C++（`internal/cppgen/method.go`）: `struct c_X` のメンバ関数 `f_m`、定義は外に `T c_X::f_m(...)`。`SELF` は `this`。受け手を一時変数に固定してから引数を評価し、`rista_obj(t, pos)->f_m(...)` で呼ぶ。メソッドの中の一番外側の関数の呼び出しは `::f_name`（同じ名前のメソッドに隠されないように）。`ref.go` の `hasCall` は `MethodCall` を呼び出しとして数える。
- ステップ実行: フレームの名前は `Node.sum`、変数の 1 つ目が `SELF`（`Node{…}`）。
- 魔法陣: `CLASS` は前と同じく「cannot hold a CLASS yet」で断る（`TestTreeClassMethods`）。
- 例: `examples/atcoder/unionfind_class.rist`・`segtree_rmq_class.rist`（入出力は関数版と同じ）。`TestAtCoderMax` の表、`docs/atcoder-gaps.md` の G-1 の表と `examples/atcoder/README.md` に足した。魔法陣を持てないので、`circle_equiv_test.go` と `scripts/check-circle-invariance.mjs` は `CLASS` の例を飛ばす。

## 試験

- ゴールデン（`internal/compiler/testdata`、C++ のゴールデンつき）: `class_unionfind`、`class_segtree`、`obj_pin_receiver`・`obj_pin_arg`（ASan・UBSan で受け手・引数の固定を見る）、`class_elem_method`（`a[i].m()` の中で `a` に push・`a[i]` を上書き）、`class_method_nil`（引数の副作用が NIL 検査より先）、`class_methods`（メソッド `double()` と関数 `double(n)`、`push`・`pop`・`len` という名前のメソッド）。
- `internal/compiler/methods_test.go`: 否定の 34 例（メソッドの外の `SELF`、`SELF` への代入、重複、欄と同じ名前、ないメソッド、引数の数と型、値のないメソッドを式に、など。文は完全一致）、整形の往復とラテン文字 → 新フサルク → ラテン文字の一致、再帰メソッドの呼び出し回数の上限（ちょうど 10^6 回は通る）とスタックの上限、NIL の受け手の順と位置。
- `methods_debug_test.go`（`ristadebug`）: フレームの名前と `SELF`。
- `cppspeed_class_test.go`（`RISTA_CPP_DIFF` のときだけ）: 関数版とクラス版の生成 C++ の速さを比べる。
- `vm_test.go` のスタックの釣り合いにメソッドの例、`TestYoungerSpellings` に `SELF`、`internal/syntax/testdata/pack-sources/methods.rist`（パック間の同値）。

## 速さ（生成 C++、g++ 13.3 `-O2`、N = Q = 2×10^5、3 回の最良）

- Union-Find: 関数版 47.8 ms、クラス版 59.5 ms。
- セグメント木（RMQ）: 関数版 101.4 ms、クラス版 119.6 ms（約 18% 遅い）。主な原因は `SELF.t[i]` の読み取りごとに配列の shared_ptr を写すこと。試験の限度は「クラス版 ≤ min(2 秒, 関数版の 2 倍 + 50 ms)」。

## WASM の大きさ（TinyGo 0.45.0、go1.27.4、`-opt z`）

- `dist/rista.wasm`: 518,175 → 535,529 バイト（+17,354、+3.3%）。最初の実装は +21,587 で、引数の検査を関数と共有、`defer` をやめる、整形の `writeClass` を `writeFields` にまとめる、インタプリタの map を slice に、で減らした。増えた分の内訳はおよそ check +4.8 KB、syntax +2.9 KB、interp +1.8 KB。
- `dist/rista-debug.wasm`: 553,923 → 571,731 バイト（+17,808）。
- 変更前は `git stash` した同じ木で測った値、変更後は `sh tools/check.sh` の出した値。

## 理由と選ばなかった案

- メソッドを `SELF` つきの関数としてコンパイル: 呼び出し・フレーム・上限の仕組みをそのまま使え、インタプリタの増えが小さい。メソッド表を別に持つ案は命令とフレームの種類が増える。
- NIL 検査を専用の命令に: 引数を評価した後に受け手を調べる順を、インタプリタと C++ で揃えるため。呼び出し命令に混ぜる案は関数の呼び出しを遅くする。
- C++ はメンバ関数: 生成コードが読みやすく、`this` がそのまま `SELF` になる。自由関数に受け手を渡す案は、読み手の目に C++ のクラスの形と違う。

- `internal/interp/compile.go` は 321 行になり、目安の 300 行を超えた（+35 行、関数とメソッドに番号を振る所）。メソッドの部分は `object.go` に分けたが、番号付けは関数の番号付けと一緒にある方が読みやすいので残した。次にこのファイルに手を入れるときに、関数の表を作る所を別のファイルに分ける。

## 確かめたこと

- `gofmt -l .` 空、`go vet ./...` 通過、`go test ./...` 全部通過。
- `sh tools/check.sh`（11:01:12〜11:06:36Z）: exit 0（1 回目で通過。`check-debug-browser.mjs` の揺れは出なかった）。
- `sh scripts/check-cpp.sh`（g++ 13.3）: exit 0。C++ のゴールデン 114、例 28、魔法陣 5。
- `CXX=clang++ sh scripts/check-cpp.sh`（clang 18.1.3）: exit 0。同じ数。
- `RISTA_CPP_DIFF=200 go test -run TestCPPDifferential -timeout 30m ./internal/compiler`（11:12:07〜11:13:46Z）: ok（99 秒）。ただし乱数のプログラムの生成器はクラスを作らないので、メソッドはこの試験では確かめていない。
- `CGO_ENABLED=1 go test -race -tags ristadebug ./internal/...`: exit 0（16 パッケージ ok）。
- `RISTA_CPP_DIFF=1 go test -run 'TestCPPSpeed' ./internal/compiler`: 通過（上の速さ）。`RISTA_ATCODER_MAX=1`・`next`・`nolimits` の `TestAtCoderMax`: クラス版の 2 行も通過。

## 確かめていないこと

- macOS・Windows・arm64 の CI（CI で確かめる）。Firefox・Safari での表示。
- ルーン学者の審査（ᛋᛁᛅᛚᚠᛦ）。現代アイスランド語で計算機の self・this をどう訳すか。
- ADR 0024 本体への追記（別ブランチにあるため）。
- 乱数の差分試験でのメソッド（生成器が未対応）。メソッドの呼び出し回数の上限は、C++ に呼び出しの上限がないのでインタプリタだけで確かめた。
- ステップ実行で欄の中身と初めて見た順の番号を出すこと（まだ `Node{…}` だけ）。

## Vault

この環境には共通知識 Vault がないので参照も更新もしていない。

## 次に

- 段階 4 の `INTERFACE`（ADR 0024）。段階 3 の `STRUCT` のメソッドは任意。
- C++ の `SELF.t[i]` が読み取りごとに shared_ptr を写す件（セグメント木で約 18%）。
- 最初のファイル: `internal/check/method.go`、コマンド: `go test ./internal/compiler -run 'TestMethod|TestGolden'`。

## レビュー対応（`date -u`: 検査開始 11:21:54Z、記録 11:41:06Z。作業の開始時刻は取っていない）

### 指摘 1: younger の版で `SELF` という名前の引数・変数が受け手を隠す（直した）

- 再現した。インタプリタは SELF を `"SELF"` という名前の変数（引数 0）に置いていた。`SELF` が予約語なのは latin の版だけで、younger の版（SELF は ᛋᛁᛅᛚᚠᛦ）では ASCII の `SELF` はふつうの識別子なので、メソッドの引数や `SELF := …` が同じ名前の変数になり、ᛋᛁᛅᛚᚠᛦ がその値を読んでいた。値の誤り（C++ は 7、インタプリタは 5 など）、Int を物として読む「the object is NIL」、Go の panic（`index out of range` in `getObject`）が出た。C++ は `this` なので正しかった。
- 先に `TestMethodSelfNotShadowed`（`internal/compiler/methods_test.go`）を書き、panic で落ちることを確かめた。引数（物・空の CLASS・Int）、変数（Int・物・配列）の 6 通り。期待値は生成 C++（g++ -std=c++20、ASan/UBSan）の出力と同じ。
- 直し方: 変数の名前を `"\x00SELF"` にした（`internal/interp/object.go`）。`compile.go` は 325 行（+4）で、目安の 300 行超えは上に書いたとおり次に分ける。NUL はどの版の識別子にも入らない。ステップ実行では今までどおり `SELF` と出す（`compile.go` で表示名だけ `selfName` に替える）。`TestMethodDebugFrames` は `-tags ristadebug` で通過。
- 選ばなかった案: 全部の版で `SELF` を識別子として禁じる。younger の版で書ける名前を減らす言語の変更になり、ほかの latin の予約語（IF など）を younger で識別子に使えることと合わない。latin へ整形するときに「予約語なので名前を変えて」と断るのは今の決まりどおり。
- レビューの再現（cls2-review-0 の c1〜c3、cls2-review-1 の y1〜y4）は全部インタプリタと C++ が同じ出力になった。

### 小さな指摘: C++ の実行時エラーにファイル名がない（直さない）

- C++ のゴールデンの `.err` は全部 `9:13: …` のように行と列だけで、ファイル名を出さないのは生成 C++ の今の決まり（インタプリタの CLI が名前を前に付ける）。メソッドで新しく出たものではないので、この PR では変えない。

### 検査（直した後）

- `gofmt -l internal/` 空。
- `sh tools/check.sh`（11:21:54Z 開始）: exit 0。`dist/rista.wasm` 535,550 バイト（直す前 535,529、+21）、`dist/rista-debug.wasm` 571,799 バイト。`check-debug-browser.mjs` の揺れは出なかった。
- `sh scripts/check-cpp.sh`（g++ 13.3）: exit 0。ゴールデン 114、例 28、魔法陣 5。
- `CXX=clang++ sh scripts/check-cpp.sh`（clang 18.1.3）: exit 0。同じ数。
- `RISTA_CPP_DIFF=200 go test -run TestCPPDifferential -timeout 30m ./internal/compiler`: ok（94 秒）。
- `CGO_ENABLED=1 go test -race -tags ristadebug ./internal/...`: exit 0。

## レビュー対応: フィールドの配列を参照で読む(2026-12-14T13:03:49Z、`date -u`)

- 指摘(談話室 #3932): クラス版のセグ木が約 18% 遅い。`SELF.t[i]` を読むたびに shared_ptr をコピーしていた。
- 直し方: `cppgen` の `fieldRef`(class.go)。配列を持つオブジェクトのフィールドを添字で読み書きするとき、その後に評価する式に呼び出しがなければ(`hasCall`、ref.go)、コピーせずに `this->m_t` を直接使う。SELF 以外のオブジェクトは、NIL の確認をしてからポインタを一時変数に置き、確認の順番を変えない。呼び出しがあるときは今までどおりコピーする。
- 試験: 新しいゴールデン `class_field_ref` で、添字の中や代入の右辺のメソッドがフィールドを差し替えても、古い配列を読み書きすること、関数の引数でも同じこと、NIL のときの位置を固定した。
- 確認:
  - `go test ./...`: ok
  - `sh scripts/check-cpp.sh`: g++ 13.3 と clang 18.1 のどちらも ok
  - `sh tools/check.sh`: 1 回目は既知の check-debug-browser の揺れだけで失敗した(#73 で直す分)。#73 のスクリプトを一時的に入れた 2 回目は exit 0 で、スクリプトは元に戻した。
- 速さ(`TestCPPSpeedClasses`、g++ -O2、N = Q = 2e5):
  - Union-Find: 関数版 45.4 ms、クラス版 49.8 ms
  - セグ木: 関数版 103.8 ms、クラス版 94.6 ms
  - 直す前のクラス版は、それぞれ 59.5 ms と 119.6 ms だった。
