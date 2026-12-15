# 作業報告: クラスのスタック（#64・#71〜#82）マージ後の文書の更新（2026-12-15）

- 日時: 2026-12-15T10:08:44Z〜（`date -u` で取得。検査の時刻は下）
- ブランチ: `claude/after-merge`（`origin/main` の `d31566d` = PR #82 のマージから）

## 目的

PR #61〜#83 は 2026-12-15 にすべて `main` にマージされた（オーナーが 2026-12-15 に「CI と mergeable が OK ならマージしていい」と認め、作業セッションが GitHub の API で、CI がすべて通り `mergeable_state` が clean なことを確かめてから下から順にマージした）。このうちクラスのスタック（#64・#71・#72・#74〜#82）について、マージ前に書いた文書は「ブランチ …」「PR … 未マージ」「Phase 4 一部（未完了）」のままなので、`main` の状態に合わせて事実だけを直す。決定は変えない。

## マージされたもの（`git log --merges` で確かめた）

- 四角形 = `STRUCT` のスタック: #61・#63・#65・#66・#67・#68・#70。ライセンス #62。乱択の差分テストの入れ物 #69。check-debug-browser の修正 #73。ページの版 #83。
- クラスのスタック: #64（ADR 0024）、#71（欄だけの CLASS）、#72（綴り）、#74（生成 C++ の配列の予算）、#75（メソッドと SELF）、#76（プログラムごとの型の表）、#77（INTERFACE）、#78（乱択の差分テストのクラス）、#79（10^6 個のオブジェクト）、#80（Phase 4 の終了報告）、#81（魔法陣のクラス）、#82（atcoder-gaps の節と固定レイアウトの試験）。
- 衝突は、積み重ねの各段に下の段（一番下は `main`）をマージして解いた（`Merge main into claude/cpp-array-budget`（`d1d5c5f`）から `Merge claude/circle-classes into claude/class-followups`（`fa0ab6d`）まで、2026-12-15T09:39Z〜09:40Z のコミット）。`git show --remerge-diff` で見た衝突:
  - `d1d5c5f`: `TODO.md` の「クラス・配列」の行（どちらの版とも違う、両方の内容をまとめた 1 行にした）と `specification/language-spec.md` の CLASS の節（「上限」は生成 C++ も 1 つのカウンタで数える上の段の文を、「予約語」は #72 の新フサルクの綴り `ᚴᚢᚾ`・`ᛁᚴᛁ` の文を残した）。
  - `40e91a8`: `TODO.md` の同じ行（この段 `claude/class-methods` の版をそのまま残した）。
  - その上の段のマージ（`249c777`〜`fa0ab6d`）に衝突は無かった。

## 変えたこと

- `TODO.md`: 重なっていた 2 行（ADR の PR の「設計中 | クラス・メソッド・interface、所有と寿命」と「一部完了 | クラス・配列 | ADR 0024（ブランチ `claude/classes-adr`）…」）を 1 行にした。状態は「一部完了」（必須の段階は `main` にあり、任意の段階 3 と下の残りがある）。リンクは `docs/adr/0024-classes.md` にし、作業報告のリンクと残りはすべて残した。Phase 4 の終了報告の文を「2026-12-14 はスタックの上で一部、2026-12-15 の main での判定で一部（条件付き、ADR の読み方はオーナーの判断待ち）」に直し、残りから「PR のマージ」を外して、紙での試行・円の「欄はメソッドより前」・認識とエディタの雛形・D0024-16 を足した。
- `docs/adr/0024-classes.md`: 「main に入った段階（2026-12-15 の追記）」の節（段階ごとの状況と PR 番号。段階 3 は未着手）と、「確かめていないこと」に測ったものの追記。決定は変えていない。円の細部（紙で試すもの、円の「欄はメソッドより前」）は試案のままと書いた。
- `docs/phase4-report.md`: 冒頭に追記への案内 1 行と、末尾に「main での判定（2026-12-15 の追記）」。判定の時点の本文は変えていない。
- `docs/atcoder-gaps.md`: クラスの節の「どれも未マージのスタックで、`main` ではまだ書けない」を「2026-12-15 に `main` にマージされた」に直した。
- `specification/language-spec.md`: CLASS の節の「ブランチ `claude/classes-adr`」を ADR 0024 へのリンクにした。

