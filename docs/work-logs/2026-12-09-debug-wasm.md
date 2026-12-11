# 作業報告: ステップ実行のデバッガの段階 2（ADR 0018、WASM の入口）

- 日時: 2026-12-09 01:07〜01:16 UTC 頃（`date -u` で取得。基準のビルドから最後の検証まで）
- ブランチ: `claude/debug-wasm`（`claude/ci-platforms` の HEAD 1939e74 の上。コミットはまだしていない）
- 設計と判断は [ADR 0018](../adr/0018-step-debugger.md)（提案。オーナーの確認待ち）。段階 2 は、段階 1 の Go のコア（`interp.Session`）をページから呼べるようにする。主の WASM は変えず、オーナーの判断が要る問い（Q1〜Q8）を先に決めない。

## 目的

段階 3 のページが使う入口を、主の WASM とは別の `rista-debug.wasm` に作る。TinyGo と標準 Go の両方のビルドで同じ歩みになることを node で確かめ、主の WASM の大きさが変わらないこと、デバッグの WASM の大きさと 1 歩・10,000 歩の時間を記録する。

## 変更

- `cmd/rista-wasm/debug.go`（新規、`js && wasm && ristadebug`）: `ristaDebugStart`・`ristaDebugStartCircle`・`ristaDebugStep`・`ristaDebugStop` を登録する `registerDebug`。結果は `{steps, output, done, error?, pos?, depth?, frames?, linear?}`。形は ADR 0018「段階 2 で実装したこと」。
- `cmd/rista-wasm/debug_off.go`（新規、`js && wasm && !ristadebug`）: 何もしない `registerDebug`。
- `cmd/rista-wasm/main.go`: `select {}` の前で `registerDebug()` を呼ぶ（2 行）。
- `scripts/build-wasm.sh`: `tinygo` で `dist/rista-debug.wasm`（主と同じ `$tinygo_flags` と `-stack-size`、`-tags ristadebug`）、`go` で `dist-go/rista-debug.wasm`（`-tags ristadebug`）も作る。`stack` は変えない。
- `scripts/check-debug-wasm.mjs`（新規）: 下の「検査」。
- `tools/check.sh`: デバッグの WASM の大きさを出し、`node --check` と `node scripts/check-debug-wasm.mjs dist dist-go` を動かす。CI の `check` の仕事は `tools/check.sh` を動かすので、`.github/workflows/ci.yml` は変えていない。
- 文書: ADR 0018（状態、「段階 2 で実装したこと」、確かめていないこと）、`TODO.md` の「認識とデバッグ」の行、この作業報告。

## 設計の判断

- **登録を関数 1 つの呼び出しにした**: `main.go` から `registerDebug()` を呼び、タグの外では空の関数にする。`stack_on.go`・`stack_off.go` と同じ、タグでファイルを分ける形。TinyGo は空の関数の呼び出しを消すので、主の WASM はバイト単位で同じになった。
- **引数は `ristaEvaluate`・`ristaEvaluateCircle` と同じ**（`options` の `{pack}` は 3 番目）。指示の「`[, pack]`」は、今の入口の形（`options(args, 2)`）に合わせて物で受けた。入力が文字列でも省略でもないとき（数など）は、黙って入力なしで走らせずに誤りにした（`ristaEvaluate` は数の入力を "" として扱う。入口ごとに違うので、ページの段階 3 でそろえるかを決めたい）。
- **ハンドルを持たない**（決定 3）: 開始のたびに前のセッションを捨てる。開始に失敗してもセッションは残らない（前のセッションを続けて進めてしまわない）。
- **n の上限は 1,000,000**: ページは 10,000 歩ずつ進める計画（段階 3）。1 回の呼び出しが長く止まらないように、それより大きい上限を入口に置いた。実行全体は ADR 0005 の上限で止まる。整数でない値・NaN・Infinity・範囲外は誤り。
- **`Frames(80, 16)`**: 値は 80 文字、枠は内側の 16 個と最上位。`depth` で全体の数が分かる（深さ 1,000 の再帰で `depth` 1000・枠 17 を検査）。ページで変えたくなったら引数にする。
- **encoding/json を使わない**: 今の入口と同じく `map[string]any` を返し、`syscall/js` が JS の物に直す（ADR 0003、TinyGo の大きさ）。
- **CI は大きさを検査しない**: ADR 0018 の計画は「CI で主の WASM の増分を確かめる」だったが、段階 1 のレビューの判断（予算はオーナーが決める。CI の Go のパッチ版やほかの PR で動く）に合わせ、出すだけにした。

