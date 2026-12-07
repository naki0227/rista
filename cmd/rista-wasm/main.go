//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/compiler"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

func main() {
	js.Global().Set("ristaEvaluate", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return map[string]any{"error": "expected a source string"}
		}
		program, err := compiler.Compile(args[0].String())
		return result(program, err, nil)
	}))
	js.Global().Set("ristaEvaluateCircle", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 {
			return map[string]any{"error": "expected one circle object"}
		}
		diagram, err := diagramFromJS(args[0])
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		prog, err := spatial.LowerDiagram(diagram)
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		program, err := compiler.CompileAST(prog)
		return result(program, err, prog)
	}))
	// ristaCircleTree returns the magic-circle structure of linear source,
	// which the page lays out and draws.
	js.Global().Set("ristaCircleTree", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return map[string]any{"error": "expected a source string"}
		}
		prog, err := syntax.Parse(args[0].String())
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		return map[string]any{"tree": treeToJS(spatial.FromProgram(prog))}
	}))
	select {}
}

// result runs a compiled program. For circle input it also returns the
// equivalent linear text, so the page can show what the circle means.
func result(program *compiler.Compiled, err error, prog *ast.Program) any {
	r := map[string]any{}
	if prog != nil {
		r["linear"] = syntax.Format(prog)
	}
	if err != nil {
		r["error"] = err.Error()
		return r
	}
	output, err := program.Run()
	r["output"] = output
	if err != nil {
		r["error"] = err.Error()
	}
	return r
}