## 判定（要約）

`main` の `d31566d` で、ADR 以外の条件（回帰テスト・配列でも固定レイアウト・目的の範囲）は満たす。ADR の 3 項目は元の本文の判定のまま「一部」（提案の ADR と X-MEM・D0014-2 の未決定はマージで変わらない）で、Phase 4 全体は**一部（条件付き）**。終了条件の「ADR」の読み方はオーナーの判断待ち（[owner-decisions.md](../owner-decisions.md) の W-3）。詳しくは [phase4-report.md](../phase4-report.md) の末尾。（最初の版は「中心の決定」の読み方で「達成」としていた。下の「レビュー対応」）

## 検査（`main` の `d31566d` と同じ内容の作業ツリー、go1.27.4 linux/amd64）

- `gofmt -l .`（2026-12-15T10:09:15Z）: 出力なし。
- `go vet ./...`: 通った。
- `go test -count=1 ./...`（10:09:17Z〜10:10:13Z）: 全パッケージ ok（`internal/compiler` 31.0 s、`internal/recogeval` 52.4 s）。
- `sh scripts/check-cpp.sh`（g++ 13.3.0、10:14:22Z〜）: 終了コード 0。「C++ goldens: 121 ok」「C++ of the examples: 32 ok」「C++ of the magic-circle files: 9 ok」。
- `CXX=clang++ sh scripts/check-cpp.sh`（clang 18.1.3、〜10:20:02Z）: 終了コード 0。同じ 121・32・9。
- `RISTA_CPP_DIFF=20 go test -count=1 -run "TestCPP(Class)?Differential|TestCPPDifferentialLayout" -v ./internal/compiler`（g++、10:13:25Z〜10:14:10Z）: ok。`TestCPPDifferentialBudget`・`TestCPPClassDifferential`・`TestCPPDifferential`・`TestCPPDifferentialLayout` が PASS。
- 文書だけの変更なので、上の検査は変更の前の `main` の状態の確認として動かした（コードは変えていない）。

## 未確認

- `tools/check.sh`（TinyGo と標準 Go の WASM、`check-wasm-nodes.mjs` を含む WASM の検査、ブラウザの E2E）、`go test -race`、CI と同じ `RISTA_CPP_DIFF=200` の全部の差分テストと `TestCPPSpeed` は手元では動かしていない（CI の実行 49515070361 で success。下の「レビュー対応」）。
- `main` の `d31566d` の GitHub Actions: 最初の版を書いた 10:20:57Z には走っている途中だった。結果は下の「レビュー対応」に書いた（必須のジョブはすべて success）。その前のマージのコミット（`9289fde` など）の実行は、後のマージで取り消された（`cancelled`）。
- 魔法陣のクラスの円の紙での試行、円の「欄はメソッドより前」のオーナーの確認、標準 Go 版の WASM の GC の検査の扱い、段階 3（任意）は残り（TODO と phase4-report の残り）。
- 共通知識 Vault: この作業環境では使えないので、参照も更新もしていない。

## 次回の最初

オーナーの W-3 の答えを確かめる。その後に最初に見るファイルは [docs/phase4-report.md](../phase4-report.md) の「残り（Phase 4 を止めない項目・オーナーの判断）」。

## レビュー対応（2026-12-15T10:29Z〜、`date -u`）

最初の版（`730d65c`）へのレビューの指摘 8 件に対応した。

