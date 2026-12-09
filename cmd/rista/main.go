// Command rista runs, checks, formats and compiles linear Rista programs.
//
//	rista run   FILE   run with the interpreter; standard input is the
//	                   program's input (ADR 0007) unless FILE is "-"
//	rista check FILE   parse and type-check only
//	rista fmt   FILE   print the canonical formatting
//	rista cpp   FILE   print the generated C++20 program
//
// FILE may be "-" for standard input. Diagnostics go to standard error; the
// exit status is 1 for compile or runtime errors and 2 for usage errors.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/naki0227/rista/internal/compiler"
	"github.com/naki0227/rista/internal/syntax"
)

const usage = "usage: rista run|check|fmt|cpp FILE (FILE may be - for standard input)"

// maxSource bounds the source read into memory.
const maxSource = 1 << 20

// maxInput bounds the program's standard input read into memory. AtCoder
// inputs are a few MiB at most.
const maxInput = 64 << 20

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	cmd, path := args[0], args[1]
	switch cmd {
	case "run", "check", "fmt", "cpp":
	default:
		fmt.Fprintln(stderr, usage)
		return 2
	}

	src, err := readSource(path, stdin)
	if err != nil {
		fmt.Fprintln(stderr, "rista:", err)
		return 1
	}
	name := path
	if path == "-" {
		name = "<stdin>"
	}

	if cmd == "fmt" {
		prog, err := syntax.Parse(src)
		if err != nil {
			fmt.Fprintf(stderr, "%s:%v\n", name, err)
			return 1
		}
		fmt.Fprint(stdout, syntax.Format(prog))
		return 0
	}
	program, err := compiler.Compile(src)
	if err != nil {
		fmt.Fprintf(stderr, "%s:%v\n", name, err)
		return 1
	}
	switch cmd {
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
