# 作業報告: 重い実行の後にページが WASM を作り直す・例の生成 C++ を CI で確かめる

- 日時: 2026-12-08 15:46 UTC 〜 16:08 UTC 頃（`date -u` で取得。調べ始めはそれより前で、時刻は取っていない）
- ブランチ: `claude/page-memory`（`claude/owner-decisions` の上）。コミット・push はしていない
- 環境: Go 1.27.4、TinyGo 0.45.0、Node 24.23.0、g++ 13.3.0、clang 18.1.3、Playwright + Chromium 158.0.8127.88

## 目的

1. TODO「ページ側で WASM を作り直す（重い実行の後にメモリを戻す）」: WASM の線形メモリは減らないので、重い実行の後、ページは 64〜256 MiB を持ち続けていた（ADR 0014 の欠点）。
2. Phase 7 の残り: `scripts/check-cpp.sh` は `internal/compiler/testdata` のゴールデンしかコンパイルしておらず、`examples/*.rist` の生成 C++ は手で確かめる項目だった（ADR 0019 の点検表）。

## 変更

### A. WASM の作り直し（JavaScript だけ。WASM は 0 バイト増）

- `web/recycle.mjs`（新規、67 行）: 作り直すかの判断と入れ替えだけ。呼び出しの後にメモリが `RECYCLE_BYTES`（32 MiB、提案）を超えていれば、次のタスクで新しいインスタンスを作り、作り終わったら入れ替える。それまでは古いインスタンスを使う。同時に1つ。失敗したら古いほうを使い続ける。
- `web/wasm.mjs`: WASM を1回だけ取得・`WebAssembly.compile` し、モジュールからインスタンスを作る（`start`、検査のために export）。呼び出しはすべて今のインスタンスへ。関数は `this` なしで呼ぶ（下の「理由」）。`memoryBytes()`・`replaced`・`recycleFailure`・`settled()` を足した。新しいインスタンスの `main` の前に前の関数を `globalThis` から消し、登録されなければ待たずに失敗する（レビューへの対応で直した。下の節）。
- `web/app.mjs`: 実行の後、`#execution` の `data-wasm-replaced`・`data-wasm-memory` を書く（表示はしない）。
- `scripts/build-wasm.sh`・`tools/check.sh`: `recycle.mjs` を配信物に入れ、構文と存在を確かめる。
- 検査: `scripts/check-page-recycle.mjs`（新規、`check-page.mjs` から）、`scripts/check-wasm-recycle.mjs`（新規、`check-wasm.mjs` から。子プロセスに `--expose-gc`）、`scripts/check-page-browser.mjs` に重い実行の後の確認。
- [ADR 0021](../adr/0021-page-wasm-reinstantiation.md)（新規、提案）、ADR 0014 の欠点・見直し条件に追記、[owner-decisions](../owner-decisions.md) に D0021-1〜4。

### B. 例の生成 C++

- `scripts/check-cpp.sh`: ゴールデンに続けて `cmd/rista` を `go build` し、`examples/*.rist` ごとに `rista cpp` の出力を同じフラグ（`-std=c++20 -Wall -Wextra -Wpedantic -Werror -fsanitize=address,undefined -fno-sanitize-recover=all`）でコンパイルし、`.in` を標準入力にして実行し、標準出力が `.out` と同じ・標準エラーが空・終了コード 0 を確かめる。フラグは1つの変数にまとめた。CI の `cpp` の仕事は g++ と clang++ で `check-cpp.sh` を呼ぶので、ワークフローは変えていない（その仕事は Go を入れている）。
- `docs/building.md`・`CONTRIBUTING.md`・ADR 0019 の点検表 4 を更新（手の確認をなくした）。

## 理由

