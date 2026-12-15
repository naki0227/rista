# 作業報告: PR #61〜#83 のマージ後の文書の更新（2026-12-15）

- 日時: 2026-12-15T10:08:44Z〜（`date -u` で取得。検査の時刻は下）
- ブランチ: `claude/after-merge`（`origin/main` の `d31566d` = PR #82 のマージから）

## 目的

PR #61〜#83 は 2026-12-15 にすべて `main` にマージされた（オーナーは、CI が通り mergeable_state が clean ならマージしてよいとした）。マージ前に書いた文書は「ブランチ …」「PR … 未マージ」「Phase 4 一部（未完了）」のままなので、`main` の状態に合わせて事実だけを直す。決定は変えない。

## マージされたもの（`git log --merges` で確かめた）

- 四角形 = `STRUCT` のスタック: #61・#63・#65・#66・#67・#68・#70。ライセンス #62。乱択の差分テストの入れ物 #69。check-debug-browser の修正 #73。ページの版 #83。
- クラスのスタック: #64（ADR 0024）、#71（欄だけの CLASS）、#72（綴り）、#74（生成 C++ の配列の予算）、#75（メソッドと SELF）、#76（プログラムごとの型の表）、#77（INTERFACE）、#78（乱択の差分テストのクラス）、#79（10^6 個のオブジェクト）、#80（Phase 4 の終了報告）、#81（魔法陣のクラス）、#82（atcoder-gaps の節と固定レイアウトの試験）。
- 衝突は、積み重ねの各段に下の段（一番下は `main`）をマージして解いた（`Merge main into claude/cpp-array-budget`（`d1d5c5f`）から `Merge claude/circle-classes into claude/class-followups`（`fa0ab6d`）まで、2026-12-15T09:39Z〜09:40Z のコミット）。`git show --remerge-diff` で見た衝突:
  - `d1d5c5f`: `TODO.md` の「クラス・配列」の行（どちらの版とも違う、両方の内容をまとめた 1 行にした）と `specification/language-spec.md` の CLASS の節（「上限」は生成 C++ も 1 つのカウンタで数える上の段の文を、「予約語」は #72 の新フサルクの綴り `ᚴᚢᚾ`・`ᛁᚴᛁ` の文を残した）。
  - `40e91a8`: `TODO.md` の同じ行（この段 `claude/class-methods` の版をそのまま残した）。
  - その上の段のマージ（`249c777`〜`fa0ab6d`）に衝突は無かった。

## 変えたこと

- `TODO.md`: 重なっていた 2 行（ADR の PR の「設計中 | クラス・メソッド・interface、所有と寿命」と「一部完了 | クラス・配列 | ADR 0024（ブランチ `claude/classes-adr`）…」）を 1 行にした。状態は「一部完了」（必須の段階は `main` にあり、任意の段階 3 と下の残りがある）。リンクは `docs/adr/0024-classes.md` にし、作業報告のリンクと残りはすべて残した。Phase 4 の終了報告の文を「2026-12-14 はスタックの上で一部、2026-12-15 の main での判定で達成」に直し、残りから「PR のマージ」を外して、紙での試行・円の「欄はメソッドより前」・認識とエディタの雛形・D0024-16 を足した。
- `docs/adr/0024-classes.md`: 「main に入った段階（2026-12-15 の追記）」の節（段階ごとの状況と PR 番号。段階 3 は未着手）と、「確かめていないこと」に測ったものの追記。決定は変えていない。円の細部（紙で試すもの、円の「欄はメソッドより前」）は試案のままと書いた。
- `docs/phase4-report.md`: 冒頭に追記への案内 1 行と、末尾に「main での判定（2026-12-15 の追記）」。判定の時点の本文は変えていない。
- `docs/atcoder-gaps.md`: クラスの節の「どれも未マージのスタックで、`main` ではまだ書けない」を「2026-12-15 に `main` にマージされた」に直した。
- `specification/language-spec.md`: CLASS の節の「ブランチ `claude/classes-adr`」を ADR 0024 へのリンクにした。

## 判定（要約）

`main` の `d31566d` で Phase 4 の終了条件 5 項目をすべて満たし、**達成**とした。ADR の 3 項目は「中心の決定が採用されている」と読んだ（全部の ADR の採用と読むなら「一部」）。詳しくは [phase4-report.md](../phase4-report.md) の末尾。

## 検査（`main` の `d31566d` と同じ内容の作業ツリー、go1.27.4 linux/amd64）

- `gofmt -l .`（2026-12-15T10:09:15Z）: 出力なし。
- `go vet ./...`: 通った。
- `go test -count=1 ./...`（10:09:17Z〜10:10:13Z）: 全パッケージ ok（`internal/compiler` 31.0 s、`internal/recogeval` 52.4 s）。
- `sh scripts/check-cpp.sh`（g++ 13.3.0、10:14:22Z〜）: 終了コード 0。「C++ goldens: 121 ok」「C++ of the examples: 32 ok」「C++ of the magic-circle files: 9 ok」。
- `CXX=clang++ sh scripts/check-cpp.sh`（clang 18.1.3、〜10:20:02Z）: 終了コード 0。同じ 121・32・9。
- `RISTA_CPP_DIFF=20 go test -count=1 -run "TestCPP(Class)?Differential|TestCPPDifferentialLayout" -v ./internal/compiler`（g++、10:13:25Z〜10:14:10Z）: ok。`TestCPPDifferentialBudget`・`TestCPPClassDifferential`・`TestCPPDifferential`・`TestCPPDifferentialLayout` が PASS。
- 文書だけの変更なので、上の検査は変更の前の `main` の状態の確認として動かした（コードは変えていない）。

## 未確認

- `tools/check.sh`（TinyGo と標準 Go の WASM、`check-wasm-nodes.mjs` を含む WASM の検査、ブラウザの E2E）、`go test -race`、CI と同じ `RISTA_CPP_DIFF=200` の全部の差分テストと `TestCPPSpeed` は動かしていない。
- `main` の `d31566d` の GitHub Actions の結果: 2026-12-15T10:20:57Z に `gh run list` で見たときは走っている途中（`in_progress`）で、結果を見ていない。その前のマージのコミット（`9289fde` など）の実行は、後のマージで取り消された（`cancelled`）。
- 魔法陣のクラスの円の紙での試行、円の「欄はメソッドより前」のオーナーの確認、標準 Go 版の WASM の GC の検査の扱い、段階 3（任意）は残り（TODO と phase4-report の残り）。
- 共通知識 Vault: この作業環境では使えないので、参照も更新もしていない。

## 次回の最初

`gh run list -R naki0227/rista --branch main -L 3` で `d31566d` の CI の結果を確かめる。その後に最初に見るファイルは [docs/phase4-report.md](../phase4-report.md) の「残り（Phase 4 を止めない項目・オーナーの判断）」。
