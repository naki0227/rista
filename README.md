# Rista

A spatial programming language inspired by historical runes.

Rista derives its name from Old Norse *rísta* (to carve or incise). Source files use the **`.rist`** extension.

Rista aims to make magic circles executable programs, combining historical writing systems with programming education. Elder Futhark is the primary script; Younger Futhark is planned as an alternative. The language targets static typing, object-oriented programming and C++ code generation.

**Status: early design. No compiler or editor is implemented yet.**

## 開発方針
- [開発エージェント共通規約](AGENTS.md)
- [コントリビューションガイド](CONTRIBUTING.md)
- [開発ロードマップ](docs/roadmap.md)

## 設計資料
- [背景・先行研究・命名](docs/research-and-background.md)
- [初期言語仕様](specification/language-spec.md)
- [字句規則草案](specification/lexical.regex)
- [線形構文の検証用草案](specification/syntax.ebnf)
- [空間文法・レイアウト](specification/spatial-grammar.md)
- [歴史語彙・数詞・記号](specification/language-packs.md)
- [型・実行・デバッグ](specification/runtime.md)
- [ADR候補](docs/adr/0001-frontend-semantics.md)
- [Todo](TODO.md)
- [作業報告](docs/work-logs/2026-12-05-design-capture.md)

実装言語・既存コードの再利用・ライセンスは未決定。CLIコマンド例は将来の構想であり、実行可能な機能ではない。
