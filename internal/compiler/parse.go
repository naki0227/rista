package compiler

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var linearProgram = regexp.MustCompile(`^print[ \t\r\n]*\([ \t\r\n]*(0|[1-9][0-9]*)[ \t\r\n]*-[ \t\r\n]*(0|[1-9][0-9]*)[ \t\r\n]*\)$`)

// Parse reads the prototype's linear notation and returns its semantic AST.
func Parse(source string) (Program, error) {
	source = strings.Trim(source, " \t\r\n")
	if source == "" {
		return Program{}, fmt.Errorf("empty input: expected print(<integer> - <integer>)")
	}

	operands := linearProgram.FindStringSubmatch(source)
	if operands == nil {
		return Program{}, fmt.Errorf("expected exactly one print(<integer> - <integer>)")
	}

	left, err := strconv.ParseInt(operands[1], 10, 64)
	if err != nil {
		return Program{}, fmt.Errorf("left operand exceeds the signed 64-bit integer range")
	}
	right, err := strconv.ParseInt(operands[2], 10, 64)
	if err != nil {
		return Program{}, fmt.Errorf("right operand exceeds the signed 64-bit integer range")
	}

	return Program{left: left, right: right}, nil
}
