package lexicon_test

import (
	"os"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/lexicon/packdata"
)

// TestTablesUpToDate regenerates zz_tables.go from packs/*.tsv in memory
// and compares it with the file, so that the program never drifts from the
// reviewed data. Run go generate ./internal/lexicon after editing the data.
func TestTablesUpToDate(t *testing.T) {
	packs, err := packdata.Load("../../packs")
	if err != nil {
		t.Fatal(err)
	}
	want, err := packdata.Generate(packs)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("zz_tables.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Error("zz_tables.go differs from packs/*.tsv; run go generate ./internal/lexicon")
	}
}

// TestSpellingRules runs the collision and quality checks of ADR 0016
// (決定 7) on the generated tables themselves.
func TestSpellingRules(t *testing.T) {
	if err := packdata.CheckSpellings(lexicon.All()); err != nil {
		t.Error(err)
	}
}
