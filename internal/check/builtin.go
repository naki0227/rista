package check

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// builtin is the signature of a predeclared function.
type builtin struct {
	params []ast.Type
	result ast.Type
	pure   bool // a call statement that drops the value is an error
	reads  bool // reads standard input
}

// builtins are the predeclared functions (ADR 0006, ADR 0007). Their
// names cannot be declared, so the interpreter and the C++ generator can
// recognise a call by its name alone.
var builtins = map[string]builtin{
	"len":        {params: []ast.Type{ast.String}, result: ast.Int, pure: true},
	"readInt":    {result: ast.Int, reads: true},
	"readString": {result: ast.String, reads: true},
	"readLine":   {result: ast.String, reads: true},
}

// IsBuiltin reports whether name is a predeclared function.
func IsBuiltin(name string) bool {
	_, ok := builtins[name]
	return ok
}

// predeclared reports names that a program may not declare.
func predeclared(name string) bool { return name == "print" || IsBuiltin(name) }

// builtinCall checks a call of a predeclared function.
func (c *checker) builtinCall(e *ast.Call, b builtin) (ast.Type, error) {
	c.info.Reads = c.info.Reads || b.reads
	if len(e.Args) != len(b.params) {
		return ast.Invalid, errorf(e.Pos, "%s takes %s argument(s), got %s", e.Name, strconv.Itoa(len(b.params)), strconv.Itoa(len(e.Args)))
	}
	for i, a := range e.Args {
		t, err := c.expr(a)
		if err != nil {
			return ast.Invalid, err
		}
		if want := b.params[i]; t != want {
			return ast.Invalid, errorf(a.ExprPos(), "argument %s of %s must be %s, got %s", strconv.Itoa(i+1), e.Name, want.String(), t.String())
		}
	}
	return b.result, nil
}
