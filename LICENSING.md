# Licensing

The owner chose the licenses on 2026-12-11 ([D0019-1](docs/owner-decisions.md)).

| What | License | File |
|---|---|---|
| Code: Go, JavaScript, HTML, CSS, shell and other build files, tests and their data, examples (`examples/`), and everything not listed below | MIT | [LICENSE](LICENSE) |
| Documentation and specification: all Markdown files, such as `README.md`, `CONTRIBUTING.md`, this file, `docs/` and `specification/` | CC BY 4.0 | [LICENSE-docs](LICENSE-docs) |
| Language pack data and dictionaries: `packs/*.tsv`, and the same data where it is generated or served (`internal/lexicon/zz_tables.go`, the page's `packs/<id>.json`) | CC BY 4.0 | [LICENSE-docs](LICENSE-docs) |

Attribution for CC BY 4.0: "naki0227 and the Rista contributors, https://github.com/naki0227/rista", with the license name and a note of any changes.

## Material from others

These are not licensed by this project. Their own terms apply, and the attribution they require stays with them.

- The runic examples in `packs/younger.tsv` (the inscription references in its `note` column) come from the Scandinavian Runic-text Database (Samnordisk runtextdatabas, http://www.nordiska.uu.se/forskn/samnord.htm), read through https://rundata.info/. Its English page (https://www.runforum.nordiska.uu.se/en/srd/, read 2026-12-11) puts the database under the Open Database License 1.0 and its contents under the Database Contents License 1.0, and adds:
  - "When quoting or re-using information from the Scandinavian Runic-text Database, you are required to refer to the database by naming it and linking to its web site (http://www.nordiska.uu.se/forskn/samnord.htm) on each occasion, including (but not limited to) every time information from the database is exposed in your application, web site or publication." The file header names and links it, and so does the page's 辞書 panel, which serves that file's data.
  - "You are free to use the database or a modified version of it in your own applications, but if you do so you must report your work to Uppsala runforum." Whether quoting a few inscriptions counts as such use is not stated. Reporting is an outside contact that only the owner can make: it is the owner's question D0019-8 ([owner decisions](docs/owner-decisions.md)). Until it is answered, it has not been done.
  - Modified versions of the database may not use its name and must say they are based on it. Rista does not distribute a modified version of the database; it quotes inscriptions.
- Quotations of other works in the documentation (sources cited in the ADRs) stay under their authors' terms; they are quoted for research.

## Contributions

No separate contributor agreement is set up. Contributions are offered under the same license as the files they change, as GitHub's terms of service describe for public repositories (inbound = outbound).

The copyright line in [LICENSE](LICENSE) is "naki0227 and the Rista contributors" (owner's answer, 2026-12-14). Contributors keep the copyright of their own changes and license them under the same terms.
