package interp

import "strings"

// str is a String (ADR 0006). A value holds a pointer to it and not the Go
// string itself, so that however many values share one String, the garbage
// collector finds a single reference to its bytes: the one in here. For
// every reference it finds, TinyGo's collector takes time in proportion to
// what lies between that address and the end of the object. An array of a
// million references to the bytes of one String of a megabyte took 100
// seconds to collect around (docs/adr/0013-string-values.md).
//
// The rule holds for whatever a value may point to: it is a small object of
// its own, never bytes or elements that other values can reach as well. box
// takes bytes that nothing else points into; boxCopy is for the rest.
//
// The empty String is nil, and no str is empty.
type str struct{ data string }

// box returns the String with the given contents.
func box(data string) *str {
	if data == "" {
		return nil
	}
	return &str{data}
}

// boxCopy returns the String with a copy of data. It is for data that is
// part of a larger string, such as a word of the standard input: a str that
// pointed into the input would be one more reference into the bytes of the
// input. 200,000 words kept in an array took 15 to 18 seconds to collect
// around.
func boxCopy(data string) *str { return box(strings.Clone(data)) }

// get returns the contents of s.
func (s *str) get() string {
	if s == nil {
		return ""
	}
	return s.data
}

// concat returns x + y. If one of them is empty it is the other String
// itself: a second str for the same bytes would be a second reference to
// them.
func concat(x, y *str) *str {
	switch {
	case y == nil:
		return x
	case x == nil:
		return y
	}
	return &str{x.data + y.data}
}
