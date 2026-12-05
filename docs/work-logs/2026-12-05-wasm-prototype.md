# 最小コンパイラの WASM 配信準備と実測

実測開始は 2026-12-05 14:22:17 JST。

ADR 0002 の試作を静的ページで動かす。WASM は既存の `Parse` と `Evaluate` を呼び出し、整数の精度を保つため結果を Go 側で十進文字列に変換する。標準 Go でビルドし、同じツールチェーンの `wasm_exec.js` を同梱する。外部の実行時依存は追加していない。TinyGo や Rust は ADR 0002 の条件で見直す。

ビルド先は `dist/`、Worker 名は `rista-wasm-prototype`。配信手順は [Cloudflare CLI 公式手順](https://developers.cloudflare.com/cf/projects/#deploy-a-static-assets-directory) に従う。

## オフライン実測

Go 1.23.12、Node.js 22.23.5、Linux amd64（WSL2）。標準ビルドの WASM は **2,999,249 bytes**。別々の Node.js プロセスで `node scripts/check-wasm.mjs` を5回実行した。起動時間は読み込み済みの WASM を Blob URL から取得し始めてから Go の評価関数が利用可能になるまで。初回実行は JavaScript から入力を渡し、解析・評価・文字列化した結果を受け取るまで。継続実行は正常・異常入力の検証後に同じ正常入力を1,000回評価した平均で、ループの時間を含む。ディスク読み込み、HTTP 転送、HTML・JavaScript の取得、DOM 描画は計測対象外。

| 項目 | 中央値 | 最小–最大 |
|---|---:|---:|
| WASM 取得開始から実行可能まで | 64.69 ms | 63.20–83.02 ms |
| 初回実行 | 4.400 ms | 4.092–4.466 ms |
| 継続実行（1,000回の平均） | 0.0466 ms | 0.0400–0.0514 ms |

全回で `print(7 - 3)` の出力 `4`、空入力・不正な末尾・範囲外整数の診断、負の境界値の精度を確認した。

## 検証と引き継ぎ

- Go の整形確認、ホスト向け vet・test（C++ ゴールデンを含む）・build、`GOOS=js GOARCH=wasm` での vet・build、静的配信用ビルド、シェルと JavaScript の構文チェック、Node.js での WASM 実行は成功。
- `CGO_ENABLED=1 go test -race ./...` は GCC 不在でビルド失敗。C++ 処理系も見つからず、生成 C++ のコンパイル・実行は未確認。CI はオーナー担当。
- ブラウザの実行ファイルは見つからず、ローカル HTTP サーバーもソケット作成時に権限エラー。ブラウザ実行、`cf` の動作（CLI 未導入）、Cloudflare への認証・配信、公開 URL の実測は未確認。
- Private Vault は作業ディレクトリ外なので参照・更新していない。変更を取り消す場合はこの段のコミットを revert する。
- 次回は README を開き、`sh scripts/build-wasm.sh` と `node scripts/check-wasm.mjs` から再開する。オーナー環境で `cf auth login` と `cf deploy ./dist` を実行し、公開 URL を README の手順で確認する。