## 検査（`scripts/check-debug-wasm.mjs`）

ビルドごとに別のプロセス（TinyGo と標準 Go の `wasm_exec.js` はどちらも `globalThis.Go` を置く）で:

- 主の `rista.wasm` は `ristaEvaluate` を登録し、`ristaDebug*` を 1 つも登録しない（`rista-debug.wasm` を `rista.wasm` に置き換えた写しで落ちることを確かめた）。
- `rista-debug.wasm` で 9 本（ページの例 basic・control・functions・arrays・strings、ループの途中の添字の誤り、入力なしの readInt、魔法陣 `sampleCircle`・`sampleNested`）を 1 歩ずつ最後まで進め、出力と誤りが `ristaEvaluate`（`ristaEvaluateCircle`）と同じ。線形の 7 本は 7 歩ずつでも同じ歩数で終わる。止まっている状態には `pos` と枠がある。魔法陣ではどの `pos.unit` も空でなく、`linear` が `ristaEvaluateCircle` と同じ。
- 誤った呼び出し: セッションの無い `Step`・`Stop`、構文の誤りでの開始（セッションが残らない）、引数の無い開始、数の入力、入力の位置の物、知らない言語パック、物でない魔法陣、`Step` の 0・−1・1.5・NaN・Infinity・1,000,001・"1"・null・{}、引数 2 つ、終わった後の `Step`（状態が変わらない）、開始で前のセッションを捨てること、`Stop` の後の `Step`。どれも `{error}` などの決まった答えで、panic しない。
- 親のプロセスが、2 つのビルドの全 169 の状態（と最後の `Stop` の答え）を、物の鍵を並べてから `deepEqual` で比べる。

## 測定

2026-12-09、TinyGo 0.45.0、Go 1.27.4（linux/amd64）、Node 24.23.0。前は同じ作業木で変更前に作ったもの（01:07 UTC）。

| | 前（1939e74） | 後 |
|---|---|---|
| `dist/rista.wasm`（TinyGo、タグなし） | 441,347 | 441,347（+0。`cmp` でバイト単位で同じ） |
| 標準 Go の WASM（`-trimpath -buildvcs=false`、タグなし） | 3,081,359 | 3,081,359（+0） |
| `dist-go/rista.wasm`（既定のビルド。VCS の刻印で 2 バイト動く） | 3,095,082（変更前の作業木） | 3,095,080 |
| `dist/rista-debug.wasm`（TinyGo） | — | 468,627（主の +27,280） |
| `dist-go/rista-debug.wasm`（標準 Go、既定のビルド） | — | 3,165,867（主の +70,787） |

`ristaDebugStep` の時間（`scripts/check-debug-wasm.mjs`。`VAR i Int᛬ VAR s Int᛬ FOR i < 100000000 { s = s + i᛬ i = i + 1 }` を新しいセッションで、1 歩を 1,000 回・10,000 歩を 20 回呼び、平均を 7 回とってその最良、ms。3 回動かした値）:

| | 1 歩 | 10,000 歩 |
|---|---|---|
| TinyGo | 0.454・0.4643・0.4614 | 0.9578・0.9486・0.9618 |
| 標準 Go | 0.0756・0.0785・0.0777 | 0.831・0.8431・0.8703 |

TinyGo の 1 歩の時間のほとんどは呼び出しそのものの費用と見ている: 同じ `rista-debug.wasm` で、何もしない `ristaDebugStop()` が 0.177 ms、`ristaEvaluate("print(1)")` が 0.226 ms（標準 Go は 0.013・0.032 ms。1,000 回の平均の 7 回の最良、一度だけ測った）。TinyGo では呼び出しのたびに新しい goroutine のスタック（2 MB）が要る（`scripts/build-wasm.sh` の説明）ので、それが原因だろうと考えているが、確かめていない。10,000 歩（このループで 5,000 回の繰り返し）は 1 ms 未満で、段階 3 の「1 フレームに 10k 歩」は node ではフレームの時間に収まる。

## レビュー後の修正

