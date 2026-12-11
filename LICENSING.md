# Licensing

The owner chose the licenses on 2026-12-11 ([D0019-1](docs/owner-decisions.md)).

| What | License | File |
|---|---|---|
| Code: Go, JavaScript, HTML, CSS, shell and other build files, tests and their data, examples (`examples/`), and everything not listed below | MIT | [LICENSE](LICENSE) |
| Documentation and specification: all Markdown files, such as `README.md`, `CONTRIBUTING.md`, this file, `docs/` and `specification/` | CC BY 4.0 | [LICENSE-docs](LICENSE-docs) |
| Language pack data and dictionaries: `packs/*.tsv`, and the same data where it is generated or served (`internal/lexicon/zz_tables.go`, the page's `packs/<id>.json`) | CC BY 4.0 | [LICENSE-docs](LICENSE-docs) |

Attribution for CC BY 4.0: "Rista contributors, https://github.com/naki0227/rista", with the license name and a note of any changes.

## Material from others

These are not licensed by this project. Their own terms apply, and the attribution they require stays with them.

- The runic examples in `packs/younger.tsv` come from the Scandinavian Runic-text Database (Samnordisk runtextdatabas, http://www.nordiska.uu.se/forskn/samnord.htm). Its pages name the "Open Database License" and the "Database Contents License". Re-use must name the database and link to it on each occasion; the file header does that ([ADR 0016, stage 4](docs/adr/0016-stage4-spelling.md)).
- Quotations of other works in the documentation (sources cited in the ADRs) stay under their authors' terms; they are quoted for research.

## Contributions

No separate contributor agreement is set up. Contributions are offered under the same license as the files they change, as GitHub's terms of service describe for public repositories (inbound = outbound).

The copyright line "The Rista contributors" in [LICENSE](LICENSE) is a placeholder the owner may change.
