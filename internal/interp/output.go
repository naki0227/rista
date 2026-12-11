package interp

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// print writes one line: the value, or an array's elements separated by
// spaces.
//
//go:noinline
func (m *machine) print(pos ast.Pos, t ast.Type, v value) error {
	return m.output(pos, t, v, true)
}

// output writes v as print does, with a line feed if newline is set (write
// leaves it out, ADR 0010). It stops at the output limit without building a
// longer line.
func (m *machine) output(pos ast.Pos, t ast.Type, v value, newline bool) error {
	n, elem := 1, t
	if t.IsArray() {
		n, elem = v.a.len(), t.Elem()
	}
	for k := 0; k < n; k++ {
		text := scalar(elem, v)
		if t.IsArray() {
			text = scalar(elem, v.a.get(k))
			if k > 0 {
				text = " " + text
			}
		}
		if err := m.write(pos, text); err != nil {
			return err
		}
	}
	if !newline {
		return nil
	}
	return m.write(pos, "\n")
}

func (m *machine) write(pos ast.Pos, text string) error {
	if m.out.Len()+len(text) > m.limits.Output {
		return &RuntimeError{Pos: pos, Msg: "output limit exceeded (more than " + strconv.Itoa(m.limits.Output) + " bytes)"}
	}
	m.out.WriteString(text)
	return nil
}
