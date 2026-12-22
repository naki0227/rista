package recoggate

import (
	"errors"
	"math"
	"strconv"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/spatial"
)

// Limits of an untrusted reading (試案). The counts are those of package
// spatial and of Gate, so a reading at a limit reaches the gate and one
// beyond it is refused before anything is copied.
const (
	maxShapes   = 1000 // circles and rectangles together
	maxTexts    = spatial.MaxSegments
	maxID       = 64        // bytes of an ID
	maxText     = 4096      // bytes of one text or label
	maxTextsAll = 64 * 1024 // bytes of all texts, labels and alternatives
)

// input reads a reading from plain data: map[string]any, []any, float64,
// string and nil, as JSON has them. It keeps the first problem, with the
// path to it, and returns zero values from then on.
//
// In the reading, the diagram and a doubt, a name that it does not know is an
// error: a misspelled "doubts" that was passed over would pass its doubts
// silently. Circles, segments, rectangles and points may have more names, as
// the diagrams of web/layout.mjs do; they are ignored, as ristaEvaluateCircle
// ignores them.
type input struct {
	err   error
	bytes int
}

func (in *input) fail(path, msg string) {
	if in.err == nil {
		in.err = errors.New(Clean(path + " " + msg))
	}
}

// object returns v as an object that has these names; those with a leading
// "?" may be missing. It has no others, unless one of these is "...".
func (in *input) object(v any, path string, names ...string) map[string]any {
	m, ok := v.(map[string]any)
	if !ok {
		in.fail(path, "must be an object")
		return nil
	}
	known, open := 0, false
	for _, n := range names {
		if n == "..." {
			open = true
			continue
		}
		optional := n[0] == '?'
		if optional {
			n = n[1:]
		}
		if _, ok := m[n]; ok {
			known++
		} else if !optional {
			in.fail(path+"."+n, "is missing")
			return nil
		}
	}
	if known != len(m) && !open {
		in.fail(path, "has a name that is not known")
		return nil
	}
	return m
}

func (in *input) list(v any, path string, most int) []any {
	l, ok := v.([]any)
	if !ok {
		in.fail(path, "must be an array")
		return nil
	}
	if len(l) > most {
		in.fail(path, "has more than "+strconv.Itoa(most)+" items")
		return nil
	}
	return l
}

func (in *input) number(v any, path string) float64 {
	f, ok := v.(float64)
	if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
		in.fail(path, "must be a finite number")
		return 0
	}
	return f
}

func (in *input) str(v any, path string, most int) string {
	s, ok := v.(string)
	if !ok {
		in.fail(path, "must be a string")
		return ""
	}
	if len(s) > most {
		in.fail(path, "is longer than "+strconv.Itoa(most)+" bytes")
		return ""
	}
	return s
}

// text reads a recognized text, which counts towards maxTextsAll.
func (in *input) text(v any, path string) string {
	s := in.str(v, path, maxText)
	if in.bytes += len(s); in.bytes > maxTextsAll {
		in.fail(path, "makes the texts longer than "+strconv.Itoa(maxTextsAll)+" bytes together")
		return ""
	}
	return s
}

func (in *input) alternatives(v any, path string) map[string][]string {
	m, ok := v.(map[string]any)
	if !ok {
		in.fail(path, "must be an object")
		return nil
	}
	if len(m) > maxAlternatives {
		in.fail(path, "has more than "+strconv.Itoa(maxAlternatives)+" names")
		return nil
	}
	names := make(map[string][]string, len(m))
	for id := range m {
		names[in.str(id, path+": a name", maxID)] = nil
	}
	total := 0
	// In sorted order, so that the first problem is the same every time.
	for _, id := range sortedKeys(names) {
		p := path + "." + id
		l := in.list(m[id], p, maxAlternatives)
		if total += len(l); total > maxAlternatives {
			in.fail(path, "has more than "+strconv.Itoa(maxAlternatives)+" texts")
		}
		for i, e := range l {
			names[id] = append(names[id], in.text(e, index(p, i)))
		}
		if in.err != nil {
			return nil
		}
	}
	return names
}

func (in *input) doubts(v any, path string) []Doubt {
	var out []Doubt
	for i, e := range in.list(v, path, maxDoubts) {
		p := index(path, i)
		m := in.object(e, p, "kind", "id", "?at")
		if m == nil {
			return nil
		}
		d := Doubt{ID: in.str(m["id"], p+".id", maxID)}
		at, placed := m["at"]
		switch m["kind"] {
		case "missing":
			d.Kind = Missing
			if !placed {
				in.fail(p+".at", "is missing")
			}
		case "extra":
			d.Kind = Extra
		default:
			in.fail(p+".kind", "must be \"missing\" or \"extra\"")
		}
		if placed {
			d.At = in.number(at, p+".at")
		}
		if in.err != nil {
			return nil
		}
		out = append(out, d)
	}
	return out
}

// readReading reads {diagram, sigma, alternatives?, doubts?}. sigma has no
// default: 0 would say that the recognizer cannot be wrong.
func readReading(v any) (Reading, error) {
	var in input
	var r Reading
	m := in.object(v, "reading", "diagram", "sigma", "?alternatives", "?doubts")
	if m == nil {
		return r, in.err
	}
	r.Diagram = in.diagram(m["diagram"], "diagram")
	r.Sigma = in.number(m["sigma"], "sigma")
	if a, ok := m["alternatives"]; ok {
		r.Alternatives = in.alternatives(a, "alternatives")
	}
	if d, ok := m["doubts"]; ok {
		r.Doubts = in.doubts(d, "doubts")
	}
	return r, in.err
}

// readPack reads the options, {pack?}, as the other functions of the page
// take them; nil means latin.
func readPack(v any) (*lexicon.Pack, error) {
	if v == nil {
		return lexicon.Latin(), nil
	}
	var in input
	m := in.object(v, "options", "?pack")
	if m == nil {
		return nil, in.err
	}
	if m["pack"] == nil {
		return lexicon.Latin(), nil
	}
	id := in.str(m["pack"], "options.pack", maxID)
	if in.err != nil {
		return nil, in.err
	}
	pk, ok := lexicon.Get(id)
	if !ok {
		return nil, errors.New(Clean("options.pack \"" + id + "\" is not a pack"))
	}
	return pk, nil
}

func index(path string, i int) string { return path + "[" + strconv.Itoa(i) + "]" }