- `ristaDebugStart(source, null)` が `{error: "input must be a string"}` になり、`ristaEvaluate(source, null)` は入力なしとして走っていた（TinyGo・標準 Go の両方で再現）。`inputArg` が `js.TypeNull` を通していなかった。`options` は `null` を省略と同じに扱っているので、`null` だけが食い違っていた。先に `scripts/check-debug-wasm.mjs` に「`null` の入力で開始でき、最後まで進めた出力が `ristaEvaluate` と同じ」という検査を足して失敗を確かめ、`inputArg` に `js.TypeNull` を足して直した。ADR 0018 の引数の説明にも `null` を書いた。
- 修正後の確認: 直す前の `dist`・`dist-go` で新しい検査が `input must be a string` で失敗し、直した後は `node scripts/check-debug-wasm.mjs dist dist-go` が成功（`{"programs":10,"states":169,…}`）。`sh tools/check.sh` も終了コード 0（01:18:40〜01:21:09 UTC）。数の入力は今までどおり `{error}`（下の「未確認・残り」）。

## 検証

| コマンド | 結果 |
|---|---|
| `gofmt -l .` | 出力なし（01:10 UTC） |
| `go vet ./...`・`go vet -tags ristadebug ./...` | 成功 |
| `GOOS=js GOARCH=wasm go vet ./cmd/...`・同 `-tags ristadebug` | 成功（`tools/check.sh` では `./...` で） |
| `go test ./...` | 成功（15 パッケージ ok） |
| `go test -tags ristadebug ./internal/interp/... ./cmd/...` | 成功（interp 15.0 秒、cmd/rista 0.3 秒。`cmd/rista-wasm` は `js && wasm` だけなのでホストの試験は無い） |
| `sh tools/check.sh` | 終了コード 0（01:11:13〜01:14:40 UTC）。新しい検査の行は `{"programs":10,"states":169,…}`。ブラウザの検査（Playwright、Chromium 158）も `dist`・`dist-go` で実行された |
| `node scripts/check-debug-wasm.mjs`（単独で 2 回） | 成功 |

`scripts/check-cpp.sh` は動かしていない（C++ の生成は変えていない。CI の `platforms` の仕事で動く）。

## 影響

- ページの動き・主の WASM・CLI は変わらない（主の TinyGo の WASM はバイト単位で同じ）。
- `dist`・`dist-go` に `rista-debug.wasm` が増える。今のページは読まないが、`dist` をそのまま公開すると一緒に上がる（TinyGo 約 458 KiB、標準 Go 約 3.0 MiB）。
- `tools/check.sh` が TinyGo のビルドを 1 つ多く行う（手元で `build-wasm.sh` が約 18 秒。主とデバッグの 2 つ）。

## 未確認・残り

- ブラウザでの時間と動き（段階 3 のページがまだ無い）。
- デバッグの TinyGo の WASM のスタックの使い方は測っていない（`ristastack` と `ristadebug` の組み合わせのビルドが無い）。解析・型検査は主と同じコードで、実行は再帰しないので、主の測定（深さの限りで 615,792 バイト）と同じと見ているが、確かめていない。
- TinyGo の 1 歩の費用が呼び出しの費用だという見立て。
- 入力の引数が数のとき、`ristaEvaluate` は "" として走り、`ristaDebugStart` は誤りになる。どちらにそろえるかは段階 3 で決めたい。
- ADR 0018 の問い 1〜8（特に Q1 の WASM の分け方と標準 Go の版にも入れるか）はオーナーの判断を待つ。Private Vault は参照していない。

## 次回の最初の作業

- `sh tools/check.sh` を走らせ、ADR 0018 へのオーナーの返事を確かめる。段階 3 は `web/debug/session.mjs`（`rista-debug.wasm` の遅延読み込みと 10k 歩ずつの「続ける」）から始める。

## レビュー対応（2026-12-09T01:53Z）

談話室スレッド 1 #2630〜#2634 の指摘 2 点。

- `begin` が `Debug` のエラーを捨てている: `interp.Debug` は常にセッションを返し、エラーはそのセッションの `Err()` と同じなので、`state` が `done` と一緒に `error` を返していて消えてはいなかった。それをコメントに書き、セッションが nil のとき（あれば不具合）は panic せずに `{error}` を返す守りを足した。実行時に失敗するプログラムが `done: true` と `error` を返すこと（ページがボタンを切る材料）を `check-debug-wasm.mjs` に足した。
- `ristaDebugStartCircle` が引数の型を見ない: `diagramFromJS` が物でないものを先に断っていた。null・undefined・数・真偽・配列・`{}`・`{circles: 5}`・`{circles: [null]}` と引数なしがどれも `{error}` になり、セッションが残らず、インスタンスがその後も答えることを両方のビルドで確かめる検査を足した。
- 主の TinyGo の WASM は 441,347 バイトのまま。`dist/rista-debug.wasm` は 468,627 → 468,883 バイト（+256）。`node scripts/check-debug-wasm.mjs dist dist-go` が通る。
