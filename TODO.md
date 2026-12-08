# Todo

| 状態 | 作業 | 完了条件 |
|---|---|---|
| 完了 | 構想・議論の要約 | 確定/候補/未決定を分離 |
| 完了 | 初期調査の資料化 | 出典と調査限界を記録 |
| 完了 | 名称・実作業リポジトリ確定 | Rista、.rist、naki0227/rista |
| 完了 | 既存構成確認 | 空リポジトリ、既存コード・CIなし |
| 完了 | 開発方針・ロードマップ・エージェント規約 | AGENTS/CLAUDE/CONTRIBUTING/roadmap |
| 未着手 | メンテナー用共通bootstrapの導入・検証 | 認証環境で公式インストーラー、hook/skill、安全な公開設定の確認 |
| 要確認 | 既存言語の再利用範囲・ライセンス | Grimoire等のコード・テスト・CI・著作権を確認し、Forkと新規実装を比較 |
| 一部完了 | 実装言語・ビルド方式の決定 | 試作は Go（ADR 0002）、WASM は TinyGo（ADR 0003）。全体の正式決定は未了 |
| 完了 | CI整備 | GitHub Actions に `tools/check.sh`（gofmt/vet/test/build・TinyGo と標準 Go の WASM 一致）、race、生成 C++ のコンパイル実行を追加。Actions で初回から成功（naki0227/rista#5）。main の必須チェック設定は管理者の操作が必要で未設定（[CI 作業報告](docs/work-logs/2026-12-07-ci.md)） |
| 未着手 | 文字・語彙・数詞の調査 | 原義、時代、出典、確定状態、衝突検査 |
| 一部完了 | 空間文法とレイアウトの縦切り | 円1つの魔法陣データを共通 AST に下ろし、線形と同値・回転/拡大/平行移動で不変・曖昧な配置はエラー。ページで SVG 表示と実行が可能（[作業報告](docs/work-logs/2026-12-07-spatial-circle.md)）。入れ子の円をブロックとして読む暫定規則を実装（[spatial-grammar.md](specification/spatial-grammar.md) の Phase 2 節、[作業報告](docs/work-logs/2026-12-07-spatial-nested.md)）。関数は中心に署名を書いた円。ページはコードから魔法陣を自動で描き、クリックで拡大できる（[作業報告](docs/work-logs/2026-12-07-circle-ui.md)）。反復の経路・三角形などの図形・保存形式は未着手 |
| 一部完了 | Lexer・Parser・型検査 | Phase 1 の線形の縦切り（Int/Bool、変数、+ -、比較、論理、print、位置つき診断、型検査）を実装。仕様は [phase1.md](specification/phase1.md)。Phase 2a でブロック・IF/ELSE・FOR・BREAK/CONTINUE・スコープを追加（[phase2.md](specification/phase2.md)、[作業報告](docs/work-logs/2026-12-07-phase2-control-flow.md)）。`* / %`（ADR 0004 の推奨どおり）と例 `examples/factorial.rist`・`fizzbuzz.rist` を追加。関数（`FUNC`・`RETURN`・再帰、例 `examples/recursion.rist`）を追加。文字列 `String`（`᚛…᚜`、連結・`len`、[ADR 0006](docs/adr/0006-strings.md)）で Hello world と文字の FizzBuzz（`examples/hello.rist`・`fizzbuzz.rist`、[作業報告](docs/work-logs/2026-12-07-strings.md)） |
| 一部完了 | C++コード生成 | Phase 1 の範囲で検査付き生成、ゴールデン6件と乱択差分テストで Go インタプリタと一致。[作業報告](docs/work-logs/2026-12-07-phase1-linear.md) |
| 進行中 | AtCoder の問題を解けるようにする | オーナーの依頼（2026-12-07）。順に: 標準入力 `readInt`・`readString`・`readLine`（済み、[ADR 0007](docs/adr/0007-standard-input.md)、[作業報告](docs/work-logs/2026-12-07-standard-input.md)）→ 配列（済み、参照の意味・`copy`・`fill`・境界検査・2次元、[ADR 0008](docs/adr/0008-arrays.md)、[作業報告](docs/work-logs/2026-12-07-arrays.md)）→ Float（済み、`toFloat`・`toInt`・`sqrt`・`readFloat`、無限大・NaN は実行時エラー、[ADR 0009](docs/adr/0009-float.md)、[作業報告](docs/work-logs/2026-12-07-float.md)）→ 組み込み関数とビット演算子（済み、`min`・`max`・`abs`・`sort`・改行しない `write`、演算子 `&` `|` `^` `~` `<<` `>>`、[ADR 0010](docs/adr/0010-builtin-functions.md)、[作業報告](docs/work-logs/2026-12-07-builtins.md)）→ 文字列の添字と関数（済み、`s[i]`・順序の比較・`slice`・`chars`・`join`・`ord`・`chr`・`toString`・`toFixed`・`toInt(s)`・`toFloat(s)`・`reverse`、[ADR 0012](docs/adr/0012-string-operations.md)、[作業報告](docs/work-logs/2026-12-07-strings-index.md)）→ map/set・優先度つきキュー・構造体。生成 C++ をそのまま提出できること。残り: `s = s + c` のくり返しで長い文字列を作ると、インタプリタでは約 5,800 文字で文字列の上限に届く（生成 C++ は `+=` で速い。インタプリタでは配列に `push` して `join` する） |
| 完了 | 関数の呼び出し回数の上限 | `FOR` を使わない再帰（`f(n - 1) + f(n - 1)`）と `sort` の繰り返しが止まらない穴をふさいだ。呼び出し 1,000,000 回で止まる（[ADR 0005](docs/adr/0005-execution-limits.md) の追記、[作業報告](docs/work-logs/2026-12-07-call-limit.md)）。長い文字列どうしの `==` の繰り返しは次の PR で数える |
| 完了（上限の値は確認待ち） | インタプリタを自前のスタックで動く機械にする | 構文木を再帰でたどる実行をやめ、命令の列に直して自前のスタックで実行する（[ADR 0011](docs/adr/0011-stack-machine.md)、[作業報告](docs/work-logs/2026-12-07-vm.md)）。これまでは、ブラウザが関数を最適化した後、深さの上限の内側の再帰でもページが落ちることがあった。再帰は数十万段まで動き、実行は TinyGo 版で約 10 倍速い。「評価の深さの上限 1,200」は「スタックの上限 1,000,000 個」に置き換えた（提案。オーナーの確認待ち）。残り: 終わらない再帰の後に WASM のメモリが増えたまま残る（ADR 0013 で 64 MB から 32 MB に減った。ページ側で WASM を作り直す）、TinyGo が呼び出しごとに確保する goroutine のスタック（2 MB）を小さくする、反復回数・呼び出し回数の上限を上げるかどうか。長い文字列を持ち回る深い再帰の遅さは ADR 0013 で直した |
| 完了（判断2つは確認待ち） | GC が極端に遅くなる形をなくす | TinyGo 版で、上限の内側のプログラムが何十秒も終わらないことがあった。原因は3つあった。(1) TinyGo の GC は、大きなデータを指す参照1つごとに、データの大きさに比例する時間を使う。1 MB の文字列を 100 万個並べた配列を持つプログラムが約 100 秒、入力から読んだ 20 万語を配列に持つプログラムが 15〜18 秒かかっていた。文字列の値を小さな箱で持ち、入力から読んだ文字列をコピーする形にした（0.17 秒と 0.21 秒）。(2) 同じ理由で、大きいソースが遅かった（1.8 MB で 15 秒）。構文木の名前と数を、ソースからコピーして持つ形にした（0.8〜0.9 秒）。(3) 空きが細切れになると、GC が割り当てのたびに走り、ヒープは広がらなかった（文字列を 30 万個持って短い配列を 2,000 個作るプログラムが 31〜39 秒。(1)・(2) だけを直してペーサーがない状態では、別のプログラムが6分〜7分半かかった）。GC が続けて早く来たらヒープを倍にする仕組みを足した（0.3〜0.5 秒）。GC は TinyGo の既定のまま、配信サイズは +1,897 バイト（[ADR 0013](docs/adr/0013-string-values.md)、[ADR 0014](docs/adr/0014-collector-pacing.md)、[作業報告](docs/work-logs/2026-12-07-string-box.md)）。Boehm GC への切り替えは、測って見送った。引き換えに、文字列を作る処理と、入力を語で読む処理は遅くなった（連結 100 万回が 123 → 174 ms、180 万語を読むプログラムが 0.16 → 0.56 秒）。メモリも、入力の語を持つプログラムで 32 MB から 64〜128 MB に増える。オーナーの確認待ち: TinyGo の実行時の公開されていない関数を使うこと、ヒープが 256 MB に達した後の扱い（ADR 0014）。残り: TinyGo 本体への報告、ページのソースの大きさの上限、ページ側で WASM を作り直す |
| 未着手 | クラス・配列 | オブジェクトモデルと配列境界、固定レイアウト |
| 未着手 | エディタ・formatter | 手書き補助、入力、Undo、意味保存テスト |
| 未着手 | 認識とデバッグ | 誤認識修正、ID対応、ステップ表示 |
| 保留 | 結合ルーン・新フサルク正式対応 | 規則・史料・衝突検査・学習段階を確定 |
| 完了 | 最小 Go コンパイラの WASM 配信準備とオフライン実測 | 静的ページをビルドし、Node.js で出力・診断・整数境界・起動と実行時間を確認 |
| 一部完了 | 標準 Go 版の Cloudflare 配信と公開計測 | 既存の公開 URL で WASM の転送量・TTFB・CDN キャッシュを確認済み。ブラウザでの出力・診断・起動時間と公開 WASM の展開後サイズは未確認 |
| 完了 | TinyGo 版 WASM のビルドとオフライン比較 | 標準 Go 版と同じ入力を個別プロセスで検証し、TinyGo の配信用ファイルを `dist-tinygo/` に出力 |
| 一部完了 | TinyGo 版の配信と公開 URL の比較 | 2026-12-06 に別 Worker へ配信し、両版を同条件で計測。結果と残項目は [公開比較の作業報告](docs/work-logs/2026-12-06-public-wasm-comparison.md) を参照 |
| 一部完了 | TinyGo の既定化と本命ドメイン切り替え | 両版の一致検査・公開・HTTP 計測を完了。公開ページ本文の版名・リンクとブラウザ操作・起動実測は [切り替えの作業報告](docs/work-logs/2026-12-06-tinygo-default.md) から再開 |
| 完了 | 試作 CLI | `rista run/check/fmt/cpp`（線形の `.rist`）。例は `examples/` |
| 完了 | Phase 1 最小の縦切り（ロードマップの完了条件） | 線形と円1つの魔法陣が同じ AST・同じ結果になる、型エラーを検出、生成 C++ を GCC/Clang でコンパイル・実行し Go と一致。[完了報告](docs/work-logs/2026-12-07-phase1-complete.md) |
| 進行中 | 公開ドメインへの再配信 | 2026-12-07 に TinyGo を `rista-wasm`、標準 Go を `rista-wasm-go` へ配信し HTTP 計測済み。最新 main（`2887ae4` 取り込み後）からの再ビルド・再配信を Version ID（TinyGo `9edee3e3`、標準 Go `14240774`）付きで 3回目報告に記録した。履歴上 `2887ae4` は含まれる。比較対象を `530fa4c` にすると、`2887ae4` との間に `internal/check/check.go` と `internal/intops/intops.go` のコメント変更がある（`3c817e5` までは文書のみ）。デプロイ時点の HEAD は未確認で、デプロイ出力の「No updated asset files to upload」は観測事実にとどまり、手元ビルドと公開先の独立した比較（ハッシュなど）は未確認。公開先のブラウザ確認（相互リンク・初期ソース・円1個の魔法陣が `4`/`true`、末尾 `;` の不正入力が両版で `4:11` 位置付き診断、コンソールエラーなし）は 2026-12-07 に済み。自作の入れ子ソース（FOR の中に IF/ELSE、円 4 個・文 9 個）を両公開先に入力し、▶ 実行と ▶ 魔法陣から実行の両方が `1 3 5 12`、「条件と繰り返し」が `1 4 16 25`、「関数と再帰」が `3628800 21` で両版一致、コンソールエラーなし（2026-12-07、時刻は取得できず。詳細は 3回目報告「自作の入れ子ソースでの確認」）。今回依頼された公開先の実行確認（自作入れ子ソースの線形実行・魔法陣実行）は両版で済み。残課題（依頼の完了条件ではない）: FizzBuzz の例と JSON 直接編集の `#sample-nested` の公開先実行。未確認: 手元ビルドとの独立比較、デプロイ時点の HEAD（[再配信報告](docs/work-logs/2026-12-07-redeploy.md)、[2回目](docs/work-logs/2026-12-07-redeploy-2.md)、[3回目](docs/work-logs/2026-12-07-redeploy-3.md)） |
| 要オーナー操作 | main の必須チェック設定 | リポジトリ管理者の設定が必要。手順は Phase 1 完了報告を参照 |
