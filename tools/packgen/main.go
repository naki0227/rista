// Command packgen checks the language-pack data in packs/*.tsv and writes
// the spelling tables of internal/lexicon from it (ADR 0016). It runs on
// the host through go generate:
//
//	go generate ./internal/lexicon
//
// The test TestTablesUpToDate in internal/lexicon fails when the
// generated file and the data differ.
//
// With -dict DIR it writes the dictionary of the page instead, one
// DIR/<id>.json per pack with every column of the data (ADR 0016, 決定 8).
// scripts/build-wasm.sh runs it into dist/packs; the files are not
// checked in, and nothing of them goes into the WASM.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/naki0227/rista/internal/lexicon/packdata"
)

func main() {
	data := flag.String("data", "packs", "directory of packs.tsv and the pack files")
	out := flag.String("out", "zz_tables.go", "file to write")
	dict := flag.String("dict", "", "directory to write the dictionaries <id>.json to, instead of -out")
	flag.Parse()
	packs, err := packdata.Load(*data)
	if err == nil {
		if *dict != "" {
			err = writeDictionaries(*dict, packs)
		} else {
			var src []byte
			if src, err = packdata.Generate(packs); err == nil {
				err = os.WriteFile(*out, src, 0o644)
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "packgen:", err)
		os.Exit(1)
	}
}

func writeDictionaries(dir string, packs []packdata.Pack) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, p := range packs {
		src, err := packdata.Dictionary(p)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, p.ID+".json"), src, 0o644); err != nil {
			return err
		}
	}
	return nil
}
