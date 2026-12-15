// Package circlefile reads and writes magic-circle files (.ristc; docs/adr/0017-spatial-editor.md,
// 決定 2・3・6, 段階 3). The owner answered Q1, Q2 and Q14 on 2026-12-10: the container is JSON with
// the extension .ristc, a file must name its pack ("auto" is refused, and a reader asked for another
// pack refuses the file), and the format comes in as a draft before the paper experiment. Version 0
// is "experimental": no promise of compatibility yet (Q3 is open).
//
// A file holds only what the geometry needs (決定 1): the circles and their segments in the order they
// were saved, and, when there are any, the rectangles of STRUCTs with their fields (rects.go; 試案,
// 2026-12-11). A file is valid apart from the program (決定 2): a drawing with clear geometry that does
// not lower is a file. Like the page (web/editor/file.mjs), it refuses geometry that is not clear
// (touching circles, items closer than 3°) until the owner answers Q6. Saving rounds to 0.01 and
// refuses, naming the circle, when that would change what the geometry says (決定 3).
//
// It is host-only: encoding/json is not in the page's WASM (決定 5, tools/check.sh).
package circlefile

import (
	"encoding/json"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/spatial"
)

// The fixed parts of a file.
const (
	Format    = "rista-circle"
	Version   = 0
	Extension = ".ristc"
	MaxBytes  = 1 << 20
)

// File is a magic circle with the pack its texts are written in.
type File struct {
	Version int
	Pack    string
	Diagram spatial.Diagram
}

// Error is a file that cannot be read or written. Geometry problems are *spatial.Error.
type Error struct{ Msg string }

func (e *Error) Error() string { return e.Msg }

func fail(msg string) error { return &Error{Msg: msg} }

// Decode reads a file. It refuses a file that is larger than MaxBytes, is not UTF-8 or JSON, has a
// key it does not know or lacks one it needs, is of another format or a newer version, names no
// known pack (or "auto"), holds a text with a control or bidirectional character, or whose geometry
// is not clear (spatial.Structure).
func Decode(r io.Reader) (File, error) {
	src, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return File{}, err
	}
	if len(src) > MaxBytes {
		return File{}, fail("the file is larger than " + strconv.Itoa(MaxBytes) + " bytes")
	}
	if !utf8.Valid(src) {
		return File{}, fail("the file is not UTF-8")
	}
	var top json.RawMessage
	if err := json.Unmarshal(src, &top); err != nil {
		return File{}, fail("not JSON: " + err.Error())
	}
	file, err := object(top, "file", "file")
	if err != nil {
		return File{}, err
	}
	var f File
	var format string
	if err := value(file["format"], &format, "format must be \""+Format+"\""); err != nil || format != Format {
		return File{}, fail("format must be \"" + Format + "\"")
	}
	var version float64
	if err := value(file["version"], &version, "version must be a whole number"); err != nil {
		return File{}, err
	}
	if version != math.Trunc(version) || version < 0 {
		return File{}, fail("version must be a whole number")
	}
	if version > Version {
		return File{}, fail("version " + strconv.FormatFloat(version, 'f', -1, 64) + " was written by a newer Rista (this one reads " + strconv.Itoa(Version) + ")")
	}
	if err := value(file["pack"], &f.Pack, "the pack must be a string"); err != nil {
		return File{}, err
	}
	if err := checkPack(f.Pack); err != nil {
		return File{}, err
	}
	var circles []json.RawMessage
	if err := value(file["circles"], &circles, "circles must be an array"); err != nil || circles == nil {
		return File{}, fail("circles must be an array")
	}
	for i, raw := range circles {
		c, err := decodeCircle(raw, i+1)
		if err != nil {
			return File{}, err
		}
		f.Diagram.Circles = append(f.Diagram.Circles, c)
	}
	if raw, ok := file["rects"]; ok {
		if f.Diagram.Rects, err = decodeRects(raw); err != nil {
			return File{}, err
		}
	}
	if _, err := spatial.Structure(f.Diagram); err != nil {
		return File{}, err
	}
	return f, nil
}

func checkPack(pack string) error {
	if pack == "auto" {
		return fail(`the pack must be named; "auto" is not allowed in a file`)
	}
	if _, ok := lexicon.Get(pack); !ok {
		return fail("unknown pack " + strconv.Quote(pack))
	}
	return nil
}

