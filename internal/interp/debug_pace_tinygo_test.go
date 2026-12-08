//go:build ristadebug && tinygo.wasm && tinygo.unicore && (gc.conservative || gc.precise)

package interp

import (
	"runtime"
	"testing"
)

// TestDebugPausesDoNotPace: collections while a session is paused are not
// the run's own (ADR 0018), so Step starts the pacer's count again (ADR
// 0014). Without that, two collections in every pause look like a run that
// collects too often, and the pacer doubles the heap.
func TestDebugPausesDoNotPace(t *testing.T) {
	prog, info := load(t, "VAR a []Int᛬ i := 0᛬ FOR i < 30 { push(a᛫ i)᛬ s := toString(i)᛬ i = i + 1 }᛬ print(len(a))")
	s, _ := Debug(prog, info, "", DefaultLimits)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for !s.Done() {
		runtime.GC()
		runtime.GC()
		s.Step(1)
	}
	runtime.ReadMemStats(&after)
	if s.Output() != "30\n" || s.Err() != nil {
		t.Fatalf("got %q, %v", s.Output(), s.Err())
	}
	if after.HeapSys != before.HeapSys {
		t.Errorf("the heap grew from %d to %d bytes while the session was paused", before.HeapSys, after.HeapSys)
	}
}
