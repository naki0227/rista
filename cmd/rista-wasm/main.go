//go:build js && wasm

package main

import (
	"strconv"
	"syscall/js"

	"github.com/naki0227/rista/internal/compiler"
)

func main() {
	evaluate := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return map[string]any{"error": "expected a source string"}
		}
		program, err := compiler.Parse(args[0].String())
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		return map[string]any{"output": strconv.FormatInt(program.Evaluate(), 10)}
	})
	js.Global().Set("ristaEvaluate", evaluate)
	select {}
}