// Keys of the objects in a file; required ones are all but a circle's label and the rects of a file.
var keys = map[string][]string{
	"file":    {"format", "version", "pack", "circles", "rects"},
	"rect":    {"id", "label", "corners", "fields"},
	"circle":  {"id", "center", "radius", "start", "label", "segments"},
	"point":   {"x", "y"},
	"segment": {"id", "x", "y", "text"},
}

// object reads raw as an object with exactly the keys of kind (a circle's label and a file's rects may be
// missing).
func object(raw json.RawMessage, kind, where string) (map[string]json.RawMessage, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return nil, fail(where + ": must be an object")
	}
	for k := range m {
		if !has(keys[kind], k) {
			return nil, fail(where + ": unknown key " + strconv.Quote(k))
		}
	}
	for _, k := range keys[kind] {
		if _, ok := m[k]; !ok && !(kind == "circle" && k == "label") && !(kind == "file" && k == "rects") {
			return nil, fail(where + ": missing key " + strconv.Quote(k))
		}
	}
	return m, nil
}

func has(list []string, k string) bool {
	for _, v := range list {
		if v == k {
			return true
		}
	}
	return false
}

// value reads raw into v, or fails with msg; null is not a value.
func value(raw json.RawMessage, v any, msg string) error {
	if string(raw) == "null" || json.Unmarshal(raw, v) != nil {
		return fail(msg)
	}
	return nil
}

func decodeCircle(raw json.RawMessage, n int) (spatial.Circle, error) {
	var c spatial.Circle
	m, err := object(raw, "circle", "circle "+strconv.Itoa(n))
	if err != nil {
		return c, err
	}
	if err := value(m["id"], &c.ID, "circle "+strconv.Itoa(n)+": the id must be a string"); err != nil {
		return c, err
	}
	where := "circle " + c.ID
	if c.Center, err = decodePoint(m["center"], where+": center"); err != nil {
		return c, err
	}
	if c.Start, err = decodePoint(m["start"], where+": start"); err != nil {
		return c, err
	}
	if err := value(m["radius"], &c.Radius, where+": the radius must be a number"); err != nil {
		return c, err
	}
	if label, ok := m["label"]; ok {
		if err := value(label, &c.Label, where+": the label must be a string"); err != nil {
			return c, err
		}
		if err := checkText(c.Label); err != nil {
			return c, err
		}
	}
	var segs []json.RawMessage
	if err := value(m["segments"], &segs, where+": segments must be an array"); err != nil || segs == nil {
		return c, fail(where + ": segments must be an array")
	}
	if c.Segments, err = decodeSegments(segs, where+": segment "); err != nil {
		return c, err
	}
	return c, nil
}

// decodeSegments reads the segments of a circle or the fields of a rectangle; at is where they are.
func decodeSegments(segs []json.RawMessage, at string) ([]spatial.Segment, error) {
	var out []spatial.Segment
	for k, raw := range segs {
		at := at + strconv.Itoa(k+1)
		sm, err := object(raw, "segment", at)
		if err != nil {
			return nil, err
		}
		var s spatial.Segment
		if err := value(sm["id"], &s.ID, at+": the id must be a string"); err != nil {
			return nil, err
		}
		if err := value(sm["x"], &s.At.X, at+": x must be a number"); err != nil {
			return nil, err
		}
		if err := value(sm["y"], &s.At.Y, at+": y must be a number"); err != nil {
			return nil, err
		}
		if err := value(sm["text"], &s.Text, at+": the text must be a string"); err != nil {
			return nil, err
		}
		if err := checkText(s.Text); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func decodePoint(raw json.RawMessage, where string) (spatial.Point, error) {
	var p spatial.Point
	m, err := object(raw, "point", where)
	if err != nil {
		return p, err
	}
	if err := value(m["x"], &p.X, where+": x must be a number"); err != nil {
		return p, err
	}
	return p, value(m["y"], &p.Y, where+": y must be a number")
}

// checkText refuses the characters web/editor/ops.mjs refuses: C0 and C1 controls, U+2028, U+2029, the
// BOM and the bidirectional controls.
func checkText(text string) error {
	for _, r := range text {
		if r < 0x20 || r >= 0x7f && r < 0xa0 || r == 0x2028 || r == 0x2029 || r == 0xfeff || r == 0x061c ||
			r == 0x200e || r == 0x200f || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069 {
			h := strings.ToUpper(strconv.FormatInt(int64(r), 16))
			return fail("the text may not hold U+" + strings.Repeat("0", max(0, 4-len(h))) + h)
		}
	}
	return nil
}
