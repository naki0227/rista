# 作業報告: 深い再帰と ulimit の注意（G-5）

- 日時: 2026-12-09T02:15Z（作業環境の `date -u`）
- 目的: docs/atcoder-gaps.md の G-5 の提案（手元で生成 C++ を試すときの `ulimit -s` の注意）を、オーナーの判断なしでできる文書だけ片づける。
- 変更: examples/atcoder/README.md に節を足し、atcoder-gaps.md の G-5 の提案を「書いた」に直した。言語・インタプリタ・生成 C++・テストは変えていない。
- 計測: 一直線の木 2×10^5 頂点の再帰 DFS（atcoder-audit の `dfs_rec` と同じ関数）を `rista cpp` して g++ 13.3 `-O2` でビルド。`ulimit -s` 8192・16384 KB で Segmentation fault、32768・49152・65536・131072 KB で正しい答え 199999。同じプログラムを `rista run` すると `stack limit exceeded`。
- 未確認: clang・macOS・Windows での1段の大きさ、提出先のジャッジのスタックの大きさ。
- CI: 文書だけ。
- 次回の最初のファイル/コマンド: なし（G-5 の残りは ADR 0005 の見直し条件）。