- **モジュールは1回だけコンパイルし、インスタンスを作り直す。** 取り直しは回線と時間を使う。作り直しは両方の版で中央値 3 ms 前後、最大 18 ms 程度（ADR 0021 の測定の範囲）。
- **毎回ではなく閾値を超えたときだけ。** ふつうの実行（ページの例 13 個）は TinyGo 版 16 MiB、標準 Go 版 3〜4 MiB しか使わない。毎回作り直すと、TinyGo 版は毎回 8 → 16 MiB に広げ直す。
- **標準 Go 版も同じ方法で済んだ。** `go.run` の Promise は終わらないが、`loadRista` が入れ替えた古い `WebAssembly.Memory` を `WeakRef` で持って GC を走らせると、Node でも Chromium でも回収された（レビューへの対応の後。最初の版は次の入れ替えまで残していた）。WASM に終了の関数を足す必要はなかった。
- **WASM の中に実行をまたぐ状態はない。** `cmd/rista-wasm` はすべて引数で受け取り、パッケージの変数は表だけ。パック・辞書・魔法陣はページの JS が持つ。
- **競合**: JavaScript は1本で動き、入れ替えは1つの代入。作っている間の実行は古いインスタンスに行く。検査で、作っている間の呼び出しが同じ答えを返すこと、重い実行が2回続いても作るのは1つなことを確かめた。
- **`this` を渡さない。** 最初の版は `r.evaluate(...)` とメソッドとして呼び、呼び出し1回が 10〜15% 遅くなった（`js.FuncOf` は `this` も Go に値として渡す）。`Reflect.apply(f, undefined, args)` にすると、これまでと見分けがつかなくなった。

## 影響

- 出力・診断・表示は変わらない。WASM の大きさも変わらない（`dist/rista.wasm` 432,821 バイト、作業前と同じ）。
- 重い実行の後、TinyGo 版は 128 MiB から、入れ替えた直後 8 MiB・次の呼び出しの後 16 MiB（開いた直後のページと同じ）に、標準 Go 版は 65 MiB から 3.1 MiB に戻る（Node とブラウザの両方で、新しいインスタンスのメモリを確かめた）。
- 実行の直後に、ページが数 ms 止まる（作り直し）。作り直した直後の実行は、開いた直後と同じ小さなヒープから始まる（TinyGo 版の小さな実行は、育ったヒープより約 3 倍速い）。
- `check-cpp.sh` が g++ で約 +9 秒、clang++ で約 +6 秒長くなった（下の表）。

## 測定

ADR 0021 の「測定」の表を参照。要点（Node 24、この環境）:

| | TinyGo 版 | 標準 Go 版 |
|---|---|---|
| 作りたて / ふつうの実行の後 / 要素 800 万個の後 | 8 / 16 / 128 MiB | 3.1 / 3〜4 / 65〜84 MiB |
| 作り直し（10 回の中央値 / 最大。何度か測った範囲、ADR 0021 と同じ） | 2.6〜3.4 / 4.6〜17.6 ms | 2.5〜3.8 / 4.5〜12.6 ms |
| 入れ替えた古いメモリの回収（`--expose-gc`、Node と Chromium） | 回収された（レビューへの対応の後） | 回収された（同） |

## CI

- ワークフロー（`.github/workflows/ci.yml`）は変えていない。`check` の仕事は `tools/check.sh` を、`cpp` の仕事は `check-cpp.sh` を g++ と clang++ で呼ぶ。新しい検査はそれぞれの中に入る。
- ブラウザの確認は CI に Playwright がないので skip のまま（W-1）。この環境では実行した。

## 検証

| コマンド | 開始（UTC） | 結果 | 時間 |
|---|---|---|---|
| `gofmt -l .`（空であること） | 16:05:41 | 0 | 0 秒 |
| `go vet ./...` | 16:05:41 | 0 | 0 秒 |
| `go test ./...` | 16:05:41（15:54:51 にキャッシュなしで 12 秒、Go のコードは変えていない） | 0 | 0 秒（キャッシュ） |
| `go test -tags ristadebug ./internal/...` | 16:05:41（15:55:03 に 13 秒） | 0 | 0 秒（キャッシュ） |
| `sh tools/check.sh`（ブラウザの確認を含む、最終の状態） | 16:05:41 | 0 | 96 秒 |
| `CXX=g++ sh scripts/check-cpp.sh` | 15:57:39 | 0（ゴールデン 79、例 10） | 83 秒（変更前 73 秒） |
| `CXX=clang++ sh scripts/check-cpp.sh` | 15:59:02 | 0（ゴールデン 79、例 10） | 78 秒（変更前 70 秒） |

