//go:build js && wasm && !ristarecognize

package main

import (
	"syscall/js"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/compiler"
	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

func main() {
	js.Global().Set("ristaEvaluate", register(func(_ js.Value, args []js.Value) any {
		if len(args) < 1 || len(args) > 3 || args[0].Type() != js.TypeString {
			return failure("expected a source string, an optional input string and optional options")
		}
		pk, err := options(args, 2)
		if err != nil {
			return failure(err.Error())
		}
		program, err := compiler.CompileIn(args[0].String(), pk)
		return result(program, err, nil, pk, input(args))
	}))
	js.Global().Set("ristaEvaluateCircle", register(func(_ js.Value, args []js.Value) any {
		if len(args) < 1 || len(args) > 3 {
			return failure("expected one circle object, an optional input string and optional options")
		}
		pk, err := options(args, 2)
		var prog *ast.Program
		if err == nil {
			var diagram spatial.Diagram
			if diagram, err = diagramFromJS(args[0]); err == nil {
				prog, err = spatial.LowerDiagramIn(diagram, pk)
			}
		}
		if err != nil {
			return failure(err.Error())
		}
		program, err := compiler.CompileAST(prog)
		return result(program, err, prog, pk, input(args))
	}))
	// ristaCircleTree returns the magic-circle structure of linear source,
	// which the page lays out and draws. Its labels are in the pack.
	js.Global().Set("ristaCircleTree", register(func(_ js.Value, args []js.Value) any {
		if len(args) < 1 || len(args) > 2 || args[0].Type() != js.TypeString {
			return failure("expected a source string and optional options")
		}
		pk, err := options(args, 1)
		var prog *ast.Program
		if err == nil {
			prog, err = syntax.ParseIn(args[0].String(), pk)
		}
		if err != nil {
			return failure(err.Error())
		}
		return map[string]any{"tree": treeToJS(spatial.FromProgramIn(prog, pk))}
	}))
	// Language packs (ADR 0016): convert between them and list them.
	js.Global().Set("ristaConvert", register(convert))
	js.Global().Set("ristaPacks", register(packs))
	// ristaCollections returns how many collections the instance has run so
	// far, or -1 where the build does not count them (collections_go.go). The
	// page does not use it; the checks read it before and after a run
	// (scripts/check-wasm-nodes.mjs).
	js.Global().Set("ristaCollections", js.FuncOf(func(js.Value, []js.Value) any {
		return collectionCount()
	}))
	// The step debugger, only in the build with the tag ristadebug (ADR 0018).
	registerDebug()
	select {}
}

// failure is the result {error: msg}.
func failure(msg string) any { return map[string]any{"error": msg} }

// input returns the program's standard input, the optional second
// argument (ADR 0007).
func input(args []js.Value) string {
	if len(args) >= 2 && args[1].Type() == js.TypeString {
		return args[1].String()
	}
	return ""
}

// result runs a compiled program. For circle input it also returns the
// equivalent linear text in pack pk, so the page can show what the circle
// means.
func result(program *compiler.Compiled, err error, prog *ast.Program, pk *lexicon.Pack, input string) any {
	r := map[string]any{}
	if prog != nil {
		r["linear"] = syntax.FormatIn(prog, pk)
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
