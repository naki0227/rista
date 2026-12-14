package check

import (
	"strings"

	"github.com/naki0227/rista/internal/ast"
)

// Error is a type or name error at a source position.
type Error struct {
	Pos ast.Pos
	Msg string
}

func (e *Error) Error() string { return e.Pos.String() + ": " + e.Msg }

// errorf substitutes args for successive %s verbs. It avoids package fmt,
// which would add reflection to the TinyGo WASM build.
func errorf(pos ast.Pos, format string, args ...string) error {
	var b strings.Builder
	for {
		i := strings.Index(format, "%s")
		if i < 0 || len(args) == 0 {
			b.WriteString(format)
			return &Error{Pos: pos, Msg: b.String()}
		}
		b.WriteString(format[:i])
		b.WriteString(args[0])
		format, args = format[i+2:], args[1:]
	}
}

// subst is errorf without a position: the text alone.
func subst(format string, args ...string) string {
	return errorf(ast.Pos{}, format, args...).(*Error).Msg
}
