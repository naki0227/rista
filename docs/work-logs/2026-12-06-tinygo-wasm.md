# TinyGo 版 WASM のビルドと動作比較

実測開始は 2026-12-06 17:41:29 JST。workshop の Linux amd64、Go 1.27.4、TinyGo 0.45.0（LLVM 22.1.4）、Node.js 24.23.0 を使用した。

標準 Go と TinyGo の配信サイズを比較できるよう、同じ `./cmd/rista-wasm` をビルドする経路を追加した。解析・評価・十進文字列化とブラウザ側の起動処理は両版で共通。両ツールチェーンのランタイムを混在させないように、各出力先に対応する `wasm_exec.js` を同梱する。引数なしのビルドは従来の `dist/` を使い、`tinygo` を指定すると `dist-tinygo/` を使う。

| ビルド | WASM の非圧縮サイズ | Node.js 検証 |
|---|---:|---|
| 標準 Go | 3,096,207 bytes | 成功 |
| TinyGo `-target wasm` | 1,725,310 bytes | 成功 |
| TinyGo `-target wasm -opt z` | 1,725,310 bytes | 成功 |
| TinyGo `-target wasm -no-debug` | 360,786 bytes | 成功 |
| TinyGo `-target wasm -opt z -no-debug`（採用） | 360,786 bytes | 成功 |

TinyGo ではサイズ優先の最適化を明示し、デバッグ情報を省いて配信する。調査時は `-no-debug` 単独でも同じサイズだった。WASM 内のデバッグ情報が必要な調査では同フラグを外して再ビルドできる。TinyGo 版は別ツールチェーンを必要とするため、今後ツールチェーンや利用する標準ライブラリが変わるときは両版を再検証する。

各ビルドを別々の Node.js プロセスで実行した。正常出力 `4`、空入力・不正な末尾・左右の範囲外整数の診断文、表現可能な境界値 `9223372036854775807` と `-9223372036854775807` の文字列、正常入力の1,000回の連続評価で同じ結果を確認した。起動時間は検証スクリプトが Blob URL で計測する。公開 URL の HTTP 転送やブラウザ上の起動時間は次段で測る。

## 検証と引き継ぎ

- workshop で `gofmt -l cmd internal` の空出力、`go vet ./...`、`go test ./...`（C++ ゴールデンを含む）、`go build ./...`、`GOOS=js GOARCH=wasm go vet ./...`、シェルと JavaScript の構文チェックを確認した。手元の Go 1.23.12 と Node.js 22.23.5 でも引数なしのビルドと検証が成功した。
- workshop には GCC と C++ コンパイラがなかったため race テストと生成 C++ のコンパイル・実行は未実施。CI ワークフローは未整備で、追加は別作業。Private Vault は作業ディレクトリ外のため参照・更新ともに未実施。
- 次段は README の TinyGo 版の手順から再開する。`sh scripts/build-wasm.sh tinygo` と `node scripts/check-wasm.mjs tinygo` を実行し、`dist-tinygo/` を別 URL に配信する。公開後のブラウザ動作と転送量・TTFB・キャッシュ・起動時間の比較は次段の担当範囲。
- この段の変更を取り消す場合は、この差分を含むコミットを revert する。