1. **Phase 4 の「達成」は根拠が足りない（高）**: 正しい。元の本文は「ADR がある」と「ADR が採用された」を分けて書き、提案の ADR（0010〜0015・0022 など）と X-MEM・D0014-2 の未決定を理由に ADR の 3 項目を「一部」にしていた。その理由はマージで変わっていない。追記の「上の本文と同じく『中心の決定が採用されている』と読む」は本文に無い読み方で、誤りだった。ADR の 3 項目を「一部（読み方次第）」に戻し、Phase 4 全体を「一部（条件付き）」にした。読み方の問いを [owner-decisions.md](../owner-decisions.md) の W-3 と、phase4-report の追記の「残り」に足した（元の本文の「オーナーの判断待ち」の表は判定の時点のまま変えない方針なので、追記の側に書いた）。TODO の行・この報告の「判定」も同じに直した。
2. **CI の結果を見る前に回帰テストを「満たす」とした（高）**: 正しい。`main` の `d31566d` の実行 49515070361 を 10:26Z〜10:28Z に `gh run view --json jobs` で見た。開始は 10:12:29Z〜10:12:32Z。結果: Format, vet, test, build, WASM (TinyGo and Go) success（10:18:43Z）、Race test success（10:14:37Z）、Browser E2E success（10:14:02Z）、Go tests macos-latest success（10:13:22Z）・windows-latest success（10:13:37Z）・ubuntu-24.04-arm success（10:21:06Z）、Generated C++ compiles and runs（`RISTA_CPP_DIFF=200` の差分テストと `TestCPPSpeed`）success（10:25:43Z）、Generated C++ with Apple clang (experimental) failure（10:26:45Z、`continue-on-error`）。実行全体は success。Apple clang のジョブは差分テストが `go test` の既定の 10 分で止まった（`panic: test timed out after 10m0s`）もので、マージ前の `main` の実行（49509649372・49501191542）でも failure だったので、今回の回帰ではない。必須のジョブがすべて通ったので、回帰テストは「満たす（手元の検査と CI による）」とし、phase4-report に CI の表を足した。
3. **README の状態の文が古い（中）**: 正しい。README.md の Status に CLASS（欄・メソッド・`SELF`）・`NIL`・構造的な `INTERFACE`、四角形 = `STRUCT`、クラスと interface の円（細部は紙で試していない試案）を足し、「Classes are not built yet」を消した。残りとして `STRUCT` のメソッド（任意の段階）と、認識が CLASS・INTERFACE の円を知らないことを書いた。
4. **ADR 0024 の追記の測定値が作業報告に無い（低）**: 正しい。[2026-12-14-class-collector.md](2026-12-14-class-collector.md) の値は、レビュー対応後の 5 回で classList 741〜859 ms・classTree 1,054〜1,366 ms、`check.sh` の中で 690 ms・1,233 ms。0.93 s はどこにも無い。ADR 0024・phase4-report の「GC」の節・TODO の 3 か所を「リスト 0.69〜0.86 s」に直した（phase4-report は判定の時点の本文だが、誤記の訂正なのでその場に訂正したことを書き、冒頭の案内にも例外として書いた）。
5. **オーナーがマージを認めたという記述の裏付けが無い（低）**: 正しい。リポジトリに記録が無いので、オーナーの許可の言葉とマージの手順に書き換えた。
6. **題の「PR #61〜#83」（細かい）**: 対応した。この報告の題を「クラスのスタック（#64・#71〜#82）マージ後」にした。「目的」は #61〜#83 がすべてマージされた事実を残し、文書を直したのはクラスのスタックについてだと書いた。最初のコミットの題は履歴なので変えない。
7. **TODO の残りに `STRUCT` のメソッドの図の形が無い（細かい）**: 対応した。「図の形も未定、D0024-10」を足し、W-3 も残りに足した。
8. **ADR 0016 の 538 行のブランチ名（細かい、元からの件）**: 対応した。`SELF` は「2026-12-15 に PR #75 で `main` へマージ」、`INTERFACE` は「2026-12-15 に PR #77 で `main` へマージ」を書き足した（`git log --merges` で PR 番号を確かめた）。

文書だけの変更なので、ビルドと試験は動かしていない（コードは変えていない）。足した・変えたリンクが既存のファイルを指すことは `grep` で確かめた。Vault は使えないので、参照も更新もしていない。
