package interp

import (
	"unicode/utf8"

	"github.com/naki0227/rista/internal/stdin"
)

// Standard input (ADR 0007). The generated C++ reads with helpers in
// package cppgen that follow the same rules, byte for byte. The read
// functions return the diagnostic of a failure, or "".

// reader is the program's standard input and how much of it is read.
type reader struct {
	src       string
	off       int
	afterWord bool // the last read was readInt or readString
	checked   bool // src is known to be valid UTF-8
}

func isInputSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

// start validates the input once, at the first read.
func (r *reader) start() string {
	if !r.checked {
		if !utf8.ValidString(r.src) {
			return stdin.NotUTF8Message
		}
		r.checked = true
	}
	return ""
}

// word reads the next run of non-space bytes.
func (r *reader) word(fn string) (string, string) {
	if msg := r.start(); msg != "" {
		return "", msg
	}
	for r.off < len(r.src) && isInputSpace(r.src[r.off]) {
		r.off++
	}
	if r.off == len(r.src) {
		return "", stdin.NoInputMessage(fn)
	}
	start := r.off
	for r.off < len(r.src) && !isInputSpace(r.src[r.off]) {
		r.off++
	}
	r.afterWord = true
	return r.src[start:r.off], ""
}

// readInt reads a word and parses it as an Int: an optional sign and
// decimal digits only.
func (r *reader) readInt() (int64, string) {
	w, msg := r.word("readInt")
	if msg != "" {
		return 0, msg
	}
	return stdin.ParseInt(w)
}

// readLine reads up to the next line feed and drops it and one CR before
// it. Right after readInt or readString, a rest of the line that is only
// spaces is skipped first, so "3\nhello world\n" reads as 3 and then the
// line "hello world".
func (r *reader) readLine() (string, string) {
	if msg := r.start(); msg != "" {
		return "", msg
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
		return "", stdin.NoInputMessage("readLine")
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
	return line, ""
}
