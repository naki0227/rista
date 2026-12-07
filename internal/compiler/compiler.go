// Package compiler is the pipeline facade: linear source or a lowered AST
// goes through the type checker, then to the interpreter or the C++
// generator. Front ends live in packages syntax and spatial.
package compiler

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/check"
	"github.com/naki0227/rista/internal/cppgen"
	"github.com/naki0227/rista/internal/interp"
	"github.com/naki0227/rista/internal/syntax"
)

// Compiled is a type-checked program.
type Compiled struct {
	Program *ast.Program
	Info    *check.Info
}

// Compile parses linear source and type-checks it.
func Compile(source string) (*Compiled, error) {
	prog, err := syntax.Parse(source)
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

// Run executes the program; see interp.Run.
func (c *Compiled) Run() (string, error) { return interp.Run(c.Program, c.Info) }

// CPP returns the generated C++ source.
func (c *Compiled) CPP() string { return cppgen.Generate(c.Program, c.Info) }
