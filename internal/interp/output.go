package interp

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// output writes v as print does: the value, or an array's elements
// separated by spaces, and a line feed if newline is set (write leaves it
// out, ADR 0010). It stops at the output limit without building a longer
// line and returns the diagnostic, or "".
func (m *machine) output(t ast.Type, v value, newline bool) string {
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
		if msg := m.write(text); msg != "" {
			return msg
		}
	}
	if !newline {
		return ""
	}
	return m.write("\n")
}

func (m *machine) write(text string) string {
	if m.out.Len()+len(text) > m.limits.Output {
		return "output limit exceeded (more than " + strconv.Itoa(m.limits.Output) + " bytes)"
	}
	m.out.WriteString(text)
	return ""
}
