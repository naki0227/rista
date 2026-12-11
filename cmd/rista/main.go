// Command rista runs, checks, formats and compiles linear Rista programs.
//
//	rista run   [-pack ID] FILE  run with the interpreter; standard input is
//	                             the program's input (ADR 0007) unless FILE
//	                             is "-"
//	rista check [-pack ID] FILE  parse and type-check only
//	rista fmt   [-pack ID] FILE  print the canonical formatting
//	rista fmt   [-pack ID] -to ID FILE
//	                             print the program in another language pack
//	rista cpp   [-pack ID] FILE  print the generated C++20 program
//	rista packs                  list the language packs (ADR 0016)
//	rista version                print the module version, the VCS
//	                             revision and the Go version of the build
//
// -pack names the language pack FILE is written in; the default is latin,
// the English reserved words. FILE may be "-" for standard input.
// Diagnostics go to standard error; the exit status is 1 for compile or
// runtime errors and 2 for usage errors, an unknown pack among them.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/naki0227/rista/internal/compiler"
	"github.com/naki0227/rista/internal/syntax"
)

// maxSource bounds the source read into memory.
const maxSource = 1 << 20

// maxInput bounds the program's standard input read into memory. AtCoder
// inputs are a few MiB at most.
const maxInput = 64 << 20

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	c, ok := parseArgs(args, stderr)
	if !ok {
		return 2
	}
	switch c.name {
	case "packs":
		listPacks(stdout)
		return 0
	case "version":
		writeVersion(stdout)
		return 0
	}
	path := c.path

	src, err := readSource(path, stdin)
	if err != nil {
		fmt.Fprintln(stderr, "rista:", err)
		return 1
	}
	name := path
	if path == "-" {
		name = "<stdin>"
	}

	if c.name == "fmt" {
		to := c.to
		if to == nil {
			to = c.pack
		}
		text, err := syntax.Convert(src, c.pack, to)
		if err != nil {
			fmt.Fprintf(stderr, "%s:%v\n", name, err)
			return 1
		}
		fmt.Fprint(stdout, text)
		return 0
	}
	program, err := compiler.CompileIn(src, c.pack)
	if err != nil {
		fmt.Fprintf(stderr, "%s:%v\n", name, err)
		return 1
	}
	switch c.name {
	case "cpp":
		fmt.Fprint(stdout, program.CPP())
	case "run":
		input := ""
		if path != "-" && program.ReadsInput() {
			b, err := io.ReadAll(io.LimitReader(stdin, maxInput+1))
			if err != nil {
				fmt.Fprintln(stderr, "rista:", err)
				return 1
			}
			if len(b) > maxInput {
				fmt.Fprintf(stderr, "rista: standard input is larger than %d bytes\n", maxInput)
				return 1
			}
			input = string(b)
		}
		out, err := program.RunInput(input)
		fmt.Fprint(stdout, out)
		if err != nil {
			fmt.Fprintf(stderr, "%s:%v\n", name, err)
			return 1
		}
	}
	return 0
}

func readSource(path string, stdin io.Reader) (string, error) {
	r := stdin
	if path != "-" {
		f, err := os.Open(path)
		if err != nil {
			return "", err
		}
		defer f.Close()
		r = f
	}
	b, err := io.ReadAll(io.LimitReader(r, maxSource+1))
	if err != nil {
		return "", err
	}
	if len(b) > maxSource {
		return "", fmt.Errorf("%s: source is larger than %d bytes", path, maxSource)
	}
	return string(b), nil
}
