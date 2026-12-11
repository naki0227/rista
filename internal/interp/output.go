package interp

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/text"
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
		x := v
		if t.IsArray() {
			x = v.a.get(k)
		}
		// A character is at least one byte of output, so a String with more
		// characters than the output has room for is not converted at all.
		if text.Len(x.s.get()) > m.limits.Output-m.out.Len() {
			return m.outputLimit()
		}
		line := scalar(elem, x)
		if k > 0 {
			line = " " + line
		}
		if msg := m.write(line); msg != "" {
			return msg
		}
	}
	if !newline {
		return ""
	}
	return m.write("\n")
}

func (m *machine) write(line string) string {
	if m.out.Len()+len(line) > m.limits.Output {
		return m.outputLimit()
	}
	m.out.WriteString(line)
	return ""
}

func (m *machine) outputLimit() string {
	return "output limit exceeded (more than " + strconv.Itoa(m.limits.Output) + " bytes)"
}
