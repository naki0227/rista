package interp

import (
	"slices"
	"strings"

	"github.com/naki0227/rista/internal/ast"
)

// sort orders a in place (ADR 0010). Its time is not bounded by what the
// program makes or prints, so it counts against the call limit: one call
// for every 16 elements and, for Strings, one call for every workUnit
// bytes that the comparisons may read. Values share Strings (fill, push of
// one value), so an array of long equal Strings costs far more to sort
// than to build. Stored Strings compare by code point (package text). It
// returns the diagnostic when the limit is reached, or "".
func (m *machine) sort(a *array) string {
	m.calls += a.len() / 16
	if stored(a.elem) { // records (record_order.go)
		m.sortRecords(a)
	} else if a.elem != ast.String {
		slices.Sort(a.ints) // Int, and Float in its ordered form
	} else {
		pending := 0
		slices.SortFunc(a.strs, func(p, q *str) int {
			if m.calls > m.limits.Calls {
				return 0 // over the limit: finish without reading the strings
			}
			x, y := p.get(), q.get()
			pending += min(len(x), len(y))
			m.calls += pending / workUnit
			pending %= workUnit
			return strings.Compare(x, y)
		})
	}
	if m.calls > m.limits.Calls {
		return m.callLimit()
	}
	return ""
}

// reverse turns a around in place (ADR 0012). Like sort it makes nothing,
// so it counts one call for every 16 elements.
func (m *machine) reverse(a *array) string {
	if msg := m.work(a.len() / 16); msg != "" {
		return msg
	}
	switch {
	case stored(a.elem):
		slices.Reverse(a.arrs)
	case a.elem == ast.Bool:
		slices.Reverse(a.bools)
	case a.elem == ast.String:
		slices.Reverse(a.strs)
	default:
		slices.Reverse(a.ints)
	}
	return ""
}
