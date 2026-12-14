//go:build !(tinygo.wasm && tinygo.unicore && (gc.conservative || gc.precise))

package pace

import "runtime"

// Collections returns the number of collections of the process so far, for
// the checks of the WASM (scripts/check-wasm-nodes.mjs). It is called only
// from outside a run: runtime.ReadMemStats stops the world.
func Collections() uint32 {
	var s runtime.MemStats
	runtime.ReadMemStats(&s)
	return s.NumGC
}

// Start is called before the run. It does nothing in this build.
func (p *Pacer) Start() {}

// Step is called before the run allocates for the program. In this build it
// only counts the calls, for Steps.
func (p *Pacer) Step() { p.steps++ }

// Steps returns the number of calls of Step. The tests of the interpreter
// check with it that every way in which a program makes a String or an
// array calls Step; this build is the one that go test runs.
func (p *Pacer) Steps() int { return p.steps }
