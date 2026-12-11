//go:build !(tinygo && wasm)

package ast

import "sync"

// recordLock guards the table of records: tests, and programs that use
// this package, may compile in several goroutines at once.
type recordLock struct{ mu sync.Mutex }

func (l *recordLock) lock()   { l.mu.Lock() }
func (l *recordLock) unlock() { l.mu.Unlock() }
