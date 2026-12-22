//go:build js && wasm && ristarecognize

package main

import (
	"errors"
	"syscall/js"

	"github.com/naki0227/rista/internal/recoggate"
)

// The build with the tag ristarecognize (dist/rista-recognize.wasm, ADR 0020,
// 段階 2) has this main in place of main.go: the gate between a recognizer
// and the person who confirms its reading, and nothing that runs a program.
//
// ristaCheckReading(reading[, options]) returns what recoggate.Check does.
// A call that is wrong gives {error}; none panics on JSON-like data. An
// object with a getter or a proxy that throws is not that: the page's loader
// (web/recognize/gate.mjs) copies the reading before it hands it over.
func main() {
	object, array, bigint := js.Global().Get("Object"), js.Global().Get("Array"), js.Global().Get("BigInt")
	js.Global().Set("ristaCheckReading", register(func(_ js.Value, args []js.Value) any {
		if len(args) < 1 || len(args) > 2 {
			return failure("expected a reading and optional options")
		}
		b := budget{nodes: maxNodes, chars: maxChars, object: object, array: array, bigint: bigint}
		reading, err := b.plain(args[0], 0)
		var options any
		if err == nil && len(args) == 2 {
			options, err = b.plain(args[1], 0)
		}
		if err != nil {
			return failure(err.Error())
		}
		return recoggate.Check(reading, options)
	}))
	select {}
}

func failure(msg string) any { return map[string]any{"error": msg} }

// Limits of the values copied from JavaScript, before their shape is known.
// recoggate.Check has the limits of a reading; the largest reading within
// those has about 23,000 values and 200,000 characters.
const (
	maxNodes = 50_000
	maxChars = 1 << 20
	maxDeep  = 8
)

// budget is what is left of them, and the JavaScript globals that plain uses.
type budget struct {
	nodes, chars          int
	object, array, bigint js.Value
}

// plain copies a JSON-like value to map[string]any, []any, string, float64,
// bool and nil (null and undefined).
func (b *budget) plain(v js.Value, depth int) (any, error) {
	if b.nodes--; b.nodes < 0 {
		return nil, errors.New("the reading has more than 50000 values")
	}
	if depth > maxDeep {
		return nil, errors.New("the reading is nested more than 8 deep")
	}
	// Go's js.Value.Type panics on a BigInt.
	if b.object.Invoke(v).InstanceOf(b.bigint) {
		return nil, errors.New("the reading has a value that is not data")
	}
	switch v.Type() {
	case js.TypeNull, js.TypeUndefined:
		return nil, nil
	case js.TypeBoolean:
		return v.Bool(), nil
	case js.TypeNumber:
		return v.Float(), nil
	case js.TypeString:
		return b.text(v)
	case js.TypeObject:
	default:
		return nil, errors.New("the reading has a value that is not data")
	}
	if b.array.Call("isArray", v).Bool() {
		n := v.Length()
		if n < 0 || n > b.nodes { // an int of 32 bits holds no length from 2^31
			return nil, errors.New("the reading has more than 50000 values")
		}
		out := make([]any, n)
		for i := range out {
			e, err := b.plain(v.Index(i), depth+1)
			if err != nil {
				return nil, err
			}
			out[i] = e
		}
		return out, nil
	}
	keys := b.object.Call("keys", v)
	n := keys.Length()
	if n > b.nodes {
		return nil, errors.New("the reading has more than 50000 values")
	}
	out := make(map[string]any, n)
	for i := 0; i < n; i++ {
		key, err := b.text(keys.Index(i))
		if err != nil {
			return nil, err
		}
		if out[key], err = b.plain(v.Get(key), depth+1); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// text copies a string once its length is known to fit. js.Value.Length takes
// no string, so it is asked of the String object.
func (b *budget) text(v js.Value) (string, error) {
	if b.chars -= b.object.Invoke(v).Length(); b.chars < 0 {
		return "", errors.New("the reading has more than 1048576 characters")
	}
	return v.String(), nil
}
