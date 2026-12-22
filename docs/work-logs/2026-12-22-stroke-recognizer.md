# 作業報告: 筆跡の認識器の最初の部分（ADR 0020 段階 3、2026-12-22）

- 日時: 開始 2026-12-22T03:07Z ごろ、この報告 2026-12-22T03:47Z（`date -u` で取得）
- ブランチ: `claude/stroke-recognizer`（a61f63d から）
- 設計・数字の読み方・未決定の問い: [ADR 0020](../adr/0020-recognition.md) の「追記（2026-12-22）— 段階 3 の最初の部分」

## 目的

筆画の列から、円・᛭・区切りの場所を読み、人が文を入れて関門に渡せる形にする。字形は読まない（D0020-3）。四角形（`STRUCT`）は入れていない。ページにはつないでいない（確認の画面は別のブランチ）。

## 変更

- `internal/recogstroke`（新規）: `recogstroke.go`（型・上限・入口）、`fit.go`（等分と Kåsa）、`rings.go`、`marker.go`（᛭）、`segments.go`、`leftover.go`、`fill.go`。使う標準ライブラリは `math`・`sort`・`strconv`・`strings`。新しい依存は無い。
- `internal/recogeval`: `strokesynth.go`・`strokeletter.go`（合成の筆跡）、`strokebench.go`（条件と表）、`strokematch.go`（層ごとの対応）。
- ADR 0020 に追記を 1 つ。`cmd/`・`web/`・`scripts/`・`tools/`・`internal/recoggate`・README・TODO・`docs/building.md` は、別のブランチが同時に直しているので触っていない。

## 評価の結果（レビューの前。今の数字は ADR と下の「レビュー対応」）

**合成の筆跡だけで、手書きの成績ではない。** 全データ（`RISTA_RECOG_FULL=1`、446 サンプル × 種 3 つ、7 分 8 秒）の表は ADR に書いた。目立つ数字:

- 黙った誤り: `touching`（2 つの文のすきまが語の間と同じ幅）で 1,338 件中 382 件。ほかの 13 条件は 0 件。
- 疑いの欄が無ければ黙った誤りになったもの: `touching` でさらに 282 件、`crowded` 119 件、`big letters` 65 件、`loose spaces` 31 件。
- 円の再現率は `flat ellipse` 0.583、8 画の輪 0.974、ほかは 0.988 以上。適合率はどれも 0.999 以上。

`STRUCT` のある 30 サンプル（× 種 3 つ）。四角形は余りになり、正しく読めたものは 0、受理も 0:

| 条件 | 図 | 円 | 円の適合率 | 円の再現率 | 見落とした円（余りに出た） | ᛭ | 包含 | 読み順 | 余り | Sigma の内側 |
|---|---|---|---|---|---|---|---|---|---|---|
| clean | 90 | 420 | 1.000 | 1.000 | 0（0） | 1.000 | 1.000 | 1.000 | 108 | 1.000 |
| base | 90 | 420 | 1.000 | 1.000 | 0（0） | 1.000 | 1.000 | 1.000 | 108 | 0.997 |

| 条件 | 区切り | 1 対 1 | 見落とし（疑い） | 分割（疑い） | 併合（疑い） | 余分 | 埋められない | 一致 | 余計な確認 | 拒否（無効） | 要確認にした誤り | 黙った誤り | 疑いが無ければ黙った誤り |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| clean | 1998 | 1998 | 0（0） | 0（0） | 0（0） | 0 | 0 | 0 | 0 | 90 | 0 | 0 | 0 |
| base | 1998 | 1998 | 0（0） | 0（0） | 0（0） | 0 | 0 | 0 | 0 | 90 | 0 | 0 | 0 |

作る途中で評価が見つけた欠陥（直した。数字は直した後のもの）:

1. 隣の円の帯（1.15〜1.3）に入った小さい円を、᛭ があるのに文字とみて文に混ぜていた（余りにも疑いにも出なかった）。
2. 輪が何画かのとき、近くの小さい曲線を輪の続きとして足し、小さい円を見落としていた。
3. 小さい文字の文と大きい文字の文が隣り合うと、疑いなしに 1 つにつないでいた。
4. 点だけの筆画（`:`・`.`）が並ぶと、点 1 つが区切りになっていた。
5. 大きい円の中心の文の端が、中の円の区切りになっていた。

