# Contributing to Rista

Rista is in the design stage. Contributions should help test the language's semantics, historical evidence, spatial notation, or tooling without treating draft specifications as final.

## Workflow
- Read [development rules](AGENTS.md), [roadmap](docs/roadmap.md), [Todo](TODO.md), and the relevant specifications.
- Discuss substantial language, compatibility, dependency, or architecture changes before implementation; record decisions in an ADR.
- Start from the current main branch. Use a focused branch and pull request. Include motivation, alternatives, scope, tests, risks and rollback.
- Keep changes small and testable; add regression tests for bugs and examples for language changes.
- Cite historical and technical sources, and identify attested, reconstructed and invented forms.
- Do not copy upstream code or assets until licensing and notices have been reviewed. The project's own license is not yet finalized.
- Compiler and editor commands are not implemented yet. CI runs `sh tools/check.sh`, the race test and `sh scripts/check-cpp.sh` on every pull request; run them locally before opening one.
- Private maintainer notes are optional and not needed to participate; all normative specifications must be public here.
