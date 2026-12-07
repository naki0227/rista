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
		if len(args) < 1 || len(args) > 2 || args[0].Type() != js.TypeString {
			return map[string]any{"error": "expected a source string and an optional input string"}
		}
		program, err := compiler.Compile(args[0].String())
		return result(program, err, nil, input(args))
	}))
	js.Global().Set("ristaEvaluateCircle", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 1 || len(args) > 2 {
			return map[string]any{"error": "expected one circle object and an optional input string"}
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
		return result(program, err, prog, input(args))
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

// input returns the program's standard input, the optional second
// argument (ADR 0007).
func input(args []js.Value) string {
	if len(args) == 2 && args[1].Type() == js.TypeString {
		return args[1].String()
	}
	return ""
}

// result runs a compiled program. For circle input it also returns the
// equivalent linear text, so the page can show what the circle means.
func result(program *compiler.Compiled, err error, prog *ast.Program, input string) any {
	r := map[string]any{}
	if prog != nil {
		r["linear"] = syntax.Format(prog)
	}
	if err != nil {
		r["error"] = err.Error()
		return r
	}
	output, err := program.RunInput(input)
	r["output"] = output
	if err != nil {
		r["error"] = err.Error()
	}
	return r
}
