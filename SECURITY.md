# Security policy

Rista is an early prototype. **Nothing has been released**: there are no tagged releases and no supported versions yet. Where security fixes go, and who handles reports, are not decided either (ADR 0019, owner question 3). The release and compatibility policy in [ADR 0019](docs/adr/0019-release-and-compatibility.md) is partly decided: how releases will be made and which platforms are supported are, the scope of compatibility and the first version are not.

## Reporting a vulnerability

Please do not open a public issue for a vulnerability.

The intended channel is GitHub's private vulnerability reporting ("Report a vulnerability" on the repository's Security tab). **Whether it is enabled, and who else can be contacted, are decisions of the repository owner that have not been made yet** (ADR 0019, owner questions). Until the owner decides, if the Security tab offers no way to report privately, the suggested fallback (a proposal, not a decided policy) is a public issue that says only that you have a security report and asks for a private channel, without any details.

There are no promised response times, and how reports are handled is not decided yet (ADR 0019, owner question 3).

Please include the Rista commit (`rista version` prints it for a binary built with `go build` inside a git checkout; `go run`, `-buildvcs=false`, a source archive and `go install` print `revision: unknown`, so give the commit hash by hand), how you built or opened it, a minimal program or input, and what you expected.

## Scope

In scope:

- **The WASM page** (`cmd/rista-wasm`, `web/`, built into `dist/` or `dist-go/`). It compiles and runs Rista programs that anyone can paste, in the visitor's browser tab. A Rista program must not be able to escape the interpreter, run JavaScript, read or change the page outside its output area, or keep the tab busy without end. The interpreter stops programs at fixed limits (iterations, calls, output, stack, string characters, elements of arrays and collections (Heap, Set, Map); [ADR 0005](docs/adr/0005-execution-limits.md), [ADR 0011](docs/adr/0011-stack-machine.md)), and the TinyGo build paces its garbage collector so that programs within the limits finish ([ADR 0014](docs/adr/0014-collector-pacing.md); a proposal awaiting the owner, with open questions about TinyGo internals and what happens once the heap reaches its maximum). WASM memory that a run grows is not returned until the page is reloaded, so after a heavy run the tab keeps using that memory. A program within the limits that hangs the tab, crashes the WASM or makes the page show program text as HTML is a bug worth reporting. The page runs WASM on the main thread and does not bound the size of the source yet (TODO.md), so a very large paste can make the tab slow.
- **The CLI interpreter** (`rista run`, `check`, `fmt`, `cpp`, `packs`, `version`). It reads at most 1 MiB of source and 64 MiB of standard input and runs with the same limits. Memory exhaustion or a crash of the CLI on a hostile `.rist` file is in scope.
- **Language packs and dictionaries**: `packs/*.tsv`, the JSON files that `tools/packgen` writes into `dist/packs/`, and how the page shows them (for example, a dictionary entry that becomes markup or a link to something that is not `https`).
- **Generated C++ as text**: the generator must escape strings and names so that a Rista program cannot inject C++ code that differs from its meaning.

Not sandboxed, by design:

- **Running generated C++.** `rista cpp` prints a native C++20 program. Compiling and running it is the same as running any native program you compile: it has the permissions of the user who runs it, and it has none of the interpreter's limits ([ADR 0005](docs/adr/0005-execution-limits.md)): an endless loop does not stop and deep recursion can overflow the stack. Run untrusted programs in the interpreter or in your own sandbox. That the generated program checks overflow, bounds and division by zero is tested, but it is not a security boundary.

Facts that limit the attack surface:

- Rista programs have no network access, no file access and no way to run other programs. Their only input is standard input (`readInt`, `readString`, `readLine`, `readFloat`) and their only output is standard output.
- The page loads its own files only (WASM, scripts, styles and dictionaries from the same directory). It does not send programs anywhere.

Out of scope: the hosting of the public demo domains listed in the README (the hosting provider's own infrastructure), denial of service by sending a large number of requests to them, and problems in Go, TinyGo, Node.js, browsers or C++ compilers themselves (please report those upstream; tell us if Rista should work around one).
