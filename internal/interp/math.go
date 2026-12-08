package interp

import (
	"slices"
	"strings"

	"github.com/naki0227/rista/internal/ast"
)

// sort orders a in place (ADR 0010). Its time is not bounded by what the
// program makes or prints, so it counts against the call limit: one call
// for every 16 elements and, for Strings, one call for every 2048 bytes
// that the comparisons may read. Strings share memory (fill, push of one
// value), so an array of long equal strings costs far more to sort than to
// build. It returns the diagnostic when the limit is reached, or "".
func (m *machine) sort(a *array) string {
	m.calls += a.len() / 16
	if a.elem != ast.String {
		slices.Sort(a.ints) // Int, and Float in its ordered form
	} else {
		pending := 0
		slices.SortFunc(a.strs, func(p, q *str) int {
			if m.calls > m.limits.Calls {
				return 0 // over the limit: finish without reading the strings
			}
			x, y := p.get(), q.get()
			pending += min(len(x), len(y))
			m.calls += pending >> 11
			pending &= 2047
			return strings.Compare(x, y)
		})
	}
	if m.calls > m.limits.Calls {
		return m.callLimit()
	}
	return ""
}