- `tools/check.sh` の出力: `dist/rista.wasm: 432821 bytes (TinyGo 0.45.0, go1.27.4)`。ブラウザの確認は両方の版で実行され、作り直した後のメモリは `recycledBytes` 8,388,608（TinyGo）・3,211,264（Go）。
- 失敗することの確認: `RECYCLE_BYTES` を `Infinity` にした `dist` で、ブラウザの確認（`data-wasm-replaced` を待って時間切れ）と `check-wasm.mjs tinygo`（「one fresh instance after two heavy runs in a row」）が失敗した。`examples/hello.out` に1行足すと `CXX=g++ sh scripts/check-cpp.sh` が終了コード 1 で失敗した（`.out` は元に戻し、`git status` で差分がないことを確かめた）。
- `tools/check.sh` の 1 回目（15:55:16、143 秒）は `this` を渡す版で成功し、その後 `wasm.mjs` を直して 2 回目（上の表）を実行した。

## レビューへの対応（2026-12-08 16:10〜16:30 UTC 頃、`date -u` で取得した検証の時刻は下の表）

| # | 指摘 | 対応 |
|---|---|---|
| 1 | 入れ替えた古いインスタンスが、次の入れ替えまで回収されない（`start()` の `before` を、新しいインスタンスの `memory()` の関数と同じスコープが持つ） | 直した。`web/wasm.mjs` の `start()` は、`main` を動かす前に `globalThis` の関数を消し、前の関数を変数に残さない（使っていない `wasmMemory` も外した）。先に試験: `check-wasm-recycle.mjs` の回収の検査を `loadRista` 経由にした（`WebAssembly.instantiate` を包んで `WeakRef`、重い実行1回・`settled()`・ふつうの実行・GC、最初のメモリが消え新しいほうが残る）。直す前のコードで両方の版が「the memory of the replaced instance is freed」で失敗し、直した後に通った。`check-page-browser.mjs` も Chromium を `--js-flags=--expose-gc` で起こし、初期化スクリプトで同じ検査をした。`dist`・`dist-go` の `wasm.mjs` だけを元の `before` の版に戻すと、両方の版で「the memories of the first and the fresh instance」で失敗した（戻した後 `cmp` で `web/wasm.mjs` と同じことを確かめた）。ADR 0021・TODO・この報告の「Node で確認」を書き直した |
| 2 | 作り直しの時間が文書ごとに違う | 何度か測った範囲（TinyGo 版 中央値 2.6〜3.4 / 最大 4.6〜17.6 ms、標準 Go 版 2.5〜3.8 / 4.5〜12.6 ms）に ADR 0021 の表とこの報告の表をそろえ、文章では「中央値 3 ms 前後、最大 18 ms 程度」とした。「TinyGo 版 3〜5 ms」は消した。今回の `tools/check.sh` は TinyGo 版 2.76 / 9.81 ms、標準 Go 版 2.57 / 7.29 ms |
| 3 | TinyGo 版の「8 MiB」は入れ替えた瞬間の値 | TODO・ADR 0021・この報告の影響に「入れ替えた直後 8 MiB・次の呼び出しの後 16 MiB（開いた直後のページと同じ）」と書いた |
| 4 | owner-decisions の X-MEM の段落に D0021-4 がない | 足した |
| 5 | 関数が登録されないと `start()` が `await runtime` で止まりうる | 直した。待たずに投げる（`runtime` の失敗は握りつぶす）。先に試験: 何も登録しない `Go` の代わりと空の WASM で、`start()` が 1 秒以内にこの理由で失敗すること。`await runtime` に戻した `dist/wasm.mjs` で失敗することを確かめ、戻した |
| 6 | `check-cpp.sh`: 「no examples found」に届かない、コンパイル失敗でどの例か出ない | 直した。ゴールデンと例の両方で、一致しないパターンはループを抜けて「no … found」で終わる。ゴールデン・例のコンパイルと `rista cpp` の失敗にファイル名の行を足した。ゴールデン1つにした写しで確かめた: 例の fizzbuzz だけを落とす `CXX` で「examples/fizzbuzz.rist: generated C++ does not compile」・終了コード 1、例を外すと「no examples found」、ゴールデンを外すと「no C++ goldens found」、元に戻すと成功 |
| 7 | `meanRunMs` の説明は確かめられていない | 測って、説明が誤りだったことを確かめ、未確認の行を書き直した（下） |

