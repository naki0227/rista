package compiler

import (
	"errors"
	"strconv"
)

var (
	errEmpty         = errors.New("empty input: expected print(<integer> - <integer>)")
	errShape         = errors.New("expected exactly one print(<integer> - <integer>)")
	errLeftOverflow  = errors.New("left operand exceeds the signed 64-bit integer range")
	errRightOverflow = errors.New("right operand exceeds the signed 64-bit integer range")
)

// Parse reads the prototype's linear notation and returns its semantic AST.
//
// The accepted language is exactly one statement print(<a> - <b>), where a
// and b are decimal literals without sign or redundant leading zeros, and
// ASCII spaces, tabs, CR and LF may surround any token (ADR 0002). The whole
// shape is checked before literal ranges, so malformed input always reports
// errShape even when it also contains an out-of-range literal.
func Parse(source string) (Program, error) {
	l := lexer{source: source}
	tokens := make([]token, 0, 7)
	for {
		t := l.next()
		tokens = append(tokens, t)
		if t.kind == tokenEOF || t.kind == tokenIllegal || len(tokens) > 7 {
			break
		}
	}
	if tokens[0].kind == tokenEOF {
		return Program{}, errEmpty
	}

	want := [...]tokenKind{tokenIdent, tokenLParen, tokenInt, tokenMinus, tokenInt, tokenRParen, tokenEOF}
	if len(tokens) != len(want) {
		return Program{}, errShape
	}
	for i, kind := range want {
		if tokens[i].kind != kind {
			return Program{}, errShape
		}
	}
	if tokens[0].text != "print" || !canonicalInt(tokens[2].text) || !canonicalInt(tokens[4].text) {
		return Program{}, errShape
	}

	left, err := strconv.ParseInt(tokens[2].text, 10, 64)
	if err != nil {
		return Program{}, errLeftOverflow
	}
	right, err := strconv.ParseInt(tokens[4].text, 10, 64)
	if err != nil {
		return Program{}, errRightOverflow
	}
	return Program{left: left, right: right}, nil
}

// canonicalInt reports whether digits has no redundant leading zero.
func canonicalInt(digits string) bool {
	return len(digits) == 1 || digits[0] != '0'
}
