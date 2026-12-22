// Package recoggate is the gate between a recognizer of magic circles and
// the person who confirms its reading (docs/adr/0020-recognition.md, 段階 1
// and 2). The page has it in a WASM of its own, dist/rista-recognize.wasm;
// the main WASM never imports it (tools/check.sh). Package recogeval, which
// is host-only, measures it.
//
// A recognizer reports a Reading: its best diagram, how far each point may
// be from where it was really drawn, other texts it could have read, and
// where it doubts its own boundaries. Gate says whether that reading lowers
// to one program whatever the truth within those bounds is. Check is the
// same for a reading that comes from outside as untrusted data.
package recoggate

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/naki0227/rista/internal/spatial"
)

// Reading is what a recognizer reports for one picture.
type Reading struct {
	// Diagram is the recognizer's best reading. The IDs are the
	// recognizer's own.
	Diagram spatial.Diagram
	// Sigma bounds the position error: every point (a centre, a start
	// marker, an anchor) and every radius is within Sigma × the observed
	// radius of its circle of where it was really drawn.
	Sigma float64
	// Alternatives maps a segment ID to other texts the recognizer could
	// have read there, or a circle ID to other centre texts (labels).
	Alternatives map[string][]string
	// Doubts are the places where the recognizer suspects a missing or an
	// extra boundary. None means that it raised no doubt, not that there
	// is nothing to doubt.
	Doubts []Doubt
}

// Kind is the verdict of the gate.
type Kind int

const (
	// Accept means that the automatic checks found nothing to doubt. It
	// is not a permission to run: a person still confirms every element
	// of the reading (D0020-1).
	Accept Kind = iota
	// Confirm means that the reading lowers to a program, but the listed
	// elements could change it within the reported uncertainty.
	Confirm
	// Reject means that the reading does not lower to a valid program.
	Reject
)

func (k Kind) String() string {
	switch k {
	case Accept:
		return "accept"
	case Confirm:
		return "confirm"
	}
	return "reject"
}

// Verdict is the result of Gate.
type Verdict struct {
	Kind Kind
	// Program is the lowered program in the pack of the reading, as
	// syntax.FormatIn writes it, for Accept and Confirm.
	Program string
	// IDs are the elements that need a person's look (Confirm) or that
	// the error names (Reject), sorted and without duplicates.
	IDs []string
	// Reason says why, in words for a person. It never holds image data
	// or file names; texts from the reading are cleaned by clean.
	Reason string
	// Reasons says why each element is in IDs, by its ID in the reading
	// ("" is the circle of a one-circle diagram without an ID, "(circle)"
	// in IDs). The gate stops looking at an element once it has a reason,
	// so there may be more than these.
	Reasons map[string][]string
}

// maxReason bounds the reason in runes, since it may quote recognized text.
const maxReason = 300

// Clean replaces control characters, which could reorder or hide what a
// person sees, and bounds the length. Showing the reason safely (HTML
// escaping) is the page's job (ADR 0020, 段階 2).
func Clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || r == utf8.RuneError {
			return '�'
		}
		return r
	}, s)
	if utf8.RuneCountInString(s) > maxReason {
		s = string([]rune(s)[:maxReason]) + "…"
	}
	return s
}

// Clone copies a diagram deeply, so that changing the copy leaves the
// recognizer's reading as it was.
func Clone(d spatial.Diagram) spatial.Diagram {
	c := spatial.Diagram{Circles: make([]spatial.Circle, len(d.Circles))}
	for i, ci := range d.Circles {
		ci.Segments = append([]spatial.Segment(nil), ci.Segments...)
		c.Circles[i] = ci
	}
	if d.Rects != nil {
		c.Rects = make([]spatial.Rect, len(d.Rects))
		for i, r := range d.Rects {
			r.Fields = append([]spatial.Segment(nil), r.Fields...)
			c.Rects[i] = r
		}
	}
	return c
}
