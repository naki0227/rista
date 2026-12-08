// Command packgen checks the language-pack data in packs/*.tsv and writes
// the spelling tables of internal/lexicon from it (ADR 0016). It runs on
// the host through go generate:
//
//	go generate ./internal/lexicon
//
// The test TestTablesUpToDate in internal/lexicon fails when the
// generated file and the data differ.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/naki0227/rista/internal/lexicon/packdata"
)

func main() {
	data := flag.String("data", "packs", "directory of packs.tsv and the pack files")
	out := flag.String("out", "zz_tables.go", "file to write")
	flag.Parse()
	packs, err := packdata.Load(*data)
	if err == nil {
		var src []byte
		if src, err = packdata.Generate(packs); err == nil {
			err = os.WriteFile(*out, src, 0o644)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "packgen:", err)
		os.Exit(1)
	}
}
