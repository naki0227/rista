//go:build ristadebug && !tinygo

package interp

import "testing"

// TestDebugPaces: a session asks the pacer (ADR 0014) before each
// allocation of the program exactly as Run does, however often it pauses,
// so the pacing of the TinyGo build stays in force; Step restarts its count
// of collections (pace_blocks.go), which this build cannot see.
func TestDebugPaces(t *testing.T) {
	for _, p := range debugPrograms(t) {
		prog, info := load(t, p.src)
		m := &machine{prog: compile(prog, info), limits: DefaultLimits, in: reader{src: p.input}}
		m.pacer.Start()
		m.run()
		for _, n := range batches {
			s, _ := Debug(prog, info, p.input, DefaultLimits)
			finish(t, s, n)
			if got, want := s.m.pacer.Steps(), m.pacer.Steps(); got != want {
				t.Errorf("%s, %d at once: %d calls of the pacer, Run %d", p.name, n, got, want)
			}
		}
	}
}
