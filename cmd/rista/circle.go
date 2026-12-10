package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/naki0227/rista/internal/circlefile"
	"github.com/naki0227/rista/internal/compiler"
	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

// isCircle reports whether path names a magic-circle file (ADR 0017, 段階 4).
func isCircle(path string) bool { return strings.HasSuffix(path, circlefile.Extension) }

// runCircle runs, checks, formats or compiles a magic-circle file. The file names its pack; a -pack
// that differs is a usage error (ADR 0017 Q2, answered 2026-12-10), exit status 2. A file that does
// not open, or a drawing that does not lower, is an error of the program, exit status 1.
func runCircle(c command, stdin io.Reader, stdout, stderr io.Writer) int {
	f, err := openCircle(c.path)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", c.path, err)
		return 1
	}
	if c.packSet && c.pack.ID != f.Pack {
		fmt.Fprintf(stderr, "rista: %s is written in pack %s, but -pack is %s; leave -pack out or give -pack %s\n", c.path, f.Pack, c.pack.ID, f.Pack)
		return 2
	}
	if c.name == "fmt" && !c.linear {
		var b bytes.Buffer
		if err := circlefile.Encode(&b, f); err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", c.path, err)
			return 1
		}
		stdout.Write(b.Bytes())
		return 0
	}
	pk, _ := lexicon.Get(f.Pack) // Decode refuses unknown packs
	prog, err := spatial.LowerDiagramIn(f.Diagram, pk)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", c.path, err)
		return 1
	}
	if c.name == "fmt" {
		fmt.Fprint(stdout, syntax.FormatIn(prog, pk))
		return 0
	}
	program, err := compiler.CompileAST(prog)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", c.path, err)
		return 1
	}
	c.pack = pk
	return execute(c, program, c.path+": ", stdin, stdout, stderr)
}

func openCircle(path string) (circlefile.File, error) {
	file, err := os.Open(path)
	if err != nil {
		return circlefile.File{}, err
	}
	defer file.Close()
	return circlefile.Decode(file)
}
