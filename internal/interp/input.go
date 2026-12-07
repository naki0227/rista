package interp

import (
	"unicode/utf8"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/stdin"
)

// Standard input (ADR 0007). The generated C++ reads with helpers in
// package cppgen that follow the same rules, byte for byte.

// reader is the program's standard input and how much of it is read.
type reader struct {
	src       string
	off       int
	afterWord bool // the last read was readInt or readString
	checked   bool // src is known to be valid UTF-8
}

func isInputSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

// start validates the input once, at the first read.
func (r *reader) start(pos ast.Pos) error {
	if !r.checked {
		if !utf8.ValidString(r.src) {
			return &RuntimeError{Pos: pos, Msg: stdin.NotUTF8Message}
		}
		r.checked = true
	}
	return nil
}

// word reads the next run of non-space bytes.
func (r *reader) word(pos ast.Pos, fn string) (string, error) {
	if err := r.start(pos); err != nil {
		return "", err
	}
	for r.off < len(r.src) && isInputSpace(r.src[r.off]) {
		r.off++
	}
	if r.off == len(r.src) {
		return "", &RuntimeError{Pos: pos, Msg: stdin.NoInputMessage(fn)}
	}
	start := r.off
	for r.off < len(r.src) && !isInputSpace(r.src[r.off]) {
		r.off++
	}
	r.afterWord = true
	return r.src[start:r.off], nil
}

// readInt reads a word and parses it as an Int: an optional sign and
// decimal digits only.
func (r *reader) readInt(pos ast.Pos) (int64, error) {
	w, err := r.word(pos, "readInt")
	if err != nil {
		return 0, err
	}
	n, msg := stdin.ParseInt(w)
	if msg != "" {
		return 0, &RuntimeError{Pos: pos, Msg: msg}
	}
	return n, nil
}

// readLine reads up to the next line feed and drops it and one CR before
// it. Right after readInt or readString, a rest of the line that is only
// spaces is skipped first, so "3\nhello world\n" reads as 3 and then the
// line "hello world".
func (r *reader) readLine(pos ast.Pos) (string, error) {
	if err := r.start(pos); err != nil {
		return "", err
	}
	if r.afterWord {
		r.afterWord = false
		i := r.off
		for i < len(r.src) && r.src[i] != '\n' && isInputSpace(r.src[i]) {
			i++
		}
		if i < len(r.src) && r.src[i] == '\n' {
			r.off = i + 1
		} else if i == len(r.src) {
			r.off = i
		}
	}
	if r.off == len(r.src) {
		return "", &RuntimeError{Pos: pos, Msg: stdin.NoInputMessage("readLine")}
	}
	start := r.off
	for r.off < len(r.src) && r.src[r.off] != '\n' {
		r.off++
	}
	line := r.src[start:r.off]
	if r.off < len(r.src) {
		r.off++
	}
	if n := len(line); n > 0 && line[n-1] == '\r' {
		line = line[:n-1]
	}
	return line, nil
}
