// Package compiler is the pipeline facade: linear source or a lowered AST
// goes through the type checker, then to the interpreter or the C++
// generator. Front ends live in packages syntax and spatial.
package compiler

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/check"
	"github.com/naki0227/rista/internal/cppgen"
	"github.com/naki0227/rista/internal/interp"
	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// Compiled is a type-checked program.
type Compiled struct {
	Program *ast.Program
	Info    *check.Info
}

// Compile parses linear source and type-checks it.
func Compile(source string) (*Compiled, error) { return CompileIn(source, lexicon.Latin()) }

// CompileIn parses linear source written in pack p and type-checks it.
func CompileIn(source string, p *lexicon.Pack) (*Compiled, error) {
	prog, err := syntax.ParseIn(source, p)
	if err != nil {
		return nil, err
	}
	return CompileAST(prog)
}

// CompileAST type-checks an AST produced by any front end.
func CompileAST(prog *ast.Program) (*Compiled, error) {
	info, err := check.Check(prog)
	if err != nil {
		return nil, err
	}
	return &Compiled{Program: prog, Info: info}, nil
}

// Run executes the program with empty standard input; see interp.Run.
func (c *Compiled) Run() (string, error) { return interp.Run(c.Program, c.Info, "") }

// RunInput executes the program with the given standard input.
func (c *Compiled) RunInput(input string) (string, error) {
	return interp.Run(c.Program, c.Info, input)
}

// CPP returns the generated C++ source.
func (c *Compiled) CPP() string { return cppgen.Generate(c.Program, c.Info) }

// ReadsInput reports whether the program reads standard input.
func (c *Compiled) ReadsInput() bool { return c.Info.Reads }
