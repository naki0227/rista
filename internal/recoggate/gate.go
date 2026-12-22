package recoggate

import (
	"errors"
	"math"
	"sort"
	"strconv"

	"github.com/naki0227/rista/internal/check"
	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

// Limits of the gate. A reading beyond them is refused or sent to a person
// as a whole rather than checked for a long time.
const (
	// MaxSigma is the largest uncertainty the gate reads: beyond it a
	// radius could shrink to nothing.
	MaxSigma = 0.25
	// maxPoints bounds the points that the perturbation check moves one
	// by one; a larger reading needs a person's look everywhere. The check
	// lowers the whole reading once per move, so its time grows with the
	// square of the points: about 3.4 s for 483 points and 14 s for 963
	// (TestGateTooManyPoints).
	maxPoints = 500
	// maxAlternatives bounds the alternative texts of a reading.
	maxAlternatives = 1000
	// jointTries is the number of moves of all points at once, from a
	// fixed seed so that the verdict is the same every time.
	jointTries = 32
	jointSeed  = 20201208
)

// LowerProgram lowers d and type-checks the program. It returns the
// program as syntax.FormatIn writes it.
func LowerProgram(d spatial.Diagram, pk *lexicon.Pack) (string, error) {
	prog, err := spatial.LowerDiagramIn(d, pk)
	if err != nil {
		return "", err
	}
	text := syntax.FormatIn(prog, pk)
	if _, err := check.Check(prog); err != nil {
		return "", err
	}
	return text, nil
}

// errIDs returns the element that an error of lowering or checking names.
func errIDs(err error) []string {
	var se *spatial.Error
	var pe *syntax.Error
	var ce *check.Error
	id := ""
	switch {
	case errors.As(err, &se):
		id = se.ID
		if id == "" {
			id = se.Circle
		}
	case errors.As(err, &pe):
		id = pe.Pos.Unit
	case errors.As(err, &ce):
		id = ce.Pos.Unit
	}
	if id == "" {
		return nil
	}
	return []string{id}
}

// Gate checks a reading before a person confirms it (ADR 0020, 決定 2).
//
//  1. The reading must lower and type-check; otherwise Reject.
//  2. Perturbation: each point is moved by δ = Sigma × the radius of its
//     circle in several directions and each radius by ±δ, one at a time,
//     then all points at once in jointTries seeded ways. An element whose
//     move changes the program or makes it invalid needs confirmation.
//  3. Alternatives: each alternative text is put in alone, and the first
//     alternatives of all elements together. One that gives another valid
//     program needs confirmation.
//  4. Doubts: every place where the recognizer suspects a missing or an
//     extra boundary needs confirmation; the gate cannot know the text
//     that would be there. Their reasons, two at most, come before the
//     others, so that Reason always holds them. A malformed doubt is a
//     Reject.
//
// Otherwise the verdict is Accept, which is not a permission to run: the
// checks are samples, and a confident misreading of a glyph or a missed
// segment without a doubt is invisible to them. A person confirms every
// element before a reading runs (D0020-1).
// The tolerances of package spatial are not loosened.
func Gate(r Reading, pk *lexicon.Pack) Verdict { return gateWithin(r, pk, math.MaxInt64) }

// gateWithin is Gate with a limit on the work of the perturbations and the
// alternatives (work.go). Beyond it they are not tried, and every element
// needs confirmation instead: the limit can only turn an Accept into a
// Confirm.
func gateWithin(r Reading, pk *lexicon.Pack, limit int64) Verdict {
	if pk == nil {
		pk = lexicon.Latin()
	}
	if math.IsNaN(r.Sigma) || r.Sigma < 0 || r.Sigma > MaxSigma {
		return Verdict{Kind: Reject, Reason: "the position uncertainty must be between 0 and " + strconv.FormatFloat(MaxSigma, 'g', -1, 64) + " of a radius"}
	}
	base, err := LowerProgram(r.Diagram, pk)
	if err != nil {
		return Verdict{Kind: Reject, IDs: errIDs(err), Reason: Clean(err.Error())}
	}
	g := &gate{r: r, pk: pk, base: base, flags: map[string]bool{}, why: map[string][]string{}}
	if v, bad := g.checkAlternatives(); bad {
		return v
	}
	if v, bad := g.checkDoubts(); bad {
		return v
	}
	// The doubts first: joinReasons keeps three reasons, and that a boundary
	// may be missing is the one that the listed elements cannot show.
	g.doubts()
	if g.work() > limit {
		g.flagAll(r.Diagram, "the reading is too large to check part by part")
	} else {
		if r.Sigma > 0 {
			g.perturb()
		}
		g.alternatives()
	}
	if len(g.flags) == 0 {
		return Verdict{Kind: Accept, Program: base}
	}
	ids := make([]string, 0, len(g.flags))
	for id := range g.flags {
		if id == "" {
			id = "(circle)"
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return Verdict{Kind: Confirm, Program: base, IDs: ids, Reason: Clean(joinReasons(g.reasons)), Reasons: g.why}
}

type gate struct {
	r       Reading
	pk      *lexicon.Pack
	base    string
	flags   map[string]bool
	reasons []string
	why     map[string][]string // the reasons of each flagged element
}

func (g *gate) differs(d spatial.Diagram) (bool, error) {
	text, err := LowerProgram(d, g.pk)
	return err != nil || text != g.base, err
}

func (g *gate) flag(reason string, ids ...string) {
	for _, id := range ids {
		g.flags[id] = true // "" is the circle of a one-circle diagram
		g.why[id] = add(g.why[id], reason)
	}
	g.reasons = add(g.reasons, reason)
}

// add appends s to list unless it is there.
func add(list []string, s string) []string {
	for _, x := range list {
		if x == s {
			return list
		}
	}
	return append(list, s)
}

// joinReasons keeps the first three reasons; the IDs say the rest.
func joinReasons(rs []string) string {
	out := ""
	for i, r := range rs {
		if i == 3 {
			return out + "; …"
		}
		if i > 0 {
			out += "; "
		}
		out += r
	}
	return out
}