4 と 5 は全データで見つけた。評価の条件 `big letters`・`touching` は、それまでの条件では区切りの誤りが別の有効なプログラムにならず、黙った誤りを測れていなかったので後から足した。

## 検証

Go 1.27、TinyGo 0.45.0。

| コマンド | 結果 |
|---|---|
| `gofmt -l .`、`go vet ./...` | 出力なし、成功 |
| `go test ./...` | 成功 |
| `go test ./internal/recogstroke` | 成功（2.4〜3 秒） |
| `go test -run TestBenchStrokes ./internal/recogeval`（既定、52 サンプル） | 成功（ほかの仕事と同時で 14〜17 秒） |
| `RISTA_RECOG_FULL=1` の `TestBenchStrokes` | 成功（432 秒） |
| `CGO_ENABLED=1 go test -race ./internal/recogstroke` | 成功（14 秒） |
| `CGO_ENABLED=1 go test -race -run "Stroke\|Compare" ./internal/recogeval` | 成功（70 秒） |
| `FuzzRecognize` | 成功（60 秒と 90 秒、最後の版で 40 秒） |
| `tinygo test -target wasm -opt z -stack-size 2MB ./internal/recogstroke` | 成功 |

- 変異: しきい値と手順を 1 つずつ壊した 15 個のうち、14 個で試験が落ちた。落ちなかった 1 つ（点を小さい文字とみない規則）は、要らないと分かったので規則ごと消した。変異は、この規則を消す直前の版で試した。
- 悪意のある入力（4,000 画の星形・同心円・弧など）は、この環境で 1.1 秒以内に、読むか `TooComplex` で終わる。TinyGo の WASM での時間は、試験全体が約 3 秒で終わることしか見ていない。
- 大きさ: 関門だけを呼ぶ小さい `main` が 467,045 バイト、筆跡の認識器と `Fill` も呼ぶものが 524,705 バイト（`-target wasm -opt z -no-debug -stack-size 2MB`）。**差は約 58 KB**。仮の入口での値なので、本物の入口（別のブランチ）では変わる。主の WASM の `go list -deps ./cmd/rista-wasm` に `recogstroke`・`recoggate` が無いことは手で見た。`tools/check.sh` には足していない。

## 未確認・残り

- `sh tools/check.sh` は最初の版では動かしていない（レビュー対応の後に動かした）。CI は、push していないので動いていない。認識器をブラウザで動かしてはいない。
- 実際の筆跡では何も測っていない。字形・四角形・二重の輪・1 画の ᛭ は読まない。
- `Doubts` の理由（すきまか余りか）は区別して渡していない。画面は `Leftovers` と場所を見比べる必要がある。
- 主の WASM に入らないことの検査（`tools/check.sh`）に `internal/recogstroke` を足すのは、つなぐ PR で。
- TODO.md は、別のブランチと衝突するので直していない。つなぐ PR で直す。
- Vault: この環境では使えないため、参照も更新もしていない。

## レビュー対応（2026-12-22T04:03Z〜、`date -u`）

指摘 11 件を、レビューの試し書きの図と自分の測定で 1 つずつ確かめた。11 件とも正しく、1〜9 は直し、10 と 11 は ADR の問いと注記にした。上の節の数字は最初の版のもので、残してある。

