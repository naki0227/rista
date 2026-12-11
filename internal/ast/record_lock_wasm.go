//go:build tinygo && wasm

package ast

// recordLock is nothing in the TinyGo WASM build, which runs one goroutine
// at a time and never switches in the middle of RecordOf or Record (they
// make no call that can block). A sync.Mutex there costs about 4.7 KB.
type recordLock struct{}

func (*recordLock) lock()   {}
func (*recordLock) unlock() {}
