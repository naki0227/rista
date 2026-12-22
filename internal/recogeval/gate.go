// Package recogeval measures misrecognition of magic circles
// (docs/adr/0020-recognition.md, 段階 1). It is host-only: no WASM of the
// page imports it (tools/check.sh), and it uses only the standard library
// and the packages of this module.
//
// Noise makes readings from a diagram whose program is known, and Evaluate
// counts what the gate (package recoggate) lets through.
package recogeval

import (
	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/recoggate"
)

// The gate itself is package recoggate, which the page uses too. The
// evaluation speaks of it by these names.
type (
	Reading   = recoggate.Reading
	Verdict   = recoggate.Verdict
	Kind      = recoggate.Kind
	Doubt     = recoggate.Doubt
	DoubtKind = recoggate.DoubtKind
)

const (
	Accept  = recoggate.Accept
	Confirm = recoggate.Confirm
	Reject  = recoggate.Reject

	Missing = recoggate.Missing
	Extra   = recoggate.Extra

	MaxSigma = recoggate.MaxSigma
)

// Gate is recoggate.Gate.
func Gate(r Reading, pk *lexicon.Pack) Verdict { return recoggate.Gate(r, pk) }