## 未確認

- ふだんの（`--expose-gc` のない）ブラウザが古いメモリを回収する時期。Chromium 以外のブラウザ。
- 標準 Go 版の `go.run` が終わらないまま古い `Go` が残ることが、長く開いたページで問題にならないか（Node の GC では回収された）。
- 呼び出しが例外を投げた（trap した）インスタンスの作り直し（ADR 0021 の問い 3）。入れていない。
- ページのソースの大きさの上限（値はオーナーの判断。ADR 0021 の問い 4）。
- `check-wasm.mjs` の `meanRunMs`（TinyGo 版）は、作業前の 0.36〜0.41 ms に対して、1 回目の検証で 0.49 ms、レビューへの対応の後の検証で 0.39 ms だった。0.49 ms の理由は確かめていない（最初に書いた「作り直し待ちの 64 MiB のインスタンス」は誤り。測ると、その時点の TinyGo 版のインスタンスは 32 MiB で、閾値ちょうどなので作り直さない。標準 Go 版は 74 MiB で作り直し待ちのまま測っている）。レビュアーが HEAD と交互に 5 回ずつ測った値（0.30〜0.32 / 0.30〜0.35 ms）でも差は見えなかった。
- 共通知識 Vault は参照・更新していない（この環境にない）。

### レビューへの対応の後の検証（すべてこの順に、作業ツリーの最終の状態で）

| コマンド | 開始（UTC） | 結果 | 時間 |
|---|---|---|---|
| `gofmt -l .`（空であること） | 16:19:42 | 0（空） | 0 秒 |
| `go vet ./...` | 16:19:42 | 0 | 0 秒 |
| `go test -count=1 ./...` | 16:19:42 | 0 | 12 秒 |
| `go test -count=1 -tags ristadebug ./internal/...` | 16:19:54 | 0 | 13 秒 |
| `sh tools/check.sh`（ブラウザの確認を両方の版で実行） | 16:20:07 | 0 | 89 秒 |
| `CXX=g++ sh scripts/check-cpp.sh` | 16:21:36 | 0（ゴールデン 79、例 10） | 82 秒 |
| `CXX=clang++ sh scripts/check-cpp.sh` | 16:22:58 | 0（ゴールデン 79、例 10） | 76 秒 |
| `CGO_ENABLED=1 go test -count=1 -race ./...` | 16:24:14 | 0 | 55 秒 |

- `dist/rista.wasm: 432821 bytes (TinyGo 0.45.0, go1.27.4)`（変わらず）。回収の検査は両方の版で `freed: true`、ブラウザの `recycledBytes` は 8,388,608（TinyGo）・3,211,264（Go）。
- 検証の後に変えたのは文書（ADR 0021 の表の標準 Go 版の範囲、この報告）だけ。

## 次回の最初の作業

- オーナーの判断（D0021-1〜4）を確認する。問い 3 が「作り直す」なら `web/recycle.mjs` の `after` に例外の有無を渡す。
- 最初のコマンド: `node scripts/check-page.mjs && sh scripts/build-wasm.sh && node scripts/check-wasm.mjs tinygo`