1. **輪に触れる X の形の文字が、黙って ᛭ になる** → 再現した。そばに文字がある十字は `DoubtfulStart` と位置 0 の `Missing`（要確認）、語の中なら ᛭ にしない（拒否）。すすめられた「すべて NaN」は、試すと雑音のない図でも円の 1.7% で本物の ᛭ を捨てたので、語の中（両側とも大きさの 0.5 倍以内）だけにした。`TestLetterLikeStart` に 2 つの図を入れた。
2. **輪と同じ筆画の文字、輪をなぞる線が消える** → 再現した。円から急に離れる所となぞった線を `ExtraInk` と `Missing` にした（`TestExtraInk`）。すすめられた「円からの最大の離れ」は楕円と区別できないので、5° のうちの変化で見る。ゆっくり離れる線は気づけないので、パッケージの注釈と ADR の「黙って捨てない」を筆画だけの約束に書き直した。
3. **メモリ** → 再現した。輪の上の十字だけを 4,096 まで持ち、超えれば `TooComplex`。TinyGo の WASM で 3,999 画の格子が 1,023 MB → 31 MB（`runtime.MemStats.Sys`）。`TestMemory` が割り当ての量と上限の両側を見る。距離の比較と余りのまとめも仕事量に数え、超えれば `TooComplex`（`TestWork`）。上限のある WASM のインスタンスでは試していない。
4. **筆画の順で結果が変わる** → すすめの形で直した。`TestHighStrokes`、`TestOrderOfStrokes`、合成の図での `TestStrokesInvariant`。
5. **黙った誤りは人の仮定の数字** → 2 通りの人を並べて測る（`strokeperson.go`、`TestTwoPeople`）。ADR に書いた。
6. **評価の堂々巡り** → 条件を 6 つ足し（`crossing letters`・`on the ring`・`across the ring`・`no start`・`tremor`・`moved texts`）、アンカーの誤差を測り、限りに書いた。悪い数字が出た: ᛭ の再現率 0.814 と 0.179、`tremor` の円の再現率 0.565、`clean` のアンカーは 76.7% しか Sigma の内側にない。認識器は直していない。
7. **試験が弱い** → しきい値ごとに両側の図を置いた（`TestThresholds`）。変異 38 個（レビューで生き残った 12 個を含む）は、`internal/recogstroke` の試験だけで、すべて落ちた。途中で生き残った `joinReach`・`pieceOff`・`lookAhead` には図を足した。`touching` の黙った誤りの上限は 0.85 → 0.08（測った値は既定で 2/52、全データで 17/1,338）。
8. **回転で変わる** → 大きさと距離を点どうしの距離に、中心の文の判定を角度に、ほぼ同じ半径の円の順を筆画の番号にした。`TestEqualRings` と `TestStrokesInvariant`（45° と逆順。全データで 20 条件 × 446 図、違い 0）。このため分割と余りは増え、併合は減った（ADR）。
9. **᛭ をまたぐ文** → 最後の区切りに `Extra`（`TestTextAcrossStart`）。
10. **文のそばのしみ、`OpenRing`** → 関門を止めるかは決めず、ADR の問い 8・11 にした。`Result` の注釈に、画面が `Issues` を見せることを書いた。
11. **決めていたのに問いに無かったもの** → ADR の問い 6・8・9・10。

| コマンド | 結果 |
|---|---|
| `RISTA_RECOG_FULL=1` の `TestBenchStrokes`・`TestStrokesInvariant` | 成功（562 秒と 226 秒） |
| 既定の筆跡の試験（`internal/recogeval`） | 成功（合わせて 22 秒。ほかの仕事と同時） |
| `go test ./internal/recogstroke` | 成功（3〜4 秒） |
| `CGO_ENABLED=1 go test -race`（`recogstroke`、`recogeval` の筆跡の試験） | 成功（22 秒、130 秒） |
| `FuzzRecognize` 40 秒 | 成功 |
| `tinygo test -target wasm -opt z -stack-size 2MB ./internal/recogstroke` | 成功 |
| `gofmt -l .`、`go vet ./...`、`go test -count=1 ./...`、`sh tools/check.sh` | 出力なし、成功、成功、成功（終了コード 0。Chromium の検査も動いた。Firefox と WebKit は動かしていない。05:00Z に終わった） |

大きさ: 仮の入口（上の節とは別の書き方）で、関門だけ 440,513 バイト、認識器と `Fill` も入れて 510,277 バイト。差は約 70 KB。同じ入口で前の版は 503,602 バイトなので、この対応で約 6.7 KB 増えた。

## 次回の最初

`internal/recogstroke/recogstroke.go` の `Result` と `fill.go` を読み、別の WASM の入口に `Recognize` を足して、`Leftovers`・`Doubts`・`Issues` を確認の画面に出す。
