//go:build js && wasm

package main

import (
	"errors"
	"syscall/js"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// options reads the optional options object {pack} at args[i] (ADR 0016,
// 決定 8). A missing, undefined or null object, or a missing, undefined
// or null pack, means latin. Where options go third (after the input), an
// object in the input's place is an error, not a silent latin run.
func options(args []js.Value, i int) (*lexicon.Pack, error) {
	if i == 2 && len(args) >= 2 && args[1].Type() == js.TypeObject {
		return nil, errors.New("input must be a string; options go third")
	}
	if len(args) <= i {
		return lexicon.Latin(), nil
	}
	v := args[i]
	switch v.Type() {
	case js.TypeUndefined, js.TypeNull:
		return lexicon.Latin(), nil
	case js.TypeObject:
	default:
		return nil, errors.New("options: expected an object such as {pack: \"latin\"}")
	}
	id := v.Get("pack")
	switch id.Type() {
	case js.TypeUndefined, js.TypeNull:
		return lexicon.Latin(), nil
	case js.TypeString:
		return pack(id.String())
	}
	return nil, errors.New("options: pack must be a string")
}

// pack returns the pack with the given ID, or an error that lists the
// packs there are.
func pack(id string) (*lexicon.Pack, error) {
	if p, ok := lexicon.Get(id); ok {
		return p, nil
	}
	msg := "unknown pack \"" + id + "\"; the packs are "
	for i, p := range lexicon.All() {
		if i > 0 {
			msg += ", "
		}
		msg += p.ID
	}
	return nil, errors.New(msg)
}

// convert is ristaConvert(src, from, to): {text} or {error}.
func convert(_ js.Value, args []js.Value) any {
	if len(args) != 3 || args[0].Type() != js.TypeString || args[1].Type() != js.TypeString || args[2].Type() != js.TypeString {
		return failure("expected a source string and two pack IDs")
	}
	from, err := pack(args[1].String())
	to := from
	if err == nil {
		to, err = pack(args[2].String())
	}
	text := ""
	if err == nil {
		text, err = syntax.Convert(args[0].String(), from, to)
	}
	if err != nil {
		return failure(err.Error())
	}
	return map[string]any{"text": text}
}

// packs is ristaPacks(): [{id, script, draft}], the default first.
func packs(js.Value, []js.Value) any {
	all := lexicon.All()
	list := make([]any, len(all))
	for i, p := range all {
		list[i] = map[string]any{"id": p.ID, "script": p.Script.String(), "draft": p.Draft}
	}
	return list
}
